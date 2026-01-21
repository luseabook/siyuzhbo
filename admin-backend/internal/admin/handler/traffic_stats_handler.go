// Package handler provides HTTP handlers for the admin backend.
// traffic_stats_handler.go implements the traffic statistics API handlers V2.
// Requirements: 7.1, 7.2, 7.3, 7.4, 8.1, 8.2, 8.3
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/internal/admin/service"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"

	"github.com/labstack/echo/v4"
)

// TrafficStatsHandler handles traffic statistics HTTP requests
// Requirements: 7.1, 7.2, 7.3, 7.4, 8.1, 8.2, 8.3
type TrafficStatsHandler struct {
	syncService  *service.TrafficSyncServiceV2
	alertService *service.TrafficAlertService
	repo         *repository.TrafficRepositoryV2
	log          *logger.Logger
}

// NewTrafficStatsHandler creates a new TrafficStatsHandler
func NewTrafficStatsHandler(db *database.PostgresPool, log *logger.Logger) *TrafficStatsHandler {
	return &TrafficStatsHandler{
		syncService:  service.NewTrafficSyncServiceV2(db, log),
		alertService: service.NewTrafficAlertService(db, log),
		repo:         repository.NewTrafficRepositoryV2(db),
		log:          log,
	}
}

// GetDashboard gets traffic dashboard data
// GET /api/v1/admin/traffic-stats/dashboard
// Requirements: 7.1 - Display traffic overview cards
func (h *TrafficStatsHandler) GetDashboard(c echo.Context) error {
	ctx := c.Request().Context()

	dashboard, err := h.repo.GetTrafficDashboard(ctx)
	if err != nil {
		h.log.Error("Failed to get traffic dashboard", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get traffic dashboard")
	}

	return c.JSON(http.StatusOK, dashboard)
}

// GetTrendRequest represents the request for traffic trend
type GetTrendRequest struct {
	StartTime   string `query:"start_time"`
	EndTime     string `query:"end_time"`
	Granularity string `query:"granularity"` // hour, day, week, month
}

// GetTrend gets traffic trend data
// GET /api/v1/admin/traffic-stats/trend
// Requirements: 7.2 - Display traffic trend with switchable granularity
func (h *TrafficStatsHandler) GetTrend(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse query parameters
	startTimeStr := c.QueryParam("start_time")
	endTimeStr := c.QueryParam("end_time")
	granularity := c.QueryParam("granularity")

	// Default granularity to day
	if granularity == "" {
		granularity = "day"
	}

	// Validate granularity
	validGranularities := map[string]bool{"hour": true, "day": true, "week": true, "month": true}
	if !validGranularities[granularity] {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid granularity, must be one of: hour, day, week, month")
	}

	// Parse time range
	var startTime, endTime time.Time
	var err error

	if startTimeStr != "" {
		startTime, err = time.Parse("2006-01-02", startTimeStr)
		if err != nil {
			startTime, err = time.Parse(time.RFC3339, startTimeStr)
			if err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, "invalid start_time format, use YYYY-MM-DD or RFC3339")
			}
		}
	} else {
		// Default to 7 days ago
		startTime = time.Now().AddDate(0, 0, -7).Truncate(24 * time.Hour)
	}

	if endTimeStr != "" {
		endTime, err = time.Parse("2006-01-02", endTimeStr)
		if err != nil {
			endTime, err = time.Parse(time.RFC3339, endTimeStr)
			if err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, "invalid end_time format, use YYYY-MM-DD or RFC3339")
			}
		}
	} else {
		// Default to today
		endTime = time.Now().Truncate(24 * time.Hour)
	}

	// Validate time range
	if err := h.syncService.ValidateTimeRange(startTime, endTime); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	trend, err := h.repo.GetTrafficTrend(ctx, startTime, endTime, granularity)
	if err != nil {
		h.log.Error("Failed to get traffic trend", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get traffic trend")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":        trend,
		"start_time":  startTime.Format(time.RFC3339),
		"end_time":    endTime.Format(time.RFC3339),
		"granularity": granularity,
	})
}

