package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/pkg/database"

	"github.com/google/uuid"
)

// LogRepository handles log database operations
type LogRepository struct {
	db *database.PostgresPool
}

// NewLogRepository creates a new LogRepository
func NewLogRepository(db *database.PostgresPool) *LogRepository {
	return &LogRepository{db: db}
}

// CreateOperationLog creates an operation log entry
func (r *LogRepository) CreateOperationLog(ctx context.Context, log *models.OperationLog) error {
	if log.ID == "" {
		log.ID = uuid.New().String()
	}
	log.CreatedAt = time.Now()

	detailsJSON, err := json.Marshal(log.Details)
	if err != nil {
		return fmt.Errorf("failed to marshal details: %w", err)
	}

	query := `
		INSERT INTO admin.operation_logs (id, user_id, action, resource, resource_id, details, ip_address, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err = r.db.Pool().Exec(ctx, query,
		log.ID, log.UserID, log.Action, log.Resource, log.ResourceID, detailsJSON, log.IPAddress, log.CreatedAt,
	)
	return err
}

// CreateLoginLog creates a login log entry
func (r *LogRepository) CreateLoginLog(ctx context.Context, log *models.LoginLog) error {
	if log.ID == "" {
		log.ID = uuid.New().String()
	}
	log.CreatedAt = time.Now()

	query := `
		INSERT INTO admin.login_logs (id, user_id, username, ip_address, user_agent, success, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		log.ID, log.UserID, log.Username, log.IPAddress, log.UserAgent, log.Success, log.CreatedAt,
	)
	return err
}

// ListOperationLogs lists operation logs with pagination and filters
func (r *LogRepository) ListOperationLogs(ctx context.Context, req *models.OperationLogListRequest) (*models.OperationLogListResponse, error) {
	page := req.Page
	perPage := req.PerPage
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	// Build WHERE clause
	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if req.UserID != "" {
		conditions = append(conditions, fmt.Sprintf("ol.user_id = $%d", argIndex))
		args = append(args, req.UserID)
		argIndex++
	}
	if req.Action != "" {
		conditions = append(conditions, fmt.Sprintf("ol.action = $%d", argIndex))
		args = append(args, req.Action)
		argIndex++
	}
	if req.Resource != "" {
		conditions = append(conditions, fmt.Sprintf("ol.resource = $%d", argIndex))
		args = append(args, req.Resource)
		argIndex++
	}
	if req.StartTime != "" {
		conditions = append(conditions, fmt.Sprintf("ol.created_at >= $%d", argIndex))
		args = append(args, req.StartTime)
		argIndex++
	}
	if req.EndTime != "" {
		conditions = append(conditions, fmt.Sprintf("ol.created_at <= $%d", argIndex))
		args = append(args, req.EndTime)
		argIndex++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM admin.operation_logs ol WHERE %s
	`, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count operation logs: %w", err)
	}

	// Get logs with username from users table
	query := fmt.Sprintf(`
		SELECT ol.id, ol.user_id, COALESCE(u.username, '') as username, ol.action, ol.resource, 
		       ol.resource_id, ol.details, ol.ip_address, ol.created_at
		FROM admin.operation_logs ol
		LEFT JOIN admin.users u ON ol.user_id = u.id
		WHERE %s
		ORDER BY ol.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	args = append(args, perPage, offset)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list operation logs: %w", err)
	}
	defer rows.Close()

	logs := make([]*models.OperationLog, 0)
	for rows.Next() {
		log := &models.OperationLog{}
		var detailsJSON []byte
		err := rows.Scan(
			&log.ID, &log.UserID, &log.Username, &log.Action, &log.Resource,
			&log.ResourceID, &detailsJSON, &log.IPAddress, &log.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan operation log: %w", err)
		}
		if detailsJSON != nil {
			json.Unmarshal(detailsJSON, &log.Details)
		}
		logs = append(logs, log)
	}

	return &models.OperationLogListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    logs,
	}, nil
}

// ListLoginLogs lists login logs with pagination and filters
func (r *LogRepository) ListLoginLogs(ctx context.Context, req *models.LoginLogListRequest) (*models.LoginLogListResponse, error) {
	page := req.Page
	perPage := req.PerPage
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	// Build WHERE clause
	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if req.UserID != "" {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIndex))
		args = append(args, req.UserID)
		argIndex++
	}
	if req.Username != "" {
		conditions = append(conditions, fmt.Sprintf("username ILIKE $%d", argIndex))
		args = append(args, "%"+req.Username+"%")
		argIndex++
	}
	if req.Success != nil {
		conditions = append(conditions, fmt.Sprintf("success = $%d", argIndex))
		args = append(args, *req.Success)
		argIndex++
	}
	if req.StartTime != "" {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, req.StartTime)
		argIndex++
	}
	if req.EndTime != "" {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, req.EndTime)
		argIndex++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM admin.login_logs WHERE %s`, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count login logs: %w", err)
	}

	// Get logs
	query := fmt.Sprintf(`
		SELECT id, user_id, username, ip_address, user_agent, success, created_at
		FROM admin.login_logs
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	args = append(args, perPage, offset)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list login logs: %w", err)
	}
	defer rows.Close()

	logs := make([]*models.LoginLog, 0)
	for rows.Next() {
		log := &models.LoginLog{}
		err := rows.Scan(
			&log.ID, &log.UserID, &log.Username, &log.IPAddress, &log.UserAgent, &log.Success, &log.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan login log: %w", err)
		}
		logs = append(logs, log)
	}

	return &models.LoginLogListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    logs,
	}, nil
}
