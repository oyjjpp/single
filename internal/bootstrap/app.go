package bootstrap

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	platformauth "admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
	"admin-system/internal/platform/logger"
	"admin-system/internal/platform/permission"
)

type App struct {
	cfg    *Config
	log    *zap.Logger
	server *http.Server
}

func NewApp() (*App, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}

	log, err := logger.New(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		return nil, err
	}

	db, err := OpenMySQL(cfg.MySQL, cfg.App.Env)
	if err != nil {
		return nil, err
	}
	if cfg.Migrate.Enabled {
		if err := RunMigrations(db); err != nil {
			return nil, err
		}
	}

	rdb, err := OpenRedis(cfg.Redis)
	if err != nil {
		return nil, err
	}

	cacheClient := cache.New(rdb)
	tokens := platformauth.NewTokenManager(cfg.JWT.Issuer, cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	permissionService := permission.NewService(db, cacheClient)

	engine, err := NewRouter(RouterDeps{
		Config:     cfg,
		Log:        log,
		DB:         db,
		Redis:      rdb,
		Tokens:     tokens,
		Cache:      cacheClient,
		Permission: permissionService,
	})
	if err != nil {
		return nil, err
	}

	server := &http.Server{
		Addr:           cfg.App.HTTPAddr,
		Handler:        engine,
		ReadTimeout:    cfg.HTTP.ReadTimeout,
		WriteTimeout:   cfg.HTTP.WriteTimeout,
		IdleTimeout:    cfg.HTTP.IdleTimeout,
		MaxHeaderBytes: cfg.HTTP.MaxHeaderBytes,
	}

	return &App{cfg: cfg, log: log, server: server}, nil
}

func (a *App) Run() error {
	errCh := make(chan error, 1)
	go func() {
		a.log.Info("server starting", zap.String("addr", a.cfg.App.HTTPAddr), zap.String("env", a.cfg.App.Env))
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case sig := <-quit:
		a.log.Info("shutdown signal received", zap.String("signal", sig.String()))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