// GetDistribution gets traffic distribution data
// GET /api/v1/admin/traffic-stats/distribution
// Requirements: 7.3 - Display traffic distribution by region and protocol
func (h *TrafficStatsHandler) GetDistribution(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse query parameters
	distType := c.QueryParam("type") // region or protocol
	startTimeStr := c.QueryParam("start_time")
	endTimeStr := c.QueryParam("end_time")

	// Default type to region
	if distType == "" {
		distType = "region"
	}

	// Validate type
	if distType != "region" && distType != "protocol" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid type, must be 'region' or 'protocol'")
	}

	// Parse time range
	var startTime, endTime time.Time
	var err error

	if startTimeStr != "" {
		startTime, err = time.Parse("2006-01-02", startTimeStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid start_time format, use YYYY-MM-DD")
		}
	} else {
		// Default to start of current month
		now := time.Now()
		startTime = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	if endTimeStr != "" {
		endTime, err = time.Parse("2006-01-02", endTimeStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid end_time format, use YYYY-MM-DD")
		}
	} else {
		// Default to today
		endTime = time.Now().Truncate(24 * time.Hour)
	}

	var distribution []*repository.TrafficDistribution

	if distType == "region" {
		distribution, err = h.repo.GetTrafficDistributionByRegion(ctx, startTime, endTime)
	} else {
		distribution, err = h.repo.GetTrafficDistributionByProtocol(ctx, startTime, endTime)
	}

	if err != nil {
		h.log.Error("Failed to get traffic distribution", "type", distType, "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get traffic distribution")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":       distribution,
		"type":       distType,
		"start_time": startTime.Format("2006-01-02"),
		"end_time":   endTime.Format("2006-01-02"),
	})
}

// GetTenantRanking gets tenant traffic ranking
// GET /api/v1/admin/traffic-stats/tenant-ranking
// Requirements: 7.4 - Display top tenants by traffic consumption
func (h *TrafficStatsHandler) GetTenantRanking(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse limit parameter
	limitStr := c.QueryParam("limit")
	limit := 10 // default
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	ranking, err := h.repo.GetTenantTrafficRanking(ctx, limit)
	if err != nil {
		h.log.Error("Failed to get tenant traffic ranking", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get tenant traffic ranking")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  ranking,
		"limit": limit,
	})
}

// GetAlertRules gets all traffic alert rules
// GET /api/v1/admin/traffic-stats/alert-rules
// Requirements: 8.1 - Display current alert rule list
func (h *TrafficStatsHandler) GetAlertRules(c echo.Context) error {
	ctx := c.Request().Context()

	rules, err := h.alertService.GetAlertRules(ctx)
	if err != nil {
		h.log.Error("Failed to get alert rules", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get alert rules")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": rules,
	})
}

// CreateAlertRuleRequest represents the request to create an alert rule
type CreateAlertRuleRequest struct {
	Name                string          `json:"name"`
	RuleType            string          `json:"rule_type"`
	ThresholdBytes      *int64          `json:"threshold_bytes,omitempty"`
	ThresholdPercentage *float64        `json:"threshold_percentage,omitempty"`
	TimeWindowMinutes   int             `json:"time_window_minutes"`
	AlertLevel          string          `json:"alert_level"`
	NotifyChannels      json.RawMessage `json:"notify_channels,omitempty"`
	IsEnabled           bool            `json:"is_enabled"`
}

// CreateAlertRule creates a new traffic alert rule
// POST /api/v1/admin/traffic-stats/alert-rules
// Requirements: 8.2 - Support setting traffic threshold, alert level and notification method
func (h *TrafficStatsHandler) CreateAlertRule(c echo.Context) error {
	ctx := c.Request().Context()

	var req CreateAlertRuleRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate required fields
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	if req.RuleType == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "rule_type is required")
	}
	if req.AlertLevel == "" {
		req.AlertLevel = "warning" // default
	}
	if req.TimeWindowMinutes <= 0 {
		req.TimeWindowMinutes = 5 // default 5 minutes
	}

	rule := &repository.TrafficAlertRule{
		Name:                req.Name,
		RuleType:            req.RuleType,
		ThresholdBytes:      req.ThresholdBytes,
		ThresholdPercentage: req.ThresholdPercentage,
		TimeWindowMinutes:   req.TimeWindowMinutes,
		AlertLevel:          req.AlertLevel,
		NotifyChannels:      req.NotifyChannels,
		IsEnabled:           req.IsEnabled,
	}

	createdRule, err := h.alertService.CreateAlertRule(ctx, rule)
	if err != nil {
		h.log.Error("Failed to create alert rule", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, createdRule)
}

// UpdateAlertRule updates an existing traffic alert rule
// PUT /api/v1/admin/traffic-stats/alert-rules/:id
// Requirements: 8.3 - Save modifications and take effect immediately
func (h *TrafficStatsHandler) UpdateAlertRule(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse ID
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid rule ID")
	}

	var req CreateAlertRuleRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate required fields
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	if req.RuleType == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "rule_type is required")
	}

	rule := &repository.TrafficAlertRule{
		ID:                  id,
		Name:                req.Name,
		RuleType:            req.RuleType,
		ThresholdBytes:      req.ThresholdBytes,
		ThresholdPercentage: req.ThresholdPercentage,
		TimeWindowMinutes:   req.TimeWindowMinutes,
		AlertLevel:          req.AlertLevel,
		NotifyChannels:      req.NotifyChannels,
		IsEnabled:           req.IsEnabled,
	}

	updatedRule, err := h.alertService.UpdateAlertRule(ctx, rule)
	if err != nil {
		h.log.Error("Failed to update alert rule", "id", id, "error", err)
		if err == repository.ErrAlertRuleNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "alert rule not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, updatedRule)
}

