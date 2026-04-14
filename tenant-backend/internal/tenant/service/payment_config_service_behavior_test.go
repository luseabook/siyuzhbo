package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"live-commerce-tenant/internal/config"
	"live-commerce-tenant/pkg/logger"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type mockPaymentConfigDB struct {
	queryRowFn func(ctx context.Context, sql string, args ...any) pgx.Row
	execFn     func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func (m *mockPaymentConfigDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if m.queryRowFn != nil {
		return m.queryRowFn(ctx, sql, args...)
	}
	return mockPaymentConfigRow{err: pgx.ErrNoRows}
}

func (m *mockPaymentConfigDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if m.execFn != nil {
		return m.execFn(ctx, sql, args...)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

type mockPaymentConfigRow struct {
	values []any
	err    error
}

func (r mockPaymentConfigRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(r.values) != len(dest) {
		return fmt.Errorf("got %d values for %d destinations", len(r.values), len(dest))
	}
	for i, target := range dest {
		switch ptr := target.(type) {
		case *string:
			value, ok := r.values[i].(string)
			if !ok {
				return fmt.Errorf("value %d is not string", i)
			}
			*ptr = value
		case *bool:
			value, ok := r.values[i].(bool)
			if !ok {
				return fmt.Errorf("value %d is not bool", i)
			}
			*ptr = value
		default:
			return fmt.Errorf("unsupported destination type %T at index %d", target, i)
		}
	}
	return nil
}

func testPaymentConfigServiceWithConfig(t *testing.T, db paymentConfigDB, cfg *config.Config) *PaymentConfigService {
	t.Helper()
	log, err := logger.NewLogger(cfg.Log)
	if err != nil {
		t.Fatalf("failed to create test logger: %v", err)
	}
	return newPaymentConfigServiceWithDB(db, log, cfg)
}

func testPaymentConfigService(t *testing.T, db paymentConfigDB) *PaymentConfigService {
	t.Helper()
	return testPaymentConfigServiceWithConfig(t, db, &config.Config{
		EncryptionKey: strings.Repeat("k", 32),
		Log: config.LogConfig{Level: "error", Format: "json", OutputPath: "stdout"},
	})
}

func TestGetConfigWithSecretsLoadsWechatFromPreferredMerchant(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		EncryptionKey: strings.Repeat("k", 32),
		Server:        config.ServerConfig{BaseURL: "https://tenant.example.com"},
		Log:           config.LogConfig{Level: "error", Format: "json", OutputPath: "stdout"},
	}
	probeSvc := testPaymentConfigServiceWithConfig(t, &mockPaymentConfigDB{}, cfg)
	encrypted, err := probeSvc.encryptWechatConfig(WechatPayConfig{AppID: "wx-app", MchID: "mch-1", APIKey: "api-key", APIKeyV3: "api-key-v3", SerialNo: "serial-no", PrivateKey: "private-key", Certificate: "certificate", Enabled: true})
	if err != nil {
		t.Fatalf("failed to encrypt WeChat config for test: %v", err)
	}
	var wechatQuery string
	svc := testPaymentConfigServiceWithConfig(t, &mockPaymentConfigDB{queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
		switch {
		case strings.Contains(sql, "FROM tenant_demo.wechat_merchant_accounts"):
			wechatQuery = sql
			return mockPaymentConfigRow{values: []any{encrypted.AppID, encrypted.MchID, encrypted.APIKey, encrypted.APIKeyV3, encrypted.SerialNo, encrypted.PrivateKey, encrypted.Certificate, "", true}}
		case strings.Contains(sql, "FROM tenant_demo.alipay_config"):
			return mockPaymentConfigRow{err: pgx.ErrNoRows}
		case strings.Contains(sql, "FROM tenant_demo.huifu_merchant_accounts"):
			return mockPaymentConfigRow{err: pgx.ErrNoRows}
		default:
			return mockPaymentConfigRow{err: fmt.Errorf("unexpected query: %s", sql)}
		}
	}}, cfg)
	paymentConfig, err := svc.GetConfigWithSecrets(context.Background(), "tenant_demo")
	if err != nil {
		t.Fatalf("GetConfigWithSecrets returned error: %v", err)
	}
	if !strings.Contains(wechatQuery, "WHERE is_deleted = false") || !strings.Contains(wechatQuery, "ORDER BY enabled DESC, weight DESC, created_at ASC") {
		t.Fatalf("unexpected WeChat query: %q", wechatQuery)
	}
	if paymentConfig.Wechat == nil || paymentConfig.Wechat.APIKey != "api-key" || paymentConfig.Wechat.APIKeyV3 != "api-key-v3" || paymentConfig.Wechat.PrivateKey != "private-key" || paymentConfig.Wechat.Certificate != "certificate" {
		t.Fatalf("expected decrypted WeChat config, got %#v", paymentConfig.Wechat)
	}
	if paymentConfig.Wechat.NotifyURL != "https://tenant.example.com/api/v1/payment/wechat/notify" {
		t.Fatalf("expected generated WeChat NotifyURL, got %q", paymentConfig.Wechat.NotifyURL)
	}
}

func TestGetConfigWithSecretsLoadsHuifuFromPreferredMerchant(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		EncryptionKey: strings.Repeat("k", 32),
		Server:        config.ServerConfig{BaseURL: "https://tenant.example.com"},
		Log:           config.LogConfig{Level: "error", Format: "json", OutputPath: "stdout"},
	}
	probeSvc := testPaymentConfigServiceWithConfig(t, &mockPaymentConfigDB{}, cfg)
	encrypted, err := probeSvc.encryptHuifuConfig(HuifuPayConfig{SysID: "sys-1", ProductID: "product-1", HuifuID: "huifu-1", SubAppID: "sub-app-1", PrivateKey: "private-key", PublicKey: "public-key", Enabled: true})
	if err != nil {
		t.Fatalf("failed to encrypt Huifu config for test: %v", err)
	}
	var huifuQuery string
	svc := testPaymentConfigServiceWithConfig(t, &mockPaymentConfigDB{queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
		switch {
		case strings.Contains(sql, "FROM tenant_demo.wechat_merchant_accounts"):
			return mockPaymentConfigRow{err: pgx.ErrNoRows}
		case strings.Contains(sql, "FROM tenant_demo.alipay_config"):
			return mockPaymentConfigRow{err: pgx.ErrNoRows}
		case strings.Contains(sql, "FROM tenant_demo.huifu_merchant_accounts"):
			huifuQuery = sql
			return mockPaymentConfigRow{values: []any{encrypted.SysID, encrypted.ProductID, encrypted.HuifuID, encrypted.PrivateKey, encrypted.PublicKey, "", encrypted.SubAppID, true}}
		default:
			return mockPaymentConfigRow{err: fmt.Errorf("unexpected query: %s", sql)}
		}
	}}, cfg)
	paymentConfig, err := svc.GetConfigWithSecrets(context.Background(), "tenant_demo")
	if err != nil {
		t.Fatalf("GetConfigWithSecrets returned error: %v", err)
	}
	if !strings.Contains(huifuQuery, "WHERE is_deleted = false") || !strings.Contains(huifuQuery, "ORDER BY enabled DESC, weight DESC, created_at ASC") {
		t.Fatalf("unexpected Huifu query: %q", huifuQuery)
	}
	if paymentConfig.Huifu == nil || paymentConfig.Huifu.PrivateKey != "private-key" || paymentConfig.Huifu.PublicKey != "public-key" {
		t.Fatalf("expected decrypted Huifu config, got %#v", paymentConfig.Huifu)
	}
	if paymentConfig.Huifu.NotifyURL != "https://tenant.example.com/api/v1/huifu/notify" {
		t.Fatalf("expected generated Huifu NotifyURL, got %q", paymentConfig.Huifu.NotifyURL)
	}
}

