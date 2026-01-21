package wechat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// OfficialAccountClient 微信公众号客户端
type OfficialAccountClient struct {
	AppID     string
	AppSecret string
	client    *http.Client
}

// NewOfficialAccountClient 创建公众号客户端
func NewOfficialAccountClient(appID, appSecret string) *OfficialAccountClient {
	return &OfficialAccountClient{
		AppID:     appID,
		AppSecret: appSecret,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// OAuth2AccessTokenResponse 网页授权 access_token 响应
type OAuth2AccessTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OpenID       string `json:"openid"`
	Scope        string `json:"scope"`
	UnionID      string `json:"unionid,omitempty"`
	ErrCode      int    `json:"errcode"`
	ErrMsg       string `json:"errmsg"`
}

// GetOAuth2AccessToken 通过 code 换取网页授权 access_token
// https://developers.weixin.qq.com/doc/offiaccount/OA_Web_Apps/Wechat_webpage_authorization.html
func (c *OfficialAccountClient) GetOAuth2AccessToken(code string) (*OAuth2AccessTokenResponse, error) {
	if c.AppID == "" || c.AppSecret == "" {
		return nil, errors.New("公众号未配置AppID或AppSecret")
	}

	url := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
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

	var result OAuth2AccessTokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信接口错误: %d - %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// UserInfoResponse 用户信息响应
type UserInfoResponse struct {
	OpenID     string   `json:"openid"`
	Nickname   string   `json:"nickname"`
	Sex        int      `json:"sex"`
	Province   string   `json:"province"`
	City       string   `json:"city"`
	Country    string   `json:"country"`
	HeadImgURL string   `json:"headimgurl"`
	Privilege  []string `json:"privilege"`
	UnionID    string   `json:"unionid,omitempty"`
	ErrCode    int      `json:"errcode"`
	ErrMsg     string   `json:"errmsg"`
}

// GetUserInfo 获取用户信息
func (c *OfficialAccountClient) GetUserInfo(accessToken, openID string) (*UserInfoResponse, error) {
	url := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/userinfo?access_token=%s&openid=%s&lang=zh_CN",
		accessToken, openID,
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

	var result UserInfoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信接口错误: %d - %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// GetOAuth2URL 生成网页授权URL
func (c *OfficialAccountClient) GetOAuth2URL(redirectURI, scope, state string) string {
	return fmt.Sprintf(
		"https://open.weixin.qq.com/connect/oauth2/authorize?appid=%s&redirect_uri=%s&response_type=code&scope=%s&state=%s#wechat_redirect",
		c.AppID, redirectURI, scope, state,
	)
}
