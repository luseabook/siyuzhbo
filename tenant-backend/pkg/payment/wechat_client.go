package payment

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

// WechatPayConfig 微信支付配置
type WechatPayConfig struct {
	MchID           string // 商户号
	AppID           string // 应用ID
	APIKeyV3        string // APIv3密钥
	PrivateKeyPath  string // 商户私钥路径
	CertSerialNo    string // 证书序列号
	NotifyURL       string // 回调地址
}

// WechatPayClient 微信支付客户端
type WechatPayClient struct {
	config     *WechatPayConfig
	privateKey *rsa.PrivateKey
	httpClient *http.Client
}

// NewWechatPayClient 创建微信支付客户端
func NewWechatPayClient(config *WechatPayConfig) (*WechatPayClient, error) {
	client := &WechatPayClient{
		config:     config,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	// 加载私钥
	if config.PrivateKeyPath != "" {
		privateKey, err := loadPrivateKey(config.PrivateKeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load private key: %w", err)
		}
		client.privateKey = privateKey
	}

	return client, nil
}

// RefundRequest 退款请求
type RefundRequest struct {
	TransactionID string `json:"transaction_id"`          // 微信支付订单号
	OutRefundNo   string `json:"out_refund_no"`           // 商户退款单号
	Reason        string `json:"reason,omitempty"`        // 退款原因
	NotifyURL     string `json:"notify_url,omitempty"`    // 退款回调地址
	Amount        struct {
		Refund   int    `json:"refund"`   // 退款金额（分）
		Total    int    `json:"total"`    // 原订单金额（分）
		Currency string `json:"currency"` // 货币类型
	} `json:"amount"`
}

// RefundResponse 退款响应
type RefundResponse struct {
	RefundID      string `json:"refund_id"`       // 微信退款单号
	OutRefundNo   string `json:"out_refund_no"`   // 商户退款单号
	TransactionID string `json:"transaction_id"`  // 微信支付订单号
	OutTradeNo    string `json:"out_trade_no"`    // 商户订单号
	Channel       string `json:"channel"`         // 退款渠道
	UserReceivedAccount string `json:"user_received_account"` // 退款入账账户
	SuccessTime   string `json:"success_time,omitempty"` // 退款成功时间
	CreateTime    string `json:"create_time"`     // 退款创建时间
	Status        string `json:"status"`          // 退款状态
	Amount        struct {
		Total  int `json:"total"`  // 订单金额
		Refund int `json:"refund"` // 退款金额
		PayerTotal  int `json:"payer_total"`  // 用户支付金额
		PayerRefund int `json:"payer_refund"` // 用户退款金额
	} `json:"amount"`
}

// Refund 发起退款
func (c *WechatPayClient) Refund(ctx context.Context, req *RefundRequest) (*RefundResponse, error) {
	url := "https://api.mch.weixin.qq.com/v3/refund/domestic/refunds"

	// 设置回调地址
	if req.NotifyURL == "" {
		req.NotifyURL = c.config.NotifyURL
	}

	// 序列化请求体
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// 创建HTTP请求
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	// 生成签名
	if c.privateKey != nil {
		authorization, err := c.generateAuthorization("POST", "/v3/refund/domestic/refunds", body)
		if err != nil {
			return nil, fmt.Errorf("failed to generate authorization: %w", err)
		}
		httpReq.Header.Set("Authorization", authorization)
	}

	// 发送请求
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return nil, fmt.Errorf("refund failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	// 解析响应
	var refundResp RefundResponse
	if err := json.Unmarshal(respBody, &refundResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &refundResp, nil
}

// generateAuthorization 生成Authorization头
func (c *WechatPayClient) generateAuthorization(method, url string, body []byte) (string, error) {
	timestamp := time.Now().Unix()
	nonceStr := uuid.New().String()[:32]

	// 构建签名串
	message := fmt.Sprintf("%s\n%s\n%d\n%s\n%s\n",
		method, url, timestamp, nonceStr, string(body))

	// 计算签名
	signature, err := c.sign(message)
	if err != nil {
		return "", err
	}

	// 构建Authorization
	authorization := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%d",serial_no="%s"`,
		c.config.MchID, nonceStr, signature, timestamp, c.config.CertSerialNo)

	return authorization, nil
}

// sign 使用私钥签名
func (c *WechatPayClient) sign(message string) (string, error) {
	if c.privateKey == nil {
		return "", fmt.Errorf("private key not loaded")
	}

	hash := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, c.privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", fmt.Errorf("failed to sign: %w", err)
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// loadPrivateKey 加载私钥
func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	keyData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// 尝试PKCS1格式
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
	}

	rsaKey, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("private key is not RSA key")
	}

	return rsaKey, nil
}
