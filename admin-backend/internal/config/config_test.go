package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigExpandsEnvPlaceholders(t *testing.T) {
	t.Setenv("SERVER_MODE", "release")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_USER", "live_user")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "live_commerce")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("REDIS_HOST", "127.0.0.1")
	t.Setenv("REDIS_PASSWORD", "redis-secret")
	t.Setenv("JWT_SECRET", "jwt-secret")
	t.Setenv("ENCRYPTION_KEY", "encrypt-secret")

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("failed to resolve repo root: %v", err)
	}

	cfg, err := LoadConfig(filepath.Join(root, "config", "config.yaml"))
	if err != nil {
		t.Fatalf("LoadConfig returned error: %v", err)
	}

	if cfg.Database.Host != "127.0.0.1" {
		t.Fatalf("database.host = %q, want 127.0.0.1", cfg.Database.Host)
	}
	if cfg.Database.User != "live_user" {
		t.Fatalf("database.user = %q, want live_user", cfg.Database.User)
	}
	if cfg.Database.Password != "secret" {
		t.Fatalf("database.password = %q, want secret", cfg.Database.Password)
	}
	if cfg.Database.DBName != "live_commerce" {
		t.Fatalf("database.dbname = %q, want live_commerce", cfg.Database.DBName)
	}
	if cfg.Database.SSLMode != "disable" {
		t.Fatalf("database.sslmode = %q, want disable", cfg.Database.SSLMode)
	}
	if cfg.Redis.Password != "redis-secret" {
		t.Fatalf("redis.password = %q, want redis-secret", cfg.Redis.Password)
	}
	if cfg.JWT.Secret != "jwt-secret" {
		t.Fatalf("jwt.secret = %q, want jwt-secret", cfg.JWT.Secret)
	}
	if cfg.EncryptionKey != "encrypt-secret" {
		t.Fatalf("encryption_key = %q, want encrypt-secret", cfg.EncryptionKey)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
