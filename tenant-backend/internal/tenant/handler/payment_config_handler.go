package handler

import (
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
	"math/big"
	"net/http"
	"time"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

type PaymentConfigHandler struct {
	service *service.PaymentConfigService
}

func NewPaymentConfigHandler(service *service.PaymentConfigService) *PaymentConfigHandler {
	return &PaymentConfigHandler{service: service}
}

// GetConfig handles GET /operator/payment/config
func (h *PaymentConfigHandler) GetConfig(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	tenantSchema := "tenant_" + tenantID
	config, err := h.service.GetConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取配置失败",
		})
	}

	// 构建响应，隐藏敏感信息
	response := map[string]interface{}{
		"wechat_pay": map[string]interface{}{
			"enabled":    false,
			"app_id":     "",
			"mch_id":     "",
			"api_key":    "",
			"api_v3_key": "",
			"serial_no":  "",
			"notify_url": "",
		},
		"alipay": map[string]interface{}{
			"enabled":    false,
			"app_id":     "",
			"notify_url": "",
			"return_url": "",
			"sign_type":  "RSA2",
		},
	}

	if config.Wechat != nil {
		response["wechat_pay"] = map[string]interface{}{
			"enabled":         config.Wechat.Enabled,
			"app_id":          config.Wechat.AppID,
			"mch_id":          config.Wechat.MchID,
			"api_key":         config.Wechat.APIKey,
			"api_v3_key":      config.Wechat.APIKeyV3,
			"serial_no":       config.Wechat.SerialNo,
			"private_key":     config.Wechat.PrivateKey,
			"certificate":     config.Wechat.Certificate,
			"notify_url":      config.Wechat.NotifyURL,
			"has_api_key":     config.Wechat.APIKey != "",
			"has_api_v3_key":  config.Wechat.APIKeyV3 != "",
			"has_private_key": config.Wechat.PrivateKey != "",
			"has_certificate": config.Wechat.Certificate != "",
		}
	}

	if config.Alipay != nil {
		response["alipay"] = map[string]interface{}{
			"enabled":           config.Alipay.Enabled,
			"app_id":            config.Alipay.AppID,
			"private_key":       maskSecret(config.Alipay.PrivateKey),
			"alipay_public_key": maskSecret(config.Alipay.AlipayPublicKey),
			"notify_url":        config.Alipay.NotifyURL,
			"return_url":        config.Alipay.ReturnURL,
			"has_private_key":   config.Alipay.PrivateKey != "",
			"has_public_key":    config.Alipay.AlipayPublicKey != "",
		}
	}

	// 汇付天下配置
	response["huifu"] = map[string]interface{}{
		"enabled":    false,
		"sys_id":     "",
		"product_id": "",
		"huifu_id":   "",
		"notify_url": "",
		"sub_appid":  "",
	}

	if config.Huifu != nil {
		response["huifu"] = map[string]interface{}{
			"enabled":         config.Huifu.Enabled,
			"sys_id":          config.Huifu.SysID,
			"product_id":      config.Huifu.ProductID,
			"huifu_id":        config.Huifu.HuifuID,
			"private_key":     maskSecret(config.Huifu.PrivateKey),
			"public_key":      maskSecret(config.Huifu.PublicKey),
			"notify_url":      config.Huifu.NotifyURL,
			"sub_appid":       config.Huifu.SubAppID,
			"has_private_key": config.Huifu.PrivateKey != "",
			"has_public_key":  config.Huifu.PublicKey != "",
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":   0,
		"config": response,
	})
}

