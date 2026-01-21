package repository

import (
	"context"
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
func (r *PaymentRepository) getSchemaName(tenantID string) string {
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
			id, order_id, order_no, amount, payment_method, status,
			open_id, prepay_id, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		payment.ID, payment.OrderID, payment.OrderNo, payment.Amount,
		payment.PaymentMethod, payment.Status, payment.OpenID, payment.PrepayID,
		payment.CreatedAt, payment.UpdatedAt,
	)
	return err
}

// GetByID gets a payment record by ID
func (r *PaymentRepository) GetByID(ctx context.Context, tenantID, id string) (*models.PaymentRecord, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, order_no, amount, payment_method, status,
			transaction_id, open_id, prepay_id, error_msg, paid_at, created_at, updated_at
		FROM %s.payment_records
		WHERE id = $1
	`, schemaName)

	payment := &models.PaymentRecord{}
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&payment.ID, &payment.OrderID, &payment.OrderNo, &payment.Amount,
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
		SELECT id, order_id, order_no, amount, payment_method, status,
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
