package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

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

// getShopBanners 直接从数据库获取店铺轮播图
func (h *DIYHandler) getShopBanners(ctx context.Context, tenantSchema string) []map[string]interface{} {
	var shopBanners []map[string]interface{}
	
	// 检查 schema 是否有效
	if tenantSchema == "" {
		fmt.Printf("[DIY] getShopBanners: tenantSchema is empty\n")
		return shopBanners
	}
	
	// 确保 schema 有 tenant_ 前缀
	if !strings.HasPrefix(tenantSchema, "tenant_") {
		tenantSchema = "tenant_" + tenantSchema
	}
	
	// 直接查询 settings 字段
	query := fmt.Sprintf(`SELECT COALESCE(settings, '{}') FROM %s.shop_configs WHERE id = 'default'`, tenantSchema)
	fmt.Printf("[DIY] getShopBanners query: %s\n", query)
	
	var settingsJSON []byte
	err := h.db.Pool().QueryRow(ctx, query).Scan(&settingsJSON)
	if err != nil {
		fmt.Printf("[DIY] Direct query error: %v\n", err)
		return shopBanners
	}
	
	fmt.Printf("[DIY] Direct query settings: %s\n", string(settingsJSON))
	
	// 解析 settings
	var settings map[string]interface{}
	if err := json.Unmarshal(settingsJSON, &settings); err != nil {
		fmt.Printf("[DIY] Failed to unmarshal settings: %v\n", err)
		return shopBanners
	}
	
	// 提取 banners
	if banners, ok := settings["banners"].([]interface{}); ok && len(banners) > 0 {
		for _, b := range banners {
			if banner, ok := b.(map[string]interface{}); ok {
				shopBanners = append(shopBanners, map[string]interface{}{
					"image": banner["image"],
					"url":   banner["link"],
				})
			}
		}
		fmt.Printf("[DIY] Found %d banners from shop config\n", len(shopBanners))
	} else {
		fmt.Printf("[DIY] No banners found in settings, banners field: %v\n", settings["banners"])
	}
	
	return shopBanners
}

// GetHomePage returns the home page DIY configuration
// 返回当前设为首页的DIY页面配置
// 会自动合并店铺设置中的轮播图到DIY轮播图组件
func (h *DIYHandler) GetHomePage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	ctx := c.Request().Context()
	
	// 调试日志
	fmt.Printf("[DIY] GetHomePage called, tenantSchema: %s\n", tenantSchema)
	
	// 获取当前首页配置
	page, err := h.diyService.GetHomePageConfig(ctx, tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	fmt.Printf("[DIY] Got page: id=%s, name=%s, is_home=%v\n", page.ID, page.Name, page.IsHome)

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
					fmt.Printf("[DIY] Merged %d shop banners into banner component\n", len(newImages))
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
