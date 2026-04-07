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
// 门店 O2O
// ============================================================

// Store 门店
type Store struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Phone         string    `json:"phone"`
	Province      string    `json:"province"`
	City          string    `json:"city"`
	District      string    `json:"district"`
	Address       string    `json:"address"`
	Latitude      float64   `json:"latitude"`
	Longitude     float64   `json:"longitude"`
	BusinessHours string    `json:"business_hours"`
	Image         string    `json:"image"`
	IsEnabled     bool      `json:"is_enabled"`
	Sort          int       `json:"sort"`
	ClerkCount    int       `json:"clerk_count,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateStoreRequest 创建门店
type CreateStoreRequest struct {
	Name          string  `json:"name"`
	Phone         string  `json:"phone"`
	Province      string  `json:"province"`
	City          string  `json:"city"`
	District      string  `json:"district"`
	Address       string  `json:"address"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	BusinessHours string  `json:"business_hours"`
	Image         string  `json:"image"`
	Sort          int     `json:"sort"`
}

// UpdateStoreRequest 更新门店
type UpdateStoreRequest struct {
	Name          string  `json:"name"`
	Phone         string  `json:"phone"`
	Province      string  `json:"province"`
	City          string  `json:"city"`
	District      string  `json:"district"`
	Address       string  `json:"address"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	BusinessHours string  `json:"business_hours"`
	Image         string  `json:"image"`
	IsEnabled     bool    `json:"is_enabled"`
	Sort          int     `json:"sort"`
}

// StoreClerk 店员
type StoreClerk struct {
	ID        string    `json:"id"`
	StoreID   string    `json:"store_id"`
	StoreName string    `json:"store_name,omitempty"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	IsEnabled bool      `json:"is_enabled"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateClerkRequest 创建店员
type CreateClerkRequest struct {
	StoreID string `json:"store_id"`
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Role    string `json:"role"`
}

// VerificationRecord 核销记录
type VerificationRecord struct {
	ID         string    `json:"id"`
	StoreID    string    `json:"store_id"`
	StoreName  string    `json:"store_name,omitempty"`
	ClerkID    string    `json:"clerk_id"`
	ClerkName  string    `json:"clerk_name,omitempty"`
	OrderID    string    `json:"order_id"`
	OrderNo    string    `json:"order_no"`
	VerifyCode string    `json:"verify_code"`
	UserID     string    `json:"user_id"`
	Amount     float64   `json:"amount"`
	Status     string    `json:"status"`
	Remark     string    `json:"remark"`
	VerifiedAt time.Time `json:"verified_at"`
}

// ============================================================
// Service
// ============================================================

// StoreService 门店服务
type StoreService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewStoreService 创建门店服务
func NewStoreService(db *database.PostgresPool, log *logger.Logger) *StoreService {
	return &StoreService{db: db, log: log}
}

// ==================== 门店管理 ====================

// ListStores 门店列表
func (s *StoreService) ListStores(ctx context.Context, schema string, page, pageSize int) ([]Store, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.stores`, schema)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count stores: %w", err)
	}

	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT s.id, s.name, COALESCE(s.phone,''), COALESCE(s.province,''), COALESCE(s.city,''),
		       COALESCE(s.district,''), COALESCE(s.address,''), COALESCE(s.latitude,0), COALESCE(s.longitude,0),
		       COALESCE(s.business_hours,''), COALESCE(s.image,''), s.is_enabled, s.sort, s.created_at,
		       (SELECT COUNT(*) FROM %s.store_clerks c WHERE c.store_id = s.id)
		FROM %s.stores s ORDER BY s.sort, s.created_at DESC LIMIT $1 OFFSET $2
	`, schema, schema)

	rows, err := s.db.Pool().Query(ctx, listQuery, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list stores: %w", err)
	}
	defer rows.Close()

	items := make([]Store, 0)
	for rows.Next() {
		var st Store
		if err := rows.Scan(
			&st.ID, &st.Name, &st.Phone, &st.Province, &st.City,
			&st.District, &st.Address, &st.Latitude, &st.Longitude,
			&st.BusinessHours, &st.Image, &st.IsEnabled, &st.Sort, &st.CreatedAt,
			&st.ClerkCount,
		); err != nil {
			continue
		}
		items = append(items, st)
	}
	return items, total, nil
}

// CreateStore 创建门店
func (s *StoreService) CreateStore(ctx context.Context, schema string, req CreateStoreRequest) (*Store, error) {
	id := uuid.New().String()
	query := fmt.Sprintf(`
		INSERT INTO %s.stores (id, name, phone, province, city, district, address, latitude, longitude, business_hours, image, sort, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,NOW(),NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id,
		req.Name, req.Phone, req.Province, req.City, req.District, req.Address,
		req.Latitude, req.Longitude, req.BusinessHours, req.Image, req.Sort,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create store: %w", err)
	}
	return &Store{ID: id, Name: req.Name, IsEnabled: true}, nil
}

