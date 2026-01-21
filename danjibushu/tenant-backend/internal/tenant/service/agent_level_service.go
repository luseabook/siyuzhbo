package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// AgentLevelService 分销员等级服务
type AgentLevelService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewAgentLevelService creates a new agent level service
func NewAgentLevelService(db *database.PostgresPool, log *logger.Logger) *AgentLevelService {
	return &AgentLevelService{db: db, log: log}
}

// AgentLevel 分销员等级
type AgentLevel struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Grade           int             `json:"grade"`
	Icon            string          `json:"icon"`
	Image           string          `json:"image"`
	OneBrokerage    decimal.Decimal `json:"one_brokerage"`    // 一级佣金上浮比例
	TwoBrokerage    decimal.Decimal `json:"two_brokerage"`    // 二级佣金上浮比例
	UpgradeType     string          `json:"upgrade_type"`     // 升级方式: manual, auto
	UpgradeSales    decimal.Decimal `json:"upgrade_sales"`    // 升级所需销售额
	UpgradeOrders   int             `json:"upgrade_orders"`   // 升级所需订单数
	UpgradeSubCount int             `json:"upgrade_sub_count"` // 升级所需下级数
	Status          int             `json:"status"`
	TaskCount       int             `json:"task_count"` // 任务数量
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// AgentLevelTask 等级任务
type AgentLevelTask struct {
	ID          string          `json:"id"`
	LevelID     string          `json:"level_id"`
	Name        string          `json:"name"`
	Type        string          `json:"type"`        // spread_count, order_count, order_amount, brokerage_amount
	Number      decimal.Decimal `json:"number"`
	Description string          `json:"description"`
	Status      int             `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
}

// GetLevelList 获取等级列表
func (s *AgentLevelService) GetLevelList(ctx context.Context, tenantID string) ([]*AgentLevel, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT l.id, l.name, l.grade, COALESCE(l.icon, ''), COALESCE(l.image, ''),
			l.one_brokerage, l.two_brokerage, 
			COALESCE(l.upgrade_type, 'manual'), COALESCE(l.upgrade_sales, 0), 
			COALESCE(l.upgrade_orders, 0), COALESCE(l.upgrade_sub_count, 0),
			l.status, l.created_at, l.updated_at,
			(SELECT COUNT(*) FROM %s.agent_level_tasks t WHERE t.level_id = l.id AND t.is_del = 0) as task_count
		FROM %s.agent_levels l
		WHERE l.is_del = 0
		ORDER BY l.grade ASC
	`, schema, schema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return []*AgentLevel{}, nil
	}
	defer rows.Close()

	var list []*AgentLevel
	for rows.Next() {
		var l AgentLevel
		if err := rows.Scan(&l.ID, &l.Name, &l.Grade, &l.Icon, &l.Image,
			&l.OneBrokerage, &l.TwoBrokerage,
			&l.UpgradeType, &l.UpgradeSales, &l.UpgradeOrders, &l.UpgradeSubCount,
			&l.Status, &l.CreatedAt, &l.UpdatedAt, &l.TaskCount); err != nil {
			continue
		}
		list = append(list, &l)
	}

	return list, nil
}

