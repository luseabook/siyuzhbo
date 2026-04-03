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

// PromoterInfo represents promoter information for user
type PromoterInfo struct {
	ID                  string          `json:"id"`
	LevelID             string          `json:"level_id"`
	LevelName           string          `json:"levelName"`
	TotalCommission     decimal.Decimal `json:"totalCommission"`
	AvailableCommission decimal.Decimal `json:"availableCommission"`
	WithdrawnCommission decimal.Decimal `json:"withdrawnCommission"`
	PendingCommission   decimal.Decimal `json:"pendingCommission"`
	TeamCount           int             `json:"teamCount"`
	CustomerCount       int             `json:"customerCount"`
}

// CommissionRecord represents a commission record
type CommissionRecord struct {
	ID        string          `json:"id"`
	OrderNo   string          `json:"orderNo"`
	Amount    decimal.Decimal `json:"amount"`
	Status    string          `json:"status"` // pending, settled, withdrawn, rollback
	Level     int             `json:"level"`  // 1 or 2
	CreatedAt time.Time       `json:"createdAt"`
	SettledAt *time.Time      `json:"settledAt"`
}

// TeamMember represents a team member
type TeamMember struct {
	ID           string          `json:"id"`
	Nickname     string          `json:"nickname"`
	Avatar       string          `json:"avatar"`
	JoinTime     time.Time       `json:"joinTime"`
	Contribution decimal.Decimal `json:"contribution"`
	Level        int             `json:"level"` // 1=direct, 2=indirect
}

// WithdrawRecord represents a withdraw record
type WithdrawRecord struct {
	ID        string          `json:"id"`
	Amount    decimal.Decimal `json:"amount"`
	Status    string          `json:"status"` // pending, approved, rejected, paid
	Remark    string          `json:"remark"`
	CreatedAt time.Time       `json:"createdAt"`
	PaidAt    *time.Time      `json:"paidAt"`
}

type UserPromoterService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewUserPromoterService(db *database.PostgresPool, log *logger.Logger) *UserPromoterService {
	return &UserPromoterService{db: db, log: log}
}

