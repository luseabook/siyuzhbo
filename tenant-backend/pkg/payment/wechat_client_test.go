package payment

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"testing"
)

// TestNewWechatPayClient tests the creation of WeChat pay client
func TestNewWechatPayClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *WechatPayConfig
		wantErr bool
	}{
		{
			name: "valid config without private key",
			config: &WechatPayConfig{
				MchID:        "1234567890",
				AppID:        "wx1234567890abcdef",
				APIKeyV3:     "test-api-key-v3",
				CertSerialNo: "1234567890ABCDEF",
				NotifyURL:    "https://example.com/notify",
			},
			wantErr: false,
		},
		{
			name: "valid config with empty private key path",
			config: &WechatPayConfig{
				MchID:          "1234567890",
				AppID:          "wx1234567890abcdef",
				APIKeyV3:       "test-api-key-v3",
				PrivateKeyPath: "",
				CertSerialNo:   "1234567890ABCDEF",
				NotifyURL:      "https://example.com/notify",
			},
			wantErr: false,
		},
		{
			name: "invalid private key path",
			config: &WechatPayConfig{
				MchID:          "1234567890",
				AppID:          "wx1234567890abcdef",
				APIKeyV3:       "test-api-key-v3",
				PrivateKeyPath: "/nonexistent/path/key.pem",
				CertSerialNo:   "1234567890ABCDEF",
				NotifyURL:      "https://example.com/notify",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewWechatPayClient(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewWechatPayClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Error("NewWechatPayClient() returned nil client")
			}
			if !tt.wantErr && client != nil {
				if client.config != tt.config {
					t.Error("NewWechatPayClient() config not set correctly")
				}
				if client.httpClient == nil {
					t.Error("NewWechatPayClient() httpClient not initialized")
				}
			}
		})
	}
}

// TestNewWechatPayClientWithValidPrivateKey tests client creation with valid private key
func TestNewWechatPayClientWithValidPrivateKey(t *testing.T) {
	// Generate a temporary RSA private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}

	// Create temporary key file
	tmpFile, err := os.CreateTemp("", "test-key-*.pem")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write private key to file
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	pemBlock := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	}
	if err := pem.Encode(tmpFile, pemBlock); err != nil {
		t.Fatalf("Failed to encode private key: %v", err)
	}
	tmpFile.Close()

	config := &WechatPayConfig{
		MchID:          "1234567890",
		AppID:          "wx1234567890abcdef",
		APIKeyV3:       "test-api-key-v3",
		PrivateKeyPath: tmpFile.Name(),
		CertSerialNo:   "1234567890ABCDEF",
		NotifyURL:      "https://example.com/notify",
	}

	client, err := NewWechatPayClient(config)
	if err != nil {
		t.Errorf("NewWechatPayClient() with valid key failed: %v", err)
		return
	}

	if client.privateKey == nil {
		t.Error("NewWechatPayClient() privateKey not loaded")
	}
}

// TestRefundRequest tests refund request structure
func TestRefundRequest(t *testing.T) {
	req := &RefundRequest{
		TransactionID: "4200001234567890",
		OutRefundNo:   "REFUND-20240101-001",
		Reason:        "Customer request",
	}
	req.Amount.Refund = 100
	req.Amount.Total = 100
	req.Amount.Currency = "CNY"

	if req.TransactionID == "" {
		t.Error("TransactionID should not be empty")
	}
	if req.Amount.Refund != 100 {
		t.Errorf("Amount.Refund = %d, want 100", req.Amount.Refund)
	}
	if req.Amount.Currency != "CNY" {
		t.Errorf("Amount.Currency = %s, want CNY", req.Amount.Currency)
	}
}

