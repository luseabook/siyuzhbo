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

// ExtractService 提现服务
type ExtractService struct {
	db              *database.PostgresPool
	log             *logger.Logger
	distributionSvc *DistributionService
}

// NewExtractService creates a new extract service
func NewExtractService(db *database.PostgresPool, log *logger.Logger) *ExtractService {
	return &ExtractService{
		db:              db,
		log:             log,
		distributionSvc: NewDistributionService(db, log),
	}
}

// ExtractType 提现方式
type ExtractType string

const (
	ExtractBank   ExtractType = "bank"   // 银行卡
	ExtractAlipay ExtractType = "alipay" // 支付宝
	ExtractWeixin ExtractType = "weixin" // 微信
)

// ExtractStatus 提现状态
type ExtractStatus int

const (
	ExtractStatusPending  ExtractStatus = 0  // 审核中
	ExtractStatusApproved ExtractStatus = 1  // 已通过/已提现
	ExtractStatusRejected ExtractStatus = -1 // 已拒绝
)

// UserExtract 提现记录
type UserExtract struct {
	ID           string          `json:"id"`
	UID          string          `json:"uid"`
	UserNickname string          `json:"user_nickname"`
	UserPhone    string          `json:"user_phone"`
	RealName     string          `json:"real_name"`
	ExtractType  ExtractType     `json:"extract_type"`
	BankCode     string          `json:"bank_code"`
	BankName     string          `json:"bank_name"`
	BankAddress  string          `json:"bank_address"`
	AlipayCode   string          `json:"alipay_code"`
	Wechat       string          `json:"wechat"`
	QrcodeURL    string          `json:"qrcode_url"`
	ExtractPrice decimal.Decimal `json:"extract_price"`
	Balance      decimal.Decimal `json:"balance"`
	Mark         string          `json:"mark"`
	Status       ExtractStatus   `json:"status"`
	FailMsg      string          `json:"fail_msg"`
	FailTime     *time.Time      `json:"fail_time"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// ApplyExtractRequest 申请提现请求
type ApplyExtractRequest struct {
	ExtractType ExtractType `json:"extract_type"`
	ExtractPrice float64    `json:"extract_price"`
	RealName    string      `json:"real_name"`
	BankCode    string      `json:"bank_code"`
	BankName    string      `json:"bank_name"`
	BankAddress string      `json:"bank_address"`
	AlipayCode  string      `json:"alipay_code"`
	Wechat      string      `json:"wechat"`
	QrcodeURL   string      `json:"qrcode_url"`
	Mark        string      `json:"mark"`
}

// ApplyExtract 申请提现
func (s *ExtractService) ApplyExtract(ctx context.Context, tenantID, uid string, req *ApplyExtractRequest) error {
	settings, _ := s.distributionSvc.GetSettings(ctx, tenantID)

	// 检查提现金额
	extractPrice := decimal.NewFromFloat(req.ExtractPrice)
	minPrice := decimal.NewFromFloat(settings.ExtractMinPrice)
	maxPrice := decimal.NewFromFloat(settings.ExtractMaxPrice)

	if extractPrice.LessThan(minPrice) {
		return fmt.Errorf("提现金额不能低于%s元", minPrice.String())
	}
	if extractPrice.GreaterThan(maxPrice) {
		return fmt.Errorf("提现金额不能高于%s元", maxPrice.String())
	}

	// 获取用户佣金信息
	brokerageInfo, err := s.distributionSvc.GetUserBrokerageInfo(ctx, tenantID, uid)
	if err != nil {
		return fmt.Errorf("获取用户信息失败")
	}

	// 检查可提现余额
	if extractPrice.GreaterThan(brokerageInfo.AvailableBrokerage) {
		return fmt.Errorf("可提现余额不足，当前可提现%s元", brokerageInfo.AvailableBrokerage.String())
	}

	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	// 扣除用户佣金余额
	newBalance := brokerageInfo.BrokeragePrice.Sub(extractPrice)
	updateQuery := fmt.Sprintf(`UPDATE %s.members SET brokerage_price = $1, updated_at = $2 WHERE id = $3`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, newBalance, now, uid)
	if err != nil {
		return err
	}

	// 创建提现记录
	id := uuid.New().String()
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.user_extracts (id, uid, real_name, extract_type, bank_code, bank_name, bank_address, alipay_code, wechat, qrcode_url, extract_price, balance, mark, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, 0, $14, $15)
	`, schema)

	_, err = s.db.Pool().Exec(ctx, insertQuery,
		id, uid, req.RealName, string(req.ExtractType),
		req.BankCode, req.BankName, req.BankAddress,
		req.AlipayCode, req.Wechat, req.QrcodeURL,
		extractPrice, newBalance, req.Mark, now, now,
	)
	if err != nil {
		// 回滚余额
		s.db.Pool().Exec(ctx, updateQuery, brokerageInfo.BrokeragePrice, now, uid)
		return err
	}

	// 创建佣金支出记录
	brokerageID := uuid.New().String()
	brokerageQuery := fmt.Sprintf(`
		INSERT INTO %s.user_brokerages (id, uid, link_id, type, title, number, balance, mark, status, pm, created_at)
		VALUES ($1, $2, $3, 'extract', '佣金提现', $4, $5, $6, 1, 0, $7)
	`, schema)
	s.db.Pool().Exec(ctx, brokerageQuery, brokerageID, uid, id, extractPrice, newBalance,
		fmt.Sprintf("佣金提现%s元", extractPrice.String()), now)

	s.log.Info("Extract applied", "uid", uid, "amount", extractPrice.String())
	return nil
}

