package storage

import (
	"fmt"
	"strings"
)

const (
	DriverLocal   = "local"
	DriverAliyun  = "aliyun"
	DriverTencent = "tencent"
	DriverHuawei  = "huawei"
)

// Open creates a Store for the configured driver.
func Open(cfg Config) (Store, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Driver)) {
	case "", DriverLocal:
		dir := cfg.Local.Dir
		return NewLocalStore(dir)
	case DriverAliyun:
		return NewAliyunStore(cfg.Aliyun)
	case DriverTencent:
		return NewTencentStore(cfg.Tencent)
	case DriverHuawei:
		return NewHuaweiStore(cfg.Huawei)
	default:
		return nil, fmt.Errorf("unsupported storage driver %q", cfg.Driver)
	}
}

func objectKey(prefix, key string) string {
	prefix = strings.Trim(strings.ReplaceAll(prefix, "\\", "/"), "/")
	key = strings.TrimPrefix(strings.ReplaceAll(key, "\\", "/"), "/")
	if prefix == "" {
		return key
	}
	return prefix + "/" + key
}
