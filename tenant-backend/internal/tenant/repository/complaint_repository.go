package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// ComplaintRepository handles complaint data operations
// Requirements: 1.1, 2.1, 13.2, 13.3, 13.4
type ComplaintRepository struct {
	db *database.PostgresPool
}

// NewComplaintRepository creates a new ComplaintRepository
func NewComplaintRepository(db *database.PostgresPool) *ComplaintRepository {
	return &ComplaintRepository{db: db}
}

// getSchemaName returns the schema name for a tenant
func (r *ComplaintRepository) getSchemaName(tenantID string) string {
	if strings.HasPrefix(tenantID, "tenant_") {
		return tenantID
	}
	return database.GetSchemaName(tenantID)
}

// Create creates a new complaint record
// Requirements: 1.1, 2.1
func (r *ComplaintRepository) Create(ctx context.Context, tenantID string, complaint *models.Complaint) error {
	schemaName := r.getSchemaName(tenantID)
	if complaint.ID == "" {
		complaint.ID = uuid.New().String()
	}
	complaint.CreatedAt = time.Now()
	complaint.UpdatedAt = time.Now()

	// Calculate SLA deadline (24 hours from complaint time)
	if complaint.SLADeadline == nil {
		slaDeadline := complaint.ComplaintTime.Add(24 * time.Hour)
		complaint.SLADeadline = &slaDeadline
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.complaints (
			id, complaint_id, complaint_time, complaint_detail, complaint_state,
			payer_phone, payer_openid, problem_description, complainted_mchid,
			assigned_operator_id, assigned_operator_name, assigned_at,
			first_response_at, sla_deadline, sla_breached, sla_warning_sent,
			completed_at, completed_by, completed_by_name,
			last_synced_at, is_read, read_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22, $23, $24
		)
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		complaint.ID, complaint.ComplaintID, complaint.ComplaintTime, complaint.ComplaintDetail, complaint.ComplaintState,
		complaint.PayerPhone, complaint.PayerOpenID, complaint.ProblemDescription, complaint.ComplaintedMchID,
		nullString(complaint.AssignedOperatorID), nullString(complaint.AssignedOperatorName), complaint.AssignedAt,
		complaint.FirstResponseAt, complaint.SLADeadline, complaint.SLABreached, complaint.SLAWarningSent,
		complaint.CompletedAt, nullString(complaint.CompletedBy), nullString(complaint.CompletedByName),
		complaint.LastSyncedAt, complaint.IsRead, complaint.ReadAt, complaint.CreatedAt, complaint.UpdatedAt,
	)
	return err
}

// Update updates an existing complaint record
// Requirements: 1.1, 2.1
func (r *ComplaintRepository) Update(ctx context.Context, tenantID string, complaint *models.Complaint) error {
	schemaName := r.getSchemaName(tenantID)
	complaint.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.complaints SET
			complaint_detail = $1, complaint_state = $2,
			payer_phone = $3, payer_openid = $4, problem_description = $5, complainted_mchid = $6,
			assigned_operator_id = $7, assigned_operator_name = $8, assigned_at = $9,
			first_response_at = $10, sla_deadline = $11, sla_breached = $12, sla_warning_sent = $13,
			completed_at = $14, completed_by = $15, completed_by_name = $16,
			last_synced_at = $17, is_read = $18, read_at = $19, updated_at = $20
		WHERE id = $21
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		complaint.ComplaintDetail, complaint.ComplaintState,
		complaint.PayerPhone, complaint.PayerOpenID, complaint.ProblemDescription, complaint.ComplaintedMchID,
		nullString(complaint.AssignedOperatorID), nullString(complaint.AssignedOperatorName), complaint.AssignedAt,
		complaint.FirstResponseAt, complaint.SLADeadline, complaint.SLABreached, complaint.SLAWarningSent,
		complaint.CompletedAt, nullString(complaint.CompletedBy), nullString(complaint.CompletedByName),
		complaint.LastSyncedAt, complaint.IsRead, complaint.ReadAt, complaint.UpdatedAt,
		complaint.ID,
	)
	return err
}

