package handler

import (
	"context"
	"net/http"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// DIYHandler handles public DIY page requests
type DIYHandler struct {
	diyService        *service.DIYService
	shopConfigService *service.ShopConfigService
	db                *database.PostgresPool
}

// NewDIYHandler creates a new DIY handler
func NewDIYHandler(diyService *service.DIYService, shopConfigService *service.ShopConfigService, db *database.PostgresPool) *DIYHandler {
	return &DIYHandler{
		diyService:        diyService,
		shopConfigService: shopConfigService,
		db:                db,
	}
}

// getShopBanners delegates to the ShopConfig service. Kept as a thin
// handler-local wrapper to minimize the blast radius of this refactor; the
// real query now lives in service layer where schema validation runs.
func (h *DIYHandler) getShopBanners(ctx context.Context, tenantSchema string) []map[string]interface{} {
	return h.shopConfigService.GetShopBanners(ctx, tenantSchema)
}

// GetHomePage returns the home page DIY configuration
// 返回当前设为首页的DIY页面配置
// 会自动合并店铺设置中的轮播图到DIY轮播图组件
//
// 走 GetHomePageWithFilter：审核模式/关闭直播时，前台首页的金刚区条目也要被过滤，
// 否则功能开关对 C 端不生效（此前只有 operator 路由做了过滤）。
func (h *DIYHandler) GetHomePage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	ctx := c.Request().Context()
	

	// 获取当前首页配置（含功能开关过滤）
	page, err := h.diyService.GetHomePageWithFilter(ctx, tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// 直接从数据库获取店铺轮播图
	shopBanners := h.getShopBanners(ctx, tenantSchema)

	// 处理组件配置，合并轮播图
	var components []interface{}
	if page.Config != nil && len(page.Config.Components) > 0 {
		for _, comp := range page.Config.Components {
			compMap := map[string]interface{}{
				"id":    comp.ID,
				"type":  comp.Type,
				"name":  comp.Name,
				"props": comp.Props,
			}
			
			// 如果是轮播图组件，合并店铺设置的轮播图
			if comp.Type == "banner" && len(shopBanners) > 0 {
				props := comp.Props
				if props == nil {
					props = make(map[string]interface{})
				}
				
				// 获取现有的 images
				var existingImages []interface{}
				if images, ok := props["images"].([]interface{}); ok {
					existingImages = images
				}
				
				// 如果 DIY 轮播图为空，使用店铺设置的轮播图
				if len(existingImages) == 0 {
					var newImages []interface{}
					for _, b := range shopBanners {
						newImages = append(newImages, b)
					}
					props["images"] = newImages
					compMap["props"] = props
				}
			}
			
			components = append(components, compMap)
		}
	}

	// 返回配置
	response := map[string]interface{}{
		"id":           page.ID,
		"name":         page.Name,
		"type":         page.Type,
		"is_published": page.IsPublished,
		"is_home":      page.IsHome,
	}

	if page.Config != nil {
		response["page"] = page.Config.Page
		response["components"] = components
	} else {
		response["page"] = map[string]interface{}{
			"title":           "首页",
			"backgroundColor": "#f5f5f5",
		}
		response["components"] = []interface{}{}
	}

	return c.JSON(http.StatusOK, response)
}
