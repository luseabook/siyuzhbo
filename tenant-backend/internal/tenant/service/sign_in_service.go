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
// 签到配置
// ============================================================

// SignInConfig 签到配置
type SignInConfig struct {
	ID              string `json:"id"`
	IsEnabled       bool   `json:"is_enabled"`
	RewardType      string `json:"reward_type"`
	DailyReward     int    `json:"daily_reward"`
	ContinuousBonus string `json:"continuous_bonus"` // JSON
	AutoResetDays   int    `json:"auto_reset_days"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// UpdateSignInConfigRequest 更新签到配置
type UpdateSignInConfigRequest struct {
	IsEnabled       bool   `json:"is_enabled"`
	RewardType      string `json:"reward_type"`
	DailyReward     int    `json:"daily_reward"`
	ContinuousBonus string `json:"continuous_bonus"`
	AutoResetDays   int    `json:"auto_reset_days"`
}

// SignInRecord 签到记录
type SignInRecord struct {
	ID             string `json:"id"`
	UserID         string `json:"user_id"`
	SignDate       string `json:"sign_date"`
	ContinuousDays int    `json:"continuous_days"`
	RewardAmount   int    `json:"reward_amount"`
	RewardType     string `json:"reward_type"`
	CreatedAt      time.Time `json:"created_at"`
	// 联查
	Nickname string `json:"nickname,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

// ============================================================
// Service
// ============================================================

// SignInService 签到服务
type SignInService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewSignInService 创建签到服务
func NewSignInService(db *database.PostgresPool, log *logger.Logger) *SignInService {
	return &SignInService{db: db, log: log}
}

// GetConfig 获取签到配置
func (s *SignInService) GetConfig(ctx context.Context, schema string) (*SignInConfig, error) {
	query := fmt.Sprintf(`
		SELECT id, is_enabled, reward_type, daily_reward, 
		       COALESCE(continuous_bonus::text, '[]'), auto_reset_days, updated_at
		FROM %s.sign_in_config WHERE id = 'default'
	`, schema)

	var cfg SignInConfig
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&cfg.ID, &cfg.IsEnabled, &cfg.RewardType, &cfg.DailyReward,
		&cfg.ContinuousBonus, &cfg.AutoResetDays, &cfg.UpdatedAt,
	)
	if err != nil {
		return &SignInConfig{
			RewardType:      "points",
			DailyReward:     1,
			ContinuousBonus: "[]",
		}, nil
	}
	return &cfg, nil
}

// UpdateConfig 更新签到配置
func (s *SignInService) UpdateConfig(ctx context.Context, schema string, req UpdateSignInConfigRequest) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.sign_in_config (id, is_enabled, reward_type, daily_reward, continuous_bonus, auto_reset_days, updated_at)
		VALUES ('default', $1, $2, $3, $4::jsonb, $5, NOW())
		ON CONFLICT (id) DO UPDATE SET
		    is_enabled=$1, reward_type=$2, daily_reward=$3, continuous_bonus=$4::jsonb, auto_reset_days=$5, updated_at=NOW()
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query,
		req.IsEnabled, req.RewardType, req.DailyReward, req.ContinuousBonus, req.AutoResetDays,
	)
	if err != nil {
		return fmt.Errorf("failed to update sign-in config: %w", err)
	}
	return nil
}

// ListRecords 签到记录列表
func (s *SignInService) ListRecords(ctx context.Context, schema string, page, pageSize int, dateStr string) ([]SignInRecord, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	where := "WHERE 1=1"
	args := []interface{}{}
	idx := 1
	if dateStr != "" {
		where += fmt.Sprintf(" AND r.sign_date = $%d", idx)
		args = append(args, dateStr)
		idx++
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.sign_in_records r %s`, schema, where)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count sign-in records: %w", err)
	}

	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT r.id, r.user_id, r.sign_date::text, r.continuous_days, r.reward_amount, r.reward_type, r.created_at,
		       COALESCE(m.nickname,''), COALESCE(m.phone,'')
		FROM %s.sign_in_records r
		LEFT JOIN %s.members m ON r.user_id = m.id
		%s ORDER BY r.created_at DESC LIMIT $%d OFFSET $%d
	`, schema, schema, where, idx, idx+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list sign-in records: %w", err)
	}
	defer rows.Close()

	items := make([]SignInRecord, 0)
	for rows.Next() {
		var item SignInRecord
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.SignDate, &item.ContinuousDays,
			&item.RewardAmount, &item.RewardType, &item.CreatedAt,
			&item.Nickname, &item.Phone,
		); err != nil {
			continue
		}
		items = append(items, item)
	}

	return items, total, nil
}

// UserSignIn 用户签到（C端调用）
func (s *SignInService) UserSignIn(ctx context.Context, schema, userID string) (map[string]interface{}, error) {
	today := time.Now().Format("2006-01-02")

	// 检查是否已签到
	checkQuery := fmt.Sprintf(`SELECT id FROM %s.sign_in_records WHERE user_id = $1 AND sign_date = $2`, schema)
	var existID string
	err := s.db.Pool().QueryRow(ctx, checkQuery, userID, today).Scan(&existID)
	if err == nil {
		return nil, fmt.Errorf("今日已签到")
	}

	// 获取连续签到天数
	yesterdayQuery := fmt.Sprintf(`
		SELECT continuous_days FROM %s.sign_in_records WHERE user_id = $1 AND sign_date = $2
	`, schema)
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	var prevDays int
	s.db.Pool().QueryRow(ctx, yesterdayQuery, userID, yesterday).Scan(&prevDays)
	continuousDays := prevDays + 1

	// 获取奖励配置
	cfg, _ := s.GetConfig(ctx, schema)
	rewardAmount := cfg.DailyReward

	// 插入签到记录
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.sign_in_records (id, user_id, sign_date, continuous_days, reward_amount, reward_type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, schema)
	_, err = s.db.Pool().Exec(ctx, insertQuery,
		uuid.New().String(), userID, today, continuousDays, rewardAmount, cfg.RewardType,
	)
	if err != nil {
		return nil, fmt.Errorf("签到失败: %w", err)
	}

	// 发放积分
	if cfg.RewardType == "points" && rewardAmount > 0 {
		addQuery := fmt.Sprintf(`UPDATE %s.members SET points = COALESCE(points, 0) + $1, total_points = COALESCE(total_points, 0) + $1 WHERE id = $2`, schema)
		s.db.Pool().Exec(ctx, addQuery, rewardAmount, userID)

		// 记流水
		txQuery := fmt.Sprintf(`
			INSERT INTO %s.asset_transactions (id, user_id, asset_type, amount, balance_after, scene, description, created_at)
			VALUES ($1, $2, 'points', $3, 0, 'sign_in', '签到奖励', NOW())
		`, schema)
		s.db.Pool().Exec(ctx, txQuery, uuid.New().String(), userID, rewardAmount)
	}

	return map[string]interface{}{
		"continuous_days": continuousDays,
		"reward_amount":   rewardAmount,
		"reward_type":     cfg.RewardType,
	}, nil
}
