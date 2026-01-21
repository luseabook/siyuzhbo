package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// SiteMessage represents a site message
type SiteMessage struct {
	ID         string     `json:"id" db:"id"`
	Title      string     `json:"title" db:"title"`
	Content    string     `json:"content" db:"content"`
	Type       string     `json:"type" db:"type"`               // system/promotion/order
	TargetType string     `json:"target_type" db:"target_type"` // all/group/user
	TargetIDs  []string   `json:"target_ids" db:"target_ids"`
	SendTime   *time.Time `json:"send_time" db:"send_time"`
	Status     string     `json:"status" db:"status"` // draft/scheduled/sent
	ReadCount  int        `json:"read_count" db:"read_count"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}

// SubscribeTemplate represents a subscribe message template
type SubscribeTemplate struct {
	ID         string `json:"id" db:"id"`
	TemplateID string `json:"template_id" db:"template_id"`
	Name       string `json:"name" db:"name"`
	Type       string `json:"type" db:"type"` // order_ship/order_refund/live_start
	Enabled    bool   `json:"enabled" db:"enabled"`
}

// SMSTemplate represents an SMS template
type SMSTemplate struct {
	ID         string    `json:"id" db:"id"`
	TemplateID string    `json:"template_id" db:"template_id"`
	Name       string    `json:"name" db:"name"`
	Content    string    `json:"content" db:"content"`
	Type       string    `json:"type" db:"type"` // verify/notify/marketing
	Enabled    bool      `json:"enabled" db:"enabled"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// SMSLog represents an SMS send log
type SMSLog struct {
	ID         string    `json:"id" db:"id"`
	Phone      string    `json:"phone" db:"phone"`
	TemplateID string    `json:"template_id" db:"template_id"`
	Content    string    `json:"content" db:"content"`
	Status     string    `json:"status" db:"status"` // success/failed
	ErrorMsg   string    `json:"error_msg" db:"error_msg"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// SMSConfig represents SMS configuration
type SMSConfig struct {
	Provider        string `json:"provider" db:"provider"` // aliyun/tencent
	AccessKeyID     string `json:"access_key_id" db:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret" db:"access_key_secret"`
	SignName        string `json:"sign_name" db:"sign_name"`
	Enabled         bool   `json:"enabled" db:"enabled"`
}

// MessageService handles message business logic
type MessageService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewMessageService creates a new message service
func NewMessageService(db *database.PostgresPool, log *logger.Logger) *MessageService {
	return &MessageService{db: db, log: log}
}

// ListSiteMessages returns a paginated list of site messages
func (s *MessageService) ListSiteMessages(ctx context.Context, tenantSchema string, page, pageSize int) ([]SiteMessage, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.site_messages`, tenantSchema)
	var total int
	err := s.db.Pool().QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count messages: %w", err)
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`
		SELECT id, title, content, type, target_type, target_ids, send_time, status, 
		       COALESCE(read_count, 0) as read_count, created_at
		FROM %s.site_messages
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	var messages []SiteMessage
	for rows.Next() {
		var m SiteMessage
		err := rows.Scan(&m.ID, &m.Title, &m.Content, &m.Type, &m.TargetType, &m.TargetIDs,
			&m.SendTime, &m.Status, &m.ReadCount, &m.CreatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, m)
	}

	return messages, total, nil
}

// CreateSiteMessage creates a new site message
func (s *MessageService) CreateSiteMessage(ctx context.Context, tenantSchema string, title, content, msgType, targetType string, targetIDs []string) (*SiteMessage, error) {
	query := fmt.Sprintf(`
		INSERT INTO %s.site_messages (id, title, content, type, target_type, target_ids, status, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, 'draft', NOW())
		RETURNING id, created_at
	`, tenantSchema)

	var m SiteMessage
	m.Title = title
	m.Content = content
	m.Type = msgType
	m.TargetType = targetType
	m.TargetIDs = targetIDs
	m.Status = "draft"

	err := s.db.Pool().QueryRow(ctx, query, title, content, msgType, targetType, targetIDs).Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	return &m, nil
}

// SendSiteMessage sends a site message
func (s *MessageService) SendSiteMessage(ctx context.Context, tenantSchema string, id string) error {
	query := fmt.Sprintf(`
		UPDATE %s.site_messages 
		SET status = 'sent', send_time = NOW()
		WHERE id = $1 AND status = 'draft'
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("message not found or already sent")
	}

	return nil
}

// DeleteSiteMessage deletes a site message
func (s *MessageService) DeleteSiteMessage(ctx context.Context, tenantSchema string, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s.site_messages WHERE id = $1`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("message not found")
	}

	return nil
}

// GetSubscribeTemplates returns subscribe message templates
func (s *MessageService) GetSubscribeTemplates(ctx context.Context, tenantSchema string) ([]SubscribeTemplate, error) {
	query := fmt.Sprintf(`
		SELECT id, template_id, name, type, enabled
		FROM %s.subscribe_templates
		ORDER BY type
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query templates: %w", err)
	}
	defer rows.Close()

	var templates []SubscribeTemplate
	for rows.Next() {
		var t SubscribeTemplate
		err := rows.Scan(&t.ID, &t.TemplateID, &t.Name, &t.Type, &t.Enabled)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}
		templates = append(templates, t)
	}

	return templates, nil
}

// UpdateSubscribeTemplate updates a subscribe template
func (s *MessageService) UpdateSubscribeTemplate(ctx context.Context, tenantSchema string, templateType, templateID string, enabled bool) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.subscribe_templates (id, template_id, name, type, enabled)
		VALUES (gen_random_uuid(), $1, $2, $2, $3)
		ON CONFLICT (type) DO UPDATE SET template_id = $1, enabled = $3
	`, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, query, templateID, templateType, enabled)
	if err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	return nil
}

// GetSMSConfig returns SMS configuration
func (s *MessageService) GetSMSConfig(ctx context.Context, tenantSchema string) (*SMSConfig, error) {
	query := fmt.Sprintf(`
		SELECT provider, access_key_id, access_key_secret, sign_name, enabled
		FROM %s.sms_config
		LIMIT 1
	`, tenantSchema)

	var cfg SMSConfig
	err := s.db.Pool().QueryRow(ctx, query).Scan(&cfg.Provider, &cfg.AccessKeyID, &cfg.AccessKeySecret, &cfg.SignName, &cfg.Enabled)
	if err != nil {
		// Return default config if not found
		return &SMSConfig{Provider: "aliyun", Enabled: false}, nil
	}

	return &cfg, nil
}

// UpdateSMSConfig updates SMS configuration
func (s *MessageService) UpdateSMSConfig(ctx context.Context, tenantSchema string, cfg SMSConfig) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.sms_config (id, provider, access_key_id, access_key_secret, sign_name, enabled)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET 
			provider = $1, access_key_id = $2, access_key_secret = $3, sign_name = $4, enabled = $5
	`, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, query, cfg.Provider, cfg.AccessKeyID, cfg.AccessKeySecret, cfg.SignName, cfg.Enabled)
	if err != nil {
		return fmt.Errorf("failed to update SMS config: %w", err)
	}

	return nil
}

// ListSMSTemplates returns SMS templates
func (s *MessageService) ListSMSTemplates(ctx context.Context, tenantSchema string) ([]SMSTemplate, error) {
	query := fmt.Sprintf(`
		SELECT id, template_id, name, content, type, enabled, created_at
		FROM %s.sms_templates
		ORDER BY created_at DESC
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query SMS templates: %w", err)
	}
	defer rows.Close()

	var templates []SMSTemplate
	for rows.Next() {
		var t SMSTemplate
		err := rows.Scan(&t.ID, &t.TemplateID, &t.Name, &t.Content, &t.Type, &t.Enabled, &t.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan SMS template: %w", err)
		}
		templates = append(templates, t)
	}

	return templates, nil
}

