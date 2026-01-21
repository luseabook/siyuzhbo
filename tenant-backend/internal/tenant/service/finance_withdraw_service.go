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

// FinanceWithdrawService 财务提现服务
type FinanceWithdrawService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewFinanceWithdrawService creates a new finance withdraw service
func NewFinanceWithdrawService(db *database.PostgresPool, log *logger.Logger) *FinanceWithdrawService {
	return &FinanceWithdrawService{db: db, log: log}
}

// FinanceWithdraw 财务提现记录
type FinanceWithdraw struct {
	ID             string          `json:"id"`
	PromoterID     string          `json:"promoter_id"`
	PromoterName   string          `json:"promoter_name"`
	PromoterPhone  string          `json:"promoter_phone"`
	PromoterAvatar string          `json:"promoter_avatar"`
	Amount         decimal.Decimal `json:"amount"`
	Status         string          `json:"status"`
	StatusName     string          `json:"status_name"`
	Remark         string          `json:"remark"`
	RejectReason   string          `json:"reject_reason"`
	PaymentProof   string          `json:"payment_proof"`
	ReviewedBy     string          `json:"reviewed_by"`
	ReviewedAt     *time.Time      `json:"reviewed_at"`
	PaidAt         *time.Time      `json:"paid_at"`
	CreatedAt      time.Time       `json:"created_at"`
}

// WithdrawStatistics 提现统计
type WithdrawStatistics struct {
	TotalAmount    decimal.Decimal `json:"total_amount"`
	PendingAmount  decimal.Decimal `json:"pending_amount"`
	ApprovedAmount decimal.Decimal `json:"approved_amount"`
	RejectedAmount decimal.Decimal `json:"rejected_amount"`
	PaidAmount     decimal.Decimal `json:"paid_amount"`
	TotalCount     int64           `json:"total_count"`
	PendingCount   int64           `json:"pending_count"`
}


func getStatusName(status string) string {
	names := map[string]string{
		"pending":  "待审核",
		"approved": "已通过",
		"rejected": "已拒绝",
		"paid":     "已打款",
	}
	if name, ok := names[status]; ok {
		return name
	}
	return status
}

