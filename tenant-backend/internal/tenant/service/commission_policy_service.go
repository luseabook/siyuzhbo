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

// CommissionPolicyService 分佣政策服务
type CommissionPolicyService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewCommissionPolicyService creates a new commission policy service
func NewCommissionPolicyService(db *database.PostgresPool, log *logger.Logger) *CommissionPolicyService {
	return &CommissionPolicyService{db: db, log: log}
}

// CommissionPolicy 分佣政策
type CommissionPolicy struct {
	ID           string          `json:"id"`
	TenantID     string          `json:"tenant_id"`
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	Level1Rate   decimal.Decimal `json:"level1_rate"`   // 一级佣金比例(%)
	Level2Rate   decimal.Decimal `json:"level2_rate"`   // 二级佣金比例(%)
	TeamRate     decimal.Decimal `json:"team_rate"`     // 团队佣金比例(%)
	DirectorRate decimal.Decimal `json:"director_rate"` // 总监佣金比例(%)
	IsDefault    bool            `json:"is_default"`
	Status       int             `json:"status"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	// 关联统计
	PromoterCount int `json:"promoter_count"`
}

// CreatePolicyRequest 创建政策请求
type CreatePolicyRequest struct {
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	Level1Rate   decimal.Decimal `json:"level1_rate"`
	Level2Rate   decimal.Decimal `json:"level2_rate"`
	TeamRate     decimal.Decimal `json:"team_rate"`
	DirectorRate decimal.Decimal `json:"director_rate"`
	IsDefault    bool            `json:"is_default"`
}

// UpdatePolicyRequest 更新政策请求
type UpdatePolicyRequest struct {
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	Level1Rate   decimal.Decimal `json:"level1_rate"`
	Level2Rate   decimal.Decimal `json:"level2_rate"`
	TeamRate     decimal.Decimal `json:"team_rate"`
	DirectorRate decimal.Decimal `json:"director_rate"`
	IsDefault    bool            `json:"is_default"`
	Status       int             `json:"status"`
}

// CreatePolicy 创建分佣政策
func (s *CommissionPolicyService) CreatePolicy(ctx context.Context, tenantID string, req *CreatePolicyRequest) (*CommissionPolicy, error) {
	schema := database.GetSchemaName(tenantID)

	// 检查名称是否重复
	var count int
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.commission_policies WHERE name = $1`, schema)
	s.db.Pool().QueryRow(ctx, checkQuery, req.Name).Scan(&count)
	if count > 0 {
		return nil, fmt.Errorf("政策名称已存在")
	}

	// 如果设为默认，先取消其他默认
	if req.IsDefault {
		updateQuery := fmt.Sprintf(`UPDATE %s.commission_policies SET is_default = false, updated_at = $1`, schema)
		s.db.Pool().Exec(ctx, updateQuery, time.Now())
	}

	id := uuid.New().String()
	now := time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.commission_policies (id, name, description, level1_rate, level2_rate, team_rate, director_rate, is_default, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 1, $9, $10)
	`, schema)

	_, err := s.db.Pool().Exec(ctx, query, id, req.Name, req.Description, req.Level1Rate, req.Level2Rate, req.TeamRate, req.DirectorRate, req.IsDefault, now, now)
	if err != nil {
		return nil, err
	}

	return &CommissionPolicy{
		ID:           id,
		TenantID:     tenantID,
		Name:         req.Name,
		Description:  req.Description,
		Level1Rate:   req.Level1Rate,
		Level2Rate:   req.Level2Rate,
		TeamRate:     req.TeamRate,
		DirectorRate: req.DirectorRate,
		IsDefault:    req.IsDefault,
		Status:       1,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// UpdatePolicy 更新分佣政策
func (s *CommissionPolicyService) UpdatePolicy(ctx context.Context, tenantID, policyID string, req *UpdatePolicyRequest) error {
	schema := database.GetSchemaName(tenantID)

	// 检查政策是否存在
	var exists bool
	checkQuery := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.commission_policies WHERE id = $1)`, schema)
	s.db.Pool().QueryRow(ctx, checkQuery, policyID).Scan(&exists)
	if !exists {
		return fmt.Errorf("政策不存在")
	}

	// 如果设为默认，先取消其他默认
	if req.IsDefault {
		updateQuery := fmt.Sprintf(`UPDATE %s.commission_policies SET is_default = false, updated_at = $1 WHERE id != $2`, schema)
		s.db.Pool().Exec(ctx, updateQuery, time.Now(), policyID)
	}

	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.commission_policies SET 
			name = $1, description = $2, level1_rate = $3, level2_rate = $4, 
			team_rate = $5, director_rate = $6, is_default = $7, status = $8, updated_at = $9
		WHERE id = $10
	`, schema)

	_, err := s.db.Pool().Exec(ctx, query, req.Name, req.Description, req.Level1Rate, req.Level2Rate, req.TeamRate, req.DirectorRate, req.IsDefault, req.Status, now, policyID)
	return err
}

// DeletePolicy 删除分佣政策
func (s *CommissionPolicyService) DeletePolicy(ctx context.Context, tenantID, policyID string) error {
	schema := database.GetSchemaName(tenantID)

	// 检查是否有推广员关联
	var count int
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.promoter_policies WHERE policy_id = $1`, schema)
	s.db.Pool().QueryRow(ctx, checkQuery, policyID).Scan(&count)
	if count > 0 {
		return fmt.Errorf("该政策已关联推广员，无法删除")
	}

	// 检查是否有会员直接关联
	memberCheckQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE policy_id = $1`, schema)
	s.db.Pool().QueryRow(ctx, memberCheckQuery, policyID).Scan(&count)
	if count > 0 {
		return fmt.Errorf("该政策已关联推广员，无法删除")
	}

	query := fmt.Sprintf(`DELETE FROM %s.commission_policies WHERE id = $1`, schema)
	_, err := s.db.Pool().Exec(ctx, query, policyID)
	return err
}

// GetPolicyByID 根据ID获取政策
func (s *CommissionPolicyService) GetPolicyByID(ctx context.Context, tenantID, policyID string) (*CommissionPolicy, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, name, COALESCE(description, ''), level1_rate, level2_rate, team_rate, director_rate, is_default, status, created_at, updated_at
		FROM %s.commission_policies WHERE id = $1
	`, schema)

	var p CommissionPolicy
	p.TenantID = tenantID
	err := s.db.Pool().QueryRow(ctx, query, policyID).Scan(
		&p.ID, &p.Name, &p.Description, &p.Level1Rate, &p.Level2Rate, &p.TeamRate, &p.DirectorRate, &p.IsDefault, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// 获取关联推广员数量
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE policy_id = $1`, schema)
	s.db.Pool().QueryRow(ctx, countQuery, policyID).Scan(&p.PromoterCount)

	return &p, nil
}

// GetPolicyList 获取政策列表
func (s *CommissionPolicyService) GetPolicyList(ctx context.Context, tenantID string, page, pageSize int) ([]*CommissionPolicy, int64, error) {
	schema := database.GetSchemaName(tenantID)

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.commission_policies`, schema)
	var total int64
	if err := s.db.Pool().QueryRow(ctx, countQuery).Scan(&total); err != nil {
		s.log.Error("GetPolicyList count error", "schema", schema, "error", err)
		return nil, 0, fmt.Errorf("count query failed: %w", err)
	}

	// 分页
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT id, name, COALESCE(description, ''), level1_rate, level2_rate, team_rate, director_rate, is_default, status, created_at, updated_at
		FROM %s.commission_policies
		ORDER BY is_default DESC, created_at DESC
		LIMIT $1 OFFSET $2
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query, pageSize, offset)
	if err != nil {
		s.log.Error("GetPolicyList query error", "schema", schema, "error", err)
		return nil, 0, fmt.Errorf("list query failed: %w", err)
	}
	defer rows.Close()

	var list []*CommissionPolicy
	for rows.Next() {
		var p CommissionPolicy
		p.TenantID = tenantID // Set tenant ID from context
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Level1Rate, &p.Level2Rate, &p.TeamRate, &p.DirectorRate, &p.IsDefault, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		// 获取关联推广员数量
		countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE policy_id = $1`, schema)
		s.db.Pool().QueryRow(ctx, countQuery, p.ID).Scan(&p.PromoterCount)
		list = append(list, &p)
	}

	return list, total, nil
}

// GetAllPolicies 获取所有政策（下拉选择用）
func (s *CommissionPolicyService) GetAllPolicies(ctx context.Context, tenantID string) ([]*CommissionPolicy, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, name, COALESCE(description, ''), level1_rate, level2_rate, team_rate, director_rate, is_default, status, created_at, updated_at
		FROM %s.commission_policies WHERE status = 1
		ORDER BY is_default DESC, name
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*CommissionPolicy
	for rows.Next() {
		var p CommissionPolicy
		p.TenantID = tenantID // Set tenant ID from context
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Level1Rate, &p.Level2Rate, &p.TeamRate, &p.DirectorRate, &p.IsDefault, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		list = append(list, &p)
	}

	return list, nil
}

// AssociatePromoterPolicy 关联推广员与政策
func (s *CommissionPolicyService) AssociatePromoterPolicy(ctx context.Context, tenantID, promoterID, policyID string) error {
	schema := database.GetSchemaName(tenantID)

	// 检查推广员是否存在
	var isPromoter int
	checkQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, promoterID).Scan(&isPromoter)
	if err != nil {
		return fmt.Errorf("推广员不存在")
	}
	if isPromoter != 1 {
		return fmt.Errorf("该用户不是推广员")
	}

	// 检查政策是否存在
	var policyExists bool
	policyCheckQuery := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.commission_policies WHERE id = $1 AND status = 1)`, schema)
	s.db.Pool().QueryRow(ctx, policyCheckQuery, policyID).Scan(&policyExists)
	if !policyExists {
		return fmt.Errorf("政策不存在或已禁用")
	}

	// 更新推广员的政策
	now := time.Now()
	updateQuery := fmt.Sprintf(`UPDATE %s.members SET policy_id = $1, updated_at = $2 WHERE id = $3`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, policyID, now, promoterID)
	if err != nil {
		return err
	}

	// 记录关联历史
	id := uuid.New().String()
	historyQuery := fmt.Sprintf(`
		INSERT INTO %s.promoter_policies (id, tenant_id, promoter_id, policy_id, effective_from, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (tenant_id, promoter_id, policy_id) DO UPDATE SET effective_from = $5
	`, schema)
	s.db.Pool().Exec(ctx, historyQuery, id, tenantID, promoterID, policyID, now, now)

	return nil
}

