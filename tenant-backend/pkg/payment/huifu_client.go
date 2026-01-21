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
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

// HuifuConfig 汇付天下配置
type HuifuConfig struct {
	SysID       string // 系统号（渠道商/商户的huifu_id）
	ProductID   string // 产品号
	HuifuID     string // 商户号
	PrivateKey  string // 商户私钥（Base64编码）
	PublicKey   string // 汇付公钥（Base64编码，用于验签）
	NotifyURL   string // 异步通知地址
	IsProd      bool   // 是否生产环境
}

// HuifuClient 汇付天下客户端
type HuifuClient struct {
	config     *HuifuConfig
	httpClient *http.Client
	baseURL    string
}

// NewHuifuClient 创建汇付天下客户端
func NewHuifuClient(config *HuifuConfig) *HuifuClient {
	baseURL := "https://api.huifu.com"
	
	return &HuifuClient{
		config:     config,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    baseURL,
	}
}

// JsPayRequest 聚合正扫请求参数
type JsPayRequest struct {
	ReqDate    string `json:"req_date"`     // 请求日期 yyyyMMdd
	ReqSeqID   string `json:"req_seq_id"`   // 请求流水号
	HuifuID    string `json:"huifu_id"`     // 商户号
	GoodsDesc  string `json:"goods_desc"`   // 商品描述
	TradeType  string `json:"trade_type"`   // 交易类型 T_MINIAPP
	TransAmt   string `json:"trans_amt"`    // 交易金额（元）
	TimeExpire string `json:"time_expire,omitempty"` // 交易有效期
	WxData     string `json:"wx_data,omitempty"`     // 微信参数集合
	NotifyURL  string `json:"notify_url,omitempty"`  // 异步通知地址
	Remark     string `json:"remark,omitempty"`      // 备注
}

// WxData 微信参数
type WxData struct {
	SubAppID  string `json:"sub_appid,omitempty"`  // 小程序AppID
	SubOpenID string `json:"sub_openid,omitempty"` // 用户OpenID
}

// JsPayResponse 聚合正扫响应
type JsPayResponse struct {
	Sign string          `json:"sign"`
	Data json.RawMessage `json:"data"`
}

// JsPayResponseData 响应业务数据
type JsPayResponseData struct {
	RespCode    string `json:"resp_code"`
	RespDesc    string `json:"resp_desc"`
	ReqDate     string `json:"req_date"`
	ReqSeqID    string `json:"req_seq_id"`
	HfSeqID     string `json:"hf_seq_id"`
	TradeType   string `json:"trade_type"`
	TransAmt    string `json:"trans_amt"`
	TransStat   string `json:"trans_stat"` // P:处理中、S:成功、F:失败
	HuifuID     string `json:"huifu_id"`
	PayInfo     string `json:"pay_info"` // JSAPI支付返回信息
	BankMessage string `json:"bank_message"`
	Remark      string `json:"remark"`
}

// PayInfo 支付信息（从pay_info解析）
type PayInfo struct {
	AppID     string `json:"appId"`
	TimeStamp string `json:"timeStamp"`
	NonceStr  string `json:"nonceStr"`
	Package   string `json:"package"`
	SignType  string `json:"signType"`
	PaySign   string `json:"paySign"`
}

