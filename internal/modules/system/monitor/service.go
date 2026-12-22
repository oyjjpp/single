package monitor

import (
	"context"
	"runtime"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/cache"
	"admin-system/internal/platform/metrics"
)

type DependencyStatus struct {
	OK        bool   `json:"ok"`
	LatencyMs int64  `json:"latencyMs"`
	Message   string `json:"message"`
}

type Snapshot struct {
	metrics.Snapshot
	Goroutines int              `json:"goroutines"`
	Database   DependencyStatus `json:"database"`
	Cache      DependencyStatus `json:"cache"`
}

type Service struct {
	db        *gorm.DB
	cache     cache.Store
	collector *metrics.Collector
}

func NewService(db *gorm.DB, cacheStore cache.Store, collector *metrics.Collector) *Service {
	return &Service{db: db, cache: cacheStore, collector: collector}
}

func (s *Service) Snapshot(ctx context.Context) Snapshot {
	snap := Snapshot{
		Snapshot:   s.collector.Snapshot(),
		Goroutines: runtime.NumGoroutine(),
		Database:   pingDatabase(s.db),
		Cache:      pingCache(ctx, s.cache),
	}
	return snap
}

func pingDatabase(db *gorm.DB) DependencyStatus {
	start := time.Now()
	sqlDB, err := db.DB()
	if err != nil {
		return DependencyStatus{Message: err.Error()}
	}
	if err := sqlDB.Ping(); err != nil {
		return DependencyStatus{LatencyMs: time.Since(start).Milliseconds(), Message: err.Error()}
	}
	return DependencyStatus{OK: true, LatencyMs: time.Since(start).Milliseconds(), Message: "ok"}
}

func pingCache(ctx context.Context, store cache.Store) DependencyStatus {
	start := time.Now()
	if err := store.Ping(ctx); err != nil {
		return DependencyStatus{LatencyMs: time.Since(start).Milliseconds(), Message: err.Error()}
	}
	return DependencyStatus{OK: true, LatencyMs: time.Since(start).Milliseconds(), Message: "ok"}
}
