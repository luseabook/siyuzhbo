package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ============================================================
// 积分设置
// ============================================================

// PointsSettings 积分配置
type PointsSettings struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	RewardEnabled    bool      `json:"reward_enabled"`
	RewardRatio      float64   `json:"reward_ratio"`
	RewardTrigger    string    `json:"reward_trigger"`
	DeductEnabled    bool      `json:"deduct_enabled"`
	DeductRate       float64   `json:"deduct_rate"`
	DeductMinOrder   float64   `json:"deduct_min_order"`
	DeductMaxRatio   float64   `json:"deduct_max_ratio"`
	ConvertToBalance bool      `json:"convert_to_balance"`
	ConvertRate      float64   `json:"convert_rate"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// UpdatePointsSettingsRequest 更新积分配置
type UpdatePointsSettingsRequest struct {
	Name             string  `json:"name"`
	Description      string  `json:"description"`
	RewardEnabled    bool    `json:"reward_enabled"`
	RewardRatio      float64 `json:"reward_ratio"`
	RewardTrigger    string  `json:"reward_trigger"`
	DeductEnabled    bool    `json:"deduct_enabled"`
	DeductRate       float64 `json:"deduct_rate"`
	DeductMinOrder   float64 `json:"deduct_min_order"`
	DeductMaxRatio   float64 `json:"deduct_max_ratio"`
	ConvertToBalance bool    `json:"convert_to_balance"`
	ConvertRate      float64 `json:"convert_rate"`
}

// ============================================================
// 资产流水
// ============================================================

// AssetTransaction 资产变动记录
type AssetTransaction struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	AssetType    string    `json:"asset_type"`
	Amount       float64   `json:"amount"`
	BalanceAfter float64   `json:"balance_after"`
	Scene        string    `json:"scene"`
	Description  string    `json:"description"`
	AdminRemark  string    `json:"admin_remark"`
	ReferenceID  string    `json:"reference_id"`
	CreatedAt    time.Time `json:"created_at"`
	// 联查字段
	Nickname string `json:"nickname,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

// AssetTransactionListRequest 流水列表查询
type AssetTransactionListRequest struct {
	AssetType string `json:"asset_type" query:"asset_type"` // points/balance
	UserID    string `json:"user_id" query:"user_id"`
	Scene     string `json:"scene" query:"scene"`
	StartDate string `json:"start_date" query:"start_date"`
	EndDate   string `json:"end_date" query:"end_date"`
	Page      int    `json:"page" query:"page"`
	PageSize  int    `json:"page_size" query:"page_size"`
}

// AssetTransactionListResponse 流水列表响应
type AssetTransactionListResponse struct {
	Items []AssetTransaction `json:"items"`
	Total int                `json:"total"`
}

// AdminAdjustRequest 后台手动调整请求
type AdminAdjustRequest struct {
	UserID    string  `json:"user_id"`
	AssetType string  `json:"asset_type"` // points/balance
	Amount    float64 `json:"amount"`     // 正=增加，负=减少
	Remark    string  `json:"remark"`
}

// ============================================================
// Service
// ============================================================

// PointsService 积分与资产管理服务
type PointsService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewPointsService 创建积分服务
func NewPointsService(db *database.PostgresPool, log *logger.Logger) *PointsService {
	return &PointsService{db: db, log: log}
}

// GetSettings 获取积分配置
func (s *PointsService) GetSettings(ctx context.Context, schema string) (*PointsSettings, error) {
	query := fmt.Sprintf(`
		SELECT id, name, description, reward_enabled, reward_ratio, reward_trigger,
		       deduct_enabled, deduct_rate, deduct_min_order, deduct_max_ratio,
		       convert_to_balance, convert_rate, updated_at
		FROM %s.points_settings WHERE id = 'default'
	`, schema)

	var s2 PointsSettings
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&s2.ID, &s2.Name, &s2.Description, &s2.RewardEnabled, &s2.RewardRatio, &s2.RewardTrigger,
		&s2.DeductEnabled, &s2.DeductRate, &s2.DeductMinOrder, &s2.DeductMaxRatio,
		&s2.ConvertToBalance, &s2.ConvertRate, &s2.UpdatedAt,
	)
	if err != nil {
		return &PointsSettings{
			Name:          "积分",
			RewardTrigger: "confirmed",
		}, nil
	}
	return &s2, nil
}

// UpdateSettings 更新积分配置
func (s *PointsService) UpdateSettings(ctx context.Context, schema string, req UpdatePointsSettingsRequest) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.points_settings (id, name, description, reward_enabled, reward_ratio, reward_trigger,
		    deduct_enabled, deduct_rate, deduct_min_order, deduct_max_ratio, convert_to_balance, convert_rate, updated_at)
		VALUES ('default', $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
		ON CONFLICT (id) DO UPDATE SET
		    name=$1, description=$2, reward_enabled=$3, reward_ratio=$4, reward_trigger=$5,
		    deduct_enabled=$6, deduct_rate=$7, deduct_min_order=$8, deduct_max_ratio=$9,
		    convert_to_balance=$10, convert_rate=$11, updated_at=NOW()
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query,
		req.Name, req.Description, req.RewardEnabled, req.RewardRatio, req.RewardTrigger,
		req.DeductEnabled, req.DeductRate, req.DeductMinOrder, req.DeductMaxRatio,
		req.ConvertToBalance, req.ConvertRate,
	)
	if err != nil {
		return fmt.Errorf("failed to update points settings: %w", err)
	}
	return nil
}