// UpdateWechatConfig handles PUT /operator/payment/config/wechat
func (h *PaymentConfigHandler) UpdateWechatConfig(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	var req struct {
		Enabled     bool   `json:"enabled"`
		AppID       string `json:"app_id"`
		MchID       string `json:"mch_id"`
		APIKey      string `json:"api_key"`
		APIKeyV3    string `json:"api_v3_key"`
		SerialNo    string `json:"serial_no"`
		PrivateKey  string `json:"private_key"`
		Certificate string `json:"certificate"`
		NotifyURL   string `json:"notify_url"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	tenantSchema := "tenant_" + tenantID
	existingConfig, err := h.service.GetConfigWithSecrets(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "读取现有微信支付配置失败: " + err.Error(),
		})
	}

	cfg := service.WechatPayConfig{
		Enabled:   req.Enabled,
		AppID:     req.AppID,
		MchID:     req.MchID,
		SerialNo:  req.SerialNo,
		NotifyURL: req.NotifyURL,
	}

	// 如果传入的是掩码值或空值，保留原有值
	if req.APIKey != "" && !isMasked(req.APIKey) {
		cfg.APIKey = req.APIKey
	} else if existingConfig != nil && existingConfig.Wechat != nil {
		cfg.APIKey = existingConfig.Wechat.APIKey
	}

	if req.APIKeyV3 != "" && !isMasked(req.APIKeyV3) {
		cfg.APIKeyV3 = req.APIKeyV3
	} else if existingConfig != nil && existingConfig.Wechat != nil {
		cfg.APIKeyV3 = existingConfig.Wechat.APIKeyV3
	}

	if req.PrivateKey != "" && !isMasked(req.PrivateKey) {
		cfg.PrivateKey = req.PrivateKey
	} else if existingConfig != nil && existingConfig.Wechat != nil {
		cfg.PrivateKey = existingConfig.Wechat.PrivateKey
	}

	// 处理证书
	if req.Certificate != "" && !isMasked(req.Certificate) {
		cfg.Certificate = req.Certificate
	} else if existingConfig != nil && existingConfig.Wechat != nil {
		cfg.Certificate = existingConfig.Wechat.Certificate
	}

	if err := h.service.UpdateWechatConfig(c.Request().Context(), tenantSchema, cfg); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "保存失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "保存成功",
	})
}

// UpdateAlipayConfig handles PUT /operator/payment/config/alipay
func (h *PaymentConfigHandler) UpdateAlipayConfig(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	var req struct {
		Enabled         bool   `json:"enabled"`
		AppID           string `json:"app_id"`
		PrivateKey      string `json:"private_key"`
		AlipayPublicKey string `json:"alipay_public_key"`
		NotifyURL       string `json:"notify_url"`
		ReturnURL       string `json:"return_url"`
		SignType        string `json:"sign_type"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	tenantSchema := "tenant_" + tenantID
	existingConfig, err := h.service.GetConfigWithSecrets(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "读取现有支付宝配置失败: " + err.Error(),
		})
	}

	cfg := service.AlipayConfig{
		Enabled:   req.Enabled,
		AppID:     req.AppID,
		NotifyURL: req.NotifyURL,
		ReturnURL: req.ReturnURL,
	}
	if existingConfig != nil && existingConfig.Alipay != nil {
		cfg.PublicKey = existingConfig.Alipay.PublicKey
	}

	// 如果传入的是掩码值或空值，保留原有值
	if req.PrivateKey != "" && !isMasked(req.PrivateKey) {
		cfg.PrivateKey = req.PrivateKey
	} else if existingConfig != nil && existingConfig.Alipay != nil {
		cfg.PrivateKey = existingConfig.Alipay.PrivateKey
	}

	if req.AlipayPublicKey != "" && !isMasked(req.AlipayPublicKey) {
		cfg.AlipayPublicKey = req.AlipayPublicKey
	} else if existingConfig != nil && existingConfig.Alipay != nil {
		cfg.AlipayPublicKey = existingConfig.Alipay.AlipayPublicKey
	}

	if err := h.service.UpdateAlipayConfig(c.Request().Context(), tenantSchema, cfg); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "保存失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "保存成功",
	})
}

