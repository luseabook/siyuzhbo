package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// SpreadRebindService 推广关系换绑服务
type SpreadRebindService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewSpreadRebindService creates a new spread rebind service
func NewSpreadRebindService(db *database.PostgresPool, log *logger.Logger) *SpreadRebindService {
	return &SpreadRebindService{db: db, log: log}
}

// RebindOperationType 换绑操作类型
type RebindOperationType string

const (
	RebindCustomer RebindOperationType = "rebind_customer"
	ClearCustomer  RebindOperationType = "clear_customer"
	RebindPromoter RebindOperationType = "rebind_promoter"
	ClearPromoter  RebindOperationType = "clear_promoter"
)

// RebindLog 换绑日志
type RebindLog struct {
	ID            string              `json:"id"`
	TenantID      string              `json:"tenant_id"`
	OperationType RebindOperationType `json:"operation_type"`
	OperatorID    string              `json:"operator_id"`
	OperatorName  string              `json:"operator_name"`
	TargetIDs     []string            `json:"target_ids"`
	OldValue      string              `json:"old_value"`
	NewValue      string              `json:"new_value"`
	AffectedCount int                 `json:"affected_count"`
	Remark        string              `json:"remark"`
	CreatedAt     time.Time           `json:"created_at"`
}

// SpreadCustomer 推广客户信息
type SpreadCustomer struct {
	ID           string     `json:"id"`
	Nickname     string     `json:"nickname"`
	Avatar       string     `json:"avatar"`
	Phone        string     `json:"phone"`
	SpreadUID    string     `json:"spread_uid"`
	SpreadName   string     `json:"spread_name"`
	SpreadTime   *time.Time `json:"spread_time"`
	TotalConsume float64    `json:"total_consume"`
	CreatedAt    time.Time  `json:"created_at"`
}

// RebindCustomer 单个客户换绑
func (s *SpreadRebindService) RebindCustomer(ctx context.Context, tenantID, customerID, newPromoterID, operatorID, operatorName, remark string) error {
	schema := database.GetSchemaName(tenantID)

	// 检查客户是否存在
	var oldSpreadUID string
	checkQuery := fmt.Sprintf(`SELECT COALESCE(spread_uid, '') FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, customerID).Scan(&oldSpreadUID)
	if err != nil {
		return fmt.Errorf("客户不存在")
	}

	// 检查新推广员是否存在且是有效推广员
	var isPromoter int
	promoterQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	err = s.db.Pool().QueryRow(ctx, promoterQuery, newPromoterID).Scan(&isPromoter)
	if err != nil || isPromoter != 1 {
		return fmt.Errorf("新推广员不存在或不是有效推广员")
	}

	// 检查循环绑定
	if s.CheckCircularBinding(ctx, tenantID, customerID, newPromoterID) {
		return fmt.Errorf("不能形成循环推广关系")
	}

	// 更新客户的推广关系
	now := time.Now()
	updateQuery := fmt.Sprintf(`
		UPDATE %s.members SET spread_uid = $1, spread_time = $2, updated_at = $3 WHERE id = $4
	`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, newPromoterID, now, now, customerID)
	if err != nil {
		return err
	}

	// 记录换绑日志
	s.logRebind(ctx, schema, RebindCustomer, operatorID, operatorName, []string{customerID}, oldSpreadUID, newPromoterID, 1, remark)

	s.log.Info("Customer rebound", "customer_id", customerID, "new_promoter_id", newPromoterID)
	return nil
}

// BatchRebindCustomers 批量客户换绑
func (s *SpreadRebindService) BatchRebindCustomers(ctx context.Context, tenantID string, customerIDs []string, newPromoterID, operatorID, operatorName, remark string) (int, error) {
	if len(customerIDs) == 0 {
		return 0, fmt.Errorf("请选择要换绑的客户")
	}

	schema := database.GetSchemaName(tenantID)

	// 检查新推广员是否存在且是有效推广员
	var isPromoter int
	promoterQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, promoterQuery, newPromoterID).Scan(&isPromoter)
	if err != nil || isPromoter != 1 {
		return 0, fmt.Errorf("新推广员不存在或不是有效推广员")
	}

	// 获取原推广员ID（取第一个客户的）
	var oldSpreadUID string
	oldQuery := fmt.Sprintf(`SELECT COALESCE(spread_uid, '') FROM %s.members WHERE id = $1`, schema)
	s.db.Pool().QueryRow(ctx, oldQuery, customerIDs[0]).Scan(&oldSpreadUID)

	// 批量更新
	now := time.Now()
	affectedCount := 0
	for _, customerID := range customerIDs {
		// 检查循环绑定
		if s.CheckCircularBinding(ctx, tenantID, customerID, newPromoterID) {
			continue
		}
		updateQuery := fmt.Sprintf(`
			UPDATE %s.members SET spread_uid = $1, spread_time = $2, updated_at = $3 WHERE id = $4
		`, schema)
		result, err := s.db.Pool().Exec(ctx, updateQuery, newPromoterID, now, now, customerID)
		if err == nil && result.RowsAffected() > 0 {
			affectedCount++
		}
	}

	// 记录换绑日志
	s.logRebind(ctx, schema, RebindCustomer, operatorID, operatorName, customerIDs, oldSpreadUID, newPromoterID, affectedCount, remark)

	s.log.Info("Batch customers rebound", "count", affectedCount, "new_promoter_id", newPromoterID)
	return affectedCount, nil
}

// ClearCustomerBinding 清除单个客户绑定
func (s *SpreadRebindService) ClearCustomerBinding(ctx context.Context, tenantID, customerID, operatorID, operatorName, remark string) error {
	schema := database.GetSchemaName(tenantID)

	// 获取原推广员ID
	var oldSpreadUID string
	oldQuery := fmt.Sprintf(`SELECT COALESCE(spread_uid, '') FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, oldQuery, customerID).Scan(&oldSpreadUID)
	if err != nil {
		return fmt.Errorf("客户不存在")
	}

	// 清除绑定
	now := time.Now()
	updateQuery := fmt.Sprintf(`
		UPDATE %s.members SET spread_uid = NULL, spread_time = NULL, updated_at = $1 WHERE id = $2
	`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, now, customerID)
	if err != nil {
		return err
	}

	// 记录日志
	s.logRebind(ctx, schema, ClearCustomer, operatorID, operatorName, []string{customerID}, oldSpreadUID, "", 1, remark)

	s.log.Info("Customer binding cleared", "customer_id", customerID)
	return nil
}

