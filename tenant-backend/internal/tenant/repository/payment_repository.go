package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// PaymentRepository handles payment data operations
type PaymentRepository struct {
	db *database.PostgresPool
}

// NewPaymentRepository creates a new PaymentRepository
func NewPaymentRepository(db *database.PostgresPool) *PaymentRepository {
	return &PaymentRepository{db: db}
}

// getSchemaName returns the schema name for a tenant
// Note: If tenantID already starts with "tenant_", use it directly
func (r *PaymentRepository) getSchemaName(tenantID string) string {
	if len(tenantID) > 7 && tenantID[:7] == "tenant_" {
		return tenantID
	}
	return database.GetSchemaName(tenantID)
}

// Create creates a new payment record
func (r *PaymentRepository) Create(ctx context.Context, tenantID string, payment *models.PaymentRecord) error {
	if payment.ID == "" {
		payment.ID = uuid.New().String()
	}
	payment.CreatedAt = time.Now()
	payment.UpdatedAt = time.Now()

	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.payment_records (
			id, order_id, order_no, amount, original_amount, actual_amount, random_cents,
			payment_method, status, open_id, prepay_id, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		payment.ID, payment.OrderID, payment.OrderNo, payment.Amount,
		payment.OriginalAmount, payment.ActualAmount, payment.RandomCents,
		payment.PaymentMethod, payment.Status, payment.OpenID, payment.PrepayID,
		payment.CreatedAt, payment.UpdatedAt,
	)
	return err
}

// GetByID gets a payment record by ID
func (r *PaymentRepository) GetByID(ctx context.Context, tenantID, id string) (*models.PaymentRecord, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, order_no, amount, 
			COALESCE(original_amount, 0), COALESCE(actual_amount, 0), COALESCE(random_cents, 0),
			payment_method, status, transaction_id, open_id, prepay_id, error_msg, paid_at, 
			created_at, updated_at
		FROM %s.payment_records
		WHERE id = $1
	`, schemaName)

	payment := &models.PaymentRecord{}
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&payment.ID, &payment.OrderID, &payment.OrderNo, &payment.Amount,
		&payment.OriginalAmount, &payment.ActualAmount, &payment.RandomCents,
		&payment.PaymentMethod, &payment.Status, &payment.TransactionID,
		&payment.OpenID, &payment.PrepayID, &payment.ErrorMsg, &payment.PaidAt,
		&payment.CreatedAt, &payment.UpdatedAt,
	)
	return payment, err
}

// GetByOrderID gets a payment record by order ID
func (r *PaymentRepository) GetByOrderID(ctx context.Context, tenantID, orderID string) (*models.PaymentRecord, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, order_no, amount, 
			COALESCE(original_amount, 0), COALESCE(actual_amount, 0), COALESCE(random_cents, 0),
			payment_method, status,
			COALESCE(transaction_id, ''), COALESCE(open_id, ''), COALESCE(prepay_id, ''), 
			COALESCE(error_msg, ''), paid_at, created_at, updated_at
		FROM %s.payment_records
		WHERE order_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, schemaName)

	payment := &models.PaymentRecord{}
	err := r.db.Pool().QueryRow(ctx, query, orderID).Scan(
		&payment.ID, &payment.OrderID, &payment.OrderNo, &payment.Amount,
		&payment.OriginalAmount, &payment.ActualAmount, &payment.RandomCents,
		&payment.PaymentMethod, &payment.Status, &payment.TransactionID,
		&payment.OpenID, &payment.PrepayID, &payment.ErrorMsg, &payment.PaidAt,
		&payment.CreatedAt, &payment.UpdatedAt,
	)
	return payment, err
}

// UpdatePrepayID updates the prepay_id for a payment
func (r *PaymentRepository) UpdatePrepayID(ctx context.Context, tenantID, id, prepayID string) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.payment_records SET prepay_id = $1, updated_at = $2 WHERE id = $3
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, prepayID, time.Now(), id)
	return err
}

// UpdatePaymentSuccess updates payment record on successful payment
func (r *PaymentRepository) UpdatePaymentSuccess(ctx context.Context, tenantID, id, transactionID string) error {
	now := time.Now()
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.payment_records 
		SET status = $1, transaction_id = $2, paid_at = $3, updated_at = $4
		WHERE id = $5
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, models.PaymentStatusSuccess, transactionID, now, now, id)
	return err
}

// UpdatePaymentFailed updates payment record on failed payment
func (r *PaymentRepository) UpdatePaymentFailed(ctx context.Context, tenantID, id, errorMsg string) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.payment_records 
		SET status = $1, error_msg = $2, updated_at = $3
		WHERE id = $4
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, models.PaymentStatusFailed, errorMsg, time.Now(), id)
	return err
}

// GetByPrepayID gets a payment record by prepay_id (used for Huifu hf_seq_id lookup)
func (r *PaymentRepository) GetByPrepayID(ctx context.Context, tenantID, prepayID string) (*models.PaymentRecord, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, order_no, amount, 
			COALESCE(original_amount, 0), COALESCE(actual_amount, 0), COALESCE(random_cents, 0),
			payment_method, status,
			COALESCE(transaction_id, ''), COALESCE(open_id, ''), COALESCE(prepay_id, ''), 
			COALESCE(error_msg, ''), paid_at, created_at, updated_at,
			COALESCE(merchant_account_id, '')
		FROM %s.payment_records
		WHERE prepay_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, schemaName)

	payment := &models.PaymentRecord{}
	var merchantAccountID string
	err := r.db.Pool().QueryRow(ctx, query, prepayID).Scan(
		&payment.ID, &payment.OrderID, &payment.OrderNo, &payment.Amount,
		&payment.OriginalAmount, &payment.ActualAmount, &payment.RandomCents,
		&payment.PaymentMethod, &payment.Status, &payment.TransactionID,
		&payment.OpenID, &payment.PrepayID, &payment.ErrorMsg, &payment.PaidAt,
		&payment.CreatedAt, &payment.UpdatedAt, &merchantAccountID,
	)
	if err != nil {
		return nil, err
	}
	return payment, nil
}

// UpdateMerchantAccountID updates the merchant account ID for a payment record
// Requirements 3.2: Record which merchant account was used for the transaction
func (r *PaymentRepository) UpdateMerchantAccountID(ctx context.Context, tenantID, id, merchantAccountID string) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.payment_records 
		SET merchant_account_id = $1, updated_at = $2
		WHERE id = $3
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, merchantAccountID, time.Now(), id)
	return err
}

// UpdateClientIP updates the client IP for a payment record
// Requirements 3.2: Record client IP for risk control
func (r *PaymentRepository) UpdateClientIP(ctx context.Context, tenantID, id, clientIP string) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.payment_records 
		SET client_ip = $1, updated_at = $2
		WHERE id = $3
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, clientIP, time.Now(), id)
	return err
}

// UpdateRiskCheckResult updates the risk check result for a payment record
// Requirements 3.2: Record risk check result
func (r *PaymentRepository) UpdateRiskCheckResult(ctx context.Context, tenantID, id string, riskCheckResult interface{}) error {
	schemaName := r.getSchemaName(tenantID)

	// Convert risk check result to JSON
	riskJSON, err := json.Marshal(riskCheckResult)
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		UPDATE %s.payment_records 
		SET risk_check_result = $1, updated_at = $2
		WHERE id = $3
	`, schemaName)
	_, err = r.db.Pool().Exec(ctx, query, riskJSON, time.Now(), id)
	return err
}