// GetPromoterInfo returns promoter info for a user
func (s *UserPromoterService) GetPromoterInfo(ctx context.Context, userID string) (*PromoterInfo, error) {
	schema := ctx.Value("tenant_schema").(string)

	// 从 members 表查询推广员信息
	// is_promoter: 0=未申请, 1=已通过, 2=待审核, 3=已拒绝
	query := fmt.Sprintf(`
		SELECT m.id, COALESCE(m.is_promoter, 0), COALESCE(m.agent_level, ''), COALESCE(al.name, '默认等级'),
			   COALESCE(m.brokerage_price, 0), COALESCE(m.nickname, ''), COALESCE(m.avatar, ''),
			   COALESCE(m.phone, ''), COALESCE(m.invite_code, '')
		FROM %s.members m
		LEFT JOIN %s.agent_levels al ON m.agent_level = al.id
		WHERE m.id = $1
	`, schema, schema)

	var info PromoterInfo
	var isPromoter int
	var brokeragePrice float64
	var nickname, avatar, phone, inviteCode string
	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(
		&info.ID, &isPromoter, &info.LevelID, &info.LevelName,
		&brokeragePrice, &nickname, &avatar, &phone, &inviteCode,
	)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	// 根据 is_promoter 状态返回不同结果
	if isPromoter == 0 {
		return nil, fmt.Errorf("您还不是推广员")
	}
	if isPromoter == 2 {
		// 待审核状态 - 返回基本信息
		return &PromoterInfo{
			ID:        userID,
			LevelName: "待审核",
		}, nil
	}
	if isPromoter == 3 {
		// 已拒绝
		return nil, fmt.Errorf("您的申请已被拒绝")
	}

	// is_promoter == 1，已通过
	info.TotalCommission = decimal.NewFromFloat(brokeragePrice)
	info.AvailableCommission = decimal.NewFromFloat(brokeragePrice)

	// 获取推广人数
	spreadCountQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE spread_uid = $1`, schema)
	s.db.Pool().QueryRow(ctx, spreadCountQuery, userID).Scan(&info.TeamCount)

	return &info, nil
}

// GetUserBasicInfo returns basic user info for promoter application form
func (s *UserPromoterService) GetUserBasicInfo(ctx context.Context, userID string) (map[string]interface{}, error) {
	schema := ctx.Value("tenant_schema").(string)

	query := fmt.Sprintf(`
		SELECT COALESCE(nickname, ''), COALESCE(avatar, ''), COALESCE(phone, ''), COALESCE(is_promoter, 0)
		FROM %s.members WHERE id = $1
	`, schema)

	var nickname, avatar, phone string
	var isPromoter int
	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(&nickname, &avatar, &phone, &isPromoter)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	// 状态映射: 0=none, 1=approved, 2=pending, 3=rejected
	statusMap := map[int]string{0: "none", 1: "approved", 2: "pending", 3: "rejected"}
	status := statusMap[isPromoter]

	return map[string]interface{}{
		"nickname":    nickname,
		"avatar":      avatar,
		"phone":       phone,
		"is_promoter": isPromoter,
		"status":      status,
	}, nil
}

// GetCommissionList returns commission records for a promoter
// 使用 user_brokerages 表获取佣金记录
func (s *UserPromoterService) GetCommissionList(ctx context.Context, userID, status string, page, pageSize int) ([]*CommissionRecord, int, error) {
	schema := ctx.Value("tenant_schema").(string)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// 检查用户是否是推广员
	var isPromoter int
	checkQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	s.db.Pool().QueryRow(ctx, checkQuery, userID).Scan(&isPromoter)
	if isPromoter != 1 {
		return nil, 0, fmt.Errorf("您还不是推广员")
	}

	// 构建状态筛选
	// status: pending(冻结中), settled(已结算), all(全部)
	where := "WHERE ub.uid = $1 AND ub.pm = 1" // pm=1 表示收入
	args := []interface{}{userID}
	argIndex := 2

	if status == "pending" {
		// 冻结中：frozen_time > 0 且还在冻结期内
		where += " AND ub.frozen_time > 0 AND ub.created_at + (ub.frozen_time || ' seconds')::interval > NOW()"
	} else if status == "settled" {
		// 已结算：frozen_time = 0 或已过冻结期
		where += " AND (ub.frozen_time = 0 OR ub.created_at + (ub.frozen_time || ' seconds')::interval <= NOW())"
	}
	// all 不加额外条件

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_brokerages ub %s`, schema, where)
	var total int
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// 获取列表
	query := fmt.Sprintf(`
		SELECT ub.id, COALESCE(ub.link_id, ''), ub.number, ub.type, ub.title, ub.status, ub.frozen_time, ub.created_at,
			   CASE WHEN ub.frozen_time > 0 AND ub.created_at + (ub.frozen_time || ' seconds')::interval > NOW() 
			        THEN 'pending' ELSE 'settled' END as calc_status
		FROM %s.user_brokerages ub
		%s
		ORDER BY ub.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var records []*CommissionRecord
	for rows.Next() {
		var r CommissionRecord
		var brokerageType, title, calcStatus string
		var frozenTime int
		var dbStatus int
		err := rows.Scan(&r.ID, &r.OrderNo, &r.Amount, &brokerageType, &title, &dbStatus, &frozenTime, &r.CreatedAt, &calcStatus)
		if err != nil {
			continue
		}
		r.Status = calcStatus
		// 根据佣金类型设置 level
		if brokerageType == "one_brokerage" {
			r.Level = 1
		} else if brokerageType == "two_brokerage" {
			r.Level = 2
		}
		records = append(records, &r)
	}

	return records, total, nil
}

// GetTeamList returns team members for a promoter
// 使用 members 表的 spread_uid 字段获取推广的用户
func (s *UserPromoterService) GetTeamList(ctx context.Context, userID string, level, page, pageSize int) ([]*TeamMember, int, error) {
	schema := ctx.Value("tenant_schema").(string)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// 检查用户是否是推广员
	var isPromoter int
	checkQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	s.db.Pool().QueryRow(ctx, checkQuery, userID).Scan(&isPromoter)
	if isPromoter != 1 {
		return nil, 0, fmt.Errorf("您还不是推广员")
	}

	var where string
	var args []interface{}

	if level == 1 {
		// 一级团队：直接推广的用户
		where = "WHERE m.spread_uid = $1"
		args = []interface{}{userID}
	} else if level == 2 {
		// 二级团队：一级用户推广的用户
		where = fmt.Sprintf("WHERE m.spread_uid IN (SELECT id FROM %s.members WHERE spread_uid = $1)", schema)
		args = []interface{}{userID}
	} else {
		// 全部团队
		where = fmt.Sprintf("WHERE m.spread_uid = $1 OR m.spread_uid IN (SELECT id FROM %s.members WHERE spread_uid = $1)", schema)
		args = []interface{}{userID}
	}

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members m %s`, schema, where)
	var total int
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// 获取列表
	query := fmt.Sprintf(`
		SELECT m.id, COALESCE(m.nickname, ''), COALESCE(m.avatar, ''), m.spread_time,
			   COALESCE((SELECT SUM(COALESCE(NULLIF(paid_amount, 0), pay_amount, 0)) FROM %s.orders WHERE member_id = m.id AND status IN ('paid', 'completed', 'shipped')), 0) as contribution
		FROM %s.members m
		%s
		ORDER BY m.spread_time DESC NULLS LAST
		LIMIT $2 OFFSET $3
	`, schema, schema, where)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var members []*TeamMember
	for rows.Next() {
		var m TeamMember
		var spreadTime *time.Time
		err := rows.Scan(&m.ID, &m.Nickname, &m.Avatar, &spreadTime, &m.Contribution)
		if err != nil {
			continue
		}
		if spreadTime != nil {
			m.JoinTime = *spreadTime
		}
		m.Level = level
		members = append(members, &m)
	}

	return members, total, nil
}