func TestUpdateWechatConfigUpdatesOnlySelectedRecord(t *testing.T) {
	t.Parallel()
	var querySQL, execSQL string
	var execArgs []any
	db := &mockPaymentConfigDB{
		queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
			querySQL = sql
			return mockPaymentConfigRow{values: []any{"wechat-target-id"}}
		},
		execFn: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
			execSQL = sql
			execArgs = append([]any(nil), args...)
			return pgconn.NewCommandTag("UPDATE 1"), nil
		},
	}
	err := testPaymentConfigService(t, db).UpdateWechatConfig(context.Background(), "tenant_demo", WechatPayConfig{AppID: "wx-app", MchID: "mch-1", APIKey: "api-key", APIKeyV3: "api-key-v3", SerialNo: "serial-no", PrivateKey: "private-key", Certificate: "certificate", NotifyURL: "https://example.com/wechat/notify", Enabled: true})
	if err != nil {
		t.Fatalf("UpdateWechatConfig returned error: %v", err)
	}
	if !strings.Contains(querySQL, "FROM tenant_demo.wechat_merchant_accounts") || !strings.Contains(querySQL, "WHERE is_deleted = false") || !strings.Contains(querySQL, "ORDER BY enabled DESC, weight DESC, created_at ASC") {
		t.Fatalf("unexpected WeChat lookup query: %q", querySQL)
	}
	if !strings.Contains(execSQL, "UPDATE tenant_demo.wechat_merchant_accounts") || !strings.Contains(execSQL, "WHERE id = $10") || len(execArgs) != 10 || execArgs[9] != "wechat-target-id" {
		t.Fatalf("unexpected WeChat update call: sql=%q args=%#v", execSQL, execArgs)
	}
}

