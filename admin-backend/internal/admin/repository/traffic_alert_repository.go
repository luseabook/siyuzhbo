package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"live-commerce-admin/pkg/database"

	"github.com/jackc/pgx/v5"
)

var (
	ErrAlertRuleNotFound = errors.New("alert rule not found")
	ErrAlertNotFound     = errors.New("alert not found")
)

// TrafficAlertRepository handles traffic alert database operations
// Requirements: 8.1, 8.2, 8.3 - Alert rule management
type TrafficAlertRepository struct {
	db *database.PostgresPool
}

// NewTrafficAlertRepository creates a new TrafficAlertRepository
func NewTrafficAlertRepository(db *database.PostgresPool) *TrafficAlertRepository {
	return &TrafficAlertRepository{db: db}
}

// CreateAlertRule creates a new traffic alert rule
// Requirements: 8.2 - Support setting traffic threshold, alert level and notification method
func (r *TrafficAlertRepository) CreateAlertRule(ctx context.Context, rule *TrafficAlertRule) (*TrafficAlertRule, error) {
	query := `
		INSERT INTO admin.traffic_alert_rules (
			name, rule_type, threshold_bytes, threshold_percentage,
			time_window_minutes, alert_level, notify_channels, is_enabled,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`

	now := time.Now()
	err := r.db.Pool().QueryRow(ctx, query,
		rule.Name,
		rule.RuleType,
		rule.ThresholdBytes,
		rule.ThresholdPercentage,
		rule.TimeWindowMinutes,
		rule.AlertLevel,
		rule.NotifyChannels,
		rule.IsEnabled,
		now,
		now,
	).Scan(&rule.ID, &rule.CreatedAt, &rule.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create alert rule: %w", err)
	}

	return rule, nil
}

// UpdateAlertRule updates an existing traffic alert rule
// Requirements: 8.3 - Save modifications and take effect immediately
func (r *TrafficAlertRepository) UpdateAlertRule(ctx context.Context, rule *TrafficAlertRule) (*TrafficAlertRule, error) {
	query := `
		UPDATE admin.traffic_alert_rules
		SET name = $1,
			rule_type = $2,
			threshold_bytes = $3,
			threshold_percentage = $4,
			time_window_minutes = $5,
			alert_level = $6,
			notify_channels = $7,
			is_enabled = $8,
			updated_at = $9
		WHERE id = $10
		RETURNING created_at, updated_at
	`

	now := time.Now()
	err := r.db.Pool().QueryRow(ctx, query,
		rule.Name,
		rule.RuleType,
		rule.ThresholdBytes,
		rule.ThresholdPercentage,
		rule.TimeWindowMinutes,
		rule.AlertLevel,
		rule.NotifyChannels,
		rule.IsEnabled,
		now,
		rule.ID,
	).Scan(&rule.CreatedAt, &rule.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAlertRuleNotFound
		}
		return nil, fmt.Errorf("failed to update alert rule: %w", err)
	}

	return rule, nil
}

// DeleteAlertRule deletes a traffic alert rule
// Requirements: 8.2 - Alert rule management
func (r *TrafficAlertRepository) DeleteAlertRule(ctx context.Context, id int64) error {
	query := `DELETE FROM admin.traffic_alert_rules WHERE id = $1`

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete alert rule: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrAlertRuleNotFound
	}

	return nil
}

// GetAlertRuleByID gets a traffic alert rule by ID
func (r *TrafficAlertRepository) GetAlertRuleByID(ctx context.Context, id int64) (*TrafficAlertRule, error) {
	query := `
		SELECT id, name, rule_type, threshold_bytes, threshold_percentage,
			   time_window_minutes, alert_level, notify_channels, is_enabled,
			   created_at, updated_at
		FROM admin.traffic_alert_rules
		WHERE id = $1
	`

	rule := &TrafficAlertRule{}
	var thresholdBytes sql.NullInt64
	var thresholdPercentage sql.NullFloat64
	var notifyChannels []byte

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&rule.ID,
		&rule.Name,
		&rule.RuleType,
		&thresholdBytes,
		&thresholdPercentage,
		&rule.TimeWindowMinutes,
		&rule.AlertLevel,
		&notifyChannels,
		&rule.IsEnabled,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAlertRuleNotFound
		}
		return nil, fmt.Errorf("failed to get alert rule: %w", err)
	}

	if thresholdBytes.Valid {
		rule.ThresholdBytes = &thresholdBytes.Int64
	}
	if thresholdPercentage.Valid {
		rule.ThresholdPercentage = &thresholdPercentage.Float64
	}
	rule.NotifyChannels = notifyChannels

	return rule, nil
}

