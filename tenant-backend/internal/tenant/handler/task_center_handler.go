package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// TaskCenterHandler 任务中心 Handler
type TaskCenterHandler struct {
	service *service.TaskCenterService
}

// NewTaskCenterHandler 创建任务中心 Handler
func NewTaskCenterHandler(svc *service.TaskCenterService) *TaskCenterHandler {
	return &TaskCenterHandler{service: svc}
}

// ListConfigs 获取所有任务配置
func (h *TaskCenterHandler) ListConfigs(c echo.Context) error {
	schema := middleware.GetSchema(c)
	items, err := h.service.ListConfigs(c.Request().Context(), schema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "查询失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": items})
}

// CreateConfig 创建任务配置
func (h *TaskCenterHandler) CreateConfig(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreateTaskConfigRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误",
		})
	}
	if req.Name == "" || req.Type == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "任务名称和类型为必填",
		})
	}
	item, err := h.service.CreateConfig(c.Request().Context(), schema, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "创建失败",
		})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

// UpdateConfig 更新任务配置
func (h *TaskCenterHandler) UpdateConfig(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	var req service.UpdateTaskConfigRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误",
		})
	}
	if err := h.service.UpdateConfig(c.Request().Context(), schema, id, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "更新失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "更新成功"})
}

// DeleteConfig 删除任务配置
func (h *TaskCenterHandler) DeleteConfig(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	if err := h.service.DeleteConfig(c.Request().Context(), schema, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "删除失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ListRecords 任务完成记录
func (h *TaskCenterHandler) ListRecords(c echo.Context) error {
	schema := middleware.GetSchema(c)
	taskType := c.QueryParam("task_type")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	items, total, err := h.service.ListRecords(c.Request().Context(), schema, taskType, page, pageSize)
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
