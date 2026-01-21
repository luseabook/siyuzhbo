// Package service provides business logic services for the admin backend.
// traffic_alert_service.go implements the traffic alert service.
// Requirements: 3.2, 3.4, 8.2, 8.3
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
)

// Alert rule types
const (
	AlertRuleTypeThreshold  = "threshold"   // Absolute threshold
	AlertRuleTypeRateChange = "rate_change" // Rate of change
)

// Alert levels
const (
	AlertLevelInfo     = "info"
	AlertLevelWarning  = "warning"
	AlertLevelCritical = "critical"
)

// Error definitions for traffic alert service
var (
	ErrInvalidAlertRule     = errors.New("invalid alert rule")
	ErrAlertRuleNameEmpty   = errors.New("alert rule name cannot be empty")
	ErrInvalidRuleType      = errors.New("invalid rule type")
	ErrInvalidAlertLevel    = errors.New("invalid alert level")
	ErrThresholdRequired    = errors.New("threshold is required for threshold rule type")
	ErrPercentageRequired   = errors.New("percentage is required for rate_change rule type")
	ErrInvalidTimeWindow    = errors.New("time window must be positive")
)

// TrafficAlertService handles traffic alert business logic
// Requirements: 3.2, 3.4, 8.2, 8.3
type TrafficAlertService struct {
	db   *database.PostgresPool
	repo *repository.TrafficAlertRepository
	log  *logger.Logger
}

// NewTrafficAlertService creates a new TrafficAlertService
func NewTrafficAlertService(db *database.PostgresPool, log *logger.Logger) *TrafficAlertService {
	return &TrafficAlertService{
		db:   db,
		repo: repository.NewTrafficAlertRepository(db),
		log:  log,
	}
}

// ValidateAlertRule validates an alert rule
func (s *TrafficAlertService) ValidateAlertRule(rule *repository.TrafficAlertRule) error {
	if rule == nil {
		return ErrInvalidAlertRule
	}

	if rule.Name == "" {
		return ErrAlertRuleNameEmpty
	}

	// Validate rule type
	if rule.RuleType != AlertRuleTypeThreshold && rule.RuleType != AlertRuleTypeRateChange {
		return ErrInvalidRuleType
	}

	// Validate alert level
	if rule.AlertLevel != AlertLevelInfo && rule.AlertLevel != AlertLevelWarning && rule.AlertLevel != AlertLevelCritical {
		return ErrInvalidAlertLevel
	}

	// Validate threshold based on rule type
	if rule.RuleType == AlertRuleTypeThreshold {
		if rule.ThresholdBytes == nil || *rule.ThresholdBytes <= 0 {
			return ErrThresholdRequired
		}
	}

	if rule.RuleType == AlertRuleTypeRateChange {
		if rule.ThresholdPercentage == nil || *rule.ThresholdPercentage <= 0 {
			return ErrPercentageRequired
		}
	}

	// Validate time window
	if rule.TimeWindowMinutes <= 0 {
		return ErrInvalidTimeWindow
	}

	return nil
}

// CreateAlertRule creates a new traffic alert rule
// Requirements: 8.2 - Support setting traffic threshold, alert level and notification method
func (s *TrafficAlertService) CreateAlertRule(ctx context.Context, rule *repository.TrafficAlertRule) (*repository.TrafficAlertRule, error) {
	// Validate rule
	if err := s.ValidateAlertRule(rule); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Create rule in repository
	createdRule, err := s.repo.CreateAlertRule(ctx, rule)
	if err != nil {
		return nil, fmt.Errorf("failed to create alert rule: %w", err)
	}

	if s.log != nil {
		s.log.Info("Created traffic alert rule",
			"rule_id", createdRule.ID,
			"name", createdRule.Name,
			"rule_type", createdRule.RuleType,
		)
	}

	return createdRule, nil
}

// UpdateAlertRule updates an existing traffic alert rule
// Requirements: 8.3 - Save modifications and take effect immediately
func (s *TrafficAlertService) UpdateAlertRule(ctx context.Context, rule *repository.TrafficAlertRule) (*repository.TrafficAlertRule, error) {
	// Validate rule
	if err := s.ValidateAlertRule(rule); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	if rule.ID <= 0 {
		return nil, ErrInvalidAlertRule
	}

	// Update rule in repository
	updatedRule, err := s.repo.UpdateAlertRule(ctx, rule)
	if err != nil {
		return nil, fmt.Errorf("failed to update alert rule: %w", err)
	}

	if s.log != nil {
		s.log.Info("Updated traffic alert rule",
			"rule_id", updatedRule.ID,
			"name", updatedRule.Name,
		)
	}

	return updatedRule, nil
}

// DeleteAlertRule deletes a traffic alert rule
// Requirements: 8.2 - Alert rule management
func (s *TrafficAlertService) DeleteAlertRule(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidAlertRule
	}

	err := s.repo.DeleteAlertRule(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete alert rule: %w", err)
	}

	if s.log != nil {
		s.log.Info("Deleted traffic alert rule", "rule_id", id)
	}

	return nil
}