// GetByMerchantAccountID gets payment records by merchant account ID
// Requirements 5.1: Find payments by merchant for refund processing
func (r *PaymentRepository) GetByMerchantAccountID(ctx context.Context, tenantID, merchantAccountID string, limit int) ([]*models.PaymentRecord, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, order_no, amount, 
			COALESCE(original_amount, 0), COALESCE(actual_amount, 0), COALESCE(random_cents, 0),
			payment_method, status,
			COALESCE(transaction_id, ''), COALESCE(open_id, ''), COALESCE(prepay_id, ''), 
			COALESCE(error_msg, ''), paid_at, created_at, updated_at,
			COALESCE(merchant_account_id, '')
		FROM %s.payment_records
		WHERE merchant_account_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query, merchantAccountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*models.PaymentRecord
	for rows.Next() {
		payment := &models.PaymentRecord{}
		var merchantAccountID string
		err := rows.Scan(
			&payment.ID, &payment.OrderID, &payment.OrderNo, &payment.Amount,
			&payment.OriginalAmount, &payment.ActualAmount, &payment.RandomCents,
			&payment.PaymentMethod, &payment.Status, &payment.TransactionID,
			&payment.OpenID, &payment.PrepayID, &payment.ErrorMsg, &payment.PaidAt,
			&payment.CreatedAt, &payment.UpdatedAt, &merchantAccountID,
		)
		if err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}

	return payments, nil
}

// CreateRefund creates a refund record
func (r *PaymentRepository) CreateRefund(ctx context.Context, tenantID string, refund *models.RefundRecord) error {
	if refund.ID == "" {
		refund.ID = uuid.New().String()
	}
	refund.CreatedAt = time.Now()

	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.refund_records (
			id, order_id, payment_id, amount, reason, status, operator, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		refund.ID, refund.OrderID, refund.PaymentID, refund.Amount,
		refund.Reason, refund.Status, refund.Operator, refund.CreatedAt,
	)
	return err
}

// UpdateRefundSuccess updates refund record on successful refund
func (r *PaymentRepository) UpdateRefundSuccess(ctx context.Context, tenantID, id, refundID string) error {
	now := time.Now()
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.refund_records 
		SET status = $1, refund_id = $2, refunded_at = $3
		WHERE id = $4
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, models.PaymentStatusRefunded, refundID, now, id)
	return err
}

