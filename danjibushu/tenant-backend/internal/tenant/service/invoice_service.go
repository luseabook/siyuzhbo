package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/shopspring/decimal"
)

// Invoice represents an invoice
type Invoice struct {
	ID            string          `json:"id" db:"id"`
	OrderID       string          `json:"order_id" db:"order_id"`
	OrderNo       string          `json:"order_no" db:"order_no"`
	UserID        string          `json:"user_id" db:"user_id"`
	UserName      string          `json:"user_name" db:"user_name"`
	Type          string          `json:"type" db:"type"`     // personal/company
	TitleType     string          `json:"title_type" db:"title_type"` // normal/special
	Title         string          `json:"title" db:"title"`
	TaxNo         string          `json:"tax_no" db:"tax_no"`
	Amount        decimal.Decimal `json:"amount" db:"amount"`
	Email         string          `json:"email" db:"email"`
	Phone         string          `json:"phone" db:"phone"`
	Address       string          `json:"address" db:"address"`
	BankName      string          `json:"bank_name" db:"bank_name"`
	BankAccount   string          `json:"bank_account" db:"bank_account"`
	Status        string          `json:"status" db:"status"` // pending/issued/cancelled
	InvoiceNo     string          `json:"invoice_no" db:"invoice_no"`
	InvoiceURL    string          `json:"invoice_url" db:"invoice_url"`
	Remark        string          `json:"remark" db:"remark"`
	IssuedAt      *time.Time      `json:"issued_at" db:"issued_at"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

// InvoiceFilter represents filter options for listing invoices
type InvoiceFilter struct {
	OrderID   string `query:"order_id"`
	UserID    string `query:"user_id"`
	Status    string `query:"status"`
	Type      string `query:"type"`
	StartDate string `query:"start_date"`
	EndDate   string `query:"end_date"`
	Page      int    `query:"page"`
	PageSize  int    `query:"page_size"`
}

// IssueInvoiceRequest represents request to issue an invoice
type IssueInvoiceRequest struct {
	InvoiceNo  string `json:"invoice_no" validate:"required"`
	InvoiceURL string `json:"invoice_url"`
	Remark     string `json:"remark"`
}

// InvoiceService handles invoice business logic
type InvoiceService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewInvoiceService creates a new invoice service
func NewInvoiceService(db *database.PostgresPool, log *logger.Logger) *InvoiceService {
	return &InvoiceService{db: db, log: log}
}

// List returns a paginated list of invoices
func (s *InvoiceService) List(ctx context.Context, tenantSchema string, filter InvoiceFilter) ([]Invoice, int, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	baseQuery := fmt.Sprintf(`
		SELECT i.id, i.order_id, o.order_no, i.user_id, m.nickname as user_name,
		       i.type, i.title_type, i.title, i.tax_no, i.amount,
		       i.email, i.phone, i.address, i.bank_name, i.bank_account,
		       i.status, i.invoice_no, i.invoice_url, i.remark, i.issued_at, i.created_at
		FROM %s.invoices i
		LEFT JOIN %s.orders o ON i.order_id = o.id
		LEFT JOIN %s.members m ON i.user_id = m.id
		WHERE 1=1
	`, tenantSchema, tenantSchema, tenantSchema)

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.invoices i WHERE 1=1`, tenantSchema)

	args := []interface{}{}
	argIndex := 1

	if filter.OrderID != "" {
		baseQuery += fmt.Sprintf(" AND i.order_id = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND i.order_id = $%d", argIndex)
		args = append(args, filter.OrderID)
		argIndex++
	}

	if filter.UserID != "" {
		baseQuery += fmt.Sprintf(" AND i.user_id = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND i.user_id = $%d", argIndex)
		args = append(args, filter.UserID)
		argIndex++
	}

	if filter.Status != "" {
		baseQuery += fmt.Sprintf(" AND i.status = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND i.status = $%d", argIndex)
		args = append(args, filter.Status)
		argIndex++
	}

	if filter.Type != "" {
		baseQuery += fmt.Sprintf(" AND i.type = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND i.type = $%d", argIndex)
		args = append(args, filter.Type)
		argIndex++
	}

	if filter.StartDate != "" {
		baseQuery += fmt.Sprintf(" AND i.created_at >= $%d", argIndex)
		countQuery += fmt.Sprintf(" AND i.created_at >= $%d", argIndex)
		args = append(args, filter.StartDate)
		argIndex++
	}

	if filter.EndDate != "" {
		baseQuery += fmt.Sprintf(" AND i.created_at <= $%d", argIndex)
		countQuery += fmt.Sprintf(" AND i.created_at <= $%d", argIndex)
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}

	// Get total count
	var total int
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count invoices: %w", err)
	}

	// Add pagination
	offset := (filter.Page - 1) * filter.PageSize
	baseQuery += fmt.Sprintf(" ORDER BY i.created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, filter.PageSize, offset)

	// Execute query
	rows, err := s.db.Pool().Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query invoices: %w", err)
	}
	defer rows.Close()

	var invoices []Invoice
	for rows.Next() {
		var inv Invoice
		err := rows.Scan(
			&inv.ID, &inv.OrderID, &inv.OrderNo, &inv.UserID, &inv.UserName,
			&inv.Type, &inv.TitleType, &inv.Title, &inv.TaxNo, &inv.Amount,
			&inv.Email, &inv.Phone, &inv.Address, &inv.BankName, &inv.BankAccount,
			&inv.Status, &inv.InvoiceNo, &inv.InvoiceURL, &inv.Remark, &inv.IssuedAt, &inv.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan invoice: %w", err)
		}
		invoices = append(invoices, inv)
	}

	return invoices, total, nil
}