// ApplyWithdraw applies for a withdrawal
// 使用 user_extracts 表创建提现申请
func (s *UserPromoterService) ApplyWithdraw(ctx context.Context, userID string, amount decimal.Decimal) (*WithdrawRecord, error) {
	schema := ctx.Value("tenant_schema").(string)

	// Get promoter info
	info, err := s.GetPromoterInfo(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Check minimum amount
	minAmount := decimal.NewFromInt(10)
	if amount.LessThan(minAmount) {
		return nil, fmt.Errorf("最低提现金额为10元")
	}

	// Check available balance
	if amount.GreaterThan(info.AvailableCommission) {
		return nil, fmt.Errorf("可提现余额不足")
	}

	// Create withdraw record in user_extracts table
	id := uuid.New().String()
	now := time.Now()

	// 获取用户信息
	var realName, phone string
	userQuery := fmt.Sprintf(`SELECT COALESCE(nickname, ''), COALESCE(phone, '') FROM %s.members WHERE id = $1`, schema)
	s.db.Pool().QueryRow(ctx, userQuery, userID).Scan(&realName, &phone)

	// 获取当前余额
	balance := info.AvailableCommission.Sub(amount)

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.user_extracts (id, uid, real_name, extract_type, extract_price, balance, status, created_at)
		VALUES ($1, $2, $3, 'weixin', $4, $5, 0, $6)
	`, schema)
	_, err = s.db.Pool().Exec(ctx, insertQuery, id, userID, realName, amount, balance, now)
	if err != nil {
		return nil, fmt.Errorf("提现申请失败: %v", err)
	}

	return &WithdrawRecord{
		ID:        id,
		Amount:    amount,
		Status:    "pending",
		CreatedAt: now,
	}, nil
}

// GetWithdrawRecords returns withdraw records for a promoter
// 使用 user_extracts 表获取提现记录
func (s *UserPromoterService) GetWithdrawRecords(ctx context.Context, userID string, page, pageSize int) ([]*WithdrawRecord, int, error) {
	schema := ctx.Value("tenant_schema").(string)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// 检查用户是否是推广员
	var isPromoter int
	checkQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	s.db.Pool().QueryRow(ctx, checkQuery, userID).Scan(&isPromoter)
	if isPromoter != 1 {
		return nil, 0, fmt.Errorf("您还不是推广员")
	}

	// 统计总数 - 使用 user_extracts 表
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_extracts WHERE uid = $1`, schema)
	var total int
	s.db.Pool().QueryRow(ctx, countQuery, userID).Scan(&total)

	// 获取列表 - user_extracts 表结构:
	// id, uid, real_name, extract_type, bank_code, bank_address, alipay_code,
	// extract_price, mark, balance, fail_msg, fail_time, status, wechat, created_at
	// status: -1=未通过, 0=审核中, 1=已提现
	query := fmt.Sprintf(`
		SELECT id, extract_price, status, COALESCE(mark, ''), COALESCE(fail_msg, ''), created_at
		FROM %s.user_extracts
		WHERE uid = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var records []*WithdrawRecord
	for rows.Next() {
		var r WithdrawRecord
		var dbStatus int
		var mark, failMsg string
		err := rows.Scan(&r.ID, &r.Amount, &dbStatus, &mark, &failMsg, &r.CreatedAt)
		if err != nil {
			continue
		}
		// 状态映射: -1=rejected, 0=pending, 1=paid
		switch dbStatus {
		case -1:
			r.Status = "rejected"
			r.Remark = failMsg
		case 0:
			r.Status = "pending"
			r.Remark = mark
		case 1:
			r.Status = "paid"
			r.Remark = mark
		default:
			r.Status = "pending"
		}
		records = append(records, &r)
	}

	return records, total, nil
}

// ApplyPromoter applies to become a promoter
func (s *UserPromoterService) ApplyPromoter(ctx context.Context, userID, name, phone, inviteCode string) (map[string]interface{}, error) {
	schema := ctx.Value("tenant_schema").(string)

	// 检查 members 表的 is_promoter 状态
	// is_promoter: 0=未申请, 1=已通过, 2=待审核, 3=已拒绝
	checkMemberQuery := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	var isPromoter int
	err := s.db.Pool().QueryRow(ctx, checkMemberQuery, userID).Scan(&isPromoter)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	if isPromoter == 1 {
		return nil, fmt.Errorf("您已经是推广员")
	}
	if isPromoter == 2 {
		return nil, fmt.Errorf("您的申请正在审核中")
	}

	now := time.Now()

	// 处理邀请码 - 查找邀请人
	var spreadUID string
	if inviteCode != "" {
		// 通过邀请码查找推广员
		findSpreadQuery := fmt.Sprintf(`
			SELECT id FROM %s.members WHERE invite_code = $1 AND is_promoter = 1
		`, schema)
		err = s.db.Pool().QueryRow(ctx, findSpreadQuery, inviteCode).Scan(&spreadUID)
		if err != nil {
			return nil, fmt.Errorf("邀请码无效")
		}
		// 不能邀请自己
		if spreadUID == userID {
			return nil, fmt.Errorf("不能使用自己的邀请码")
		}
	}

	// 更新 members 表的 is_promoter 为 2（待审核），同时更新推广关系
	var updateMemberQuery string
	if spreadUID != "" {
		updateMemberQuery = fmt.Sprintf(`
			UPDATE %s.members SET is_promoter = 2, spread_uid = $1, spread_time = $2, updated_at = $2 WHERE id = $3
		`, schema)
		_, err = s.db.Pool().Exec(ctx, updateMemberQuery, spreadUID, now, userID)
	} else {
		updateMemberQuery = fmt.Sprintf(`
			UPDATE %s.members SET is_promoter = 2, updated_at = $1 WHERE id = $2
		`, schema)
		_, err = s.db.Pool().Exec(ctx, updateMemberQuery, now, userID)
	}
	if err != nil {
		return nil, fmt.Errorf("申请失败: %v", err)
	}

	return map[string]interface{}{
		"id":     userID,
		"status": "pending",
	}, nil
}

// GenerateInviteCode generates a unique invite code for a promoter
func (s *UserPromoterService) GenerateInviteCode(ctx context.Context, userID string) (string, error) {
	schema := ctx.Value("tenant_schema").(string)

	// 检查是否已有邀请码
	checkQuery := fmt.Sprintf(`SELECT COALESCE(invite_code, '') FROM %s.members WHERE id = $1`, schema)
	var existingCode string
	s.db.Pool().QueryRow(ctx, checkQuery, userID).Scan(&existingCode)
	if existingCode != "" {
		return existingCode, nil
	}

	// 生成6位邀请码
	code := s.generateUniqueCode(ctx, schema)

	// 保存邀请码
	updateQuery := fmt.Sprintf(`UPDATE %s.members SET invite_code = $1, updated_at = $2 WHERE id = $3`, schema)
	_, err := s.db.Pool().Exec(ctx, updateQuery, code, time.Now(), userID)
	if err != nil {
		return "", fmt.Errorf("生成邀请码失败")
	}

	return code, nil
}

// generateUniqueCode generates a unique 6-character invite code
func (s *UserPromoterService) generateUniqueCode(ctx context.Context, schema string) string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // 排除容易混淆的字符
	for i := 0; i < 10; i++ {                        // 最多尝试10次
		code := ""
		for j := 0; j < 6; j++ {
			code += string(chars[time.Now().UnixNano()%int64(len(chars))])
			time.Sleep(time.Nanosecond)
		}

		// 检查是否已存在
		checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE invite_code = $1`, schema)
		var count int
		s.db.Pool().QueryRow(ctx, checkQuery, code).Scan(&count)
		if count == 0 {
			return code
		}
	}
	// 如果多次尝试都失败，使用UUID前6位
	return uuid.New().String()[:6]
}

