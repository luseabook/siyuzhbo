package service

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"

	"live-commerce-tenant/pkg/logger"
)

// WxPayConfig holds WeChat Pay configuration
type WxPayConfig struct {
	MchID           string // 商户号
	AppID           string // 应用ID
	APIv3Key        string // API v3 密钥
	SerialNumber    string // 证书序列号
	PrivateKeyPath  string // 私钥文件路径
	PrivateKey      *rsa.PrivateKey
}

// WxPayService handles WeChat Pay operations
type WxPayService struct {
	config *WxPayConfig
	log    *logger.Logger
	client *http.Client
}

// NewWxPayService creates a new WeChat Pay service
func NewWxPayService(config *WxPayConfig, log *logger.Logger) (*WxPayService, error) {
	if config.MchID == "" || config.APIv3Key == "" || config.SerialNumber == "" {
		return nil, errors.New("incomplete WeChat Pay configuration")
	}

	// Load private key
	if config.PrivateKeyPath != "" {
		keyData, err := os.ReadFile(config.PrivateKeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read private key: %w", err)
		}

		block, _ := pem.Decode(keyData)
		if block == nil {
			return nil, errors.New("failed to decode PEM block")
		}

		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			// Try PKCS1
			key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
			if err != nil {
				return nil, fmt.Errorf("failed to parse private key: %w", err)
			}
		}

		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("private key is not RSA key")
		}
		config.PrivateKey = rsaKey
	}

	return &WxPayService{
		config: config,
		log:    log,
		client: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// TransferRequest represents a transfer request
type TransferRequest struct {
	AppID       string `json:"appid"`
	OutBatchNo  string `json:"out_batch_no"`
	BatchName   string `json:"batch_name"`
	BatchRemark string `json:"batch_remark"`
	TotalAmount int    `json:"total_amount"`
	TotalNum    int    `json:"total_num"`
	TransferDetailList []TransferDetail `json:"transfer_detail_list"`
}

// TransferDetail represents a single transfer detail
type TransferDetail struct {
	OutDetailNo    string `json:"out_detail_no"`
	TransferAmount int    `json:"transfer_amount"`
	TransferRemark string `json:"transfer_remark"`
	OpenID         string `json:"openid"`
}

// TransferToWallet transfers money to user's WeChat wallet
func (s *WxPayService) TransferToWallet(ctx context.Context, openID string, amount float64, remark string) error {
	if s.config.PrivateKey == nil {
		return errors.New("private key not configured")
	}

	// Convert amount to cents
	amountCents := int(math.Round(amount * 100))
	if amountCents < 30 {
		return errors.New("minimum transfer amount is 0.30 yuan")
	}

	// Generate batch number
	batchNo := fmt.Sprintf("BATCH%d%d", time.Now().UnixNano(), amountCents)
	detailNo := fmt.Sprintf("DETAIL%d", time.Now().UnixNano())

	req := &TransferRequest{
		AppID:       s.config.AppID,
		OutBatchNo:  batchNo,
		BatchName:   "直播红包",
		BatchRemark: remark,
		TotalAmount: amountCents,
		TotalNum:    1,
		TransferDetailList: []TransferDetail{
			{
				OutDetailNo:    detailNo,
				TransferAmount: amountCents,
				TransferRemark: remark,
				OpenID:         openID,
			},
		},
	}

	return s.doTransfer(ctx, req)
}

// doTransfer executes the transfer API call
func (s *WxPayService) doTransfer(ctx context.Context, req *TransferRequest) error {
	url := "https://api.mch.weixin.qq.com/v3/transfer/batches"

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	// Generate authorization header
	auth, err := s.generateAuth("POST", "/v3/transfer/batches", string(body))
	if err != nil {
		return fmt.Errorf("failed to generate auth: %w", err)
	}
	httpReq.Header.Set("Authorization", auth)

	// Send request
	resp, err := s.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		s.log.Error("WeChat transfer failed", "status", resp.StatusCode, "body", string(respBody))
		return fmt.Errorf("transfer failed: %s", string(respBody))
	}

	s.log.Info("WeChat transfer success", "batch_no", req.OutBatchNo)
	return nil
}

// generateAuth generates the Authorization header for WeChat Pay API v3
func (s *WxPayService) generateAuth(method, url, body string) (string, error) {
	timestamp := time.Now().Unix()
	nonce := s.generateNonce()

	// Build signature string
	signStr := fmt.Sprintf("%s\n%s\n%d\n%s\n%s\n", method, url, timestamp, nonce, body)

	// Sign with RSA-SHA256
	hash := sha256.Sum256([]byte(signStr))
	signature, err := rsa.SignPKCS1v15(rand.Reader, s.config.PrivateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", fmt.Errorf("failed to sign: %w", err)
	}

	signatureB64 := base64.StdEncoding.EncodeToString(signature)

	// Build authorization header
	auth := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%d",serial_no="%s"`,
		s.config.MchID, nonce, signatureB64, timestamp, s.config.SerialNumber)

	return auth, nil
}

// generateNonce generates a random nonce string
func (s *WxPayService) generateNonce() string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 32)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		b[i] = letters[n.Int64()]
	}
	return string(b)
}

// IsConfigured returns whether WeChat Pay is properly configured
func (s *WxPayService) IsConfigured() bool {
	return s.config != nil && s.config.PrivateKey != nil && s.config.MchID != ""
}
