package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
}

func New(rdb *redis.Client) *Client {
	return &Client{rdb: rdb}
}

func (c *Client) Redis() *redis.Client {
	return c.rdb
}

func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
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

func (c *Client) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

func (c *Client) Del(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return c.rdb.Del(ctx, keys...).Err()
}

func (c *Client) ScanKeys(ctx context.Context, pattern string) ([]string, error) {
	var cursor uint64
	keys := make([]string, 0)
	for {
		batch, next, err := c.rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return nil, err
		}
		keys = append(keys, batch...)
		cursor = next
		if cursor == 0 {
			return keys, nil
		}
	}
}

func (c *Client) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.rdb.TTL(ctx, key).Result()
}

func (c *Client) DeleteByPrefix(ctx context.Context, prefix string) error {
	var cursor uint64
	for {
		keys, next, err := c.rdb.Scan(ctx, cursor, prefix+"*", 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.rdb.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			return nil
		}
	}
}

func (c *Client) IncrExpire(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	n, err := c.rdb.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		if err := c.rdb.Expire(ctx, key, ttl).Err(); err != nil {
			return n, err
		}
	}
	return n, nil
}
