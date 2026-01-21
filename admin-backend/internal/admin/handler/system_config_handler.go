package handler

import (
	"net/http"
	"strconv"

	"live-commerce-admin/internal/admin/model"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// SystemConfigHandler handles system configuration HTTP requests
type SystemConfigHandler struct {
	configService *service.SystemConfigService
}

// NewSystemConfigHandler creates a new SystemConfigHandler
func NewSystemConfigHandler(configService *service.SystemConfigService) *SystemConfigHandler {
	return &SystemConfigHandler{configService: configService}
}

// ============================================================================
// CRUD Handlers
// ============================================================================

// List lists system configurations with pagination and optional filtering
// GET /api/v1/admin/system-config
// Validates: Requirements 7.1, 7.3
func (h *SystemConfigHandler) List(c echo.Context) error {
	category := c.QueryParam("category")
	keyFilter := c.QueryParam("key")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	result, err := h.configService.GetConfigs(c.Request().Context(), category, keyFilter, page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list configurations")
	}

	return c.JSON(http.StatusOK, result)
}

// Create creates a new system configuration
// POST /api/v1/admin/system-config
// Validates: Requirements 7.1, 7.3
func (h *SystemConfigHandler) Create(c echo.Context) error {
	var req model.CreateSystemConfigRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate required fields
	if req.Category == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "category is required")
	}
	if req.Key == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key is required")
	}
	if req.ValueType == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "valueType is required")
	}

	// Get admin ID from context
	adminID, _ := c.Get("user_id").(string)
	if adminID == "" {
		adminID = "system"
	}

	config, err := h.configService.CreateConfig(c.Request().Context(), &req, adminID)
	if err != nil {
		switch err {
		case service.ErrConfigAlreadyExists:
			return echo.NewHTTPError(http.StatusConflict, "configuration already exists")
		case service.ErrInvalidCategory:
			return echo.NewHTTPError(http.StatusBadRequest, "invalid category")
		case service.ErrInvalidValueType:
			return echo.NewHTTPError(http.StatusBadRequest, "invalid value type")
		case service.ErrConfigEncryption:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to encrypt configuration value")
		default:
			if err.Error() != "" && err.Error()[:len(service.ErrConfigValidation.Error())] == service.ErrConfigValidation.Error() {
				return echo.NewHTTPError(http.StatusBadRequest, err.Error())
			}
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to create configuration")
		}
	}

	return c.JSON(http.StatusCreated, config)
}


// Update updates a system configuration
// PUT /api/v1/admin/system-config/:id
// Validates: Requirements 7.1, 7.3
func (h *SystemConfigHandler) Update(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "configuration ID is required")
	}

	var req model.UpdateSystemConfigRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate change reason
	if req.ChangeReason == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "changeReason is required")
	}

	// Get admin ID from context
	adminID, _ := c.Get("user_id").(string)
	if adminID == "" {
		adminID = "system"
	}

	// Get client IP and User-Agent
	ip := c.RealIP()
	userAgent := c.Request().UserAgent()

	config, err := h.configService.UpdateConfig(c.Request().Context(), id, &req, adminID, ip, userAgent)
	if err != nil {
		switch err {
		case service.ErrConfigNotFound:
			return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
		case service.ErrConfigReadonly:
			return echo.NewHTTPError(http.StatusBadRequest, "configuration is readonly and cannot be modified")
		case service.ErrMissingChangeReason:
			return echo.NewHTTPError(http.StatusBadRequest, "change reason is required")
		case service.ErrConfigEncryption:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to encrypt configuration value")
		default:
			if err.Error() != "" && len(err.Error()) >= len(service.ErrConfigValidation.Error()) &&
				err.Error()[:len(service.ErrConfigValidation.Error())] == service.ErrConfigValidation.Error() {
				return echo.NewHTTPError(http.StatusBadRequest, err.Error())
			}
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to update configuration")
		}
	}

	return c.JSON(http.StatusOK, config)
}

// Delete deletes a system configuration
// DELETE /api/v1/admin/system-config/:id
// Validates: Requirements 7.1, 7.3
func (h *SystemConfigHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "configuration ID is required")
	}

	// Get change reason from query or body
	reason := c.QueryParam("reason")
	if reason == "" {
		var body struct {
			Reason string `json:"reason"`
		}
		if err := c.Bind(&body); err == nil && body.Reason != "" {
			reason = body.Reason
		}
	}

	if reason == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "reason is required")
	}

	// Get admin ID from context
	adminID, _ := c.Get("user_id").(string)
	if adminID == "" {
		adminID = "system"
	}

	// Get client IP and User-Agent
	ip := c.RealIP()
	userAgent := c.Request().UserAgent()

	err := h.configService.DeleteConfig(c.Request().Context(), id, adminID, reason, ip, userAgent)
	if err != nil {
		switch err {
		case service.ErrConfigNotFound:
			return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
		case service.ErrConfigRequired:
			return echo.NewHTTPError(http.StatusBadRequest, "configuration is required and cannot be deleted")
		case service.ErrMissingChangeReason:
			return echo.NewHTTPError(http.StatusBadRequest, "reason is required")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete configuration")
		}
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "configuration deleted successfully"})
}

