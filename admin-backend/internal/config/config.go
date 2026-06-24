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
	EncryptionKey string         `mapstructure:"encryption_key"` // Key for encrypting sensitive data
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // debug, release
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
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Password        string `mapstructure:"password"`
	DB              int    `mapstructure:"db"`
	
	// Connection pool configuration (max 50 connections per Requirements 5.1)
	PoolSize        int    `mapstructure:"pool_size"`         // Maximum number of connections, default 50
	MinIdleConns    int    `mapstructure:"min_idle_conns"`    // Minimum idle connections
	DialTimeout     int    `mapstructure:"dial_timeout"`      // seconds
	ReadTimeout     int    `mapstructure:"read_timeout"`      // seconds
	WriteTimeout    int    `mapstructure:"write_timeout"`     // seconds
	PoolTimeout     int    `mapstructure:"pool_timeout"`      // seconds
	IdleTimeout     int    `mapstructure:"idle_timeout"`      // seconds
	MaxRetries      int    `mapstructure:"max_retries"`
	MinRetryBackoff int    `mapstructure:"min_retry_backoff"` // milliseconds
	MaxRetryBackoff int    `mapstructure:"max_retry_backoff"` // milliseconds
	
	// Sentinel mode configuration (for high availability per Requirements 5.2)
	UseSentinel     bool     `mapstructure:"use_sentinel"`     // Enable Sentinel mode
	MasterName      string   `mapstructure:"master_name"`      // Sentinel master name
	SentinelAddrs   []string `mapstructure:"sentinel_addrs"`   // Sentinel addresses
	SentinelPassword string  `mapstructure:"sentinel_password"` // Sentinel password (if different from Redis password)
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

// LoadConfig loads configuration from file
func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()

	// Environment variable support
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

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
