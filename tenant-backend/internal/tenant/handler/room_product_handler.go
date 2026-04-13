package handler

import (
	"errors"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/websocket"

	"github.com/labstack/echo/v4"
)

// RoomProductHandler handles room product HTTP requests
// Requirements 14.1-14.9: Live room product management
type RoomProductHandler struct {
	roomProductService *service.RoomProductService
	wsHub              *websocket.Hub
}

var errInvalidExternalRoomProductURL = errors.New("external room product url must be a valid https url")

// NewRoomProductHandler creates a new RoomProductHandler
func NewRoomProductHandler(roomProductService *service.RoomProductService, wsHub *websocket.Hub) *RoomProductHandler {
	return &RoomProductHandler{
		roomProductService: roomProductService,
		wsHub:              wsHub,
	}
}

// List lists all products in a live room
// GET /api/v1/operator/rooms/:id/products
// Requirements 14.9: Support filtering by product name
func (h *RoomProductHandler) List(c echo.Context) error {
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

	var isOnline *bool
	if c.QueryParam("is_online") != "" {
		val := c.QueryParam("is_online") == "true"
		isOnline = &val
	}

	filter := &models.RoomProductFilter{
		ProductName: c.QueryParam("product_name"),
		IsOnline:    isOnline,
		Page:        page,
		PerPage:     perPage,
	}

	result, err := h.roomProductService.ListProducts(c.Request().Context(), tenantID, roomID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list room products")
	}

	return c.JSON(http.StatusOK, result)
}

// Add adds a product to a live room
// POST /api/v1/operator/rooms/:id/products
// Requirements 14.1: Add product to live room with display order
func (h *RoomProductHandler) Add(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.AddRoomProductRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := validateAddRoomProductRequest(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	rp, err := h.roomProductService.AddProduct(c.Request().Context(), tenantID, roomID, &req)
	if err != nil {
		if err == repository.ErrRoomProductAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "product already exists in this room")
		}
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "room not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, rp)
}

func validateAddRoomProductRequest(req *models.AddRoomProductRequest) error {
	req.ProductType = strings.TrimSpace(req.ProductType)
	req.ProductID = strings.TrimSpace(req.ProductID)
	req.ExternalURL = strings.TrimSpace(req.ExternalURL)
	req.ExternalTitle = strings.TrimSpace(req.ExternalTitle)
	req.ExternalImage = strings.TrimSpace(req.ExternalImage)
	req.ExternalPrice = strings.TrimSpace(req.ExternalPrice)

	if req.ProductType == "" {
		req.ProductType = models.RoomProductTypeInternal
	}

	switch req.ProductType {
	case models.RoomProductTypeInternal:
		if req.ProductID == "" {
			return errors.New("product_id is required")
		}
	case models.RoomProductTypeExternal:
		if req.ExternalURL == "" || req.ExternalTitle == "" {
			return errors.New("external_url and external_title are required")
		}
		if err := validateExternalRoomProductURL(req.ExternalURL); err != nil {
			return err
		}
	default:
		return errors.New("product_type must be internal or external")
	}

	return nil
}

func validateExternalRoomProductURL(rawURL string) error {
	parsedURL, err := neturl.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil {
		return errInvalidExternalRoomProductURL
	}
	if parsedURL.Scheme != "https" || parsedURL.Host == "" {
		return errInvalidExternalRoomProductURL
	}

	return nil
}

// BatchAdd adds multiple products to a live room
// POST /api/v1/operator/rooms/:id/products/batch
func (h *RoomProductHandler) BatchAdd(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.BatchAddRoomProductsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.ProductIDs) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "product_ids is required")
	}

	results, err := h.roomProductService.BatchAddProducts(c.Request().Context(), tenantID, roomID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to add products")
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "products added successfully",
		"count":   len(results),
		"data":    results,
	})
}

// Remove removes a product from a live room
// DELETE /api/v1/operator/rooms/:id/products/:pid
// Requirements 14.2: Remove product from live room
func (h *RoomProductHandler) Remove(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.roomProductService.RemoveProduct(c.Request().Context(), tenantID, roomID, productID); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to remove product")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product removed successfully"})
}