// GetPromoterPolicy 获取推广员的分佣政策
func (s *CommissionPolicyService) GetPromoterPolicy(ctx context.Context, tenantID, promoterID string) (*CommissionPolicy, error) {
	schema := database.GetSchemaName(tenantID)

	// 获取推广员关联的政策ID
	var policyID *string
	query := fmt.Sprintf(`SELECT policy_id FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, query, promoterID).Scan(&policyID)
	if err != nil {
		return nil, fmt.Errorf("推广员不存在")
	}

	// 如果有关联政策，返回该政策
	if policyID != nil && *policyID != "" {
		return s.GetPolicyByID(ctx, tenantID, *policyID)
	}

	// 否则返回默认政策
	return s.GetDefaultPolicy(ctx, tenantID)
}

// GetDefaultPolicy 获取默认政策
func (s *CommissionPolicyService) GetDefaultPolicy(ctx context.Context, tenantID string) (*CommissionPolicy, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, name, COALESCE(description, ''), level1_rate, level2_rate, team_rate, director_rate, is_default, status, created_at, updated_at
		FROM %s.commission_policies WHERE is_default = true AND status = 1
		LIMIT 1
	`, schema)

	var p CommissionPolicy
	p.TenantID = tenantID
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&p.ID, &p.Name, &p.Description, &p.Level1Rate, &p.Level2Rate, &p.TeamRate, &p.DirectorRate, &p.IsDefault, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, nil // 没有默认政策
	}

	return &p, nil
}

