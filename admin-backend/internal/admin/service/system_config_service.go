package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"live-commerce-admin/internal/admin/model"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/logger"
)

// Service-level errors for system configuration
var (
	ErrConfigNotFound        = errors.New("configuration not found")
	ErrConfigAlreadyExists   = errors.New("configuration already exists")
	ErrConfigReadonly        = errors.New("configuration is readonly and cannot be modified")
	ErrConfigRequired        = errors.New("configuration is required and cannot be deleted")
	ErrConfigValidation      = errors.New("configuration value validation failed")
	ErrHistoryNotFound       = errors.New("history record not found")
	ErrInvalidCategory       = errors.New("invalid configuration category")
	ErrInvalidValueType      = errors.New("invalid configuration value type")
	ErrMissingChangeReason   = errors.New("change reason is required")
	ErrConfigEncryption      = errors.New("failed to encrypt configuration value")
	ErrConfigDecryption      = errors.New("failed to decrypt configuration value")
)

// SystemConfigService handles system configuration business logic
type SystemConfigService struct {
	repo          *repository.SystemConfigRepository
	log           *logger.Logger
	encryptionKey []byte // 32 bytes for AES-256
}

// NewSystemConfigService creates a new SystemConfigService
func NewSystemConfigService(repo *repository.SystemConfigRepository, log *logger.Logger, encryptionKey string) *SystemConfigService {
	// Derive a 32-byte key from the provided key using MD5 hash
	hash := md5.Sum([]byte(encryptionKey))
	key := append(hash[:], hash[:]...) // 32 bytes

	return &SystemConfigService{
		repo:          repo,
		log:           log,
		encryptionKey: key,
	}
}


// ============================================================================
// Encryption Methods
// ============================================================================

// encrypt encrypts a plaintext string using AES-256-GCM
func (s *SystemConfigService) encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt decrypts a ciphertext string using AES-256-GCM
func (s *SystemConfigService) decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

// ============================================================================
// CRUD Methods
// ============================================================================

// GetConfigs retrieves system configurations with pagination and optional filtering
// Validates: Requirements 2.1, 2.2
func (s *SystemConfigService) GetConfigs(ctx context.Context, category, keyFilter string, page, perPage int) (*model.SystemConfigListResponse, error) {
	result, err := s.repo.List(ctx, category, keyFilter, page, perPage)
	if err != nil {
		return nil, fmt.Errorf("failed to list configs: %w", err)
	}

	// Decrypt encrypted values for display (but mask them in the response)
	// Note: We don't decrypt here for security; encrypted values are masked
	return result, nil
}

// GetConfigByKey retrieves a system configuration by category and key
// Validates: Requirements 2.2
func (s *SystemConfigService) GetConfigByKey(ctx context.Context, category, key string) (*model.SystemConfig, error) {
	config, err := s.repo.GetByKey(ctx, category, key)
	if err != nil {
		if errors.Is(err, repository.ErrConfigNotFound) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	return config, nil
}

// GetConfigByID retrieves a system configuration by ID
func (s *SystemConfigService) GetConfigByID(ctx context.Context, id string) (*model.SystemConfig, error) {
	config, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrConfigNotFound) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	return config, nil
}


// CreateConfig creates a new system configuration
// Validates: Requirements 3.1, 1.4
func (s *SystemConfigService) CreateConfig(ctx context.Context, req *model.CreateSystemConfigRequest, adminID string) (*model.SystemConfig, error) {
	// Validate required fields
	if req.Category == "" || req.Key == "" || req.ValueType == "" {
		return nil, fmt.Errorf("%w: category, key, and valueType are required", ErrConfigValidation)
	}

	// Validate category
	if !model.IsValidCategory(req.Category) {
		return nil, ErrInvalidCategory
	}

	// Validate value type
	if !model.IsValidValueType(req.ValueType) {
		return nil, ErrInvalidValueType
	}

	// Create config model
	config := &model.SystemConfig{
		Category:     req.Category,
		Key:          req.Key,
		Value:        req.Value,
		ValueType:    req.ValueType,
		Description:  req.Description,
		IsEncrypted:  req.IsEncrypted,
		IsRequired:   req.IsRequired,
		IsReadonly:   req.IsReadonly,
		DefaultValue: req.DefaultValue,
		CreatedBy:    adminID,
		UpdatedBy:    adminID,
	}

	// Set validation rules if provided
	if req.Validation != nil {
		if err := config.SetValidationRules(req.Validation); err != nil {
			return nil, fmt.Errorf("failed to set validation rules: %w", err)
		}
	}

	// Validate the config value against rules
	if err := s.ValidateConfigValue(config); err != nil {
		return nil, err
	}

	// Encrypt value if needed (Requirement 1.4)
	if config.IsEncrypted && config.Value != "" {
		encryptedValue, err := s.encrypt(config.Value)
		if err != nil {
			s.log.Error("Failed to encrypt config value", "error", err)
			return nil, ErrConfigEncryption
		}
		config.Value = encryptedValue
	}

	// Create in repository
	if err := s.repo.Create(ctx, config); err != nil {
		if errors.Is(err, repository.ErrConfigAlreadyExists) {
			return nil, ErrConfigAlreadyExists
		}
		return nil, fmt.Errorf("failed to create config: %w", err)
	}

	s.log.Info("Config created", "category", config.Category, "key", config.Key, "admin_id", adminID)
	return config, nil
}

