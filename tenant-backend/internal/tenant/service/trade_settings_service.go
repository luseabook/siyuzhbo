package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// ============================================================
// 交易设置
// ============================================================

// TradeSettings 交易设置
type TradeSettings struct {
	ID                 string    `json:"id"`
	UnpaidCancelMins   int       `json:"unpaid_cancel_minutes"`
	AutoReceiveDays    int       `json:"auto_receive_days"`
	AutoCompleteDays   int       `json:"auto_complete_days"`
	AfterSaleDays      int       `json:"after_sale_days"`
	FreightOverlay     bool      `json:"freight_overlay"`
	InvoiceEnabled     bool      `json:"invoice_enabled"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// UpdateTradeSettingsRequest 更新交易设置
type UpdateTradeSettingsRequest struct {
	UnpaidCancelMins int  `json:"unpaid_cancel_minutes"`
	AutoReceiveDays  int  `json:"auto_receive_days"`
	AutoCompleteDays int  `json:"auto_complete_days"`
	AfterSaleDays    int  `json:"after_sale_days"`
	FreightOverlay   bool `json:"freight_overlay"`
	InvoiceEnabled   bool `json:"invoice_enabled"`
}

// TradeSettingsService 交易设置服务
type TradeSettingsService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewTradeSettingsService 创建交易设置服务
func NewTradeSettingsService(db *database.PostgresPool, log *logger.Logger) *TradeSettingsService {
	return &TradeSettingsService{db: db, log: log}
}

// Get 获取交易设置
func (s *TradeSettingsService) Get(ctx context.Context, schema string) (*TradeSettings, error) {
	query := fmt.Sprintf(`
		SELECT id, unpaid_cancel_minutes, auto_receive_days, auto_complete_days,
		       after_sale_days, freight_overlay, invoice_enabled, updated_at
		FROM %s.trade_settings WHERE id = 'default'
	`, schema)

	var ts TradeSettings
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&ts.ID, &ts.UnpaidCancelMins, &ts.AutoReceiveDays, &ts.AutoCompleteDays,
		&ts.AfterSaleDays, &ts.FreightOverlay, &ts.InvoiceEnabled, &ts.UpdatedAt,
	)
	if err != nil {
		return &TradeSettings{
			UnpaidCancelMins: 30,
			AutoReceiveDays:  15,
			AutoCompleteDays: 7,
			AfterSaleDays:    7,
		}, nil
	}
	return &ts, nil
}

// Update 更新交易设置
func (s *TradeSettingsService) Update(ctx context.Context, schema string, req UpdateTradeSettingsRequest) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.trade_settings (id, unpaid_cancel_minutes, auto_receive_days, auto_complete_days,
		    after_sale_days, freight_overlay, invoice_enabled, updated_at)
		VALUES ('default', $1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (id) DO UPDATE SET
		    unpaid_cancel_minutes=$1, auto_receive_days=$2, auto_complete_days=$3,
		    after_sale_days=$4, freight_overlay=$5, invoice_enabled=$6, updated_at=NOW()
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query,
		req.UnpaidCancelMins, req.AutoReceiveDays, req.AutoCompleteDays,
		req.AfterSaleDays, req.FreightOverlay, req.InvoiceEnabled,
	)
	if err != nil {
		return fmt.Errorf("failed to update trade settings: %w", err)
	}
	return nil
}