// GetAlertRules gets all traffic alert rules
// Requirements: 8.1 - Display current alert rule list
func (s *TrafficAlertService) GetAlertRules(ctx context.Context) ([]*repository.TrafficAlertRule, error) {
	rules, err := s.repo.GetAlertRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert rules: %w", err)
	}
	return rules, nil
}

// GetAlertRuleByID gets a traffic alert rule by ID
func (s *TrafficAlertService) GetAlertRuleByID(ctx context.Context, id int64) (*repository.TrafficAlertRule, error) {
	if id <= 0 {
		return nil, ErrInvalidAlertRule
	}

	rule, err := s.repo.GetAlertRuleByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert rule: %w", err)
	}
	return rule, nil
}

// GetEnabledAlertRules gets all enabled traffic alert rules
func (s *TrafficAlertService) GetEnabledAlertRules(ctx context.Context) ([]*repository.TrafficAlertRule, error) {
	rules, err := s.repo.GetEnabledAlertRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get enabled alert rules: %w", err)
	}
	return rules, nil
}


// CheckAndTriggerAlerts checks current traffic against all enabled rules and triggers alerts
// Requirements: 3.2 - Trigger alert notification when real-time traffic exceeds threshold
// Requirements: 3.4 - Save threshold configuration and use in subsequent monitoring
func (s *TrafficAlertService) CheckAndTriggerAlerts(ctx context.Context, currentTraffic int64) ([]*repository.TrafficAlertRecord, error) {
	// Get all enabled alert rules
	rules, err := s.repo.GetEnabledAlertRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get enabled alert rules: %w", err)
	}

	var triggeredAlerts []*repository.TrafficAlertRecord

	for _, rule := range rules {
		shouldTrigger, message := s.EvaluateRule(rule, currentTraffic, 0) // previousTraffic = 0 for now
		
		if shouldTrigger {
			alert := &repository.TrafficAlertRecord{
				RuleID:         &rule.ID,
				AlertLevel:     rule.AlertLevel,
				Message:        message,
				CurrentValue:   currentTraffic,
				ThresholdValue: s.GetThresholdValue(rule),
				IsResolved:     false,
			}

			createdAlert, err := s.repo.CreateAlert(ctx, alert)
			if err != nil {
				if s.log != nil {
					s.log.Error("Failed to create alert",
						"rule_id", rule.ID,
						"error", err,
					)
				}
				continue
			}

			triggeredAlerts = append(triggeredAlerts, createdAlert)

			if s.log != nil {
				s.log.Warn("Traffic alert triggered",
					"rule_id", rule.ID,
					"rule_name", rule.Name,
					"alert_level", rule.AlertLevel,
					"current_traffic", currentTraffic,
					"threshold", s.GetThresholdValue(rule),
				)
			}
		}
	}

	return triggeredAlerts, nil
}

// CheckAndTriggerAlertsWithHistory checks traffic with historical data for rate change detection
// Requirements: 3.2 - Trigger alert notification when real-time traffic exceeds threshold
func (s *TrafficAlertService) CheckAndTriggerAlertsWithHistory(ctx context.Context, currentTraffic, previousTraffic int64) ([]*repository.TrafficAlertRecord, error) {
	// Get all enabled alert rules
	rules, err := s.repo.GetEnabledAlertRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get enabled alert rules: %w", err)
	}

	var triggeredAlerts []*repository.TrafficAlertRecord

	for _, rule := range rules {
		shouldTrigger, message := s.EvaluateRule(rule, currentTraffic, previousTraffic)
		
		if shouldTrigger {
			alert := &repository.TrafficAlertRecord{
				RuleID:         &rule.ID,
				AlertLevel:     rule.AlertLevel,
				Message:        message,
				CurrentValue:   currentTraffic,
				ThresholdValue: s.GetThresholdValue(rule),
				IsResolved:     false,
			}

			createdAlert, err := s.repo.CreateAlert(ctx, alert)
			if err != nil {
				if s.log != nil {
					s.log.Error("Failed to create alert",
						"rule_id", rule.ID,
						"error", err,
					)
				}
				continue
			}

			triggeredAlerts = append(triggeredAlerts, createdAlert)

			if s.log != nil {
				s.log.Warn("Traffic alert triggered",
					"rule_id", rule.ID,
					"rule_name", rule.Name,
					"alert_level", rule.AlertLevel,
					"current_traffic", currentTraffic,
					"previous_traffic", previousTraffic,
				)
			}
		}
	}

	return triggeredAlerts, nil
}

// EvaluateRule evaluates a single rule against current traffic
// Property 4: 告警阈值触发正确性
// For any traffic value and alert rule, when traffic exceeds threshold, alert should trigger;
// when traffic is below threshold, alert should not trigger.
func (s *TrafficAlertService) EvaluateRule(rule *repository.TrafficAlertRule, currentTraffic, previousTraffic int64) (bool, string) {
	if rule == nil || !rule.IsEnabled {
		return false, ""
	}

	switch rule.RuleType {
	case AlertRuleTypeThreshold:
		return s.evaluateThresholdRule(rule, currentTraffic)
	case AlertRuleTypeRateChange:
		return s.evaluateRateChangeRule(rule, currentTraffic, previousTraffic)
	default:
		return false, ""
	}
}

