package service

import (
	"testing"

	"live-commerce-admin/internal/admin/repository"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: traffic-optimization, Property 4: 告警阈值触发正确性**
// **Validates: Requirements 3.2, 3.4**
// For any traffic value and alert rule, when traffic exceeds threshold, alert should trigger;
// when traffic is below threshold, alert should not trigger.
func TestAlertThresholdTrigger_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Property: Threshold rule triggers when traffic exceeds threshold
	properties.Property("Threshold rule triggers when traffic exceeds threshold", prop.ForAll(
		func(threshold, currentTraffic int64) bool {
			if threshold <= 0 {
				return true // Skip invalid thresholds
			}

			shouldTrigger := ShouldTriggerAlert(
				AlertRuleTypeThreshold,
				&threshold,
				nil,
				currentTraffic,
				0,
				true,
			)

			// Alert should trigger if and only if current > threshold
			expected := currentTraffic > threshold
			return shouldTrigger == expected
		},
		gen.Int64Range(1, 1000000000),    // threshold: 1 byte to 1GB
		gen.Int64Range(0, 2000000000),    // currentTraffic: 0 to 2GB
	))


	// Property: Threshold rule does not trigger when traffic is at or below threshold
	properties.Property("Threshold rule does not trigger when traffic at or below threshold", prop.ForAll(
		func(threshold int64) bool {
			if threshold <= 0 {
				return true // Skip invalid thresholds
			}

			// Test at threshold
			shouldTriggerAtThreshold := ShouldTriggerAlert(
				AlertRuleTypeThreshold,
				&threshold,
				nil,
				threshold, // exactly at threshold
				0,
				true,
			)

			// Test below threshold
			belowThreshold := threshold - 1
			if belowThreshold < 0 {
				belowThreshold = 0
			}
			shouldTriggerBelowThreshold := ShouldTriggerAlert(
				AlertRuleTypeThreshold,
				&threshold,
				nil,
				belowThreshold,
				0,
				true,
			)

			// Neither should trigger (at threshold or below)
			return !shouldTriggerAtThreshold && !shouldTriggerBelowThreshold
		},
		gen.Int64Range(1, 1000000000),
	))

	// Property: Disabled rules never trigger
	properties.Property("Disabled rules never trigger", prop.ForAll(
		func(threshold, currentTraffic int64) bool {
			if threshold <= 0 {
				return true
			}

			shouldTrigger := ShouldTriggerAlert(
				AlertRuleTypeThreshold,
				&threshold,
				nil,
				currentTraffic,
				0,
				false, // disabled
			)

			return !shouldTrigger
		},
		gen.Int64Range(1, 1000000000),
		gen.Int64Range(0, 2000000000),
	))


	// Property: Rate change rule triggers when change exceeds percentage threshold
	properties.Property("Rate change rule triggers when change exceeds percentage", prop.ForAll(
		func(thresholdPct float64, previousTraffic, currentTraffic int64) bool {
			if thresholdPct <= 0 || previousTraffic <= 0 {
				return true // Skip invalid inputs
			}

			shouldTrigger := ShouldTriggerAlert(
				AlertRuleTypeRateChange,
				nil,
				&thresholdPct,
				currentTraffic,
				previousTraffic,
				true,
			)

			// Calculate actual change rate
			changeRate := float64(currentTraffic-previousTraffic) / float64(previousTraffic) * 100

			// Alert should trigger if and only if changeRate > thresholdPct
			expected := changeRate > thresholdPct
			return shouldTrigger == expected
		},
		gen.Float64Range(1.0, 500.0),     // thresholdPct: 1% to 500%
		gen.Int64Range(1, 1000000000),    // previousTraffic
		gen.Int64Range(0, 2000000000),    // currentTraffic
	))

	// Property: Rate change rule does not trigger with zero previous traffic
	properties.Property("Rate change rule does not trigger with zero previous traffic", prop.ForAll(
		func(thresholdPct float64, currentTraffic int64) bool {
			shouldTrigger := ShouldTriggerAlert(
				AlertRuleTypeRateChange,
				nil,
				&thresholdPct,
				currentTraffic,
				0, // zero previous traffic
				true,
			)

			return !shouldTrigger
		},
		gen.Float64Range(1.0, 500.0),
		gen.Int64Range(0, 2000000000),
	))


	// Property: Nil threshold never triggers for threshold rule
	properties.Property("Nil threshold never triggers for threshold rule", prop.ForAll(
		func(currentTraffic int64) bool {
			shouldTrigger := ShouldTriggerAlert(
				AlertRuleTypeThreshold,
				nil, // nil threshold
				nil,
				currentTraffic,
				0,
				true,
			)

			return !shouldTrigger
		},
		gen.Int64Range(0, 2000000000),
	))

	// Property: Invalid rule type never triggers
	properties.Property("Invalid rule type never triggers", prop.ForAll(
		func(threshold, currentTraffic int64) bool {
			if threshold <= 0 {
				return true
			}

			shouldTrigger := ShouldTriggerAlert(
				"invalid_type",
				&threshold,
				nil,
				currentTraffic,
				0,
				true,
			)

			return !shouldTrigger
		},
		gen.Int64Range(1, 1000000000),
		gen.Int64Range(0, 2000000000),
	))

	properties.TestingRun(t)
}


