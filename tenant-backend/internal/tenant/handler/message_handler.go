package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// MessageHandler handles message-related requests
type MessageHandler struct {
	service *service.MessageService
}

// NewMessageHandler creates a new message handler
func NewMessageHandler(svc *service.MessageService) *MessageHandler {
	return &MessageHandler{service: svc}
}

// ListSiteMessages returns site messages with pagination
func (h *MessageHandler) ListSiteMessages(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	messages, total, err := h.service.ListSiteMessages(c.Request().Context(), tenantSchema, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get messages: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  messages,
			"total": total,
		},
	})
}

// CreateSiteMessage creates a new site message
func (h *MessageHandler) CreateSiteMessage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var req struct {
		Title      string   `json:"title"`
		Content    string   `json:"content"`
		Type       string   `json:"type"`
		TargetType string   `json:"target_type"`
		TargetIDs  []string `json:"target_ids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	message, err := h.service.CreateSiteMessage(c.Request().Context(), tenantSchema, req.Title, req.Content, req.Type, req.TargetType, req.TargetIDs)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to create: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    message,
	})
}

// SendSiteMessage sends a site message
func (h *MessageHandler) SendSiteMessage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	err := h.service.SendSiteMessage(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to send: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

// DeleteSiteMessage deletes a site message
func (h *MessageHandler) DeleteSiteMessage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	err := h.service.DeleteSiteMessage(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to delete: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

// GetSubscribeTemplates returns subscribe message templates
func (h *MessageHandler) GetSubscribeTemplates(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	templates, err := h.service.GetSubscribeTemplates(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get templates: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": templates,
	})
}

// UpdateSubscribeTemplates updates subscribe message templates
func (h *MessageHandler) UpdateSubscribeTemplates(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var req struct {
		Type       string `json:"type"`
		TemplateID string `json:"template_id"`
		Enabled    bool   `json:"enabled"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	err := h.service.UpdateSubscribeTemplate(c.Request().Context(), tenantSchema, req.Type, req.TemplateID, req.Enabled)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to update: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

// ListSubscribeLogs returns subscribe message logs
func (h *MessageHandler) ListSubscribeLogs(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{"list": []interface{}{}, "total": 0},
	})
}

// GetSMSConfig returns SMS configuration
func (h *MessageHandler) GetSMSConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	config, err := h.service.GetSMSConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get config: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": config,
	})
}

// UpdateSMSConfig updates SMS configuration
func (h *MessageHandler) UpdateSMSConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var cfg service.SMSConfig
	if err := c.Bind(&cfg); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	err := h.service.UpdateSMSConfig(c.Request().Context(), tenantSchema, cfg)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to update: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

// ListSMSTemplates returns SMS templates
func (h *MessageHandler) ListSMSTemplates(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	templates, err := h.service.ListSMSTemplates(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get templates: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list": templates,
		},
	})
}

// CreateSMSTemplate creates a new SMS template
func (h *MessageHandler) CreateSMSTemplate(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var req struct {
		TemplateID string `json:"template_id"`
		Name       string `json:"name"`
		Content    string `json:"content"`
		Type       string `json:"type"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	template, err := h.service.CreateSMSTemplate(c.Request().Context(), tenantSchema, req.TemplateID, req.Name, req.Content, req.Type)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to create: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    template,
	})
}

// UpdateSMSTemplate updates an SMS template
func (h *MessageHandler) UpdateSMSTemplate(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	var req struct {
		TemplateID string `json:"template_id"`
		Name       string `json:"name"`
		Content    string `json:"content"`
		Enabled    bool   `json:"enabled"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	err := h.service.UpdateSMSTemplate(c.Request().Context(), tenantSchema, id, req.TemplateID, req.Name, req.Content, req.Enabled)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to update: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

// DeleteSMSTemplate deletes an SMS template
func (h *MessageHandler) DeleteSMSTemplate(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	err := h.service.DeleteSMSTemplate(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to delete: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

// ListSMSLogs returns SMS logs
func (h *MessageHandler) ListSMSLogs(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	logs, total, err := h.service.ListSMSLogs(c.Request().Context(), tenantSchema, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get logs: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  logs,
			"total": total,
		},
	})
}
