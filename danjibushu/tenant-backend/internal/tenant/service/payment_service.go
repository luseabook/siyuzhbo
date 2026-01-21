package service

import (
	"bytes"
	"context"
	"crypto"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/payment"

	"github.com/google/uuid"
)

// PaymentService handles payment operations
type PaymentService struct {
	db                   *database.PostgresPool
	orderRepo            *repository.OrderRepository
	paymentRepo          *repository.PaymentRepository
	paymentConfigService *PaymentConfigService
	log                  *logger.Logger
}

// NewPaymentService creates a new PaymentService
func NewPaymentService(db *database.PostgresPool, log *logger.Logger) *PaymentService {
	return &PaymentService{
		db:                   db,
		orderRepo:            repository.NewOrderRepository(db),
		paymentRepo:          repository.NewPaymentRepository(db),
		paymentConfigService: NewPaymentConfigService(db, log),
		log:                  log,
	}
}

// Common errors
var (
	ErrPaymentNotFound     = errors.New("payment not found")
	ErrOrderAlreadyPaid    = errors.New("order already paid")
	ErrPaymentFailed       = errors.New("payment failed")
	ErrRefundFailed        = errors.New("refund failed")
	ErrInvalidPaymentState = errors.New("invalid payment state")
	ErrPaymentNotEnabled   = errors.New("payment not enabled")
	ErrPaymentNotConfigured = errors.New("payment not configured")
)

