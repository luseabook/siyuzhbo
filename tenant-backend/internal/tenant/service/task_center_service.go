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
// 任务中心
// ============================================================

// TaskConfig 任务配置
type TaskConfig struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Type         string    `json:"type"`
	Description  string    `json:"description"`
	RewardType   string    `json:"reward_type"`
	RewardAmount int       `json:"reward_amount"`
	DailyLimit   int       `json:"daily_limit"`
	IsEnabled    bool      `json:"is_enabled"`
	Sort         int       `json:"sort"`
	Config       string    `json:"config"` // JSONB
	UpdatedAt    time.Time `json:"updated_at"`
}

// CreateTaskConfigRequest 创建任务配置
type CreateTaskConfigRequest struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Description  string `json:"description"`
	RewardType   string `json:"reward_type"`
	RewardAmount int    `json:"reward_amount"`
	DailyLimit   int    `json:"daily_limit"`
	IsEnabled    bool   `json:"is_enabled"`
	Sort         int    `json:"sort"`
	Config       string `json:"config"`
}

// UpdateTaskConfigRequest 更新任务配置
type UpdateTaskConfigRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	RewardType   string `json:"reward_type"`
	RewardAmount int    `json:"reward_amount"`
	DailyLimit   int    `json:"daily_limit"`
	IsEnabled    bool   `json:"is_enabled"`
	Sort         int    `json:"sort"`
	Config       string `json:"config"`
}

// TaskRecord 任务完成记录
type TaskRecord struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	TaskID       string    `json:"task_id"`
	TaskType     string    `json:"task_type"`
	RewardAmount int       `json:"reward_amount"`
	CompletedAt  time.Time `json:"completed_at"`
	Nickname     string    `json:"nickname,omitempty"`
}

// ============================================================
// Service
// ============================================================

// TaskCenterService 任务中心服务
type TaskCenterService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewTaskCenterService 创建任务中心服务
func NewTaskCenterService(db *database.PostgresPool, log *logger.Logger) *TaskCenterService {
	return &TaskCenterService{db: db, log: log}
}

// ListConfigs 获取所有任务配置
func (s *TaskCenterService) ListConfigs(ctx context.Context, schema string) ([]TaskConfig, error) {
	query := fmt.Sprintf(`
		SELECT id, name, type, COALESCE(description,''), reward_type, reward_amount, daily_limit,
		       is_enabled, sort, COALESCE(config::text, '{}'), updated_at
		FROM %s.task_configs ORDER BY sort, created_at
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list task configs: %w", err)
	}
	defer rows.Close()

	items := make([]TaskConfig, 0)
	for rows.Next() {
		var tc TaskConfig
		if err := rows.Scan(
			&tc.ID, &tc.Name, &tc.Type, &tc.Description, &tc.RewardType, &tc.RewardAmount,
			&tc.DailyLimit, &tc.IsEnabled, &tc.Sort, &tc.Config, &tc.UpdatedAt,
		); err != nil {
			continue
		}
		items = append(items, tc)
	}
	return items, nil
}

// CreateConfig 创建任务配置
func (s *TaskCenterService) CreateConfig(ctx context.Context, schema string, req CreateTaskConfigRequest) (*TaskConfig, error) {
	id := uuid.New().String()
	if req.Config == "" {
		req.Config = "{}"
	}
	query := fmt.Sprintf(`
		INSERT INTO %s.task_configs (id, name, type, description, reward_type, reward_amount, daily_limit, is_enabled, sort, config, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb, NOW(), NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id,
		req.Name, req.Type, req.Description, req.RewardType, req.RewardAmount,
		req.DailyLimit, req.IsEnabled, req.Sort, req.Config,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create task config: %w", err)
	}
	return &TaskConfig{ID: id, Name: req.Name, Type: req.Type}, nil
}

// UpdateConfig 更新任务配置
func (s *TaskCenterService) UpdateConfig(ctx context.Context, schema, id string, req UpdateTaskConfigRequest) error {
	if req.Config == "" {
		req.Config = "{}"
	}
	query := fmt.Sprintf(`
		UPDATE %s.task_configs SET name=$1, description=$2, reward_type=$3, reward_amount=$4,
		    daily_limit=$5, is_enabled=$6, sort=$7, config=$8::jsonb, updated_at=NOW()
		WHERE id=$9
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query,
		req.Name, req.Description, req.RewardType, req.RewardAmount,
		req.DailyLimit, req.IsEnabled, req.Sort, req.Config, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update task config: %w", err)
	}
	return nil
}

// DeleteConfig 删除任务配置
func (s *TaskCenterService) DeleteConfig(ctx context.Context, schema, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s.task_configs WHERE id = $1`, schema)
	_, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task config: %w", err)
	}
	return nil
}

// ListRecords 任务完成记录
func (s *TaskCenterService) ListRecords(ctx context.Context, schema string, taskType string, page, pageSize int) ([]TaskRecord, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	where := "WHERE 1=1"
	args := []interface{}{}
	idx := 1
	if taskType != "" {
		where += fmt.Sprintf(" AND r.task_type = $%d", idx)
		args = append(args, taskType)
		idx++
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.task_records r %s`, schema, where)
	var total int
	if err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	listQuery := fmt.Sprintf(`
		SELECT r.id, r.user_id, r.task_id, r.task_type, r.reward_amount, r.completed_at,
		       COALESCE(m.nickname,'')
		FROM %s.task_records r
		LEFT JOIN %s.members m ON r.user_id = m.id
		%s ORDER BY r.completed_at DESC LIMIT $%d OFFSET $%d
	`, schema, schema, where, idx, idx+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]TaskRecord, 0)
	for rows.Next() {
		var tr TaskRecord
		if err := rows.Scan(
			&tr.ID, &tr.UserID, &tr.TaskID, &tr.TaskType, &tr.RewardAmount, &tr.CompletedAt,
			&tr.Nickname,
		); err != nil {
			continue
		}
		items = append(items, tr)
	}
	return items, total, nil
}
