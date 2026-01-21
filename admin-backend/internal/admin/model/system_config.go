package model

import (
	"encoding/json"
	"time"
)

// Configuration category constants
const (
	ConfigCategoryPlatform     = "PLATFORM"      // 平台配置
	ConfigCategorySecurity     = "SECURITY"      // 安全配置
	ConfigCategoryDatabase     = "DATABASE"      // 数据库配置
	ConfigCategoryRedis        = "REDIS"         // Redis配置
	ConfigCategoryJWT          = "JWT"           // JWT配置
	ConfigCategoryOSS          = "OSS"           // OSS配置
	ConfigCategorySMS          = "SMS"           // 短信配置
	ConfigCategoryLive         = "LIVE"          // 直播配置
	ConfigCategoryPricing      = "PRICING"       // 资源定价
	ConfigCategoryRateLimit    = "RATE_LIMIT"    // 限流配置
	ConfigCategoryMonitoring   = "MONITORING"    // 监控配置
	ConfigCategoryFeatureFlags = "FEATURE_FLAGS" // 功能开关
)

// Configuration value type constants
const (
	ConfigValueTypeString  = "STRING"
	ConfigValueTypeInteger = "INTEGER"
	ConfigValueTypeFloat   = "FLOAT"
	ConfigValueTypeBoolean = "BOOLEAN"
	ConfigValueTypeJSON    = "JSON"
	ConfigValueTypeArray   = "ARRAY"
)

// ValidConfigCategories contains all valid configuration categories
var ValidConfigCategories = []string{
	ConfigCategoryPlatform,
	ConfigCategorySecurity,
	ConfigCategoryDatabase,
	ConfigCategoryRedis,
	ConfigCategoryJWT,
	ConfigCategoryOSS,
	ConfigCategorySMS,
	ConfigCategoryLive,
	ConfigCategoryPricing,
	ConfigCategoryRateLimit,
	ConfigCategoryMonitoring,
	ConfigCategoryFeatureFlags,
}

// ValidConfigValueTypes contains all valid configuration value types
var ValidConfigValueTypes = []string{
	ConfigValueTypeString,
	ConfigValueTypeInteger,
	ConfigValueTypeFloat,
	ConfigValueTypeBoolean,
	ConfigValueTypeJSON,
	ConfigValueTypeArray,
}


// SystemConfig represents a system configuration entry
// Maps to admin.system_configs table
type SystemConfig struct {
	ID           string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Category     string    `json:"category" gorm:"not null;size:50;index;uniqueIndex:idx_category_key"`
	Key          string    `json:"key" gorm:"not null;size:100;uniqueIndex:idx_category_key"`
	Value        string    `json:"value" gorm:"type:text"`
	ValueType    string    `json:"valueType" gorm:"column:value_type;not null;size:20"`
	Description  string    `json:"description" gorm:"size:500"`
	IsEncrypted  bool      `json:"isEncrypted" gorm:"column:is_encrypted;default:false"`
	IsRequired   bool      `json:"isRequired" gorm:"column:is_required;default:false"`
	IsReadonly   bool      `json:"isReadonly" gorm:"column:is_readonly;default:false"`
	DefaultValue string    `json:"defaultValue" gorm:"column:default_value;type:text"`
	Validation   string    `json:"validation" gorm:"type:text"` // JSON format validation rules
	CreatedAt    time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt    time.Time `json:"updatedAt" gorm:"column:updated_at"`
	CreatedBy    string    `json:"createdBy" gorm:"column:created_by;size:36"`
	UpdatedBy    string    `json:"updatedBy" gorm:"column:updated_by;size:36"`
}

// TableName returns the table name for SystemConfig
func (SystemConfig) TableName() string {
	return "admin.system_configs"
}

// SystemConfigHistory represents a configuration change history entry
// Maps to admin.system_config_histories table
type SystemConfigHistory struct {
	ID           string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	ConfigID     string    `json:"configId" gorm:"column:config_id;not null;size:36;index"`
	OldValue     string    `json:"oldValue" gorm:"column:old_value;type:text"`
	NewValue     string    `json:"newValue" gorm:"column:new_value;type:text"`
	ChangeReason string    `json:"changeReason" gorm:"column:change_reason;size:500"`
	ChangedBy    string    `json:"changedBy" gorm:"column:changed_by;not null;size:36"`
	ChangedAt    time.Time `json:"changedAt" gorm:"column:changed_at"`
	IPAddress    string    `json:"ipAddress" gorm:"column:ip_address;size:45"`
	UserAgent    string    `json:"userAgent" gorm:"column:user_agent;size:500"`
}

