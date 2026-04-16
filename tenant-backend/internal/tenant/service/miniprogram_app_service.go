package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/wechat"

	"github.com/jackc/pgx/v5"
)

type MiniProgramApp struct {
	ID                 string     `json:"id"`
	AppID              string     `json:"app_id"`
	AppSecret          string     `json:"app_secret,omitempty"`
	AppName            string     `json:"app_name"`
	OriginalID         string     `json:"original_id"`
	PrincipalName      string     `json:"principal_name"`
	Status             string     `json:"status"`
	CurrentVersion     string     `json:"current_version"`
	CurrentVersionDesc string     `json:"current_version_desc"`
	LastAuditStatus    string     `json:"last_audit_status"`
	LastAuditReason    string     `json:"last_audit_reason"`
	LastAuditID        string     `json:"last_audit_id"`
	LastUploadedAt     *time.Time `json:"last_uploaded_at"`
	LastReleasedAt     *time.Time `json:"last_released_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type MiniProgramAppService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewMiniProgramAppService(db *database.PostgresPool, log *logger.Logger) *MiniProgramAppService {
	return &MiniProgramAppService{db: db, log: log}
}

func (s *MiniProgramAppService) ensureTable(ctx context.Context, tenantSchema string) error {
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.tenant_miniprogram_apps (
			id TEXT PRIMARY KEY,
			app_id VARCHAR(64) NOT NULL DEFAULT '',
			app_secret VARCHAR(128) NOT NULL DEFAULT '',
			app_name VARCHAR(128) NOT NULL DEFAULT '',
			original_id VARCHAR(128) NOT NULL DEFAULT '',
			principal_name VARCHAR(128) NOT NULL DEFAULT '',
			status VARCHAR(32) NOT NULL DEFAULT 'unconfigured',
			current_version VARCHAR(64) NOT NULL DEFAULT '',
			current_version_desc TEXT NOT NULL DEFAULT '',
			last_audit_status VARCHAR(32) NOT NULL DEFAULT '',
			last_audit_reason TEXT NOT NULL DEFAULT '',
			last_audit_id VARCHAR(64) NOT NULL DEFAULT '',
			last_uploaded_at TIMESTAMPTZ NULL,
			last_released_at TIMESTAMPTZ NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, query)
	return err
}

func (s *MiniProgramAppService) GetApp(ctx context.Context, tenantSchema string) (*MiniProgramApp, error) {
	if err := s.ensureTable(ctx, tenantSchema); err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT id, app_id, app_secret, app_name, original_id, principal_name,
			status, current_version, current_version_desc, last_audit_status,
			last_audit_reason, last_audit_id, last_uploaded_at, last_released_at,
			created_at, updated_at
		FROM %s.tenant_miniprogram_apps
		WHERE id = 'default'
	`, tenantSchema)

	app := &MiniProgramApp{}
	var appSecret string
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&app.ID,
		&app.AppID,
		&appSecret,
		&app.AppName,
		&app.OriginalID,
		&app.PrincipalName,
		&app.Status,
		&app.CurrentVersion,
		&app.CurrentVersionDesc,
		&app.LastAuditStatus,
		&app.LastAuditReason,
		&app.LastAuditID,
		&app.LastUploadedAt,
		&app.LastReleasedAt,
		&app.CreatedAt,
		&app.UpdatedAt,
	)
	if err == nil {
		if appSecret != "" {
			app.AppSecret = secretMask
		}
		return app, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	legacyQuery := fmt.Sprintf(`
		SELECT COALESCE(mini_app_id, ''), COALESCE(mini_app_secret, ''), updated_at
		FROM %s.shop_configs WHERE id = 'default'
	`, tenantSchema)
	var updatedAt time.Time
	if legacyErr := s.db.Pool().QueryRow(ctx, legacyQuery).Scan(&app.AppID, &appSecret, &updatedAt); legacyErr != nil {
		if errors.Is(legacyErr, pgx.ErrNoRows) {
			return &MiniProgramApp{
				ID:     "default",
				Status: "unconfigured",
			}, nil
		}
		return nil, legacyErr
	}

	app.ID = "default"
	app.Status = "legacy"
	app.UpdatedAt = updatedAt
	app.CreatedAt = updatedAt
	if app.AppID != "" {
		app.Status = "configured"
	}
	if appSecret != "" {
		app.AppSecret = secretMask
	}
	return app, nil
}