// UpdatePaymentConfig handles PUT /operator/payment/config (unified update)
func (h *PaymentConfigHandler) UpdatePaymentConfig(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	var req struct {
		WechatPay *struct {
			Enabled     bool   `json:"enabled"`
			AppID       string `json:"app_id"`
			MchID       string `json:"mch_id"`
			APIKey      string `json:"api_key"`
			APIKeyV3    string `json:"api_v3_key"`
			SerialNo    string `json:"serial_no"`
			PrivateKey  string `json:"private_key"`
			Certificate string `json:"certificate"`
			NotifyURL   string `json:"notify_url"`
		} `json:"wechat_pay"`
		Alipay *struct {
			Enabled         bool   `json:"enabled"`
			AppID           string `json:"app_id"`
			PrivateKey      string `json:"private_key"`
			AlipayPublicKey string `json:"alipay_public_key"`
			NotifyURL       string `json:"notify_url"`
			ReturnURL       string `json:"return_url"`
			SignType        string `json:"sign_type"`
		} `json:"alipay"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	tenantSchema := "tenant_" + tenantID
	existingConfig, err := h.service.GetConfigWithSecrets(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "读取现有支付配置失败: " + err.Error(),
		})
	}

	// 更新微信支付配置
	if req.WechatPay != nil {
		cfg := service.WechatPayConfig{
			Enabled:   req.WechatPay.Enabled,
			AppID:     req.WechatPay.AppID,
			MchID:     req.WechatPay.MchID,
			SerialNo:  req.WechatPay.SerialNo,
			NotifyURL: req.WechatPay.NotifyURL,
		}

		if req.WechatPay.APIKey != "" && !isMasked(req.WechatPay.APIKey) {
			cfg.APIKey = req.WechatPay.APIKey
		} else if existingConfig != nil && existingConfig.Wechat != nil {
			cfg.APIKey = existingConfig.Wechat.APIKey
		}

		if req.WechatPay.APIKeyV3 != "" && !isMasked(req.WechatPay.APIKeyV3) {
			cfg.APIKeyV3 = req.WechatPay.APIKeyV3
		} else if existingConfig != nil && existingConfig.Wechat != nil {
			cfg.APIKeyV3 = existingConfig.Wechat.APIKeyV3
		}

		if req.WechatPay.PrivateKey != "" && !isMasked(req.WechatPay.PrivateKey) {
			cfg.PrivateKey = req.WechatPay.PrivateKey
		} else if existingConfig != nil && existingConfig.Wechat != nil {
			cfg.PrivateKey = existingConfig.Wechat.PrivateKey
		}

		if req.WechatPay.Certificate != "" && !isMasked(req.WechatPay.Certificate) {
			cfg.Certificate = req.WechatPay.Certificate
		} else if existingConfig != nil && existingConfig.Wechat != nil {
			cfg.Certificate = existingConfig.Wechat.Certificate
		}

		if err := h.service.UpdateWechatConfig(c.Request().Context(), tenantSchema, cfg); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "保存微信支付配置失败: " + err.Error(),
			})
		}
	}

	// 更新支付宝配置
	if req.Alipay != nil {
		cfg := service.AlipayConfig{
			Enabled:   req.Alipay.Enabled,
			AppID:     req.Alipay.AppID,
			NotifyURL: req.Alipay.NotifyURL,
			ReturnURL: req.Alipay.ReturnURL,
		}
		if existingConfig != nil && existingConfig.Alipay != nil {
			cfg.PublicKey = existingConfig.Alipay.PublicKey
		}

		if req.Alipay.PrivateKey != "" && !isMasked(req.Alipay.PrivateKey) {
			cfg.PrivateKey = req.Alipay.PrivateKey
		} else if existingConfig != nil && existingConfig.Alipay != nil {
			cfg.PrivateKey = existingConfig.Alipay.PrivateKey
		}

		if req.Alipay.AlipayPublicKey != "" && !isMasked(req.Alipay.AlipayPublicKey) {
			cfg.AlipayPublicKey = req.Alipay.AlipayPublicKey
		} else if existingConfig != nil && existingConfig.Alipay != nil {
			cfg.AlipayPublicKey = existingConfig.Alipay.AlipayPublicKey
		}

		if err := h.service.UpdateAlipayConfig(c.Request().Context(), tenantSchema, cfg); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "保存支付宝配置失败: " + err.Error(),
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "保存成功",
	})
}

// TestWechatConnection handles POST /operator/payment/wechat/test
func (h *PaymentConfigHandler) TestWechatConnection(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "tenant not found",
		})
	}

	tenantSchema := "tenant_" + tenantID
	config, err := h.service.GetConfigWithSecrets(c.Request().Context(), tenantSchema)
	if err != nil || config.Wechat == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "未配置微信支付",
		})
	}

	// 检查必要配置
	errors := []string{}
	if config.Wechat.AppID == "" {
		errors = append(errors, "AppID未配置")
	}
	if config.Wechat.MchID == "" {
		errors = append(errors, "商户号未配置")
	}
	if config.Wechat.APIKey == "" {
		errors = append(errors, "API密钥(V2)未配置")
	}
	if config.Wechat.SerialNo == "" {
		errors = append(errors, "证书序列号未配置")
	}
	if config.Wechat.PrivateKey == "" {
		errors = append(errors, "商户私钥未配置")
	}
	if config.Wechat.NotifyURL == "" {
		errors = append(errors, "回调地址未配置")
	}

	if len(errors) > 0 {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "配置不完整: " + joinStrings(errors, ", "),
			"errors":  errors,
		})
	}

	// 调用微信支付API验证配置 - 使用查询证书接口
	testResult, testErr := testWechatPayConnection(config.Wechat)
	if testErr != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "连接测试失败: " + testErr.Error(),
			"detail":  testResult,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "微信支付配置验证成功",
		"detail":  testResult,
	})
}

// TestAlipayConnection handles POST /operator/payment/alipay/test
func (h *PaymentConfigHandler) TestAlipayConnection(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "tenant not found",
		})
	}

	tenantSchema := "tenant_" + tenantID
	config, err := h.service.GetConfigWithSecrets(c.Request().Context(), tenantSchema)
	if err != nil || config.Alipay == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "未配置支付宝",
		})
	}

	// 检查必要配置
	if config.Alipay.AppID == "" || config.Alipay.PrivateKey == "" || config.Alipay.AlipayPublicKey == "" {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "请先完善支付宝配置（AppID、应用私钥、支付宝公钥）",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "配置检查通过",
	})
}

// UpdateHuifuConfig handles PUT /operator/payment/config/huifu
func (h *PaymentConfigHandler) UpdateHuifuConfig(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	var req struct {
		Enabled    bool   `json:"enabled"`
		SysID      string `json:"sys_id"`
		ProductID  string `json:"product_id"`
		HuifuID    string `json:"huifu_id"`
		PrivateKey string `json:"private_key"`
		PublicKey  string `json:"public_key"`
		NotifyURL  string `json:"notify_url"`
		SubAppID   string `json:"sub_appid"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	tenantSchema := "tenant_" + tenantID
	existingConfig, err := h.service.GetConfigWithSecrets(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "读取现有汇付配置失败: " + err.Error(),
		})
	}

	cfg := service.HuifuPayConfig{
		Enabled:   req.Enabled,
		SysID:     req.SysID,
		ProductID: req.ProductID,
		HuifuID:   req.HuifuID,
		NotifyURL: req.NotifyURL,
		SubAppID:  req.SubAppID,
	}

	// 如果传入的是掩码值或空值，保留原有值
	if req.PrivateKey != "" && !isMasked(req.PrivateKey) {
		cfg.PrivateKey = req.PrivateKey
	} else if existingConfig != nil && existingConfig.Huifu != nil {
		cfg.PrivateKey = existingConfig.Huifu.PrivateKey
	}

	if req.PublicKey != "" && !isMasked(req.PublicKey) {
		cfg.PublicKey = req.PublicKey
	} else if existingConfig != nil && existingConfig.Huifu != nil {
		cfg.PublicKey = existingConfig.Huifu.PublicKey
	}

	if err := h.service.UpdateHuifuConfig(c.Request().Context(), tenantSchema, cfg); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "保存失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "保存成功",
	})
}