// evaluateThresholdRule evaluates a threshold-based rule
func (s *TrafficAlertService) evaluateThresholdRule(rule *repository.TrafficAlertRule, currentTraffic int64) (bool, string) {
	if rule.ThresholdBytes == nil {
		return false, ""
	}

	threshold := *rule.ThresholdBytes
	if currentTraffic > threshold {
		message := fmt.Sprintf("Traffic exceeded threshold: current=%d bytes, threshold=%d bytes", 
			currentTraffic, threshold)
		return true, message
	}

	return false, ""
}

// evaluateRateChangeRule evaluates a rate-change-based rule
func (s *TrafficAlertService) evaluateRateChangeRule(rule *repository.TrafficAlertRule, currentTraffic, previousTraffic int64) (bool, string) {
	if rule.ThresholdPercentage == nil {
		return false, ""
	}

	// Cannot calculate rate change without previous traffic
	if previousTraffic <= 0 {
		return false, ""
	}

	thresholdPct := *rule.ThresholdPercentage
	changeRate := float64(currentTraffic-previousTraffic) / float64(previousTraffic) * 100

	if changeRate > thresholdPct {
		message := fmt.Sprintf("Traffic rate change exceeded threshold: change=%.2f%%, threshold=%.2f%%",
			changeRate, thresholdPct)
		return true, message
	}

	return false, ""
}

// GetThresholdValue returns the threshold value for a rule
func (s *TrafficAlertService) GetThresholdValue(rule *repository.TrafficAlertRule) int64 {
	if rule == nil {
		return 0
	}

	if rule.RuleType == AlertRuleTypeThreshold && rule.ThresholdBytes != nil {
		return *rule.ThresholdBytes
	}

	return 0
}

// ShouldTriggerAlert determines if an alert should be triggered based on rule and traffic
// This is a pure function for property-based testing
// Property 4: 告警阈值触发正确性
func ShouldTriggerAlert(ruleType string, thresholdBytes *int64, thresholdPercentage *float64, 
	currentTraffic, previousTraffic int64, isEnabled bool) bool {
	
	if !isEnabled {
		return false
	}

	switch ruleType {
	case AlertRuleTypeThreshold:
		if thresholdBytes == nil {
			return false
		}
		return currentTraffic > *thresholdBytes
	case AlertRuleTypeRateChange:
		if thresholdPercentage == nil || previousTraffic <= 0 {
			return false
		}
		changeRate := float64(currentTraffic-previousTraffic) / float64(previousTraffic) * 100
		return changeRate > *thresholdPercentage
	default:
		return false
	}
}

// GetAlerts gets traffic alerts with optional filtering
func (s *TrafficAlertService) GetAlerts(ctx context.Context, resolved *bool, limit int) ([]*repository.TrafficAlertRecord, error) {
	if limit <= 0 {
		limit = 100
	}

	alerts, err := s.repo.GetAlerts(ctx, resolved, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts: %w", err)
	}
	return alerts, nil
}

// ResolveAlert marks an alert as resolved
func (s *TrafficAlertService) ResolveAlert(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidAlertRule
	}

	err := s.repo.ResolveAlert(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to resolve alert: %w", err)
	}

	if s.log != nil {
		s.log.Info("Resolved traffic alert", "alert_id", id)
	}

	return nil
}

// GetUnresolvedAlertCount gets the count of unresolved alerts
func (s *TrafficAlertService) GetUnresolvedAlertCount(ctx context.Context) (int64, error) {
	count, err := s.repo.GetUnresolvedAlertCount(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get unresolved alert count: %w", err)
	}
	return count, nil
}

// StartAlertMonitor starts a background goroutine to monitor traffic and trigger alerts
func (s *TrafficAlertService) StartAlertMonitor(ctx context.Context, trafficRepo *repository.TrafficRepositoryV2, interval time.Duration) {
	if s.log != nil {
		s.log.Info("Starting traffic alert monitor", "interval", interval)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var previousTraffic int64

	for {
		select {
		case <-ctx.Done():
			if s.log != nil {
				s.log.Info("Stopping traffic alert monitor")
			}
			return
		case <-ticker.C:
			// Get current traffic from dashboard
			dashboard, err := trafficRepo.GetTrafficDashboard(ctx)
			if err != nil {
				if s.log != nil {
					s.log.Error("Failed to get traffic dashboard for alert monitoring", "error", err)
				}
				continue
			}

			currentTraffic := dashboard.TodayTotalTraffic

			// Check and trigger alerts
			alerts, err := s.CheckAndTriggerAlertsWithHistory(ctx, currentTraffic, previousTraffic)
			if err != nil {
				if s.log != nil {
					s.log.Error("Failed to check and trigger alerts", "error", err)
				}
			} else if len(alerts) > 0 {
				if s.log != nil {
					s.log.Info("Triggered alerts", "count", len(alerts))
				}
			}

			previousTraffic = currentTraffic
		}
	}
}
