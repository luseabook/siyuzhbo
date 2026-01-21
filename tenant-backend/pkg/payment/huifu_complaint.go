package payment

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"unicode/utf8"
)

// HuifuComplaintClient 汇付客诉API客户端
type HuifuComplaintClient struct {
	client *HuifuClient
}

// NewHuifuComplaintClient 创建汇付客诉API客户端
func NewHuifuComplaintClient(client *HuifuClient) *HuifuComplaintClient {
	return &HuifuComplaintClient{
		client: client,
	}
}

// ========== 请求结构体 ==========

// ComplaintListRequest 查询投诉列表请求
type ComplaintListRequest struct {
	HuifuID          string `json:"huifu_id"`                     // 汇付商户号
	ReqDate          string `json:"req_date"`                     // 请求日期 YYYYMMDD
	ReqSeqID         string `json:"req_seq_id"`                   // 请求流水号
	BeginDate        string `json:"begin_date"`                   // 开始日期 YYYY-MM-DD
	EndDate          string `json:"end_date"`                     // 结束日期 YYYY-MM-DD
	Limit            int    `json:"limit,omitempty"`              // 分页大小，默认10，最大50
	Offset           int    `json:"offset,omitempty"`             // 分页偏移，默认0
	ComplaintID      string `json:"complaint_id,omitempty"`       // 投诉单号（传入则查询单笔详情）
	ComplaintedMchID string `json:"complainted_mchid,omitempty"`  // 被诉商户号
}

// NegotiationHistoryRequest 查询协商历史请求
type NegotiationHistoryRequest struct {
	HuifuID          string `json:"huifu_id"`                     // 汇付商户号
	ComplaintID      string `json:"complaint_id"`                 // 投诉单号
	ComplaintedMchID string `json:"complainted_mchid,omitempty"`  // 被诉商户号
	Limit            int    `json:"limit,omitempty"`              // 分页大小，默认50
	Offset           int    `json:"offset,omitempty"`             // 分页偏移，默认0
}

// ComplaintResponseRequest 回复投诉请求
type ComplaintResponseRequest struct {
	HuifuID          string   `json:"huifu_id"`                   // 汇付商户号
	ComplaintID      string   `json:"complaint_id"`               // 投诉单号
	ComplaintedMchID string   `json:"complainted_mchid"`          // 被诉商户号
	ResponseContent  string   `json:"response_content"`           // 回复内容（200字以内）
	JumpURL          string   `json:"jump_url,omitempty"`         // 跳转链接
	JumpURLText      string   `json:"jump_url_text,omitempty"`    // 跳转链接文案
	ResponseImages   []string `json:"response_images,omitempty"`  // 图片Media ID列表
}


// ComplaintCompleteRequest 标记完成请求
type ComplaintCompleteRequest struct {
	HuifuID          string `json:"huifu_id"`           // 汇付商户号
	ComplaintID      string `json:"complaint_id"`       // 投诉单号
	ComplaintedMchID string `json:"complainted_mchid"`  // 被诉商户号
}

// ImageDownloadRequest 图片下载请求
type ImageDownloadRequest struct {
	HuifuID  string `json:"huifu_id"`  // 汇付商户号
	MediaURL string `json:"media_url"` // 媒体链接
}

// ========== 响应结构体 ==========

// ComplaintListResponse 投诉列表响应
type ComplaintListResponse struct {
	DataList   []ComplaintItem `json:"data_list"`   // 投诉单列表
	TotalCount int             `json:"total_count"` // 记录总数
	Offset     int             `json:"offset"`      // 当前页偏移
	Limit      int             `json:"limit"`       // 当前页大小
}

// ComplaintItem 投诉单详情
type ComplaintItem struct {
	ComplaintID        string               `json:"complaint_id"`          // 投诉单号
	ComplaintTime      string               `json:"complaint_time"`        // 投诉时间
	ComplaintDetail    string               `json:"complaint_detail"`      // 投诉内容
	ComplaintState     string               `json:"complaint_state"`       // 状态: PENDING/PROCESSING/PROCESSED
	PayerPhone         string               `json:"payer_phone"`           // 用户电话(掩码)
	PayerOpenID        string               `json:"payer_openid"`          // 用户OpenID
	ProblemDescription string               `json:"problem_description"`   // 投诉类型描述
	ComplaintedMchID   string               `json:"complainted_mchid"`     // 被诉商户号
	OrderInfo          []ComplaintOrderInfo `json:"order_info"`            // 关联订单信息
	ComplaintMediaList []ComplaintMedia     `json:"complaint_media_list"`  // 投诉图片列表
}

// ComplaintOrderInfo 投诉关联订单信息
type ComplaintOrderInfo struct {
	TransactionID string `json:"transaction_id"` // 微信支付单号
	OutTradeNo    string `json:"out_trade_no"`   // 商户订单号
}

// ComplaintMedia 投诉图片
type ComplaintMedia struct {
	MediaURL string `json:"media_url"` // 图片URL
}