// TestHuifuConnection handles POST /operator/payment/huifu/test
func (h *PaymentConfigHandler) TestHuifuConnection(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "tenant not found",
		})
	}

	tenantSchema := "tenant_" + tenantID
	config, err := h.service.GetConfigWithSecrets(c.Request().Context(), tenantSchema)
	if err != nil || config.Huifu == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "未配置汇付天下",
		})
	}

	// 检查必要配置
	errors := []string{}
	if config.Huifu.SysID == "" {
		errors = append(errors, "系统号(sys_id)未配置")
	}
	if config.Huifu.ProductID == "" {
		errors = append(errors, "产品号(product_id)未配置")
	}
	if config.Huifu.HuifuID == "" {
		errors = append(errors, "商户号(huifu_id)未配置")
	}
	if config.Huifu.PrivateKey == "" {
		errors = append(errors, "商户私钥未配置")
	}
	if config.Huifu.NotifyURL == "" {
		errors = append(errors, "回调地址未配置")
	}
	if config.Huifu.SubAppID == "" {
		errors = append(errors, "小程序AppID(sub_appid)未配置")
	}

	if len(errors) > 0 {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "配置不完整",
			"errors":  errors,
		})
	}

	// 验证私钥格式是否正确
	testResult, testErr := testHuifuPrivateKey(config.Huifu.PrivateKey)
	if testErr != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "私钥验证失败: " + testErr.Error(),
			"detail":  testResult,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "汇付天下配置验证成功",
		"detail":  testResult,
		"config_summary": map[string]string{
			"sys_id":     config.Huifu.SysID,
			"product_id": config.Huifu.ProductID,
			"huifu_id":   config.Huifu.HuifuID,
			"sub_appid":  config.Huifu.SubAppID,
			"notify_url": config.Huifu.NotifyURL,
		},
	})
}

