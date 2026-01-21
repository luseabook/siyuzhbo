package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// RobotHandler handles robot HTTP requests
type RobotHandler struct {
	robotService *service.RobotService
}

// NewRobotHandler creates a new RobotHandler
func NewRobotHandler(robotService *service.RobotService) *RobotHandler {
	return &RobotHandler{robotService: robotService}
}

// Create creates a new robot
func (h *RobotHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateRobotRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Nickname == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "nickname is required")
	}

	robot, err := h.robotService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrRobotAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "robot with this nickname already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create robot")
	}

	return c.JSON(http.StatusCreated, robot)
}

// GetByID gets a robot by ID
func (h *RobotHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot ID is required")
	}

	robot, err := h.robotService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrRobotNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "robot not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get robot")
	}

	return c.JSON(http.StatusOK, robot)
}

// Update updates a robot
func (h *RobotHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot ID is required")
	}

	var req models.UpdateRobotRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	robot, err := h.robotService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrRobotNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "robot not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update robot")
	}

	return c.JSON(http.StatusOK, robot)
}

// Delete deletes a robot
func (h *RobotHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot ID is required")
	}

	if err := h.robotService.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrRobotNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "robot not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete robot")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "robot deleted successfully"})
}

// List lists robots with pagination
func (h *RobotHandler) List(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.RobotFilter{
		Nickname: c.QueryParam("nickname"),
		Page:     page,
		PerPage:  perPage,
	}

	result, err := h.robotService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list robots")
	}

	return c.JSON(http.StatusOK, result)
}

// ListAll lists all robots without pagination
func (h *RobotHandler) ListAll(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	robots, err := h.robotService.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list robots")
	}

	return c.JSON(http.StatusOK, robots)
}

// Import imports robots from a file or batch data
func (h *RobotHandler) Import(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req struct {
		Robots []models.CreateRobotRequest `json:"robots"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Robots) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "no robots to import")
	}

	var created []*models.Robot
	var errors []string
	for i, robotReq := range req.Robots {
		robot, err := h.robotService.Create(c.Request().Context(), tenantID, &robotReq)
		if err != nil {
			errors = append(errors, "robot "+strconv.Itoa(i+1)+": "+err.Error())
			continue
		}
		created = append(created, robot)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"created": len(created),
		"failed":  len(errors),
		"errors":  errors,
		"robots":  created,
	})
}

// UpdateContent updates robot content/messages
func (h *RobotHandler) UpdateContent(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot ID is required")
	}

	var req struct {
		Content []string `json:"content"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Update robot with new content
	updateReq := &models.UpdateRobotRequest{
		Content: &req.Content,
	}

	robot, err := h.robotService.Update(c.Request().Context(), tenantID, id, updateReq)
	if err != nil {
		if err == repository.ErrRobotNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "robot not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update robot content")
	}

	return c.JSON(http.StatusOK, robot)
}

// AddToRoom adds a robot to a room
func (h *RobotHandler) AddToRoom(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.AddRoomRobotRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.RobotID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot ID is required")
	}

	roomRobot, err := h.robotService.AddRobotToRoom(c.Request().Context(), tenantID, roomID, &req)
	if err != nil {
		if err == repository.ErrRobotNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "robot not found")
		}
		if err == repository.ErrRoomRobotExists {
			return echo.NewHTTPError(http.StatusConflict, "robot already assigned to this room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to add robot to room")
	}

	return c.JSON(http.StatusCreated, roomRobot)
}

// RemoveFromRoom removes a robot from a room
func (h *RobotHandler) RemoveFromRoom(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	robotID := c.Param("rid")
	if roomID == "" || robotID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID and robot ID are required")
	}

	if err := h.robotService.RemoveRobotFromRoom(c.Request().Context(), tenantID, roomID, robotID); err != nil {
		if err == repository.ErrRoomRobotNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "robot not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to remove robot from room")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "robot removed from room successfully"})
}

// ListRoomRobots lists robots in a room
func (h *RobotHandler) ListRoomRobots(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.RoomRobotFilter{
		RobotID: c.QueryParam("robot_id"),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.robotService.ListRoomRobots(c.Request().Context(), tenantID, roomID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list room robots")
	}

	return c.JSON(http.StatusOK, result)
}

// UpdateRoomRobot updates a room robot configuration
func (h *RobotHandler) UpdateRoomRobot(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomRobotID := c.Param("rid")
	if roomRobotID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room robot ID is required")
	}

	var req models.UpdateRoomRobotRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	roomRobot, err := h.robotService.UpdateRoomRobot(c.Request().Context(), tenantID, roomRobotID, &req)
	if err != nil {
		if err == repository.ErrRoomRobotNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "robot not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update room robot")
	}

	return c.JSON(http.StatusOK, roomRobot)
}

// SendMessage sends a message as a robot
func (h *RobotHandler) SendMessage(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	robotID := c.Param("rid")
	if roomID == "" || robotID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID and robot ID are required")
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	message, err := h.robotService.SendMessage(c.Request().Context(), tenantID, roomID, robotID, req.Content)
	if err != nil {
		if err == repository.ErrRoomRobotNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "robot not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to send message")
	}

	return c.JSON(http.StatusOK, message)
}