// SetDefaultPolicy 设置默认政策
func (s *CommissionPolicyService) SetDefaultPolicy(ctx context.Context, tenantID, policyID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	// 取消其他默认
	updateQuery := fmt.Sprintf(`UPDATE %s.commission_policies SET is_default = false, updated_at = $1`, schema)
	s.db.Pool().Exec(ctx, updateQuery, now)

	// 设置新默认
	setQuery := fmt.Sprintf(`UPDATE %s.commission_policies SET is_default = true, updated_at = $1 WHERE id = $2`, schema)
	_, err := s.db.Pool().Exec(ctx, setQuery, now, policyID)
	return err
}

// CommissionResult 佣金计算结果
type CommissionResult struct {
	OrderID          string                  `json:"order_id"`
	OrderAmount      decimal.Decimal         `json:"order_amount"`
	BuyerID          string                  `json:"buyer_id"`
	Level1Commission *CommissionDetail       `json:"level1_commission,omitempty"` // 一级佣金
	Level2Commission *CommissionDetail       `json:"level2_commission,omitempty"` // 二级佣金
	TeamCommissions  []*TeamCommissionDetail `json:"team_commissions,omitempty"`  // 团队佣金（多级）
	TotalCommission  decimal.Decimal         `json:"total_commission"`            // 总佣金
}