// ReviewExtract 审核提现
func (s *ExtractService) ReviewExtract(ctx context.Context, tenantID, extractID string, approved bool, failMsg string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	// 获取提现记录
	query := fmt.Sprintf(`SELECT uid, extract_price, status FROM %s.user_extracts WHERE id = $1`, schema)
	var uid string
	var extractPrice decimal.Decimal
	var status ExtractStatus
	err := s.db.Pool().QueryRow(ctx, query, extractID).Scan(&uid, &extractPrice, &status)
	if err != nil {
		return fmt.Errorf("提现记录不存在")
	}

	if status != ExtractStatusPending {
		return fmt.Errorf("该提现申请已处理")
	}

	if approved {
		// 通过
		updateQuery := fmt.Sprintf(`UPDATE %s.user_extracts SET status = 1, updated_at = $1 WHERE id = $2`, schema)
		_, err = s.db.Pool().Exec(ctx, updateQuery, now, extractID)
	} else {
		// 拒绝，退回佣金
		updateQuery := fmt.Sprintf(`UPDATE %s.user_extracts SET status = -1, fail_msg = $1, fail_time = $2, updated_at = $3 WHERE id = $4`, schema)
		_, err = s.db.Pool().Exec(ctx, updateQuery, failMsg, now, now, extractID)
		if err != nil {
			return err
		}

		// 退回用户佣金
		refundQuery := fmt.Sprintf(`UPDATE %s.members SET brokerage_price = brokerage_price + $1, updated_at = $2 WHERE id = $3`, schema)
		s.db.Pool().Exec(ctx, refundQuery, extractPrice, now, uid)

		// 创建退回记录
		refundID := uuid.New().String()
		var currentBalance decimal.Decimal
		s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT brokerage_price FROM %s.members WHERE id = $1`, schema), uid).Scan(&currentBalance)

		brokerageQuery := fmt.Sprintf(`
			INSERT INTO %s.user_brokerages (id, uid, link_id, type, title, number, balance, mark, status, pm, created_at)
			VALUES ($1, $2, $3, 'extract_fail', '提现失败退回', $4, $5, $6, 1, 1, $7)
		`, schema)
		s.db.Pool().Exec(ctx, brokerageQuery, refundID, uid, extractID, extractPrice, currentBalance,
			fmt.Sprintf("提现失败,退回佣金%s元", extractPrice.String()), now)
	}

	return err
}

// GetExtractList 获取提现列表（管理端）
func (s *ExtractService) GetExtractList(ctx context.Context, tenantID string, status *int, keyword string, page, pageSize int) ([]*UserExtract, int64, error) {
	schema := database.GetSchemaName(tenantID)

	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if status != nil {
		where += fmt.Sprintf(" AND e.status = $%d", argIndex)
		args = append(args, *status)
		argIndex++
	}
	if keyword != "" {
		where += fmt.Sprintf(" AND (m.nickname ILIKE $%d OR m.phone ILIKE $%d OR e.real_name ILIKE $%d)", argIndex, argIndex, argIndex)
		args = append(args, "%"+keyword+"%")
		argIndex++
	}

	// 统计总数
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.user_extracts e
		LEFT JOIN %s.members m ON e.uid = m.id
		%s
	`, schema, schema, where)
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
		SELECT e.id, e.uid, COALESCE(m.nickname, ''), COALESCE(m.phone, ''), e.real_name, e.extract_type,
			COALESCE(e.bank_code, ''), COALESCE(e.bank_name, ''), COALESCE(e.bank_address, ''),
			COALESCE(e.alipay_code, ''), COALESCE(e.wechat, ''), COALESCE(e.qrcode_url, ''),
			e.extract_price, e.balance, COALESCE(e.mark, ''), e.status,
			COALESCE(e.fail_msg, ''), e.fail_time, e.created_at, e.updated_at
		FROM %s.user_extracts e
		LEFT JOIN %s.members m ON e.uid = m.id
		%s
		ORDER BY e.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*UserExtract
	for rows.Next() {
		var e UserExtract
		var extractType string
		if err := rows.Scan(
			&e.ID, &e.UID, &e.UserNickname, &e.UserPhone, &e.RealName, &extractType,
			&e.BankCode, &e.BankName, &e.BankAddress,
			&e.AlipayCode, &e.Wechat, &e.QrcodeURL,
			&e.ExtractPrice, &e.Balance, &e.Mark, &e.Status,
			&e.FailMsg, &e.FailTime, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			continue
		}
		e.ExtractType = ExtractType(extractType)
		list = append(list, &e)
	}

	return list, total, nil
}

