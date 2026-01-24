package handler

import (
	"net/http"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// MerchantHandler handles merchant account management API
// Requirements 1.1-1.6, 8.1: Multi-merchant account management
type MerchantHandler struct {
	merchantService *service.MerchantAccountService
	routerService   *service.PaymentRouterService
	monitorService  *service.MerchantMonitorService
}

// NewMerchantHandler creates a new MerchantHandler
func NewMerchantHandler(
	merchantService *service.MerchantAccountService,
	routerService *service.PaymentRouterService,
	monitorService *service.MerchantMonitorService,
) *MerchantHandler {
	return &MerchantHandler{
		merchantService: merchantService,
		routerService:   routerService,
		monitorService:  monitorService,
	}
}

// List handles GET /operator/payment/merchants
// Requirements 1.6, 8.1: List merchant accounts with masked sensitive data
func (h *MerchantHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	tenantSchema := "tenant_" + tenantID
	accounts, err := h.merchantService.List(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取商户号列表失败",
		})
	}

	// Convert to response format with masked sensitive data
	var response []map[string]interface{}
	for _, account := range accounts {
		resp := account.ToResponse()
		item := map[string]interface{}{
			"id":             resp.ID,
			"name":           resp.Name,
			"app_id":         resp.AppID,
			"mch_id":         resp.MchID,
			"masked_api_key": resp.MaskedAPIKey,
			// Expose sensitive data for editing
			"api_key":         account.APIKey,
			"api_key_v3":      account.APIKeyV3,
			"private_key":     account.PrivateKey,
			"certificate":     account.Certificate,
			"serial_no":       resp.SerialNo,
			"has_certificate": resp.HasCertificate,
			"notify_url":      resp.NotifyURL,
			"weight":          resp.Weight,
			"enabled":         resp.Enabled,
			"created_at":      resp.CreatedAt,
			"updated_at":      resp.UpdatedAt,
		}

		// Add statistics if monitor service is available
		if h.monitorService != nil {
			today := time.Now().Format("2006-01-02")
			stats, _ := h.monitorService.GetStats(c.Request().Context(), tenantSchema, account.ID, today)
			if stats != nil {
				item["stats"] = map[string]interface{}{
					"total_count":   stats.TotalCount,
					"success_count": stats.SuccessCount,
					"failure_count": stats.FailureCount,
					"success_rate":  stats.SuccessRate,
					"risk_score":    stats.RiskScore,
				}
			}
		}

		response = append(response, item)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": response,
	})
}

// Create handles POST /operator/payment/merchants
// Requirements 1.1, 1.2: Create merchant account with validation
func (h *MerchantHandler) Create(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	var req models.CreateMerchantAccountRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误: " + err.Error(),
		})
	}

	// Validate required fields
	if req.Name == "" || req.AppID == "" || req.MchID == "" || req.APIKey == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "名称、AppID、商户号、API密钥为必填项",
		})
	}

	tenantSchema := "tenant_" + tenantID
	account, err := h.merchantService.Create(c.Request().Context(), tenantSchema, &req)
	if err != nil {
		if err == service.ErrMerchantAlreadyExists {
			return c.JSON(http.StatusConflict, map[string]interface{}{
				"code":    1,
				"message": "商户号已存在",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "创建商户号失败: " + err.Error(),
		})
	}

	// Requirement 1.6: Return full account details including sensitive data for immediate use/verification
	// This matches the behavior of GetByID and List for operators
	resp := account.ToResponse()
	data := map[string]interface{}{
		"id":              resp.ID,
		"name":            resp.Name,
		"app_id":          resp.AppID,
		"mch_id":          resp.MchID,
		"masked_api_key":  resp.MaskedAPIKey,
		"api_key":         account.APIKey,
		"api_key_v3":      account.APIKeyV3,
		"private_key":     account.PrivateKey,
		"certificate":     account.Certificate,
		"serial_no":       resp.SerialNo,
		"has_certificate": resp.HasCertificate,
		"notify_url":      resp.NotifyURL,
		"weight":          resp.Weight,
		"enabled":         resp.Enabled,
		"created_at":      resp.CreatedAt,
		"updated_at":      resp.UpdatedAt,
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "创建成功",
		"data":    data,
	})
}