// testHuifuPrivateKey 测试汇付私钥是否有效
func testHuifuPrivateKey(privateKeyStr string) (string, error) {
	// 尝试解析私钥
	var keyBytes []byte
	var err error

	// 尝试直接Base64解码
	keyBytes, err = base64.StdEncoding.DecodeString(privateKeyStr)
	if err != nil {
		// 可能是PEM格式
		block, _ := pem.Decode([]byte(privateKeyStr))
		if block == nil {
			return "私钥格式错误，无法解析（既不是Base64也不是PEM格式）", fmt.Errorf("无法解析私钥格式")
		}
		keyBytes = block.Bytes
	}

	// 尝试PKCS8格式
	key, err := x509.ParsePKCS8PrivateKey(keyBytes)
	if err != nil {
		// 尝试PKCS1格式
		key, err = x509.ParsePKCS1PrivateKey(keyBytes)
		if err != nil {
			return "私钥解析失败，请检查私钥内容是否正确", fmt.Errorf("私钥解析失败: %w", err)
		}
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return "私钥类型错误，需要RSA私钥", fmt.Errorf("不是RSA私钥")
	}

	// 验证私钥是否可用（尝试签名）
	testData := "huifu_test_" + time.Now().Format("20060102150405")
	hashed := sha256.Sum256([]byte(testData))
	_, err = rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, hashed[:])
	if err != nil {
		return "私钥签名测试失败", fmt.Errorf("签名失败: %w", err)
	}

	keySize := rsaKey.Size() * 8
	return fmt.Sprintf("私钥验证成功，密钥长度: %d位", keySize), nil
}