// DeleteAlertRule deletes a traffic alert rule
// DELETE /api/v1/admin/traffic-stats/alert-rules/:id
// Requirements: 8.2 - Alert rule management
func (h *TrafficStatsHandler) DeleteAlertRule(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse ID
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid rule ID")
	}

	err = h.alertService.DeleteAlertRule(ctx, id)
	if err != nil {
		h.log.Error("Failed to delete alert rule", "id", id, "error", err)
		if err == repository.ErrAlertRuleNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "alert rule not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete alert rule")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "alert rule deleted successfully",
	})
}

// GetAlertRuleByID gets a traffic alert rule by ID
// GET /api/v1/admin/traffic-stats/alert-rules/:id
func (h *TrafficStatsHandler) GetAlertRuleByID(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse ID
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid rule ID")
	}

	rule, err := h.alertService.GetAlertRuleByID(ctx, id)
	if err != nil {
		h.log.Error("Failed to get alert rule", "id", id, "error", err)
		if err == repository.ErrAlertRuleNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "alert rule not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get alert rule")
	}

	return c.JSON(http.StatusOK, rule)
}

// ManualSyncRequest represents the request for manual sync
type ManualSyncRequest struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

// ManualSync triggers a manual traffic data sync
// POST /api/v1/admin/traffic-stats/sync
// Requirements: 6.3, 6.4 - Support historical data sync
func (h *TrafficStatsHandler) ManualSync(c echo.Context) error {
	ctx := c.Request().Context()

	var req ManualSyncRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Parse time range
	var startTime, endTime time.Time
	var err error

	if req.StartTime != "" {
		startTime, err = time.Parse("2006-01-02", req.StartTime)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid start_time format, use YYYY-MM-DD")
		}
	} else {
		// Default to yesterday
		startTime = time.Now().AddDate(0, 0, -1).Truncate(24 * time.Hour)
	}

	if req.EndTime != "" {
		endTime, err = time.Parse("2006-01-02", req.EndTime)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid end_time format, use YYYY-MM-DD")
		}
	} else {
		// Default to today
		endTime = time.Now().Truncate(24 * time.Hour)
	}

	// Validate time range
	if err := h.syncService.ValidateTimeRange(startTime, endTime); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// Perform manual sync
	result, err := h.syncService.ManualSync(ctx, startTime, endTime)
	if err != nil {
		h.log.Error("Failed to perform manual sync", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to perform manual sync: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":        "sync completed",
		"total_records":  result.TotalRecords,
		"synced_records": result.SyncedRecords,
		"failed_records": result.FailedRecords,
		"duration":       result.Duration.String(),
		"start_time":     startTime.Format("2006-01-02"),
		"end_time":       endTime.Format("2006-01-02"),
		"errors":         result.Errors,
	})
}

// GetAlerts gets traffic alerts
// GET /api/v1/admin/traffic-stats/alerts
func (h *TrafficStatsHandler) GetAlerts(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse query parameters
	resolvedStr := c.QueryParam("resolved")
	limitStr := c.QueryParam("limit")

	var resolved *bool
	if resolvedStr != "" {
		r := resolvedStr == "true"
		resolved = &r
	}

	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}

	alerts, err := h.alertService.GetAlerts(ctx, resolved, limit)
	if err != nil {
		h.log.Error("Failed to get alerts", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get alerts")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": alerts,
	})
}

// ResolveAlert marks an alert as resolved
// POST /api/v1/admin/traffic-stats/alerts/:id/resolve
func (h *TrafficStatsHandler) ResolveAlert(c echo.Context) error {
	ctx := c.Request().Context()

	// Parse ID
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid alert ID")
	}

	err = h.alertService.ResolveAlert(ctx, id)
	if err != nil {
		h.log.Error("Failed to resolve alert", "id", id, "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to resolve alert")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "alert resolved successfully",
	})
}

// GetUnresolvedAlertCount gets the count of unresolved alerts
// GET /api/v1/admin/traffic-stats/alerts/unresolved-count
func (h *TrafficStatsHandler) GetUnresolvedAlertCount(c echo.Context) error {
	ctx := c.Request().Context()

	count, err := h.alertService.GetUnresolvedAlertCount(ctx)
	if err != nil {
		h.log.Error("Failed to get unresolved alert count", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get unresolved alert count")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"count": count,
	})
}
