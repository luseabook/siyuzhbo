package handler

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/middleware"
)

// PushURLLogHandler handles push URL log operations for tenant
type PushURLLogHandler struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewPushURLLogHandler creates a new PushURLLogHandler
func NewPushURLLogHandler(db *database.PostgresPool, log *logger.Logger) *PushURLLogHandler {
	return &PushURLLogHandler{
		db:  db,
		log: log,
	}
}

// PushURLLogItem represents a push URL log record
type PushURLLogItem struct {
	ID          string     `json:"id"`
	TenantID    string     `json:"tenant_id"`
	RoomID      string     `json:"room_id"`
	RoomName    string     `json:"room_name"`
	PushURL     string     `json:"push_url"`
	StreamName  string     `json:"stream_name"`
	ExpireTime  time.Time  `json:"expire_time"`
	UsedAt      *time.Time `json:"used_at"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}

// List returns push URL logs for the tenant
func (h *PushURLLogHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page <= 0 {
		page = 1
	}
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if perPage <= 0 || perPage > 100 {
		perPage = 20
	}
	
	roomID := c.QueryParam("room_id")
	status := c.QueryParam("status")
	startTime := c.QueryParam("start_time")
	endTime := c.QueryParam("end_time")
	
	ctx := c.Request().Context()
	
	// Build query
	baseQuery := `
		SELECT p.id, p.tenant_id, p.room_id, COALESCE(r.name, '') as room_name,
		       p.push_url, COALESCE(p.stream_name, '') as stream_name,
		       p.expire_time, p.used_at, p.status, p.created_at
		FROM admin.push_url_logs p
		LEFT JOIN %s.live_rooms r ON p.room_id::text = r.id::text
		WHERE p.tenant_id = $1
	`
	baseQuery = fmt.Sprintf(baseQuery, "tenant_"+tenantID)
	
	countQuery := `SELECT COUNT(*) FROM admin.push_url_logs WHERE tenant_id = $1`
	
	args := []interface{}{tenantID}
	countArgs := []interface{}{tenantID}
	argIndex := 2
	
	if roomID != "" {
		baseQuery += fmt.Sprintf(" AND p.room_id = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND room_id = $%d", argIndex)
		args = append(args, roomID)
		countArgs = append(countArgs, roomID)
		argIndex++
	}
	if status != "" {
		baseQuery += fmt.Sprintf(" AND p.status = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, status)
		countArgs = append(countArgs, status)
		argIndex++
	}
	if startTime != "" {
		baseQuery += fmt.Sprintf(" AND p.created_at >= $%d", argIndex)
		countQuery += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, startTime)
		countArgs = append(countArgs, startTime)
		argIndex++
	}
	if endTime != "" {
		baseQuery += fmt.Sprintf(" AND p.created_at <= $%d", argIndex)
		countQuery += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, endTime)
		countArgs = append(countArgs, endTime)
		argIndex++
	}
	
	// Get total count
	var total int64
	err := h.db.Pool().QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		h.log.Error("Failed to count push URL logs", "error", err, "tenant_id", tenantID)
		return c.JSON(http.StatusOK, map[string]interface{}{
			"total":    0,
			"page":     page,
			"per_page": perPage,
			"data":     []interface{}{},
		})
	}
	
	// Get paginated results
	offset := (page - 1) * perPage
	baseQuery += fmt.Sprintf(" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, perPage, offset)
	
	rows, err := h.db.Pool().Query(ctx, baseQuery, args...)
	if err != nil {
		h.log.Error("Failed to query push URL logs", "error", err, "tenant_id", tenantID)
		return c.JSON(http.StatusOK, map[string]interface{}{
			"total":    0,
			"page":     page,
			"per_page": perPage,
			"data":     []interface{}{},
		})
	}
	defer rows.Close()
	
	var logs []PushURLLogItem
	for rows.Next() {
		var item PushURLLogItem
		var usedAt sql.NullTime
		err := rows.Scan(
			&item.ID, &item.TenantID, &item.RoomID, &item.RoomName,
			&item.PushURL, &item.StreamName, &item.ExpireTime,
			&usedAt, &item.Status, &item.CreatedAt,
		)
		if err != nil {
			h.log.Warn("Failed to scan push URL log", "error", err)
			continue
		}
		if usedAt.Valid {
			item.UsedAt = &usedAt.Time
		}
		logs = append(logs, item)
	}
	
	if logs == nil {
		logs = []PushURLLogItem{}
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"total":    total,
		"page":     page,
		"per_page": perPage,
		"data":     logs,
	})
}

// GetStats returns push URL log statistics for the tenant
func (h *PushURLLogHandler) GetStats(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	ctx := c.Request().Context()
	
	stats, err := h.getStats(ctx, tenantID)
	if err != nil {
		h.log.Error("Failed to get push URL log stats", "error", err, "tenant_id", tenantID)
		return c.JSON(http.StatusOK, map[string]interface{}{
			"total":       0,
			"generated":   0,
			"used":        0,
			"expired":     0,
			"invalidated": 0,
		})
	}
	
	return c.JSON(http.StatusOK, stats)
}

func (h *PushURLLogHandler) getStats(ctx context.Context, tenantID string) (map[string]int64, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE status = 'generated') as generated,
			COUNT(*) FILTER (WHERE status = 'used') as used,
			COUNT(*) FILTER (WHERE status = 'expired') as expired,
			COUNT(*) FILTER (WHERE status = 'invalidated') as invalidated
		FROM admin.push_url_logs
		WHERE tenant_id = $1
	`
	
	var total, generated, used, expired, invalidated int64
	err := h.db.Pool().QueryRow(ctx, query, tenantID).Scan(&total, &generated, &used, &expired, &invalidated)
	if err != nil {
		return nil, err
	}
	
	return map[string]int64{
		"total":       total,
		"generated":   generated,
		"used":        used,
		"expired":     expired,
		"invalidated": invalidated,
	}, nil
}