// GetByID gets a system configuration by ID
// GET /api/v1/admin/system-config/:id
func (h *SystemConfigHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "configuration ID is required")
	}

	config, err := h.configService.GetConfigByID(c.Request().Context(), id)
	if err != nil {
		if err == service.ErrConfigNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get configuration")
	}

	return c.JSON(http.StatusOK, config)
}


// ============================================================================
// Category Handlers
// ============================================================================

// GetCategories retrieves all configuration categories with counts
// GET /api/v1/admin/system-config/categories
// Validates: Requirements 2.1
func (h *SystemConfigHandler) GetCategories(c echo.Context) error {
	categories, err := h.configService.GetCategories(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get categories")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": categories,
	})
}

// GetByCategory retrieves all configurations for a specific category
// GET /api/v1/admin/system-config/category/:category
// Validates: Requirements 2.2
func (h *SystemConfigHandler) GetByCategory(c echo.Context) error {
	category := c.Param("category")
	if category == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "category is required")
	}

	configs, err := h.configService.GetConfigsByCategory(c.Request().Context(), category)
	if err != nil {
		if err == service.ErrInvalidCategory {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid category")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get configurations")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"category": category,
		"label":    model.GetCategoryLabel(category),
		"data":     configs,
	})
}


// ============================================================================
// History and Rollback Handlers
// ============================================================================

// GetHistory retrieves change history for a configuration
// GET /api/v1/admin/system-config/:id/history
// Validates: Requirements 5.1
func (h *SystemConfigHandler) GetHistory(c echo.Context) error {
	configID := c.Param("id")
	if configID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "configuration ID is required")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	result, err := h.configService.GetConfigHistory(c.Request().Context(), configID, page, perPage)
	if err != nil {
		if err == service.ErrConfigNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get configuration history")
	}

	return c.JSON(http.StatusOK, result)
}

// Rollback rolls back a configuration to a previous value
// POST /api/v1/admin/system-config/:id/rollback/:historyId
// Validates: Requirements 5.2, 5.3
func (h *SystemConfigHandler) Rollback(c echo.Context) error {
	configID := c.Param("id")
	if configID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "configuration ID is required")
	}

	historyID := c.Param("historyId")
	if historyID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "history ID is required")
	}

	var req model.RollbackConfigRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Use historyId from URL if not in body
	if req.HistoryID == "" {
		req.HistoryID = historyID
	}

	// Validate change reason
	if req.ChangeReason == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "changeReason is required")
	}

	// Get admin ID from context
	adminID, _ := c.Get("user_id").(string)
	if adminID == "" {
		adminID = "system"
	}

	// Get client IP and User-Agent
	ip := c.RealIP()
	userAgent := c.Request().UserAgent()

	config, err := h.configService.RollbackConfig(c.Request().Context(), configID, req.HistoryID, adminID, req.ChangeReason, ip, userAgent)
	if err != nil {
		switch err {
		case service.ErrConfigNotFound:
			return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
		case service.ErrHistoryNotFound:
			return echo.NewHTTPError(http.StatusNotFound, "history record not found")
		case service.ErrConfigReadonly:
			return echo.NewHTTPError(http.StatusBadRequest, "configuration is readonly and cannot be rolled back")
		case service.ErrMissingChangeReason:
			return echo.NewHTTPError(http.StatusBadRequest, "change reason is required")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to rollback configuration")
		}
	}

	return c.JSON(http.StatusOK, config)
}


// ============================================================================
// Import/Export Handlers
// ============================================================================

// Export exports configurations, optionally filtered by category
// GET /api/v1/admin/system-config/export
// Validates: Requirements 6.1
func (h *SystemConfigHandler) Export(c echo.Context) error {
	category := c.QueryParam("category")

	configs, err := h.configService.ExportConfigs(c.Request().Context(), category)
	if err != nil {
		if err == service.ErrInvalidCategory {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid category")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to export configurations")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"configs": configs,
		"count":   len(configs),
	})
}