// CommissionDetail 佣金明细
type CommissionDetail struct {
	PromoterID   string          `json:"promoter_id"`
	PromoterName string          `json:"promoter_name,omitempty"`
	PolicyID     string          `json:"policy_id"`
	PolicyName   string          `json:"policy_name"`
	Rate         decimal.Decimal `json:"rate"`   // 佣金比例(%)
	Amount       decimal.Decimal `json:"amount"` // 佣金金额
}

// TeamCommissionDetail 团队佣金明细
type TeamCommissionDetail struct {
	PromoterID     string          `json:"promoter_id"`
	PromoterName   string          `json:"promoter_name,omitempty"`
	PolicyID       string          `json:"policy_id"`
	PolicyName     string          `json:"policy_name"`
	Level          int             `json:"level"`           // 团队层级（1=直接上级，2=上级的上级...）
	Rate           decimal.Decimal `json:"rate"`            // 团队佣金比例(%)
	Amount         decimal.Decimal `json:"amount"`          // 佣金金额
	SourcePromoter string          `json:"source_promoter"` // 佣金来源推广员ID
}

// CalculateOrderCommission 计算订单佣金
// 根据各级推广员关联的分佣政策分别计算佣金金额
// Requirements: 5.4, 7.1, 7.2
func (s *CommissionPolicyService) CalculateOrderCommission(ctx context.Context, tenantID, orderID string) (*CommissionResult, error) {
	schema := database.GetSchemaName(tenantID)

	orderAmountExpr := "COALESCE(NULLIF(paid_amount, 0), pay_amount, 0)"

	// 1. 获取订单信息
	orderQuery := fmt.Sprintf(`
		SELECT id, COALESCE(member_id, ''), %s,
			COALESCE(spread_uid, ''), COALESCE(spread_two_uid, '')
		FROM %s.orders WHERE id = $1
	`, orderAmountExpr, schema)

	var buyerID string
	var orderAmount decimal.Decimal
	var spreadUID, spreadTwoUID string

	err := s.db.Pool().QueryRow(ctx, orderQuery, orderID).Scan(
		&orderID, &buyerID, &orderAmount, &spreadUID, &spreadTwoUID,
	)
	if err != nil {
		return nil, fmt.Errorf("订单不存在: %w", err)
	}

	result := &CommissionResult{
		OrderID:         orderID,
		OrderAmount:     orderAmount,
		BuyerID:         buyerID,
		TotalCommission: decimal.Zero,
	}

	// 如果订单金额为0，不计算佣金
	if orderAmount.LessThanOrEqual(decimal.Zero) {
		return result, nil
	}

	// 2. 计算一级佣金
	if spreadUID != "" {
		level1Detail, err := s.calculatePromoterCommission(ctx, tenantID, spreadUID, orderAmount, 1)
		if err == nil && level1Detail != nil && level1Detail.Amount.GreaterThan(decimal.Zero) {
			result.Level1Commission = level1Detail
			result.TotalCommission = result.TotalCommission.Add(level1Detail.Amount)
		}
	}

	// 3. 计算二级佣金
	if spreadTwoUID != "" {
		level2Detail, err := s.calculatePromoterCommission(ctx, tenantID, spreadTwoUID, orderAmount, 2)
		if err == nil && level2Detail != nil && level2Detail.Amount.GreaterThan(decimal.Zero) {
			result.Level2Commission = level2Detail
			result.TotalCommission = result.TotalCommission.Add(level2Detail.Amount)
		}
	}

	// 4. 计算团队佣金（多级）
	// 从一级推广员开始，向上遍历其上级推广员（总监），计算团队佣金
	if spreadUID != "" {
		teamCommissions := s.calculateTeamCommissions(ctx, tenantID, spreadUID, orderAmount)
		if len(teamCommissions) > 0 {
			result.TeamCommissions = teamCommissions
			for _, tc := range teamCommissions {
				result.TotalCommission = result.TotalCommission.Add(tc.Amount)
			}
		}
	}

	return result, nil
}