// ListTransactions 查询资产流水
func (s *PointsService) ListTransactions(ctx context.Context, schema string, req AssetTransactionListRequest) (*AssetTransactionListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	where := "WHERE t.asset_type = $1"
	args := []interface{}{req.AssetType}
	idx := 2

	if req.UserID != "" {
		where += fmt.Sprintf(" AND t.user_id = $%d", idx)
		args = append(args, req.UserID)
		idx++
	}
	if req.Scene != "" {
		where += fmt.Sprintf(" AND t.scene = $%d", idx)
		args = append(args, req.Scene)
		idx++
	}
	if req.StartDate != "" {
		where += fmt.Sprintf(" AND t.created_at >= $%d", idx)
		args = append(args, req.StartDate)
		idx++
	}
	if req.EndDate != "" {
		where += fmt.Sprintf(" AND t.created_at <= $%d", idx)
		args = append(args, req.EndDate+" 23:59:59")
		idx++
	}

	// 计数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.asset_transactions t %s`, schema, where)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("failed to count transactions: %w", err)
	}

	// 列表
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf(`
		SELECT t.id, t.user_id, t.asset_type, t.amount, t.balance_after, t.scene, t.description,
		       COALESCE(t.admin_remark,''), COALESCE(t.reference_id,''), t.created_at,
		       COALESCE(m.nickname,''), COALESCE(m.avatar,''), COALESCE(m.phone,'')
		FROM %s.asset_transactions t
		LEFT JOIN %s.members m ON t.user_id = m.id
		%s ORDER BY t.created_at DESC LIMIT $%d OFFSET $%d
	`, schema, schema, where, idx, idx+1)
	args = append(args, req.PageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	defer rows.Close()

	items := make([]AssetTransaction, 0)
	for rows.Next() {
		var item AssetTransaction
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.AssetType, &item.Amount, &item.BalanceAfter,
			&item.Scene, &item.Description, &item.AdminRemark, &item.ReferenceID, &item.CreatedAt,
			&item.Nickname, &item.Avatar, &item.Phone,
		); err != nil {
			continue
		}
		items = append(items, item)
	}

	return &AssetTransactionListResponse{Items: items, Total: total}, nil
}

// AdminAdjust 后台手动调整积分/余额
func (s *PointsService) AdminAdjust(ctx context.Context, schema string, req AdminAdjustRequest) error {
	return s.db.Transaction(ctx, func(tx pgx.Tx) error {
		colName := "points"
		if req.AssetType == "balance" {
			colName = "balance"
		}

		updateQuery := fmt.Sprintf(`
			UPDATE %s.members SET %s = COALESCE(%s, 0) + $1 WHERE id = $2 RETURNING COALESCE(%s, 0) + $1
		`, schema, colName, colName, colName)
		var newBalance float64
		if err := tx.QueryRow(ctx, updateQuery, req.Amount, req.UserID).Scan(&newBalance); err != nil {
			return fmt.Errorf("failed to update member %s: %w", colName, err)
		}

		if req.AssetType == "points" && req.Amount > 0 {
			addTotalQuery := fmt.Sprintf(`UPDATE %s.members SET total_points = COALESCE(total_points,0) + $1 WHERE id = $2`, schema)
			if _, err := tx.Exec(ctx, addTotalQuery, req.Amount, req.UserID); err != nil {
				return fmt.Errorf("failed to update member total_points: %w", err)
			}
		}

		scene := "admin_adjust"
		desc := "后台手动调整"
		if req.Amount > 0 {
			desc += "(增加)"
		} else {
			desc += "(扣减)"
		}

		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.asset_transactions (id, user_id, asset_type, amount, balance_after, scene, description, admin_remark, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		`, schema)
		if _, err := tx.Exec(ctx, insertQuery,
			uuid.New().String(), req.UserID, req.AssetType, req.Amount, newBalance, scene, desc, req.Remark,
		); err != nil {
			return fmt.Errorf("failed to insert transaction: %w", err)
		}

		return nil
	})
}

// GetUserAssets 获取用户积分余额
func (s *PointsService) GetUserAssets(ctx context.Context, schema, userID string) (map[string]interface{}, error) {
	query := fmt.Sprintf(`
		SELECT COALESCE(points, 0), COALESCE(total_points, 0), COALESCE(balance, 0)
		FROM %s.members WHERE id = $1
	`, schema)
	var points, totalPoints, balance float64
	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(&points, &totalPoints, &balance)
	if err != nil {
		return nil, fmt.Errorf("failed to get user assets: %w", err)
	}
	return map[string]interface{}{
		"points":       points,
		"total_points": totalPoints,
		"balance":      balance,
	}, nil
}
