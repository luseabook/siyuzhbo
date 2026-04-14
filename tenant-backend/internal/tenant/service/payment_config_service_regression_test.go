package service

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func readPaymentConfigServiceSource(t *testing.T) string {
	t.Helper()

	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve current file path")
	}

	sourcePath := filepath.Join(filepath.Dir(currentFile), "payment_config_service.go")
	content, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("failed to read payment config service source: %v", err)
	}

	return string(content)
}

func functionBlock(t *testing.T, source, funcName, nextFuncName string) string {
	t.Helper()

	start := strings.Index(source, funcName)
	if start == -1 {
		t.Fatalf("failed to find function block: %s", funcName)
	}

	end := len(source)
	if nextFuncName != "" {
		next := strings.Index(source[start:], nextFuncName)
		if next == -1 {
			t.Fatalf("failed to find next function block: %s", nextFuncName)
		}
		end = start + next
	}

	return source[start:end]
}

func TestUpdateAlipayConfigUsesScopedUpdate(t *testing.T) {
	source := readPaymentConfigServiceSource(t)
	block := functionBlock(t, source, "func (s *PaymentConfigService) UpdateAlipayConfig", "func (s *PaymentConfigService) UpdateHuifuConfig")

	checks := []string{
		"SELECT id",
		"FROM %s.alipay_config",
		"ORDER BY created_at ASC",
		"WHERE id = $8",
		"updated_at = NOW()",
	}

	for _, check := range checks {
		if !strings.Contains(block, check) {
			t.Fatalf("UpdateAlipayConfig is missing expected SQL fragment %q", check)
		}
	}

	if strings.Contains(block, "SELECT COUNT(*) FROM %s.alipay_config") {
		t.Fatal("UpdateAlipayConfig should not fall back to COUNT(*) existence checks")
	}
}

func TestGetConfigWithSecretsOrdersAlipayConfigDeterministically(t *testing.T) {
	source := readPaymentConfigServiceSource(t)
	block := functionBlock(t, source, "func (s *PaymentConfigService) GetConfigWithSecrets", "func (s *PaymentConfigService) UpdateWechatConfig")

	requiredSequence := []string{
		"SELECT app_id, private_key, public_key, alipay_public_key, notify_url, return_url, enabled",
		"FROM %s.alipay_config",
		"ORDER BY created_at ASC",
		"LIMIT 1",
	}

	cursor := 0
	for _, fragment := range requiredSequence {
		idx := strings.Index(block[cursor:], fragment)
		if idx == -1 {
			t.Fatalf("GetConfigWithSecrets is missing expected Alipay query fragment %q", fragment)
		}
		cursor += idx + len(fragment)
	}
}
