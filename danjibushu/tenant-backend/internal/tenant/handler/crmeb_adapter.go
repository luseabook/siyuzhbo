package handler

import (
	"net/http"
	"strconv"
	"strings"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// CRMEBResponse is the standard CRMEB API response format
type CRMEBResponse struct {
	Status int         `json:"status"`
	Msg    string      `json:"msg"`
	Data   interface{} `json:"data,omitempty"`
}

// CRMEBAdapterHandler handles CRMEB-compatible API requests
type CRMEBAdapterHandler struct {
	productService  *service.ProductService
	categoryService *service.CategoryService
	orderService    *service.OrderService
	memberService   *service.MemberService
	couponService   *service.CouponService
	liveRoomService *service.LiveRoomService
	diyService      *service.DIYService
}

// NewCRMEBAdapterHandler creates a new CRMEB adapter handler
func NewCRMEBAdapterHandler(
	productService *service.ProductService,
	categoryService *service.CategoryService,
	orderService *service.OrderService,
	memberService *service.MemberService,
	couponService *service.CouponService,
	liveRoomService *service.LiveRoomService,
	diyService *service.DIYService,
) *CRMEBAdapterHandler {
	return &CRMEBAdapterHandler{
		productService:  productService,
		categoryService: categoryService,
		orderService:    orderService,
		memberService:   memberService,
		couponService:   couponService,
		liveRoomService: liveRoomService,
		diyService:      diyService,
	}
}

// success returns a successful CRMEB response
func (h *CRMEBAdapterHandler) success(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, CRMEBResponse{
		Status: 200,
		Msg:    "success",
		Data:   data,
	})
}

// error returns an error CRMEB response
func (h *CRMEBAdapterHandler) errorResp(c echo.Context, status int, msg string) error {
	return c.JSON(http.StatusOK, CRMEBResponse{
		Status: status,
		Msg:    msg,
	})
}

// getTenantID gets tenant ID from context
func (h *CRMEBAdapterHandler) getTenantID(c echo.Context) string {
	if tid, ok := c.Get("tenant_id").(string); ok {
		return tid
	}
	return ""
}

// GetIndexData returns homepage data (v2/index)
func (h *CRMEBAdapterHandler) GetIndexData(c echo.Context) error {
	tenantID := h.getTenantID(c)

	// Get DIY homepage config
	diyConfig, _ := h.diyService.GetHomePage(c.Request().Context())

	// Get banner list
	banners := []map[string]interface{}{}

	// Get menu list
	menus := []map[string]interface{}{
		{"id": 1, "name": "分类", "pic": "/static/images/category.png", "url": "/pages/goods_cate/goods_cate"},
		{"id": 2, "name": "直播", "pic": "/static/images/live.png", "url": "/pages/activity/live_list/index"},
		{"id": 3, "name": "优惠券", "pic": "/static/images/coupon.png", "url": "/pages/users/user_coupon/index"},
		{"id": 4, "name": "我的订单", "pic": "/static/images/order.png", "url": "/pages/users/order_list/index"},
	}

	// Get hot products
	filter := &models.ProductFilter{
		Status:  models.ProductStatusOnline,
		Page:    1,
		PerPage: 10,
	}
	products, _ := h.productService.List(c.Request().Context(), tenantID, filter)

	productList := []map[string]interface{}{}
	if products != nil {
		for _, p := range products.Data {
			productList = append(productList, map[string]interface{}{
				"id":         p.ID,
				"store_name": p.Name,
				"image":      getFirstImage(p.Images),
				"price":      p.Price,
				"ot_price":   p.OriginalPrice,
				"sales":      p.Sales + p.VirtualSales,
				"stock":      p.Stock,
			})
		}
	}

	data := map[string]interface{}{
		"banner":       banners,
		"menus":        menus,
		"roll":         []interface{}{},
		"activity":     []interface{}{},
		"lovely":       productList,
		"benefit":      productList,
		"likeInfo":     productList,
		"tengpiaoInfo": map[string]interface{}{},
		"diy":          diyConfig,
	}

	return h.success(c, data)
}

// GetCategory returns category list
func (h *CRMEBAdapterHandler) GetCategory(c echo.Context) error {
	tenantID := h.getTenantID(c)

	categories, err := h.categoryService.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return h.errorResp(c, 400, err.Error())
	}

	// Convert to CRMEB format
	result := []map[string]interface{}{}
	for _, cat := range categories {
		result = append(result, map[string]interface{}{
			"id":        cat.ID,
			"pid":       0, // No parent support in current model
			"cate_name": cat.Name,
			"pic":       cat.Icon,
			"sort":      cat.Sort,
			"is_show":   true,
		})
	}

	return h.success(c, result)
}