// CreateSMSTemplate creates an SMS template
func (s *MessageService) CreateSMSTemplate(ctx context.Context, tenantSchema string, templateID, name, content, smsType string) (*SMSTemplate, error) {
	query := fmt.Sprintf(`
		INSERT INTO %s.sms_templates (id, template_id, name, content, type, enabled, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, true, NOW())
		RETURNING id, created_at
	`, tenantSchema)

	var t SMSTemplate
	t.TemplateID = templateID
	t.Name = name
	t.Content = content
	t.Type = smsType
	t.Enabled = true

	err := s.db.Pool().QueryRow(ctx, query, templateID, name, content, smsType).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create SMS template: %w", err)
	}

	return &t, nil
}

// UpdateSMSTemplate updates an SMS template
func (s *MessageService) UpdateSMSTemplate(ctx context.Context, tenantSchema string, id, templateID, name, content string, enabled bool) error {
	query := fmt.Sprintf(`
		UPDATE %s.sms_templates 
		SET template_id = $2, name = $3, content = $4, enabled = $5
		WHERE id = $1
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, query, id, templateID, name, content, enabled)
	if err != nil {
		return fmt.Errorf("failed to update SMS template: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("SMS template not found")
	}

	return nil
}

// DeleteSMSTemplate deletes an SMS template
func (s *MessageService) DeleteSMSTemplate(ctx context.Context, tenantSchema string, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s.sms_templates WHERE id = $1`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete SMS template: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("SMS template not found")
	}

	return nil
}

// ListSMSLogs returns SMS send logs
func (s *MessageService) ListSMSLogs(ctx context.Context, tenantSchema string, page, pageSize int) ([]SMSLog, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.sms_logs`, tenantSchema)
	var total int
	err := s.db.Pool().QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count SMS logs: %w", err)
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`
		SELECT id, phone, template_id, content, status, error_msg, created_at
		FROM %s.sms_logs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query SMS logs: %w", err)
	}
	defer rows.Close()

	var logs []SMSLog
	for rows.Next() {
		var l SMSLog
		err := rows.Scan(&l.ID, &l.Phone, &l.TemplateID, &l.Content, &l.Status, &l.ErrorMsg, &l.CreatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan SMS log: %w", err)
		}
		logs = append(logs, l)
	}

	return logs, total, nil
}