// JsPay 发起聚合正扫支付
func (c *HuifuClient) JsPay(ctx context.Context, req *JsPayRequest) (*JsPayResponseData, *PayInfo, error) {
	// 设置默认值
	if req.HuifuID == "" {
		req.HuifuID = c.config.HuifuID
	}
	if req.NotifyURL == "" {
		req.NotifyURL = c.config.NotifyURL
	}
	
	// 构建请求体
	dataBytes, err := json.Marshal(req)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal request data failed: %w", err)
	}
	
	// 对data进行排序后签名
	sortedData, err := c.sortJSON(dataBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("sort json failed: %w", err)
	}
	
	sign, err := c.sign(sortedData)
	if err != nil {
		return nil, nil, fmt.Errorf("sign failed: %w", err)
	}
	
	// 构建完整请求
	fullReq := map[string]interface{}{
		"sys_id":     c.config.SysID,
		"product_id": c.config.ProductID,
		"data":       json.RawMessage(dataBytes),
		"sign":       sign,
	}
	
	reqBody, err := json.Marshal(fullReq)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal full request failed: %w", err)
	}
	
	// 发送请求
	url := c.baseURL + "/v3/trade/payment/jspay"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, nil, fmt.Errorf("create request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read response failed: %w", err)
	}
	
	// 解析响应
	var jsPayResp JsPayResponse
	if err := json.Unmarshal(respBody, &jsPayResp); err != nil {
		return nil, nil, fmt.Errorf("unmarshal response failed: %w, body: %s", err, string(respBody))
	}
	
	// 验签（可选，生产环境建议开启）
	// if err := c.verify(jsPayResp.Data, jsPayResp.Sign); err != nil {
	// 	return nil, nil, fmt.Errorf("verify sign failed: %w", err)
	// }
	
	// 解析业务数据
	var respData JsPayResponseData
	if err := json.Unmarshal(jsPayResp.Data, &respData); err != nil {
		return nil, nil, fmt.Errorf("unmarshal response data failed: %w", err)
	}
	
	// 检查业务响应码
	if respData.RespCode != "00000000" && respData.RespCode != "00000100" {
		return &respData, nil, fmt.Errorf("huifu error: %s - %s", respData.RespCode, respData.RespDesc)
	}
	
	// 解析支付信息
	var payInfo *PayInfo
	if respData.PayInfo != "" {
		payInfo = &PayInfo{}
		if err := json.Unmarshal([]byte(respData.PayInfo), payInfo); err != nil {
			return &respData, nil, fmt.Errorf("unmarshal pay_info failed: %w", err)
		}
	}
	
	return &respData, payInfo, nil
}

// sortJSON 对JSON进行字典序排序
func (c *HuifuClient) sortJSON(data []byte) (string, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return "", err
	}
	
	// 获取所有key并排序
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	
	// 按排序后的顺序构建新的map
	sorted := make(map[string]interface{})
	for _, k := range keys {
		v := m[k]
		// 跳过空值
		if v == nil {
			continue
		}
		if s, ok := v.(string); ok && s == "" {
			continue
		}
		sorted[k] = v
	}
	
	result, err := json.Marshal(sorted)
	if err != nil {
		return "", err
	}
	
	return string(result), nil
}

// sign 使用私钥签名 (SHA256WithRSA)
func (c *HuifuClient) sign(data string) (string, error) {
	privateKey, err := c.parsePrivateKey(c.config.PrivateKey)
	if err != nil {
		return "", fmt.Errorf("parse private key failed: %w", err)
	}
	
	hashed := sha256.Sum256([]byte(data))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return "", fmt.Errorf("sign failed: %w", err)
	}
	
	return base64.StdEncoding.EncodeToString(signature), nil
}

// verify 使用汇付公钥验签
func (c *HuifuClient) verify(data []byte, sign string) error {
	publicKey, err := c.parsePublicKey(c.config.PublicKey)
	if err != nil {
		return fmt.Errorf("parse public key failed: %w", err)
	}
	
	// 对data进行排序
	sortedData, err := c.sortJSON(data)
	if err != nil {
		return fmt.Errorf("sort json failed: %w", err)
	}
	
	hashed := sha256.Sum256([]byte(sortedData))
	signBytes, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return fmt.Errorf("decode sign failed: %w", err)
	}
	
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signBytes); err != nil {
		return fmt.Errorf("verify failed: %w", err)
	}
	
	return nil
}

// parsePrivateKey 解析私钥
func (c *HuifuClient) parsePrivateKey(privateKeyBase64 string) (*rsa.PrivateKey, error) {
	// 尝试直接Base64解码
	keyBytes, err := base64.StdEncoding.DecodeString(privateKeyBase64)
	if err != nil {
		// 可能是PEM格式
		block, _ := pem.Decode([]byte(privateKeyBase64))
		if block == nil {
			return nil, errors.New("failed to decode private key")
		}
		keyBytes = block.Bytes
	}
	
	// 尝试PKCS8格式
	key, err := x509.ParsePKCS8PrivateKey(keyBytes)
	if err != nil {
		// 尝试PKCS1格式
		key, err = x509.ParsePKCS1PrivateKey(keyBytes)
		if err != nil {
			return nil, fmt.Errorf("parse private key failed: %w", err)
		}
	}
	
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not RSA private key")
	}
	
	return rsaKey, nil
}

// parsePublicKey 解析公钥
func (c *HuifuClient) parsePublicKey(publicKeyBase64 string) (*rsa.PublicKey, error) {
	// 尝试直接Base64解码
	keyBytes, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil {
		// 可能是PEM格式
		block, _ := pem.Decode([]byte(publicKeyBase64))
		if block == nil {
			return nil, errors.New("failed to decode public key")
		}
		keyBytes = block.Bytes
	}
	
	// 尝试解析
	pub, err := x509.ParsePKIXPublicKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key failed: %w", err)
	}
	
	rsaKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not RSA public key")
	}
	
	return rsaKey, nil
}