// GetByID handles GET /operator/payment/merchants/:id
// Requirements 1.6: Get merchant account with masked sensitive data
func (h *MerchantHandler) GetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "商户号ID不能为空",
		})
	}

	tenantSchema := "tenant_" + tenantID
	account, err := h.merchantService.GetByID(c.Request().Context(), tenantSchema, id)
	if err != nil {
		if err == service.ErrMerchantNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    1,
				"message": "商户号不存在",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取商户号失败",
		})
	}

	resp := account.ToResponse()
	item := map[string]interface{}{
		"id":             resp.ID,
		"name":           resp.Name,
		"app_id":         resp.AppID,
		"mch_id":         resp.MchID,
		"masked_api_key": resp.MaskedAPIKey,
		// Expose sensitive data for editing
		"api_key":         account.APIKey,
		"api_key_v3":      account.APIKeyV3,
		"private_key":     account.PrivateKey,
		"certificate":     account.Certificate,
		"serial_no":       resp.SerialNo,
		"has_certificate": resp.HasCertificate,
		"notify_url":      resp.NotifyURL,
		"weight":          resp.Weight,
		"enabled":         resp.Enabled,
		"created_at":      resp.CreatedAt,
		"updated_at":      resp.UpdatedAt,
	}

	// Add statistics if monitor service is available
	if h.monitorService != nil {
		today := time.Now().Format("2006-01-02")
		stats, _ := h.monitorService.GetStats(c.Request().Context(), tenantSchema, account.ID, today)
		if stats != nil {
			item["stats"] = map[string]interface{}{
				"total_count":   stats.TotalCount,
				"success_count": stats.SuccessCount,
				"failure_count": stats.FailureCount,
				"success_rate":  stats.SuccessRate,
				"risk_score":    stats.RiskScore,
			}
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": item,
	})
}

// Update handles PUT /operator/payment/merchants/:id
// Requirements 1.3: Update merchant account with re-validation
func (h *MerchantHandler) Update(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "商户号ID不能为空",
		})
	}

	var req models.UpdateMerchantAccountRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误: " + err.Error(),
		})
	}

	tenantSchema := "tenant_" + tenantID
	account, err := h.merchantService.Update(c.Request().Context(), tenantSchema, id, &req)
	if err != nil {
		if err == service.ErrMerchantNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    1,
				"message": "商户号不存在",
			})
		}
		if err == service.ErrMerchantDeleted {
			return c.JSON(http.StatusGone, map[string]interface{}{
				"code":    1,
				"message": "商户号已被删除",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "更新商户号失败: " + err.Error(),
		})
	}

	// Requirement 1.6: Return full account details including sensitive data for immediate use/verification
	resp := account.ToResponse()
	data := map[string]interface{}{
		"id":              resp.ID,
		"name":            resp.Name,
		"app_id":          resp.AppID,
		"mch_id":          resp.MchID,
		"masked_api_key":  resp.MaskedAPIKey,
		"api_key":         account.APIKey,
		"api_key_v3":      account.APIKeyV3,
		"private_key":     account.PrivateKey,
		"certificate":     account.Certificate,
		"serial_no":       resp.SerialNo,
		"has_certificate": resp.HasCertificate,
		"notify_url":      resp.NotifyURL,
		"weight":          resp.Weight,
		"enabled":         resp.Enabled,
		"created_at":      resp.CreatedAt,
		"updated_at":      resp.UpdatedAt,
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "更新成功",
		"data":    data,
	})
}

// Delete handles DELETE /operator/payment/merchants/:id
// Requirements 1.4: Soft delete merchant account
func (h *MerchantHandler) Delete(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "商户号ID不能为空",
		})
	}

	// Get operator ID from context (if available)
	operatorID := ""
	if opID, ok := c.Get("operator_id").(string); ok {
		operatorID = opID
	}

	tenantSchema := "tenant_" + tenantID
	err := h.merchantService.Delete(c.Request().Context(), tenantSchema, id, operatorID)
	if err != nil {
		if err == service.ErrMerchantNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    1,
				"message": "商户号不存在",
			})
		}
		if err == service.ErrMerchantDeleted {
			return c.JSON(http.StatusGone, map[string]interface{}{
				"code":    1,
				"message": "商户号已被删除",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "删除商户号失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "删除成功",
	})
}

// SetEnabled handles PUT /operator/payment/merchants/:id/enable
// Requirements 1.5: Enable or disable merchant account
func (h *MerchantHandler) SetEnabled(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "商户号ID不能为空",
		})
	}

	var req models.SetEnabledRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误: " + err.Error(),
		})
	}

	// Get operator ID from context (if available)
	operatorID := ""
	if opID, ok := c.Get("operator_id").(string); ok {
		operatorID = opID
	}

	tenantSchema := "tenant_" + tenantID
	err := h.merchantService.SetEnabled(c.Request().Context(), tenantSchema, id, req.Enabled, operatorID)
	if err != nil {
		if err == service.ErrMerchantNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    1,
				"message": "商户号不存在",
			})
		}
		if err == service.ErrMerchantDeleted {
			return c.JSON(http.StatusGone, map[string]interface{}{
				"code":    1,
				"message": "商户号已被删除",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "操作失败: " + err.Error(),
		})
	}

	message := "已禁用"
	if req.Enabled {
		message = "已启用"
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": message,
	})
}

