package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server        ServerConfig   `mapstructure:"server"`
	Database      DatabaseConfig `mapstructure:"database"`
	Redis         RedisConfig    `mapstructure:"redis"`
	Log           LogConfig      `mapstructure:"log"`
	JWT           JWTConfig      `mapstructure:"jwt"`
	OSS           OSSConfig      `mapstructure:"oss"`
	Admin         AdminConfig    `mapstructure:"admin"`          // 管理端配置
	EncryptionKey string         `mapstructure:"encryption_key"` // Key for encrypting sensitive data
	TenantID      string         `mapstructure:"tenant_id"`      // 租户ID（独立部署时配置）
	SecretKey     string         `mapstructure:"secret_key"`     // 租户密钥
}

// AdminConfig holds admin system configuration
type AdminConfig struct {
	URL               string `mapstructure:"url"`                // 管理端 URL
	HeartbeatInterval int    `mapstructure:"heartbeat_interval"` // 心跳间隔（秒）
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Host          string `mapstructure:"host"`
	Port          string `mapstructure:"port"`
	Mode          string `mapstructure:"mode"`           // debug, release
	EnableCluster bool   `mapstructure:"enable_cluster"` // 启用集群模式（多实例部署）
	InstanceID    string `mapstructure:"instance_id"`    // 实例ID（集群模式下用于区分实例）
	BaseURL       string `mapstructure:"base_url"`       // API服务器完整域名（例如 https://api.example.com）
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DBName       string `mapstructure:"dbname"`
	SSLMode      string `mapstructure:"sslmode"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxLifetime  int    `mapstructure:"max_lifetime"` // seconds
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	// Standalone mode configuration
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`

	// Connection pool configuration (max 50 connections per Requirements 5.1)
	PoolSize        int `mapstructure:"pool_size"`      // Maximum number of connections, default 50
	MinIdleConns    int `mapstructure:"min_idle_conns"` // Minimum idle connections
	DialTimeout     int `mapstructure:"dial_timeout"`   // seconds
	ReadTimeout     int `mapstructure:"read_timeout"`   // seconds
	WriteTimeout    int `mapstructure:"write_timeout"`  // seconds
	PoolTimeout     int `mapstructure:"pool_timeout"`   // seconds
	IdleTimeout     int `mapstructure:"idle_timeout"`   // seconds
	MaxRetries      int `mapstructure:"max_retries"`
	MinRetryBackoff int `mapstructure:"min_retry_backoff"` // milliseconds
	MaxRetryBackoff int `mapstructure:"max_retry_backoff"` // milliseconds

	// Sentinel mode configuration (for high availability per Requirements 5.2)
	UseSentinel      bool     `mapstructure:"use_sentinel"`      // Enable Sentinel mode
	MasterName       string   `mapstructure:"master_name"`       // Sentinel master name
	SentinelAddrs    []string `mapstructure:"sentinel_addrs"`    // Sentinel addresses
	SentinelPassword string   `mapstructure:"sentinel_password"` // Sentinel password (if different from Redis password)
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"` // json, console
	OutputPath string `mapstructure:"output_path"`
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	ExpireTime int    `mapstructure:"expire_time"` // hours
}

// OSSConfig holds Aliyun OSS configuration
type OSSConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	AccessKeySecret string `mapstructure:"access_key_secret"`
	BucketName      string `mapstructure:"bucket_name"`
	BaseURL         string `mapstructure:"base_url"` // CDN or bucket domain for public access
}

// LoadConfig loads configuration from file
func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()

	// Environment variable support
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Bind environment variables explicitly
	v.BindEnv("database.host", "DATABASE_HOST")
	v.BindEnv("database.port", "DATABASE_PORT")
	v.BindEnv("database.user", "DATABASE_USER")
	v.BindEnv("database.password", "DATABASE_PASSWORD")
	v.BindEnv("database.dbname", "DATABASE_DBNAME")
	v.BindEnv("database.sslmode", "DATABASE_SSLMODE")
	v.BindEnv("redis.host", "REDIS_HOST")
	v.BindEnv("redis.port", "REDIS_PORT")
	v.BindEnv("redis.password", "REDIS_PASSWORD")
	v.BindEnv("encryption_key", "ENCRYPTION_KEY")
	v.BindEnv("tenant_id", "TENANT_ID")
	v.BindEnv("secret_key", "TENANT_SECRET_KEY")
	v.BindEnv("admin.url", "ADMIN_URL")

	rawConfig, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	expandedConfig := expandEnvPlaceholders(string(rawConfig))
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader(expandedConfig)); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

var envPlaceholderPattern = regexp.MustCompile(`\$\{([A-Z0-9_]+)(:-([^}]*))?\}`)

func expandEnvPlaceholders(input string) string {
	return envPlaceholderPattern.ReplaceAllStringFunc(input, func(match string) string {
		parts := envPlaceholderPattern.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}

		if value, ok := os.LookupEnv(parts[1]); ok && value != "" {
			return value
		}

		if len(parts) >= 4 {
			return parts[3]
		}

		return ""
	})
}

// GetDSN returns PostgreSQL connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}
