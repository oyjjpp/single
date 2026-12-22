package bootstrap

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"admin-system/internal/modules/system/auth"
	"admin-system/internal/modules/system/department"
	"admin-system/internal/modules/system/menu"
	"admin-system/internal/modules/system/role"
	"admin-system/internal/modules/system/user"
	platformauth "admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
	"admin-system/internal/platform/middleware"
	"admin-system/internal/platform/permission"
	"admin-system/internal/shared/response"
)

type RouterDeps struct {
	Config     *Config
	Log        *zap.Logger
	DB         *gorm.DB
	Redis      *redis.Client
	Tokens     *platformauth.TokenManager
	Cache      *cache.Client
	Permission *permission.Service
}

func NewRouter(deps RouterDeps) (*gin.Engine, error) {
	if deps.Config.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Recovery(deps.Log),
		middleware.AccessLog(deps.Log),
		middleware.CORS(),
	)

	r.GET("/healthz", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := deps.DB.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "message": "mysql unavailable"})
			return
		}
		if err := deps.Redis.Ping(c.Request.Context()).Err(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "message": "redis unavailable"})
			return
		}
		response.OK(c, gin.H{"status": "ready"})
	})

	authRepo := auth.NewRepository(deps.DB)
	authService := auth.NewService(authRepo, deps.Tokens, deps.Cache, deps.Permission)
	authHandler := auth.NewHandler(authService)

	menuRepo := menu.NewRepository(deps.DB)
	menuService := menu.NewService(menuRepo, deps.Cache, deps.Permission)
	menuHandler := menu.NewHandler(menuService)

	userRepo := user.NewRepository(deps.DB)
	userService := user.NewService(userRepo, deps.Permission)
	userHandler := user.NewHandler(userService)

	roleRepo := role.NewRepository(deps.DB)
	roleService := role.NewService(roleRepo, deps.Permission)
	roleHandler := role.NewHandler(roleService)

	deptHandler := department.NewHandler(deps.DB)
	require := func(code string) gin.HandlerFunc {
		return middleware.RequirePermission(deps.Permission, code)
	}

	api := r.Group("/api/v1/admin")
	{
		api.POST("/auth/login", authHandler.Login)
		api.POST("/auth/refresh", authHandler.Refresh)

		secured := api.Group("")
		secured.Use(middleware.Authenticate(deps.Tokens, deps.Cache, deps.DB))
		{
			secured.POST("/auth/logout", authHandler.Logout)
			secured.GET("/auth/me", authHandler.Me)
			secured.GET("/auth/permissions", authHandler.Permissions)
			secured.GET("/menus", menuHandler.Current)
			secured.GET("/departments", deptHandler.List)

			secured.GET("/users", require("system:user:list"), userHandler.List)
			secured.GET("/users/:id", require("system:user:detail"), userHandler.Detail)
			secured.POST("/users", require("system:user:create"), userHandler.Create)
			secured.PUT("/users/:id", require("system:user:update"), userHandler.Update)
			secured.DELETE("/users/:id", require("system:user:delete"), userHandler.Delete)
			secured.PUT("/users/:id/roles", require("system:user:assign-role"), userHandler.AssignRoles)
			secured.PUT("/users/:id/status", require("system:user:update"), userHandler.UpdateStatus)

			secured.GET("/roles", require("system:role:list"), roleHandler.List)
			secured.POST("/roles", require("system:role:create"), roleHandler.Create)
			secured.PUT("/roles/:id", require("system:role:update"), roleHandler.Update)
			secured.DELETE("/roles/:id", require("system:role:delete"), roleHandler.Delete)
			secured.GET("/roles/:id/resources", require("system:role:detail"), roleHandler.Resources)
			secured.PUT("/roles/:id/resources", require("system:role:assign"), roleHandler.Assign)

			secured.GET("/menus/all", require("system:menu:list"), menuHandler.All)
			secured.POST("/menus", require("system:menu:create"), menuHandler.Create)
			secured.PUT("/menus/sort", require("system:menu:update"), menuHandler.Sort)
			secured.PUT("/menus/:id", require("system:menu:update"), menuHandler.Update)
			secured.DELETE("/menus/:id", require("system:menu:delete"), menuHandler.Delete)
		}
	}

	if err := RegisterStatic(r); err != nil {
		return nil, err
	}
	return r, nil
}