// GetProducts returns product list
func (h *CRMEBAdapterHandler) GetProducts(c echo.Context) error {
	tenantID := h.getTenantID(c)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	sid := c.QueryParam("sid") // category id
	keyword := c.QueryParam("keyword")

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	filter := &models.ProductFilter{
		Status:     models.ProductStatusOnline,
		Page:       page,
		PerPage:    limit,
		Name:       keyword,
		CategoryID: sid,
	}

	products, err := h.productService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return h.errorResp(c, 400, err.Error())
	}

	// Convert to CRMEB format
	result := []map[string]interface{}{}
	for _, p := range products.Data {
		result = append(result, map[string]interface{}{
			"id":         p.ID,
			"store_name": p.Name,
			"image":      getFirstImage(p.Images),
			"images":     p.Images,
			"price":      p.Price,
			"ot_price":   p.OriginalPrice,
			"sales":      p.Sales + p.VirtualSales,
			"stock":      p.Stock,
			"store_info": p.Description,
			"unit_name":  "件",
		})
	}

	return h.success(c, result)
}

// GetProductDetail returns product detail
func (h *CRMEBAdapterHandler) GetProductDetail(c echo.Context) error {
	tenantID := h.getTenantID(c)
	id := c.Param("id")

	product, err := h.productService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return h.errorResp(c, 400, "商品不存在")
	}

	// Get SKUs
	skus, _ := h.productService.GetSKUs(c.Request().Context(), tenantID, id)

	// Convert SKUs to CRMEB format
	productAttr := []map[string]interface{}{}
	productValue := []map[string]interface{}{}

	if len(skus) > 0 {
		// Build attribute structure
		attrMap := make(map[string][]string)
		for _, sku := range skus {
			for key, val := range sku.SpecValues {
				if _, ok := attrMap[key]; !ok {
					attrMap[key] = []string{}
				}
				found := false
				for _, v := range attrMap[key] {
					if v == val {
						found = true
						break
					}
				}
				if !found {
					attrMap[key] = append(attrMap[key], val)
				}
			}
		}

		for name, values := range attrMap {
			productAttr = append(productAttr, map[string]interface{}{
				"attr_name":   name,
				"attr_values": values,
			})
		}

		// Build value structure
		for _, sku := range skus {
			specValues := []string{}
			for _, v := range sku.SpecValues {
				specValues = append(specValues, v)
			}
			suk := strings.Join(specValues, ",")

			productValue = append(productValue, map[string]interface{}{
				"id":       sku.ID,
				"suk":      suk,
				"price":    sku.Price,
				"ot_price": product.OriginalPrice,
				"stock":    sku.Stock,
				"image":    product.MainImage,
				"bar_code": sku.SKUCode,
				"unique":   sku.ID,
			})
		}
	}

	data := map[string]interface{}{
		"storeInfo": map[string]interface{}{
			"id":           product.ID,
			"store_name":   product.Name,
			"image":        getFirstImage(product.Images),
			"slider_image": product.Images,
			"price":        product.Price,
			"ot_price":     product.OriginalPrice,
			"sales":        product.Sales + product.VirtualSales,
			"stock":        product.Stock,
			"store_info":   product.Description,
			"description":  product.Description,
			"unit_name":    "件",
			"is_show":      product.Status == models.ProductStatusOnline,
			"ficti":        product.VirtualSales,
		},
		"productAttr":  productAttr,
		"productValue": productValue,
		"reply":        []interface{}{},
		"replyCount":   0,
		"replyChance":  "100",
	}

	return h.success(c, data)
}

// GetCartList returns cart list
func (h *CRMEBAdapterHandler) GetCartList(c echo.Context) error {
	// TODO: Implement cart service
	data := map[string]interface{}{
		"valid":   []interface{}{},
		"invalid": []interface{}{},
	}
	return h.success(c, data)
}

// AddToCart adds product to cart
func (h *CRMEBAdapterHandler) AddToCart(c echo.Context) error {
	// TODO: Implement cart service
	return h.success(c, map[string]interface{}{
		"cartId": "1",
	})
}

// GetOrderList returns order list
func (h *CRMEBAdapterHandler) GetOrderList(c echo.Context) error {
	// TODO: Implement with proper order service
	return h.success(c, []interface{}{})
}

// GetOrderDetail returns order detail
func (h *CRMEBAdapterHandler) GetOrderDetail(c echo.Context) error {
	// TODO: Implement with proper order service
	return h.errorResp(c, 400, "订单不存在")
}

