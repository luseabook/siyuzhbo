package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// WechatOrderService 微信订单信息录入服务
// 用于满足微信小程序"发货信息管理"要求
type WechatOrderService struct {
	db            *database.PostgresPool
	log           *logger.Logger
	shopConfigSvc *ShopConfigService
	// access_token 缓存
	tokenCache sync.Map
}

type tokenCacheItem struct {
	Token     string
	ExpiresAt time.Time
}

// NewWechatOrderService creates a new WechatOrderService
func NewWechatOrderService(db *database.PostgresPool, log *logger.Logger) *WechatOrderService {
	return &WechatOrderService{
		db:            db,
		log:           log,
		shopConfigSvc: NewShopConfigService(db, log),
	}
}

// getAccessToken 获取小程序 access_token（带缓存）
func (s *WechatOrderService) getAccessToken(ctx context.Context, tenantSchema string) (string, error) {
	// 检查缓存
	if cached, ok := s.tokenCache.Load(tenantSchema); ok {
		item := cached.(*tokenCacheItem)
		if time.Now().Before(item.ExpiresAt) {
			return item.Token, nil
		}
	}

	// 获取小程序配置
	appID, appSecret, err := s.shopConfigSvc.GetMiniProgramConfig(ctx, tenantSchema)
	if err != nil {
		return "", fmt.Errorf("获取小程序配置失败: %w", err)
	}
	if appID == "" || appSecret == "" {
		return "", fmt.Errorf("小程序AppID或AppSecret未配置")
	}

	// 调用微信接口获取 access_token
	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s", appID, appSecret)
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("请求access_token失败: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析access_token响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return "", fmt.Errorf("获取access_token失败: %d %s", result.ErrCode, result.ErrMsg)
	}

	// 缓存 token（提前5分钟过期）
	s.tokenCache.Store(tenantSchema, &tokenCacheItem{
		Token:     result.AccessToken,
		ExpiresAt: time.Now().Add(time.Duration(result.ExpiresIn-300) * time.Second),
	})

	return result.AccessToken, nil
}


// UploadShippingInfo 上传发货信息到微信
// 文档: https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/business-capabilities/order-shipping/order-shipping.html
func (s *WechatOrderService) UploadShippingInfo(ctx context.Context, tenantSchema string, req *WechatShippingRequest) error {
	accessToken, err := s.getAccessToken(ctx, tenantSchema)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/sec/order/upload_shipping_info?access_token=%s", accessToken)

	reqBody, _ := json.Marshal(req)
	s.log.Info("上传发货信息到微信", "request", string(reqBody))

	httpResp, err := http.Post(url, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer httpResp.Body.Close()

	body, _ := io.ReadAll(httpResp.Body)
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	s.log.Info("微信发货信息上传结果", "errcode", result.ErrCode, "errmsg", result.ErrMsg)

	if result.ErrCode != 0 {
		return fmt.Errorf("上传发货信息失败: %d %s", result.ErrCode, result.ErrMsg)
	}

	return nil
}

// WechatShippingRequest 发货信息请求
type WechatShippingRequest struct {
	OrderKey        OrderKey        `json:"order_key"`         // 订单标识
	LogisticsType   int             `json:"logistics_type"`    // 物流模式: 1实体物流 2同城配送 3虚拟商品 4用户自提
	DeliveryMode    int             `json:"delivery_mode"`     // 发货模式: 1统一发货 2分拆发货
	ShippingList    []ShippingItem  `json:"shipping_list"`     // 物流信息列表
	UploadTime      string          `json:"upload_time"`       // 上传时间 RFC3339
	Payer           Payer           `json:"payer"`             // 支付者信息
}

// OrderKey 订单标识
type OrderKey struct {
	OrderNumberType int    `json:"order_number_type"` // 订单单号类型: 1微信支付单号 2商户订单号
	TransactionID   string `json:"transaction_id,omitempty"`   // 微信支付单号
	Mchid           string `json:"mchid,omitempty"`            // 商户号
	OutTradeNo      string `json:"out_trade_no,omitempty"`     // 商户订单号
}

// ShippingItem 物流信息
type ShippingItem struct {
	TrackingNo     string        `json:"tracking_no,omitempty"`      // 物流单号
	ExpressCompany string        `json:"express_company,omitempty"`  // 物流公司编码
	ItemDesc       string        `json:"item_desc"`                  // 商品描述
	Contact        *ContactInfo  `json:"contact,omitempty"`          // 联系方式
}

// ContactInfo 联系方式
type ContactInfo struct {
	ConsigneeName   string `json:"consignee_name,omitempty"`   // 收件人
	ConsigneePhone  string `json:"consignee_phone,omitempty"`  // 收件人电话
}

// Payer 支付者信息
type Payer struct {
	OpenID string `json:"openid"` // 用户openid
}

// NotifyConfirmReceive 确认收货通知
func (s *WechatOrderService) NotifyConfirmReceive(ctx context.Context, tenantSchema string, req *WechatConfirmRequest) error {
	accessToken, err := s.getAccessToken(ctx, tenantSchema)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/sec/order/notify_confirm_receive?access_token=%s", accessToken)

	reqBody, _ := json.Marshal(req)
	s.log.Info("通知微信确认收货", "request", string(reqBody))

	httpResp, err := http.Post(url, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer httpResp.Body.Close()

	body, _ := io.ReadAll(httpResp.Body)
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	json.Unmarshal(body, &result)

	s.log.Info("微信确认收货结果", "errcode", result.ErrCode, "errmsg", result.ErrMsg)

	if result.ErrCode != 0 {
		return fmt.Errorf("通知确认收货失败: %d %s", result.ErrCode, result.ErrMsg)
	}

	return nil
}

// WechatConfirmRequest 确认收货请求
type WechatConfirmRequest struct {
	OrderKey     OrderKey `json:"order_key"`      // 订单标识
	ReceivedTime string   `json:"received_time"`  // 收货时间 RFC3339
}