// getWechatConfig 获取微信支付配置
func (s *PaymentService) getWechatConfig(ctx context.Context, tenantID string) (*WechatPayConfig, error) {
	tenantSchema := "tenant_" + tenantID
	config, err := s.paymentConfigService.GetConfig(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if config.Wechat == nil || !config.Wechat.Enabled {
		return nil, ErrPaymentNotEnabled
	}
	if config.Wechat.AppID == "" || config.Wechat.MchID == "" || config.Wechat.APIKey == "" {
		return nil, ErrPaymentNotConfigured
	}
	return config.Wechat, nil
}

// getHuifuConfig 获取汇付天下支付配置
func (s *PaymentService) getHuifuConfig(ctx context.Context, tenantID string) (*HuifuPayConfig, error) {
	tenantSchema := "tenant_" + tenantID
	s.log.Info("getHuifuConfig called", "tenant_id", tenantID, "tenant_schema", tenantSchema)
	
	config, err := s.paymentConfigService.GetConfig(ctx, tenantSchema)
	if err != nil {
		s.log.Error("GetConfig failed", "error", err, "tenant_schema", tenantSchema)
		return nil, err
	}
	
	s.log.Info("GetConfig result", "huifu_nil", config.Huifu == nil, "tenant_schema", tenantSchema)
	
	if config.Huifu == nil {
		s.log.Warn("Huifu config is nil", "tenant_schema", tenantSchema)
		return nil, ErrPaymentNotEnabled
	}
	
	if !config.Huifu.Enabled {
		s.log.Warn("Huifu config is disabled", "tenant_schema", tenantSchema)
		return nil, ErrPaymentNotEnabled
	}
	
	if config.Huifu.SysID == "" || config.Huifu.HuifuID == "" || config.Huifu.PrivateKey == "" {
		s.log.Warn("Huifu config incomplete", "sys_id_empty", config.Huifu.SysID == "", "huifu_id_empty", config.Huifu.HuifuID == "", "private_key_empty", config.Huifu.PrivateKey == "")
		return nil, ErrPaymentNotConfigured
	}
	
	s.log.Info("Huifu config valid", "sys_id", config.Huifu.SysID, "huifu_id", config.Huifu.HuifuID, "sub_appid", config.Huifu.SubAppID)
	return config.Huifu, nil
}

// CreatePayment creates a payment for an order
// Requirements 32.4: Initiate WeChat JSAPI payment
func (s *PaymentService) CreatePayment(ctx context.Context, tenantID string, req *models.CreatePaymentRequest) (*models.WechatJSAPIPaymentResponse, error) {
	s.log.Info("CreatePayment called", "tenant_id", tenantID, "order_id", req.OrderID, "open_id", req.OpenID)
	
	// 优先使用汇付天下支付
	huifuConfig, huifuErr := s.getHuifuConfig(ctx, tenantID)
	if huifuErr == nil && huifuConfig != nil {
		s.log.Info("Using Huifu payment", "tenant_id", tenantID)
		return s.createHuifuPayment(ctx, tenantID, req, huifuConfig)
	}
	s.log.Warn("Huifu config not available, falling back to WeChat", "huifu_error", huifuErr, "tenant_id", tenantID)

	// 回退到微信支付
	wechatConfig, err := s.getWechatConfig(ctx, tenantID)
	if err != nil {
		s.log.Error("Failed to get payment config", "error", err, "huifu_error", huifuErr, "tenant_id", tenantID)
		return nil, fmt.Errorf("支付配置未找到: 汇付(%v), 微信(%v)", huifuErr, err)
	}

	// Get order
	order, err := s.orderRepo.GetByID(ctx, tenantID, req.OrderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	// Check order status
	if order.Status != models.OrderStatusPending {
		return nil, ErrOrderAlreadyPaid
	}

	// Create payment record
	payment := &models.PaymentRecord{
		ID:            uuid.New().String(),
		OrderID:       order.ID,
		OrderNo:       order.OrderNo,
		Amount:        order.PaidAmount,
		PaymentMethod: models.PaymentMethodWechat,
		Status:        models.PaymentStatusPending,
		OpenID:        req.OpenID,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.paymentRepo.Create(ctx, tenantID, payment); err != nil {
		return nil, err
	}

	// Generate WeChat JSAPI payment parameters
	jsapiParams, err := s.generateJSAPIParams(wechatConfig, order.OrderNo, order.PaidAmount, req.OpenID)
	if err != nil {
		return nil, err
	}

	// Update payment with prepay_id
	if err := s.paymentRepo.UpdatePrepayID(ctx, tenantID, payment.ID, jsapiParams.Package); err != nil {
		s.log.Error("Failed to update prepay_id", "error", err)
	}

	s.log.Info("Payment created", "tenant_id", tenantID, "order_id", order.ID, "payment_id", payment.ID)

	return jsapiParams, nil
}

// createHuifuPayment 使用汇付天下创建支付
func (s *PaymentService) createHuifuPayment(ctx context.Context, tenantID string, req *models.CreatePaymentRequest, huifuConfig *HuifuPayConfig) (*models.WechatJSAPIPaymentResponse, error) {
	s.log.Info("createHuifuPayment started", "tenant_id", tenantID, "order_id", req.OrderID, "open_id", req.OpenID)
	
	// Get order
	order, err := s.orderRepo.GetByID(ctx, tenantID, req.OrderID)
	if err != nil {
		s.log.Error("Failed to get order", "error", err, "order_id", req.OrderID)
		return nil, ErrOrderNotFound
	}
	s.log.Info("Order found", "order_no", order.OrderNo, "status", order.Status, "amount", order.PaidAmount)

	// Check order status
	if order.Status != models.OrderStatusPending {
		s.log.Warn("Order not pending", "status", order.Status)
		return nil, ErrOrderAlreadyPaid
	}

	// Create payment record
	paymentRecord := &models.PaymentRecord{
		ID:            uuid.New().String(),
		OrderID:       order.ID,
		OrderNo:       order.OrderNo,
		Amount:        order.PaidAmount,
		PaymentMethod: models.PaymentMethodWechat, // 汇付走微信小程序支付
		Status:        models.PaymentStatusPending,
		OpenID:        req.OpenID,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.paymentRepo.Create(ctx, tenantID, paymentRecord); err != nil {
		s.log.Error("Failed to create payment record", "error", err)
		return nil, err
	}
	s.log.Info("Payment record created", "payment_id", paymentRecord.ID)

	// 创建汇付客户端
	s.log.Info("Creating Huifu client", "sys_id", huifuConfig.SysID, "huifu_id", huifuConfig.HuifuID, "sub_appid", huifuConfig.SubAppID)
	huifuClient := payment.NewHuifuClient(&payment.HuifuConfig{
		SysID:      huifuConfig.SysID,
		ProductID:  huifuConfig.ProductID,
		HuifuID:    huifuConfig.HuifuID,
		PrivateKey: huifuConfig.PrivateKey,
		PublicKey:  huifuConfig.PublicKey,
		NotifyURL:  huifuConfig.NotifyURL,
	})

	// 构建请求
	wxData := payment.BuildWxData(huifuConfig.SubAppID, req.OpenID)
	s.log.Info("Building JsPay request", "wx_data", wxData, "trans_amt", fmt.Sprintf("%.2f", order.PaidAmount), "notify_url", huifuConfig.NotifyURL)
	
	jsPayReq := &payment.JsPayRequest{
		ReqDate:   payment.GetReqDate(),
		ReqSeqID:  payment.GenerateReqSeqID(),
		HuifuID:   huifuConfig.HuifuID,
		GoodsDesc: fmt.Sprintf("订单%s", order.OrderNo),
		TradeType: "T_MINIAPP",
		TransAmt:  fmt.Sprintf("%.2f", order.PaidAmount),
		WxData:    wxData,
		NotifyURL: huifuConfig.NotifyURL,
		Remark:    order.OrderNo,
	}
	s.log.Info("JsPay request built", "req_date", jsPayReq.ReqDate, "req_seq_id", jsPayReq.ReqSeqID, "trade_type", jsPayReq.TradeType)

	// 调用汇付接口
	s.log.Info("Calling Huifu JsPay API...")
	respData, payInfo, err := huifuClient.JsPay(ctx, jsPayReq)
	if err != nil {
		s.log.Error("Huifu JsPay failed", "error", err, "order_no", order.OrderNo, "resp_data", respData)
		return nil, fmt.Errorf("汇付支付失败: %w", err)
	}
	s.log.Info("Huifu JsPay response", "resp_code", respData.RespCode, "resp_desc", respData.RespDesc, "hf_seq_id", respData.HfSeqID, "trans_stat", respData.TransStat)

	// 更新支付记录
	if respData != nil {
		if err := s.paymentRepo.UpdatePrepayID(ctx, tenantID, paymentRecord.ID, respData.HfSeqID); err != nil {
			s.log.Error("Failed to update prepay_id", "error", err)
		}
	}

	s.log.Info("Huifu payment created", "tenant_id", tenantID, "order_id", order.ID, "payment_id", paymentRecord.ID, "hf_seq_id", respData.HfSeqID)

	// 返回小程序支付参数
	if payInfo != nil {
		s.log.Info("Returning pay info", "app_id", payInfo.AppID, "package", payInfo.Package)
		return &models.WechatJSAPIPaymentResponse{
			AppID:     payInfo.AppID,
			TimeStamp: payInfo.TimeStamp,
			NonceStr:  payInfo.NonceStr,
			Package:   payInfo.Package,
			SignType:  payInfo.SignType,
			PaySign:   payInfo.PaySign,
		}, nil
	}

	s.log.Error("Huifu JsPay returned nil payInfo", "resp_data", respData)
	return nil, fmt.Errorf("汇付支付返回数据异常")
}

// generateJSAPIParams generates WeChat JSAPI payment parameters
func (s *PaymentService) generateJSAPIParams(config *WechatPayConfig, orderNo string, amount float64, openID string) (*models.WechatJSAPIPaymentResponse, error) {
	// 调用微信 JSAPI 下单接口获取 prepay_id
	prepayID, err := s.createWechatJSAPIOrder(config, orderNo, amount, openID)
	if err != nil {
		s.log.Error("Failed to create WeChat JSAPI order", "error", err, "order_no", orderNo)
		return nil, fmt.Errorf("微信下单失败: %w", err)
	}

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonceStr := generateNonceStr()
	packageStr := fmt.Sprintf("prepay_id=%s", prepayID)

	// 使用 RSA 签名 (API v3)
	if config.PrivateKey != "" {
		signStr := fmt.Sprintf("%s\n%s\n%s\n%s\n", config.AppID, timestamp, nonceStr, packageStr)
		paySign, err := s.signWithRSA(config.PrivateKey, signStr)
		if err != nil {
			s.log.Error("Failed to sign with RSA", "error", err)
			return nil, fmt.Errorf("签名失败: %w", err)
		}

		return &models.WechatJSAPIPaymentResponse{
			AppID:     config.AppID,
			TimeStamp: timestamp,
			NonceStr:  nonceStr,
			Package:   packageStr,
			SignType:  "RSA",
			PaySign:   paySign,
		}, nil
	}

	// 回退到 MD5 签名 (API v2)
	params := map[string]string{
		"appId":     config.AppID,
		"timeStamp": timestamp,
		"nonceStr":  nonceStr,
		"package":   packageStr,
		"signType":  "MD5",
	}
	paySign := s.generateSign(params, config.APIKey)

	return &models.WechatJSAPIPaymentResponse{
		AppID:     config.AppID,
		TimeStamp: timestamp,
		NonceStr:  nonceStr,
		Package:   packageStr,
		SignType:  "MD5",
		PaySign:   paySign,
	}, nil
}

// createWechatJSAPIOrder 调用微信 JSAPI 下单接口
func (s *PaymentService) createWechatJSAPIOrder(config *WechatPayConfig, orderNo string, amount float64, openID string) (string, error) {
	url := "https://api.mch.weixin.qq.com/v3/pay/transactions/jsapi"

	// 构建请求体
	reqBody := map[string]interface{}{
		"appid":        config.AppID,
		"mchid":        config.MchID,
		"description":  fmt.Sprintf("订单%s", orderNo),
		"out_trade_no": orderNo,
		"notify_url":   config.NotifyURL,
		"amount": map[string]interface{}{
			"total":    int(amount * 100), // 转换为分
			"currency": "CNY",
		},
		"payer": map[string]string{
			"openid": openID,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request failed: %w", err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// 生成 Authorization 头
	auth, err := s.generateWechatAuth(config, "POST", "/v3/pay/transactions/jsapi", string(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("generate auth failed: %w", err)
	}
	req.Header.Set("Authorization", auth)

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("send request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response failed: %w", err)
	}

	s.log.Info("WeChat JSAPI order response", "status", resp.StatusCode, "body", string(respBody))

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("WeChat API error: %s", string(respBody))
	}

	// 解析响应
	var result struct {
		PrepayID string `json:"prepay_id"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("unmarshal response failed: %w", err)
	}

	if result.PrepayID == "" {
		return "", errors.New("prepay_id is empty")
	}

	return result.PrepayID, nil
}

// generateWechatAuth 生成微信支付 API v3 Authorization 头
func (s *PaymentService) generateWechatAuth(config *WechatPayConfig, method, urlPath, body string) (string, error) {
	timestamp := time.Now().Unix()
	nonceStr := generateNonceStr()

	// 构建签名串
	signStr := fmt.Sprintf("%s\n%s\n%d\n%s\n%s\n", method, urlPath, timestamp, nonceStr, body)

	// 使用私钥签名
	signature, err := s.signWithRSA(config.PrivateKey, signStr)
	if err != nil {
		return "", err
	}

	// 构建 Authorization 头
	auth := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%d",serial_no="%s"`,
		config.MchID, nonceStr, signature, timestamp, config.SerialNo)

	return auth, nil
}

// signWithRSA 使用 RSA 私钥签名
func (s *PaymentService) signWithRSA(privateKeyPEM, message string) (string, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return "", errors.New("failed to decode PEM block")
	}

	var privateKey *rsa.PrivateKey
	var err error

	// 尝试 PKCS8 格式
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// 尝试 PKCS1 格式
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return "", fmt.Errorf("failed to parse private key: %w", err)
		}
	} else {
		var ok bool
		privateKey, ok = key.(*rsa.PrivateKey)
		if !ok {
			return "", errors.New("private key is not RSA key")
		}
	}

	// SHA256 哈希
	hash := sha256.Sum256([]byte(message))

	// RSA 签名
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", fmt.Errorf("sign failed: %w", err)
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// generateSign generates MD5 signature for WeChat payment
func (s *PaymentService) generateSign(params map[string]string, apiKey string) string {
	// Sort keys
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build string
	var builder strings.Builder
	for _, k := range keys {
		if params[k] != "" {
			builder.WriteString(k)
			builder.WriteString("=")
			builder.WriteString(params[k])
			builder.WriteString("&")
		}
	}
	builder.WriteString("key=")
	builder.WriteString(apiKey)

	// MD5 hash
	hash := md5.Sum([]byte(builder.String()))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// generateNonceStr generates a random string
func generateNonceStr() string {
	return uuid.New().String()[:32]
}

// HandlePaymentNotify handles WeChat payment callback
// Requirements 32.5: Handle payment callback and update order status
func (s *PaymentService) HandlePaymentNotify(ctx context.Context, tenantID string, notify *models.WechatPaymentNotify) error {
	// Verify notification (in production, verify signature)
	if notify.ReturnCode != "SUCCESS" || notify.ResultCode != "SUCCESS" {
		return ErrPaymentFailed
	}

	// Get order by order number
	order, err := s.orderRepo.GetByOrderNo(ctx, tenantID, notify.OutTradeNo)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check if already paid
	if order.Status != models.OrderStatusPending {
		s.log.Info("Order already processed", "order_no", notify.OutTradeNo)
		return nil
	}

	// Get payment record
	payment, err := s.paymentRepo.GetByOrderID(ctx, tenantID, order.ID)
	if err != nil {
		return ErrPaymentNotFound
	}

	// Update payment record
	now := time.Now()
	payment.TransactionID = notify.TransactionID
	payment.Status = models.PaymentStatusSuccess
	payment.PaidAt = &now
	payment.UpdatedAt = now

	if err := s.paymentRepo.UpdatePaymentSuccess(ctx, tenantID, payment.ID, notify.TransactionID); err != nil {
		return err
	}

	// Update order status
	paidAmount := float64(notify.TotalFee) / 100 // Convert from cents
	if err := s.orderRepo.UpdatePayment(ctx, tenantID, order.ID, string(models.PaymentMethodWechat), notify.TransactionID, paidAmount); err != nil {
		return err
	}

	// Consume stock locks
	if err := s.orderRepo.ConsumeStockLocks(ctx, tenantID, order.ID); err != nil {
		s.log.Error("Failed to consume stock locks", "error", err)
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    order.ID,
		FromStatus: models.OrderStatusPending,
		ToStatus:   models.OrderStatusPaid,
		Remark:     fmt.Sprintf("Payment received, transaction: %s", notify.TransactionID),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Calculate and distribute commission if order has promoter
	if order.PromoterID != "" {
		distributionSvc := NewDistributionService(s.db, s.log)
		if _, err := distributionSvc.CalculateOrderBrokerage(ctx, tenantID, order.ID, order.PaidAmount, order.PromoterID); err != nil {
			s.log.Error("Failed to calculate commission", "error", err, "order_id", order.ID, "promoter_id", order.PromoterID)
		}
	}

	// 上报订单信息到微信（满足小程序发货信息管理要求）
	go s.uploadOrderToWechat(context.Background(), tenantID, order, payment.OpenID)

	s.log.Info("Payment successful", "tenant_id", tenantID, "order_id", order.ID, "transaction_id", notify.TransactionID)

	return nil
}

// GetPaymentByOrderID gets payment record by order ID
func (s *PaymentService) GetPaymentByOrderID(ctx context.Context, tenantID, orderID string) (*models.PaymentRecord, error) {
	return s.paymentRepo.GetByOrderID(ctx, tenantID, orderID)
}

// HandleHuifuNotifyPublic handles Huifu payment callback for public endpoint
// It finds the tenant by querying all tenant schemas for the order
func (s *PaymentService) HandleHuifuNotifyPublic(ctx context.Context, tenantID string, body []byte) error {
	s.log.Info("HandleHuifuNotifyPublic called", "body_length", len(body), "tenant_id", tenantID)

	// 解析通知数据 - 支持 JSON 和 form-urlencoded 两种格式
	var respCode, transStat, remark, reqSeqID, hfSeqID, payAmt string

	bodyStr := string(body)
	
	// 检查是否是 form-urlencoded 格式 (包含 & 和 =)
	if strings.Contains(bodyStr, "&") && strings.Contains(bodyStr, "=") {
		s.log.Info("Parsing as form-urlencoded")
		// 解析 form-urlencoded
		values, err := url.ParseQuery(bodyStr)
		if err != nil {
			s.log.Error("Failed to parse form data", "error", err)
			return fmt.Errorf("parse form data failed: %w", err)
		}
		
		respCode = values.Get("resp_code")
		
		// resp_data 是 JSON 字符串
		respDataStr := values.Get("resp_data")
		if respDataStr != "" {
			var respData struct {
				Remark    string `json:"remark"`
				ReqSeqID  string `json:"req_seq_id"`
				TransStat string `json:"trans_stat"`
				HfSeqID   string `json:"hf_seq_id"`
				PayAmt    string `json:"pay_amt"`
			}
			if err := json.Unmarshal([]byte(respDataStr), &respData); err != nil {
				s.log.Error("Failed to parse resp_data JSON", "error", err, "resp_data", respDataStr)
				return fmt.Errorf("parse resp_data failed: %w", err)
			}
			transStat = respData.TransStat
			remark = respData.Remark
			reqSeqID = respData.ReqSeqID
			hfSeqID = respData.HfSeqID
			payAmt = respData.PayAmt
		}
	} else {
		s.log.Info("Parsing as JSON")
		// 尝试 JSON 解析
		var notifyData struct {
			RespCode string `json:"resp_code"`
			RespData struct {
				Remark    string `json:"remark"`
				ReqSeqID  string `json:"req_seq_id"`
				TransStat string `json:"trans_stat"`
				HfSeqID   string `json:"hf_seq_id"`
				PayAmt    string `json:"pay_amt"`
			} `json:"resp_data"`
		}
		if err := json.Unmarshal(body, &notifyData); err != nil {
			s.log.Error("Failed to parse notify JSON", "error", err)
			return fmt.Errorf("parse notify failed: %w", err)
		}
		respCode = notifyData.RespCode
		transStat = notifyData.RespData.TransStat
		remark = notifyData.RespData.Remark
		reqSeqID = notifyData.RespData.ReqSeqID
		hfSeqID = notifyData.RespData.HfSeqID
		payAmt = notifyData.RespData.PayAmt
	}

	s.log.Info("Huifu notify parsed", "resp_code", respCode, "trans_stat", transStat, "remark", remark, "hf_seq_id", hfSeqID)

	// 检查交易状态
	if transStat != "S" {
		s.log.Info("Huifu payment not success", "trans_stat", transStat)
		return nil
	}

	// 从 remark 获取订单号
	orderNo := remark
	if orderNo == "" {
		orderNo = reqSeqID
	}
	s.log.Info("Looking for order", "order_no", orderNo)

	// 如果没有 tenantID，需要查询所有租户 schema 找到订单
	if tenantID == "" {
		// 查询所有租户 schema
		schemas, err := s.db.Pool().Query(ctx, `
			SELECT schema_name FROM information_schema.schemata 
			WHERE schema_name LIKE 'tenant_%'
		`)
		if err != nil {
			s.log.Error("Failed to list schemas", "error", err)
			return fmt.Errorf("list schemas failed: %w", err)
		}
		defer schemas.Close()

		for schemas.Next() {
			var schemaName string
			if err := schemas.Scan(&schemaName); err != nil {
				continue
			}

			// 尝试在这个 schema 中查找订单
			var orderID string
			err := s.db.Pool().QueryRow(ctx, fmt.Sprintf(`
				SELECT id FROM %s.orders WHERE order_no = $1
			`, schemaName), orderNo).Scan(&orderID)
			if err == nil {
				// 找到订单，提取 tenantID
				tenantID = schemaName[7:] // 去掉 "tenant_" 前缀
				s.log.Info("Found order in schema", "schema", schemaName, "tenant_id", tenantID, "order_id", orderID)
				break
			}
		}
	}

	if tenantID == "" {
		s.log.Error("Could not find tenant for order", "order_no", orderNo)
		return fmt.Errorf("tenant not found for order: %s", orderNo)
	}

	// 直接在这里处理支付成功逻辑，避免再次解析
	return s.processHuifuPaymentSuccess(ctx, tenantID, orderNo, hfSeqID, payAmt)
}

// HandleHuifuNotify handles Huifu payment callback
func (s *PaymentService) HandleHuifuNotify(ctx context.Context, tenantID string, body []byte) error {
	// 获取汇付配置
	huifuConfig, err := s.getHuifuConfig(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("get huifu config failed: %w", err)
	}

	// 创建汇付客户端
	huifuClient := payment.NewHuifuClient(&payment.HuifuConfig{
		SysID:      huifuConfig.SysID,
		ProductID:  huifuConfig.ProductID,
		HuifuID:    huifuConfig.HuifuID,
		PrivateKey: huifuConfig.PrivateKey,
		PublicKey:  huifuConfig.PublicKey,
		NotifyURL:  huifuConfig.NotifyURL,
	})

	// 解析通知
	notifyData, err := huifuClient.ParseNotify(body)
	if err != nil {
		return fmt.Errorf("parse notify failed: %w", err)
	}

	// 检查交易状态
	if notifyData.TransStat != "S" {
		s.log.Info("Huifu payment not success", "trans_stat", notifyData.TransStat, "req_seq_id", notifyData.ReqSeqID)
		return nil
	}

	// 从 remark 获取订单号
	orderNo := notifyData.Remark
	if orderNo == "" {
		orderNo = notifyData.ReqSeqID
	}

	// Get order by order number
	order, err := s.orderRepo.GetByOrderNo(ctx, tenantID, orderNo)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check if already paid
	if order.Status != models.OrderStatusPending {
		s.log.Info("Order already processed", "order_no", orderNo)
		return nil
	}

	// Get payment record
	paymentRecord, err := s.paymentRepo.GetByOrderID(ctx, tenantID, order.ID)
	if err != nil {
		return ErrPaymentNotFound
	}

	// Update payment record
	now := time.Now()
	paymentRecord.TransactionID = notifyData.HfSeqID
	paymentRecord.Status = models.PaymentStatusSuccess
	paymentRecord.PaidAt = &now
	paymentRecord.UpdatedAt = now

	if err := s.paymentRepo.UpdatePaymentSuccess(ctx, tenantID, paymentRecord.ID, notifyData.HfSeqID); err != nil {
		return err
	}

	// Parse amount
	paidAmount := order.PaidAmount
	if notifyData.PayAmt != "" {
		if amt, err := strconv.ParseFloat(notifyData.PayAmt, 64); err == nil {
			paidAmount = amt
		}
	}

	// Update order status
	if err := s.orderRepo.UpdatePayment(ctx, tenantID, order.ID, string(models.PaymentMethodWechat), notifyData.HfSeqID, paidAmount); err != nil {
		return err
	}

	// Consume stock locks
	if err := s.orderRepo.ConsumeStockLocks(ctx, tenantID, order.ID); err != nil {
		s.log.Error("Failed to consume stock locks", "error", err)
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    order.ID,
		FromStatus: models.OrderStatusPending,
		ToStatus:   models.OrderStatusPaid,
		Remark:     fmt.Sprintf("Huifu payment received, transaction: %s", notifyData.HfSeqID),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Calculate and distribute commission if order has promoter
	if order.PromoterID != "" {
		distributionSvc := NewDistributionService(s.db, s.log)
		if _, err := distributionSvc.CalculateOrderBrokerage(ctx, tenantID, order.ID, order.PaidAmount, order.PromoterID); err != nil {
			s.log.Error("Failed to calculate commission", "error", err, "order_id", order.ID, "promoter_id", order.PromoterID)
		}
	}

	// 上报订单信息到微信（满足小程序发货信息管理要求）
	go s.uploadOrderToWechat(context.Background(), tenantID, order, paymentRecord.OpenID)

	s.log.Info("Huifu payment successful", "tenant_id", tenantID, "order_id", order.ID, "transaction_id", notifyData.HfSeqID)

	return nil
}

// processHuifuPaymentSuccess 处理汇付支付成功（已解析好的数据）
func (s *PaymentService) processHuifuPaymentSuccess(ctx context.Context, tenantID, orderNo, hfSeqID, payAmtStr string) error {
	s.log.Info("Processing Huifu payment success", "tenant_id", tenantID, "order_no", orderNo, "hf_seq_id", hfSeqID)

	// Get order by order number
	order, err := s.orderRepo.GetByOrderNo(ctx, tenantID, orderNo)
	if err != nil {
		s.log.Error("Order not found", "order_no", orderNo, "error", err)
		return ErrOrderNotFound
	}

	// Check if already paid
	if order.Status != models.OrderStatusPending {
		s.log.Info("Order already processed", "order_no", orderNo, "status", order.Status)
		return nil
	}

	// Get payment record
	paymentRecord, err := s.paymentRepo.GetByOrderID(ctx, tenantID, order.ID)
	if err != nil {
		s.log.Error("Payment record not found", "order_id", order.ID, "error", err)
		return ErrPaymentNotFound
	}

	// Update payment record
	now := time.Now()
	paymentRecord.TransactionID = hfSeqID
	paymentRecord.Status = models.PaymentStatusSuccess
	paymentRecord.PaidAt = &now
	paymentRecord.UpdatedAt = now

	if err := s.paymentRepo.UpdatePaymentSuccess(ctx, tenantID, paymentRecord.ID, hfSeqID); err != nil {
		s.log.Error("Failed to update payment record", "error", err)
		return err
	}

	// Parse amount
	paidAmount := order.PaidAmount
	if payAmtStr != "" {
		if amt, err := strconv.ParseFloat(payAmtStr, 64); err == nil {
			paidAmount = amt
		}
	}

	// Update order status
	if err := s.orderRepo.UpdatePayment(ctx, tenantID, order.ID, string(models.PaymentMethodWechat), hfSeqID, paidAmount); err != nil {
		s.log.Error("Failed to update order", "error", err)
		return err
	}

	// Consume stock locks
	if err := s.orderRepo.ConsumeStockLocks(ctx, tenantID, order.ID); err != nil {
		s.log.Error("Failed to consume stock locks", "error", err)
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    order.ID,
		FromStatus: models.OrderStatusPending,
		ToStatus:   models.OrderStatusPaid,
		Remark:     fmt.Sprintf("Huifu payment received, transaction: %s", hfSeqID),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Calculate and distribute commission if order has promoter
	if order.PromoterID != "" {
		distributionSvc := NewDistributionService(s.db, s.log)
		if _, err := distributionSvc.CalculateOrderBrokerage(ctx, tenantID, order.ID, order.PaidAmount, order.PromoterID); err != nil {
			s.log.Error("Failed to calculate commission", "error", err, "order_id", order.ID, "promoter_id", order.PromoterID)
		}
	}

	// 上报订单信息到微信（满足小程序发货信息管理要求）
	go s.uploadOrderToWechat(context.Background(), tenantID, order, paymentRecord.OpenID)

	s.log.Info("Huifu payment processed successfully", "tenant_id", tenantID, "order_id", order.ID, "transaction_id", hfSeqID)

	return nil
}

// uploadOrderToWechat 异步上报订单信息到微信
func (s *PaymentService) uploadOrderToWechat(ctx context.Context, tenantID string, order *models.Order, openID string) {
	tenantSchema := "tenant_" + tenantID
	wechatOrderSvc := NewWechatOrderService(s.db, s.log)

	// 获取订单商品描述
	itemDesc := "商品"
	if len(order.Items) > 0 {
		itemDesc = order.Items[0].ProductName
		if len(order.Items) > 1 {
			itemDesc += fmt.Sprintf(" 等%d件商品", len(order.Items))
		}
	}

	// 构建发货信息请求（虚拟发货，表示订单已确认）
	req := &WechatShippingRequest{
		OrderKey: OrderKey{
			OrderNumberType: 2, // 使用商户订单号
			OutTradeNo:      order.OrderNo,
			Mchid:           "", // 汇付模式下不需要
		},
		LogisticsType: 3, // 先标记为虚拟商品（待发货时再更新为实体物流）
		DeliveryMode:  1, // 统一发货
		ShippingList: []ShippingItem{
			{
				ItemDesc: itemDesc,
			},
		},
		UploadTime: time.Now().Format(time.RFC3339),
		Payer: Payer{
			OpenID: openID,
		},
	}

	if err := wechatOrderSvc.UploadShippingInfo(ctx, tenantSchema, req); err != nil {
		s.log.Error("上报订单信息到微信失败", "error", err, "order_id", order.ID)
	} else {
		s.log.Info("上报订单信息到微信成功", "order_id", order.ID)
	}
}
