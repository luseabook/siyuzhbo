package handler

import (
	"net/http"
	"strconv"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// LogHandler handles log HTTP requests
type LogHandler struct {
	logService *service.LogService
}

// NewLogHandler creates a new LogHandler
func NewLogHandler(logService *service.LogService) *LogHandler {
	return &LogHandler{logService: logService}
}

// ListOperationLogs lists operation logs with pagination and filters
// GET /api/v1/admin/logs/operation
func (h *LogHandler) ListOperationLogs(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	req := &models.OperationLogListRequest{
		Page:      page,
		PerPage:   perPage,
		UserID:    c.QueryParam("user_id"),
		Action:    c.QueryParam("action"),
		Resource:  c.QueryParam("resource"),
		StartTime: c.QueryParam("start_time"),
		EndTime:   c.QueryParam("end_time"),
	}

	result, err := h.logService.ListOperationLogs(c.Request().Context(), req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list operation logs")
	}

	return c.JSON(http.StatusOK, result)
}

// ListLoginLogs lists login logs with pagination and filters
// GET /api/v1/admin/logs/login
func (h *LogHandler) ListLoginLogs(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	var success *bool
	if successStr := c.QueryParam("success"); successStr != "" {
		s := successStr == "true"
		success = &s
	}

	req := &models.LoginLogListRequest{
		Page:      page,
		PerPage:   perPage,
		UserID:    c.QueryParam("user_id"),
		Username:  c.QueryParam("username"),
		Success:   success,
		StartTime: c.QueryParam("start_time"),
		EndTime:   c.QueryParam("end_time"),
	}

	result, err := h.logService.ListLoginLogs(c.Request().Context(), req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list login logs")
	}

	return c.JSON(http.StatusOK, result)
}