// GetByID gets a complaint by internal ID
// Requirements: 1.1, 2.1
func (r *ComplaintRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Complaint, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, complaint_id, complaint_time, COALESCE(complaint_detail, ''), complaint_state,
			COALESCE(payer_phone, ''), COALESCE(payer_openid, ''), COALESCE(problem_description, ''), COALESCE(complainted_mchid, ''),
			COALESCE(assigned_operator_id, ''), COALESCE(assigned_operator_name, ''), assigned_at,
			first_response_at, sla_deadline, sla_breached, sla_warning_sent,
			completed_at, COALESCE(completed_by, ''), COALESCE(completed_by_name, ''),
			last_synced_at, is_read, read_at, created_at, updated_at
		FROM %s.complaints
		WHERE id = $1
	`, schemaName)

	complaint := &models.Complaint{}
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&complaint.ID, &complaint.ComplaintID, &complaint.ComplaintTime, &complaint.ComplaintDetail, &complaint.ComplaintState,
		&complaint.PayerPhone, &complaint.PayerOpenID, &complaint.ProblemDescription, &complaint.ComplaintedMchID,
		&complaint.AssignedOperatorID, &complaint.AssignedOperatorName, &complaint.AssignedAt,
		&complaint.FirstResponseAt, &complaint.SLADeadline, &complaint.SLABreached, &complaint.SLAWarningSent,
		&complaint.CompletedAt, &complaint.CompletedBy, &complaint.CompletedByName,
		&complaint.LastSyncedAt, &complaint.IsRead, &complaint.ReadAt, &complaint.CreatedAt, &complaint.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Calculate SLA remaining time
	r.calculateSLARemaining(complaint)

	return complaint, nil
}

// GetByComplaintID gets a complaint by WeChat complaint ID
// Requirements: 1.1, 2.1
func (r *ComplaintRepository) GetByComplaintID(ctx context.Context, tenantID, complaintID string) (*models.Complaint, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, complaint_id, complaint_time, COALESCE(complaint_detail, ''), complaint_state,
			COALESCE(payer_phone, ''), COALESCE(payer_openid, ''), COALESCE(problem_description, ''), COALESCE(complainted_mchid, ''),
			COALESCE(assigned_operator_id, ''), COALESCE(assigned_operator_name, ''), assigned_at,
			first_response_at, sla_deadline, sla_breached, sla_warning_sent,
			completed_at, COALESCE(completed_by, ''), COALESCE(completed_by_name, ''),
			last_synced_at, is_read, read_at, created_at, updated_at
		FROM %s.complaints
		WHERE complaint_id = $1
	`, schemaName)

	complaint := &models.Complaint{}
	err := r.db.Pool().QueryRow(ctx, query, complaintID).Scan(
		&complaint.ID, &complaint.ComplaintID, &complaint.ComplaintTime, &complaint.ComplaintDetail, &complaint.ComplaintState,
		&complaint.PayerPhone, &complaint.PayerOpenID, &complaint.ProblemDescription, &complaint.ComplaintedMchID,
		&complaint.AssignedOperatorID, &complaint.AssignedOperatorName, &complaint.AssignedAt,
		&complaint.FirstResponseAt, &complaint.SLADeadline, &complaint.SLABreached, &complaint.SLAWarningSent,
		&complaint.CompletedAt, &complaint.CompletedBy, &complaint.CompletedByName,
		&complaint.LastSyncedAt, &complaint.IsRead, &complaint.ReadAt, &complaint.CreatedAt, &complaint.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Calculate SLA remaining time
	r.calculateSLARemaining(complaint)

	return complaint, nil
}