// GetLevelByID 获取等级详情
func (s *AgentLevelService) GetLevelByID(ctx context.Context, tenantID, id string) (*AgentLevel, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, name, grade, COALESCE(icon, ''), COALESCE(image, ''),
			one_brokerage, two_brokerage, 
			COALESCE(upgrade_type, 'manual'), COALESCE(upgrade_sales, 0), 
			COALESCE(upgrade_orders, 0), COALESCE(upgrade_sub_count, 0),
			status, created_at, updated_at
		FROM %s.agent_levels WHERE id = $1 AND is_del = 0
	`, schema)

	var l AgentLevel
	err := s.db.Pool().QueryRow(ctx, query, id).Scan(
		&l.ID, &l.Name, &l.Grade, &l.Icon, &l.Image,
		&l.OneBrokerage, &l.TwoBrokerage,
		&l.UpgradeType, &l.UpgradeSales, &l.UpgradeOrders, &l.UpgradeSubCount,
		&l.Status, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &l, nil
}

// CreateLevel 创建等级
func (s *AgentLevelService) CreateLevel(ctx context.Context, tenantID string, level *AgentLevel) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	if level.ID == "" {
		level.ID = uuid.New().String()
	}
	if level.UpgradeType == "" {
		level.UpgradeType = "manual"
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.agent_levels (id, name, grade, icon, image, one_brokerage, two_brokerage, 
			upgrade_type, upgrade_sales, upgrade_orders, upgrade_sub_count, status, is_del, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 0, $13, $14)
	`, schema)

	_, err := s.db.Pool().Exec(ctx, query,
		level.ID, level.Name, level.Grade, level.Icon, level.Image,
		level.OneBrokerage, level.TwoBrokerage,
		level.UpgradeType, level.UpgradeSales, level.UpgradeOrders, level.UpgradeSubCount,
		level.Status, now, now,
	)
	return err
}

// UpdateLevel 更新等级
func (s *AgentLevelService) UpdateLevel(ctx context.Context, tenantID string, level *AgentLevel) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.agent_levels SET name = $1, grade = $2, icon = $3, image = $4,
			one_brokerage = $5, two_brokerage = $6, 
			upgrade_type = $7, upgrade_sales = $8, upgrade_orders = $9, upgrade_sub_count = $10,
			status = $11, updated_at = $12
		WHERE id = $13 AND is_del = 0
	`, schema)

	_, err := s.db.Pool().Exec(ctx, query,
		level.Name, level.Grade, level.Icon, level.Image,
		level.OneBrokerage, level.TwoBrokerage,
		level.UpgradeType, level.UpgradeSales, level.UpgradeOrders, level.UpgradeSubCount,
		level.Status, now, level.ID,
	)
	return err
}

// DeleteLevel 删除等级
func (s *AgentLevelService) DeleteLevel(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`UPDATE %s.agent_levels SET is_del = 1, updated_at = $1 WHERE id = $2`, schema)
	_, err := s.db.Pool().Exec(ctx, query, now, id)
	return err
}

// GetLevelTasks 获取等级任务列表
func (s *AgentLevelService) GetLevelTasks(ctx context.Context, tenantID, levelID string) ([]*AgentLevelTask, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, level_id, name, type, number, COALESCE(description, ''), status, created_at
		FROM %s.agent_level_tasks
		WHERE level_id = $1 AND is_del = 0
		ORDER BY created_at ASC
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query, levelID)
	if err != nil {
		return []*AgentLevelTask{}, nil
	}
	defer rows.Close()

	var list []*AgentLevelTask
	for rows.Next() {
		var t AgentLevelTask
		if err := rows.Scan(&t.ID, &t.LevelID, &t.Name, &t.Type, &t.Number, &t.Description, &t.Status, &t.CreatedAt); err != nil {
			continue
		}
		list = append(list, &t)
	}

	return list, nil
}

// CreateLevelTask 创建等级任务
func (s *AgentLevelService) CreateLevelTask(ctx context.Context, tenantID string, task *AgentLevelTask) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.agent_level_tasks (id, level_id, name, type, number, description, status, is_del, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 0, $8, $9)
	`, schema)

	_, err := s.db.Pool().Exec(ctx, query,
		task.ID, task.LevelID, task.Name, task.Type, task.Number, task.Description, task.Status, now, now,
	)
	return err
}

// DeleteLevelTask 删除等级任务
func (s *AgentLevelService) DeleteLevelTask(ctx context.Context, tenantID, taskID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`UPDATE %s.agent_level_tasks SET is_del = 1, updated_at = $1 WHERE id = $2`, schema)
	_, err := s.db.Pool().Exec(ctx, query, now, taskID)
	return err
}