// UpdateStore 更新门店
func (s *StoreService) UpdateStore(ctx context.Context, schema, id string, req UpdateStoreRequest) error {
	query := fmt.Sprintf(`
		UPDATE %s.stores SET name=$1, phone=$2, province=$3, city=$4, district=$5, address=$6,
		    latitude=$7, longitude=$8, business_hours=$9, image=$10, is_enabled=$11, sort=$12, updated_at=NOW()
		WHERE id=$13
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query,
		req.Name, req.Phone, req.Province, req.City, req.District, req.Address,
		req.Latitude, req.Longitude, req.BusinessHours, req.Image, req.IsEnabled, req.Sort, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update store: %w", err)
	}
	return nil
}

// DeleteStore 删除门店
func (s *StoreService) DeleteStore(ctx context.Context, schema, id string) error {
	// 先删店员
	clerkQuery := fmt.Sprintf(`DELETE FROM %s.store_clerks WHERE store_id = $1`, schema)
	s.db.Pool().Exec(ctx, clerkQuery, id)

	query := fmt.Sprintf(`DELETE FROM %s.stores WHERE id = $1`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete store: %w", err)
	}
	return nil
}

// ==================== 店员管理 ====================

// ListClerks 店员列表
func (s *StoreService) ListClerks(ctx context.Context, schema, storeID string, page, pageSize int) ([]StoreClerk, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	where := "WHERE 1=1"
	args := []interface{}{}
	idx := 1
	if storeID != "" {
		where += fmt.Sprintf(" AND c.store_id = $%d", idx)
		args = append(args, storeID)
		idx++
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.store_clerks c %s`, schema, where)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT c.id, c.store_id, COALESCE(st.name,''), c.name, c.phone, c.role, c.is_enabled, c.created_at
		FROM %s.store_clerks c
		LEFT JOIN %s.stores st ON c.store_id = st.id
		%s ORDER BY c.created_at DESC LIMIT $%d OFFSET $%d
	`, schema, schema, where, idx, idx+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]StoreClerk, 0)
	for rows.Next() {
		var cl StoreClerk
		if err := rows.Scan(
			&cl.ID, &cl.StoreID, &cl.StoreName, &cl.Name, &cl.Phone, &cl.Role, &cl.IsEnabled, &cl.CreatedAt,
		); err != nil {
			continue
		}
		items = append(items, cl)
	}
	return items, total, nil
}

// CreateClerk 创建店员
func (s *StoreService) CreateClerk(ctx context.Context, schema string, req CreateClerkRequest) (*StoreClerk, error) {
	id := uuid.New().String()
	if req.Role == "" {
		req.Role = "clerk"
	}
	query := fmt.Sprintf(`
		INSERT INTO %s.store_clerks (id, store_id, name, phone, role, is_enabled, created_at)
		VALUES ($1,$2,$3,$4,$5,true,NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id, req.StoreID, req.Name, req.Phone, req.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to create clerk: %w", err)
	}
	return &StoreClerk{ID: id, StoreID: req.StoreID, Name: req.Name, Phone: req.Phone, Role: req.Role}, nil
}

// DeleteClerk 删除店员
func (s *StoreService) DeleteClerk(ctx context.Context, schema, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s.store_clerks WHERE id = $1`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id)
	return err
}

// ==================== 核销管理 ====================

// ListVerifications 核销记录列表
func (s *StoreService) ListVerifications(ctx context.Context, schema, storeID string, page, pageSize int) ([]VerificationRecord, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	where := "WHERE 1=1"
	args := []interface{}{}
	idx := 1
	if storeID != "" {
		where += fmt.Sprintf(" AND v.store_id = $%d", idx)
		args = append(args, storeID)
		idx++
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.verification_records v %s`, schema, where)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT v.id, v.store_id, COALESCE(st.name,''), COALESCE(v.clerk_id,''), COALESCE(c.name,''),
		       v.order_id, COALESCE(v.order_no,''), COALESCE(v.verify_code,''), COALESCE(v.user_id,''),
		       v.amount, v.status, COALESCE(v.remark,''), v.verified_at
		FROM %s.verification_records v
		LEFT JOIN %s.stores st ON v.store_id = st.id
		LEFT JOIN %s.store_clerks c ON v.clerk_id = c.id
		%s ORDER BY v.verified_at DESC LIMIT $%d OFFSET $%d
	`, schema, schema, schema, where, idx, idx+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]VerificationRecord, 0)
	for rows.Next() {
		var vr VerificationRecord
		if err := rows.Scan(
			&vr.ID, &vr.StoreID, &vr.StoreName, &vr.ClerkID, &vr.ClerkName,
			&vr.OrderID, &vr.OrderNo, &vr.VerifyCode, &vr.UserID,
			&vr.Amount, &vr.Status, &vr.Remark, &vr.VerifiedAt,
		); err != nil {
			continue
		}
		items = append(items, vr)
	}
	return items, total, nil
}