// UpdateConfig updates a system configuration
// Validates: Requirements 3.2, 3.3, 3.4, 3.6, 1.4
func (s *SystemConfigService) UpdateConfig(ctx context.Context, id string, req *model.UpdateSystemConfigRequest, adminID, ip, userAgent string) (*model.SystemConfig, error) {
	// Validate change reason (Requirement 3.3)
	if req.ChangeReason == "" {
		return nil, ErrMissingChangeReason
	}

	// Get existing config
	config, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrConfigNotFound) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	// Check readonly status (Requirement 3.4)
	if config.IsReadonly {
		return nil, ErrConfigReadonly
	}

	// Store old value for history
	oldValue := config.Value

	// Build updates map
	updates := make(map[string]interface{})

	if req.Value != nil {
		// Create a temporary config for validation
		tempConfig := *config
		tempConfig.Value = *req.Value

		// Update validation rules if provided
		if req.Validation != nil {
			if err := tempConfig.SetValidationRules(req.Validation); err != nil {
				return nil, fmt.Errorf("failed to set validation rules: %w", err)
			}
		}

		// Validate the new value (Requirement 3.2)
		if err := s.ValidateConfigValue(&tempConfig); err != nil {
			return nil, err
		}

		// Encrypt if needed (Requirement 1.4)
		newValue := *req.Value
		isEncrypted := config.IsEncrypted
		if req.IsEncrypted != nil {
			isEncrypted = *req.IsEncrypted
		}

		if isEncrypted && newValue != "" {
			encryptedValue, err := s.encrypt(newValue)
			if err != nil {
				s.log.Error("Failed to encrypt config value", "error", err)
				return nil, ErrConfigEncryption
			}
			newValue = encryptedValue
		}
		updates["value"] = newValue
	}

	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.IsEncrypted != nil {
		updates["is_encrypted"] = *req.IsEncrypted
	}
	if req.IsRequired != nil {
		updates["is_required"] = *req.IsRequired
	}
	if req.IsReadonly != nil {
		updates["is_readonly"] = *req.IsReadonly
	}
	if req.DefaultValue != nil {
		updates["default_value"] = *req.DefaultValue
	}
	if req.Validation != nil {
		validationJSON, err := json.Marshal(req.Validation)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal validation rules: %w", err)
		}
		updates["validation"] = string(validationJSON)
	}

	updates["updated_by"] = adminID

	// Update in repository
	updatedConfig, err := s.repo.Update(ctx, id, updates)
	if err != nil {
		return nil, fmt.Errorf("failed to update config: %w", err)
	}

	// Record history (Requirement 3.6)
	newValue := oldValue
	if req.Value != nil {
		newValue = *req.Value
	}

	history := &model.SystemConfigHistory{
		ConfigID:     id,
		OldValue:     oldValue,
		NewValue:     newValue,
		ChangeReason: req.ChangeReason,
		ChangedBy:    adminID,
		IPAddress:    ip,
		UserAgent:    userAgent,
	}

	if err := s.repo.CreateHistory(ctx, history); err != nil {
		s.log.Warn("Failed to create config history", "error", err)
	}

	s.log.Info("Config updated", "id", id, "category", config.Category, "key", config.Key, "admin_id", adminID)
	return updatedConfig, nil
}