// HuifuNotify 汇付异步通知
type HuifuNotify struct {
	RespCode string          `json:"resp_code"`
	RespDesc string          `json:"resp_desc"`
	Sign     string          `json:"sign"`
	RespData json.RawMessage `json:"resp_data"`
}

// HuifuNotifyData 异步通知业务数据
type HuifuNotifyData struct {
	RespCode     string `json:"resp_code"`
	RespDesc     string `json:"resp_desc"`
	HuifuID      string `json:"huifu_id"`
	ReqSeqID     string `json:"req_seq_id"`
	ReqDate      string `json:"req_date"`
	TransType    string `json:"trans_type"`
	HfSeqID      string `json:"hf_seq_id"`
	OutTransID   string `json:"out_trans_id"`
	PartyOrderID string `json:"party_order_id"`
	TransAmt     string `json:"trans_amt"`
	PayAmt       string `json:"pay_amt"`
	EndTime      string `json:"end_time"`
	TransStat    string `json:"trans_stat"` // S:成功、F:失败
	FeeAmount    string `json:"fee_amount"`
	Remark       string `json:"remark"`
}

// ParseNotify 解析异步通知
func (c *HuifuClient) ParseNotify(body []byte) (*HuifuNotifyData, error) {
	var notify HuifuNotify
	if err := json.Unmarshal(body, &notify); err != nil {
		return nil, fmt.Errorf("unmarshal notify failed: %w", err)
	}
	
	// 验签（异步通知不需要排序）
	// if err := c.verifyNotify(notify.RespData, notify.Sign); err != nil {
	// 	return nil, fmt.Errorf("verify notify sign failed: %w", err)
	// }
	
	var data HuifuNotifyData
	if err := json.Unmarshal(notify.RespData, &data); err != nil {
		return nil, fmt.Errorf("unmarshal notify data failed: %w", err)
	}
	
	return &data, nil
}

// verifyNotify 验证异步通知签名（异步通知不需要排序）
func (c *HuifuClient) verifyNotify(data []byte, sign string) error {
	publicKey, err := c.parsePublicKey(c.config.PublicKey)
	if err != nil {
		return fmt.Errorf("parse public key failed: %w", err)
	}
	
	hashed := sha256.Sum256(data)
	signBytes, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return fmt.Errorf("decode sign failed: %w", err)
	}
	
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signBytes); err != nil {
		return fmt.Errorf("verify failed: %w", err)
	}
	
	return nil
}

// HuifuRefundRequest 汇付退款请求参数
type HuifuRefundRequest struct {
	ReqDate     string `json:"req_date"`                        // 请求日期 yyyyMMdd
	ReqSeqID    string `json:"req_seq_id"`                      // 请求流水号（商户退款单号）
	HuifuID     string `json:"huifu_id"`                        // 商户号
	OrgReqDate  string `json:"org_req_date,omitempty"`          // 原交易请求日期
	OrgReqSeqID string `json:"org_req_seq_id,omitempty"`        // 原交易请求流水号
	OrgHfSeqID  string `json:"org_hf_seq_id,omitempty"`         // 原交易汇付全局流水号（可用于定位原交易）
	OrdAmt      string `json:"ord_amt"`                         // 退款金额（元）
	NotifyURL   string `json:"notify_url,omitempty"`            // 异步通知地址
	Remark      string `json:"remark,omitempty"`                // 备注
}

// HuifuRefundResponse 汇付退款响应
type HuifuRefundResponse struct {
	RespCode string          `json:"resp_code"`
	RespDesc string          `json:"resp_desc"`
	Sign     string          `json:"sign"`
	Data     json.RawMessage `json:"data"`
}

// HuifuRefundResponseData 汇付退款响应业务数据
type HuifuRefundResponseData struct {
	SubRespCode string `json:"sub_resp_code"`
	SubRespDesc string `json:"sub_resp_desc"`
	RespCode    string `json:"resp_code"`
	RespDesc    string `json:"resp_desc"`
	ReqDate     string `json:"req_date"`
	ReqSeqID    string `json:"req_seq_id"`
	HfSeqID     string `json:"hf_seq_id"`     // 汇付退款流水号
	OrgHfSeqID  string `json:"org_hf_seq_id"` // 原交易汇付流水号
	OrdAmt      string `json:"ord_amt"`       // 退款金额
	SurplusAmt  string `json:"surplus_amt"`   // 剩余可退金额
	TransStat   string `json:"trans_stat"`    // P:处理中、S:成功、F:失败
	HuifuID     string `json:"huifu_id"`
	BankMessage string `json:"bank_message"`
}

