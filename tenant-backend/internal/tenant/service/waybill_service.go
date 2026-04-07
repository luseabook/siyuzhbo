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
// 电子面单
// ============================================================

type WaybillConfig struct {
	ID             string    `json:"id"`
	Provider       string    `json:"provider"`
	AppKey         string    `json:"app_key"`
	AppSecret      string    `json:"app_secret"`
	Customer       string    `json:"customer"`
	IsEnabled      bool      `json:"is_enabled"`
	IsPrimary      bool      `json:"is_primary"`
	SenderName     string    `json:"sender_name"`
	SenderPhone    string    `json:"sender_phone"`
	SenderProvince string    `json:"sender_province"`
	SenderCity     string    `json:"sender_city"`
	SenderDistrict string    `json:"sender_district"`
	SenderAddress  string    `json:"sender_address"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type SaveWaybillConfigRequest struct {
	Provider       string `json:"provider"`
	AppKey         string `json:"app_key"`
	AppSecret      string `json:"app_secret"`
	Customer       string `json:"customer"`
	IsEnabled      bool   `json:"is_enabled"`
	IsPrimary      bool   `json:"is_primary"`
	SenderName     string `json:"sender_name"`
	SenderPhone    string `json:"sender_phone"`
	SenderProvince string `json:"sender_province"`
	SenderCity     string `json:"sender_city"`
	SenderDistrict string `json:"sender_district"`
	SenderAddress  string `json:"sender_address"`
}

type WaybillService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewWaybillService(db *database.PostgresPool, log *logger.Logger) *WaybillService {
	return &WaybillService{db: db, log: log}
}

func (s *WaybillService) List(ctx context.Context, schema string) ([]WaybillConfig, error) {
	q := fmt.Sprintf(`
		SELECT id, provider, COALESCE(app_key,''), COALESCE(app_secret,''), COALESCE(customer,''),
		       is_enabled, is_primary, COALESCE(sender_name,''), COALESCE(sender_phone,''),
		       COALESCE(sender_province,''), COALESCE(sender_city,''), COALESCE(sender_district,''),
		       COALESCE(sender_address,''), updated_at
		FROM %s.waybill_configs ORDER BY created_at
	`, schema)
	rows, err := s.db.Pool().Query(ctx, q)
	if err != nil { return nil, err }
	defer rows.Close()

	items := make([]WaybillConfig, 0)
	for rows.Next() {
		var c WaybillConfig
		rows.Scan(&c.ID, &c.Provider, &c.AppKey, &c.AppSecret, &c.Customer,
			&c.IsEnabled, &c.IsPrimary, &c.SenderName, &c.SenderPhone,
			&c.SenderProvince, &c.SenderCity, &c.SenderDistrict, &c.SenderAddress, &c.UpdatedAt)
		items = append(items, c)
	}
	return items, nil
}

func (s *WaybillService) Save(ctx context.Context, schema string, req SaveWaybillConfigRequest) error {
	if req.IsPrimary {
		s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.waybill_configs SET is_primary=false`, schema))
	}
	q := fmt.Sprintf(`
		INSERT INTO %s.waybill_configs (id, provider, app_key, app_secret, customer, is_enabled, is_primary,
		    sender_name, sender_phone, sender_province, sender_city, sender_district, sender_address, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NOW(),NOW())
		ON CONFLICT (id) DO UPDATE SET
		    app_key=$3, app_secret=$4, customer=$5, is_enabled=$6, is_primary=$7,
		    sender_name=$8, sender_phone=$9, sender_province=$10, sender_city=$11,
		    sender_district=$12, sender_address=$13, updated_at=NOW()
	`, schema)
	id := uuid.New().String()
	_, err := s.db.Pool().Exec(ctx, q, id, req.Provider, req.AppKey, req.AppSecret, req.Customer,
		req.IsEnabled, req.IsPrimary, req.SenderName, req.SenderPhone,
		req.SenderProvince, req.SenderCity, req.SenderDistrict, req.SenderAddress)
	return err
}

func (s *WaybillService) Delete(ctx context.Context, schema, id string) error {
	_, err := s.db.Pool().Exec(ctx, fmt.Sprintf(`DELETE FROM %s.waybill_configs WHERE id=$1`, schema), id)
	return err
}