// TableName returns the table name for SystemConfigHistory
func (SystemConfigHistory) TableName() string {
	return "admin.system_config_histories"
}


// ConfigValidationRule defines validation rules for configuration values
// Stored as JSON in the validation column of system_configs table
type ConfigValidationRule struct {
	// Required indicates if the value is required (non-empty)
	Required bool `json:"required,omitempty"`

	// MinValue is the minimum value for INTEGER and FLOAT types
	MinValue *float64 `json:"minValue,omitempty"`

	// MaxValue is the maximum value for INTEGER and FLOAT types
	MaxValue *float64 `json:"maxValue,omitempty"`

	// MinLength is the minimum length for STRING type
	MinLength *int `json:"minLength,omitempty"`

	// MaxLength is the maximum length for STRING type
	MaxLength *int `json:"maxLength,omitempty"`

	// Pattern is a regex pattern for STRING type validation
	Pattern string `json:"pattern,omitempty"`

	// Enum is a list of allowed values for STRING type
	Enum []string `json:"enum,omitempty"`

	// Format specifies the format for STRING type (email, url, ip)
	Format string `json:"format,omitempty"`
}

// GetValidationRules parses the validation JSON string and returns ConfigValidationRule
// Returns nil if the validation string is empty or invalid
func (c *SystemConfig) GetValidationRules() *ConfigValidationRule {
	if c.Validation == "" {
		return nil
	}

	var rules ConfigValidationRule
	if err := json.Unmarshal([]byte(c.Validation), &rules); err != nil {
		return nil
	}

	return &rules
}

// SetValidationRules serializes ConfigValidationRule to JSON and sets it to the Validation field
func (c *SystemConfig) SetValidationRules(rules *ConfigValidationRule) error {
	if rules == nil {
		c.Validation = ""
		return nil
	}

	data, err := json.Marshal(rules)
	if err != nil {
		return err
	}

	c.Validation = string(data)
	return nil
}

// IsValidCategory checks if the given category is valid
func IsValidCategory(category string) bool {
	for _, c := range ValidConfigCategories {
		if c == category {
			return true
		}
	}
	return false
}

// IsValidValueType checks if the given value type is valid
func IsValidValueType(valueType string) bool {
	for _, t := range ValidConfigValueTypes {
		if t == valueType {
			return true
		}
	}
	return false
}


// ============================================================================
// Request/Response Types for API
// ============================================================================

// CreateSystemConfigRequest represents request to create a system config
type CreateSystemConfigRequest struct {
	Category     string                `json:"category" validate:"required"`
	Key          string                `json:"key" validate:"required"`
	Value        string                `json:"value"`
	ValueType    string                `json:"valueType" validate:"required"`
	Description  string                `json:"description"`
	IsEncrypted  bool                  `json:"isEncrypted"`
	IsRequired   bool                  `json:"isRequired"`
	IsReadonly   bool                  `json:"isReadonly"`
	DefaultValue string                `json:"defaultValue"`
	Validation   *ConfigValidationRule `json:"validation"`
}

// UpdateSystemConfigRequest represents request to update a system config
type UpdateSystemConfigRequest struct {
	Value        *string               `json:"value"`
	Description  *string               `json:"description"`
	IsEncrypted  *bool                 `json:"isEncrypted"`
	IsRequired   *bool                 `json:"isRequired"`
	IsReadonly   *bool                 `json:"isReadonly"`
	DefaultValue *string               `json:"defaultValue"`
	Validation   *ConfigValidationRule `json:"validation"`
	ChangeReason string                `json:"changeReason" validate:"required"`
}

// SystemConfigListRequest represents request to list system configs
type SystemConfigListRequest struct {
	Category string `query:"category"`
	Key      string `query:"key"`
	Page     int    `query:"page"`
	PerPage  int    `query:"per_page"`
}