// DeleteConfig deletes a system configuration
// Validates: Requirements 3.5, 3.6
func (s *SystemConfigService) DeleteConfig(ctx context.Context, id string, adminID, reason, ip, userAgent string) error {
	// Validate change reason
	if reason == "" {
		return ErrMissingChangeReason
	}

	// Get existing config
	config, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrConfigNotFound) {
			return ErrConfigNotFound
		}
		return fmt.Errorf("failed to get config: %w", err)
	}

	// Check required status (Requirement 3.5)
	if config.IsRequired {
		return ErrConfigRequired
	}

	// Record history before deletion (Requirement 3.6)
	history := &model.SystemConfigHistory{
		ConfigID:     id,
		OldValue:     config.Value,
		NewValue:     "", // Empty for deletion
		ChangeReason: fmt.Sprintf("DELETED: %s", reason),
		ChangedBy:    adminID,
		IPAddress:    ip,
		UserAgent:    userAgent,
	}

	if err := s.repo.CreateHistory(ctx, history); err != nil {
		s.log.Warn("Failed to create config history", "error", err)
	}

	// Delete histories first (foreign key constraint)
	if err := s.repo.DeleteHistoriesByConfigID(ctx, id); err != nil {
		s.log.Warn("Failed to delete config histories", "error", err)
	}

	// Delete config
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete config: %w", err)
	}

	s.log.Info("Config deleted", "id", id, "category", config.Category, "key", config.Key, "admin_id", adminID)
	return nil
}

// ============================================================================
// Category Methods
// ============================================================================

// GetCategories retrieves all configuration categories with counts
// Validates: Requirements 2.1
func (s *SystemConfigService) GetCategories(ctx context.Context) ([]*model.ConfigCategoryInfo, error) {
	return s.repo.GetCategories(ctx)
}

// GetConfigsByCategory retrieves all configurations for a specific category
// Validates: Requirements 2.2
func (s *SystemConfigService) GetConfigsByCategory(ctx context.Context, category string) ([]*model.SystemConfig, error) {
	if !model.IsValidCategory(category) {
		return nil, ErrInvalidCategory
	}
	return s.repo.ListByCategory(ctx, category)
}

// ============================================================================
// Validation Methods
// ============================================================================

// ValidateConfig validates a configuration's required fields and category
func (s *SystemConfigService) ValidateConfig(config *model.SystemConfig) error {
	if config.Category == "" {
		return fmt.Errorf("%w: category is required", ErrConfigValidation)
	}
	if config.Key == "" {
		return fmt.Errorf("%w: key is required", ErrConfigValidation)
	}
	if config.ValueType == "" {
		return fmt.Errorf("%w: valueType is required", ErrConfigValidation)
	}
	if !model.IsValidCategory(config.Category) {
		return ErrInvalidCategory
	}
	if !model.IsValidValueType(config.ValueType) {
		return ErrInvalidValueType
	}
	return nil
}

// ValidateConfigValue validates a configuration value against its type and rules
// Validates: Requirements 4.1, 4.2, 4.3, 4.4, 4.5, 4.6
func (s *SystemConfigService) ValidateConfigValue(config *model.SystemConfig) error {
	rules := config.GetValidationRules()

	// Check required
	if rules != nil && rules.Required && config.Value == "" {
		return fmt.Errorf("%w: value is required", ErrConfigValidation)
	}

	// Skip validation for empty optional values
	if config.Value == "" {
		return nil
	}

	switch config.ValueType {
	case model.ConfigValueTypeInteger:
		return s.validateIntegerValue(config.Value, rules)
	case model.ConfigValueTypeFloat:
		return s.validateFloatValue(config.Value, rules)
	case model.ConfigValueTypeBoolean:
		return s.validateBooleanValue(config.Value)
	case model.ConfigValueTypeString:
		return s.validateStringValue(config.Value, rules)
	case model.ConfigValueTypeJSON:
		return s.validateJSONValue(config.Value)
	case model.ConfigValueTypeArray:
		return s.validateArrayValue(config.Value)
	default:
		return ErrInvalidValueType
	}
}


