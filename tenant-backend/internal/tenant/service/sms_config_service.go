package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// ============================================================
// 短信配置
// ============================================================

// SMSChannelConfig 短信通道配置
type SMSChannelConfig struct {
	ID        string    `json:"id"`
	Provider  string    `json:"provider"`
	AccessKey string    `json:"access_key"`
	SecretKey string    `json:"secret_key"`
	SignName  string    `json:"sign_name"`
	Region    string    `json:"region"`
	SDKAppID  string    `json:"sdk_app_id"`
	IsEnabled bool      `json:"is_enabled"`
	IsPrimary bool      `json:"is_primary"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateSMSConfigRequest 创建短信配置
type CreateSMSConfigRequest struct {
	Provider  string `json:"provider"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	SignName  string `json:"sign_name"`
	Region    string `json:"region"`
	SDKAppID  string `json:"sdk_app_id"`
	IsEnabled bool   `json:"is_enabled"`
	IsPrimary bool   `json:"is_primary"`
}

// UpdateSMSConfigRequest 更新短信配置
type UpdateSMSConfigRequest struct {
	Provider  string `json:"provider"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	SignName  string `json:"sign_name"`
	Region    string `json:"region"`
	SDKAppID  string `json:"sdk_app_id"`
	IsEnabled bool   `json:"is_enabled"`
	IsPrimary bool   `json:"is_primary"`
}

// SMSConfigService 短信配置服务
type SMSConfigService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewSMSConfigService 创建短信配置服务
func NewSMSConfigService(db *database.PostgresPool, log *logger.Logger) *SMSConfigService {
	return &SMSConfigService{db: db, log: log}
}

// List 获取全部短信配置
func (s *SMSConfigService) List(ctx context.Context, schema string) ([]SMSChannelConfig, error) {
	query := fmt.Sprintf(`
		SELECT id, provider, access_key, secret_key, sign_name, region, sdk_app_id,
		       is_enabled, is_primary, created_at, updated_at
		FROM %s.sms_configs ORDER BY is_primary DESC, created_at
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list sms configs: %w", err)
	}
	defer rows.Close()

	items := make([]SMSChannelConfig, 0)
	for rows.Next() {
		var item SMSChannelConfig
		if err := rows.Scan(
			&item.ID, &item.Provider, &item.AccessKey, &item.SecretKey, &item.SignName,
			&item.Region, &item.SDKAppID, &item.IsEnabled, &item.IsPrimary,
			&item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			continue
		}
		items = append(items, item)
	}
	return items, nil
}

// Create 创建短信配置
func (s *SMSConfigService) Create(ctx context.Context, schema string, req CreateSMSConfigRequest) (*SMSChannelConfig, error) {
	id := uuid.New().String()

	// 如果设为主通道，先取消其他主通道
	if req.IsPrimary {
		resetQuery := fmt.Sprintf(`UPDATE %s.sms_configs SET is_primary = false WHERE is_primary = true`, schema)
		s.db.Pool().Exec(ctx, resetQuery)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.sms_configs (id, provider, access_key, secret_key, sign_name, region, sdk_app_id, is_enabled, is_primary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id,
		req.Provider, req.AccessKey, req.SecretKey, req.SignName, req.Region, req.SDKAppID,
		req.IsEnabled, req.IsPrimary,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create sms config: %w", err)
	}

	return &SMSChannelConfig{ID: id, Provider: req.Provider}, nil
}

// Update 更新短信配置
func (s *SMSConfigService) Update(ctx context.Context, schema, id string, req UpdateSMSConfigRequest) error {
	if req.IsPrimary {
		resetQuery := fmt.Sprintf(`UPDATE %s.sms_configs SET is_primary = false WHERE is_primary = true AND id != $1`, schema)
		s.db.Pool().Exec(ctx, resetQuery, id)
	}

	query := fmt.Sprintf(`
		UPDATE %s.sms_configs SET provider=$1, access_key=$2, secret_key=$3, sign_name=$4,
		    region=$5, sdk_app_id=$6, is_enabled=$7, is_primary=$8, updated_at=NOW()
		WHERE id=$9
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query,
		req.Provider, req.AccessKey, req.SecretKey, req.SignName, req.Region, req.SDKAppID,
		req.IsEnabled, req.IsPrimary, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update sms config: %w", err)
	}
	return nil
}

// Delete 删除短信配置
func (s *SMSConfigService) Delete(ctx context.Context, schema, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s.sms_configs WHERE id = $1`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete sms config: %w", err)
	}
	return nil
}

// GetPrimary 获取主通道
func (s *SMSConfigService) GetPrimary(ctx context.Context, schema string) (*SMSChannelConfig, error) {
	query := fmt.Sprintf(`
		SELECT id, provider, access_key, secret_key, sign_name, region, sdk_app_id,
		       is_enabled, is_primary, created_at, updated_at
		FROM %s.sms_configs WHERE is_primary = true AND is_enabled = true LIMIT 1
	`, schema)

	var item SMSChannelConfig
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&item.ID, &item.Provider, &item.AccessKey, &item.SecretKey, &item.SignName,
		&item.Region, &item.SDKAppID, &item.IsEnabled, &item.IsPrimary,
		&item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("no primary sms config found: %w", err)
	}
	return &item, nil
}