// Import imports configurations
// POST /api/v1/admin/system-config/import
// Validates: Requirements 6.3
func (h *SystemConfigHandler) Import(c echo.Context) error {
	var req model.ImportConfigsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Configs) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "configs array is required and cannot be empty")
	}

	// Get admin ID from context
	adminID, _ := c.Get("user_id").(string)
	if adminID == "" {
		adminID = "system"
	}

	result, err := h.configService.ImportConfigs(c.Request().Context(), &req, adminID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to import configurations")
	}

	return c.JSON(http.StatusOK, result)
}


// ============================================================================
// Validation and Initialization Handlers
// ============================================================================

// Validate validates a configuration value without saving
// POST /api/v1/admin/system-config/validate
// Validates: Requirements 4.1-4.6
func (h *SystemConfigHandler) Validate(c echo.Context) error {
	var req model.ValidateConfigRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.ValueType == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "valueType is required")
	}

	// Create a temporary config for validation
	tempConfig := &model.SystemConfig{
		ValueType: req.ValueType,
		Value:     req.Value,
	}

	// Set validation rules if provided
	if req.Validation != nil {
		if err := tempConfig.SetValidationRules(req.Validation); err != nil {
			return c.JSON(http.StatusOK, model.ValidateConfigResponse{
				Valid:   false,
				Message: "invalid validation rules: " + err.Error(),
			})
		}
	}

	// Validate the value
	err := h.configService.ValidateConfigValue(tempConfig)
	if err != nil {
		return c.JSON(http.StatusOK, model.ValidateConfigResponse{
			Valid:   false,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, model.ValidateConfigResponse{
		Valid:   true,
		Message: "validation passed",
	})
}

// Initialize initializes default system configurations
// POST /api/v1/admin/system-config/initialize
// Validates: Requirements 14.1
func (h *SystemConfigHandler) Initialize(c echo.Context) error {
	// Get admin ID from context
	adminID, _ := c.Get("user_id").(string)
	if adminID == "" {
		adminID = "system"
	}

	result, err := h.configService.InitializeDefaultConfigs(c.Request().Context(), adminID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to initialize default configurations")
	}

	return c.JSON(http.StatusOK, result)
}

// ListAllHistories retrieves all history records with pagination and filtering
// GET /api/v1/admin/system-config/histories
// Validates: Requirements 10.1, 10.2
func (h *SystemConfigHandler) ListAllHistories(c echo.Context) error {
	category := c.QueryParam("category")
	changedBy := c.QueryParam("changed_by")
	startTime := c.QueryParam("start_time")
	endTime := c.QueryParam("end_time")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	var startTimePtr, endTimePtr *string
	if startTime != "" {
		startTimePtr = &startTime
	}
	if endTime != "" {
		endTimePtr = &endTime
	}

	result, err := h.configService.GetAllHistories(c.Request().Context(), category, changedBy, startTimePtr, endTimePtr, page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list histories: "+err.Error())
	}

	return c.JSON(http.StatusOK, result)
}


// ============================================================================
// Internal API Handlers (for Tenant Backend)
// Validates: Requirements 15.1, 15.3, 15.4, 15.5
// ============================================================================

// InternalConfigHandler handles internal configuration requests from tenant backend
type InternalConfigHandler struct {
	configService *service.SystemConfigService
}

// NewInternalConfigHandler creates a new InternalConfigHandler
func NewInternalConfigHandler(configService *service.SystemConfigService) *InternalConfigHandler {
	return &InternalConfigHandler{configService: configService}
}

// OSSConfigResponse represents the OSS configuration response
// Validates: Requirements 15.3
type OSSConfigResponse struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	BucketName      string `json:"bucketName"`
	Region          string `json:"region"`
}

// SMSConfigResponse represents the SMS configuration response
// Validates: Requirements 15.4
type SMSConfigResponse struct {
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	SignName        string `json:"signName"`
	TemplateCode    string `json:"templateCode"`
}

// PaymentConfigResponse represents the payment configuration response
// Validates: Requirements 15.5
type PaymentConfigResponse struct {
	Provider    string                 `json:"provider"` // wechat or alipay
	AppID       string                 `json:"appId"`
	MchID       string                 `json:"mchId"`
	APIKey      string                 `json:"apiKey"`
	CertPath    string                 `json:"certPath,omitempty"`
	KeyPath     string                 `json:"keyPath,omitempty"`
	NotifyURL   string                 `json:"notifyUrl,omitempty"`
	ExtraConfig map[string]interface{} `json:"extraConfig,omitempty"`
}

