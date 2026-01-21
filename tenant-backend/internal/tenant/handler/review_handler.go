package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// ReviewHandler handles product review HTTP requests
type ReviewHandler struct {
	reviewService *service.ReviewService
}

// NewReviewHandler creates a new ReviewHandler
func NewReviewHandler(reviewService *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviewService: reviewService}
}

// ListByProduct lists reviews for a product
// GET /api/v1/public/shop/products/:id/reviews
func (h *ReviewHandler) ListByProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	productID := c.Param("id")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	result, err := h.reviewService.ListByProduct(c.Request().Context(), tenantID, productID, page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list reviews")
	}

	return c.JSON(http.StatusOK, result)
}
