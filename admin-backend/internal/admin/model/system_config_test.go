package model

import (
	"encoding/json"
	"testing"
)

func TestSystemConfig_TableName(t *testing.T) {
	config := SystemConfig{}
	expected := "admin.system_configs"
	if got := config.TableName(); got != expected {
		t.Errorf("SystemConfig.TableName() = %v, want %v", got, expected)
	}
}

func TestSystemConfigHistory_TableName(t *testing.T) {
	history := SystemConfigHistory{}
	expected := "admin.system_config_histories"
	if got := history.TableName(); got != expected {
		t.Errorf("SystemConfigHistory.TableName() = %v, want %v", got, expected)
	}
}

func TestIsValidCategory(t *testing.T) {
	tests := []struct {
		name     string
		category string
		want     bool
	}{
		{"valid PLATFORM", ConfigCategoryPlatform, true},
		{"valid SECURITY", ConfigCategorySecurity, true},
		{"valid DATABASE", ConfigCategoryDatabase, true},
		{"valid REDIS", ConfigCategoryRedis, true},
		{"valid JWT", ConfigCategoryJWT, true},
		{"valid OSS", ConfigCategoryOSS, true},
		{"valid SMS", ConfigCategorySMS, true},
		{"valid RATE_LIMIT", ConfigCategoryRateLimit, true},
		{"valid MONITORING", ConfigCategoryMonitoring, true},
		{"valid FEATURE_FLAGS", ConfigCategoryFeatureFlags, true},
		{"invalid category", "INVALID", false},
		{"empty category", "", false},
		{"lowercase category", "platform", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidCategory(tt.category); got != tt.want {
				t.Errorf("IsValidCategory(%q) = %v, want %v", tt.category, got, tt.want)
			}
		})
	}
}

func TestIsValidValueType(t *testing.T) {
	tests := []struct {
		name      string
		valueType string
		want      bool
	}{
		{"valid STRING", ConfigValueTypeString, true},
		{"valid INTEGER", ConfigValueTypeInteger, true},
		{"valid FLOAT", ConfigValueTypeFloat, true},
		{"valid BOOLEAN", ConfigValueTypeBoolean, true},
		{"valid JSON", ConfigValueTypeJSON, true},
		{"valid ARRAY", ConfigValueTypeArray, true},
		{"invalid type", "INVALID", false},
		{"empty type", "", false},
		{"lowercase type", "string", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidValueType(tt.valueType); got != tt.want {
				t.Errorf("IsValidValueType(%q) = %v, want %v", tt.valueType, got, tt.want)
			}
		})
	}
}

func TestGetCategoryLabel(t *testing.T) {
	tests := []struct {
		name     string
		category string
		want     string
	}{
		{"PLATFORM label", ConfigCategoryPlatform, "平台配置"},
		{"SECURITY label", ConfigCategorySecurity, "安全配置"},
		{"DATABASE label", ConfigCategoryDatabase, "数据库配置"},
		{"unknown category returns itself", "UNKNOWN", "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetCategoryLabel(tt.category); got != tt.want {
				t.Errorf("GetCategoryLabel(%q) = %v, want %v", tt.category, got, tt.want)
			}
		})
	}
}


func TestSystemConfig_GetValidationRules(t *testing.T) {
	tests := []struct {
		name       string
		validation string
		wantNil    bool
		checkFunc  func(*ConfigValidationRule) bool
	}{
		{
			name:       "empty validation returns nil",
			validation: "",
			wantNil:    true,
		},
		{
			name:       "invalid JSON returns nil",
			validation: "not valid json",
			wantNil:    true,
		},
		{
			name:       "valid validation with minValue",
			validation: `{"minValue": 10}`,
			wantNil:    false,
			checkFunc: func(r *ConfigValidationRule) bool {
				return r.MinValue != nil && *r.MinValue == 10
			},
		},
		{
			name:       "valid validation with pattern",
			validation: `{"pattern": "^[a-z]+$"}`,
			wantNil:    false,
			checkFunc: func(r *ConfigValidationRule) bool {
				return r.Pattern == "^[a-z]+$"
			},
		},
		{
			name:       "valid validation with enum",
			validation: `{"enum": ["a", "b", "c"]}`,
			wantNil:    false,
			checkFunc: func(r *ConfigValidationRule) bool {
				return len(r.Enum) == 3 && r.Enum[0] == "a"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &SystemConfig{Validation: tt.validation}
			got := config.GetValidationRules()
			if tt.wantNil {
				if got != nil {
					t.Errorf("GetValidationRules() = %v, want nil", got)
				}
			} else {
				if got == nil {
					t.Error("GetValidationRules() = nil, want non-nil")
				} else if tt.checkFunc != nil && !tt.checkFunc(got) {
					t.Errorf("GetValidationRules() validation check failed")
				}
			}
		})
	}
}

func TestSystemConfig_SetValidationRules(t *testing.T) {
	t.Run("nil rules sets empty validation", func(t *testing.T) {
		config := &SystemConfig{Validation: "existing"}
		err := config.SetValidationRules(nil)
		if err != nil {
			t.Errorf("SetValidationRules(nil) error = %v", err)
		}
		if config.Validation != "" {
			t.Errorf("SetValidationRules(nil) Validation = %q, want empty", config.Validation)
		}
	})

	t.Run("valid rules are serialized correctly", func(t *testing.T) {
		config := &SystemConfig{}
		minVal := 10.0
		maxVal := 100.0
		rules := &ConfigValidationRule{
			Required: true,
			MinValue: &minVal,
			MaxValue: &maxVal,
		}
		err := config.SetValidationRules(rules)
		if err != nil {
			t.Errorf("SetValidationRules() error = %v", err)
		}

		// Verify by parsing back
		var parsed ConfigValidationRule
		if err := json.Unmarshal([]byte(config.Validation), &parsed); err != nil {
			t.Errorf("Failed to parse validation JSON: %v", err)
		}
		if !parsed.Required {
			t.Error("Parsed Required = false, want true")
		}
		if parsed.MinValue == nil || *parsed.MinValue != 10.0 {
			t.Error("Parsed MinValue incorrect")
		}
		if parsed.MaxValue == nil || *parsed.MaxValue != 100.0 {
			t.Error("Parsed MaxValue incorrect")
		}
	})
}

func TestConfigConstants(t *testing.T) {
	// Verify all categories are in ValidConfigCategories
	expectedCategories := []string{
		"PLATFORM", "SECURITY", "DATABASE", "REDIS", "JWT",
		"OSS", "SMS", "LIVE", "PRICING", "RATE_LIMIT", "MONITORING", "FEATURE_FLAGS",
	}
	if len(ValidConfigCategories) != len(expectedCategories) {
		t.Errorf("ValidConfigCategories has %d items, want %d", len(ValidConfigCategories), len(expectedCategories))
	}

	// Verify all value types are in ValidConfigValueTypes
	expectedTypes := []string{"STRING", "INTEGER", "FLOAT", "BOOLEAN", "JSON", "ARRAY"}
	if len(ValidConfigValueTypes) != len(expectedTypes) {
		t.Errorf("ValidConfigValueTypes has %d items, want %d", len(ValidConfigValueTypes), len(expectedTypes))
	}

	// Verify EncryptedValueMask
	if EncryptedValueMask != "***ENCRYPTED***" {
		t.Errorf("EncryptedValueMask = %q, want %q", EncryptedValueMask, "***ENCRYPTED***")
	}
}