// BatchClearCustomerBindings 批量清除客户绑定
func (s *SpreadRebindService) BatchClearCustomerBindings(ctx context.Context, tenantID string, customerIDs []string, operatorID, operatorName, remark string) (int, error) {
	if len(customerIDs) == 0 {
		return 0, fmt.Errorf("请选择要清除绑定的客户")
	}

	schema := database.GetSchemaName(tenantID)

	// 获取原推广员ID（取第一个客户的）
	var oldSpreadUID string
	oldQuery := fmt.Sprintf(`SELECT COALESCE(spread_uid, '') FROM %s.members WHERE id = $1`, schema)
	s.db.Pool().QueryRow(ctx, oldQuery, customerIDs[0]).Scan(&oldSpreadUID)

	// 批量清除
	now := time.Now()
	affectedCount := 0
	for _, customerID := range customerIDs {
		updateQuery := fmt.Sprintf(`
			UPDATE %s.members SET spread_uid = NULL, spread_time = NULL, updated_at = $1 WHERE id = $2
		`, schema)
		result, err := s.db.Pool().Exec(ctx, updateQuery, now, customerID)
		if err == nil && result.RowsAffected() > 0 {
			affectedCount++
		}
	}

	// 记录日志
	s.logRebind(ctx, schema, ClearCustomer, operatorID, operatorName, customerIDs, oldSpreadUID, "", affectedCount, remark)

	s.log.Info("Batch customer bindings cleared", "count", affectedCount)
	return affectedCount, nil
}

