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
// 砍价活动
// ============================================================

type BargainActivity struct {
	ID             string    `json:"id"`
	ProductID      string    `json:"product_id"`
	ProductName    string    `json:"product_name"`
	ProductImage   string    `json:"product_image"`
	OriginalPrice  float64   `json:"original_price"`
	MinPrice       float64   `json:"min_price"`
	BargainCount   int       `json:"bargain_count"`
	PerBargainMin  float64   `json:"per_bargain_min"`
	PerBargainMax  float64   `json:"per_bargain_max"`
	Stock          int       `json:"stock"`
	SoldCount      int       `json:"sold_count"`
	LimitPerUser   int       `json:"limit_per_user"`
	Status         string    `json:"status"`
	StartTime      *time.Time `json:"start_time"`
	EndTime        *time.Time `json:"end_time"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateBargainRequest struct {
	ProductID     string  `json:"product_id"`
	ProductName   string  `json:"product_name"`
	ProductImage  string  `json:"product_image"`
	OriginalPrice float64 `json:"original_price"`
	MinPrice      float64 `json:"min_price"`
	BargainCount  int     `json:"bargain_count"`
	PerBargainMin float64 `json:"per_bargain_min"`
	PerBargainMax float64 `json:"per_bargain_max"`
	Stock         int     `json:"stock"`
	LimitPerUser  int     `json:"limit_per_user"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time"`
}

type UpdateBargainRequest struct {
	ProductName   string  `json:"product_name"`
	ProductImage  string  `json:"product_image"`
	OriginalPrice float64 `json:"original_price"`
	MinPrice      float64 `json:"min_price"`
	BargainCount  int     `json:"bargain_count"`
	PerBargainMin float64 `json:"per_bargain_min"`
	PerBargainMax float64 `json:"per_bargain_max"`
	Stock         int     `json:"stock"`
	LimitPerUser  int     `json:"limit_per_user"`
	Status        string  `json:"status"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time"`
}

// BargainService 砍价服务
type BargainService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewBargainService(db *database.PostgresPool, log *logger.Logger) *BargainService {
	return &BargainService{db: db, log: log}
}

func (s *BargainService) List(ctx context.Context, schema, status string, page, pageSize int) ([]BargainActivity, int, error) {
	if page <= 0 { page = 1 }
	if pageSize <= 0 { pageSize = 20 }

	where := "WHERE 1=1"
	args := []interface{}{}
	idx := 1
	if status != "" {
		where += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, status)
		idx++
	}

	countQ := fmt.Sprintf(`SELECT COUNT(*) FROM %s.bargain_activities %s`, schema, where)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	listQ := fmt.Sprintf(`
		SELECT id, product_id, COALESCE(product_name,''), COALESCE(product_image,''),
		       original_price, min_price, bargain_count, per_bargain_min, per_bargain_max,
		       stock, sold_count, limit_per_user, status, start_time, end_time, created_at
		FROM %s.bargain_activities %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d
	`, schema, where, idx, idx+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQ, args...)
	if err != nil { return nil, 0, err }
	defer rows.Close()

	items := make([]BargainActivity, 0)
	for rows.Next() {
		var a BargainActivity
		if err := rows.Scan(&a.ID, &a.ProductID, &a.ProductName, &a.ProductImage,
			&a.OriginalPrice, &a.MinPrice, &a.BargainCount, &a.PerBargainMin, &a.PerBargainMax,
			&a.Stock, &a.SoldCount, &a.LimitPerUser, &a.Status, &a.StartTime, &a.EndTime, &a.CreatedAt,
		); err != nil { continue }
		items = append(items, a)
	}
	return items, total, nil
}

func (s *BargainService) Create(ctx context.Context, schema string, req CreateBargainRequest) (*BargainActivity, error) {
	id := uuid.New().String()
	query := fmt.Sprintf(`
		INSERT INTO %s.bargain_activities (id, product_id, product_name, product_image, original_price, min_price,
		    bargain_count, per_bargain_min, per_bargain_max, stock, limit_per_user, status, start_time, end_time, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'draft',$12::timestamp,$13::timestamp,NOW(),NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id,
		req.ProductID, req.ProductName, req.ProductImage, req.OriginalPrice, req.MinPrice,
		req.BargainCount, req.PerBargainMin, req.PerBargainMax, req.Stock, req.LimitPerUser,
		req.StartTime, req.EndTime,
	)
	if err != nil { return nil, fmt.Errorf("failed to create bargain: %w", err) }
	return &BargainActivity{ID: id, ProductName: req.ProductName}, nil
}

func (s *BargainService) Update(ctx context.Context, schema, id string, req UpdateBargainRequest) error {
	query := fmt.Sprintf(`
		UPDATE %s.bargain_activities SET product_name=$1, product_image=$2, original_price=$3, min_price=$4,
		    bargain_count=$5, per_bargain_min=$6, per_bargain_max=$7, stock=$8, limit_per_user=$9,
		    status=$10, start_time=$11::timestamp, end_time=$12::timestamp, updated_at=NOW()
		WHERE id=$13
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query,
		req.ProductName, req.ProductImage, req.OriginalPrice, req.MinPrice,
		req.BargainCount, req.PerBargainMin, req.PerBargainMax, req.Stock, req.LimitPerUser,
		req.Status, req.StartTime, req.EndTime, id,
	)
	return err
}

func (s *BargainService) Delete(ctx context.Context, schema, id string) error {
	_, err := s.db.Pool().Exec(ctx, fmt.Sprintf(`DELETE FROM %s.bargain_activities WHERE id=$1`, schema), id)
	return err
}