// GetWithdrawList 获取提现列表
func (s *FinanceWithdrawService) GetWithdrawList(ctx context.Context, tenantID, status, keyword, startDate, endDate string, page, pageSize int) ([]*FinanceWithdraw, int64, *WithdrawStatistics, error) {
	schema := database.GetSchemaName(tenantID)

	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if status != "" {
		where += fmt.Sprintf(" AND w.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	if keyword != "" {
		where += fmt.Sprintf(" AND (m.nickname ILIKE $%d OR m.phone ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+keyword+"%")
		argIndex++
	}
	if startDate != "" {
		where += fmt.Sprintf(" AND w.created_at >= $%d", argIndex)
		args = append(args, startDate)
		argIndex++
	}
	if endDate != "" {
		where += fmt.Sprintf(" AND w.created_at <= $%d::date + interval '1 day'", argIndex)
		args = append(args, endDate)
		argIndex++
	}

	// Count
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.finance_withdraws w LEFT JOIN %s.members m ON w.promoter_id = m.id %s`, schema, schema, where)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// Pagination
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT w.id, w.promoter_id, COALESCE(m.nickname, ''), COALESCE(m.phone, ''), COALESCE(m.avatar, ''),
			w.amount, w.status, COALESCE(w.remark, ''), COALESCE(w.reject_reason, ''), COALESCE(w.payment_proof, ''),
			COALESCE(w.reviewed_by, ''), w.reviewed_at, w.paid_at, w.created_at
		FROM %s.finance_withdraws w
		LEFT JOIN %s.members m ON w.promoter_id = m.id
		%s
		ORDER BY w.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, nil, err
	}
	defer rows.Close()

	var list []*FinanceWithdraw
	for rows.Next() {
		var w FinanceWithdraw
		if err := rows.Scan(&w.ID, &w.PromoterID, &w.PromoterName, &w.PromoterPhone, &w.PromoterAvatar,
			&w.Amount, &w.Status, &w.Remark, &w.RejectReason, &w.PaymentProof,
			&w.ReviewedBy, &w.ReviewedAt, &w.PaidAt, &w.CreatedAt); err != nil {
			continue
		}
		w.StatusName = getStatusName(w.Status)
		list = append(list, &w)
	}

	// Get statistics
	stats, _ := s.GetStatistics(ctx, tenantID)

	return list, total, stats, nil
}

// GetWithdrawByID 获取提现详情
func (s *FinanceWithdrawService) GetWithdrawByID(ctx context.Context, tenantID, id string) (*FinanceWithdraw, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT w.id, w.promoter_id, COALESCE(m.nickname, ''), COALESCE(m.phone, ''), COALESCE(m.avatar, ''),
			w.amount, w.status, COALESCE(w.remark, ''), COALESCE(w.reject_reason, ''), COALESCE(w.payment_proof, ''),
			COALESCE(w.reviewed_by, ''), w.reviewed_at, w.paid_at, w.created_at
		FROM %s.finance_withdraws w
		LEFT JOIN %s.members m ON w.promoter_id = m.id
		WHERE w.id = $1
	`, schema, schema)

	var w FinanceWithdraw
	err := s.db.Pool().QueryRow(ctx, query, id).Scan(&w.ID, &w.PromoterID, &w.PromoterName, &w.PromoterPhone, &w.PromoterAvatar,
		&w.Amount, &w.Status, &w.Remark, &w.RejectReason, &w.PaymentProof,
		&w.ReviewedBy, &w.ReviewedAt, &w.PaidAt, &w.CreatedAt)
	if err != nil {
		return nil, err
	}
	w.StatusName = getStatusName(w.Status)
	return &w, nil
}


// ApproveWithdraw 审核通过
func (s *FinanceWithdrawService) ApproveWithdraw(ctx context.Context, tenantID, id, operatorID, remark string) error {
	schema := database.GetSchemaName(tenantID)

	// Check status
	var status string
	checkQuery := fmt.Sprintf(`SELECT status FROM %s.finance_withdraws WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, id).Scan(&status)
	if err != nil {
		return fmt.Errorf("提现记录不存在")
	}
	if status != "pending" {
		return fmt.Errorf("只能审核待审核状态的记录")
	}

	now := time.Now()
	updateQuery := fmt.Sprintf(`
		UPDATE %s.finance_withdraws 
		SET status = 'approved', reviewed_by = $1, reviewed_at = $2, remark = $3, updated_at = $4
		WHERE id = $5
	`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, operatorID, now, remark, now, id)
	return err
}

// RejectWithdraw 拒绝提现
func (s *FinanceWithdrawService) RejectWithdraw(ctx context.Context, tenantID, id, operatorID, rejectReason string) error {
	schema := database.GetSchemaName(tenantID)

	// Check status
	var status string
	var amount decimal.Decimal
	var promoterID string
	checkQuery := fmt.Sprintf(`SELECT status, amount, promoter_id FROM %s.finance_withdraws WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, id).Scan(&status, &amount, &promoterID)
	if err != nil {
		return fmt.Errorf("提现记录不存在")
	}
	if status != "pending" {
		return fmt.Errorf("只能拒绝待审核状态的记录")
	}

	now := time.Now()
	
	// Update withdraw status
	updateQuery := fmt.Sprintf(`
		UPDATE %s.finance_withdraws 
		SET status = 'rejected', reviewed_by = $1, reviewed_at = $2, reject_reason = $3, updated_at = $4
		WHERE id = $5
	`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, operatorID, now, rejectReason, now, id)
	if err != nil {
		return err
	}

	// Refund the amount to member's balance
	refundQuery := fmt.Sprintf(`UPDATE %s.members SET brokerage_price = brokerage_price + $1 WHERE id = $2`, schema)
	s.db.Pool().Exec(ctx, refundQuery, amount, promoterID)

	return nil
}

// PayWithdraw 确认打款
func (s *FinanceWithdrawService) PayWithdraw(ctx context.Context, tenantID, id, operatorID, paymentProof string) error {
	schema := database.GetSchemaName(tenantID)

	// Check status
	var status string
	checkQuery := fmt.Sprintf(`SELECT status FROM %s.finance_withdraws WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, id).Scan(&status)
	if err != nil {
		return fmt.Errorf("提现记录不存在")
	}
	if status != "approved" {
		return fmt.Errorf("只能对已通过的记录进行打款")
	}

	now := time.Now()
	updateQuery := fmt.Sprintf(`
		UPDATE %s.finance_withdraws 
		SET status = 'paid', paid_at = $1, payment_proof = $2, updated_at = $3
		WHERE id = $4
	`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, now, paymentProof, now, id)
	return err
}

// BatchApprove 批量审核通过
func (s *FinanceWithdrawService) BatchApprove(ctx context.Context, tenantID string, ids []string, operatorID string) (successCount, failedCount int, failedIDs []string, totalAmount decimal.Decimal) {
	totalAmount = decimal.Zero
	for _, id := range ids {
		err := s.ApproveWithdraw(ctx, tenantID, id, operatorID, "批量审核通过")
		if err != nil {
			failedCount++
			failedIDs = append(failedIDs, id)
		} else {
			successCount++
			// Get amount
			w, err := s.GetWithdrawByID(ctx, tenantID, id)
			if err == nil {
				totalAmount = totalAmount.Add(w.Amount)
			}
		}
	}
	return
}

// GetStatistics 获取统计数据
func (s *FinanceWithdrawService) GetStatistics(ctx context.Context, tenantID string) (*WithdrawStatistics, error) {
	schema := database.GetSchemaName(tenantID)

	stats := &WithdrawStatistics{}

	// Total
	totalQuery := fmt.Sprintf(`SELECT COALESCE(COUNT(*), 0), COALESCE(SUM(amount), 0) FROM %s.finance_withdraws`, schema)
	s.db.Pool().QueryRow(ctx, totalQuery).Scan(&stats.TotalCount, &stats.TotalAmount)

	// Pending
	pendingQuery := fmt.Sprintf(`SELECT COALESCE(COUNT(*), 0), COALESCE(SUM(amount), 0) FROM %s.finance_withdraws WHERE status = 'pending'`, schema)
	s.db.Pool().QueryRow(ctx, pendingQuery).Scan(&stats.PendingCount, &stats.PendingAmount)

	// Approved
	approvedQuery := fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.finance_withdraws WHERE status = 'approved'`, schema)
	s.db.Pool().QueryRow(ctx, approvedQuery).Scan(&stats.ApprovedAmount)

	// Rejected
	rejectedQuery := fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.finance_withdraws WHERE status = 'rejected'`, schema)
	s.db.Pool().QueryRow(ctx, rejectedQuery).Scan(&stats.RejectedAmount)

	// Paid
	paidQuery := fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.finance_withdraws WHERE status = 'paid'`, schema)
	s.db.Pool().QueryRow(ctx, paidQuery).Scan(&stats.PaidAmount)

	return stats, nil
}