// RebindPromoterParent 推广员换绑上级
func (s *SpreadRebindService) RebindPromoterParent(ctx context.Context, tenantID, promoterID, newParentID, operatorID, operatorName, remark string) error {
	schema := database.GetSchemaName(tenantID)

	// 检查推广员是否存在
	var oldParentID string
	var isPromoter int
	checkQuery := fmt.Sprintf(`SELECT COALESCE(parent_promoter_id::text, ''), COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, promoterID).Scan(&oldParentID, &isPromoter)
	if err != nil {
		return fmt.Errorf("推广员不存在")
	}
	if isPromoter != 1 {
		return fmt.Errorf("该用户不是推广员")
	}

	// 检查新上级是否存在且是有效推广员
	var newParentIsPromoter int
	parentQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	err = s.db.Pool().QueryRow(ctx, parentQuery, newParentID).Scan(&newParentIsPromoter)
	if err != nil || newParentIsPromoter != 1 {
		return fmt.Errorf("新上级不存在或不是有效推广员")
	}

	// 检查循环绑定
	if s.checkPromoterCircularBinding(ctx, tenantID, promoterID, newParentID) {
		return fmt.Errorf("不能形成循环上下级关系")
	}

	// 更新推广员的上级
	now := time.Now()
	updateQuery := fmt.Sprintf(`
		UPDATE %s.members SET parent_promoter_id = $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, newParentID, now, promoterID)
	if err != nil {
		return err
	}

	// 更新团队统计
	s.updateTeamStats(ctx, schema, oldParentID, newParentID)

	// 记录日志
	s.logRebind(ctx, schema, RebindPromoter, operatorID, operatorName, []string{promoterID}, oldParentID, newParentID, 1, remark)

	s.log.Info("Promoter parent rebound", "promoter_id", promoterID, "new_parent_id", newParentID)
	return nil
}

