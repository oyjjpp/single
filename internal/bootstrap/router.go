package bootstrap

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"admin-system/internal/modules/audit/login_log"
	"admin-system/internal/modules/audit/operation_log"
	"admin-system/internal/modules/system/apiresource"
	"admin-system/internal/modules/system/auth"
	sysconfig "admin-system/internal/modules/system/config"
	"admin-system/internal/modules/system/department"
	"admin-system/internal/modules/system/dict"
	"admin-system/internal/modules/system/file"
	"admin-system/internal/modules/system/job"
	"admin-system/internal/modules/system/menu"
	"admin-system/internal/modules/system/monitor"
	"admin-system/internal/modules/system/notice"
	"admin-system/internal/modules/system/onlinesession"
	"admin-system/internal/modules/system/openapi"
	"admin-system/internal/modules/system/role"
	systenant "admin-system/internal/modules/system/tenant"
	"admin-system/internal/modules/system/user"
	platformauth "admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
	"admin-system/internal/platform/captcha"
	"admin-system/internal/platform/metrics"
	"admin-system/internal/platform/middleware"
	"admin-system/internal/platform/permission"
	"admin-system/internal/platform/session"
	"admin-system/internal/platform/storage"
	"admin-system/internal/shared/response"
)

type RouterDeps struct {
	Config     *Config
	Log        *zap.Logger
	DB         *gorm.DB
	Tokens     *platformauth.TokenManager
	Cache      cache.Store
	Permission *permission.Service
	Metrics    *metrics.Collector
}

type Runtime struct {
	Engine    *gin.Engine
	Scheduler *job.Scheduler
}