// GetRefundsByOrderID gets refund records by order ID
func (r *PaymentRepository) GetRefundsByOrderID(ctx context.Context, tenantID, orderID string) ([]*models.RefundRecord, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, payment_id, amount, reason, status, 
			COALESCE(refund_id, ''), COALESCE(error_msg, ''), operator, refunded_at, created_at
		FROM %s.refund_records
		WHERE order_id = $1
		ORDER BY created_at DESC
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refunds []*models.RefundRecord
	for rows.Next() {
		refund := &models.RefundRecord{}
		err := rows.Scan(
			&refund.ID, &refund.OrderID, &refund.PaymentID, &refund.Amount,
			&refund.Reason, &refund.Status, &refund.RefundID, &refund.ErrorMsg,
			&refund.Operator, &refund.RefundedAt, &refund.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		refunds = append(refunds, refund)
	}

	return refunds, nil
}

// GetByOrderIDWithMerchant gets a payment record by order ID including merchant account ID
// Requirements 5.1, 5.2: Get payment record with merchant info for refund processing
func (r *PaymentRepository) GetByOrderIDWithMerchant(ctx context.Context, tenantID, orderID string) (*models.PaymentRecord, string, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, order_no, amount, 
			COALESCE(original_amount, 0), COALESCE(actual_amount, 0), COALESCE(random_cents, 0),
			payment_method, status,
			COALESCE(transaction_id, ''), COALESCE(open_id, ''), COALESCE(prepay_id, ''), 
			COALESCE(error_msg, ''), paid_at, created_at, updated_at,
			COALESCE(merchant_account_id, '')
		FROM %s.payment_records
		WHERE order_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, schemaName)

	payment := &models.PaymentRecord{}
	var merchantAccountID string
	err := r.db.Pool().QueryRow(ctx, query, orderID).Scan(
		&payment.ID, &payment.OrderID, &payment.OrderNo, &payment.Amount,
		&payment.OriginalAmount, &payment.ActualAmount, &payment.RandomCents,
		&payment.PaymentMethod, &payment.Status, &payment.TransactionID,
		&payment.OpenID, &payment.PrepayID, &payment.ErrorMsg, &payment.PaidAt,
		&payment.CreatedAt, &payment.UpdatedAt, &merchantAccountID,
	)
	if err != nil {
		return nil, "", err
	}
	return payment, merchantAccountID, nil
}

// GetByOrderNo gets a payment record by order number
// Requirements 4.1, 4.4: Get payment record for callback processing
func (r *PaymentRepository) GetByOrderNo(ctx context.Context, tenantID, orderNo string) (*models.PaymentRecord, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, order_no, amount, 
			COALESCE(original_amount, 0), COALESCE(actual_amount, 0), COALESCE(random_cents, 0),
			payment_method, status,
			COALESCE(transaction_id, ''), COALESCE(open_id, ''), COALESCE(prepay_id, ''), 
			COALESCE(error_msg, ''), paid_at, created_at, updated_at,
			COALESCE(merchant_account_id, '')
		FROM %s.payment_records
		WHERE order_no = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, schemaName)

	payment := &models.PaymentRecord{}
	var merchantAccountID string
	err := r.db.Pool().QueryRow(ctx, query, orderNo).Scan(
		&payment.ID, &payment.OrderID, &payment.OrderNo, &payment.Amount,
		&payment.OriginalAmount, &payment.ActualAmount, &payment.RandomCents,
		&payment.PaymentMethod, &payment.Status, &payment.TransactionID,
		&payment.OpenID, &payment.PrepayID, &payment.ErrorMsg, &payment.PaidAt,
		&payment.CreatedAt, &payment.UpdatedAt, &merchantAccountID,
	)
	if err != nil {
		return nil, err
	}
	// Store merchant account ID in a way that can be retrieved
	// We'll add this to the PaymentRecord struct or use a separate method
	return payment, nil
}

// GetByOrderNoWithMerchant gets a payment record by order number including merchant account ID
// Requirements 4.1, 4.4: Get payment record with merchant info for callback processing
func (r *PaymentRepository) GetByOrderNoWithMerchant(ctx context.Context, tenantID, orderNo string) (*models.PaymentRecord, string, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, order_no, amount, 
			COALESCE(original_amount, 0), COALESCE(actual_amount, 0), COALESCE(random_cents, 0),
			payment_method, status,
			COALESCE(transaction_id, ''), COALESCE(open_id, ''), COALESCE(prepay_id, ''), 
			COALESCE(error_msg, ''), paid_at, created_at, updated_at,
			COALESCE(merchant_account_id, '')
		FROM %s.payment_records
		WHERE order_no = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, schemaName)

	payment := &models.PaymentRecord{}
	var merchantAccountID string
	err := r.db.Pool().QueryRow(ctx, query, orderNo).Scan(
		&payment.ID, &payment.OrderID, &payment.OrderNo, &payment.Amount,
		&payment.OriginalAmount, &payment.ActualAmount, &payment.RandomCents,
		&payment.PaymentMethod, &payment.Status, &payment.TransactionID,
		&payment.OpenID, &payment.PrepayID, &payment.ErrorMsg, &payment.PaidAt,
		&payment.CreatedAt, &payment.UpdatedAt, &merchantAccountID,
	)
	if err != nil {
		return nil, "", err
	}
	return payment, merchantAccountID, nil
}