// GetUserExtractList 获取用户提现列表
func (s *ExtractService) GetUserExtractList(ctx context.Context, tenantID, uid string, page, pageSize int) ([]*UserExtract, int64, error) {
	schema := database.GetSchemaName(tenantID)

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_extracts WHERE uid = $1`, schema)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, uid).Scan(&total)

	// 分页
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT id, uid, '', '', real_name, extract_type,
			COALESCE(bank_code, ''), COALESCE(bank_name, ''), COALESCE(bank_address, ''),
			COALESCE(alipay_code, ''), COALESCE(wechat, ''), COALESCE(qrcode_url, ''),
			extract_price, balance, COALESCE(mark, ''), status,
			COALESCE(fail_msg, ''), fail_time, created_at, updated_at
		FROM %s.user_extracts WHERE uid = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query, uid, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*UserExtract
	for rows.Next() {
		var e UserExtract
		var extractType string
		if err := rows.Scan(
			&e.ID, &e.UID, &e.UserNickname, &e.UserPhone, &e.RealName, &extractType,
			&e.BankCode, &e.BankName, &e.BankAddress,
			&e.AlipayCode, &e.Wechat, &e.QrcodeURL,
			&e.ExtractPrice, &e.Balance, &e.Mark, &e.Status,
			&e.FailMsg, &e.FailTime, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			continue
		}
		e.ExtractType = ExtractType(extractType)
		list = append(list, &e)
	}

	return list, total, nil
}

// GetExtractStatistics 获取提现统计
func (s *ExtractService) GetExtractStatistics(ctx context.Context, tenantID string) (*ExtractStatistics, error) {
	schema := database.GetSchemaName(tenantID)
	stats := &ExtractStatistics{}

	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) FILTER (WHERE status = 0) as pending_count,
			COALESCE(SUM(extract_price) FILTER (WHERE status = 0), 0) as pending_amount,
			COUNT(*) FILTER (WHERE status = 1) as approved_count,
			COALESCE(SUM(extract_price) FILTER (WHERE status = 1), 0) as approved_amount,
			COUNT(*) FILTER (WHERE status = -1) as rejected_count
		FROM %s.user_extracts
	`, schema)

	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&stats.PendingCount, &stats.PendingAmount,
		&stats.ApprovedCount, &stats.ApprovedAmount,
		&stats.RejectedCount,
	)

	return stats, err
}

// ExtractStatistics 提现统计
type ExtractStatistics struct {
	PendingCount   int             `json:"pending_count"`
	PendingAmount  decimal.Decimal `json:"pending_amount"`
	ApprovedCount  int             `json:"approved_count"`
	ApprovedAmount decimal.Decimal `json:"approved_amount"`
	RejectedCount  int             `json:"rejected_count"`
}
