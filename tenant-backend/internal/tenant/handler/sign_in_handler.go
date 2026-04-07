package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// SignInHandler 签到管理 Handler
type SignInHandler struct {
	service *service.SignInService
}

// NewSignInHandler 创建签到 Handler
func NewSignInHandler(svc *service.SignInService) *SignInHandler {
	return &SignInHandler{service: svc}
}

// GetConfig 获取签到配置
func (h *SignInHandler) GetConfig(c echo.Context) error {
	schema := middleware.GetSchema(c)
	cfg, err := h.service.GetConfig(c.Request().Context(), schema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "获取签到配置失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": cfg})
}

// UpdateConfig 更新签到配置
func (h *SignInHandler) UpdateConfig(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.UpdateSignInConfigRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误",
		})
	}
	if err := h.service.UpdateConfig(c.Request().Context(), schema, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "保存失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "保存成功"})
}

// ListRecords 签到记录
func (h *SignInHandler) ListRecords(c echo.Context) error {
	schema := middleware.GetSchema(c)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	dateStr := c.QueryParam("date")

	items, total, err := h.service.ListRecords(c.Request().Context(), schema, page, pageSize, dateStr)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "查询失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{"items": items, "total": total},
	})
}

// UserSignIn 用户签到（C端）
func (h *SignInHandler) UserSignIn(c echo.Context) error {
	schema := middleware.GetSchema(c)
	userID := c.Get("user_id").(string)
	result, err := h.service.UserSignIn(c.Request().Context(), schema, userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result})
}
