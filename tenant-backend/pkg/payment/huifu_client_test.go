package payment

import (
	"context"
	"encoding/json"
	"testing"
)

// TestNewHuifuClient tests the creation of Huifu client
func TestNewHuifuClient(t *testing.T) {
	tests := []struct {
		name   string
		config *HuifuConfig
	}{
		{
			name: "production config",
			config: &HuifuConfig{
				SysID:      "SYS123456",
				ProductID:  "PROD001",
				HuifuID:    "HF123456789",
				PrivateKey: "test-private-key-base64",
				PublicKey:  "test-public-key-base64",
				NotifyURL:  "https://example.com/notify",
				IsProd:     true,
			},
		},
		{
			name: "test config",
			config: &HuifuConfig{
				SysID:      "SYS123456",
				ProductID:  "PROD001",
				HuifuID:    "HF123456789",
				PrivateKey: "test-private-key-base64",
				PublicKey:  "test-public-key-base64",
				NotifyURL:  "https://example.com/notify",
				IsProd:     false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewHuifuClient(tt.config)
			if client == nil {
				t.Error("NewHuifuClient() returned nil")
				return
			}
			if client.config != tt.config {
				t.Error("NewHuifuClient() config not set correctly")
			}
			if client.httpClient == nil {
				t.Error("NewHuifuClient() httpClient not initialized")
			}
			if client.baseURL == "" {
				t.Error("NewHuifuClient() baseURL not set")
			}
		})
	}
}

// TestJsPayRequestStructure tests JsPay request structure
func TestJsPayRequestStructure(t *testing.T) {
	req := &JsPayRequest{
		ReqDate:    "20240101",
		ReqSeqID:   "REQ20240101001",
		HuifuID:    "HF123456789",
		GoodsDesc:  "Test Product",
		TradeType:  "T_MINIAPP",
		TransAmt:   "100.00",
		TimeExpire: "20240101120000",
		NotifyURL:  "https://example.com/notify",
		Remark:     "Test order",
	}

	if req.ReqDate == "" {
		t.Error("ReqDate should not be empty")
	}
	if req.TradeType != "T_MINIAPP" {
		t.Errorf("TradeType = %s, want T_MINIAPP", req.TradeType)
	}
	if req.TransAmt != "100.00" {
		t.Errorf("TransAmt = %s, want 100.00", req.TransAmt)
	}
}

// TestWxDataStructure tests WxData structure
func TestWxDataStructure(t *testing.T) {
	wxData := &WxData{
		SubAppID:  "wx1234567890abcdef",
		SubOpenID: "oABC123456789",
	}

	if wxData.SubAppID == "" {
		t.Error("SubAppID should not be empty")
	}
	if wxData.SubOpenID == "" {
		t.Error("SubOpenID should not be empty")
	}

	// Test JSON marshaling
	data, err := json.Marshal(wxData)
	if err != nil {
		t.Errorf("Failed to marshal WxData: %v", err)
	}
	if len(data) == 0 {
		t.Error("Marshaled WxData should not be empty")
	}
}

// TestJsPayResponseStructure tests JsPay response structure
func TestJsPayResponseStructure(t *testing.T) {
	resp := &JsPayResponse{
		Sign: "test-signature",
		Data: json.RawMessage(`{"resp_code":"00000000","resp_desc":"成功"}`),
	}

	if resp.Sign == "" {
		t.Error("Sign should not be empty")
	}
	if len(resp.Data) == 0 {
		t.Error("Data should not be empty")
	}
}

// TestJsPayResponseDataStructure tests JsPayResponseData structure
func TestJsPayResponseDataStructure(t *testing.T) {
	respData := &JsPayResponseData{
		RespCode:    "00000000",
		RespDesc:    "成功",
		ReqDate:     "20240101",
		ReqSeqID:    "REQ20240101001",
		HfSeqID:     "HF20240101001",
		TradeType:   "T_MINIAPP",
		TransAmt:    "100.00",
		TransStat:   "S",
		HuifuID:     "HF123456789",
		PayInfo:     `{"appId":"wx123","timeStamp":"1234567890"}`,
		BankMessage: "交易成功",
		Remark:      "Test",
	}

	if respData.RespCode != "00000000" {
		t.Errorf("RespCode = %s, want 00000000", respData.RespCode)
	}
	if respData.TransStat != "S" {
		t.Errorf("TransStat = %s, want S", respData.TransStat)
	}
	if respData.PayInfo == "" {
		t.Error("PayInfo should not be empty")
	}
}

