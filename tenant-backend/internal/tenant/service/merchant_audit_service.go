package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// MerchantAuditService handles audit logging for merchant account changes
// Requirements 9.2: Maintain audit trail for all merchant account changes
type MerchantAuditService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewMerchantAuditService creates a new MerchantAuditService
func NewMerchantAuditService(db *database.PostgresPool, log *logger.Logger) *MerchantAuditService {
	return &MerchantAuditService{db: db, log: log}
}

// getSchemaName returns the schema name for a tenant
func (s *MerchantAuditService) getSchemaName(tenantID string) string {
	return database.GetSchemaName(tenantID)
}

// LogCreate logs a merchant account creation event
func (s *MerchantAuditService) LogCreate(ctx context.Context, tenantID string, account *models.WechatMerchantAccount, operatorID string) error {
	newValue := s.accountToAuditMap(account)
	return s.createLog(ctx, tenantID, account.ID, models.AuditActionCreate, operatorID, nil, newValue)
}

// LogUpdate logs a merchant account update event
func (s *MerchantAuditService) LogUpdate(ctx context.Context, tenantID string, oldAccount, newAccount *models.WechatMerchantAccount, operatorID string) error {
	oldValue := s.accountToAuditMap(oldAccount)
	newValue := s.accountToAuditMap(newAccount)
	return s.createLog(ctx, tenantID, newAccount.ID, models.AuditActionUpdate, operatorID, oldValue, newValue)
}

// LogDelete logs a merchant account deletion event
func (s *MerchantAuditService) LogDelete(ctx context.Context, tenantID string, account *models.WechatMerchantAccount, operatorID string) error {
	oldValue := s.accountToAuditMap(account)
	return s.createLog(ctx, tenantID, account.ID, models.AuditActionDelete, operatorID, oldValue, nil)
}

// LogEnable logs a merchant account enable event
func (s *MerchantAuditService) LogEnable(ctx context.Context, tenantID string, account *models.WechatMerchantAccount, operatorID string) error {
	oldValue := map[string]interface{}{"enabled": false}
	newValue := map[string]interface{}{"enabled": true}
	return s.createLog(ctx, tenantID, account.ID, models.AuditActionEnable, operatorID, oldValue, newValue)
}

// LogDisable logs a merchant account disable event
func (s *MerchantAuditService) LogDisable(ctx context.Context, tenantID string, account *models.WechatMerchantAccount, operatorID string) error {
	oldValue := map[string]interface{}{"enabled": true}
	newValue := map[string]interface{}{"enabled": false}
	return s.createLog(ctx, tenantID, account.ID, models.AuditActionDisable, operatorID, oldValue, newValue)
}

// LogAutoDisable logs an automatic merchant account disable event due to low success rate
// Requirements 6.3: Log when merchant is auto-disabled
func (s *MerchantAuditService) LogAutoDisable(ctx context.Context, tenantID string, account *models.WechatMerchantAccount, successRate, threshold float64) error {
	oldValue := map[string]interface{}{
		"enabled":      true,
		"success_rate": successRate,
	}
	newValue := map[string]interface{}{
		"enabled":   false,
		"reason":    "auto_disabled_low_success_rate",
		"threshold": threshold,
	}
	return s.createLog(ctx, tenantID, account.ID, models.AuditActionAutoDisable, "system", oldValue, newValue)
}

