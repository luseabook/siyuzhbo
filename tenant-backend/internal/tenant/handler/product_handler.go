package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// ProductHandler handles product HTTP requests
type ProductHandler struct {
	productService    *service.ProductService
	commissionService *service.CommissionService
}

// NewProductHandler creates a new ProductHandler
func NewProductHandler(productService *service.ProductService, commissionService *service.CommissionService) *ProductHandler {
	return &ProductHandler{
		productService:    productService,
		commissionService: commissionService,
	}
}

// Create creates a new product
// POST /api/v1/operator/products
// Requirements 9.1: Create product with name, price, stock, images, description, category
func (h *ProductHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product name is required")
	}
	if req.Price <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "product price must be greater than 0")
	}

	product, err := h.productService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrProductAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "product with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create product")
	}

	return c.JSON(http.StatusCreated, product)
}

// GetByID gets a product by ID
// GET /api/v1/operator/products/:id
func (h *ProductHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	product, err := h.productService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get product")
	}

	return c.JSON(http.StatusOK, product)
}

// Update updates a product
// PUT /api/v1/operator/products/:id
// Requirements 9.2: Update product information
func (h *ProductHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.UpdateProductRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	product, err := h.productService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update product")
	}

	return c.JSON(http.StatusOK, product)
}

// Delete soft deletes a product
// DELETE /api/v1/operator/products/:id
// Requirements 9.3: Soft delete product
func (h *ProductHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.productService.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete product")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product deleted successfully"})
}

// List lists products with pagination
// GET /api/v1/operator/products
func (h *ProductHandler) List(c echo.Context) error {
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

	filter := &models.ProductFilter{
		Name:       c.QueryParam("name"),
		CategoryID: c.QueryParam("category_id"),
		BrandID:    c.QueryParam("brand_id"),
		Status:     models.ProductStatus(c.QueryParam("status")),
		Page:       page,
		PerPage:    perPage,
	}

	// Parse boolean filters
	if isVirtual := c.QueryParam("is_virtual"); isVirtual != "" {
		v := isVirtual == "true"
		filter.IsVirtual = &v
	}
	if isHot := c.QueryParam("is_hot"); isHot != "" {
		v := isHot == "true"
		filter.IsHot = &v
	}
	if isNew := c.QueryParam("is_new"); isNew != "" {
		v := isNew == "true"
		filter.IsNew = &v
	}
	if isBest := c.QueryParam("is_best"); isBest != "" {
		v := isBest == "true"
		filter.IsBest = &v
	}

	// Parse price filters
	if minPrice := c.QueryParam("min_price"); minPrice != "" {
		if v, err := strconv.ParseFloat(minPrice, 64); err == nil {
			filter.MinPrice = &v
		}
	}
	if maxPrice := c.QueryParam("max_price"); maxPrice != "" {
		if v, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			filter.MaxPrice = &v
		}
	}

	result, err := h.productService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list products")
	}

	return c.JSON(http.StatusOK, result)
}

// SetOnline sets product status to online
// POST /api/v1/operator/products/:id/online
// Requirements 9.4: Online product
func (h *ProductHandler) SetOnline(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.productService.SetOnline(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to set product online")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product set online successfully"})
}

// SetOffline sets product status to offline
// POST /api/v1/operator/products/:id/offline
// Requirements 9.5: Offline product
func (h *ProductHandler) SetOffline(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.productService.SetOffline(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to set product offline")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product set offline successfully"})
}


// BatchUpdateStatus batch updates product status
// POST /api/v1/operator/products/batch/status
// Requirements 9.14, 9.15, 9.16: Batch online/offline/delete
func (h *ProductHandler) BatchUpdateStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.BatchProductStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.ProductIDs) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "product IDs are required")
	}
	if req.Status == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "status is required")
	}

	affected, err := h.productService.BatchUpdateStatus(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to batch update product status")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":  "batch status update successful",
		"affected": affected,
	})
}

// UpdateStock updates product or SKU stock
// PUT /api/v1/operator/products/:id/stock
// Requirements 9.6, 9.18: Stock management
func (h *ProductHandler) UpdateStock(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.UpdateProductStockRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	result, err := h.productService.UpdateStock(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		if err == repository.ErrSKUNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "SKU not found")
		}
		if err == repository.ErrInsufficientStock {
			return echo.NewHTTPError(http.StatusBadRequest, "insufficient stock")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update stock")
	}

	return c.JSON(http.StatusOK, result)
}

// GenerateSKUs generates SKU combinations from specs
// POST /api/v1/operator/products/generate-skus
// Requirements 9.7: Generate SKU combinations
func (h *ProductHandler) GenerateSKUs(c echo.Context) error {
	var req models.GenerateSKUsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Specs) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "specs are required")
	}

	result, err := h.productService.GenerateSKUs(c.Request().Context(), &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to generate SKUs")
	}

	return c.JSON(http.StatusOK, result)
}