// validateIntegerValue validates an INTEGER type value
// Validates: Requirements 4.1
func (s *SystemConfigService) validateIntegerValue(value string, rules *model.ConfigValidationRule) error {
	intVal, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: value must be a valid integer", ErrConfigValidation)
	}

	if rules != nil {
		if rules.MinValue != nil && float64(intVal) < *rules.MinValue {
			return fmt.Errorf("%w: value must be at least %v", ErrConfigValidation, *rules.MinValue)
		}
		if rules.MaxValue != nil && float64(intVal) > *rules.MaxValue {
			return fmt.Errorf("%w: value must be at most %v", ErrConfigValidation, *rules.MaxValue)
		}
	}

	return nil
}

// validateFloatValue validates a FLOAT type value
// Validates: Requirements 4.2
func (s *SystemConfigService) validateFloatValue(value string, rules *model.ConfigValidationRule) error {
	floatVal, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fmt.Errorf("%w: value must be a valid float", ErrConfigValidation)
	}

	if rules != nil {
		if rules.MinValue != nil && floatVal < *rules.MinValue {
			return fmt.Errorf("%w: value must be at least %v", ErrConfigValidation, *rules.MinValue)
		}
		if rules.MaxValue != nil && floatVal > *rules.MaxValue {
			return fmt.Errorf("%w: value must be at most %v", ErrConfigValidation, *rules.MaxValue)
		}
	}

	return nil
}

// validateBooleanValue validates a BOOLEAN type value
// Validates: Requirements 4.3
func (s *SystemConfigService) validateBooleanValue(value string) error {
	lower := strings.ToLower(value)
	if lower != "true" && lower != "false" {
		return fmt.Errorf("%w: value must be 'true' or 'false'", ErrConfigValidation)
	}
	return nil
}