// ClearPromoterParent 清除推广员上级
func (s *SpreadRebindService) ClearPromoterParent(ctx context.Context, tenantID, promoterID, operatorID, operatorName, remark string) error {
	schema := database.GetSchemaName(tenantID)

	// 获取原上级ID
	var oldParentID string
	oldQuery := fmt.Sprintf(`SELECT COALESCE(parent_promoter_id::text, '') FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, oldQuery, promoterID).Scan(&oldParentID)
	if err != nil {
		return fmt.Errorf("推广员不存在")
	}

	// 清除上级
	now := time.Now()
	updateQuery := fmt.Sprintf(`
		UPDATE %s.members SET parent_promoter_id = NULL, updated_at = $1 WHERE id = $2
	`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, now, promoterID)
	if err != nil {
		return err
	}

	// 更新团队统计
	s.updateTeamStats(ctx, schema, oldParentID, "")

	// 记录日志
	s.logRebind(ctx, schema, ClearPromoter, operatorID, operatorName, []string{promoterID}, oldParentID, "", 1, remark)

	s.log.Info("Promoter parent cleared", "promoter_id", promoterID)
	return nil
}

// CheckCircularBinding 检查客户换绑是否形成循环
func (s *SpreadRebindService) CheckCircularBinding(ctx context.Context, tenantID, customerID, newPromoterID string) bool {
	schema := database.GetSchemaName(tenantID)
	current := newPromoterID
	visited := make(map[string]bool)
	visited[customerID] = true

	for i := 0; i < 10; i++ {
		if current == "" {
			return false
		}
		if visited[current] {
			return true
		}
		visited[current] = true

		var nextSpread string
		query := fmt.Sprintf(`SELECT COALESCE(spread_uid, '') FROM %s.members WHERE id = $1`, schema)
		err := s.db.Pool().QueryRow(ctx, query, current).Scan(&nextSpread)
		if err != nil {
			return false
		}
		current = nextSpread
	}
	return false
}

// checkPromoterCircularBinding 检查推广员上下级是否形成循环
func (s *SpreadRebindService) checkPromoterCircularBinding(ctx context.Context, tenantID, promoterID, newParentID string) bool {
	schema := database.GetSchemaName(tenantID)
	current := newParentID
	visited := make(map[string]bool)
	visited[promoterID] = true

	for i := 0; i < 10; i++ {
		if current == "" {
			return false
		}
		if visited[current] {
			return true
		}
		visited[current] = true

		var nextParent string
		query := fmt.Sprintf(`SELECT COALESCE(parent_promoter_id::text, '') FROM %s.members WHERE id = $1`, schema)
		err := s.db.Pool().QueryRow(ctx, query, current).Scan(&nextParent)
		if err != nil {
			return false
		}
		current = nextParent
	}
	return false
}

// updateTeamStats 更新团队统计
func (s *SpreadRebindService) updateTeamStats(ctx context.Context, schema, oldParentID, newParentID string) {
	now := time.Now()

	// 减少原上级的团队人数
	if oldParentID != "" {
		updateQuery := fmt.Sprintf(`
			UPDATE %s.members SET team_count = GREATEST(0, COALESCE(team_count, 0) - 1), updated_at = $1 WHERE id = $2
		`, schema)
		s.db.Pool().Exec(ctx, updateQuery, now, oldParentID)
	}

	// 增加新上级的团队人数
	if newParentID != "" {
		updateQuery := fmt.Sprintf(`
			UPDATE %s.members SET team_count = COALESCE(team_count, 0) + 1, updated_at = $1 WHERE id = $2
		`, schema)
		s.db.Pool().Exec(ctx, updateQuery, now, newParentID)
	}
}

// logRebind 记录换绑日志
func (s *SpreadRebindService) logRebind(ctx context.Context, schema string, opType RebindOperationType, operatorID, operatorName string, targetIDs []string, oldValue, newValue string, affectedCount int, remark string) {
	id := uuid.New().String()
	query := fmt.Sprintf(`
		INSERT INTO %s.spread_rebind_logs (id, operation_type, operator_id, operator_name, target_ids, old_value, new_value, affected_count, remark, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, schema)
	s.db.Pool().Exec(ctx, query, id, string(opType), operatorID, operatorName, targetIDs, oldValue, newValue, affectedCount, remark, time.Now())
}

// GetSpreadCustomerList 获取推广客户列表
func (s *SpreadRebindService) GetSpreadCustomerList(ctx context.Context, tenantID string, keyword, promoterID string, startTime, endTime *time.Time, page, pageSize int) ([]*SpreadCustomer, int64, error) {
	schema := database.GetSchemaName(tenantID)

	// 只查询有推广关系的用户（spread_uid 不为空）
	where := "WHERE m.spread_uid IS NOT NULL AND m.spread_uid != ''"
	args := []interface{}{}
	argIndex := 1

	if keyword != "" {
		where += fmt.Sprintf(" AND (m.nickname ILIKE $%d OR m.phone ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+keyword+"%")
		argIndex++
	}
	if promoterID != "" {
		where += fmt.Sprintf(" AND m.spread_uid = $%d", argIndex)
		args = append(args, promoterID)
		argIndex++
	}
	if startTime != nil {
		where += fmt.Sprintf(" AND m.spread_time >= $%d", argIndex)
		args = append(args, *startTime)
		argIndex++
	}
	if endTime != nil {
		where += fmt.Sprintf(" AND m.spread_time <= $%d", argIndex)
		args = append(args, *endTime)
		argIndex++
	}

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members m %s`, schema, where)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// 分页
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT m.id, COALESCE(m.nickname, ''), COALESCE(m.avatar, ''), COALESCE(m.phone, ''),
			COALESCE(m.spread_uid, ''), COALESCE(p.nickname, '') as spread_name, m.spread_time,
			COALESCE((SELECT SUM(COALESCE(NULLIF(paid_amount, 0), pay_amount, 0)) FROM %s.orders WHERE member_id = m.id AND status IN ('paid', 'completed', 'shipped')), 0) as total_consume,
			m.created_at
		FROM %s.members m
		LEFT JOIN %s.members p ON m.spread_uid = p.id
		%s
		ORDER BY m.spread_time DESC NULLS LAST
		LIMIT $%d OFFSET $%d
	`, schema, schema, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*SpreadCustomer
	for rows.Next() {
		var c SpreadCustomer
		if err := rows.Scan(&c.ID, &c.Nickname, &c.Avatar, &c.Phone, &c.SpreadUID, &c.SpreadName, &c.SpreadTime, &c.TotalConsume, &c.CreatedAt); err != nil {
			continue
		}
		list = append(list, &c)
	}

	return list, total, nil
}

// RebindLogExportRow 换绑日志导出行
type RebindLogExportRow struct {
	OperationTime   string `json:"operation_time"`
	OperatorName    string `json:"operator_name"`
	OperationType   string `json:"operation_type"`
	OldPromoter     string `json:"old_promoter"`
	NewPromoter     string `json:"new_promoter"`
	AffectedCount   int    `json:"affected_count"`
	AffectedUserIDs string `json:"affected_user_ids"`
	Remark          string `json:"remark"`
}

// GetRebindLogs 获取换绑日志列表
func (s *SpreadRebindService) GetRebindLogs(ctx context.Context, tenantID string, opType string, operatorID string, startTime, endTime *time.Time, page, pageSize int) ([]*RebindLog, int64, error) {
	schema := database.GetSchemaName(tenantID)

	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if opType != "" {
		where += fmt.Sprintf(" AND operation_type = $%d", argIndex)
		args = append(args, opType)
		argIndex++
	}
	if operatorID != "" {
		where += fmt.Sprintf(" AND operator_id = $%d", argIndex)
		args = append(args, operatorID)
		argIndex++
	}
	if startTime != nil {
		where += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, *startTime)
		argIndex++
	}
	if endTime != nil {
		where += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, *endTime)
		argIndex++
	}

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.spread_rebind_logs %s`, schema, where)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// 分页
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT id, operation_type, operator_id::text, COALESCE(operator_name, ''), 
			COALESCE(target_ids, '{}'), COALESCE(old_value, ''), COALESCE(new_value, ''), 
			affected_count, COALESCE(remark, ''), created_at
		FROM %s.spread_rebind_logs %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*RebindLog
	for rows.Next() {
		var l RebindLog
		var opTypeStr string
		var targetIDs []string
		if err := rows.Scan(&l.ID, &opTypeStr, &l.OperatorID, &l.OperatorName, &targetIDs, &l.OldValue, &l.NewValue, &l.AffectedCount, &l.Remark, &l.CreatedAt); err != nil {
			continue
		}
		l.TenantID = tenantID
		l.OperationType = RebindOperationType(opTypeStr)
		l.TargetIDs = targetIDs
		list = append(list, &l)
	}

	return list, total, nil
}

// ExportLogs 导出换绑日志
// Requirements 6.3: Export rebind logs to Excel
func (s *SpreadRebindService) ExportLogs(ctx context.Context, tenantID string, opType string, operatorID string, startTime, endTime *time.Time) ([]*RebindLogExportRow, error) {
	schema := database.GetSchemaName(tenantID)

	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if opType != "" {
		where += fmt.Sprintf(" AND operation_type = $%d", argIndex)
		args = append(args, opType)
		argIndex++
	}
	if operatorID != "" {
		where += fmt.Sprintf(" AND operator_id = $%d", argIndex)
		args = append(args, operatorID)
		argIndex++
	}
	if startTime != nil {
		where += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, *startTime)
		argIndex++
	}
	if endTime != nil {
		where += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, *endTime)
		argIndex++
	}

	query := fmt.Sprintf(`
		SELECT operation_type, COALESCE(operator_name, ''), 
			COALESCE(target_ids, '{}'), COALESCE(old_value, ''), COALESCE(new_value, ''), 
			affected_count, COALESCE(remark, ''), created_at
		FROM %s.spread_rebind_logs %s
		ORDER BY created_at DESC
	`, schema, where)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*RebindLogExportRow
	for rows.Next() {
		var opTypeStr string
		var targetIDs []string
		var oldValue, newValue, operatorName, remark string
		var affectedCount int
		var createdAt time.Time

		if err := rows.Scan(&opTypeStr, &operatorName, &targetIDs, &oldValue, &newValue, &affectedCount, &remark, &createdAt); err != nil {
			continue
		}

		// Convert operation type to Chinese
		opTypeCN := getOperationTypeCN(opTypeStr)

		// Join target IDs
		targetIDsStr := ""
		if len(targetIDs) > 0 {
			for i, id := range targetIDs {
				if i > 0 {
					targetIDsStr += ", "
				}
				targetIDsStr += id
			}
		}

		row := &RebindLogExportRow{
			OperationTime:   createdAt.Format("2006-01-02 15:04:05"),
			OperatorName:    operatorName,
			OperationType:   opTypeCN,
			OldPromoter:     oldValue,
			NewPromoter:     newValue,
			AffectedCount:   affectedCount,
			AffectedUserIDs: targetIDsStr,
			Remark:          remark,
		}
		list = append(list, row)
	}

	return list, nil
}

// getOperationTypeCN converts operation type to Chinese
func getOperationTypeCN(opType string) string {
	switch opType {
	case "rebind_customer":
		return "客户换绑"
	case "clear_customer":
		return "清除客户绑定"
	case "rebind_promoter":
		return "推广员换绑上级"
	case "clear_promoter":
		return "清除推广员上级"
	default:
		return opType
	}
}
