package handler

import (
	"errors"
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

type ContentHandler struct {
	service *service.ContentService
}

func NewContentHandler(svc *service.ContentService) *ContentHandler {
	return &ContentHandler{service: svc}
}

func parsePageInt(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}
	if parsed, err := strconv.Atoi(value); err == nil {
		return parsed
	}
	return defaultValue
}

func (h *ContentHandler) ListCategories(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	list, total, err := h.service.ListCategories(c.Request().Context(), tenantSchema, service.ArticleCategoryFilter{
		Keyword: c.QueryParam("keyword"),
		Status:  c.QueryParam("status"),
		Page:    parsePageInt(c.QueryParam("page"), 1),
		PerPage: parsePageInt(c.QueryParam("per_page"), 20),
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"total":    total,
		"page":     parsePageInt(c.QueryParam("page"), 1),
		"per_page": parsePageInt(c.QueryParam("per_page"), 20),
		"data":     list,
	})
}

func (h *ContentHandler) ListAllCategories(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	list, err := h.service.GetAllCategories(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, list)
}

func (h *ContentHandler) GetCategory(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	item, err := h.service.GetCategory(c.Request().Context(), tenantSchema, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"error": "分类不存在"})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *ContentHandler) CreateCategory(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	var req service.ArticleCategory
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"error": "invalid request"})
	}
	item, err := h.service.CreateCategory(c.Request().Context(), tenantSchema, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *ContentHandler) UpdateCategory(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	var req service.ArticleCategory
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"error": "invalid request"})
	}
	item, err := h.service.UpdateCategory(c.Request().Context(), tenantSchema, c.Param("id"), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *ContentHandler) DeleteCategory(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if err := h.service.DeleteCategory(c.Request().Context(), tenantSchema, c.Param("id")); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]interface{}{"error": "分类不存在"})
		}
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
	}
	return c.NoContent(http.StatusOK)
}

func (h *ContentHandler) ListArticles(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	page := parsePageInt(c.QueryParam("page"), 1)
	perPage := parsePageInt(c.QueryParam("per_page"), 20)
	list, total, err := h.service.ListArticles(c.Request().Context(), tenantSchema, service.ArticleFilter{
		CategoryID: c.QueryParam("category_id"),
		Keyword:    c.QueryParam("keyword"),
		Status:     c.QueryParam("status"),
		StartDate:  c.QueryParam("start_date"),
		EndDate:    c.QueryParam("end_date"),
		Page:       page,
		PerPage:    perPage,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"total":    total,
		"page":     page,
		"per_page": perPage,
		"data":     list,
	})
}

func (h *ContentHandler) GetArticle(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	item, err := h.service.GetArticle(c.Request().Context(), tenantSchema, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"error": "文章不存在"})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *ContentHandler) CreateArticle(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	var req service.Article
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"error": "invalid request"})
	}
	item, err := h.service.CreateArticle(c.Request().Context(), tenantSchema, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *ContentHandler) UpdateArticle(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	var req service.Article
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"error": "invalid request"})
	}
	item, err := h.service.UpdateArticle(c.Request().Context(), tenantSchema, c.Param("id"), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *ContentHandler) DeleteArticle(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if err := h.service.DeleteArticle(c.Request().Context(), tenantSchema, c.Param("id")); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.NoContent(http.StatusOK)
}

func (h *ContentHandler) UpdateArticleStatus(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"error": "invalid request"})
	}
	item, err := h.service.UpdateArticleStatus(c.Request().Context(), tenantSchema, c.Param("id"), req.Status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *ContentHandler) GetArticleStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	stats, err := h.service.GetArticleStatistics(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stats)
}
