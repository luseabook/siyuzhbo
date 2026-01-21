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

// CapitalFlow represents a capital flow record
type CapitalFlow struct {
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	TradingType   string          `json:"trading_type"`
	Amount        decimal.Decimal `json:"amount"`
	BeforeBalance decimal.Decimal `json:"before_balance"`
	AfterBalance  decimal.Decimal `json:"after_balance"`
	OrderID       *string         `json:"order_id,omitempty"`
	OrderNo       *string         `json:"order_no,omitempty"`
	UserID        *string         `json:"user_id,omitempty"`
	UserName      *string         `json:"user_name,omitempty"`
	RelatedID     *string         `json:"related_id,omitempty"`
	Mark          *string         `json:"mark,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

// CapitalFlowFilter represents filter options for capital flows
type CapitalFlowFilter struct {
	Type        string `json:"type"`
	TradingType string `json:"trading_type"`
	Keyword     string `json:"keyword"`
	OrderNo     string `json:"order_no"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
}

// CapitalFlowListResponse represents the response for capital flow list
type CapitalFlowListResponse struct {
	Items      []CapitalFlow `json:"items"`
	Total      int           `json:"total"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
	TotalPages int           `json:"total_pages"`
}

// CapitalFlowStatistics represents capital flow statistics
type CapitalFlowStatistics struct {
	TotalIncome       decimal.Decimal `json:"total_income"`
	TotalExpense      decimal.Decimal `json:"total_expense"`
	TodayIncome       decimal.Decimal `json:"today_income"`
	TodayExpense      decimal.Decimal `json:"today_expense"`
	CurrentBalance    decimal.Decimal `json:"current_balance"`
	OrderIncome       decimal.Decimal `json:"order_income"`
	RefundExpense     decimal.Decimal `json:"refund_expense"`
	CommissionExpense decimal.Decimal `json:"commission_expense"`
	WithdrawExpense   decimal.Decimal `json:"withdraw_expense"`
}


// FinanceCommissionRecord represents a commission record for finance
type FinanceCommissionRecord struct {
	ID               string          `json:"id"`
	OrderID          string          `json:"order_id"`
	OrderNo          string          `json:"order_no"`
	PromoterID       string          `json:"promoter_id"`
	PromoterName     string          `json:"promoter_name"`
	Level            int             `json:"level"`
	OrderAmount      decimal.Decimal `json:"order_amount"`
	CommissionRate   decimal.Decimal `json:"commission_rate"`
	CommissionAmount decimal.Decimal `json:"commission_amount"`
	Status           string          `json:"status"`
	SettledAt        *time.Time      `json:"settled_at,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
}