// createLog creates an audit log entry in the database
func (s *MerchantAuditService) createLog(ctx context.Context, tenantID, merchantID, action, operatorID string, oldValue, newValue map[string]interface{}) error {
	id := uuid.New().String()
	schemaName := s.getSchemaName(tenantID)

	// Convert maps to JSON
	var oldValueJSON, newValueJSON []byte
	var err error

	if oldValue != nil {
		oldValueJSON, err = json.Marshal(oldValue)
		if err != nil {
			s.log.Error("Failed to marshal old value", "error", err)
			return fmt.Errorf("failed to marshal old value: %w", err)
		}
	}

	if newValue != nil {
		newValueJSON, err = json.Marshal(newValue)
		if err != nil {
			s.log.Error("Failed to marshal new value", "error", err)
			return fmt.Errorf("failed to marshal new value: %w", err)
		}
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.merchant_audit_logs (id, merchant_id, action, operator_id, old_value, new_value, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schemaName)

	_, err = s.db.Pool().Exec(ctx, query, id, merchantID, action, operatorID, oldValueJSON, newValueJSON, time.Now())
	if err != nil {
		s.log.Error("Failed to create audit log", "error", err)
		return fmt.Errorf("failed to create audit log: %w", err)
	}

	s.log.Debug("Audit log created", "merchant_id", merchantID, "action", action)
	return nil
}

// accountToAuditMap converts a merchant account to a map for audit logging
// Sensitive fields are masked
func (s *MerchantAuditService) accountToAuditMap(account *models.WechatMerchantAccount) map[string]interface{} {
	if account == nil {
		return nil
	}
	return map[string]interface{}{
		"id":              account.ID,
		"name":            account.Name,
		"app_id":          account.AppID,
		"mch_id":          account.MchID,
		"api_key":         maskSensitiveField(account.APIKey),
		"api_key_v3":      maskSensitiveField(account.APIKeyV3),
		"serial_no":       account.SerialNo,
		"private_key":     maskSensitiveField(account.PrivateKey),
		"certificate":     maskSensitiveField(account.Certificate),
		"notify_url":      account.NotifyURL,
		"weight":          account.Weight,
		"enabled":         account.Enabled,
		"has_certificate": account.HasCertificate(),
	}
}

// maskSensitiveField masks a sensitive field for audit logging
func maskSensitiveField(value string) string {
	if value == "" {
		return ""
	}
	if len(value) <= 8 {
		return "********"
	}
	return value[:4] + "****" + value[len(value)-4:]
}

// GetLogs retrieves audit logs for a merchant account
func (s *MerchantAuditService) GetLogs(ctx context.Context, tenantID, merchantID string, limit int) ([]*models.MerchantAuditLog, error) {
	if limit <= 0 {
		limit = 50
	}

	schemaName := s.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, merchant_id, action, COALESCE(operator_id, ''), old_value, new_value, created_at
		FROM %s.merchant_audit_logs
		WHERE merchant_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, schemaName)

	rows, err := s.db.Pool().Query(ctx, query, merchantID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*models.MerchantAuditLog
	for rows.Next() {
		log := &models.MerchantAuditLog{}
		var oldValueJSON, newValueJSON []byte

		err := rows.Scan(&log.ID, &log.MerchantID, &log.Action, &log.OperatorID, &oldValueJSON, &newValueJSON, &log.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}

		if oldValueJSON != nil {
			if err := json.Unmarshal(oldValueJSON, &log.OldValue); err != nil {
				s.log.Warn("Failed to unmarshal old value", "error", err)
			}
		}
		if newValueJSON != nil {
			if err := json.Unmarshal(newValueJSON, &log.NewValue); err != nil {
				s.log.Warn("Failed to unmarshal new value", "error", err)
			}
		}

		logs = append(logs, log)
	}

	return logs, nil
}

// GetAllLogs retrieves all audit logs for a tenant
func (s *MerchantAuditService) GetAllLogs(ctx context.Context, tenantID string, limit int) ([]*models.MerchantAuditLog, error) {
	if limit <= 0 {
		limit = 100
	}

	schemaName := s.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, merchant_id, action, COALESCE(operator_id, ''), old_value, new_value, created_at
		FROM %s.merchant_audit_logs
		ORDER BY created_at DESC
		LIMIT $1
	`, schemaName)

	rows, err := s.db.Pool().Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*models.MerchantAuditLog
	for rows.Next() {
		log := &models.MerchantAuditLog{}
		var oldValueJSON, newValueJSON []byte

		err := rows.Scan(&log.ID, &log.MerchantID, &log.Action, &log.OperatorID, &oldValueJSON, &newValueJSON, &log.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}

		if oldValueJSON != nil {
			if err := json.Unmarshal(oldValueJSON, &log.OldValue); err != nil {
				s.log.Warn("Failed to unmarshal old value", "error", err)
			}
		}
		if newValueJSON != nil {
			if err := json.Unmarshal(newValueJSON, &log.NewValue); err != nil {
				s.log.Warn("Failed to unmarshal new value", "error", err)
			}
		}

		logs = append(logs, log)
	}

	return logs, nil
}

// CountLogsByMerchant returns the count of audit logs for a merchant
func (s *MerchantAuditService) CountLogsByMerchant(ctx context.Context, tenantID, merchantID string) (int, error) {
	schemaName := s.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.merchant_audit_logs WHERE merchant_id = $1
	`, schemaName)

	var count int
	err := s.db.Pool().QueryRow(ctx, query, merchantID).Scan(&count)
	return count, err
}

// CountLogsByAction returns the count of audit logs by action type
func (s *MerchantAuditService) CountLogsByAction(ctx context.Context, tenantID, action string) (int, error) {
	schemaName := s.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.merchant_audit_logs WHERE action = $1
	`, schemaName)

	var count int
	err := s.db.Pool().QueryRow(ctx, query, action).Scan(&count)
	return count, err
}
