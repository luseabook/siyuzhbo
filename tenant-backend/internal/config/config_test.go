package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigExpandsEnvPlaceholders(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_USER", "live_user")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "live_commerce")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("REDIS_HOST", "127.0.0.1")
	t.Setenv("REDIS_PASSWORD", "redis-secret")
	t.Setenv("JWT_SECRET", "jwt-secret")
	t.Setenv("ENCRYPTION_KEY", "encrypt-key")
	t.Setenv("TENANT_ID", "")
	t.Setenv("TENANT_SECRET_KEY", "")
	t.Setenv("ADMIN_URL", "https://admin.example.com")
	t.Setenv("OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com")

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
	if cfg.Database.SSLMode != "disable" {
		t.Fatalf("database.sslmode = %q, want disable", cfg.Database.SSLMode)
	}
	if cfg.JWT.Secret != "jwt-secret" {
		t.Fatalf("jwt.secret = %q, want jwt-secret", cfg.JWT.Secret)
	}
	if cfg.EncryptionKey != "encrypt-key" {
		t.Fatalf("encryption_key = %q, want encrypt-key", cfg.EncryptionKey)
	}
	if cfg.Admin.URL != "https://admin.example.com" {
		t.Fatalf("admin.url = %q, want https://admin.example.com", cfg.Admin.URL)
	}
	if cfg.TenantID != "" {
		t.Fatalf("tenant_id = %q, want empty string", cfg.TenantID)
	}
	if cfg.OSS.Endpoint != "oss-cn-hangzhou.aliyuncs.com" {
		t.Fatalf("oss.endpoint = %q, want oss-cn-hangzhou.aliyuncs.com", cfg.OSS.Endpoint)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