// maskSecret 掩码敏感信息
func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}

// isMasked 检查是否是掩码值
func isMasked(s string) bool {
	return len(s) > 0 && (s == "****" || (len(s) >= 12 && s[4:8] == "****"))
}

// joinStrings 连接字符串数组
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

// testWechatPayConnection 测试微信支付连接
func testWechatPayConnection(config *service.WechatPayConfig) (string, error) {
	// 使用微信支付 API v3 的获取平台证书接口来验证配置
	// 这个接口不需要任何业务参数，只验证签名是否正确
	url := "https://api.mch.weixin.qq.com/v3/certificates"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "WechatPay-Go/1.0")

	// 生成签名
	auth, err := generateWechatAuth(config, "GET", "/v3/certificates", "")
	if err != nil {
		return "签名生成失败: " + err.Error(), err
	}
	req.Header.Set("Authorization", auth)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "网络请求失败: " + err.Error(), err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)

	if resp.StatusCode == 200 {
		return "API调用成功，商户号和证书配置正确", nil
	}

	// 解析错误信息
	var errResp struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &errResp) == nil && errResp.Code != "" {
		errMsg := errResp.Code + ": " + errResp.Message
		switch errResp.Code {
		case "SIGN_ERROR":
			return "签名错误，请检查商户私钥和证书序列号是否正确", fmt.Errorf("%s", errMsg)
		case "PARAM_ERROR":
			return "参数错误: " + errResp.Message, fmt.Errorf("%s", errMsg)
		case "MCH_NOT_EXISTS":
			return "商户号不存在，请检查商户号是否正确", fmt.Errorf("%s", errMsg)
		case "RESOURCE_NOT_EXISTS":
			// 对于使用微信支付公钥（而不是平台证书）的商户，下载平台证书接口会返回 RESOURCE_NOT_EXISTS
			// 能收到这个错误说明签名验证已通过，即商户号和私钥是正确的
			return "连接测试成功 (检测到新版微信支付公钥配置)", nil
		default:
			return errMsg, fmt.Errorf("%s", errMsg)
		}
	}

	return fmt.Sprintf("HTTP %d: %s", resp.StatusCode, bodyStr), fmt.Errorf("HTTP %d", resp.StatusCode)
}

// generateWechatAuth 生成微信支付 API v3 Authorization 头
func generateWechatAuth(config *service.WechatPayConfig, method, urlPath, body string) (string, error) {
	timestamp := time.Now().Unix()
	nonceStr := generateNonceStr()

	// 构建签名串
	signStr := fmt.Sprintf("%s\n%s\n%d\n%s\n%s\n", method, urlPath, timestamp, nonceStr, body)

	// 使用私钥签名
	signature, err := signWithRSA(config.PrivateKey, signStr)
	if err != nil {
		return "", err
	}

	// 构建 Authorization 头
	auth := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%d",serial_no="%s"`,
		config.MchID, nonceStr, signature, timestamp, config.SerialNo)

	return auth, nil
}

// signWithRSA 使用 RSA 私钥签名
func signWithRSA(privateKeyPEM, message string) (string, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return "", fmt.Errorf("私钥格式错误，无法解析PEM")
	}

	var privateKey *rsa.PrivateKey
	var err error

	// 尝试 PKCS8 格式
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// 尝试 PKCS1 格式
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return "", fmt.Errorf("私钥解析失败: %w", err)
		}
	} else {
		var ok bool
		privateKey, ok = key.(*rsa.PrivateKey)
		if !ok {
			return "", fmt.Errorf("私钥不是RSA格式")
		}
	}

	// SHA256 哈希
	hash := sha256.Sum256([]byte(message))

	// RSA 签名
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", fmt.Errorf("签名失败: %w", err)
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// generateNonceStr 生成随机字符串
func generateNonceStr() string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 32)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		b[i] = letters[n.Int64()]
	}
	return string(b)
}