// GetByID returns an invoice by ID
func (s *InvoiceService) GetByID(ctx context.Context, tenantSchema string, id string) (*Invoice, error) {
	query := fmt.Sprintf(`
		SELECT i.id, i.order_id, o.order_no, i.user_id, m.nickname as user_name,
		       i.type, i.title_type, i.title, i.tax_no, i.amount,
		       i.email, i.phone, i.address, i.bank_name, i.bank_account,
		       i.status, i.invoice_no, i.invoice_url, i.remark, i.issued_at, i.created_at
		FROM %s.invoices i
		LEFT JOIN %s.orders o ON i.order_id = o.id
		LEFT JOIN %s.members m ON i.user_id = m.id
		WHERE i.id = $1
	`, tenantSchema, tenantSchema, tenantSchema)

	var inv Invoice
	err := s.db.Pool().QueryRow(ctx, query, id).Scan(
		&inv.ID, &inv.OrderID, &inv.OrderNo, &inv.UserID, &inv.UserName,
		&inv.Type, &inv.TitleType, &inv.Title, &inv.TaxNo, &inv.Amount,
		&inv.Email, &inv.Phone, &inv.Address, &inv.BankName, &inv.BankAccount,
		&inv.Status, &inv.InvoiceNo, &inv.InvoiceURL, &inv.Remark, &inv.IssuedAt, &inv.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	return &inv, nil
}

// Issue issues an invoice
func (s *InvoiceService) Issue(ctx context.Context, tenantSchema string, id string, req IssueInvoiceRequest) error {
	query := fmt.Sprintf(`
		UPDATE %s.invoices 
		SET status = 'issued', invoice_no = $2, invoice_url = $3, remark = COALESCE(NULLIF($4, ''), remark), issued_at = NOW()
		WHERE id = $1 AND status = 'pending'
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, query, id, req.InvoiceNo, req.InvoiceURL, req.Remark)
	if err != nil {
		return fmt.Errorf("failed to issue invoice: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("invoice not found or already issued")
	}

	return nil
}

// Cancel cancels an invoice
func (s *InvoiceService) Cancel(ctx context.Context, tenantSchema string, id string, reason string) error {
	query := fmt.Sprintf(`
		UPDATE %s.invoices 
		SET status = 'cancelled', remark = $2
		WHERE id = $1 AND status = 'pending'
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, query, id, reason)
	if err != nil {
		return fmt.Errorf("failed to cancel invoice: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("invoice not found or cannot be cancelled")
	}

	return nil
}

// GetStatistics returns invoice statistics
func (s *InvoiceService) GetStatistics(ctx context.Context, tenantSchema string) (map[string]interface{}, error) {
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total,
			COUNT(CASE WHEN status = 'pending' THEN 1 END) as pending,
			COUNT(CASE WHEN status = 'issued' THEN 1 END) as issued,
			COUNT(CASE WHEN status = 'cancelled' THEN 1 END) as cancelled,
			COALESCE(SUM(CASE WHEN status = 'issued' THEN amount ELSE 0 END), 0) as issued_amount
		FROM %s.invoices
	`, tenantSchema)

	var total, pending, issued, cancelled int
	var issuedAmount decimal.Decimal
	err := s.db.Pool().QueryRow(ctx, query).Scan(&total, &pending, &issued, &cancelled, &issuedAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to get statistics: %w", err)
	}

	return map[string]interface{}{
		"total":         total,
		"pending":       pending,
		"issued":        issued,
		"cancelled":     cancelled,
		"issued_amount": issuedAmount,
	}, nil
}