func (s *MiniProgramAppService) SaveApp(ctx context.Context, tenantSchema string, app *MiniProgramApp) error {
	if err := s.ensureTable(ctx, tenantSchema); err != nil {
		return err
	}

	appSecret := app.AppSecret
	if appSecret == secretMask {
		appSecret = ""
	}
	status := app.Status
	if status == "" {
		if app.AppID == "" {
			status = "unconfigured"
		} else {
			status = "configured"
		}
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.tenant_miniprogram_apps (
			id, app_id, app_secret, app_name, original_id, principal_name,
			status, current_version, current_version_desc, last_audit_status,
			last_audit_reason, last_audit_id, last_uploaded_at, last_released_at,
			created_at, updated_at
		) VALUES (
			'default', $1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13,
			NOW(), NOW()
		)
		ON CONFLICT (id) DO UPDATE SET
			app_id = EXCLUDED.app_id,
			app_secret = CASE WHEN EXCLUDED.app_secret = '' THEN %s.tenant_miniprogram_apps.app_secret ELSE EXCLUDED.app_secret END,
			app_name = EXCLUDED.app_name,
			original_id = EXCLUDED.original_id,
			principal_name = EXCLUDED.principal_name,
			status = EXCLUDED.status,
			current_version = EXCLUDED.current_version,
			current_version_desc = EXCLUDED.current_version_desc,
			last_audit_status = EXCLUDED.last_audit_status,
			last_audit_reason = EXCLUDED.last_audit_reason,
			last_audit_id = EXCLUDED.last_audit_id,
			last_uploaded_at = EXCLUDED.last_uploaded_at,
			last_released_at = EXCLUDED.last_released_at,
			updated_at = NOW()
	`, tenantSchema, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, query,
		app.AppID,
		appSecret,
		app.AppName,
		app.OriginalID,
		app.PrincipalName,
		status,
		app.CurrentVersion,
		app.CurrentVersionDesc,
		app.LastAuditStatus,
		app.LastAuditReason,
		app.LastAuditID,
		app.LastUploadedAt,
		app.LastReleasedAt,
	)
	if err != nil {
		return err
	}

	legacyQuery := fmt.Sprintf(`
		UPDATE %s.shop_configs SET
			mini_app_id = $1,
			mini_app_secret = CASE WHEN $2 = '' THEN mini_app_secret ELSE $2 END,
			updated_at = NOW()
		WHERE id = 'default'
	`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, legacyQuery, app.AppID, appSecret)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		insertLegacyQuery := fmt.Sprintf(`
			INSERT INTO %s.shop_configs (id, mini_app_id, mini_app_secret, created_at, updated_at)
			VALUES ('default', $1, $2, NOW(), NOW())
		`, tenantSchema)
		if _, err := s.db.Pool().Exec(ctx, insertLegacyQuery, app.AppID, appSecret); err != nil {
			return err
		}
	}

	if app.AppID != "" && appSecret != "" {
		wechat.ClearAccessTokenCache(app.AppID)
		s.log.Info("Cleared access_token cache for tenant mini program", "appID", app.AppID)
	}

	return nil
}

func (s *MiniProgramAppService) GetEffectiveConfig(ctx context.Context, tenantSchema string) (string, string, error) {
	if err := s.ensureTable(ctx, tenantSchema); err != nil {
		return "", "", err
	}

	query := fmt.Sprintf(`
		SELECT COALESCE(app_id, ''), COALESCE(app_secret, '')
		FROM %s.tenant_miniprogram_apps WHERE id = 'default'
	`, tenantSchema)
	var appID string
	var appSecret string
	if err := s.db.Pool().QueryRow(ctx, query).Scan(&appID, &appSecret); err == nil {
		if appID != "" || appSecret != "" {
			return appID, appSecret, nil
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return "", "", err
	}

	legacyQuery := fmt.Sprintf(`
		SELECT COALESCE(mini_app_id, ''), COALESCE(mini_app_secret, '')
		FROM %s.shop_configs WHERE id = 'default'
	`, tenantSchema)
	if err := s.db.Pool().QueryRow(ctx, legacyQuery).Scan(&appID, &appSecret); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", nil
		}
		return "", "", err
	}
	return appID, appSecret, nil
}
