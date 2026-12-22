package cache

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrMiss is returned when a cache key does not exist or has expired.
var ErrMiss = errors.New("cache miss")

// Store is the cache boundary used by sessions, permissions, and login locks.
type Store interface {
	Ping(ctx context.Context) error
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Del(ctx context.Context, keys ...string) error
	ScanKeys(ctx context.Context, pattern string) ([]string, error)
	TTL(ctx context.Context, key string) (time.Duration, error)
	DeleteByPrefix(ctx context.Context, prefix string) error
	IncrExpire(ctx context.Context, key string, ttl time.Duration) (int64, error)
}

func SessionKey(tenantID, userID uint64, sessionID string) string {
	return fmt.Sprintf("admin:session:%d:%d:%s", tenantID, userID, sessionID)
}

func SessionUserPrefix(tenantID, userID uint64) string {
	return fmt.Sprintf("admin:session:%d:%d:", tenantID, userID)
}

func SessionTenantPrefix(tenantID uint64) string {
	return fmt.Sprintf("admin:session:%d:", tenantID)
}

func PermissionKey(tenantID, userID uint64) string {
	return fmt.Sprintf("admin:permission:%d:%d", tenantID, userID)
}

func MenusKey(tenantID, userID uint64) string {
	return fmt.Sprintf("admin:menus:%d:%d", tenantID, userID)
}

func RolesKey(tenantID, userID uint64) string {
	return fmt.Sprintf("admin:roles:%d:%d", tenantID, userID)
}

func LoginFailKey(ip, username string) string {
	return fmt.Sprintf("admin:login_fail:%s:%s", ip, username)
}