// NegotiationHistoryResponse 协商历史响应
type NegotiationHistoryResponse struct {
	DataList []NegotiationRecord `json:"data_list"` // 协商历史列表
}

// NegotiationRecord 协商记录
type NegotiationRecord struct {
	LogID          string   `json:"log_id"`          // 操作流水号
	OperateTime    string   `json:"operate_time"`    // 操作时间
	Operator       string   `json:"operator"`        // 操作人(用户/商户/平台客服)
	OperateType    string   `json:"operate_type"`    // 操作类型
	OperateDetails string   `json:"operate_details"` // 操作内容
	ImageList      []string `json:"image_list"`      // 图片凭证URL列表
}

// ImageDownloadResponse 图片下载响应
type ImageDownloadResponse struct {
	ImageData string `json:"image_data"` // Base64编码的图片数据
}


// ========== 通用响应结构 ==========

// complaintAPIResponse 汇付客诉API通用响应
type complaintAPIResponse struct {
	Sign string          `json:"sign"`
	Data json.RawMessage `json:"data"`
}

// complaintAPIResponseData 汇付客诉API响应业务数据基础结构
type complaintAPIResponseData struct {
	RespCode string `json:"resp_code"`
	RespDesc string `json:"resp_desc"`
}

// ========== 错误定义 ==========

// ErrResponseContentTooLong 回复内容超长错误
var ErrResponseContentTooLong = fmt.Errorf("response content exceeds 200 characters")

// ErrEmptyResponseContent 回复内容为空错误
var ErrEmptyResponseContent = fmt.Errorf("response content is empty")

// ErrComplaintNotFound 投诉单不存在错误
var ErrComplaintNotFound = fmt.Errorf("complaint not found")

// HuifuAPIError 汇付API错误
type HuifuAPIError struct {
	Code    string
	Message string
}

func (e *HuifuAPIError) Error() string {
	return fmt.Sprintf("huifu api error: %s - %s", e.Code, e.Message)
}

// ========== 通用请求方法 ==========

// doComplaintRequest 执行客诉API请求
func (c *HuifuComplaintClient) doComplaintRequest(ctx context.Context, path string, reqData interface{}) (json.RawMessage, error) {
	// 构建请求体
	dataBytes, err := json.Marshal(reqData)
	if err != nil {
		return nil, fmt.Errorf("marshal request data failed: %w", err)
	}

	// 对data进行排序后签名
	sortedData, err := c.client.sortJSON(dataBytes)
	if err != nil {
		return nil, fmt.Errorf("sort json failed: %w", err)
	}

	sign, err := c.client.sign(sortedData)
	if err != nil {
		return nil, fmt.Errorf("sign failed: %w", err)
	}

	// 构建完整请求
	fullReq := map[string]interface{}{
		"sys_id":     c.client.config.SysID,
		"product_id": c.client.config.ProductID,
		"data":       json.RawMessage(dataBytes),
		"sign":       sign,
	}

	reqBody, err := json.Marshal(fullReq)
	if err != nil {
		return nil, fmt.Errorf("marshal full request failed: %w", err)
	}

	// 发送请求
	url := c.client.baseURL + path
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.client.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	// 解析响应
	var apiResp complaintAPIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w, body: %s", err, string(respBody))
	}

	// 检查业务响应码
	var baseResp complaintAPIResponseData
	if err := json.Unmarshal(apiResp.Data, &baseResp); err != nil {
		return nil, fmt.Errorf("unmarshal response data failed: %w", err)
	}

	if baseResp.RespCode != "00000000" && baseResp.RespCode != "00000100" {
		return nil, &HuifuAPIError{
			Code:    baseResp.RespCode,
			Message: baseResp.RespDesc,
		}
	}

	return apiResp.Data, nil
}

// fillDefaultRequestFields 填充默认请求字段
func (c *HuifuComplaintClient) fillDefaultRequestFields(huifuID *string, reqDate *string, reqSeqID *string) {
	if *huifuID == "" {
		*huifuID = c.client.config.HuifuID
	}
	if *reqDate == "" {
		*reqDate = time.Now().Format("20060102")
	}
	if *reqSeqID == "" {
		*reqSeqID = GenerateReqSeqID()
	}
}


// ========== API方法实现 ==========

// QueryComplaintList 查询投诉列表
// 支持日期范围、分页、投诉单号查询
func (c *HuifuComplaintClient) QueryComplaintList(ctx context.Context, req *ComplaintListRequest) (*ComplaintListResponse, error) {
	// 填充默认值
	c.fillDefaultRequestFields(&req.HuifuID, &req.ReqDate, &req.ReqSeqID)

	// 设置默认分页
	if req.Limit == 0 {
		req.Limit = 10
	}
	if req.Limit > 50 {
		req.Limit = 50
	}

	// 发送请求
	respData, err := c.doComplaintRequest(ctx, "/v2/risk/complaint/list/query", req)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var result ComplaintListResponse
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, fmt.Errorf("unmarshal complaint list response failed: %w", err)
	}

	return &result, nil
}

