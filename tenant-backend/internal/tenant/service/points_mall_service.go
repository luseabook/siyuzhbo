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
// 积分商品
// ============================================================

// PointsGoods 积分商品
type PointsGoods struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Image        string    `json:"image"`
	PointsPrice  int       `json:"points_price"`
	CashPrice    float64   `json:"cash_price"`
	ExchangeType string    `json:"exchange_type"`
	Stock        int       `json:"stock"`
	SoldCount    int       `json:"sold_count"`
	LimitPerUser int       `json:"limit_per_user"`
	Status       string    `json:"status"`
	ProductID    string    `json:"product_id"`
	Sort         int       `json:"sort"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreatePointsGoodsRequest 创建积分商品
type CreatePointsGoodsRequest struct {
	Name         string  `json:"name"`
	Image        string  `json:"image"`
	PointsPrice  int     `json:"points_price"`
	CashPrice    float64 `json:"cash_price"`
	ExchangeType string  `json:"exchange_type"`
	Stock        int     `json:"stock"`
	LimitPerUser int     `json:"limit_per_user"`
	ProductID    string  `json:"product_id"`
	Sort         int     `json:"sort"`
}

// UpdatePointsGoodsRequest 更新积分商品
type UpdatePointsGoodsRequest struct {
	Name         string  `json:"name"`
	Image        string  `json:"image"`
	PointsPrice  int     `json:"points_price"`
	CashPrice    float64 `json:"cash_price"`
	ExchangeType string  `json:"exchange_type"`
	Stock        int     `json:"stock"`
	LimitPerUser int     `json:"limit_per_user"`
	ProductID    string  `json:"product_id"`
	Sort         int     `json:"sort"`
	Status       string  `json:"status"`
}

// PointsExchangeRecord 兑换记录
type PointsExchangeRecord struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	GoodsID    string    `json:"goods_id"`
	GoodsName  string    `json:"goods_name"`
	PointsCost int       `json:"points_cost"`
	CashCost   float64   `json:"cash_cost"`
	Status     string    `json:"status"`
	OrderID    string    `json:"order_id"`
	CreatedAt  time.Time `json:"created_at"`
	// 联查
	Nickname string `json:"nickname,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

// ============================================================
// Service
// ============================================================

// PointsMallService 积分商城服务
type PointsMallService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewPointsMallService 创建积分商城服务
func NewPointsMallService(db *database.PostgresPool, log *logger.Logger) *PointsMallService {
	return &PointsMallService{db: db, log: log}
}

// ListGoods 商品列表
func (s *PointsMallService) ListGoods(ctx context.Context, schema string, status string, page, pageSize int) ([]PointsGoods, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	where := "WHERE 1=1"
	args := []interface{}{}
	idx := 1
	if status != "" {
		where += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, status)
		idx++
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.points_goods %s`, schema, where)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count points goods: %w", err)
	}

	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT id, name, COALESCE(image,''), points_price, cash_price, exchange_type,
		       stock, sold_count, limit_per_user, status, COALESCE(product_id,''), sort, created_at
		FROM %s.points_goods %s ORDER BY sort, created_at DESC LIMIT $%d OFFSET $%d
	`, schema, where, idx, idx+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list points goods: %w", err)
	}
	defer rows.Close()

	items := make([]PointsGoods, 0)
	for rows.Next() {
		var g PointsGoods
		if err := rows.Scan(
			&g.ID, &g.Name, &g.Image, &g.PointsPrice, &g.CashPrice, &g.ExchangeType,
			&g.Stock, &g.SoldCount, &g.LimitPerUser, &g.Status, &g.ProductID, &g.Sort, &g.CreatedAt,
		); err != nil {
			continue
		}
		items = append(items, g)
	}
	return items, total, nil
}

// CreateGoods 创建积分商品
func (s *PointsMallService) CreateGoods(ctx context.Context, schema string, req CreatePointsGoodsRequest) (*PointsGoods, error) {
	id := uuid.New().String()
	query := fmt.Sprintf(`
		INSERT INTO %s.points_goods (id, name, image, points_price, cash_price, exchange_type, stock, limit_per_user, product_id, sort, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'draft', NOW(), NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id,
		req.Name, req.Image, req.PointsPrice, req.CashPrice, req.ExchangeType,
		req.Stock, req.LimitPerUser, req.ProductID, req.Sort,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create points goods: %w", err)
	}
	return &PointsGoods{ID: id, Name: req.Name, PointsPrice: req.PointsPrice}, nil
}

// UpdateGoods 更新积分商品
func (s *PointsMallService) UpdateGoods(ctx context.Context, schema, id string, req UpdatePointsGoodsRequest) error {
	query := fmt.Sprintf(`
		UPDATE %s.points_goods SET name=$1, image=$2, points_price=$3, cash_price=$4, exchange_type=$5,
		    stock=$6, limit_per_user=$7, product_id=$8, sort=$9, status=$10, updated_at=NOW()
		WHERE id=$11
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query,
		req.Name, req.Image, req.PointsPrice, req.CashPrice, req.ExchangeType,
		req.Stock, req.LimitPerUser, req.ProductID, req.Sort, req.Status, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update points goods: %w", err)
	}
	return nil
}

// DeleteGoods 删除积分商品
func (s *PointsMallService) DeleteGoods(ctx context.Context, schema, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s.points_goods WHERE id = $1`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete points goods: %w", err)
	}
	return nil
}

// ListExchangeRecords 兑换记录
func (s *PointsMallService) ListExchangeRecords(ctx context.Context, schema string, page, pageSize int) ([]PointsExchangeRecord, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.points_exchange_records`, schema)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT r.id, r.user_id, r.goods_id, r.goods_name, r.points_cost, r.cash_cost, r.status, COALESCE(r.order_id,''), r.created_at,
		       COALESCE(m.nickname,''), COALESCE(m.phone,'')
		FROM %s.points_exchange_records r
		LEFT JOIN %s.members m ON r.user_id = m.id
		ORDER BY r.created_at DESC LIMIT $1 OFFSET $2
	`, schema, schema)

	rows, err := s.db.Pool().Query(ctx, listQuery, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]PointsExchangeRecord, 0)
	for rows.Next() {
		var r PointsExchangeRecord
		if err := rows.Scan(
			&r.ID, &r.UserID, &r.GoodsID, &r.GoodsName, &r.PointsCost, &r.CashCost,
			&r.Status, &r.OrderID, &r.CreatedAt, &r.Nickname, &r.Phone,
		); err != nil {
			continue
		}
		items = append(items, r)
	}
	return items, total, nil
}