// CommissionFilter represents filter options for commissions
type CommissionFilter struct {
	PromoterID string `json:"promoter_id"`
	OrderID    string `json:"order_id"`
	OrderNo    string `json:"order_no"`
	Status     string `json:"status"`
	Level      int    `json:"level"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

// CommissionStatistics represents commission statistics
type CommissionStatistics struct {
	TotalCommission   decimal.Decimal `json:"total_commission"`
	PendingCommission decimal.Decimal `json:"pending_commission"`
	SettledCommission decimal.Decimal `json:"settled_commission"`
	WithdrawnAmount   decimal.Decimal `json:"withdrawn_amount"`
	RollbackAmount    decimal.Decimal `json:"rollback_amount"`
	TotalOrders       int             `json:"total_orders"`
}

// CommissionListResponse represents the response for commission list
type CommissionListResponse struct {
	List  []FinanceCommissionRecord   `json:"list"`
	Total int                         `json:"total"`
	Stats CommissionStatistics        `json:"stats"`
}

// Withdraw represents a withdraw record
type Withdraw struct {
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
	ReviewedAt     *time.Time      `json:"reviewed_at,omitempty"`
	PaidAt         *time.Time      `json:"paid_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

// WithdrawFilter represents filter options for withdraws
type WithdrawFilter struct {
	PromoterID string `json:"promoter_id"`
	Status     string `json:"status"`
	Keyword    string `json:"keyword"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

// FinanceWithdrawStatistics represents withdraw statistics for finance
type FinanceWithdrawStatistics struct {
	TotalAmount    decimal.Decimal `json:"total_amount"`
	PendingAmount  decimal.Decimal `json:"pending_amount"`
	ApprovedAmount decimal.Decimal `json:"approved_amount"`
	RejectedAmount decimal.Decimal `json:"rejected_amount"`
	PaidAmount     decimal.Decimal `json:"paid_amount"`
	TotalCount     int             `json:"total_count"`
	PendingCount   int             `json:"pending_count"`
}

// WithdrawListResponse represents the response for withdraw list
type WithdrawListResponse struct {
	List  []Withdraw                `json:"list"`
	Total int                       `json:"total"`
	Stats FinanceWithdrawStatistics `json:"stats"`
}

// FinanceService handles finance business logic
type FinanceService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewFinanceService creates a new finance service
func NewFinanceService(db *database.PostgresPool, log *logger.Logger) *FinanceService {
	return &FinanceService{db: db, log: log}
}


// GetCapitalFlowList returns a list of capital flows
func (s *FinanceService) GetCapitalFlowList(ctx context.Context, tenantSchema string, filter CapitalFlowFilter) (*CapitalFlowListResponse, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	// Build query
	baseQuery := fmt.Sprintf(`FROM %s.capital_flows WHERE 1=1`, tenantSchema)
	args := []interface{}{}
	argIndex := 1

	if filter.Type != "" {
		baseQuery += fmt.Sprintf(` AND type = $%d`, argIndex)
		args = append(args, filter.Type)
		argIndex++
	}
	if filter.TradingType != "" {
		baseQuery += fmt.Sprintf(` AND trading_type = $%d`, argIndex)
		args = append(args, filter.TradingType)
		argIndex++
	}
	if filter.OrderNo != "" {
		baseQuery += fmt.Sprintf(` AND order_no ILIKE $%d`, argIndex)
		args = append(args, "%"+filter.OrderNo+"%")
		argIndex++
	}
	if filter.StartDate != "" {
		baseQuery += fmt.Sprintf(` AND created_at >= $%d`, argIndex)
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != "" {
		baseQuery += fmt.Sprintf(` AND created_at <= $%d`, argIndex)
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}

	// Count total
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count capital flows: %w", err)
	}

	// Get items
	offset := (filter.Page - 1) * filter.PageSize
	listQuery := fmt.Sprintf(`SELECT id, type, trading_type, amount, before_balance, after_balance, 
		order_id, order_no, user_id, user_name, related_id, mark, created_at %s 
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, baseQuery, argIndex, argIndex+1)
	args = append(args, filter.PageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query capital flows: %w", err)
	}
	defer rows.Close()

	items := []CapitalFlow{}
	for rows.Next() {
		var item CapitalFlow
		err := rows.Scan(&item.ID, &item.Type, &item.TradingType, &item.Amount, &item.BeforeBalance,
			&item.AfterBalance, &item.OrderID, &item.OrderNo, &item.UserID, &item.UserName,
			&item.RelatedID, &item.Mark, &item.CreatedAt)
		if err != nil {
			continue
		}
		items = append(items, item)
	}

	totalPages := (total + filter.PageSize - 1) / filter.PageSize

	return &CapitalFlowListResponse{
		Items:      items,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetCapitalFlowStatistics returns capital flow statistics
func (s *FinanceService) GetCapitalFlowStatistics(ctx context.Context, tenantSchema string) (*CapitalFlowStatistics, error) {
	stats := &CapitalFlowStatistics{}
	today := time.Now().Format("2006-01-02")

	// Total income
	query := fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.capital_flows WHERE type = 'income'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.TotalIncome)

	// Total expense
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.capital_flows WHERE type = 'expense'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.TotalExpense)

	// Today income
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.capital_flows WHERE type = 'income' AND DATE(created_at) = $1`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query, today).Scan(&stats.TodayIncome)

	// Today expense
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.capital_flows WHERE type = 'expense' AND DATE(created_at) = $1`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query, today).Scan(&stats.TodayExpense)

	// Order income
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.capital_flows WHERE trading_type = 'order_income'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.OrderIncome)

	// Refund expense
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.capital_flows WHERE trading_type = 'refund_expense'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.RefundExpense)

	// Commission expense
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.capital_flows WHERE trading_type = 'commission_expense'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.CommissionExpense)

	// Withdraw expense
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.capital_flows WHERE trading_type = 'withdraw_expense'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.WithdrawExpense)

	// Current balance
	stats.CurrentBalance = stats.TotalIncome.Sub(stats.TotalExpense)

	return stats, nil
}


