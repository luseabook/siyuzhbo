package handler

import (
	"net/http"
	"strconv"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// OperatorHandler handles operator HTTP requests
type OperatorHandler struct {
	service *service.OperatorService
}

// NewOperatorHandler creates a new OperatorHandler
func NewOperatorHandler(service *service.OperatorService) *OperatorHandler {
	return &OperatorHandler{service: service}
}

// List lists operators for a tenant
// GET /admin/tenants/:tenant_id/operators
func (h *OperatorHandler) List(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	result, err := h.service.List(c.Request().Context(), tenantID, page, perPage)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to list operators",
		})
	}

	return c.JSON(http.StatusOK, result)
}

// Create creates a new operator
// POST /admin/tenants/:tenant_id/operators
func (h *OperatorHandler) Create(c echo.Context) error {
	tenantID := c.Param("tenant_id")

	var req models.CreateOperatorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4001,
			"message": "invalid request body",
		})
	}

	if req.Phone == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4002,
			"message": "phone is required",
		})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4003,
			"message": "name is required",
		})
	}

	operator, err := h.service.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrOperatorAlreadyExists {
			return c.JSON(http.StatusConflict, map[string]interface{}{
				"code":    4091,
				"message": "该手机号已存在",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to create operator: " + err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, operator)
}

// GetByID gets an operator by ID
// GET /admin/tenants/:tenant_id/operators/:id
func (h *OperatorHandler) GetByID(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	operatorID := c.Param("id")

	operator, err := h.service.GetByID(c.Request().Context(), tenantID, operatorID)
	if err != nil {
		if err == repository.ErrOperatorNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    4041,
				"message": "operator not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to get operator",
		})
	}

	return c.JSON(http.StatusOK, operator)
}

// Update updates an operator
// PUT /admin/tenants/:tenant_id/operators/:id
func (h *OperatorHandler) Update(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	operatorID := c.Param("id")

	var req models.UpdateOperatorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4001,
			"message": "invalid request body",
		})
	}

	operator, err := h.service.Update(c.Request().Context(), tenantID, operatorID, &req)
	if err != nil {
		if err == repository.ErrOperatorNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    4041,
				"message": "operator not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to update operator",
		})
	}

	return c.JSON(http.StatusOK, operator)
}

// ResetPassword resets operator password to phone number
// POST /admin/tenants/:tenant_id/operators/:id/reset-password
func (h *OperatorHandler) ResetPassword(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	operatorID := c.Param("id")

	if err := h.service.ResetPassword(c.Request().Context(), tenantID, operatorID); err != nil {
		if err == repository.ErrOperatorNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    4041,
				"message": "operator not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to reset password",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "密码已重置为手机号",
	})
}

// Delete deletes an operator
// DELETE /admin/tenants/:tenant_id/operators/:id
func (h *OperatorHandler) Delete(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	operatorID := c.Param("id")

	if err := h.service.Delete(c.Request().Context(), tenantID, operatorID); err != nil {
		if err == repository.ErrOperatorNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    4041,
				"message": "operator not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to delete operator",
		})
	}

	return c.NoContent(http.StatusNoContent)
}
