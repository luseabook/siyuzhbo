package handler

import (
	"errors"
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

type MiniProgramReleaseHandler struct {
	service *service.MiniProgramReleaseService
}

func NewMiniProgramReleaseHandler(svc *service.MiniProgramReleaseService) *MiniProgramReleaseHandler {
	return &MiniProgramReleaseHandler{service: svc}
}

func (h *MiniProgramReleaseHandler) ListVersionHistory(c echo.Context) error {
	return h.list(c, true)
}

func (h *MiniProgramReleaseHandler) ListPublishRecords(c echo.Context) error {
	return h.list(c, false)
}

func (h *MiniProgramReleaseHandler) UploadExperience(c echo.Context) error {
	return h.handleAction(c, "upload")
}

func (h *MiniProgramReleaseHandler) SubmitAudit(c echo.Context) error {
	return h.handleAction(c, "audit")
}

func (h *MiniProgramReleaseHandler) Release(c echo.Context) error {
	return h.handleAction(c, "release")
}

func (h *MiniProgramReleaseHandler) GetAuditStatus(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	auditID := c.QueryParam("audit_id")

	result, err := h.service.GetAuditStatus(c.Request().Context(), tenantSchema, auditID)
	if err != nil {
		status, msg := mapReleaseError(err)
		return c.JSON(status, map[string]interface{}{
			"code":    1,
			"message": msg,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": result,
	})
}

func (h *MiniProgramReleaseHandler) list(c echo.Context, isVersion bool) error {
	tenantSchema := middleware.GetSchema(c)
	page := parsePositiveInt(c.QueryParam("page"), 1)
	perPage := parsePositiveInt(c.QueryParam("per_page"), 10)

	var (
		result *service.MiniProgramReleaseRecordList
		err    error
	)

	if isVersion {
		result, err = h.service.ListVersionHistory(c.Request().Context(), tenantSchema, page, perPage)
	} else {
		result, err = h.service.ListPublishRecords(c.Request().Context(), tenantSchema, page, perPage)
	}
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get mini program release records: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":     0,
		"data":     result.Data,
		"total":    result.Total,
		"page":     result.Page,
		"per_page": result.PerPage,
	})
}

func (h *MiniProgramReleaseHandler) handleAction(c echo.Context, action string) error {
	tenantSchema := middleware.GetSchema(c)
	var req service.MiniProgramReleaseActionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid request: " + err.Error(),
		})
	}

	var (
		record  *service.MiniProgramReleaseRecord
		err     error
		message string
	)

	switch action {
	case "upload":
		record, err = h.service.UploadExperience(c.Request().Context(), tenantSchema, &req)
		message = "上传体验版成功"
	case "audit":
		record, err = h.service.SubmitAudit(c.Request().Context(), tenantSchema, &req)
		message = "提交审核成功"
	case "release":
		record, err = h.service.Release(c.Request().Context(), tenantSchema, &req)
		message = "发布上线成功"
	default:
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "unsupported action",
		})
	}
	if err != nil {
		status, msg := mapReleaseError(err)
		return c.JSON(status, map[string]interface{}{
			"code":    1,
			"message": msg,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": message,
		"data":    record,
	})
}

func parsePositiveInt(raw string, defaultValue int) int {
	if raw == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return defaultValue
	}
	return value
}

func mapReleaseError(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrMiniProgramInvalidRequest):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, service.ErrMiniProgramNotConfigured):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, service.ErrMiniProgramActionNotAllowed):
		return http.StatusConflict, err.Error()
	case errors.Is(err, service.ErrMiniProgramVersionNotUploaded):
		return http.StatusConflict, err.Error()
	case errors.Is(err, service.ErrMiniProgramMissingAuditID):
		return http.StatusConflict, err.Error()
	case errors.Is(err, service.ErrMiniProgramProviderUnavailable):
		return http.StatusBadGateway, err.Error()
	default:
		return http.StatusInternalServerError, err.Error()
	}
}