// GetUserInfo returns user info
func (h *CRMEBAdapterHandler) GetUserInfo(c echo.Context) error {
	memberID, ok := c.Get("member_id").(string)
	if !ok || memberID == "" {
		return h.errorResp(c, 410000, "请先登录")
	}

	tenantID := h.getTenantID(c)
	member, err := h.memberService.GetByID(c.Request().Context(), tenantID, memberID)
	if err != nil {
		return h.errorResp(c, 400, "用户不存在")
	}

	data := map[string]interface{}{
		"uid":         member.ID,
		"nickname":    member.Nickname,
		"avatar":      member.Avatar,
		"phone":       member.Phone,
		"level":       member.Level,
		"now_money":   0,
		"integral":    0,
		"is_promoter": false,
		"spread_uid":  member.PromoterID,
	}

	return h.success(c, data)
}

// GetCoupons returns available coupons
func (h *CRMEBAdapterHandler) GetCoupons(c echo.Context) error {
	// TODO: Implement with proper coupon service
	return h.success(c, []interface{}{})
}

// GetLiveList returns live room list
func (h *CRMEBAdapterHandler) GetLiveList(c echo.Context) error {
	// TODO: Implement with proper live room service
	return h.success(c, []interface{}{})
}

// GetLiveDetail returns live room detail with play URL
func (h *CRMEBAdapterHandler) GetLiveDetail(c echo.Context) error {
	// TODO: Implement with proper live room service
	return h.errorResp(c, 400, "直播间不存在")
}

// GetDIY returns DIY page config in CRMEB format
func (h *CRMEBAdapterHandler) GetDIY(c echo.Context) error {
	id := c.Param("id")

	// Return CRMEB-compatible DIY format
	// id=0 means homepage
	if id == "" || id == "0" {
		return h.success(c, getCRMEBDefaultDIY())
	}

	// For other pages, return empty config
	return h.success(c, getCRMEBDefaultDIY())
}

// getCRMEBDefaultDIY returns default DIY config in CRMEB format
func getCRMEBDefaultDIY() map[string]interface{} {
	return map[string]interface{}{
		"id":           1,
		"version":      "1.0",
		"name":         "默认首页",
		"type":         1,
		"title":        "首页",
		"is_show":      true,
		"is_bg_color":  true,
		"color_picker": "#f5f5f5",
		"is_bg_pic":    false,
		"bg_pic":       "",
		"bg_tab_val":   0,
		"value": map[string]interface{}{
			"1": map[string]interface{}{
				"name":      "headerSerch",
				"timestamp": 1,
				"isHide":    "0",
				"setUp": map[string]interface{}{
					"tabVal": 0,
				},
				"logoConfig": map[string]interface{}{
					"url": "/static/images/logo.png",
				},
				"hotWords": []string{},
			},
			"2": map[string]interface{}{
				"name":      "swipers",
				"timestamp": 2,
				"isHide":    "0",
				"swiperConfig": map[string]interface{}{
					"list": []map[string]interface{}{
						{
							"img":  "/static/images/banner1.jpg",
							"info": []map[string]interface{}{{"value": ""}},
						},
					},
					"isShow":       true,
					"swiperHeight": 350,
					"borderRadius": 16,
				},
			},
			"3": map[string]interface{}{
				"name":      "menus",
				"timestamp": 3,
				"isHide":    "0",
				"menuConfig": map[string]interface{}{
					"list": []map[string]interface{}{
						{"name": "分类", "pic": "/static/images/category.png", "url": "/pages/goods_cate/goods_cate"},
						{"name": "直播", "pic": "/static/images/live.png", "url": "/pages/activity/live_list/index"},
						{"name": "优惠券", "pic": "/static/images/coupon.png", "url": "/pages/users/user_coupon/index"},
						{"name": "订单", "pic": "/static/images/order.png", "url": "/pages/users/order_list/index"},
					},
					"number": 4,
					"row":    1,
				},
			},
			"4": map[string]interface{}{
				"name":      "goodList",
				"timestamp": 4,
				"isHide":    "0",
				"tabConfig": map[string]interface{}{
					"tabVal": 0,
				},
				"selectConfig": map[string]interface{}{
					"list": []interface{}{},
				},
				"goodsSort": map[string]interface{}{
					"tabVal": 0,
				},
				"goodsLabel": map[string]interface{}{
					"tabVal": 0,
				},
				"numConfig": map[string]interface{}{
					"val": 10,
				},
				"titleConfig": map[string]interface{}{
					"title":    "热门推荐",
					"textSize": 32,
				},
			},
		},
	}
}

// Helper functions
func getFirstImage(images []string) string {
	if len(images) > 0 {
		return images[0]
	}
	return ""
}