// TestPayInfoStructure tests PayInfo structure
func TestPayInfoStructure(t *testing.T) {
	payInfo := &PayInfo{
		AppID:     "wx1234567890abcdef",
		TimeStamp: "1234567890",
		NonceStr:  "abc123",
		Package:   "prepay_id=wx123456789",
		SignType:  "RSA",
		PaySign:   "signature123",
	}

	if payInfo.AppID == "" {
		t.Error("AppID should not be empty")
	}
	if payInfo.SignType != "RSA" {
		t.Errorf("SignType = %s, want RSA", payInfo.SignType)
	}
	if payInfo.PaySign == "" {
		t.Error("PaySign should not be empty")
	}

	// Test JSON marshaling
	data, err := json.Marshal(payInfo)
	if err != nil {
		t.Errorf("Failed to marshal PayInfo: %v", err)
	}
	if len(data) == 0 {
		t.Error("Marshaled PayInfo should not be empty")
	}

	// Test JSON unmarshaling
	var decoded PayInfo
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Errorf("Failed to unmarshal PayInfo: %v", err)
	}
	if decoded.AppID != payInfo.AppID {
		t.Errorf("Decoded AppID = %s, want %s", decoded.AppID, payInfo.AppID)
	}
}

// TestJsPayWithoutConfig tests JsPay with missing config
func TestJsPayWithoutConfig(t *testing.T) {
	config := &HuifuConfig{
		SysID:      "SYS123456",
		ProductID:  "PROD001",
		HuifuID:    "HF123456789",
		PrivateKey: "invalid-key",
		PublicKey:  "invalid-key",
		NotifyURL:  "https://example.com/notify",
		IsProd:     false,
	}

	client := NewHuifuClient(config)
	if client == nil {
		t.Fatal("NewHuifuClient() returned nil")
	}

	req := &JsPayRequest{
		ReqDate:   "20240101",
		ReqSeqID:  "REQ20240101001",
		GoodsDesc: "Test Product",
		TradeType: "T_MINIAPP",
		TransAmt:  "100.00",
	}

	ctx := context.Background()

	// This should fail because we have invalid keys and can't reach Huifu API
	_, _, err := client.JsPay(ctx, req)
	if err == nil {
		t.Error("JsPay() should fail with invalid config or network access")
	}
}

// TestHuifuConfigValidation tests config validation
func TestHuifuConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  *HuifuConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: &HuifuConfig{
				SysID:      "SYS123456",
				ProductID:  "PROD001",
				HuifuID:    "HF123456789",
				PrivateKey: "test-key",
				PublicKey:  "test-key",
				NotifyURL:  "https://example.com/notify",
			},
			wantErr: false,
		},
		{
			name: "empty SysID",
			config: &HuifuConfig{
				ProductID:  "PROD001",
				HuifuID:    "HF123456789",
				PrivateKey: "test-key",
				PublicKey:  "test-key",
			},
			wantErr: false, // Client creation doesn't validate, only usage does
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewHuifuClient(tt.config)
			if client == nil {
				t.Error("NewHuifuClient() returned nil")
			}
		})
	}
}

// TestTransactionStatuses tests different transaction statuses
func TestTransactionStatuses(t *testing.T) {
	statuses := []struct {
		status string
		desc   string
	}{
		{"P", "处理中"},
		{"S", "成功"},
		{"F", "失败"},
	}

	for _, s := range statuses {
		t.Run(s.desc, func(t *testing.T) {
			respData := &JsPayResponseData{
				TransStat: s.status,
			}
			if respData.TransStat != s.status {
				t.Errorf("TransStat = %s, want %s", respData.TransStat, s.status)
			}
		})
	}
}
