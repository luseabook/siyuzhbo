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
// 预售活动
// ============================================================

type PresaleActivity struct {
	ID             string     `json:"id"`
	ProductID      string     `json:"product_id"`
	ProductName    string     `json:"product_name"`
	ProductImage   string     `json:"product_image"`
	PresalePrice   float64    `json:"presale_price"`
	OriginalPrice  float64    `json:"original_price"`
	Deposit        float64    `json:"deposit"`
	Stock          int        `json:"stock"`
	SoldCount      int        `json:"sold_count"`
	LimitPerUser   int        `json:"limit_per_user"`
	Status         string     `json:"status"`
	PresaleStart   *time.Time `json:"presale_start"`
	PresaleEnd     *time.Time `json:"presale_end"`
	DeliveryStart  *time.Time `json:"delivery_start"`
	DeliveryEnd    *time.Time `json:"delivery_end"`
	CreatedAt      time.Time  `json:"created_at"`
}

type CreatePresaleRequest struct {
	ProductID     string  `json:"product_id"`
	ProductName   string  `json:"product_name"`
	ProductImage  string  `json:"product_image"`
	PresalePrice  float64 `json:"presale_price"`
	OriginalPrice float64 `json:"original_price"`
	Deposit       float64 `json:"deposit"`
	Stock         int     `json:"stock"`
	LimitPerUser  int     `json:"limit_per_user"`
	PresaleStart  string  `json:"presale_start"`
	PresaleEnd    string  `json:"presale_end"`
	DeliveryStart string  `json:"delivery_start"`
	DeliveryEnd   string  `json:"delivery_end"`
}

type UpdatePresaleRequest struct {
	ProductName   string  `json:"product_name"`
	ProductImage  string  `json:"product_image"`
	PresalePrice  float64 `json:"presale_price"`
	OriginalPrice float64 `json:"original_price"`
	Deposit       float64 `json:"deposit"`
	Stock         int     `json:"stock"`
	LimitPerUser  int     `json:"limit_per_user"`
	Status        string  `json:"status"`
	PresaleStart  string  `json:"presale_start"`
	PresaleEnd    string  `json:"presale_end"`
	DeliveryStart string  `json:"delivery_start"`
	DeliveryEnd   string  `json:"delivery_end"`
}

type PresaleService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewPresaleService(db *database.PostgresPool, log *logger.Logger) *PresaleService {
	return &PresaleService{db: db, log: log}
}

func (s *PresaleService) List(ctx context.Context, schema, status string, page, pageSize int) ([]PresaleActivity, int, error) {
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

	var total int
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.presale_activities %s`, schema, where), args...).Scan(&total)

	offset := (page - 1) * pageSize
	q := fmt.Sprintf(`
		SELECT id, product_id, COALESCE(product_name,''), COALESCE(product_image,''),
		       presale_price, COALESCE(original_price,0), deposit, stock, sold_count, limit_per_user,
		       status, presale_start, presale_end, delivery_start, delivery_end, created_at
		FROM %s.presale_activities %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d
	`, schema, where, idx, idx+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, q, args...)
	if err != nil { return nil, 0, err }
	defer rows.Close()

	items := make([]PresaleActivity, 0)
	for rows.Next() {
		var a PresaleActivity
		rows.Scan(&a.ID, &a.ProductID, &a.ProductName, &a.ProductImage,
			&a.PresalePrice, &a.OriginalPrice, &a.Deposit, &a.Stock, &a.SoldCount, &a.LimitPerUser,
			&a.Status, &a.PresaleStart, &a.PresaleEnd, &a.DeliveryStart, &a.DeliveryEnd, &a.CreatedAt)
		items = append(items, a)
	}
	return items, total, nil
}

func (s *PresaleService) Create(ctx context.Context, schema string, req CreatePresaleRequest) (*PresaleActivity, error) {
	id := uuid.New().String()
	q := fmt.Sprintf(`
		INSERT INTO %s.presale_activities (id, product_id, product_name, product_image, presale_price, original_price,
		    deposit, stock, limit_per_user, status, presale_start, presale_end, delivery_start, delivery_end, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'draft',$10::timestamp,$11::timestamp,$12::timestamp,$13::timestamp,NOW(),NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, q, id,
		req.ProductID, req.ProductName, req.ProductImage, req.PresalePrice, req.OriginalPrice,
		req.Deposit, req.Stock, req.LimitPerUser,
		req.PresaleStart, req.PresaleEnd, req.DeliveryStart, req.DeliveryEnd,
	)
	if err != nil { return nil, err }
	return &PresaleActivity{ID: id, ProductName: req.ProductName}, nil
}

func (s *PresaleService) Update(ctx context.Context, schema, id string, req UpdatePresaleRequest) error {
	q := fmt.Sprintf(`
		UPDATE %s.presale_activities SET product_name=$1, product_image=$2, presale_price=$3, original_price=$4,
		    deposit=$5, stock=$6, limit_per_user=$7, status=$8,
		    presale_start=$9::timestamp, presale_end=$10::timestamp, delivery_start=$11::timestamp, delivery_end=$12::timestamp, updated_at=NOW()
		WHERE id=$13
	`, schema)
	_, err := s.db.Pool().Exec(ctx, q,
		req.ProductName, req.ProductImage, req.PresalePrice, req.OriginalPrice,
		req.Deposit, req.Stock, req.LimitPerUser, req.Status,
		req.PresaleStart, req.PresaleEnd, req.DeliveryStart, req.DeliveryEnd, id,
	)
	return err
}

func (s *PresaleService) Delete(ctx context.Context, schema, id string) error {
	_, err := s.db.Pool().Exec(ctx, fmt.Sprintf(`DELETE FROM %s.presale_activities WHERE id=$1`, schema), id)
	return err
}