// UpdateSort updates the sort order of products in a room
// PUT /api/v1/operator/rooms/:id/products/sort
// Requirements 14.3: Adjust product display order
func (h *RoomProductHandler) UpdateSort(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.UpdateRoomProductSortRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Updates) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "updates is required")
	}

	if err := h.roomProductService.UpdateSort(c.Request().Context(), tenantID, &req); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update sort order")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "sort order updated successfully"})
}


// SetExplaining sets a product as the currently explaining product
// POST /api/v1/operator/rooms/:id/products/:pid/explain
// Requirements 14.4: Recommend product on screen (highlight at top)
func (h *RoomProductHandler) SetExplaining(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.roomProductService.SetExplaining(c.Request().Context(), tenantID, roomID, productID); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to set explaining")
	}

	// 获取商品信息并通过 WebSocket 推送到直播间
	// Requirements 3.2, 5.6: 包含库存状态，库存为0时标记"已售罄"
	if h.wsHub != nil {
		product, _ := h.roomProductService.GetByRoomAndProduct(c.Request().Context(), tenantID, roomID, productID)
		if product != nil {
			h.wsHub.BroadcastToRoom(tenantID, roomID, "product_explain", map[string]interface{}{
				"room_product_id": product.ID,
				"product_id":    product.ProductID,
				"product_type":  product.ProductType,
				"product_name":  product.ProductName,
				"product_image": product.ProductImage,
				"product_price": product.ProductPrice,
				"price":         product.Price,
				"live_price":    product.LivePrice,
				"external_url":  product.ExternalURL,
				"external_title": product.ExternalTitle,
				"external_image": product.ExternalImage,
				"external_price": product.ExternalPrice,
				"stock":         product.Stock,
				"is_sold_out":   product.IsSoldOut,
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product set as explaining"})
}

// CancelExplaining cancels the explaining status of a product
// DELETE /api/v1/operator/rooms/:id/products/:pid/explain
// Requirements 14.5: Cancel product recommendation
func (h *RoomProductHandler) CancelExplaining(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.roomProductService.CancelExplaining(c.Request().Context(), tenantID, roomID, productID); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to cancel explaining")
	}

	// 通过 WebSocket 推送取消讲解消息
	if h.wsHub != nil {
		h.wsHub.BroadcastToRoom(tenantID, roomID, "product_explain_end", map[string]interface{}{
			"product_id": productID,
		})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "explaining cancelled"})
}

// SetSoldOut marks a product as sold out
// POST /api/v1/operator/rooms/:id/products/:pid/sold-out
// Requirements 14.6: Set product as sold out
func (h *RoomProductHandler) SetSoldOut(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.roomProductService.SetSoldOut(c.Request().Context(), tenantID, roomID, productID); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to set sold out")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product set as sold out"})
}

// HideProduct hides a product from the live room
// POST /api/v1/operator/rooms/:id/products/:pid/hide
// Requirements 14.7: Hide product from live room
func (h *RoomProductHandler) HideProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.roomProductService.HideProduct(c.Request().Context(), tenantID, roomID, productID); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to hide product")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product hidden"})
}

// ShowProduct shows a product in the live room
// POST /api/v1/operator/rooms/:id/products/:pid/show
// Requirements 14.8: Show product in live room
func (h *RoomProductHandler) ShowProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.roomProductService.ShowProduct(c.Request().Context(), tenantID, roomID, productID); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to show product")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product shown"})
}

// UpdateStatus updates the status of a room product
// PUT /api/v1/operator/rooms/:id/products/:pid/status
// Requirements 14.4-14.8: Product status management
func (h *RoomProductHandler) UpdateStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.UpdateRoomProductStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.roomProductService.UpdateStatus(c.Request().Context(), tenantID, roomID, productID, &req); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update status")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "status updated successfully"})
}

