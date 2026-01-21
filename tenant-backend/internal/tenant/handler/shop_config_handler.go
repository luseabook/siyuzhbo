package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// ShopConfigHandler handles shop configuration requests
type ShopConfigHandler struct {
	service *service.ShopConfigService
}

// NewShopConfigHandler creates a new shop config handler
func NewShopConfigHandler(svc *service.ShopConfigService) *ShopConfigHandler {
	return &ShopConfigHandler{service: svc}
}

// GetConfig returns the shop configuration
// GET /api/v1/operator/shop/config or GET /api/v1/public/shop/config
func (h *ShopConfigHandler) GetConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	config, err := h.service.GetConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get shop config: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": config,
	})
}

// UpdateConfig updates the shop configuration
// PUT /api/v1/operator/shop/config
func (h *ShopConfigHandler) UpdateConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	// 读取原始请求体
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "failed to read request body: " + err.Error(),
		})
	}

	// 先解析为 map 以获取 settings 字段
	var rawData map[string]interface{}
	if err := json.Unmarshal(body, &rawData); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid JSON: " + err.Error(),
		})
	}

	// 解析为 ShopConfig 结构体
	var config service.ShopConfig
	if err := json.Unmarshal(body, &config); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid request: " + err.Error(),
		})
	}

	// 手动处理 settings 字段，确保它被正确序列化为 json.RawMessage
	if settings, ok := rawData["settings"]; ok && settings != nil {
		settingsBytes, err := json.Marshal(settings)
		if err == nil {
			config.Settings = settingsBytes
		}
	}

	if err := h.service.UpdateConfig(c.Request().Context(), tenantSchema, &config); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to update shop config: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "保存成功",
	})
}

// GetCustomerServiceConfig returns customer service configuration for mini program
// GET /api/v1/public/shop/customer-service
// Requirements 21.3: Return corpId and url for wx.openCustomerServiceChat
func (h *ShopConfigHandler) GetCustomerServiceConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	config, err := h.service.GetCustomerServiceConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get customer service config: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": config,
	})
}

// TestMiniProgramConfig tests mini program configuration by calling WeChat API
// POST /api/v1/operator/shop/miniprogram/test
func (h *ShopConfigHandler) TestMiniProgramConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	// 获取小程序配置
	appID, appSecret, err := h.service.GetMiniProgramConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "获取配置失败: " + err.Error(),
		})
	}

	// 检查配置是否完整
	errors := []string{}
	if appID == "" {
		errors = append(errors, "小程序AppID未配置")
	}
	if appSecret == "" {
		errors = append(errors, "小程序AppSecret未配置")
	}

	if len(errors) > 0 {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "配置不完整",
			"errors":  errors,
		})
	}

	// 调用微信接口获取 access_token 来验证配置
	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s", appID, appSecret)
	resp, err := http.Get(url)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "网络请求失败: " + err.Error(),
		})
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
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "解析响应失败: " + err.Error(),
		})
	}

	if result.ErrCode != 0 {
		errMsg := fmt.Sprintf("%d: %s", result.ErrCode, result.ErrMsg)
		detail := ""
		switch result.ErrCode {
		case 40013:
			detail = "AppID无效，请检查AppID是否正确"
		case 40125:
			detail = "AppSecret无效，请检查AppSecret是否正确"
		case 40164:
			detail = "IP未加入白名单，请在微信公众平台添加服务器IP到白名单"
		case 45009:
			detail = "调用次数超限，请稍后再试"
		default:
			detail = errMsg
		}
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "验证失败: " + detail,
			"detail":  errMsg,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "小程序配置验证成功，可正常调用微信接口",
		"detail":  fmt.Sprintf("access_token有效期: %d秒", result.ExpiresIn),
	})
}
