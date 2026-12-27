package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// FeatureSwitchHandler handles feature switch requests
type FeatureSwitchHandler struct {
	db *database.PostgresPool
}

// NewFeatureSwitchHandler creates a new feature switch handler
func NewFeatureSwitchHandler(db *database.PostgresPool) *FeatureSwitchHandler {
	return &FeatureSwitchHandler{db: db}
}

// FeatureSwitchConfig represents the feature switch configuration
type FeatureSwitchConfig struct {
	ID                    string `json:"id,omitempty"`
	TenantID              string `json:"tenant_id,omitempty"`
	ReviewMode            bool   `json:"review_mode"`
	EnableLive            bool   `json:"enable_live"`
	EnableCommerce        bool   `json:"enable_commerce"`
	EnableDistribution    bool   `json:"enable_distribution"`
	EnableCoupon          bool   `json:"enable_coupon"`
	EnableRedPacket       bool   `json:"enable_red_packet"`
	EnableSeckill         bool   `json:"enable_seckill"`
	EnableCombination     bool   `json:"enable_combination"`
	EnableBargain         bool   `json:"enable_bargain"`
	EnableIntegral        bool   `json:"enable_integral"`
	EnableLottery         bool   `json:"enable_lottery"`
	EnablePromotion       bool   `json:"enable_promotion"`
	EnableNewcomer        bool   `json:"enable_newcomer"`
	EnableCustomerService bool   `json:"enable_customer_service"`
	EnableFeedback        bool   `json:"enable_feedback"`
}

// getDefaultConfig returns default feature switch config
func getDefaultConfig() *FeatureSwitchConfig {
	return &FeatureSwitchConfig{
		ReviewMode:            false,
		EnableLive:            true,
		EnableCommerce:        false,
		EnableDistribution:    true,
		EnableCoupon:          true,
		EnableRedPacket:       true,
		EnableSeckill:         false,
		EnableCombination:     false,
		EnableBargain:         false,
		EnableIntegral:        true,
		EnableLottery:         false,
		EnablePromotion:       false,
		EnableNewcomer:        false,
		EnableCustomerService: true,
		EnableFeedback:        true,
	}
}

// GetConfig returns the feature switch configuration (public, no auth)
func (h *FeatureSwitchHandler) GetConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	
	config, err := h.loadConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		// Return default config on error
		return c.JSON(http.StatusOK, map[string]interface{}{
			"code": 0,
			"data": getDefaultConfig(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": config,
	})
}

// GetOperatorConfig returns the feature switch configuration (requires auth)
func (h *FeatureSwitchHandler) GetOperatorConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	
	config, err := h.loadConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		config = getDefaultConfig()
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":   0,
		"config": config,
	})
}

// FeatureSwitchUpdateRequest represents partial update request with pointers
type FeatureSwitchUpdateRequest struct {
	ReviewMode            *bool `json:"review_mode"`
	EnableLive            *bool `json:"enable_live"`
	EnableCommerce        *bool `json:"enable_commerce"`
	EnableDistribution    *bool `json:"enable_distribution"`
	EnableCoupon          *bool `json:"enable_coupon"`
	EnableRedPacket       *bool `json:"enable_red_packet"`
	EnableSeckill         *bool `json:"enable_seckill"`
	EnableCombination     *bool `json:"enable_combination"`
	EnableBargain         *bool `json:"enable_bargain"`
	EnableIntegral        *bool `json:"enable_integral"`
	EnableLottery         *bool `json:"enable_lottery"`
	EnablePromotion       *bool `json:"enable_promotion"`
	EnableNewcomer        *bool `json:"enable_newcomer"`
	EnableCustomerService *bool `json:"enable_customer_service"`
	EnableFeedback        *bool `json:"enable_feedback"`
}

// UpdateConfig updates the feature switch configuration
func (h *FeatureSwitchHandler) UpdateConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var req FeatureSwitchUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid request: " + err.Error(),
		})
	}

	// Load existing config first
	config, err := h.loadConfig(c.Request().Context(), tenantSchema)
	if err != nil || config == nil {
		config = getDefaultConfig()
	}

	// Merge partial update - only update fields that are explicitly set
	if req.ReviewMode != nil {
		config.ReviewMode = *req.ReviewMode
	}
	if req.EnableLive != nil {
		config.EnableLive = *req.EnableLive
	}
	if req.EnableCommerce != nil {
		config.EnableCommerce = *req.EnableCommerce
	}
	if req.EnableDistribution != nil {
		config.EnableDistribution = *req.EnableDistribution
	}
	if req.EnableCoupon != nil {
		config.EnableCoupon = *req.EnableCoupon
	}
	if req.EnableRedPacket != nil {
		config.EnableRedPacket = *req.EnableRedPacket
	}
	if req.EnableSeckill != nil {
		config.EnableSeckill = *req.EnableSeckill
	}
	if req.EnableCombination != nil {
		config.EnableCombination = *req.EnableCombination
	}
	if req.EnableBargain != nil {
		config.EnableBargain = *req.EnableBargain
	}
	if req.EnableIntegral != nil {
		config.EnableIntegral = *req.EnableIntegral
	}
	if req.EnableLottery != nil {
		config.EnableLottery = *req.EnableLottery
	}
	if req.EnablePromotion != nil {
		config.EnablePromotion = *req.EnablePromotion
	}
	if req.EnableNewcomer != nil {
		config.EnableNewcomer = *req.EnableNewcomer
	}
	if req.EnableCustomerService != nil {
		config.EnableCustomerService = *req.EnableCustomerService
	}
	if req.EnableFeedback != nil {
		config.EnableFeedback = *req.EnableFeedback
	}

	if err := h.saveConfig(c.Request().Context(), tenantSchema, config); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to save config: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "保存成功",
		"config":  config,
	})
}

// loadConfig loads feature switch config from database
func (h *FeatureSwitchHandler) loadConfig(ctx context.Context, tenantSchema string) (*FeatureSwitchConfig, error) {
	if h.db == nil {
		return getDefaultConfig(), nil
	}

	query := fmt.Sprintf(`
		SELECT COALESCE(config, '{}') FROM %s.feature_switch_configs WHERE id = 'default' LIMIT 1
	`, tenantSchema)

	var configJSON string
	err := h.db.Pool().QueryRow(ctx, query).Scan(&configJSON)
	if err != nil {
		return getDefaultConfig(), nil
	}

	var config FeatureSwitchConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return getDefaultConfig(), nil
	}

	return &config, nil
}

// saveConfig saves feature switch config to database
func (h *FeatureSwitchHandler) saveConfig(ctx context.Context, tenantSchema string, config *FeatureSwitchConfig) error {
	if h.db == nil {
		return fmt.Errorf("database not initialized")
	}

	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}

	// 确保表存在
	createTableQuery := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.feature_switch_configs (
			id VARCHAR(50) PRIMARY KEY DEFAULT 'default',
			config JSONB NOT NULL DEFAULT '{}',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`, tenantSchema)
	_, _ = h.db.Pool().Exec(ctx, createTableQuery)

	query := fmt.Sprintf(`
		INSERT INTO %s.feature_switch_configs (id, config, created_at, updated_at)
		VALUES ('default', $1, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET config = $1, updated_at = NOW()
	`, tenantSchema)

	_, err = h.db.Pool().Exec(ctx, query, configJSON)
	return err
}