// Unit tests for TrafficAlertService

func TestValidateAlertRule(t *testing.T) {
	service := &TrafficAlertService{}

	tests := []struct {
		name    string
		rule    *repository.TrafficAlertRule
		wantErr error
	}{
		{
			name:    "nil rule",
			rule:    nil,
			wantErr: ErrInvalidAlertRule,
		},
		{
			name: "empty name",
			rule: &repository.TrafficAlertRule{
				Name:              "",
				RuleType:          AlertRuleTypeThreshold,
				AlertLevel:        AlertLevelWarning,
				TimeWindowMinutes: 5,
				ThresholdBytes:    ptrInt64(1000000),
			},
			wantErr: ErrAlertRuleNameEmpty,
		},
		{
			name: "invalid rule type",
			rule: &repository.TrafficAlertRule{
				Name:              "Test Rule",
				RuleType:          "invalid",
				AlertLevel:        AlertLevelWarning,
				TimeWindowMinutes: 5,
				ThresholdBytes:    ptrInt64(1000000),
			},
			wantErr: ErrInvalidRuleType,
		},
		{
			name: "invalid alert level",
			rule: &repository.TrafficAlertRule{
				Name:              "Test Rule",
				RuleType:          AlertRuleTypeThreshold,
				AlertLevel:        "invalid",
				TimeWindowMinutes: 5,
				ThresholdBytes:    ptrInt64(1000000),
			},
			wantErr: ErrInvalidAlertLevel,
		},
		{
			name: "threshold rule without threshold",
			rule: &repository.TrafficAlertRule{
				Name:              "Test Rule",
				RuleType:          AlertRuleTypeThreshold,
				AlertLevel:        AlertLevelWarning,
				TimeWindowMinutes: 5,
				ThresholdBytes:    nil,
			},
			wantErr: ErrThresholdRequired,
		},
		{
			name: "rate_change rule without percentage",
			rule: &repository.TrafficAlertRule{
				Name:                "Test Rule",
				RuleType:            AlertRuleTypeRateChange,
				AlertLevel:          AlertLevelWarning,
				TimeWindowMinutes:   5,
				ThresholdPercentage: nil,
			},
			wantErr: ErrPercentageRequired,
		},
		{
			name: "invalid time window",
			rule: &repository.TrafficAlertRule{
				Name:              "Test Rule",
				RuleType:          AlertRuleTypeThreshold,
				AlertLevel:        AlertLevelWarning,
				TimeWindowMinutes: 0,
				ThresholdBytes:    ptrInt64(1000000),
			},
			wantErr: ErrInvalidTimeWindow,
		},
		{
			name: "valid threshold rule",
			rule: &repository.TrafficAlertRule{
				Name:              "Test Rule",
				RuleType:          AlertRuleTypeThreshold,
				AlertLevel:        AlertLevelWarning,
				TimeWindowMinutes: 5,
				ThresholdBytes:    ptrInt64(1000000),
			},
			wantErr: nil,
		},
		{
			name: "valid rate_change rule",
			rule: &repository.TrafficAlertRule{
				Name:                "Test Rule",
				RuleType:            AlertRuleTypeRateChange,
				AlertLevel:          AlertLevelCritical,
				TimeWindowMinutes:   10,
				ThresholdPercentage: ptrFloat64(50.0),
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateAlertRule(tt.rule)
			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("ValidateAlertRule() error = nil, wantErr %v", tt.wantErr)
				} else if err != tt.wantErr {
					t.Errorf("ValidateAlertRule() error = %v, wantErr %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Errorf("ValidateAlertRule() error = %v, wantErr nil", err)
			}
		})
	}
}