// validateStringValue validates a STRING type value
// Validates: Requirements 4.4
func (s *SystemConfigService) validateStringValue(value string, rules *model.ConfigValidationRule) error {
	if rules == nil {
		return nil
	}

	// Check length constraints
	if rules.MinLength != nil && len(value) < *rules.MinLength {
		return fmt.Errorf("%w: value must be at least %d characters", ErrConfigValidation, *rules.MinLength)
	}
	if rules.MaxLength != nil && len(value) > *rules.MaxLength {
		return fmt.Errorf("%w: value must be at most %d characters", ErrConfigValidation, *rules.MaxLength)
	}

	// Check pattern (regex)
	if rules.Pattern != "" {
		matched, err := regexp.MatchString(rules.Pattern, value)
		if err != nil {
			return fmt.Errorf("%w: invalid pattern: %v", ErrConfigValidation, err)
		}
		if !matched {
			return fmt.Errorf("%w: value does not match pattern %s", ErrConfigValidation, rules.Pattern)
		}
	}

	// Check enum
	if len(rules.Enum) > 0 {
		found := false
		for _, allowed := range rules.Enum {
			if value == allowed {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("%w: value must be one of %v", ErrConfigValidation, rules.Enum)
		}
	}

	// Check format
	if rules.Format != "" {
		switch rules.Format {
		case "email":
			if _, err := mail.ParseAddress(value); err != nil {
				return fmt.Errorf("%w: value must be a valid email address", ErrConfigValidation)
			}
		case "url":
			if _, err := url.ParseRequestURI(value); err != nil {
				return fmt.Errorf("%w: value must be a valid URL", ErrConfigValidation)
			}
		case "ip":
			if !isValidIP(value) {
				return fmt.Errorf("%w: value must be a valid IP address", ErrConfigValidation)
			}
		}
	}

	return nil
}

// validateJSONValue validates a JSON type value
// Validates: Requirements 4.5
func (s *SystemConfigService) validateJSONValue(value string) error {
	var js interface{}
	if err := json.Unmarshal([]byte(value), &js); err != nil {
		return fmt.Errorf("%w: value must be valid JSON", ErrConfigValidation)
	}
	return nil
}

// validateArrayValue validates an ARRAY type value
// Validates: Requirements 4.6
func (s *SystemConfigService) validateArrayValue(value string) error {
	var arr []interface{}
	if err := json.Unmarshal([]byte(value), &arr); err != nil {
		return fmt.Errorf("%w: value must be a valid JSON array", ErrConfigValidation)
	}
	return nil
}

// isValidIP checks if a string is a valid IP address (IPv4 or IPv6)
func isValidIP(ip string) bool {
	// Simple regex for IPv4
	ipv4Pattern := `^(\d{1,3}\.){3}\d{1,3}$`
	if matched, _ := regexp.MatchString(ipv4Pattern, ip); matched {
		parts := strings.Split(ip, ".")
		for _, part := range parts {
			num, err := strconv.Atoi(part)
			if err != nil || num < 0 || num > 255 {
				return false
			}
		}
		return true
	}

	// Simple check for IPv6 (contains colons)
	if strings.Contains(ip, ":") {
		// Basic IPv6 validation
		return len(ip) >= 2 && len(ip) <= 45
	}

	return false
}


// ============================================================================
// History Methods
// ============================================================================

// GetConfigHistory retrieves change history for a configuration
// Validates: Requirements 5.1
func (s *SystemConfigService) GetConfigHistory(ctx context.Context, configID string, page, perPage int) (*model.SystemConfigHistoryListResponse, error) {
	// Verify config exists
	_, err := s.repo.GetByID(ctx, configID)
	if err != nil {
		if errors.Is(err, repository.ErrConfigNotFound) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	return s.repo.GetHistoryByConfigID(ctx, configID, page, perPage)
}

// RollbackConfig rolls back a configuration to a previous value
// Validates: Requirements 5.2, 5.3, 5.4
func (s *SystemConfigService) RollbackConfig(ctx context.Context, configID, historyID string, adminID, reason, ip, userAgent string) (*model.SystemConfig, error) {
	// Validate change reason
	if reason == "" {
		return nil, ErrMissingChangeReason
	}

	// Get existing config
	config, err := s.repo.GetByID(ctx, configID)
	if err != nil {
		if errors.Is(err, repository.ErrConfigNotFound) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	// Check readonly status (Requirement 5.4)
	if config.IsReadonly {
		return nil, ErrConfigReadonly
	}

	// Get history record
	history, err := s.repo.GetHistoryByID(ctx, historyID)
	if err != nil {
		if errors.Is(err, repository.ErrHistoryNotFound) {
			return nil, ErrHistoryNotFound
		}
		return nil, fmt.Errorf("failed to get history: %w", err)
	}

	// Verify history belongs to this config
	if history.ConfigID != configID {
		return nil, ErrHistoryNotFound
	}

	// Store current value for new history record
	currentValue := config.Value

	// Rollback to old value (Requirement 5.2)
	rollbackValue := history.OldValue

	// If the config is encrypted, we need to handle the value appropriately
	// The old_value in history should already be in the correct format
	updates := map[string]interface{}{
		"value":      rollbackValue,
		"updated_by": adminID,
	}

	updatedConfig, err := s.repo.Update(ctx, configID, updates)
	if err != nil {
		return nil, fmt.Errorf("failed to rollback config: %w", err)
	}

	// Record rollback in history (Requirement 5.3)
	rollbackHistory := &model.SystemConfigHistory{
		ConfigID:     configID,
		OldValue:     currentValue,
		NewValue:     rollbackValue,
		ChangeReason: fmt.Sprintf("ROLLBACK: %s (from history %s)", reason, historyID),
		ChangedBy:    adminID,
		IPAddress:    ip,
		UserAgent:    userAgent,
	}

	if err := s.repo.CreateHistory(ctx, rollbackHistory); err != nil {
		s.log.Warn("Failed to create rollback history", "error", err)
	}

	s.log.Info("Config rolled back", "id", configID, "history_id", historyID, "admin_id", adminID)
	return updatedConfig, nil
}

// ============================================================================
// Import/Export Methods
// ============================================================================

// ExportConfigs exports configurations, optionally filtered by category
// Validates: Requirements 6.1, 6.2
func (s *SystemConfigService) ExportConfigs(ctx context.Context, category string) ([]*model.SystemConfig, error) {
	var configs []*model.SystemConfig
	var err error

	if category != "" {
		if !model.IsValidCategory(category) {
			return nil, ErrInvalidCategory
		}
		configs, err = s.repo.ListByCategory(ctx, category)
	} else {
		configs, err = s.repo.GetAllConfigs(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to export configs: %w", err)
	}

	// Mask encrypted values (Requirement 6.2)
	for _, config := range configs {
		if config.IsEncrypted {
			config.Value = model.EncryptedValueMask
		}
	}

	return configs, nil
}

// ImportConfigs imports configurations
// Validates: Requirements 6.3, 6.4
func (s *SystemConfigService) ImportConfigs(ctx context.Context, req *model.ImportConfigsRequest, adminID string) (*model.ImportConfigsResponse, error) {
	response := &model.ImportConfigsResponse{}

	for _, config := range req.Configs {
		// Skip encrypted values that are masked
		if config.Value == model.EncryptedValueMask {
			response.Skipped++
			continue
		}

		// Validate config
		if err := s.ValidateConfig(config); err != nil {
			s.log.Warn("Invalid config during import", "category", config.Category, "key", config.Key, "error", err)
			response.Errors++
			continue
		}

		// Check if config exists
		exists, err := s.repo.ExistsByKey(ctx, config.Category, config.Key)
		if err != nil {
			s.log.Warn("Failed to check config existence", "error", err)
			response.Errors++
			continue
		}

		if exists {
			if !req.Overwrite {
				// Skip existing config (Requirement 6.3)
				response.Skipped++
				continue
			}

			// Update existing config
			existingConfig, err := s.repo.GetByKey(ctx, config.Category, config.Key)
			if err != nil {
				response.Errors++
				continue
			}

			// Don't update readonly configs
			if existingConfig.IsReadonly {
				response.Skipped++
				continue
			}

			updates := map[string]interface{}{
				"value":         config.Value,
				"description":   config.Description,
				"is_encrypted":  config.IsEncrypted,
				"is_required":   config.IsRequired,
				"is_readonly":   config.IsReadonly,
				"default_value": config.DefaultValue,
				"validation":    config.Validation,
				"updated_by":    adminID,
			}

			if _, err := s.repo.Update(ctx, existingConfig.ID, updates); err != nil {
				response.Errors++
				continue
			}
			response.Updated++
		} else {
			// Create new config
			config.CreatedBy = adminID
			config.UpdatedBy = adminID

			// Encrypt if needed
			if config.IsEncrypted && config.Value != "" {
				encryptedValue, err := s.encrypt(config.Value)
				if err != nil {
					response.Errors++
					continue
				}
				config.Value = encryptedValue
			}

			if err := s.repo.Create(ctx, config); err != nil {
				response.Errors++
				continue
			}
			response.Created++
		}
	}

	s.log.Info("Configs imported", "created", response.Created, "updated", response.Updated, "skipped", response.Skipped, "errors", response.Errors)
	return response, nil
}


// ============================================================================
// Initialization Methods
// ============================================================================

// DefaultConfigs defines the default system configurations
var DefaultConfigs = []*model.SystemConfig{
	// Platform configs
	{
		Category:    model.ConfigCategoryPlatform,
		Key:         "platform_name",
		Value:       "直播电商平台",
		ValueType:   model.ConfigValueTypeString,
		Description: "平台名称",
		IsRequired:  true,
	},
	{
		Category:    model.ConfigCategoryPlatform,
		Key:         "platform_logo",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "平台Logo URL",
	},
	{
		Category:    model.ConfigCategoryPlatform,
		Key:         "contact_email",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "联系邮箱",
		Validation:  `{"format":"email"}`,
	},

	// Security configs
	{
		Category:    model.ConfigCategorySecurity,
		Key:         "password_min_length",
		Value:       "8",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "密码最小长度",
		IsRequired:  true,
		Validation:  `{"minValue":6,"maxValue":32}`,
	},
	{
		Category:    model.ConfigCategorySecurity,
		Key:         "login_fail_lock_count",
		Value:       "5",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "登录失败锁定次数",
		IsRequired:  true,
		Validation:  `{"minValue":3,"maxValue":10}`,
	},
	{
		Category:    model.ConfigCategorySecurity,
		Key:         "login_fail_lock_duration",
		Value:       "30",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "登录失败锁定时长(分钟)",
		IsRequired:  true,
		Validation:  `{"minValue":5,"maxValue":1440}`,
	},

	// JWT configs
	{
		Category:    model.ConfigCategoryJWT,
		Key:         "access_token_expire",
		Value:       "3600",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "访问令牌过期时间(秒)",
		IsRequired:  true,
		Validation:  `{"minValue":300,"maxValue":86400}`,
	},
	{
		Category:    model.ConfigCategoryJWT,
		Key:         "refresh_token_expire",
		Value:       "604800",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "刷新令牌过期时间(秒)",
		IsRequired:  true,
		Validation:  `{"minValue":3600,"maxValue":2592000}`,
	},
	{
		Category:    model.ConfigCategoryJWT,
		Key:         "admin_jwt_secret",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "管理端JWT密钥(留空则使用配置文件)",
		IsEncrypted: true,
		Validation:  `{"minLength":16,"maxLength":128}`,
	},
	{
		Category:    model.ConfigCategoryJWT,
		Key:         "tenant_operator_jwt_secret",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "租户运营端JWT密钥(留空则使用配置文件)",
		IsEncrypted: true,
		Validation:  `{"minLength":16,"maxLength":128}`,
	},
	{
		Category:    model.ConfigCategoryJWT,
		Key:         "tenant_user_jwt_secret",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "租户用户端JWT密钥(留空则使用配置文件)",
		IsEncrypted: true,
		Validation:  `{"minLength":16,"maxLength":128}`,
	},

	// Rate limit configs
	{
		Category:    model.ConfigCategoryRateLimit,
		Key:         "api_rate_limit",
		Value:       "100",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "API限流阈值(请求/分钟)",
		IsRequired:  true,
		Validation:  `{"minValue":10,"maxValue":10000}`,
	},
	{
		Category:    model.ConfigCategoryRateLimit,
		Key:         "login_rate_limit",
		Value:       "10",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "登录限流阈值(请求/分钟)",
		IsRequired:  true,
		Validation:  `{"minValue":3,"maxValue":100}`,
	},

	// Feature flags
	{
		Category:    model.ConfigCategoryFeatureFlags,
		Key:         "enable_registration",
		Value:       "true",
		ValueType:   model.ConfigValueTypeBoolean,
		Description: "是否开放注册",
	},
	{
		Category:    model.ConfigCategoryFeatureFlags,
		Key:         "enable_live_commerce",
		Value:       "true",
		ValueType:   model.ConfigValueTypeBoolean,
		Description: "是否启用直播带货功能",
	},
	{
		Category:    model.ConfigCategoryFeatureFlags,
		Key:         "maintenance_mode",
		Value:       "false",
		ValueType:   model.ConfigValueTypeBoolean,
		Description: "维护模式",
	},

	// Pricing configs
	{
		Category:    model.ConfigCategoryPricing,
		Key:         "traffic_price_per_gb",
		Value:       "0.5",
		ValueType:   model.ConfigValueTypeFloat,
		Description: "流量单价(元/GB)",
		IsRequired:  true,
		Validation:  `{"minValue":0,"maxValue":100}`,
	},
	{
		Category:    model.ConfigCategoryPricing,
		Key:         "sms_price_per_message",
		Value:       "0.05",
		ValueType:   model.ConfigValueTypeFloat,
		Description: "短信单价(元/条)",
		IsRequired:  true,
		Validation:  `{"minValue":0,"maxValue":10}`,
	},
	{
		Category:    model.ConfigCategoryPricing,
		Key:         "oss_price_per_gb",
		Value:       "0.12",
		ValueType:   model.ConfigValueTypeFloat,
		Description: "OSS存储单价(元/GB/月)",
		IsRequired:  true,
		Validation:  `{"minValue":0,"maxValue":100}`,
	},

	// Live streaming configs (Aliyun)
	{
		Category:    model.ConfigCategoryLive,
		Key:         "access_key_id",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "阿里云 AccessKey ID",
		IsRequired:  true,
		IsEncrypted: true,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "access_key_secret",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "阿里云 AccessKey Secret",
		IsRequired:  true,
		IsEncrypted: true,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "region_id",
		Value:       "cn-shanghai",
		ValueType:   model.ConfigValueTypeString,
		Description: "阿里云区域ID",
		IsRequired:  true,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "push_domain",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "推流域名",
		IsRequired:  true,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "pull_domain",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "播流域名",
		IsRequired:  true,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "push_auth_key",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "推流鉴权Key",
		IsEncrypted: true,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "pull_auth_key",
		Value:       "",
		ValueType:   model.ConfigValueTypeString,
		Description: "播流鉴权Key",
		IsEncrypted: true,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "app_name",
		Value:       "live",
		ValueType:   model.ConfigValueTypeString,
		Description: "直播应用名称",
		IsRequired:  true,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "auth_expire_time",
		Value:       "3600",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "鉴权URL有效期(秒)",
		IsRequired:  true,
		Validation:  `{"minValue":60,"maxValue":86400}`,
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "traffic_sync_enabled",
		Value:       "false",
		ValueType:   model.ConfigValueTypeBoolean,
		Description: "是否启用流量自动同步",
	},
	{
		Category:    model.ConfigCategoryLive,
		Key:         "traffic_sync_interval",
		Value:       "300",
		ValueType:   model.ConfigValueTypeInteger,
		Description: "流量同步间隔(秒)",
		Validation:  `{"minValue":60,"maxValue":3600}`,
	},
}

// InitializeDefaultConfigs initializes default system configurations
// Validates: Requirements 14.1, 14.2, 14.3, 14.4
func (s *SystemConfigService) InitializeDefaultConfigs(ctx context.Context, adminID string) (*model.InitializeConfigsResponse, error) {
	response := &model.InitializeConfigsResponse{}

	for _, defaultConfig := range DefaultConfigs {
		// Check if config already exists (Requirement 14.3)
		exists, err := s.repo.ExistsByKey(ctx, defaultConfig.Category, defaultConfig.Key)
		if err != nil {
			s.log.Warn("Failed to check config existence", "category", defaultConfig.Category, "key", defaultConfig.Key, "error", err)
			continue
		}

		if exists {
			// Skip existing config
			response.Skipped++
			continue
		}

		// Create new config
		config := &model.SystemConfig{
			Category:     defaultConfig.Category,
			Key:          defaultConfig.Key,
			Value:        defaultConfig.Value,
			ValueType:    defaultConfig.ValueType,
			Description:  defaultConfig.Description,
			IsEncrypted:  defaultConfig.IsEncrypted,
			IsRequired:   defaultConfig.IsRequired,
			IsReadonly:   defaultConfig.IsReadonly,
			DefaultValue: defaultConfig.Value,
			Validation:   defaultConfig.Validation,
			CreatedBy:    adminID,
			UpdatedBy:    adminID,
		}

		if err := s.repo.Create(ctx, config); err != nil {
			s.log.Warn("Failed to create default config", "category", config.Category, "key", config.Key, "error", err)
			continue
		}

		response.Created++
	}

	s.log.Info("Default configs initialized", "created", response.Created, "skipped", response.Skipped)
	return response, nil
}

// ============================================================================
// Decryption Helper (for internal use)
// ============================================================================

// GetDecryptedValue returns the decrypted value of an encrypted config
// This is for internal use only (e.g., by tenant backend)
func (s *SystemConfigService) GetDecryptedValue(ctx context.Context, category, key string) (string, error) {
	config, err := s.repo.GetByKey(ctx, category, key)
	if err != nil {
		if errors.Is(err, repository.ErrConfigNotFound) {
			return "", ErrConfigNotFound
		}
		return "", fmt.Errorf("failed to get config: %w", err)
	}

	if !config.IsEncrypted {
		return config.Value, nil
	}

	decryptedValue, err := s.decrypt(config.Value)
	if err != nil {
		s.log.Error("Failed to decrypt config value", "category", category, "key", key, "error", err)
		return "", ErrConfigDecryption
	}

	return decryptedValue, nil
}

// ============================================================================
// All Histories Methods
// ============================================================================

// GetAllHistories retrieves all history records with pagination and optional filtering
// Validates: Requirements 10.1, 10.2
func (s *SystemConfigService) GetAllHistories(ctx context.Context, category, changedBy string, startTime, endTime *string, page, perPage int) (*model.AllHistoriesListResponse, error) {
	var startTimeParsed, endTimeParsed *time.Time

	// Parse time strings if provided
	if startTime != nil && *startTime != "" {
		t, err := time.Parse(time.RFC3339, *startTime)
		if err != nil {
			// Try parsing as date only
			t, err = time.Parse("2006-01-02", *startTime)
			if err != nil {
				return nil, fmt.Errorf("invalid start_time format: %w", err)
			}
		}
		startTimeParsed = &t
	}

	if endTime != nil && *endTime != "" {
		t, err := time.Parse(time.RFC3339, *endTime)
		if err != nil {
			// Try parsing as date only and set to end of day
			t, err = time.Parse("2006-01-02", *endTime)
			if err != nil {
				return nil, fmt.Errorf("invalid end_time format: %w", err)
			}
			t = t.Add(24*time.Hour - time.Second) // End of day
		}
		endTimeParsed = &t
	}

	return s.repo.ListAllHistories(ctx, category, changedBy, startTimeParsed, endTimeParsed, page, perPage)
}