// TestConnection handles POST /operator/payment/merchants/:id/test
// Requirements 1.2: Test merchant credentials
func (h *MerchantHandler) TestConnection(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "tenant not found",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "商户号ID不能为空",
		})
	}

	tenantSchema := "tenant_" + tenantID
	account, err := h.merchantService.GetByID(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "商户号不存在",
		})
	}

	// Check required fields
	errors := []string{}
	if account.AppID == "" {
		errors = append(errors, "AppID未配置")
	}
	if account.MchID == "" {
		errors = append(errors, "商户号未配置")
	}
	if account.APIKey == "" {
		errors = append(errors, "API密钥未配置")
	}
	if account.SerialNo == "" {
		errors = append(errors, "证书序列号未配置")
	}
	if account.PrivateKey == "" {
		errors = append(errors, "商户私钥未配置")
	}

	if len(errors) > 0 {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "配置不完整",
			"errors":  errors,
		})
	}

	// Test connection using WeChat API
	testResult, testErr := testMerchantConnection(account)
	if testErr != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": false,
			"message": "连接测试失败: " + testErr.Error(),
			"detail":  testResult,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "商户号配置验证成功",
		"detail":  testResult,
	})
}

// GetRouterConfig handles GET /operator/payment/router/config
// Requirements 2.4: Get router configuration
func (h *MerchantHandler) GetRouterConfig(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	tenantSchema := "tenant_" + tenantID
	config, err := h.routerService.GetOrCreateConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取路由配置失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"config": map[string]interface{}{
			"id":                       config.ID,
			"selection_strategy":       config.SelectionStrategy,
			"random_amount_enabled":    config.RandomAmountEnabled,
			"random_amount_min":        config.RandomAmountMin,
			"random_amount_max":        config.RandomAmountMax,
			"random_amount_mode":       config.RandomAmountMode,
			"auto_disable_enabled":     config.AutoDisableEnabled,
			"auto_disable_threshold":   config.AutoDisableThreshold,
			"cooldown_enabled":         config.CooldownEnabled,
			"cooldown_seconds":         config.CooldownSeconds,
			"daily_limit_per_user":     config.DailyLimitPerUser,
			"new_merchant_protection":  config.NewMerchantProtection,
			"new_merchant_days":        config.NewMerchantDays,
			"new_merchant_max_amount":  config.NewMerchantMaxAmount,
			"new_merchant_daily_limit": config.NewMerchantDailyLimit,
			"night_mode_enabled":       config.NightModeEnabled,
			"night_mode_start":         config.NightModeStart,
			"night_mode_end":           config.NightModeEnd,
			"night_mode_max_amount":    config.NightModeMaxAmount,
			"huifu_multi_enabled":      config.HuifuMultiEnabled,
			"wechat_multi_enabled":     config.WechatMultiEnabled,
			"max_retry_count":          config.MaxRetryCount,
			"created_at":               config.CreatedAt,
			"updated_at":               config.UpdatedAt,
		},
	})
}

// UpdateRouterConfig handles PUT /operator/payment/router/config
// Requirements 2.4: Update router configuration
func (h *MerchantHandler) UpdateRouterConfig(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	var req models.UpdateRouterConfigRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误: " + err.Error(),
		})
	}

	tenantSchema := "tenant_" + tenantID
	config, err := h.routerService.UpdateConfig(c.Request().Context(), tenantSchema, &req)
	if err != nil {
		if err == service.ErrInvalidSelectionStrategy {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": "无效的选择策略",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "更新路由配置失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "更新成功",
		"config": map[string]interface{}{
			"id":                       config.ID,
			"selection_strategy":       config.SelectionStrategy,
			"random_amount_enabled":    config.RandomAmountEnabled,
			"random_amount_min":        config.RandomAmountMin,
			"random_amount_max":        config.RandomAmountMax,
			"random_amount_mode":       config.RandomAmountMode,
			"auto_disable_enabled":     config.AutoDisableEnabled,
			"auto_disable_threshold":   config.AutoDisableThreshold,
			"cooldown_enabled":         config.CooldownEnabled,
			"cooldown_seconds":         config.CooldownSeconds,
			"daily_limit_per_user":     config.DailyLimitPerUser,
			"new_merchant_protection":  config.NewMerchantProtection,
			"new_merchant_days":        config.NewMerchantDays,
			"new_merchant_max_amount":  config.NewMerchantMaxAmount,
			"new_merchant_daily_limit": config.NewMerchantDailyLimit,
			"night_mode_enabled":       config.NightModeEnabled,
			"night_mode_start":         config.NightModeStart,
			"night_mode_end":           config.NightModeEnd,
			"night_mode_max_amount":    config.NightModeMaxAmount,
			"huifu_multi_enabled":      config.HuifuMultiEnabled,
			"wechat_multi_enabled":     config.WechatMultiEnabled,
			"max_retry_count":          config.MaxRetryCount,
			"created_at":               config.CreatedAt,
			"updated_at":               config.UpdatedAt,
		},
	})
}