func TestEvaluateRule(t *testing.T) {
	service := &TrafficAlertService{}

	tests := []struct {
		name            string
		rule            *repository.TrafficAlertRule
		currentTraffic  int64
		previousTraffic int64
		wantTrigger     bool
	}{
		{
			name:            "nil rule",
			rule:            nil,
			currentTraffic:  1000000,
			previousTraffic: 0,
			wantTrigger:     false,
		},
		{
			name: "disabled rule",
			rule: &repository.TrafficAlertRule{
				RuleType:       AlertRuleTypeThreshold,
				ThresholdBytes: ptrInt64(500000),
				IsEnabled:      false,
			},
			currentTraffic:  1000000,
			previousTraffic: 0,
			wantTrigger:     false,
		},
		{
			name: "threshold exceeded",
			rule: &repository.TrafficAlertRule{
				RuleType:       AlertRuleTypeThreshold,
				ThresholdBytes: ptrInt64(500000),
				IsEnabled:      true,
			},
			currentTraffic:  1000000,
			previousTraffic: 0,
			wantTrigger:     true,
		},
		{
			name: "threshold not exceeded",
			rule: &repository.TrafficAlertRule{
				RuleType:       AlertRuleTypeThreshold,
				ThresholdBytes: ptrInt64(2000000),
				IsEnabled:      true,
			},
			currentTraffic:  1000000,
			previousTraffic: 0,
			wantTrigger:     false,
		},
		{
			name: "rate change exceeded",
			rule: &repository.TrafficAlertRule{
				RuleType:            AlertRuleTypeRateChange,
				ThresholdPercentage: ptrFloat64(50.0),
				IsEnabled:           true,
			},
			currentTraffic:  2000000, // 100% increase
			previousTraffic: 1000000,
			wantTrigger:     true,
		},
		{
			name: "rate change not exceeded",
			rule: &repository.TrafficAlertRule{
				RuleType:            AlertRuleTypeRateChange,
				ThresholdPercentage: ptrFloat64(50.0),
				IsEnabled:           true,
			},
			currentTraffic:  1200000, // 20% increase
			previousTraffic: 1000000,
			wantTrigger:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			triggered, _ := service.EvaluateRule(tt.rule, tt.currentTraffic, tt.previousTraffic)
			if triggered != tt.wantTrigger {
				t.Errorf("EvaluateRule() triggered = %v, want %v", triggered, tt.wantTrigger)
			}
		})
	}
}


func TestGetThresholdValue(t *testing.T) {
	service := &TrafficAlertService{}

	tests := []struct {
		name     string
		rule     *repository.TrafficAlertRule
		expected int64
	}{
		{
			name:     "nil rule",
			rule:     nil,
			expected: 0,
		},
		{
			name: "threshold rule with value",
			rule: &repository.TrafficAlertRule{
				RuleType:       AlertRuleTypeThreshold,
				ThresholdBytes: ptrInt64(1000000),
			},
			expected: 1000000,
		},
		{
			name: "rate_change rule",
			rule: &repository.TrafficAlertRule{
				RuleType:            AlertRuleTypeRateChange,
				ThresholdPercentage: ptrFloat64(50.0),
			},
			expected: 0,
		},
		{
			name: "threshold rule without value",
			rule: &repository.TrafficAlertRule{
				RuleType:       AlertRuleTypeThreshold,
				ThresholdBytes: nil,
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.GetThresholdValue(tt.rule)
			if result != tt.expected {
				t.Errorf("GetThresholdValue() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestNewTrafficAlertService(t *testing.T) {
	service := NewTrafficAlertService(nil, nil)

	if service == nil {
		t.Fatal("NewTrafficAlertService() returned nil")
	}

	if service.repo == nil {
		t.Error("repo is nil")
	}
}

// Helper functions
func ptrInt64(v int64) *int64 {
	return &v
}

func ptrFloat64(v float64) *float64 {
	return &v
}
