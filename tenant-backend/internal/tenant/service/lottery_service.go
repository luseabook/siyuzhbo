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
// 转盘抽奖
// ============================================================

type LotteryActivity struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	CostType   string     `json:"cost_type"`
	CostAmount int        `json:"cost_amount"`
	DailyLimit int        `json:"daily_limit"`
	Prizes     string     `json:"prizes"` // JSON
	Status     string     `json:"status"`
	StartTime  *time.Time `json:"start_time"`
	EndTime    *time.Time `json:"end_time"`
	CreatedAt  time.Time  `json:"created_at"`
}

type CreateLotteryRequest struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	CostType   string `json:"cost_type"`
	CostAmount int    `json:"cost_amount"`
	DailyLimit int    `json:"daily_limit"`
	Prizes     string `json:"prizes"`
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
}

type UpdateLotteryRequest struct {
	Name       string `json:"name"`
	CostType   string `json:"cost_type"`
	CostAmount int    `json:"cost_amount"`
	DailyLimit int    `json:"daily_limit"`
	Prizes     string `json:"prizes"`
	Status     string `json:"status"`
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
}

type LotteryService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewLotteryService(db *database.PostgresPool, log *logger.Logger) *LotteryService {
	return &LotteryService{db: db, log: log}
}

func (s *LotteryService) List(ctx context.Context, schema string, page, pageSize int) ([]LotteryActivity, int, error) {
	if page <= 0 { page = 1 }
	if pageSize <= 0 { pageSize = 20 }

	var total int
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.lottery_activities`, schema)).Scan(&total)

	offset := (page - 1) * pageSize
	q := fmt.Sprintf(`
		SELECT id, name, type, cost_type, cost_amount, daily_limit, COALESCE(prizes::text,'[]'),
		       status, start_time, end_time, created_at
		FROM %s.lottery_activities ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, schema)

	rows, err := s.db.Pool().Query(ctx, q, pageSize, offset)
	if err != nil { return nil, 0, err }
	defer rows.Close()

	items := make([]LotteryActivity, 0)
	for rows.Next() {
		var a LotteryActivity
		rows.Scan(&a.ID, &a.Name, &a.Type, &a.CostType, &a.CostAmount, &a.DailyLimit, &a.Prizes,
			&a.Status, &a.StartTime, &a.EndTime, &a.CreatedAt)
		items = append(items, a)
	}
	return items, total, nil
}

func (s *LotteryService) Create(ctx context.Context, schema string, req CreateLotteryRequest) (*LotteryActivity, error) {
	id := uuid.New().String()
	if req.Prizes == "" { req.Prizes = "[]" }
	if req.Type == "" { req.Type = "wheel" }
	q := fmt.Sprintf(`
		INSERT INTO %s.lottery_activities (id, name, type, cost_type, cost_amount, daily_limit, prizes, status, start_time, end_time, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,'draft',$8::timestamp,$9::timestamp,NOW(),NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, q, id, req.Name, req.Type, req.CostType, req.CostAmount, req.DailyLimit, req.Prizes, req.StartTime, req.EndTime)
	if err != nil { return nil, err }
	return &LotteryActivity{ID: id, Name: req.Name}, nil
}

func (s *LotteryService) Update(ctx context.Context, schema, id string, req UpdateLotteryRequest) error {
	if req.Prizes == "" { req.Prizes = "[]" }
	q := fmt.Sprintf(`
		UPDATE %s.lottery_activities SET name=$1, cost_type=$2, cost_amount=$3, daily_limit=$4,
		    prizes=$5::jsonb, status=$6, start_time=$7::timestamp, end_time=$8::timestamp, updated_at=NOW()
		WHERE id=$9
	`, schema)
	_, err := s.db.Pool().Exec(ctx, q, req.Name, req.CostType, req.CostAmount, req.DailyLimit, req.Prizes, req.Status, req.StartTime, req.EndTime, id)
	return err
}

func (s *LotteryService) Delete(ctx context.Context, schema, id string) error {
	_, err := s.db.Pool().Exec(ctx, fmt.Sprintf(`DELETE FROM %s.lottery_activities WHERE id=$1`, schema), id)
	return err
}
