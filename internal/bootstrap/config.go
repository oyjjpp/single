package bootstrap

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"

	"admin-system/internal/platform/cache"
	"admin-system/internal/platform/storage"
)

type Config struct {
	App      AppConfig      `mapstructure:"app"`
	HTTP     HTTPConfig     `mapstructure:"http"`
	Database DatabaseConfig `mapstructure:"database"`
	MySQL    MySQLConfig    `mapstructure:"mysql"`
	Cache    CacheConfig    `mapstructure:"cache"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Log      LogConfig      `mapstructure:"log"`
	Migrate  MigrateConfig  `mapstructure:"migrate"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Captcha  CaptchaConfig  `mapstructure:"captcha"`
}

type AppConfig struct {
	Name     string `mapstructure:"name"`
	Env      string `mapstructure:"env"`
	HTTPAddr string `mapstructure:"http_addr"`
}

type HTTPConfig struct {
	ReadTimeout    time.Duration `mapstructure:"read_timeout"`
	WriteTimeout   time.Duration `mapstructure:"write_timeout"`
	IdleTimeout    time.Duration `mapstructure:"idle_timeout"`
	MaxHeaderBytes int           `mapstructure:"max_header_bytes"`
}

type DatabaseConfig struct {
	Driver          string        `mapstructure:"driver"`
	DSN             string        `mapstructure:"dsn"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// MySQLConfig keeps the previous mysql.* keys working.
type MySQLConfig struct {
	DSN             string        `mapstructure:"dsn"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

type CacheConfig struct {
	Driver string `mapstructure:"driver"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	Issuer     string        `mapstructure:"issuer"`
	Secret     string        `mapstructure:"secret"`
	AccessTTL  time.Duration `mapstructure:"access_ttl"`
	RefreshTTL time.Duration `mapstructure:"refresh_ttl"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type MigrateConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

type CaptchaConfig struct {
	Enabled bool          `mapstructure:"enabled"`
	TTL     time.Duration `mapstructure:"ttl"`
}

type StorageConfig struct {
	Driver    string               `mapstructure:"driver"`
	MaxSizeMB int                  `mapstructure:"max_size_mb"`
	LocalDir  string               `mapstructure:"local_dir"`
	Local     StorageLocalConfig   `mapstructure:"local"`
	Aliyun    StorageAliyunConfig  `mapstructure:"aliyun"`
	Tencent   StorageTencentConfig `mapstructure:"tencent"`
	Huawei    StorageHuaweiConfig  `mapstructure:"huawei"`
}

type StorageLocalConfig struct {
	Dir string `mapstructure:"dir"`
}

type StorageAliyunConfig struct {
	Endpoint        string `mapstructure:"endpoint"`
	Bucket          string `mapstructure:"bucket"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	AccessKeySecret string `mapstructure:"access_key_secret"`
	Prefix          string `mapstructure:"prefix"`
}

type StorageTencentConfig struct {
	BucketURL string `mapstructure:"bucket_url"`
	SecretID  string `mapstructure:"secret_id"`
	SecretKey string `mapstructure:"secret_key"`
	Prefix    string `mapstructure:"prefix"`
}

type StorageHuaweiConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	Bucket    string `mapstructure:"bucket"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Prefix    string `mapstructure:"prefix"`
}

func (c StorageConfig) Platform() storage.Config {
	dir := c.Local.Dir
	if dir == "" {
		dir = c.LocalDir
	}
	return storage.Config{
		Driver:    c.Driver,
		MaxSizeMB: c.MaxSizeMB,
		Local:     storage.LocalConfig{Dir: dir},
		Aliyun: storage.AliyunConfig{
			Endpoint:        c.Aliyun.Endpoint,
			Bucket:          c.Aliyun.Bucket,
			AccessKeyID:     c.Aliyun.AccessKeyID,
			AccessKeySecret: c.Aliyun.AccessKeySecret,
			Prefix:          c.Aliyun.Prefix,
		},
		Tencent: storage.TencentConfig{
			BucketURL: c.Tencent.BucketURL,
			SecretID:  c.Tencent.SecretID,
			SecretKey: c.Tencent.SecretKey,
			Prefix:    c.Tencent.Prefix,
		},
		Huawei: storage.HuaweiConfig{
			Endpoint:  c.Huawei.Endpoint,
			Bucket:    c.Huawei.Bucket,
			AccessKey: c.Huawei.AccessKey,
			SecretKey: c.Huawei.SecretKey,
			Prefix:    c.Huawei.Prefix,
		},
	}
}

func LoadConfig() (*Config, error) {
	env := strings.ToLower(os.Getenv("APP_ENV"))
	configName := "config"
	if env == "production" {
		configName = "config.prod"
	}

	v := viper.New()
	v.SetConfigName(configName)
	v.SetConfigType("yaml")
	v.AddConfigPath("configs")
	v.AddConfigPath(".")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	bindEnv(v)
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if cfg.JWT.Secret == "" {
		return nil, fmt.Errorf("jwt secret is required")
	}
	cfg.Database = mergeDatabaseConfig(cfg.Database, cfg.MySQL)
	if cfg.Database.DSN == "" {
		return nil, fmt.Errorf("database dsn is required")
	}
	if cfg.Cache.Driver == "" {
		cfg.Cache.Driver = cache.DriverRedis
	}
	if cfg.Storage.Driver == "" {
		cfg.Storage.Driver = storage.DriverLocal
	}
	if cfg.Storage.Local.Dir == "" {
		cfg.Storage.Local.Dir = cfg.Storage.LocalDir
	}
	if cfg.Storage.Local.Dir == "" {
		cfg.Storage.Local.Dir = "data/uploads"
		cfg.Storage.LocalDir = cfg.Storage.Local.Dir
	}
	if cfg.Storage.MaxSizeMB <= 0 {
		cfg.Storage.MaxSizeMB = 10
	}
	if cfg.Captcha.TTL <= 0 {
		cfg.Captcha.TTL = 5 * time.Minute
	}
	if !v.IsSet("captcha.enabled") {
		cfg.Captcha.Enabled = true
	}
	return &cfg, nil
}

func mergeDatabaseConfig(db DatabaseConfig, mysql MySQLConfig) DatabaseConfig {
	if db.Driver == "" {
		db.Driver = DriverMySQL
	}
	db.Driver = normalizeDriver(db.Driver)
	if db.DSN == "" {
		db.DSN = mysql.DSN
	}
	if db.MaxOpenConns == 0 {
		db.MaxOpenConns = mysql.MaxOpenConns
	}
	if db.MaxIdleConns == 0 {
		db.MaxIdleConns = mysql.MaxIdleConns
	}
	if db.ConnMaxLifetime == 0 {
		db.ConnMaxLifetime = mysql.ConnMaxLifetime
	}
	if db.MaxOpenConns == 0 {
		db.MaxOpenConns = 50
	}
	if db.MaxIdleConns == 0 {
		db.MaxIdleConns = 10
	}
	return db
}

func bindEnv(v *viper.Viper) {
	_ = v.BindEnv("app.env", "APP_ENV")
	_ = v.BindEnv("app.http_addr", "HTTP_ADDR")
	_ = v.BindEnv("database.driver", "DATABASE_DRIVER")
	_ = v.BindEnv("database.dsn", "DATABASE_DSN")
	_ = v.BindEnv("mysql.dsn", "MYSQL_DSN")
	_ = v.BindEnv("cache.driver", "CACHE_DRIVER")
	_ = v.BindEnv("redis.addr", "REDIS_ADDR")
	_ = v.BindEnv("redis.password", "REDIS_PASSWORD")
	_ = v.BindEnv("jwt.secret", "JWT_SECRET")
	_ = v.BindEnv("storage.driver", "STORAGE_DRIVER")
	_ = v.BindEnv("storage.local_dir", "STORAGE_LOCAL_DIR")
	_ = v.BindEnv("storage.local.dir", "STORAGE_LOCAL_DIR")
	_ = v.BindEnv("captcha.enabled", "CAPTCHA_ENABLED")
}