// DistributionConfig represents distribution configuration
type DistributionConfig struct {
	Enabled           bool    `json:"enabled"`
	AutoApprove       bool    `json:"auto_approve"`
	Level1Rate        float64 `json:"level1_rate"`
	Level2Rate        float64 `json:"level2_rate"`
	MinWithdrawAmount float64 `json:"min_withdraw_amount"`
	WithdrawFeeRate   float64 `json:"withdraw_fee_rate"`
}

// GetDistributionConfig returns distribution configuration
func (s *UserPromoterService) GetDistributionConfig(ctx context.Context) (*DistributionConfig, error) {
	schema := ctx.Value("tenant_schema").(string)

	// Try to get config from database
	query := fmt.Sprintf(`
		SELECT 
			COALESCE((config->>'enabled')::boolean, true),
			COALESCE((config->>'auto_approve')::boolean, false),
			COALESCE((config->>'level1_rate')::float, 10),
			COALESCE((config->>'level2_rate')::float, 5),
			COALESCE((config->>'min_withdraw_amount')::float, 10),
			COALESCE((config->>'withdraw_fee_rate')::float, 0)
		FROM %s.system_configs WHERE key = 'distribution'
	`, schema)

	config := &DistributionConfig{
		Enabled:           true,
		AutoApprove:       false,
		Level1Rate:        10,
		Level2Rate:        5,
		MinWithdrawAmount: 10,
		WithdrawFeeRate:   0,
	}

	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&config.Enabled, &config.AutoApprove,
		&config.Level1Rate, &config.Level2Rate,
		&config.MinWithdrawAmount, &config.WithdrawFeeRate,
	)
	if err != nil {
		// Return default config if not found
		return config, nil
	}

	return config, nil
}