func TestUpdateAlipayConfigUpdatesOnlySelectedRecord(t *testing.T) {
	t.Parallel()
	var querySQL, execSQL string
	var execArgs []any
	db := &mockPaymentConfigDB{
		queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
			querySQL = sql
			return mockPaymentConfigRow{values: []any{"target-id"}}
		},
		execFn: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
			execSQL = sql
			execArgs = append([]any(nil), args...)
			return pgconn.NewCommandTag("UPDATE 1"), nil
		},
	}
	err := testPaymentConfigService(t, db).UpdateAlipayConfig(context.Background(), "tenant_demo", AlipayConfig{AppID: "app-1", PrivateKey: "private-key", PublicKey: "public-key", AlipayPublicKey: "alipay-public-key", NotifyURL: "https://example.com/notify", ReturnURL: "https://example.com/return", Enabled: true})
	if err != nil {
		t.Fatalf("UpdateAlipayConfig returned error: %v", err)
	}
	if !strings.Contains(querySQL, "FROM tenant_demo.alipay_config") || !strings.Contains(querySQL, "ORDER BY created_at ASC") {
		t.Fatalf("unexpected Alipay lookup query: %q", querySQL)
	}
	if !strings.Contains(execSQL, "UPDATE tenant_demo.alipay_config") || !strings.Contains(execSQL, "WHERE id = $8") || len(execArgs) != 8 || execArgs[7] != "target-id" {
		t.Fatalf("unexpected Alipay update call: sql=%q args=%#v", execSQL, execArgs)
	}
}

func TestUpdateHuifuConfigUpdatesOnlySelectedRecord(t *testing.T) {
	t.Parallel()
	var querySQL, execSQL string
	var execArgs []any
	db := &mockPaymentConfigDB{
		queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
			querySQL = sql
			return mockPaymentConfigRow{values: []any{"huifu-target-id"}}
		},
		execFn: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
			execSQL = sql
			execArgs = append([]any(nil), args...)
			return pgconn.NewCommandTag("UPDATE 1"), nil
		},
	}
	err := testPaymentConfigService(t, db).UpdateHuifuConfig(context.Background(), "tenant_demo", HuifuPayConfig{SysID: "sys-1", ProductID: "product-1", HuifuID: "huifu-1", SubAppID: "sub-app-1", PrivateKey: "private-key", PublicKey: "public-key", NotifyURL: "https://example.com/huifu/notify", Enabled: true})
	if err != nil {
		t.Fatalf("UpdateHuifuConfig returned error: %v", err)
	}
	if !strings.Contains(querySQL, "FROM tenant_demo.huifu_merchant_accounts") || !strings.Contains(querySQL, "WHERE is_deleted = false") || !strings.Contains(querySQL, "ORDER BY enabled DESC, weight DESC, created_at ASC") {
		t.Fatalf("unexpected Huifu lookup query: %q", querySQL)
	}
	if !strings.Contains(execSQL, "UPDATE tenant_demo.huifu_merchant_accounts") || !strings.Contains(execSQL, "WHERE id = $9") || len(execArgs) != 9 || execArgs[8] != "huifu-target-id" {
		t.Fatalf("unexpected Huifu update call: sql=%q args=%#v", execSQL, execArgs)
	}
}

func TestUpdateConfigReturnsQueryFailure(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		run  func(*PaymentConfigService) error
		want string
	}{
		{name: "wechat", run: func(s *PaymentConfigService) error { return s.UpdateWechatConfig(context.Background(), "tenant_demo", WechatPayConfig{}) }, want: "failed to query WeChat merchant account"},
		{name: "alipay", run: func(s *PaymentConfigService) error { return s.UpdateAlipayConfig(context.Background(), "tenant_demo", AlipayConfig{}) }, want: "failed to query Alipay config"},
		{name: "huifu", run: func(s *PaymentConfigService) error { return s.UpdateHuifuConfig(context.Background(), "tenant_demo", HuifuPayConfig{}) }, want: "failed to query Huifu merchant account"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.run(testPaymentConfigService(t, &mockPaymentConfigDB{queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return mockPaymentConfigRow{err: errors.New("query failed")}
			}}))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}