// GetCommissionList returns a list of commissions
func (s *FinanceService) GetCommissionList(ctx context.Context, tenantSchema string, filter CommissionFilter) (*CommissionListResponse, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	// Build query
	baseQuery := fmt.Sprintf(`FROM %s.commissions WHERE 1=1`, tenantSchema)
	args := []interface{}{}
	argIndex := 1

	if filter.PromoterID != "" {
		baseQuery += fmt.Sprintf(` AND promoter_id = $%d`, argIndex)
		args = append(args, filter.PromoterID)
		argIndex++
	}
	if filter.OrderID != "" {
		baseQuery += fmt.Sprintf(` AND order_id = $%d`, argIndex)
		args = append(args, filter.OrderID)
		argIndex++
	}
	if filter.Status != "" {
		baseQuery += fmt.Sprintf(` AND status = $%d`, argIndex)
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Level > 0 {
		baseQuery += fmt.Sprintf(` AND level = $%d`, argIndex)
		args = append(args, filter.Level)
		argIndex++
	}
	if filter.StartDate != "" {
		baseQuery += fmt.Sprintf(` AND created_at >= $%d`, argIndex)
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != "" {
		baseQuery += fmt.Sprintf(` AND created_at <= $%d`, argIndex)
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}

	// Count total
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count commissions: %w", err)
	}

	// Get items
	offset := (filter.Page - 1) * filter.PageSize
	listQuery := fmt.Sprintf(`SELECT id, order_id, COALESCE(order_no, ''), promoter_id, COALESCE(promoter_name, ''), 
		level, COALESCE(order_amount, 0), COALESCE(commission_rate, 0), amount, status, settled_at, created_at %s 
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, baseQuery, argIndex, argIndex+1)
	args = append(args, filter.PageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query commissions: %w", err)
	}
	defer rows.Close()

	items := []FinanceCommissionRecord{}
	for rows.Next() {
		var item FinanceCommissionRecord
		err := rows.Scan(&item.ID, &item.OrderID, &item.OrderNo, &item.PromoterID, &item.PromoterName,
			&item.Level, &item.OrderAmount, &item.CommissionRate, &item.CommissionAmount, &item.Status,
			&item.SettledAt, &item.CreatedAt)
		if err != nil {
			continue
		}
		items = append(items, item)
	}

	// Get statistics
	stats, _ := s.GetCommissionStatistics(ctx, tenantSchema, filter.PromoterID)

	return &CommissionListResponse{
		List:  items,
		Total: total,
		Stats: *stats,
	}, nil
}

// GetCommissionStatistics returns commission statistics
func (s *FinanceService) GetCommissionStatistics(ctx context.Context, tenantSchema string, promoterID string) (*CommissionStatistics, error) {
	stats := &CommissionStatistics{}

	baseWhere := ""
	args := []interface{}{}
	if promoterID != "" {
		baseWhere = " AND promoter_id = $1"
		args = append(args, promoterID)
	}

	// Total commission
	query := fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.commissions WHERE 1=1%s`, tenantSchema, baseWhere)
	s.db.Pool().QueryRow(ctx, query, args...).Scan(&stats.TotalCommission)

	// Pending commission
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.commissions WHERE status = 'pending'%s`, tenantSchema, baseWhere)
	s.db.Pool().QueryRow(ctx, query, args...).Scan(&stats.PendingCommission)

	// Settled commission
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.commissions WHERE status = 'settled'%s`, tenantSchema, baseWhere)
	s.db.Pool().QueryRow(ctx, query, args...).Scan(&stats.SettledCommission)

	// Withdrawn amount
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.commissions WHERE status = 'withdrawn'%s`, tenantSchema, baseWhere)
	s.db.Pool().QueryRow(ctx, query, args...).Scan(&stats.WithdrawnAmount)

	// Rollback amount
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.commissions WHERE status = 'rollback'%s`, tenantSchema, baseWhere)
	s.db.Pool().QueryRow(ctx, query, args...).Scan(&stats.RollbackAmount)

	// Total orders
	query = fmt.Sprintf(`SELECT COUNT(DISTINCT order_id) FROM %s.commissions WHERE 1=1%s`, tenantSchema, baseWhere)
	s.db.Pool().QueryRow(ctx, query, args...).Scan(&stats.TotalOrders)

	return stats, nil
}

