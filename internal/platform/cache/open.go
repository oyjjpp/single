package cache

import (
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

const (
	DriverRedis  = "redis"
	DriverMemory = "memory"
)

// RedisOptions is the Redis connection used when driver is redis.
type RedisOptions struct {
	Addr     string
	Password string
	DB       int
}

// Open creates a cache store from the configured driver.
func Open(driver string, redisClient *redis.Client) (Store, error) {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "", DriverRedis:
		if redisClient == nil {
			return nil, fmt.Errorf("redis client is required")
		}
		return NewRedis(redisClient), nil
	case DriverMemory:
		return NewMemory(), nil
	default:
		return nil, fmt.Errorf("unsupported cache driver %q", driver)
	}
}