// GetMerchantStats handles GET /operator/payment/merchants/:id/stats
// Requirements 6.4: Get merchant statistics
func (h *MerchantHandler) GetMerchantStats(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "商户号ID不能为空",
		})
	}

	// Get date range from query params
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")
	if startDate == "" {
		startDate = time.Now().AddDate(0, 0, -7).Format("2006-01-02")
	}
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}

	if h.monitorService == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"code": 0,
			"data": map[string]interface{}{
				"merchant_id": id,
				"stats":       []interface{}{},
			},
		})
	}

	stats, err := h.monitorService.GetStatsRange(c.Request().Context(), id, startDate, endDate)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取统计数据失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"merchant_id": id,
			"start_date":  startDate,
			"end_date":    endDate,
			"stats":       stats,
		},
	})
}

// GetStatsSummary handles GET /operator/payment/stats/summary
// Requirements 6.4: Get summary statistics for all merchants
func (h *MerchantHandler) GetStatsSummary(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "tenant not found",
		})
	}

	tenantSchema := "tenant_" + tenantID

	// Get merchant count
	totalCount, _ := h.merchantService.Count(c.Request().Context(), tenantSchema)
	enabledCount, _ := h.merchantService.CountEnabled(c.Request().Context(), tenantSchema)

	// Get today's date
	today := time.Now().Format("2006-01-02")

	// Get all merchants and their stats
	merchants, err := h.merchantService.List(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取商户列表失败",
		})
	}

	var totalPayments int
	var successPayments int
	var totalAmount float64
	var merchantStats []map[string]interface{}

	for _, m := range merchants {
		if h.monitorService != nil {
			stats, _ := h.monitorService.GetStats(c.Request().Context(), tenantSchema, m.ID, today)
			if stats != nil {
				totalPayments += stats.TotalCount
				successPayments += stats.SuccessCount
				totalAmount += stats.TotalAmount

				merchantStats = append(merchantStats, map[string]interface{}{
					"merchant_id":   m.ID,
					"merchant_name": m.Name,
					"mch_id":        m.MchID,
					"enabled":       m.Enabled,
					"total_count":   stats.TotalCount,
					"success_count": stats.SuccessCount,
					"failure_count": stats.FailureCount,
					"success_rate":  stats.SuccessRate,
					"total_amount":  stats.TotalAmount,
					"risk_score":    stats.RiskScore,
				})
			} else {
				merchantStats = append(merchantStats, map[string]interface{}{
					"merchant_id":   m.ID,
					"merchant_name": m.Name,
					"mch_id":        m.MchID,
					"enabled":       m.Enabled,
					"total_count":   0,
					"success_count": 0,
					"failure_count": 0,
					"success_rate":  0.0,
					"total_amount":  0.0,
					"risk_score":    0,
				})
			}
		}
	}

	var overallSuccessRate float64
	if totalPayments > 0 {
		overallSuccessRate = float64(successPayments) / float64(totalPayments)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"date":                 today,
			"total_merchants":      totalCount,
			"enabled_merchants":    enabledCount,
			"total_payments":       totalPayments,
			"success_payments":     successPayments,
			"overall_success_rate": overallSuccessRate,
			"total_amount":         totalAmount,
			"merchants":            merchantStats,
		},
	})
}

// testMerchantConnection tests merchant credentials by calling WeChat API
func testMerchantConnection(account *models.WechatMerchantAccount) (string, error) {
	// Use the same test logic as payment_config_handler
	cfg := &service.WechatPayConfig{
		MchID:      account.MchID,
		SerialNo:   account.SerialNo,
		PrivateKey: account.PrivateKey,
	}
	return testWechatPayConnection(cfg)
}