// ExportWithdraws 导出提现记录
func (s *FinanceWithdrawService) ExportWithdraws(ctx context.Context, tenantID, status, keyword, startDate, endDate string) ([]*FinanceWithdraw, error) {
	schema := database.GetSchemaName(tenantID)

	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if status != "" {
		where += fmt.Sprintf(" AND w.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	if keyword != "" {
		where += fmt.Sprintf(" AND (m.nickname ILIKE $%d OR m.phone ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+keyword+"%")
		argIndex++
	}
	if startDate != "" {
		where += fmt.Sprintf(" AND w.created_at >= $%d", argIndex)
		args = append(args, startDate)
		argIndex++
	}
	if endDate != "" {
		where += fmt.Sprintf(" AND w.created_at <= $%d::date + interval '1 day'", argIndex)
		args = append(args, endDate)
		argIndex++
	}

	query := fmt.Sprintf(`
		SELECT w.id, w.promoter_id, COALESCE(m.nickname, ''), COALESCE(m.phone, ''), COALESCE(m.avatar, ''),
			w.amount, w.status, COALESCE(w.remark, ''), COALESCE(w.reject_reason, ''), COALESCE(w.payment_proof, ''),
			COALESCE(w.reviewed_by, ''), w.reviewed_at, w.paid_at, w.created_at
		FROM %s.finance_withdraws w
		LEFT JOIN %s.members m ON w.promoter_id = m.id
		%s
		ORDER BY w.created_at DESC
		LIMIT 10000
	`, schema, schema, where)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*FinanceWithdraw
	for rows.Next() {
		var w FinanceWithdraw
		if err := rows.Scan(&w.ID, &w.PromoterID, &w.PromoterName, &w.PromoterPhone, &w.PromoterAvatar,
			&w.Amount, &w.Status, &w.Remark, &w.RejectReason, &w.PaymentProof,
			&w.ReviewedBy, &w.ReviewedAt, &w.PaidAt, &w.CreatedAt); err != nil {
			continue
		}
		w.StatusName = getStatusName(w.Status)
		list = append(list, &w)
	}

	return list, nil
}

// CreateWithdraw 创建提现申请（供用户端调用）
func (s *FinanceWithdrawService) CreateWithdraw(ctx context.Context, tenantID, promoterID string, amount decimal.Decimal) (*FinanceWithdraw, error) {
	schema := database.GetSchemaName(tenantID)

	// Check balance
	var balance decimal.Decimal
	balanceQuery := fmt.Sprintf(`SELECT COALESCE(brokerage_price, 0) FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, balanceQuery, promoterID).Scan(&balance)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}
	if balance.LessThan(amount) {
		return nil, fmt.Errorf("余额不足")
	}

	// Deduct balance
	deductQuery := fmt.Sprintf(`UPDATE %s.members SET brokerage_price = brokerage_price - $1 WHERE id = $2`, schema)
	_, err = s.db.Pool().Exec(ctx, deductQuery, amount, promoterID)
	if err != nil {
		return nil, err
	}

	// Create withdraw record
	id := uuid.New().String()
	now := time.Now()
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.finance_withdraws (id, promoter_id, amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, 'pending', $4, $5)
	`, schema)
	_, err = s.db.Pool().Exec(ctx, insertQuery, id, promoterID, amount, now, now)
	if err != nil {
		// Rollback balance
		s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.members SET brokerage_price = brokerage_price + $1 WHERE id = $2`, schema), amount, promoterID)
		return nil, err
	}

	return s.GetWithdrawByID(ctx, tenantID, id)
}