// calculatePromoterCommission 计算单个推广员的佣金
func (s *CommissionPolicyService) calculatePromoterCommission(ctx context.Context, tenantID, promoterID string, orderAmount decimal.Decimal, level int) (*CommissionDetail, error) {
	schema := database.GetSchemaName(tenantID)

	// 检查推广员是否有效
	var isPromoter int
	var promoterName string
	checkQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0), COALESCE(nickname, '') FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, promoterID).Scan(&isPromoter, &promoterName)
	if err != nil || isPromoter != 1 {
		return nil, nil // 不是有效推广员
	}

	// 获取推广员的分佣政策
	policy, err := s.GetPromoterPolicy(ctx, tenantID, promoterID)
	if err != nil || policy == nil {
		return nil, nil // 没有可用政策
	}

	// 根据层级选择佣金比例
	var rate decimal.Decimal
	if level == 1 {
		rate = policy.Level1Rate
	} else {
		rate = policy.Level2Rate
	}

	// 计算佣金金额: 订单金额 * 佣金比例 / 100
	amount := orderAmount.Mul(rate).Div(decimal.NewFromInt(100)).Round(2)

	return &CommissionDetail{
		PromoterID:   promoterID,
		PromoterName: promoterName,
		PolicyID:     policy.ID,
		PolicyName:   policy.Name,
		Rate:         rate,
		Amount:       amount,
	}, nil
}

// calculateTeamCommissions 计算团队佣金（多级）
// 从指定推广员开始，向上遍历其上级推广员（总监），计算团队佣金
func (s *CommissionPolicyService) calculateTeamCommissions(ctx context.Context, tenantID, sourcePromoterID string, orderAmount decimal.Decimal) []*TeamCommissionDetail {
	schema := database.GetSchemaName(tenantID)
	var teamCommissions []*TeamCommissionDetail

	currentPromoterID := sourcePromoterID
	level := 0
	maxLevels := 10 // 最多向上追溯10层，防止无限循环
	visited := make(map[string]bool)

	for level < maxLevels {
		// 获取当前推广员的上级推广员
		var parentPromoterID *string
		parentQuery := fmt.Sprintf(`SELECT parent_promoter_id FROM %s.members WHERE id = $1`, schema)
		err := s.db.Pool().QueryRow(ctx, parentQuery, currentPromoterID).Scan(&parentPromoterID)
		if err != nil || parentPromoterID == nil || *parentPromoterID == "" {
			break // 没有上级推广员
		}

		// 防止循环
		if visited[*parentPromoterID] {
			break
		}
		visited[*parentPromoterID] = true

		level++

		// 检查上级推广员是否有效
		var isPromoter int
		var promoterName string
		checkQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0), COALESCE(nickname, '') FROM %s.members WHERE id = $1`, schema)
		err = s.db.Pool().QueryRow(ctx, checkQuery, *parentPromoterID).Scan(&isPromoter, &promoterName)
		if err != nil || isPromoter != 1 {
			currentPromoterID = *parentPromoterID
			continue // 不是有效推广员，继续向上查找
		}

		// 获取上级推广员的分佣政策
		policy, err := s.GetPromoterPolicy(ctx, tenantID, *parentPromoterID)
		if err != nil || policy == nil {
			currentPromoterID = *parentPromoterID
			continue // 没有可用政策
		}

		// 使用团队佣金比例（team_rate）或总监佣金比例（director_rate）
		// 第一层上级使用 team_rate，更高层级使用 director_rate
		var rate decimal.Decimal
		if level == 1 {
			rate = policy.TeamRate
		} else {
			rate = policy.DirectorRate
		}

		// 如果比例为0，跳过
		if rate.LessThanOrEqual(decimal.Zero) {
			currentPromoterID = *parentPromoterID
			continue
		}

		// 计算团队佣金金额
		amount := orderAmount.Mul(rate).Div(decimal.NewFromInt(100)).Round(2)

		if amount.GreaterThan(decimal.Zero) {
			teamCommissions = append(teamCommissions, &TeamCommissionDetail{
				PromoterID:     *parentPromoterID,
				PromoterName:   promoterName,
				PolicyID:       policy.ID,
				PolicyName:     policy.Name,
				Level:          level,
				Rate:           rate,
				Amount:         amount,
				SourcePromoter: sourcePromoterID,
			})
		}

		currentPromoterID = *parentPromoterID
	}

	return teamCommissions
}