// CheckAndUpgradeLevel 检查并升级用户等级
func (s *AgentLevelService) CheckAndUpgradeLevel(ctx context.Context, tenantID, uid string) error {
	schema := database.GetSchemaName(tenantID)

	// 获取用户当前等级
	var currentLevelID string
	var currentGrade int
	userQuery := fmt.Sprintf(`SELECT COALESCE(agent_level, ''), 0 FROM %s.members WHERE id = $1`, schema)
	s.db.Pool().QueryRow(ctx, userQuery, uid).Scan(&currentLevelID, &currentGrade)

	if currentLevelID != "" {
		gradeQuery := fmt.Sprintf(`SELECT grade FROM %s.agent_levels WHERE id = $1`, schema)
		s.db.Pool().QueryRow(ctx, gradeQuery, currentLevelID).Scan(&currentGrade)
	}

	// 获取所有等级（按grade升序）
	levels, _ := s.GetLevelList(ctx, tenantID)

	// 获取用户统计数据
	stats := s.getUserStats(ctx, schema, uid)

	// 检查每个等级的任务完成情况
	for _, level := range levels {
		if level.Grade <= currentGrade || level.Status != 1 {
			continue
		}

		// 获取该等级的任务
		tasks, _ := s.GetLevelTasks(ctx, tenantID, level.ID)
		if len(tasks) == 0 {
			continue
		}

		// 检查所有任务是否完成
		allCompleted := true
		for _, task := range tasks {
			if task.Status != 1 {
				continue
			}
			if !s.checkTaskCompleted(stats, task) {
				allCompleted = false
				break
			}
		}

		// 如果所有任务完成，升级到该等级
		if allCompleted {
			updateQuery := fmt.Sprintf(`UPDATE %s.members SET agent_level = $1, updated_at = $2 WHERE id = $3`, schema)
			s.db.Pool().Exec(ctx, updateQuery, level.ID, time.Now(), uid)
			s.log.Info("User level upgraded", "uid", uid, "level", level.Name)
		} else {
			break // 如果当前等级任务未完成，不检查更高等级
		}
	}

	return nil
}

type userStats struct {
	SpreadCount     int
	OrderCount      int
	OrderAmount     decimal.Decimal
	BrokerageAmount decimal.Decimal
}

func (s *AgentLevelService) getUserStats(ctx context.Context, schema, uid string) *userStats {
	stats := &userStats{}

	// 推广人数
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE spread_uid = $1`, schema), uid).Scan(&stats.SpreadCount)

	// 推广订单数和金额
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`
		SELECT COUNT(*), COALESCE(SUM(pay_price), 0) FROM %s.orders 
		WHERE (spread_uid = $1 OR spread_two_uid = $1) AND paid = 1
	`, schema), uid).Scan(&stats.OrderCount, &stats.OrderAmount)

	// 累计佣金
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`
		SELECT COALESCE(SUM(number), 0) FROM %s.user_brokerages WHERE uid = $1 AND pm = 1 AND status = 1
	`, schema), uid).Scan(&stats.BrokerageAmount)

	return stats
}

func (s *AgentLevelService) checkTaskCompleted(stats *userStats, task *AgentLevelTask) bool {
	switch task.Type {
	case "spread_count":
		return decimal.NewFromInt(int64(stats.SpreadCount)).GreaterThanOrEqual(task.Number)
	case "order_count":
		return decimal.NewFromInt(int64(stats.OrderCount)).GreaterThanOrEqual(task.Number)
	case "order_amount":
		return stats.OrderAmount.GreaterThanOrEqual(task.Number)
	case "brokerage_amount":
		return stats.BrokerageAmount.GreaterThanOrEqual(task.Number)
	default:
		return false
	}
}

// GiveLevel 赠送等级
func (s *AgentLevelService) GiveLevel(ctx context.Context, tenantID, uid, levelID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`UPDATE %s.members SET agent_level = $1, updated_at = $2 WHERE id = $3`, schema)
	_, err := s.db.Pool().Exec(ctx, query, levelID, now, uid)
	return err
}