// Refund 发起退款
func (c *HuifuClient) Refund(ctx context.Context, req *HuifuRefundRequest) (*HuifuRefundResponseData, error) {
	// 设置默认值
	if req.HuifuID == "" {
		req.HuifuID = c.config.HuifuID
	}
	if req.NotifyURL == "" {
		req.NotifyURL = c.config.NotifyURL
	}

	// 构建请求体 - V3 格式，data 是 JSON 对象
	dataBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request data failed: %w", err)
	}

	// 对data进行排序后签名
	sortedData, err := c.sortJSON(dataBytes)
	if err != nil {
		return nil, fmt.Errorf("sort json failed: %w", err)
	}

	sign, err := c.sign(sortedData)
	if err != nil {
		return nil, fmt.Errorf("sign failed: %w", err)
	}

	// 构建完整请求 - V3 格式，data 作为 JSON 对象
	fullReq := map[string]interface{}{
		"sys_id":     c.config.SysID,
		"product_id": c.config.ProductID,
		"data":       json.RawMessage(dataBytes), // V3: data 作为 JSON 对象
		"sign":       sign,
	}

	reqBody, err := json.Marshal(fullReq)
	if err != nil {
		return nil, fmt.Errorf("marshal full request failed: %w", err)
	}

	// 发送请求 - 使用 V3 接口路径（和支付一样）
	url := c.baseURL + "/v3/trade/payment/scanpay/refund"
	fmt.Printf("[Huifu Refund] URL: %s\n", url)
	fmt.Printf("[Huifu Refund] Request: %s\n", string(reqBody))

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	fmt.Printf("[Huifu Refund] Response Status: %d\n", resp.StatusCode)
	fmt.Printf("[Huifu Refund] Response Body: %s\n", string(respBody))

	// 检查空响应
	if len(respBody) == 0 {
		return nil, fmt.Errorf("huifu refund API returned empty response, status: %d", resp.StatusCode)
	}

	// 解析响应
	var refundResp HuifuRefundResponse
	if err := json.Unmarshal(respBody, &refundResp); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w, body: %s", err, string(respBody))
	}

	// 检查根级响应码
	if refundResp.RespCode != "" && refundResp.RespCode != "00000000" {
		return nil, fmt.Errorf("huifu refund error: %s - %s", refundResp.RespCode, refundResp.RespDesc)
	}

	// 解析业务数据 - V3 格式，data 是 JSON 对象
	var respData HuifuRefundResponseData
	if len(refundResp.Data) > 0 {
		if err := json.Unmarshal(refundResp.Data, &respData); err != nil {
			return nil, fmt.Errorf("unmarshal response data failed: %w", err)
		}
	}

	// 检查业务响应码
	if respData.SubRespCode != "" && respData.SubRespCode != "00000000" && respData.SubRespCode != "00000100" {
		return &respData, fmt.Errorf("huifu refund error: %s - %s", respData.SubRespCode, respData.SubRespDesc)
	}

	return &respData, nil
}

// alphanumericChars 字母数字字符集，用于生成随机字符
const alphanumericChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// GenerateReqSeqID 生成请求流水号
// 格式：yyyyMMddHHmmss + 6位随机字符（字母数字混合）
// 总长度：20字符（14位时间戳 + 6位随机字符），不超过32字符
func GenerateReqSeqID() string {
	now := time.Now()
	timestamp := now.Format("20060102150405") // 14 characters: yyyyMMddHHmmss

	// Generate 6 random alphanumeric characters
	randomPart := make([]byte, 6)
	for i := 0; i < 6; i++ {
		b := make([]byte, 1)
		rand.Read(b)
		randomPart[i] = alphanumericChars[int(b[0])%len(alphanumericChars)]
	}

	return timestamp + string(randomPart)
}

// GetReqDate 获取请求日期
func GetReqDate() string {
	return time.Now().Format("20060102")
}

// BuildWxData 构建微信参数
func BuildWxData(subAppID, subOpenID string) string {
	wxData := map[string]interface{}{
		"sub_appid":  subAppID,
		"sub_openid": subOpenID,
	}
	data, _ := json.Marshal(wxData)
	return string(data)
}