// SettleCommission settles a commission
func (s *FinanceService) SettleCommission(ctx context.Context, tenantSchema string, id string) error {
	query := fmt.Sprintf(`UPDATE %s.commissions SET status = 'settled', settled_at = NOW() WHERE id = $1 AND status = 'pending'`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to settle commission: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("commission not found or already settled")
	}
	return nil
}

// BatchSettleCommissions settles multiple commissions
func (s *FinanceService) BatchSettleCommissions(ctx context.Context, tenantSchema string, ids []string) (int, int, []string, decimal.Decimal) {
	successCount := 0
	failedCount := 0
	failedIDs := []string{}
	totalAmount := decimal.Zero

	for _, id := range ids {
		// Get commission amount
		var amount decimal.Decimal
		query := fmt.Sprintf(`SELECT amount FROM %s.commissions WHERE id = $1 AND status = 'pending'`, tenantSchema)
		err := s.db.Pool().QueryRow(ctx, query, id).Scan(&amount)
		if err != nil {
			failedCount++
			failedIDs = append(failedIDs, id)
			continue
		}

		err = s.SettleCommission(ctx, tenantSchema, id)
		if err != nil {
			failedCount++
			failedIDs = append(failedIDs, id)
		} else {
			successCount++
			totalAmount = totalAmount.Add(amount)
		}
	}

	return successCount, failedCount, failedIDs, totalAmount
}