// QueryNegotiationHistory 查询协商历史
func (c *HuifuComplaintClient) QueryNegotiationHistory(ctx context.Context, req *NegotiationHistoryRequest) (*NegotiationHistoryResponse, error) {
	// 填充默认值
	reqDate := ""
	reqSeqID := ""
	c.fillDefaultRequestFields(&req.HuifuID, &reqDate, &reqSeqID)

	// 设置默认分页
	if req.Limit == 0 {
		req.Limit = 50
	}

	// 构建完整请求（包含req_date和req_seq_id）
	fullReq := map[string]interface{}{
		"huifu_id":     req.HuifuID,
		"complaint_id": req.ComplaintID,
		"req_date":     reqDate,
		"req_seq_id":   reqSeqID,
		"limit":        req.Limit,
		"offset":       req.Offset,
	}
	if req.ComplaintedMchID != "" {
		fullReq["complainted_mchid"] = req.ComplaintedMchID
	}

	// 发送请求
	respData, err := c.doComplaintRequest(ctx, "/v2/risk/complaint/negotiation/history/query", fullReq)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var result NegotiationHistoryResponse
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, fmt.Errorf("unmarshal negotiation history response failed: %w", err)
	}

	return &result, nil
}

// ResponseToComplaint 回复投诉
// 验证回复内容长度（200字以内）
func (c *HuifuComplaintClient) ResponseToComplaint(ctx context.Context, req *ComplaintResponseRequest) error {
	// 验证回复内容
	if err := ValidateResponseContent(req.ResponseContent); err != nil {
		return err
	}

	// 填充默认值
	reqDate := ""
	reqSeqID := ""
	c.fillDefaultRequestFields(&req.HuifuID, &reqDate, &reqSeqID)

	// 构建完整请求
	fullReq := map[string]interface{}{
		"huifu_id":          req.HuifuID,
		"complaint_id":      req.ComplaintID,
		"complainted_mchid": req.ComplaintedMchID,
		"response_content":  req.ResponseContent,
		"req_date":          reqDate,
		"req_seq_id":        reqSeqID,
	}
	if req.JumpURL != "" {
		fullReq["jump_url"] = req.JumpURL
	}
	if req.JumpURLText != "" {
		fullReq["jump_url_text"] = req.JumpURLText
	}
	if len(req.ResponseImages) > 0 {
		fullReq["response_images"] = req.ResponseImages
	}

	// 发送请求
	_, err := c.doComplaintRequest(ctx, "/v2/risk/complaint/response", fullReq)
	return err
}

// CompleteComplaint 标记投诉完成
func (c *HuifuComplaintClient) CompleteComplaint(ctx context.Context, req *ComplaintCompleteRequest) error {
	// 填充默认值
	reqDate := ""
	reqSeqID := ""
	c.fillDefaultRequestFields(&req.HuifuID, &reqDate, &reqSeqID)

	// 构建完整请求
	fullReq := map[string]interface{}{
		"huifu_id":          req.HuifuID,
		"complaint_id":      req.ComplaintID,
		"complainted_mchid": req.ComplaintedMchID,
		"req_date":          reqDate,
		"req_seq_id":        reqSeqID,
	}

	// 发送请求
	_, err := c.doComplaintRequest(ctx, "/v2/risk/complaint/complete", fullReq)
	return err
}

// DownloadImage 下载投诉图片
func (c *HuifuComplaintClient) DownloadImage(ctx context.Context, req *ImageDownloadRequest) ([]byte, error) {
	// 填充默认值
	reqDate := ""
	reqSeqID := ""
	c.fillDefaultRequestFields(&req.HuifuID, &reqDate, &reqSeqID)

	// 构建完整请求
	fullReq := map[string]interface{}{
		"huifu_id":   req.HuifuID,
		"media_url":  req.MediaURL,
		"req_date":   reqDate,
		"req_seq_id": reqSeqID,
	}

	// 发送请求
	respData, err := c.doComplaintRequest(ctx, "/v2/risk/complaint/image/download", fullReq)
	if err != nil {
		return nil, err
	}

	// 解析响应
	var result ImageDownloadResponse
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, fmt.Errorf("unmarshal image download response failed: %w", err)
	}

	// Base64解码图片数据
	imageData, err := base64.StdEncoding.DecodeString(result.ImageData)
	if err != nil {
		return nil, fmt.Errorf("decode image data failed: %w", err)
	}

	return imageData, nil
}

// ValidateResponseContent 验证回复内容
// 返回nil表示验证通过，否则返回错误
func ValidateResponseContent(content string) error {
	if content == "" {
		return ErrEmptyResponseContent
	}
	if utf8.RuneCountInString(content) > 200 {
		return ErrResponseContentTooLong
	}
	return nil
}
