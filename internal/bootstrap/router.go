package bootstrap

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"admin-system/internal/modules/system/auth"
	"admin-system/internal/modules/system/menu"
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
	menuService := menu.NewService(menuRepo, deps.Cache)
	menuHandler := menu.NewHandler(menuService)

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
		}
	}

	if err := RegisterStatic(r); err != nil {
		return nil, err
	}
	return r, nil
}
