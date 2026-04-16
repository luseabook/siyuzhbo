package wechat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// accessTokenCache 全局 access_token 缓存
var (
	tokenCache     = make(map[string]*tokenCacheItem)
	tokenCacheLock sync.RWMutex
)

// tokenCacheItem 缓存项
type tokenCacheItem struct {
	AccessToken string
	ExpiresAt   time.Time
}

// MiniProgramClient 微信小程序客户端
type MiniProgramClient struct {
	AppID     string
	AppSecret string
	client    *http.Client
}

// NewMiniProgramClient 创建小程序客户端
func NewMiniProgramClient(appID, appSecret string) *MiniProgramClient {
	return &MiniProgramClient{
		AppID:     appID,
		AppSecret: appSecret,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Code2SessionResponse code2session 接口响应
type Code2SessionResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid,omitempty"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// Code2Session 通过 code 换取 openid 和 session_key
// https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-login/code2Session.html
func (c *MiniProgramClient) Code2Session(code string) (*Code2SessionResponse, error) {
	if c.AppID == "" || c.AppSecret == "" {
		return nil, errors.New("小程序未配置AppID或AppSecret")
	}

	url := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		c.AppID, c.AppSecret, code,
	)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result Code2SessionResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信接口错误: %d - %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// GetPhoneNumberResponse 获取手机号响应
type GetPhoneNumberResponse struct {
	ErrCode   int    `json:"errcode"`
	ErrMsg    string `json:"errmsg"`
	PhoneInfo struct {
		PhoneNumber     string `json:"phoneNumber"`
		PurePhoneNumber string `json:"purePhoneNumber"`
		CountryCode     string `json:"countryCode"`
	} `json:"phone_info"`
}

// GetPhoneNumber 通过 code 获取用户手机号
// https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-info/phone-number/getPhoneNumber.html
func (c *MiniProgramClient) GetPhoneNumber(accessToken, code string) (*GetPhoneNumberResponse, error) {
	url := fmt.Sprintf(
		"https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=%s",
		accessToken,
	)

	reqBody := []byte(fmt.Sprintf(`{"code":"%s"}`, code))

	resp, err := http.Post(url, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result GetPhoneNumberResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信接口错误: %d - %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// AccessTokenResponse access_token 响应
type AccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

// GetAccessToken 获取小程序全局 access_token（带缓存）
// https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/mp-access-token/getAccessToken.html
func (c *MiniProgramClient) GetAccessToken() (*AccessTokenResponse, error) {
	if c.AppID == "" || c.AppSecret == "" {
		return nil, errors.New("小程序未配置AppID或AppSecret")
	}

	// 检查缓存
	cacheKey := c.AppID
	tokenCacheLock.RLock()
	if item, ok := tokenCache[cacheKey]; ok {
		// 提前5分钟刷新，避免临界点问题
		if time.Now().Add(5 * time.Minute).Before(item.ExpiresAt) {
			tokenCacheLock.RUnlock()
			return &AccessTokenResponse{
				AccessToken: item.AccessToken,
				ExpiresIn:   int(time.Until(item.ExpiresAt).Seconds()),
			}, nil
		}
	}
	tokenCacheLock.RUnlock()

	// 缓存不存在或已过期，重新获取
	url := fmt.Sprintf(
		"https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s",
		c.AppID, c.AppSecret,
	)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result AccessTokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		// 如果是 access_token 相关错误，清除缓存
		if result.ErrCode == 40001 || result.ErrCode == 40014 || result.ErrCode == 42001 {
			tokenCacheLock.Lock()
			delete(tokenCache, cacheKey)
			tokenCacheLock.Unlock()
		}
		return nil, fmt.Errorf("微信接口错误: %d - %s", result.ErrCode, result.ErrMsg)
	}

	// 更新缓存
	tokenCacheLock.Lock()
	tokenCache[cacheKey] = &tokenCacheItem{
		AccessToken: result.AccessToken,
		ExpiresAt:   time.Now().Add(time.Duration(result.ExpiresIn) * time.Second),
	}
	tokenCacheLock.Unlock()

	return &result, nil
}

// ClearAccessTokenCache 清除指定 AppID 的 access_token 缓存
// 当配置更新时调用此方法
func ClearAccessTokenCache(appID string) {
	tokenCacheLock.Lock()
	delete(tokenCache, appID)
	tokenCacheLock.Unlock()
}

// ClearAllAccessTokenCache 清除所有 access_token 缓存
func ClearAllAccessTokenCache() {
	tokenCacheLock.Lock()
	tokenCache = make(map[string]*tokenCacheItem)
	tokenCacheLock.Unlock()
}

// GetUnlimitedQRCodeRequest 获取小程序码请求参数
type GetUnlimitedQRCodeRequest struct {
	Scene      string `json:"scene"`                 // 最大32个可见字符
	Page       string `json:"page,omitempty"`        // 页面路径，不能带参数
	CheckPath  bool   `json:"check_path"`            // 是否检查页面是否存在
	EnvVersion string `json:"env_version,omitempty"` // release/trial/develop
	Width      int    `json:"width,omitempty"`       // 二维码宽度，默认430
	AutoColor  bool   `json:"auto_color"`            // 自动配置线条颜色
	LineColor  *struct {
		R int `json:"r"`
		G int `json:"g"`
		B int `json:"b"`
	} `json:"line_color,omitempty"` // 线条颜色
	IsHyaline bool `json:"is_hyaline"` // 是否透明底色
}

// GetUnlimitedQRCode 获取小程序码（无数量限制）
// https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/qrcode-link/qr-code/getUnlimitedQRCode.html
func (c *MiniProgramClient) GetUnlimitedQRCode(accessToken string, req *GetUnlimitedQRCodeRequest) ([]byte, error) {
	url := fmt.Sprintf(
		"https://api.weixin.qq.com/wxa/getwxacodeunlimit?access_token=%s",
		accessToken,
	)

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查是否返回错误JSON
	contentType := resp.Header.Get("Content-Type")
	if contentType == "application/json" || len(body) < 100 {
		var errResp struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if json.Unmarshal(body, &errResp) == nil && errResp.ErrCode != 0 {
			return nil, fmt.Errorf("微信接口错误: %d - %s", errResp.ErrCode, errResp.ErrMsg)
		}
	}

	return body, nil
}

type CommitCodeRequest struct {
	TemplateID  int64  `json:"template_id"`
	ExtJSON     string `json:"ext_json"`
	UserVersion string `json:"user_version"`
	UserDesc    string `json:"user_desc"`
}

type CommonResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

type SubmitAuditRequest struct {
	ItemList    json.RawMessage `json:"item_list"`
	VersionDesc string          `json:"version_desc,omitempty"`
}

type SubmitAuditResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	AuditID int64  `json:"auditid"`
}

type GetAuditStatusResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Status  int    `json:"status"`
	Reason  string `json:"reason"`
}

func (c *MiniProgramClient) CommitCode(accessToken string, req *CommitCodeRequest) (*CommonResponse, error) {
	if req == nil {
		return nil, errors.New("提交代码请求不能为空")
	}
	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/commit?access_token=%s", accessToken)
	var result CommonResponse
	if err := c.postJSON(url, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *MiniProgramClient) SubmitAudit(accessToken string, req *SubmitAuditRequest) (*SubmitAuditResponse, error) {
	if req == nil {
		return nil, errors.New("提交审核请求不能为空")
	}
	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/submit_audit?access_token=%s", accessToken)
	var result SubmitAuditResponse
	if err := c.postJSON(url, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *MiniProgramClient) GetAuditStatus(accessToken, auditID string) (*GetAuditStatusResponse, error) {
	aid, err := strconv.ParseInt(auditID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("审核单号格式错误: %w", err)
	}
	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/get_auditstatus?access_token=%s", accessToken)
	var result GetAuditStatusResponse
	if err := c.postJSON(url, map[string]int64{"auditid": aid}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *MiniProgramClient) Release(accessToken string) (*CommonResponse, error) {
	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/release?access_token=%s", accessToken)
	var result CommonResponse
	if err := c.postJSON(url, map[string]any{}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *MiniProgramClient) postJSON(url string, req any, result any) error {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	errCode, errMsg := extractWechatError(result)
	if errCode != 0 {
		return fmt.Errorf("微信接口错误: %d - %s", errCode, errMsg)
	}
	return nil
}

func extractWechatError(result any) (int, string) {
	b, err := json.Marshal(result)
	if err != nil {
		return -1, ""
	}
	var errResp CommonResponse
	if err := json.Unmarshal(b, &errResp); err != nil {
		return -1, ""
	}
	return errResp.ErrCode, errResp.ErrMsg
}