// GetOSSConfig returns OSS configuration for tenant backend
// GET /api/v1/internal/config/oss
// Validates: Requirements 15.3
func (h *InternalConfigHandler) GetOSSConfig(c echo.Context) error {
	ctx := c.Request().Context()

	// Get OSS configuration values
	endpoint, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategoryOSS, "endpoint")
	accessKeyID, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategoryOSS, "access_key_id")
	accessKeySecret, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategoryOSS, "access_key_secret")
	bucketName, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategoryOSS, "bucket_name")
	region, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategoryOSS, "region")

	response := &OSSConfigResponse{
		Endpoint:        endpoint,
		AccessKeyID:     accessKeyID,
		AccessKeySecret: accessKeySecret,
		BucketName:      bucketName,
		Region:          region,
	}

	return c.JSON(http.StatusOK, response)
}

// GetSMSConfig returns SMS configuration for tenant backend
// GET /api/v1/internal/config/sms
// Validates: Requirements 15.4
func (h *InternalConfigHandler) GetSMSConfig(c echo.Context) error {
	ctx := c.Request().Context()

	// Get SMS configuration values
	accessKeyID, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategorySMS, "access_key_id")
	accessKeySecret, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategorySMS, "access_key_secret")
	signName, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategorySMS, "sign_name")
	templateCode, _ := h.configService.GetDecryptedValue(ctx, model.ConfigCategorySMS, "template_code")

	response := &SMSConfigResponse{
		AccessKeyID:     accessKeyID,
		AccessKeySecret: accessKeySecret,
		SignName:        signName,
		TemplateCode:    templateCode,
	}

	return c.JSON(http.StatusOK, response)
}

// GetPaymentConfig returns payment configuration for tenant backend
// GET /api/v1/internal/config/payment
// Validates: Requirements 15.5
func (h *InternalConfigHandler) GetPaymentConfig(c echo.Context) error {
	ctx := c.Request().Context()
	provider := c.QueryParam("provider")
	if provider == "" {
		provider = "wechat" // Default to WeChat Pay
	}

	var response *PaymentConfigResponse

	switch provider {
	case "wechat":
		appID, _ := h.configService.GetDecryptedValue(ctx, "WECHAT_PAY", "app_id")
		mchID, _ := h.configService.GetDecryptedValue(ctx, "WECHAT_PAY", "mch_id")
		apiKey, _ := h.configService.GetDecryptedValue(ctx, "WECHAT_PAY", "api_key")
		certPath, _ := h.configService.GetDecryptedValue(ctx, "WECHAT_PAY", "cert_path")
		keyPath, _ := h.configService.GetDecryptedValue(ctx, "WECHAT_PAY", "key_path")
		notifyURL, _ := h.configService.GetDecryptedValue(ctx, "WECHAT_PAY", "notify_url")

		response = &PaymentConfigResponse{
			Provider:  "wechat",
			AppID:     appID,
			MchID:     mchID,
			APIKey:    apiKey,
			CertPath:  certPath,
			KeyPath:   keyPath,
			NotifyURL: notifyURL,
		}
	case "alipay":
		appID, _ := h.configService.GetDecryptedValue(ctx, "ALIPAY", "app_id")
		privateKey, _ := h.configService.GetDecryptedValue(ctx, "ALIPAY", "private_key")
		publicKey, _ := h.configService.GetDecryptedValue(ctx, "ALIPAY", "public_key")
		notifyURL, _ := h.configService.GetDecryptedValue(ctx, "ALIPAY", "notify_url")

		response = &PaymentConfigResponse{
			Provider:  "alipay",
			AppID:     appID,
			APIKey:    privateKey,
			NotifyURL: notifyURL,
			ExtraConfig: map[string]interface{}{
				"publicKey": publicKey,
			},
		}
	default:
		return echo.NewHTTPError(http.StatusBadRequest, "unsupported payment provider")
	}

	return c.JSON(http.StatusOK, response)
}

// GetAliyunLiveConfig returns Aliyun Live configuration for tenant backend
// GET /api/v1/internal/config/aliyun-live
func (h *InternalConfigHandler) GetAliyunLiveConfig(c echo.Context) error {
	ctx := c.Request().Context()

	// Get Aliyun Live configuration values
	pushDomain, _ := h.configService.GetDecryptedValue(ctx, "ALIYUN_LIVE", "push_domain")
	playDomain, _ := h.configService.GetDecryptedValue(ctx, "ALIYUN_LIVE", "play_domain")
	appName, _ := h.configService.GetDecryptedValue(ctx, "ALIYUN_LIVE", "app_name")
	authKey, _ := h.configService.GetDecryptedValue(ctx, "ALIYUN_LIVE", "auth_key")
	authExpire, _ := h.configService.GetDecryptedValue(ctx, "ALIYUN_LIVE", "auth_expire")

	response := map[string]interface{}{
		"pushDomain": pushDomain,
		"playDomain": playDomain,
		"appName":    appName,
		"authKey":    authKey,
		"authExpire": authExpire,
	}

	return c.JSON(http.StatusOK, response)
}