// SystemConfigListResponse represents paginated system config list
type SystemConfigListResponse struct {
	Total   int64           `json:"total"`
	Page    int             `json:"page"`
	PerPage int             `json:"per_page"`
	Data    []*SystemConfig `json:"data"`
}

// SystemConfigHistoryListRequest represents request to list config history
type SystemConfigHistoryListRequest struct {
	ConfigID  string `query:"config_id"`
	ChangedBy string `query:"changed_by"`
	StartTime string `query:"start_time"`
	EndTime   string `query:"end_time"`
	Page      int    `query:"page"`
	PerPage   int    `query:"per_page"`
}

// SystemConfigHistoryListResponse represents paginated config history list
type SystemConfigHistoryListResponse struct {
	Total   int64                  `json:"total"`
	Page    int                    `json:"page"`
	PerPage int                    `json:"per_page"`
	Data    []*SystemConfigHistory `json:"data"`
}

// RollbackConfigRequest represents request to rollback a config
type RollbackConfigRequest struct {
	HistoryID    string `json:"historyId" validate:"required"`
	ChangeReason string `json:"changeReason" validate:"required"`
}

// ImportConfigsRequest represents request to import configs
type ImportConfigsRequest struct {
	Configs   []*SystemConfig `json:"configs" validate:"required"`
	Overwrite bool            `json:"overwrite"`
}

// ImportConfigsResponse represents response for import operation
type ImportConfigsResponse struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
	Errors  int `json:"errors"`
}

// InitializeConfigsResponse represents response for initialize operation
type InitializeConfigsResponse struct {
	Created int `json:"created"`
	Skipped int `json:"skipped"`
}

// ConfigCategoryInfo represents information about a config category
type ConfigCategoryInfo struct {
	Name        string    `json:"name"`
	Label       string    `json:"label"`
	Count       int       `json:"count"`
	LastUpdated time.Time `json:"lastUpdated"`
}

// ValidateConfigRequest represents request to validate a config value
type ValidateConfigRequest struct {
	ValueType  string                `json:"valueType" validate:"required"`
	Value      string                `json:"value" validate:"required"`
	Validation *ConfigValidationRule `json:"validation"`
}

// ValidateConfigResponse represents response for validation
type ValidateConfigResponse struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message,omitempty"`
}

// EncryptedValueMask is the mask shown for encrypted values in exports
const EncryptedValueMask = "***ENCRYPTED***"

// CategoryLabels maps category constants to human-readable labels
var CategoryLabels = map[string]string{
	ConfigCategoryPlatform:     "平台配置",
	ConfigCategorySecurity:     "安全配置",
	ConfigCategoryDatabase:     "数据库配置",
	ConfigCategoryRedis:        "Redis配置",
	ConfigCategoryJWT:          "JWT配置",
	ConfigCategoryOSS:          "OSS配置",
	ConfigCategorySMS:          "短信配置",
	ConfigCategoryLive:         "直播配置",
	ConfigCategoryPricing:      "资源定价",
	ConfigCategoryRateLimit:    "限流配置",
	ConfigCategoryMonitoring:   "监控配置",
	ConfigCategoryFeatureFlags: "功能开关",
}

// GetCategoryLabel returns the human-readable label for a category
func GetCategoryLabel(category string) string {
	if label, ok := CategoryLabels[category]; ok {
		return label
	}
	return category
}

// HistoryWithConfig represents a history record with associated config info
// Used for listing all histories across all configs
type HistoryWithConfig struct {
	ID           string    `json:"id"`
	ConfigID     string    `json:"configId"`
	OldValue     string    `json:"oldValue"`
	NewValue     string    `json:"newValue"`
	ChangeReason string    `json:"changeReason"`
	ChangedBy    string    `json:"changedBy"`
	ChangedAt    time.Time `json:"changedAt"`
	IPAddress    string    `json:"ipAddress"`
	UserAgent    string    `json:"userAgent"`
	Category     string    `json:"category"`
	ConfigKey    string    `json:"configKey"`
}

// AllHistoriesListResponse represents paginated all histories list
type AllHistoriesListResponse struct {
	Total   int64                `json:"total"`
	Page    int                  `json:"page"`
	PerPage int                  `json:"per_page"`
	Data    []*HistoryWithConfig `json:"data"`
}