// GetExplaining gets the currently explaining product in a room
// GET /api/v1/operator/rooms/:id/products/explaining
func (h *RoomProductHandler) GetExplaining(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	rp, err := h.roomProductService.GetExplainingProduct(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get explaining product")
	}

	if rp == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"message": "no product is currently explaining",
			"data":    nil,
		})
	}

	return c.JSON(http.StatusOK, rp)
}

// UserListProducts lists products in a live room for users
// GET /api/v1/user/live/rooms/:id/products
func (h *RoomProductHandler) UserListProducts(c echo.Context) error {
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

	// Only show online products that are in cart to users
	isOnline := true
	inCart := true
	filter := &models.RoomProductFilter{
		ProductName:           c.QueryParam("product_name"),
		IsOnline:              &isOnline,
		InCart:                &inCart,
		IncludeExternalVisible: true,
		Page:                  page,
		PerPage:               perPage,
	}

	result, err := h.roomProductService.ListProducts(c.Request().Context(), tenantID, roomID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list room products")
	}

	return c.JSON(http.StatusOK, result)
}

// AddToCart adds a product to the shopping cart (visible in mini program)
// POST /api/v1/operator/rooms/:id/products/:pid/cart
func (h *RoomProductHandler) AddToCart(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.roomProductService.AddToCart(c.Request().Context(), tenantID, roomID, productID); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		if err == service.ErrRoomProductCartUnsupported {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to add product to cart")
	}

	// 通过 WebSocket 推送商品加入购物袋消息
	// Requirements 5.1: 上车自动讲解，同时推送 product_explain 消息
	if h.wsHub != nil {
		product, _ := h.roomProductService.GetByRoomAndProduct(c.Request().Context(), tenantID, roomID, productID)
		if product != nil {
			// 推送商品更新消息
			h.wsHub.BroadcastToRoom(tenantID, roomID, "product_update", map[string]interface{}{
				"action":  "add_to_cart",
				"product_id": product.ID,
				"product": product,
			})
			// 推送商品讲解消息（因为上车自动开始讲解）
			h.wsHub.BroadcastToRoom(tenantID, roomID, "product_explain", map[string]interface{}{
				"room_product_id": product.ID,
				"product_id":    product.ProductID,
				"product_type":  product.ProductType,
				"product_name":  product.ProductName,
				"product_image": product.ProductImage,
				"product_price": product.ProductPrice,
				"price":         product.Price,
				"live_price":    product.LivePrice,
				"external_url":  product.ExternalURL,
				"external_title": product.ExternalTitle,
				"external_image": product.ExternalImage,
				"external_price": product.ExternalPrice,
				"stock":         product.Stock,
				"is_sold_out":   product.IsSoldOut,
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product added to cart"})
}

// RemoveFromCart removes a product from the shopping cart
// DELETE /api/v1/operator/rooms/:id/products/:pid/cart
func (h *RoomProductHandler) RemoveFromCart(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("pid")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	// 先获取商品信息，检查是否正在讲解
	product, _ := h.roomProductService.GetByRoomAndProduct(c.Request().Context(), tenantID, roomID, productID)
	wasExplaining := product != nil && product.IsExplaining

	if err := h.roomProductService.RemoveFromCart(c.Request().Context(), tenantID, roomID, productID); err != nil {
		if err == repository.ErrRoomProductNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "product not found in room")
		}
		if err == service.ErrRoomProductCartUnsupported {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to remove product from cart")
	}

	// 通过 WebSocket 推送商品移出购物袋消息
	if h.wsHub != nil {
		h.wsHub.BroadcastToRoom(tenantID, roomID, "product_update", map[string]interface{}{
			"action":     "remove_from_cart",
			"product_id": productID,
		})
		// Requirements 5.3, 5.4: 如果商品正在讲解，推送讲解结束消息
		if wasExplaining {
			h.wsHub.BroadcastToRoom(tenantID, roomID, "product_explain_end", map[string]interface{}{
				"product_id": productID,
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product removed from cart"})
}
