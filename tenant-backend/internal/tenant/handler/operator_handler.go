package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// OperatorHandler handles operator management endpoints
type OperatorHandler struct {
	operatorService *service.OperatorPermissionService
}

// NewOperatorHandler creates a new OperatorHandler
func NewOperatorHandler(operatorService *service.OperatorPermissionService) *OperatorHandler {
	return &OperatorHandler{operatorService: operatorService}
}

// CreateOperatorRequest represents the request to create an operator
type CreateOperatorHandlerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	RoleID   string `json:"role_id"`
}

// UpdateOperatorHandlerRequest represents the request to update an operator
type UpdateOperatorHandlerRequest struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
	RoleID string `json:"role_id"`
	Status int    `json:"status"`
}

// AssignPermissionsRequest represents the request to assign permissions
type AssignPermissionsRequest struct {
	RoleID string `json:"role_id"`
}

// ResetPasswordRequest represents the request to reset password
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

// ListOperators handles GET /operators
// Returns a paginated list of operators
// **Validates: Requirements 3.1**
func (h *OperatorHandler) ListOperators(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	keyword := c.QueryParam("keyword")
	status := -1 // -1 means all statuses
	if s := c.QueryParam("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status = parsed
		}
	}
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	list, total, err := h.operatorService.GetOperatorList(c.Request().Context(), tenantID, keyword, status, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data": map[string]interface{}{
			"list":  list,
			"total": total,
		},
	})
}


// GetOperator handles GET /operators/:id
// Returns a single operator by ID
// **Validates: Requirements 3.1**
func (h *OperatorHandler) GetOperator(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := c.Param("id")

	operator, err := h.operatorService.GetOperatorByID(c.Request().Context(), tenantID, operatorID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"code":    404,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    operator,
	})
}

// CreateOperator handles POST /operators
// Creates a new operator
// **Validates: Requirements 3.1**
func (h *OperatorHandler) CreateOperator(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateOperatorHandlerRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.Username == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "用户名不能为空",
		})
	}

	if req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "密码不能为空",
		})
	}

	serviceReq := &service.CreateOperatorRequest{
		Username: req.Username,
		Password: req.Password,
		Name:     req.Name,
		Phone:    req.Phone,
		Email:    req.Email,
		RoleID:   req.RoleID,
	}

	operator, err := h.operatorService.CreateOperator(c.Request().Context(), tenantID, serviceReq)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "创建成功",
		"data":    operator,
	})
}

// UpdateOperator handles PUT /operators/:id
// Updates an existing operator
// **Validates: Requirements 3.1**
func (h *OperatorHandler) UpdateOperator(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := c.Param("id")

	var req UpdateOperatorHandlerRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.Status != 0 && req.Status != 1 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "状态值无效",
		})
	}

	serviceReq := &service.UpdateOperatorRequest{
		Name:   req.Name,
		Phone:  req.Phone,
		Email:  req.Email,
		RoleID: req.RoleID,
		Status: req.Status,
	}

	err := h.operatorService.UpdateOperator(c.Request().Context(), tenantID, operatorID, serviceReq)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "更新成功",
	})
}

// DeleteOperator handles DELETE /operators/:id
// Deletes an operator
// **Validates: Requirements 3.1**
func (h *OperatorHandler) DeleteOperator(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := c.Param("id")

	err := h.operatorService.DeleteOperator(c.Request().Context(), tenantID, operatorID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "删除成功",
	})
}

// ResetPassword handles POST /operators/:id/reset-password
// Resets an operator's password
// **Validates: Requirements 3.1**
func (h *OperatorHandler) ResetPassword(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := c.Param("id")

	var req ResetPasswordRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.NewPassword == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "新密码不能为空",
		})
	}

	err := h.operatorService.ResetOperatorPassword(c.Request().Context(), tenantID, operatorID, req.NewPassword)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "密码重置成功",
	})
}


// AssignPermissions handles POST /operators/:id/permissions
// Assigns a role (and its permissions) to an operator
// **Validates: Requirements 3.2**
func (h *OperatorHandler) AssignPermissions(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := c.Param("id")

	var req AssignPermissionsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	err := h.operatorService.AssignPermissions(c.Request().Context(), tenantID, operatorID, req.RoleID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "权限分配成功",
	})
}

// GetOperatorPermissions handles GET /operators/:id/permissions
// Returns the list of permissions for an operator
// **Validates: Requirements 3.3**
func (h *OperatorHandler) GetOperatorPermissions(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := c.Param("id")

	permissions, err := h.operatorService.GetOperatorPermissions(c.Request().Context(), tenantID, operatorID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    permissions,
	})
}


// DisableOperator handles POST /operators/:id/disable
// Disables an operator account and terminates all active sessions
// **Validates: Requirements 3.6**
func (h *OperatorHandler) DisableOperator(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := c.Param("id")

	err := h.operatorService.DisableOperator(c.Request().Context(), tenantID, operatorID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "操作员已禁用",
	})
}

// EnableOperator handles POST /operators/:id/enable
// Enables a disabled operator account
// **Validates: Requirements 3.6**
func (h *OperatorHandler) EnableOperator(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := c.Param("id")

	err := h.operatorService.EnableOperator(c.Request().Context(), tenantID, operatorID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "操作员已启用",
	})
}

// GetAllPermissions handles GET /permissions
// Returns all available permissions in the system
// **Validates: Requirements 3.2**
func (h *OperatorHandler) GetAllPermissions(c echo.Context) error {
	permissions := h.operatorService.GetAllPermissions()

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    permissions,
	})
}

// ==================== Role Management ====================

// CreateRoleHandlerRequest represents the request to create a role
type CreateRoleHandlerRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// UpdateRoleHandlerRequest represents the request to update a role
type UpdateRoleHandlerRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// ListRoles handles GET /roles
// Returns a list of all roles
// **Validates: Requirements 3.2**
func (h *OperatorHandler) ListRoles(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	list, err := h.operatorService.GetRoleList(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    list,
	})
}

// GetRole handles GET /roles/:id
// Returns a single role by ID
// **Validates: Requirements 3.2**
func (h *OperatorHandler) GetRole(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	roleID := c.Param("id")

	role, err := h.operatorService.GetRoleByID(c.Request().Context(), tenantID, roleID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"code":    404,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    role,
	})
}

// CreateRole handles POST /roles
// Creates a new role
// **Validates: Requirements 3.2**
func (h *OperatorHandler) CreateRole(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateRoleHandlerRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "角色名称不能为空",
		})
	}

	serviceReq := &service.CreateRoleRequest{
		Name:        req.Name,
		Description: req.Description,
		Permissions: req.Permissions,
	}

	role, err := h.operatorService.CreateRole(c.Request().Context(), tenantID, serviceReq)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "创建成功",
		"data":    role,
	})
}

// UpdateRole handles PUT /roles/:id
// Updates an existing role
// **Validates: Requirements 3.2**
func (h *OperatorHandler) UpdateRole(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	roleID := c.Param("id")

	var req UpdateRoleHandlerRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "角色名称不能为空",
		})
	}

	serviceReq := &service.UpdateRoleRequest{
		Name:        req.Name,
		Description: req.Description,
		Permissions: req.Permissions,
	}

	err := h.operatorService.UpdateRole(c.Request().Context(), tenantID, roleID, serviceReq)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "更新成功",
	})
}

// DeleteRole handles DELETE /roles/:id
// Deletes a role
// **Validates: Requirements 3.2**
func (h *OperatorHandler) DeleteRole(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	roleID := c.Param("id")

	err := h.operatorService.DeleteRole(c.Request().Context(), tenantID, roleID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "删除成功",
	})
}