// BatchSetLabels batch sets labels for products
// POST /api/v1/operator/products/batch/labels
// Requirements 9.17: Batch set product labels
func (h *ProductHandler) BatchSetLabels(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.BatchProductLabelRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.ProductIDs) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "product IDs are required")
	}

	affected, err := h.productService.BatchSetLabels(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to batch set labels")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":  "batch labels set successful",
		"affected": affected,
	})
}

// UpdateRecommendFlags updates product recommendation flags
// PUT /api/v1/operator/products/:id/recommend
// Requirements 9.20: Set product as hot/best/new/recommend
func (h *ProductHandler) UpdateRecommendFlags(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.ProductRecommendRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.productService.UpdateRecommendFlags(c.Request().Context(), tenantID, id, &req); err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update recommend flags")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "recommend flags updated successfully"})
}

// UpdateLimits updates product purchase limits
// PUT /api/v1/operator/products/:id/limits
// Requirements 9.8, 9.22: Set limit buy and min buy
func (h *ProductHandler) UpdateLimits(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.ProductLimitRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.productService.UpdateLimits(c.Request().Context(), tenantID, id, &req); err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update limits")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "limits updated successfully"})
}

// UpdateVirtualConfig updates virtual product configuration
// PUT /api/v1/operator/products/:id/virtual
// Requirements 9.10: Virtual product field configuration
func (h *ProductHandler) UpdateVirtualConfig(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.VirtualProductConfig
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.productService.UpdateVirtualConfig(c.Request().Context(), tenantID, id, &req); err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update virtual config")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "virtual config updated successfully"})
}

// GetSKUs gets all SKUs for a product
// GET /api/v1/operator/products/:id/skus
func (h *ProductHandler) GetSKUs(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	skus, err := h.productService.GetSKUs(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get SKUs")
	}

	return c.JSON(http.StatusOK, skus)
}

// UserListProducts lists products for user/shop endpoints
// GET /api/v1/user/shop/products
func (h *ProductHandler) UserListProducts(c echo.Context) error {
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

	// 支持 keyword 或 name 参数进行搜索
	searchKeyword := c.QueryParam("keyword")
	if searchKeyword == "" {
		searchKeyword = c.QueryParam("name")
	}

	// Only show online products to users
	filter := &models.ProductFilter{
		Name:       searchKeyword,
		CategoryID: c.QueryParam("category_id"),
		BrandID:    c.QueryParam("brand_id"),
		Status:     models.ProductStatusOnline,
		Page:       page,
		PerPage:    perPage,
	}

	// Parse boolean filters
	if isHot := c.QueryParam("is_hot"); isHot != "" {
		v := isHot == "true"
		filter.IsHot = &v
	}
	if isNew := c.QueryParam("is_new"); isNew != "" {
		v := isNew == "true"
		filter.IsNew = &v
	}
	if isBest := c.QueryParam("is_best"); isBest != "" {
		v := isBest == "true"
		filter.IsBest = &v
	}

	result, err := h.productService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list products")
	}

	return c.JSON(http.StatusOK, result)
}

// UserGetProduct gets a product detail for user/shop endpoints
// GET /api/v1/user/shop/products/:id
func (h *ProductHandler) UserGetProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	product, err := h.productService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get product")
	}

	// Only show online products to users
	if product.Status != models.ProductStatusOnline {
		return echo.NewHTTPError(http.StatusNotFound, "product not found")
	}

	return c.JSON(http.StatusOK, product)
}

// GetMiniProgramQRCode generates mini program QR code for a product
// GET /api/v1/operator/products/:id/qrcode
func (h *ProductHandler) GetMiniProgramQRCode(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	// Verify product exists
	_, err := h.productService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get product")
	}

	// Generate QR code
	qrcode, err := h.productService.GetMiniProgramQRCode(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// Return as image
	c.Response().Header().Set("Content-Type", "image/png")
	c.Response().Header().Set("Content-Disposition", "inline; filename=qrcode.png")
	return c.Blob(http.StatusOK, "image/png", qrcode)
}

// CopyProduct copies a product with all its data
// POST /api/v1/operator/products/:id/copy
// Requirements 1.1: Product copy functionality
func (h *ProductHandler) CopyProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	// Copy product
	newProduct, err := h.productService.CopyProduct(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to copy product: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "商品复制成功",
		"data":    newProduct,
	})
}


// GetProductCommission gets commission policy for a product
// GET /api/v1/operator/products/:id/commission
// Requirements 2.1, 2.2: Get product commission settings
func (h *ProductHandler) GetProductCommission(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	// Verify product exists
	_, err := h.productService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get product")
	}

	// Get commission policy
	policy, err := h.commissionService.GetProductCommission(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get commission policy: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": policy,
	})
}

// UpdateProductCommission updates commission policy for a product
// PUT /api/v1/operator/products/:id/commission
// Requirements 2.1, 2.2, 2.3: Update product commission settings
func (h *ProductHandler) UpdateProductCommission(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.UpdateCommissionPolicyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Verify product exists
	_, err := h.productService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get product")
	}

	// Update commission policy
	policy, err := h.commissionService.UpdateProductCommission(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "分佣策略更新成功",
		"data":    policy,
	})
}