// GetAlertRules gets all traffic alert rules
// Requirements: 8.1 - Display current alert rule list
func (r *TrafficAlertRepository) GetAlertRules(ctx context.Context) ([]*TrafficAlertRule, error) {
	query := `
		SELECT id, name, rule_type, threshold_bytes, threshold_percentage,
			   time_window_minutes, alert_level, notify_channels, is_enabled,
			   created_at, updated_at
		FROM admin.traffic_alert_rules
		ORDER BY created_at DESC
	`

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert rules: %w", err)
	}
	defer rows.Close()

	var rules []*TrafficAlertRule
	for rows.Next() {
		rule := &TrafficAlertRule{}
		var thresholdBytes sql.NullInt64
		var thresholdPercentage sql.NullFloat64
		var notifyChannels []byte

		err := rows.Scan(
			&rule.ID,
			&rule.Name,
			&rule.RuleType,
			&thresholdBytes,
			&thresholdPercentage,
			&rule.TimeWindowMinutes,
			&rule.AlertLevel,
			&notifyChannels,
			&rule.IsEnabled,
			&rule.CreatedAt,
			&rule.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert rule: %w", err)
		}

		if thresholdBytes.Valid {
			rule.ThresholdBytes = &thresholdBytes.Int64
		}
		if thresholdPercentage.Valid {
			rule.ThresholdPercentage = &thresholdPercentage.Float64
		}
		rule.NotifyChannels = notifyChannels

		rules = append(rules, rule)
	}

	return rules, nil
}

// GetEnabledAlertRules gets all enabled traffic alert rules
func (r *TrafficAlertRepository) GetEnabledAlertRules(ctx context.Context) ([]*TrafficAlertRule, error) {
	query := `
		SELECT id, name, rule_type, threshold_bytes, threshold_percentage,
			   time_window_minutes, alert_level, notify_channels, is_enabled,
			   created_at, updated_at
		FROM admin.traffic_alert_rules
		WHERE is_enabled = true
		ORDER BY created_at DESC
	`

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get enabled alert rules: %w", err)
	}
	defer rows.Close()

	var rules []*TrafficAlertRule
	for rows.Next() {
		rule := &TrafficAlertRule{}
		var thresholdBytes sql.NullInt64
		var thresholdPercentage sql.NullFloat64
		var notifyChannels []byte

		err := rows.Scan(
			&rule.ID,
			&rule.Name,
			&rule.RuleType,
			&thresholdBytes,
			&thresholdPercentage,
			&rule.TimeWindowMinutes,
			&rule.AlertLevel,
			&notifyChannels,
			&rule.IsEnabled,
			&rule.CreatedAt,
			&rule.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert rule: %w", err)
		}

		if thresholdBytes.Valid {
			rule.ThresholdBytes = &thresholdBytes.Int64
		}
		if thresholdPercentage.Valid {
			rule.ThresholdPercentage = &thresholdPercentage.Float64
		}
		rule.NotifyChannels = notifyChannels

		rules = append(rules, rule)
	}

	return rules, nil
}