// TestRefundWithoutPrivateKey tests refund without private key
func TestRefundWithoutPrivateKey(t *testing.T) {
	config := &WechatPayConfig{
		MchID:        "1234567890",
		AppID:        "wx1234567890abcdef",
		APIKeyV3:     "test-api-key-v3",
		CertSerialNo: "1234567890ABCDEF",
		NotifyURL:    "https://example.com/notify",
	}

	client, err := NewWechatPayClient(config)
	if err != nil {
		t.Fatalf("NewWechatPayClient() failed: %v", err)
	}

	req := &RefundRequest{
		TransactionID: "4200001234567890",
		OutRefundNo:   "REFUND-20240101-001",
		Reason:        "Test refund",
	}
	req.Amount.Refund = 100
	req.Amount.Total = 100
	req.Amount.Currency = "CNY"

	ctx := context.Background()

	// This should fail because we don't have a valid private key and can't reach WeChat API
	_, err = client.Refund(ctx, req)
	if err == nil {
		t.Error("Refund() should fail without valid private key or network access")
	}
}

// TestGenerateAuthorizationWithoutPrivateKey tests authorization generation without private key
func TestGenerateAuthorizationWithoutPrivateKey(t *testing.T) {
	config := &WechatPayConfig{
		MchID:        "1234567890",
		AppID:        "wx1234567890abcdef",
		APIKeyV3:     "test-api-key-v3",
		CertSerialNo: "1234567890ABCDEF",
		NotifyURL:    "https://example.com/notify",
	}

	client, err := NewWechatPayClient(config)
	if err != nil {
		t.Fatalf("NewWechatPayClient() failed: %v", err)
	}

	body := []byte(`{"test":"data"}`)
	_, err = client.generateAuthorization("POST", "/v3/test", body)
	if err == nil {
		t.Error("generateAuthorization() should fail without private key")
	}
}

// TestSignWithoutPrivateKey tests signing without private key
func TestSignWithoutPrivateKey(t *testing.T) {
	config := &WechatPayConfig{
		MchID:    "1234567890",
		AppID:    "wx1234567890abcdef",
		APIKeyV3: "test-api-key-v3",
	}

	client, err := NewWechatPayClient(config)
	if err != nil {
		t.Fatalf("NewWechatPayClient() failed: %v", err)
	}

	_, err = client.sign("test message")
	if err == nil {
		t.Error("sign() should fail without private key")
	}
}

// TestLoadPrivateKeyInvalidPath tests loading private key with invalid path
func TestLoadPrivateKeyInvalidPath(t *testing.T) {
	_, err := loadPrivateKey("/nonexistent/path/key.pem")
	if err == nil {
		t.Error("loadPrivateKey() should fail with invalid path")
	}
}

// TestLoadPrivateKeyInvalidFormat tests loading private key with invalid format
func TestLoadPrivateKeyInvalidFormat(t *testing.T) {
	// Create temporary file with invalid content
	tmpFile, err := os.CreateTemp("", "invalid-key-*.pem")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write invalid content
	if _, err := tmpFile.WriteString("invalid key content"); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	_, err = loadPrivateKey(tmpFile.Name())
	if err == nil {
		t.Error("loadPrivateKey() should fail with invalid format")
	}
}

// TestRefundResponseStructure tests refund response structure
func TestRefundResponseStructure(t *testing.T) {
	resp := &RefundResponse{
		RefundID:            "50000001234567890",
		OutRefundNo:         "REFUND-20240101-001",
		TransactionID:       "4200001234567890",
		OutTradeNo:          "ORDER-20240101-001",
		Channel:             "ORIGINAL",
		UserReceivedAccount: "招商银行信用卡0403",
		SuccessTime:         "2024-01-01T12:00:00+08:00",
		CreateTime:          "2024-01-01T12:00:00+08:00",
		Status:              "SUCCESS",
	}
	resp.Amount.Total = 100
	resp.Amount.Refund = 100
	resp.Amount.PayerTotal = 100
	resp.Amount.PayerRefund = 100

	if resp.RefundID == "" {
		t.Error("RefundID should not be empty")
	}
	if resp.Status != "SUCCESS" {
		t.Errorf("Status = %s, want SUCCESS", resp.Status)
	}
	if resp.Amount.Refund != 100 {
		t.Errorf("Amount.Refund = %d, want 100", resp.Amount.Refund)
	}
}