// GetWithdrawList returns a list of withdraws
func (s *FinanceService) GetWithdrawList(ctx context.Context, tenantSchema string, filter WithdrawFilter) (*WithdrawListResponse, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	// Build query
	baseQuery := fmt.Sprintf(`FROM %s.withdraws WHERE 1=1`, tenantSchema)
	args := []interface{}{}
	argIndex := 1

	if filter.PromoterID != "" {
		baseQuery += fmt.Sprintf(` AND promoter_id = $%d`, argIndex)
		args = append(args, filter.PromoterID)
		argIndex++
	}
	if filter.Status != "" {
		baseQuery += fmt.Sprintf(` AND status = $%d`, argIndex)
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Keyword != "" {
		baseQuery += fmt.Sprintf(` AND (promoter_name ILIKE $%d OR promoter_phone ILIKE $%d)`, argIndex, argIndex)
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}
	if filter.StartDate != "" {
		baseQuery += fmt.Sprintf(` AND created_at >= $%d`, argIndex)
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != "" {
		baseQuery += fmt.Sprintf(` AND created_at <= $%d`, argIndex)
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}

	// Count total
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count withdraws: %w", err)
	}

	// Get items
	offset := (filter.Page - 1) * filter.PageSize
	listQuery := fmt.Sprintf(`SELECT id, promoter_id, COALESCE(promoter_name, ''), COALESCE(promoter_phone, ''), 
		COALESCE(promoter_avatar, ''), amount, status, COALESCE(remark, ''), COALESCE(reject_reason, ''), 
		COALESCE(payment_proof, ''), COALESCE(reviewed_by, ''), reviewed_at, paid_at, created_at %s 
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, baseQuery, argIndex, argIndex+1)
	args = append(args, filter.PageSize, offset)

	rows, err := s.db.Pool().Query(ctx, listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query withdraws: %w", err)
	}
	defer rows.Close()

	items := []Withdraw{}
	for rows.Next() {
		var item Withdraw
		err := rows.Scan(&item.ID, &item.PromoterID, &item.PromoterName, &item.PromoterPhone,
			&item.PromoterAvatar, &item.Amount, &item.Status, &item.Remark, &item.RejectReason,
			&item.PaymentProof, &item.ReviewedBy, &item.ReviewedAt, &item.PaidAt, &item.CreatedAt)
		if err != nil {
			continue
		}
		item.StatusName = getWithdrawStatusName(item.Status)
		items = append(items, item)
	}

	// Get statistics
	stats, _ := s.GetWithdrawStatistics(ctx, tenantSchema)

	return &WithdrawListResponse{
		List:  items,
		Total: total,
		Stats: *stats,
	}, nil
}

// GetWithdrawStatistics returns withdraw statistics
func (s *FinanceService) GetWithdrawStatistics(ctx context.Context, tenantSchema string) (*FinanceWithdrawStatistics, error) {
	stats := &FinanceWithdrawStatistics{}

	// Total amount
	query := fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.withdraws`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.TotalAmount)

	// Pending amount
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.withdraws WHERE status = 'pending'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.PendingAmount)

	// Approved amount
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.withdraws WHERE status = 'approved'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.ApprovedAmount)

	// Rejected amount
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.withdraws WHERE status = 'rejected'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.RejectedAmount)

	// Paid amount
	query = fmt.Sprintf(`SELECT COALESCE(SUM(amount), 0) FROM %s.withdraws WHERE status = 'paid'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.PaidAmount)

	// Total count
	query = fmt.Sprintf(`SELECT COUNT(*) FROM %s.withdraws`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.TotalCount)

	// Pending count
	query = fmt.Sprintf(`SELECT COUNT(*) FROM %s.withdraws WHERE status = 'pending'`, tenantSchema)
	s.db.Pool().QueryRow(ctx, query).Scan(&stats.PendingCount)

	return stats, nil
}

// ApproveWithdraw approves a withdraw request
func (s *FinanceService) ApproveWithdraw(ctx context.Context, tenantSchema string, id string, reviewedBy string, remark string) error {
	query := fmt.Sprintf(`UPDATE %s.withdraws SET status = 'approved', reviewed_by = $2, reviewed_at = NOW(), remark = $3, updated_at = NOW() WHERE id = $1 AND status = 'pending'`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, query, id, reviewedBy, remark)
	if err != nil {
		return fmt.Errorf("failed to approve withdraw: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("withdraw not found or already processed")
	}
	return nil
}

// RejectWithdraw rejects a withdraw request
func (s *FinanceService) RejectWithdraw(ctx context.Context, tenantSchema string, id string, reviewedBy string, reason string) error {
	query := fmt.Sprintf(`UPDATE %s.withdraws SET status = 'rejected', reviewed_by = $2, reviewed_at = NOW(), reject_reason = $3, updated_at = NOW() WHERE id = $1 AND status = 'pending'`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, query, id, reviewedBy, reason)
	if err != nil {
		return fmt.Errorf("failed to reject withdraw: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("withdraw not found or already processed")
	}
	return nil
}

// PayWithdraw marks a withdraw as paid
func (s *FinanceService) PayWithdraw(ctx context.Context, tenantSchema string, id string, paymentProof string) error {
	query := fmt.Sprintf(`UPDATE %s.withdraws SET status = 'paid', paid_at = NOW(), payment_proof = $2, updated_at = NOW() WHERE id = $1 AND status = 'approved'`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, query, id, paymentProof)
	if err != nil {
		return fmt.Errorf("failed to pay withdraw: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("withdraw not found or not approved")
	}

	// Create capital flow record
	var amount decimal.Decimal
	var promoterName string
	queryGet := fmt.Sprintf(`SELECT amount, promoter_name FROM %s.withdraws WHERE id = $1`, tenantSchema)
	s.db.Pool().QueryRow(ctx, queryGet, id).Scan(&amount, &promoterName)

	flowID := uuid.New().String()
	insertQuery := fmt.Sprintf(`INSERT INTO %s.capital_flows (id, type, trading_type, amount, before_balance, after_balance, related_id, user_name, mark, created_at) 
		VALUES ($1, 'expense', 'withdraw_expense', $2, 0, 0, $3, $4, '提现打款', NOW())`, tenantSchema)
	s.db.Pool().Exec(ctx, insertQuery, flowID, amount, id, promoterName)

	return nil
}

// BatchApproveWithdraws approves multiple withdraws
func (s *FinanceService) BatchApproveWithdraws(ctx context.Context, tenantSchema string, ids []string, reviewedBy string) (int, int, []string, decimal.Decimal) {
	successCount := 0
	failedCount := 0
	failedIDs := []string{}
	totalAmount := decimal.Zero

	for _, id := range ids {
		// Get withdraw amount
		var amount decimal.Decimal
		query := fmt.Sprintf(`SELECT amount FROM %s.withdraws WHERE id = $1 AND status = 'pending'`, tenantSchema)
		err := s.db.Pool().QueryRow(ctx, query, id).Scan(&amount)
		if err != nil {
			failedCount++
			failedIDs = append(failedIDs, id)
			continue
		}

		err = s.ApproveWithdraw(ctx, tenantSchema, id, reviewedBy, "")
		if err != nil {
			failedCount++
			failedIDs = append(failedIDs, id)
		} else {
			successCount++
			totalAmount = totalAmount.Add(amount)
		}
	}

	return successCount, failedCount, failedIDs, totalAmount
}

func getWithdrawStatusName(status string) string {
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