// List lists complaints with pagination and filtering
// Requirements: 1.1, 1.2, 1.3, 1.6
func (r *ComplaintRepository) List(ctx context.Context, tenantID string, filter *models.ComplaintFilter) (*models.ComplaintListResponse, error) {
	schemaName := r.getSchemaName(tenantID)
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	// Date range filter
	// Requirements: 1.2 - Date range filter (maximum 30 days span)
	if filter.BeginDate != "" {
		conditions = append(conditions, fmt.Sprintf("c.complaint_time >= $%d", argIndex))
		args = append(args, filter.BeginDate+" 00:00:00")
		argIndex++
	}
	if filter.EndDate != "" {
		conditions = append(conditions, fmt.Sprintf("c.complaint_time <= $%d", argIndex))
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}

	// Status filter
	// Requirements: 1.3 - Status filter
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("c.complaint_state = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}

	// Assigned operator filter
	if filter.AssignedOperatorID != "" {
		conditions = append(conditions, fmt.Sprintf("c.assigned_operator_id = $%d", argIndex))
		args = append(args, filter.AssignedOperatorID)
		argIndex++
	}

	// Keyword search (complaint ID or order number)
	// Requirements: 1.6 - Search by complaint ID or order number
	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf(`(
			c.complaint_id LIKE $%d OR 
			EXISTS (SELECT 1 FROM %s.complaint_orders co WHERE co.complaint_id = c.complaint_id AND (co.out_trade_no LIKE $%d OR co.transaction_id LIKE $%d))
		)`, argIndex, schemaName, argIndex, argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.complaints c %s
	`, schemaName, whereClause)

	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	// Pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	// Query complaints
	query := fmt.Sprintf(`
		SELECT c.id, c.complaint_id, c.complaint_time, COALESCE(c.complaint_detail, ''), c.complaint_state,
			COALESCE(c.payer_phone, ''), COALESCE(c.payer_openid, ''), COALESCE(c.problem_description, ''), COALESCE(c.complainted_mchid, ''),
			COALESCE(c.assigned_operator_id, ''), COALESCE(c.assigned_operator_name, ''), c.assigned_at,
			c.first_response_at, c.sla_deadline, c.sla_breached, c.sla_warning_sent,
			c.completed_at, COALESCE(c.completed_by, ''), COALESCE(c.completed_by_name, ''),
			c.last_synced_at, c.is_read, c.read_at, c.created_at, c.updated_at
		FROM %s.complaints c
		%s
		ORDER BY c.complaint_time DESC
		LIMIT $%d OFFSET $%d
	`, schemaName, whereClause, argIndex, argIndex+1)

	args = append(args, perPage, offset)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var complaints []*models.Complaint
	for rows.Next() {
		complaint := &models.Complaint{}
		err := rows.Scan(
			&complaint.ID, &complaint.ComplaintID, &complaint.ComplaintTime, &complaint.ComplaintDetail, &complaint.ComplaintState,
			&complaint.PayerPhone, &complaint.PayerOpenID, &complaint.ProblemDescription, &complaint.ComplaintedMchID,
			&complaint.AssignedOperatorID, &complaint.AssignedOperatorName, &complaint.AssignedAt,
			&complaint.FirstResponseAt, &complaint.SLADeadline, &complaint.SLABreached, &complaint.SLAWarningSent,
			&complaint.CompletedAt, &complaint.CompletedBy, &complaint.CompletedByName,
			&complaint.LastSyncedAt, &complaint.IsRead, &complaint.ReadAt, &complaint.CreatedAt, &complaint.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		r.calculateSLARemaining(complaint)
		complaints = append(complaints, complaint)
	}

	return &models.ComplaintListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    complaints,
	}, nil
}

// GetStatistics gets complaint statistics
// Requirements: 6.1, 6.2, 6.4, 6.5
func (r *ComplaintRepository) GetStatistics(ctx context.Context, tenantID string, filter *models.StatisticsFilter) (*models.ComplaintStatistics, error) {
	schemaName := r.getSchemaName(tenantID)
	// Build date condition
	dateCondition := ""
	args := []interface{}{}
	argIndex := 1

	if filter != nil {
		if filter.BeginDate != "" && filter.EndDate != "" {
			dateCondition = fmt.Sprintf("WHERE complaint_time >= $%d AND complaint_time <= $%d", argIndex, argIndex+1)
			args = append(args, filter.BeginDate+" 00:00:00", filter.EndDate+" 23:59:59")
			argIndex += 2
		} else if filter.Days > 0 {
			dateCondition = fmt.Sprintf("WHERE complaint_time >= NOW() - INTERVAL '%d days'", filter.Days)
		}
	}

	// Get basic counts
	// Requirements: 6.1, 6.2 - Count by status
	countQuery := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_count,
			COUNT(*) FILTER (WHERE complaint_state = 'PENDING') as pending_count,
			COUNT(*) FILTER (WHERE complaint_state = 'PROCESSING') as processing_count,
			COUNT(*) FILTER (WHERE complaint_state = 'PROCESSED') as processed_count,
			COUNT(*) FILTER (WHERE sla_breached = TRUE) as sla_breached_count,
			COUNT(*) FILTER (WHERE sla_breached = FALSE AND complaint_state != 'PROCESSED' AND sla_deadline IS NOT NULL AND sla_deadline - NOW() < INTERVAL '4 hours' AND sla_deadline > NOW()) as sla_at_risk_count
		FROM %s.complaints
		%s
	`, schemaName, dateCondition)

	stats := &models.ComplaintStatistics{}
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(
		&stats.TotalCount, &stats.PendingCount, &stats.ProcessingCount, &stats.ProcessedCount,
		&stats.SLABreachedCount, &stats.SLAAtRiskCount,
	)
	if err != nil {
		return nil, err
	}

	// Calculate average response time and SLA compliance rate
	// Requirements: 6.4 - Average response time and SLA compliance rate
	avgQuery := fmt.Sprintf(`
		SELECT 
			COALESCE(AVG(EXTRACT(EPOCH FROM (first_response_at - complaint_time)) / 3600), 0) as avg_response_time_h,
			CASE 
				WHEN COUNT(*) FILTER (WHERE first_response_at IS NOT NULL OR complaint_state = 'PROCESSED') = 0 THEN 0
				ELSE (COUNT(*) FILTER (WHERE sla_breached = FALSE AND (first_response_at IS NOT NULL OR complaint_state = 'PROCESSED'))::float / 
					  NULLIF(COUNT(*) FILTER (WHERE first_response_at IS NOT NULL OR complaint_state = 'PROCESSED'), 0)::float) * 100
			END as sla_compliance_rate
		FROM %s.complaints
		%s
	`, schemaName, dateCondition)

	err = r.db.Pool().QueryRow(ctx, avgQuery, args...).Scan(
		&stats.AvgResponseTimeH, &stats.SLAComplianceRate,
	)
	if err != nil {
		return nil, err
	}

	// Get trend data (last 7 days by default)
	// Requirements: 6.5 - Trend chart
	days := 7
	if filter != nil && filter.Days > 0 {
		days = filter.Days
	}

	trendQuery := fmt.Sprintf(`
		SELECT 
			TO_CHAR(complaint_time::date, 'YYYY-MM-DD') as date,
			COUNT(*) as count
		FROM %s.complaints
		WHERE complaint_time >= NOW() - INTERVAL '%d days'
		GROUP BY complaint_time::date
		ORDER BY complaint_time::date
	`, schemaName, days)

	trendRows, err := r.db.Pool().Query(ctx, trendQuery)
	if err != nil {
		return nil, err
	}
	defer trendRows.Close()

	stats.TrendData = []*models.TrendDataPoint{}
	for trendRows.Next() {
		point := &models.TrendDataPoint{}
		if err := trendRows.Scan(&point.Date, &point.Count); err != nil {
			return nil, err
		}
		stats.TrendData = append(stats.TrendData, point)
	}

	// Get type distribution
	typeQuery := fmt.Sprintf(`
		SELECT 
			COALESCE(problem_description, '其他') as type,
			COUNT(*) as count
		FROM %s.complaints
		%s
		GROUP BY problem_description
		ORDER BY count DESC
	`, schemaName, dateCondition)

	typeRows, err := r.db.Pool().Query(ctx, typeQuery, args...)
	if err != nil {
		return nil, err
	}
	defer typeRows.Close()

	stats.TypeDistribution = []*models.TypeDistribution{}
	for typeRows.Next() {
		dist := &models.TypeDistribution{}
		if err := typeRows.Scan(&dist.Type, &dist.Count); err != nil {
			return nil, err
		}
		if stats.TotalCount > 0 {
			dist.Percentage = float64(dist.Count) / float64(stats.TotalCount) * 100
		}
		stats.TypeDistribution = append(stats.TypeDistribution, dist)
	}

	return stats, nil
}

// CreateOperationLog creates an operation log entry
// Requirements: 13.2, 13.3
func (r *ComplaintRepository) CreateOperationLog(ctx context.Context, tenantID string, log *models.ComplaintOperationLog) error {
	schemaName := r.getSchemaName(tenantID)
	if log.ID == "" {
		log.ID = uuid.New().String()
	}
	log.CreatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.complaint_operation_logs (
			id, complaint_id, operator_id, operator_name, operation_type,
			operation_content, operation_result, error_message,
			request_data, response_data, ip_address, user_agent, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		log.ID, log.ComplaintID, nullString(log.OperatorID), nullString(log.OperatorName), log.OperationType,
		nullString(log.OperationContent), log.OperationResult, nullString(log.ErrorMessage),
		nullString(log.RequestData), nullString(log.ResponseData), nullString(log.IPAddress), nullString(log.UserAgent), log.CreatedAt,
	)
	return err
}

// GetOperationLogs gets operation logs for a complaint
// Requirements: 13.4
func (r *ComplaintRepository) GetOperationLogs(ctx context.Context, tenantID, complaintID string) ([]*models.ComplaintOperationLog, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, complaint_id, COALESCE(operator_id, ''), COALESCE(operator_name, ''), operation_type,
			COALESCE(operation_content, ''), COALESCE(operation_result, 'success'), COALESCE(error_message, ''),
			COALESCE(request_data::text, ''), COALESCE(response_data::text, ''), COALESCE(ip_address, ''), COALESCE(user_agent, ''), created_at
		FROM %s.complaint_operation_logs
		WHERE complaint_id = $1
		ORDER BY created_at DESC
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query, complaintID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.ComplaintOperationLog
	for rows.Next() {
		log := &models.ComplaintOperationLog{}
		err := rows.Scan(
			&log.ID, &log.ComplaintID, &log.OperatorID, &log.OperatorName, &log.OperationType,
			&log.OperationContent, &log.OperationResult, &log.ErrorMessage,
			&log.RequestData, &log.ResponseData, &log.IPAddress, &log.UserAgent, &log.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// CreateComplaintOrder creates a complaint order association
func (r *ComplaintRepository) CreateComplaintOrder(ctx context.Context, tenantID string, order *models.ComplaintOrder) error {
	schemaName := r.getSchemaName(tenantID)
	if order.ID == "" {
		order.ID = uuid.New().String()
	}
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.complaint_orders (
			id, complaint_id, transaction_id, out_trade_no, order_id,
			order_amount, order_status, refund_status, refund_id, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		order.ID, order.ComplaintID, nullString(order.TransactionID), nullString(order.OutTradeNo), nullString(order.OrderID),
		order.OrderAmount, nullString(order.OrderStatus), nullString(order.RefundStatus), nullString(order.RefundID),
		order.CreatedAt, order.UpdatedAt,
	)
	return err
}

// GetComplaintOrders gets orders associated with a complaint
func (r *ComplaintRepository) GetComplaintOrders(ctx context.Context, tenantID, complaintID string) ([]*models.ComplaintOrder, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, complaint_id, COALESCE(transaction_id, ''), COALESCE(out_trade_no, ''), COALESCE(order_id, ''),
			COALESCE(order_amount, 0), COALESCE(order_status, ''), COALESCE(refund_status, ''), COALESCE(refund_id, ''),
			created_at, updated_at
		FROM %s.complaint_orders
		WHERE complaint_id = $1
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query, complaintID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.ComplaintOrder
	for rows.Next() {
		order := &models.ComplaintOrder{}
		err := rows.Scan(
			&order.ID, &order.ComplaintID, &order.TransactionID, &order.OutTradeNo, &order.OrderID,
			&order.OrderAmount, &order.OrderStatus, &order.RefundStatus, &order.RefundID,
			&order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	return orders, nil
}

// CreateComplaintMedia creates a complaint media record
func (r *ComplaintRepository) CreateComplaintMedia(ctx context.Context, tenantID string, media *models.ComplaintMedia) error {
	schemaName := r.getSchemaName(tenantID)
	if media.ID == "" {
		media.ID = uuid.New().String()
	}
	media.CreatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.complaint_media (
			id, complaint_id, media_url, media_type, local_path, downloaded_at, download_error, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		media.ID, media.ComplaintID, media.MediaURL, media.MediaType,
		nullString(media.LocalPath), media.DownloadedAt, nullString(media.DownloadError), media.CreatedAt,
	)
	return err
}

// GetComplaintMedia gets media associated with a complaint
func (r *ComplaintRepository) GetComplaintMedia(ctx context.Context, tenantID, complaintID string) ([]*models.ComplaintMedia, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, complaint_id, media_url, COALESCE(media_type, 'image'), COALESCE(local_path, ''),
			downloaded_at, COALESCE(download_error, ''), created_at
		FROM %s.complaint_media
		WHERE complaint_id = $1
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query, complaintID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mediaList []*models.ComplaintMedia
	for rows.Next() {
		media := &models.ComplaintMedia{}
		err := rows.Scan(
			&media.ID, &media.ComplaintID, &media.MediaURL, &media.MediaType, &media.LocalPath,
			&media.DownloadedAt, &media.DownloadError, &media.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		mediaList = append(mediaList, media)
	}

	return mediaList, nil
}

// UpdateComplaintStatus updates the complaint status
func (r *ComplaintRepository) UpdateComplaintStatus(ctx context.Context, tenantID, id string, status models.ComplaintState) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.complaints SET complaint_state = $1, updated_at = $2 WHERE id = $3
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, status, time.Now(), id)
	return err
}

// UpdateFirstResponseTime updates the first response time
func (r *ComplaintRepository) UpdateFirstResponseTime(ctx context.Context, tenantID, id string) error {
	schemaName := r.getSchemaName(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.complaints 
		SET first_response_at = $1, complaint_state = 'PROCESSING', updated_at = $2 
		WHERE id = $3 AND first_response_at IS NULL
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, now, now, id)
	return err
}

// UpdateSLABreached marks a complaint as SLA breached
func (r *ComplaintRepository) UpdateSLABreached(ctx context.Context, tenantID, id string) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.complaints SET sla_breached = TRUE, updated_at = $1 WHERE id = $2
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	return err
}

// UpdateSLAWarningSent marks SLA warning as sent
func (r *ComplaintRepository) UpdateSLAWarningSent(ctx context.Context, tenantID, id string) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.complaints SET sla_warning_sent = TRUE, updated_at = $1 WHERE id = $2
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	return err
}

// MarkAsRead marks a complaint as read
func (r *ComplaintRepository) MarkAsRead(ctx context.Context, tenantID, id string) error {
	schemaName := r.getSchemaName(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.complaints SET is_read = TRUE, read_at = $1, updated_at = $2 WHERE id = $3
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, now, now, id)
	return err
}

// GetUnreadCount gets the count of unread complaints
func (r *ComplaintRepository) GetUnreadCount(ctx context.Context, tenantID string, operatorID string) (int64, error) {
	schemaName := r.getSchemaName(tenantID)
	var count int64
	var query string
	var args []interface{}

	if operatorID != "" {
		query = fmt.Sprintf(`
			SELECT COUNT(*) FROM %s.complaints 
			WHERE is_read = FALSE AND (assigned_operator_id = $1 OR assigned_operator_id IS NULL OR assigned_operator_id = '')
		`, schemaName)
		args = []interface{}{operatorID}
	} else {
		query = fmt.Sprintf(`
			SELECT COUNT(*) FROM %s.complaints WHERE is_read = FALSE
		`, schemaName)
	}

	err := r.db.Pool().QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

// GetSLAAtRiskComplaints gets complaints at risk of SLA breach
func (r *ComplaintRepository) GetSLAAtRiskComplaints(ctx context.Context, tenantID string) ([]*models.Complaint, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, complaint_id, complaint_time, COALESCE(complaint_detail, ''), complaint_state,
			COALESCE(payer_phone, ''), COALESCE(payer_openid, ''), COALESCE(problem_description, ''), COALESCE(complainted_mchid, ''),
			COALESCE(assigned_operator_id, ''), COALESCE(assigned_operator_name, ''), assigned_at,
			first_response_at, sla_deadline, sla_breached, sla_warning_sent,
			completed_at, COALESCE(completed_by, ''), COALESCE(completed_by_name, ''),
			last_synced_at, is_read, read_at, created_at, updated_at
		FROM %s.complaints
		WHERE complaint_state != 'PROCESSED' 
			AND sla_breached = FALSE 
			AND sla_warning_sent = FALSE
			AND sla_deadline IS NOT NULL 
			AND sla_deadline - NOW() < INTERVAL '4 hours'
			AND sla_deadline > NOW()
		ORDER BY sla_deadline ASC
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var complaints []*models.Complaint
	for rows.Next() {
		complaint := &models.Complaint{}
		err := rows.Scan(
			&complaint.ID, &complaint.ComplaintID, &complaint.ComplaintTime, &complaint.ComplaintDetail, &complaint.ComplaintState,
			&complaint.PayerPhone, &complaint.PayerOpenID, &complaint.ProblemDescription, &complaint.ComplaintedMchID,
			&complaint.AssignedOperatorID, &complaint.AssignedOperatorName, &complaint.AssignedAt,
			&complaint.FirstResponseAt, &complaint.SLADeadline, &complaint.SLABreached, &complaint.SLAWarningSent,
			&complaint.CompletedAt, &complaint.CompletedBy, &complaint.CompletedByName,
			&complaint.LastSyncedAt, &complaint.IsRead, &complaint.ReadAt, &complaint.CreatedAt, &complaint.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		r.calculateSLARemaining(complaint)
		complaints = append(complaints, complaint)
	}

	return complaints, nil
}

// GetSLABreachedComplaints gets complaints that have breached SLA
func (r *ComplaintRepository) GetSLABreachedComplaints(ctx context.Context, tenantID string) ([]*models.Complaint, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, complaint_id, complaint_time, COALESCE(complaint_detail, ''), complaint_state,
			COALESCE(payer_phone, ''), COALESCE(payer_openid, ''), COALESCE(problem_description, ''), COALESCE(complainted_mchid, ''),
			COALESCE(assigned_operator_id, ''), COALESCE(assigned_operator_name, ''), assigned_at,
			first_response_at, sla_deadline, sla_breached, sla_warning_sent,
			completed_at, COALESCE(completed_by, ''), COALESCE(completed_by_name, ''),
			last_synced_at, is_read, read_at, created_at, updated_at
		FROM %s.complaints
		WHERE complaint_state != 'PROCESSED' 
			AND first_response_at IS NULL
			AND sla_deadline IS NOT NULL 
			AND sla_deadline < NOW()
		ORDER BY sla_deadline ASC
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var complaints []*models.Complaint
	for rows.Next() {
		complaint := &models.Complaint{}
		err := rows.Scan(
			&complaint.ID, &complaint.ComplaintID, &complaint.ComplaintTime, &complaint.ComplaintDetail, &complaint.ComplaintState,
			&complaint.PayerPhone, &complaint.PayerOpenID, &complaint.ProblemDescription, &complaint.ComplaintedMchID,
			&complaint.AssignedOperatorID, &complaint.AssignedOperatorName, &complaint.AssignedAt,
			&complaint.FirstResponseAt, &complaint.SLADeadline, &complaint.SLABreached, &complaint.SLAWarningSent,
			&complaint.CompletedAt, &complaint.CompletedBy, &complaint.CompletedByName,
			&complaint.LastSyncedAt, &complaint.IsRead, &complaint.ReadAt, &complaint.CreatedAt, &complaint.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		r.calculateSLARemaining(complaint)
		complaints = append(complaints, complaint)
	}

	return complaints, nil
}

// Helper functions

// calculateSLARemaining calculates the remaining SLA time in milliseconds
func (r *ComplaintRepository) calculateSLARemaining(complaint *models.Complaint) {
	if complaint.SLADeadline != nil && complaint.ComplaintState != models.ComplaintStateProcessed {
		remaining := time.Until(*complaint.SLADeadline)
		if remaining > 0 {
			complaint.SLARemainingMs = remaining.Milliseconds()
		} else {
			complaint.SLARemainingMs = 0
		}
	}
}

// UpdateComplaintOrderRefundStatus updates the refund status of a complaint order
// Requirements: 12.1, 12.5 - Track refund status for complaint orders
func (r *ComplaintRepository) UpdateComplaintOrderRefundStatus(ctx context.Context, tenantID, complaintID, orderID, refundStatus, refundID string) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.complaint_orders 
		SET refund_status = $1, refund_id = $2, updated_at = $3 
		WHERE complaint_id = $4 AND (order_id = $5 OR out_trade_no = $5)
	`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query, refundStatus, nullString(refundID), time.Now(), complaintID, orderID)
	return err
}

// GetComplaintOrderByOrderID gets a specific complaint order by order ID or out_trade_no
func (r *ComplaintRepository) GetComplaintOrderByOrderID(ctx context.Context, tenantID, complaintID, orderID string) (*models.ComplaintOrder, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, complaint_id, COALESCE(transaction_id, ''), COALESCE(out_trade_no, ''), COALESCE(order_id, ''),
			COALESCE(order_amount, 0), COALESCE(order_status, ''), COALESCE(refund_status, ''), COALESCE(refund_id, ''),
			created_at, updated_at
		FROM %s.complaint_orders
		WHERE complaint_id = $1 AND (order_id = $2 OR out_trade_no = $2)
	`, schemaName)

	order := &models.ComplaintOrder{}
	err := r.db.Pool().QueryRow(ctx, query, complaintID, orderID).Scan(
		&order.ID, &order.ComplaintID, &order.TransactionID, &order.OutTradeNo, &order.OrderID,
		&order.OrderAmount, &order.OrderStatus, &order.RefundStatus, &order.RefundID,
		&order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return order, nil
}
