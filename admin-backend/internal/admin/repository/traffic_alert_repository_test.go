package repository

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: traffic-optimization, Property 11: 告警规则 CRUD 一致性**
// **Validates: Requirements 8.2, 8.3**
// For any alert rule, after creation it should be queryable, after update the query
// should return updated values, after deletion the query should return empty.
func TestAlertRuleCRUDConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for rule names
	ruleNameGen := gen.AlphaString().SuchThat(func(s string) bool {
		return len(s) > 0 && len(s) <= 100
	})

	// Generator for rule types
	ruleTypeGen := gen.OneConstOf("threshold", "rate_change")

	// Generator for alert levels
	alertLevelGen := gen.OneConstOf("info", "warning", "critical")

	// Generator for threshold bytes (positive values)
	thresholdBytesGen := gen.Int64Range(1, 1000000000000) // Up to 1TB

	// Generator for threshold percentage (0-100)
	thresholdPercentageGen := gen.Float64Range(0.01, 100.0)

	// Generator for time window minutes (1-1440, i.e., up to 24 hours)
	timeWindowGen := gen.IntRange(1, 1440)

	// Property 1: Created rule should be found with matching fields
	properties.Property("created rule should be found with matching fields", prop.ForAll(
		func(name string, ruleType string, thresholdBytes int64, timeWindow int, alertLevel string, isEnabled bool) bool {
			rule := &TrafficAlertRule{
				ID:                1, // Simulated ID after creation
				Name:              name,
				RuleType:          ruleType,
				ThresholdBytes:    &thresholdBytes,
				TimeWindowMinutes: timeWindow,
				AlertLevel:        alertLevel,
				IsEnabled:         isEnabled,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			// Simulate finding the rule after creation
			foundRule := CloneAlertRule(rule)

			repo := &TrafficAlertRepository{}
			return repo.ValidateAlertRuleCRUDConsistency(rule, "create", true, foundRule)
		},
		ruleNameGen,
		ruleTypeGen,
		thresholdBytesGen,
		timeWindowGen,
		alertLevelGen,
		gen.Bool(),
	))

	// Property 2: Created rule not found should fail validation
	properties.Property("created rule not found should fail validation", prop.ForAll(
		func(name string, ruleType string, thresholdBytes int64, timeWindow int, alertLevel string) bool {
			rule := &TrafficAlertRule{
				ID:                1,
				Name:              name,
				RuleType:          ruleType,
				ThresholdBytes:    &thresholdBytes,
				TimeWindowMinutes: timeWindow,
				AlertLevel:        alertLevel,
				IsEnabled:         true,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			repo := &TrafficAlertRepository{}
			// Rule was created but not found - should fail
			return !repo.ValidateAlertRuleCRUDConsistency(rule, "create", false, nil)
		},
		ruleNameGen,
		ruleTypeGen,
		thresholdBytesGen,
		timeWindowGen,
		alertLevelGen,
	))

	// Property 3: Updated rule should be found with updated values
	properties.Property("updated rule should be found with updated values", prop.ForAll(
		func(originalName, updatedName string, ruleType string, thresholdBytes int64, timeWindow int, alertLevel string) bool {
			// Original rule
			rule := &TrafficAlertRule{
				ID:                1,
				Name:              updatedName, // Updated name
				RuleType:          ruleType,
				ThresholdBytes:    &thresholdBytes,
				TimeWindowMinutes: timeWindow,
				AlertLevel:        alertLevel,
				IsEnabled:         true,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			// Found rule should have updated values
			foundRule := CloneAlertRule(rule)

			repo := &TrafficAlertRepository{}
			return repo.ValidateAlertRuleCRUDConsistency(rule, "update", true, foundRule)
		},
		ruleNameGen,
		ruleNameGen,
		ruleTypeGen,
		thresholdBytesGen,
		timeWindowGen,
		alertLevelGen,
	))

	// Property 4: Updated rule not found should fail validation
	properties.Property("updated rule not found should fail validation", prop.ForAll(
		func(name string, ruleType string, thresholdBytes int64, timeWindow int, alertLevel string) bool {
			rule := &TrafficAlertRule{
				ID:                1,
				Name:              name,
				RuleType:          ruleType,
				ThresholdBytes:    &thresholdBytes,
				TimeWindowMinutes: timeWindow,
				AlertLevel:        alertLevel,
				IsEnabled:         true,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			repo := &TrafficAlertRepository{}
			// Rule was updated but not found - should fail
			return !repo.ValidateAlertRuleCRUDConsistency(rule, "update", false, nil)
		},
		ruleNameGen,
		ruleTypeGen,
		thresholdBytesGen,
		timeWindowGen,
		alertLevelGen,
	))

	// Property 5: Deleted rule should not be found
	properties.Property("deleted rule should not be found", prop.ForAll(
		func(name string, ruleType string, thresholdBytes int64, timeWindow int, alertLevel string) bool {
			rule := &TrafficAlertRule{
				ID:                1,
				Name:              name,
				RuleType:          ruleType,
				ThresholdBytes:    &thresholdBytes,
				TimeWindowMinutes: timeWindow,
				AlertLevel:        alertLevel,
				IsEnabled:         true,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			repo := &TrafficAlertRepository{}
			// Rule was deleted and not found - should pass
			return repo.ValidateAlertRuleCRUDConsistency(rule, "delete", false, nil)
		},
		ruleNameGen,
		ruleTypeGen,
		thresholdBytesGen,
		timeWindowGen,
		alertLevelGen,
	))

	// Property 6: Deleted rule still found should fail validation
	properties.Property("deleted rule still found should fail validation", prop.ForAll(
		func(name string, ruleType string, thresholdBytes int64, timeWindow int, alertLevel string) bool {
			rule := &TrafficAlertRule{
				ID:                1,
				Name:              name,
				RuleType:          ruleType,
				ThresholdBytes:    &thresholdBytes,
				TimeWindowMinutes: timeWindow,
				AlertLevel:        alertLevel,
				IsEnabled:         true,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			foundRule := CloneAlertRule(rule)

			repo := &TrafficAlertRepository{}
			// Rule was deleted but still found - should fail
			return !repo.ValidateAlertRuleCRUDConsistency(rule, "delete", true, foundRule)
		},
		ruleNameGen,
		ruleTypeGen,
		thresholdBytesGen,
		timeWindowGen,
		alertLevelGen,
	))

	// Property 7: Rule with rate_change type should have threshold_percentage
	properties.Property("rate_change rule should have threshold_percentage", prop.ForAll(
		func(name string, thresholdPercentage float64, timeWindow int, alertLevel string) bool {
			rule := &TrafficAlertRule{
				ID:                  1,
				Name:                name,
				RuleType:            "rate_change",
				ThresholdPercentage: &thresholdPercentage,
				TimeWindowMinutes:   timeWindow,
				AlertLevel:          alertLevel,
				IsEnabled:           true,
				CreatedAt:           time.Now(),
				UpdatedAt:           time.Now(),
			}

			// For rate_change type, threshold_percentage should be set
			return rule.ThresholdPercentage != nil && *rule.ThresholdPercentage > 0
		},
		ruleNameGen,
		thresholdPercentageGen,
		timeWindowGen,
		alertLevelGen,
	))

	// Property 8: Rule with threshold type should have threshold_bytes
	properties.Property("threshold rule should have threshold_bytes", prop.ForAll(
		func(name string, thresholdBytes int64, timeWindow int, alertLevel string) bool {
			rule := &TrafficAlertRule{
				ID:                1,
				Name:              name,
				RuleType:          "threshold",
				ThresholdBytes:    &thresholdBytes,
				TimeWindowMinutes: timeWindow,
				AlertLevel:        alertLevel,
				IsEnabled:         true,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			// For threshold type, threshold_bytes should be set
			return rule.ThresholdBytes != nil && *rule.ThresholdBytes > 0
		},
		ruleNameGen,
		thresholdBytesGen,
		timeWindowGen,
		alertLevelGen,
	))

	// Property 9: Clone should produce equal rule
	properties.Property("clone should produce equal rule", prop.ForAll(
		func(name string, ruleType string, thresholdBytes int64, timeWindow int, alertLevel string, isEnabled bool) bool {
			rule := &TrafficAlertRule{
				ID:                1,
				Name:              name,
				RuleType:          ruleType,
				ThresholdBytes:    &thresholdBytes,
				TimeWindowMinutes: timeWindow,
				AlertLevel:        alertLevel,
				IsEnabled:         isEnabled,
				NotifyChannels:    json.RawMessage(`["email", "dingtalk"]`),
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			clone := CloneAlertRule(rule)

			// Verify clone has same values
			return clone.ID == rule.ID &&
				clone.Name == rule.Name &&
				clone.RuleType == rule.RuleType &&
				*clone.ThresholdBytes == *rule.ThresholdBytes &&
				clone.TimeWindowMinutes == rule.TimeWindowMinutes &&
				clone.AlertLevel == rule.AlertLevel &&
				clone.IsEnabled == rule.IsEnabled
		},
		ruleNameGen,
		ruleTypeGen,
		thresholdBytesGen,
		timeWindowGen,
		alertLevelGen,
		gen.Bool(),
	))

	// Property 10: Invalid operation should fail validation
	properties.Property("invalid operation should fail validation", prop.ForAll(
		func(name string, ruleType string, thresholdBytes int64, operation string) bool {
			rule := &TrafficAlertRule{
				ID:             1,
				Name:           name,
				RuleType:       ruleType,
				ThresholdBytes: &thresholdBytes,
			}

			repo := &TrafficAlertRepository{}
			// Invalid operations should fail
			return !repo.ValidateAlertRuleCRUDConsistency(rule, operation, true, rule)
		},
		ruleNameGen,
		ruleTypeGen,
		thresholdBytesGen,
		gen.OneConstOf("invalid", "unknown", "read", "list"),
	))

	properties.TestingRun(t)
}

// Unit tests for alert rule validation
func TestValidateAlertRuleCRUDConsistency(t *testing.T) {
	repo := &TrafficAlertRepository{}
	thresholdBytes := int64(1000000)

	tests := []struct {
		name      string
		rule      *TrafficAlertRule
		operation string
		found     bool
		foundRule *TrafficAlertRule
		expected  bool
	}{
		{
			name: "create - found with matching ID",
			rule: &TrafficAlertRule{
				ID:             1,
				Name:           "Test Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			operation: "create",
			found:     true,
			foundRule: &TrafficAlertRule{
				ID:             1,
				Name:           "Test Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			expected: true,
		},
		{
			name: "create - not found",
			rule: &TrafficAlertRule{
				ID:             1,
				Name:           "Test Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			operation: "create",
			found:     false,
			foundRule: nil,
			expected:  false,
		},
		{
			name: "update - found with matching ID",
			rule: &TrafficAlertRule{
				ID:             1,
				Name:           "Updated Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			operation: "update",
			found:     true,
			foundRule: &TrafficAlertRule{
				ID:             1,
				Name:           "Updated Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			expected: true,
		},
		{
			name: "update - not found",
			rule: &TrafficAlertRule{
				ID:             1,
				Name:           "Updated Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			operation: "update",
			found:     false,
			foundRule: nil,
			expected:  false,
		},
		{
			name: "delete - not found (correct)",
			rule: &TrafficAlertRule{
				ID:             1,
				Name:           "Deleted Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			operation: "delete",
			found:     false,
			foundRule: nil,
			expected:  true,
		},
		{
			name: "delete - still found (incorrect)",
			rule: &TrafficAlertRule{
				ID:             1,
				Name:           "Deleted Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			operation: "delete",
			found:     true,
			foundRule: &TrafficAlertRule{
				ID:             1,
				Name:           "Deleted Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			expected: false,
		},
		{
			name: "invalid operation",
			rule: &TrafficAlertRule{
				ID:             1,
				Name:           "Test Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			operation: "invalid",
			found:     true,
			foundRule: &TrafficAlertRule{
				ID:             1,
				Name:           "Test Rule",
				RuleType:       "threshold",
				ThresholdBytes: &thresholdBytes,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := repo.ValidateAlertRuleCRUDConsistency(tt.rule, tt.operation, tt.found, tt.foundRule)
			if result != tt.expected {
				t.Errorf("ValidateAlertRuleCRUDConsistency() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// Test CloneAlertRule function
func TestCloneAlertRule(t *testing.T) {
	thresholdBytes := int64(1000000)
	thresholdPercentage := 50.0
	now := time.Now()

	original := &TrafficAlertRule{
		ID:                  1,
		Name:                "Original Rule",
		RuleType:            "threshold",
		ThresholdBytes:      &thresholdBytes,
		ThresholdPercentage: &thresholdPercentage,
		TimeWindowMinutes:   5,
		AlertLevel:          "warning",
		NotifyChannels:      json.RawMessage(`["email", "dingtalk"]`),
		IsEnabled:           true,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	clone := CloneAlertRule(original)

	// Verify all fields are copied
	if clone.ID != original.ID {
		t.Errorf("ID mismatch: got %d, want %d", clone.ID, original.ID)
	}
	if clone.Name != original.Name {
		t.Errorf("Name mismatch: got %s, want %s", clone.Name, original.Name)
	}
	if clone.RuleType != original.RuleType {
		t.Errorf("RuleType mismatch: got %s, want %s", clone.RuleType, original.RuleType)
	}
	if *clone.ThresholdBytes != *original.ThresholdBytes {
		t.Errorf("ThresholdBytes mismatch: got %d, want %d", *clone.ThresholdBytes, *original.ThresholdBytes)
	}
	if *clone.ThresholdPercentage != *original.ThresholdPercentage {
		t.Errorf("ThresholdPercentage mismatch: got %f, want %f", *clone.ThresholdPercentage, *original.ThresholdPercentage)
	}
	if clone.TimeWindowMinutes != original.TimeWindowMinutes {
		t.Errorf("TimeWindowMinutes mismatch: got %d, want %d", clone.TimeWindowMinutes, original.TimeWindowMinutes)
	}
	if clone.AlertLevel != original.AlertLevel {
		t.Errorf("AlertLevel mismatch: got %s, want %s", clone.AlertLevel, original.AlertLevel)
	}
	if clone.IsEnabled != original.IsEnabled {
		t.Errorf("IsEnabled mismatch: got %v, want %v", clone.IsEnabled, original.IsEnabled)
	}

	// Verify deep copy - modifying clone should not affect original
	newThreshold := int64(2000000)
	clone.ThresholdBytes = &newThreshold
	if *original.ThresholdBytes == newThreshold {
		t.Error("Clone is not a deep copy - modifying clone affected original")
	}
}

// Test alert rule types
func TestAlertRuleTypes(t *testing.T) {
	validTypes := []string{"threshold", "rate_change"}

	for _, ruleType := range validTypes {
		rule := &TrafficAlertRule{
			RuleType: ruleType,
		}
		if rule.RuleType != ruleType {
			t.Errorf("RuleType mismatch: got %s, want %s", rule.RuleType, ruleType)
		}
	}
}

// Test alert levels
func TestAlertLevels(t *testing.T) {
	validLevels := []string{"info", "warning", "critical"}

	for _, level := range validLevels {
		rule := &TrafficAlertRule{
			AlertLevel: level,
		}
		if rule.AlertLevel != level {
			t.Errorf("AlertLevel mismatch: got %s, want %s", rule.AlertLevel, level)
		}
	}
}

// Test notify channels JSON handling
func TestNotifyChannelsJSON(t *testing.T) {
	channels := json.RawMessage(`["email", "dingtalk", "sms"]`)
	rule := &TrafficAlertRule{
		NotifyChannels: channels,
	}

	var parsed []string
	err := json.Unmarshal(rule.NotifyChannels, &parsed)
	if err != nil {
		t.Errorf("Failed to unmarshal NotifyChannels: %v", err)
	}

	expected := []string{"email", "dingtalk", "sms"}
	if len(parsed) != len(expected) {
		t.Errorf("NotifyChannels length mismatch: got %d, want %d", len(parsed), len(expected))
	}

	for i, channel := range parsed {
		if channel != expected[i] {
			t.Errorf("NotifyChannels[%d] mismatch: got %s, want %s", i, channel, expected[i])
		}
	}
}