// CreateAlert creates a new traffic alert record
// Requirements: 3.2 - Trigger alert notification when real-time traffic exceeds threshold
func (r *TrafficAlertRepository) CreateAlert(ctx context.Context, alert *TrafficAlertRecord) (*TrafficAlertRecord, error) {
	query := `
		INSERT INTO admin.traffic_alerts (
			rule_id, alert_level, message, current_value, threshold_value,
			is_resolved, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	now := time.Now()
	err := r.db.Pool().QueryRow(ctx, query,
		alert.RuleID,
		alert.AlertLevel,
		alert.Message,
		alert.CurrentValue,
		alert.ThresholdValue,
		alert.IsResolved,
		now,
	).Scan(&alert.ID, &alert.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create alert: %w", err)
	}

	return alert, nil
}

// GetAlerts gets traffic alerts with optional filtering
func (r *TrafficAlertRepository) GetAlerts(ctx context.Context, resolved *bool, limit int) ([]*TrafficAlertRecord, error) {
	var query string
	var args []interface{}

	if resolved != nil {
		query = `
			SELECT id, rule_id, alert_level, message, current_value, threshold_value,
				   is_resolved, resolved_at, created_at
			FROM admin.traffic_alerts
			WHERE is_resolved = $1
			ORDER BY created_at DESC
			LIMIT $2
		`
		args = []interface{}{*resolved, limit}
	} else {
		query = `
			SELECT id, rule_id, alert_level, message, current_value, threshold_value,
				   is_resolved, resolved_at, created_at
			FROM admin.traffic_alerts
			ORDER BY created_at DESC
			LIMIT $1
		`
		args = []interface{}{limit}
	}

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts: %w", err)
	}
	defer rows.Close()

	var alerts []*TrafficAlertRecord
	for rows.Next() {
		alert := &TrafficAlertRecord{}
		var ruleID sql.NullInt64
		var resolvedAt sql.NullTime

		err := rows.Scan(
			&alert.ID,
			&ruleID,
			&alert.AlertLevel,
			&alert.Message,
			&alert.CurrentValue,
			&alert.ThresholdValue,
			&alert.IsResolved,
			&resolvedAt,
			&alert.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}

		if ruleID.Valid {
			alert.RuleID = &ruleID.Int64
		}
		if resolvedAt.Valid {
			alert.ResolvedAt = &resolvedAt.Time
		}

		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// ResolveAlert marks an alert as resolved
func (r *TrafficAlertRepository) ResolveAlert(ctx context.Context, id int64) error {
	query := `
		UPDATE admin.traffic_alerts
		SET is_resolved = true, resolved_at = $1
		WHERE id = $2
	`

	result, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to resolve alert: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrAlertNotFound
	}

	return nil
}

// GetUnresolvedAlertCount gets the count of unresolved alerts
func (r *TrafficAlertRepository) GetUnresolvedAlertCount(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM admin.traffic_alerts WHERE is_resolved = false`

	var count int64
	err := r.db.Pool().QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get unresolved alert count: %w", err)
	}

	return count, nil
}

// ValidateAlertRuleCRUDConsistency validates CRUD consistency for alert rules
// Property 11: 告警规则 CRUD 一致性
// For any alert rule, after creation it should be queryable, after update the query
// should return updated values, after deletion the query should return empty.
func (r *TrafficAlertRepository) ValidateAlertRuleCRUDConsistency(rule *TrafficAlertRule, operation string, found bool, foundRule *TrafficAlertRule) bool {
	switch operation {
	case "create":
		// After creation, rule should be found
		if !found {
			return false
		}
		// Found rule should match created rule
		return foundRule != nil && foundRule.ID == rule.ID && foundRule.Name == rule.Name
	case "update":
		// After update, rule should be found with updated values
		if !found {
			return false
		}
		return foundRule != nil && foundRule.ID == rule.ID && foundRule.Name == rule.Name
	case "delete":
		// After deletion, rule should not be found
		return !found
	default:
		return false
	}
}

// CloneAlertRule creates a deep copy of an alert rule for testing
func CloneAlertRule(rule *TrafficAlertRule) *TrafficAlertRule {
	clone := &TrafficAlertRule{
		ID:                rule.ID,
		Name:              rule.Name,
		RuleType:          rule.RuleType,
		TimeWindowMinutes: rule.TimeWindowMinutes,
		AlertLevel:        rule.AlertLevel,
		IsEnabled:         rule.IsEnabled,
		CreatedAt:         rule.CreatedAt,
		UpdatedAt:         rule.UpdatedAt,
	}

	if rule.ThresholdBytes != nil {
		v := *rule.ThresholdBytes
		clone.ThresholdBytes = &v
	}
	if rule.ThresholdPercentage != nil {
		v := *rule.ThresholdPercentage
		clone.ThresholdPercentage = &v
	}
	if rule.NotifyChannels != nil {
		clone.NotifyChannels = make(json.RawMessage, len(rule.NotifyChannels))
		copy(clone.NotifyChannels, rule.NotifyChannels)
	}

	return clone
}