func NewRouter(deps RouterDeps) (*Runtime, error) {
	if deps.Config.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	if deps.Metrics == nil {
		deps.Metrics = metrics.NewCollector()
	}

	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Recovery(deps.Log),
		middleware.AccessLog(deps.Log),
		middleware.CORS(),
		middleware.Metrics(deps.Metrics),
	)

	r.GET("/healthz", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := deps.DB.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "message": "database unavailable"})
			return
		}
		if err := deps.Cache.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "message": "cache unavailable"})
			return
		}
		response.OK(c, gin.H{"status": "ready"})
	})

	sessionStore := session.NewStore(deps.Cache)
	captchaService := captcha.NewService(deps.Cache, deps.Config.Captcha.Enabled, deps.Config.Captcha.TTL)

	authRepo := auth.NewRepository(deps.DB)
	authService := auth.NewService(authRepo, deps.Tokens, deps.Cache, deps.Permission, sessionStore, captchaService)
	authHandler := auth.NewHandler(authService)

	menuRepo := menu.NewRepository(deps.DB)
	menuService := menu.NewService(menuRepo, deps.Cache, deps.Permission)
	menuHandler := menu.NewHandler(menuService)

	userRepo := user.NewRepository(deps.DB)
	userService := user.NewService(userRepo, deps.Permission, sessionStore)
	userHandler := user.NewHandler(userService)

	sessionRepo := onlinesession.NewRepository(deps.DB)
	sessionService := onlinesession.NewService(sessionRepo, sessionStore)
	sessionHandler := onlinesession.NewHandler(sessionService)

	tenantRepo := systenant.NewRepository(deps.DB)
	tenantService := systenant.NewService(tenantRepo, sessionStore, deps.Permission)
	tenantHandler := systenant.NewHandler(tenantService)

	roleRepo := role.NewRepository(deps.DB)
	roleService := role.NewService(roleRepo, deps.Permission)
	roleHandler := role.NewHandler(roleService)

	deptRepo := department.NewRepository(deps.DB)
	deptService := department.NewService(deptRepo, deps.Permission)
	deptHandler := department.NewHandler(deptService)

	apiRepo := apiresource.NewRepository(deps.DB)
	apiService := apiresource.NewService(apiRepo, deps.Permission)
	apiHandler := apiresource.NewHandler(apiService)

	opRepo := operation_log.NewRepository(deps.DB)
	opService := operation_log.NewService(opRepo)
	opHandler := operation_log.NewHandler(opService)

	loginLogRepo := login_log.NewRepository(deps.DB)
	loginLogService := login_log.NewService(loginLogRepo)
	loginLogHandler := login_log.NewHandler(loginLogService)

	dictRepo := dict.NewRepository(deps.DB)
	dictService := dict.NewService(dictRepo)
	dictHandler := dict.NewHandler(dictService)

	configRepo := sysconfig.NewRepository(deps.DB)
	configService := sysconfig.NewService(configRepo)
	configHandler := sysconfig.NewHandler(configService)

	objectStore, err := storage.Open(deps.Config.Storage.Platform())
	if err != nil {
		return nil, err
	}
	fileRepo := file.NewRepository(deps.DB)
	fileService := file.NewService(fileRepo, objectStore, int64(deps.Config.Storage.MaxSizeMB)<<20)
	fileHandler := file.NewHandler(fileService)

	noticeRepo := notice.NewRepository(deps.DB)
	noticeService := notice.NewService(noticeRepo)
	noticeHandler := notice.NewHandler(noticeService)

	jobRepo := job.NewRepository(deps.DB)
	jobService := job.NewService(jobRepo)
	jobHandler := job.NewHandler(jobService)
	scheduler := job.NewScheduler(jobRepo, jobService, deps.Log)
	jobService.SetReloader(scheduler)
	if err := scheduler.Start(context.Background()); err != nil {
		return nil, err
	}

	monitorHandler := monitor.NewHandler(monitor.NewService(deps.DB, deps.Cache, deps.Metrics))
	openapiHandler := openapi.NewHandler()

	require := func(code string) gin.HandlerFunc {
		return middleware.RequirePermission(deps.Permission, code)
	}

	api := r.Group("/api/v1/admin")
	{
		api.POST("/auth/login", authHandler.Login)
		api.POST("/auth/refresh", authHandler.Refresh)
		api.GET("/public/site-config", configHandler.PublicSite)
		api.GET("/public/captcha", authHandler.Captcha)

		secured := api.Group("")
		secured.Use(
			middleware.Authenticate(deps.Tokens, deps.Cache, deps.DB),
			middleware.RequireAPI(deps.Permission),
			middleware.OperationLog(deps.DB, deps.Log),
		)
		{
			secured.POST("/auth/logout", authHandler.Logout)
			secured.GET("/auth/me", authHandler.Me)
			secured.PUT("/auth/profile", authHandler.UpdateProfile)
			secured.PUT("/auth/password", authHandler.ChangePassword)
			secured.POST("/auth/avatar", fileHandler.UploadAvatar)
			secured.GET("/auth/permissions", authHandler.Permissions)
			secured.GET("/site-config", configHandler.Site)
			secured.GET("/menus", menuHandler.Current)
			secured.GET("/departments", deptHandler.Options)
			secured.GET("/departments/tree", require("system:dept:list"), deptHandler.Tree)
			secured.POST("/departments", require("system:dept:create"), deptHandler.Create)
			secured.PUT("/departments/:id", require("system:dept:update"), deptHandler.Update)
			secured.DELETE("/departments/:id", require("system:dept:delete"), deptHandler.Delete)

			secured.GET("/users", require("system:user:list"), userHandler.List)
			secured.GET("/users/export", require("system:user:export"), userHandler.Export)
			secured.GET("/users/import-template", require("system:user:import"), userHandler.ImportTemplate)
			secured.POST("/users/import", require("system:user:import"), userHandler.Import)
			secured.GET("/users/:id", require("system:user:detail"), userHandler.Detail)
			secured.POST("/users", require("system:user:create"), userHandler.Create)
			secured.PUT("/users/:id", require("system:user:update"), userHandler.Update)
			secured.DELETE("/users/:id", require("system:user:delete"), userHandler.Delete)
			secured.PUT("/users/:id/roles", require("system:user:assign-role"), userHandler.AssignRoles)
			secured.PUT("/users/:id/status", require("system:user:update"), userHandler.UpdateStatus)
			secured.PUT("/users/:id/password", require("system:user:reset-password"), userHandler.ResetPassword)

			secured.GET("/sessions", require("system:session:list"), sessionHandler.List)
			secured.DELETE("/sessions/:userId/:sessionId", require("system:session:kick"), sessionHandler.Kick)

			secured.GET("/tenants", require("system:tenant:list"), tenantHandler.List)
			secured.POST("/tenants", require("system:tenant:create"), tenantHandler.Create)
			secured.PUT("/tenants/:id", require("system:tenant:update"), tenantHandler.Update)
			secured.PUT("/tenants/:id/status", require("system:tenant:update"), tenantHandler.UpdateStatus)

			secured.GET("/roles", require("system:role:list"), roleHandler.List)
			secured.POST("/roles", require("system:role:create"), roleHandler.Create)
			secured.GET("/roles/:id/resources", require("system:role:detail"), roleHandler.Resources)
			secured.PUT("/roles/:id/resources", require("system:role:assign"), roleHandler.Assign)
			secured.GET("/roles/:id/data-scope", require("system:role:data-scope"), roleHandler.DataScope)
			secured.PUT("/roles/:id/data-scope", require("system:role:data-scope"), roleHandler.SaveDataScope)
			secured.GET("/roles/:id/apis", require("system:role:assign-api"), roleHandler.APIs)
			secured.PUT("/roles/:id/apis", require("system:role:assign-api"), roleHandler.AssignAPIs)
			secured.PUT("/roles/:id", require("system:role:update"), roleHandler.Update)
			secured.DELETE("/roles/:id", require("system:role:delete"), roleHandler.Delete)

			secured.GET("/menus/all", require("system:menu:list"), menuHandler.All)
			secured.POST("/menus", require("system:menu:create"), menuHandler.Create)
			secured.PUT("/menus/sort", require("system:menu:update"), menuHandler.Sort)
			secured.PUT("/menus/:id", require("system:menu:update"), menuHandler.Update)
			secured.DELETE("/menus/:id", require("system:menu:delete"), menuHandler.Delete)

			secured.GET("/api-resources", require("system:api:list"), apiHandler.List)
			secured.POST("/api-resources", require("system:api:create"), apiHandler.Create)
			secured.PUT("/api-resources/:id", require("system:api:update"), apiHandler.Update)
			secured.DELETE("/api-resources/:id", require("system:api:delete"), apiHandler.Delete)

			secured.GET("/operation-logs", require("system:operation-log:list"), opHandler.List)
			secured.GET("/login-logs", require("system:login-log:list"), loginLogHandler.List)

			secured.GET("/dicts", require("system:dict:list"), dictHandler.ListTypes)
			secured.POST("/dicts", require("system:dict:create"), dictHandler.CreateType)
			secured.GET("/dict-options", dictHandler.Options)
			secured.GET("/dicts/:id/data", require("system:dict:list"), dictHandler.ListData)
			secured.PUT("/dicts/:id", require("system:dict:update"), dictHandler.UpdateType)
			secured.DELETE("/dicts/:id", require("system:dict:delete"), dictHandler.DeleteType)
			secured.POST("/dict-data", require("system:dict:create"), dictHandler.CreateData)
			secured.PUT("/dict-data/:id", require("system:dict:update"), dictHandler.UpdateData)
			secured.DELETE("/dict-data/:id", require("system:dict:delete"), dictHandler.DeleteData)

			secured.GET("/configs", require("system:config:list"), configHandler.List)
			secured.POST("/configs", require("system:config:create"), configHandler.Create)
			secured.PUT("/configs/:id", require("system:config:update"), configHandler.Update)
			secured.DELETE("/configs/:id", require("system:config:delete"), configHandler.Delete)

			secured.GET("/files", require("system:file:list"), fileHandler.List)
			secured.POST("/files", require("system:file:upload"), fileHandler.Upload)
			secured.GET("/files/:id/content", fileHandler.Content)
			secured.GET("/files/:id/download", require("system:file:download"), fileHandler.Download)
			secured.DELETE("/files/:id", require("system:file:delete"), fileHandler.Delete)

			secured.GET("/notices/published", noticeHandler.Published)
			secured.GET("/notices", require("system:notice:list"), noticeHandler.List)
			secured.POST("/notices", require("system:notice:create"), noticeHandler.Create)
			secured.PUT("/notices/:id", require("system:notice:update"), noticeHandler.Update)
			secured.PUT("/notices/:id/status", require("system:notice:update"), noticeHandler.UpdateStatus)
			secured.DELETE("/notices/:id", require("system:notice:delete"), noticeHandler.Delete)

			secured.GET("/jobs", require("system:job:list"), jobHandler.List)
			secured.GET("/job-handlers", require("system:job:list"), jobHandler.Handlers)
			secured.GET("/job-logs", require("system:job:list"), jobHandler.Logs)
			secured.POST("/jobs", require("system:job:create"), jobHandler.Create)
			secured.PUT("/jobs/:id", require("system:job:update"), jobHandler.Update)
			secured.PUT("/jobs/:id/status", require("system:job:update"), jobHandler.UpdateStatus)
			secured.POST("/jobs/:id/run", require("system:job:run"), jobHandler.Run)
			secured.DELETE("/jobs/:id", require("system:job:delete"), jobHandler.Delete)

			secured.GET("/openapi.json", require("system:openapi:list"), openapiHandler.Document)
			secured.GET("/monitor", require("system:monitor:list"), monitorHandler.Snapshot)
		}
	}

	if err := RegisterStatic(r); err != nil {
		scheduler.Stop()
		return nil, err
	}
	return &Runtime{Engine: r, Scheduler: scheduler}, nil
}
