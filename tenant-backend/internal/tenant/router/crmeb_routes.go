package router

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"live-commerce-tenant/internal/config"
	"live-commerce-tenant/internal/tenant/handler"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/middleware"
	"live-commerce-tenant/pkg/oss"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// SetupCRMEBRoutes configures CRMEB-compatible API routes
// This allows CRMEB mini-program to work with our backend
func SetupCRMEBRoutes(e *echo.Echo, db *database.PostgresPool, log *logger.Logger, cfg *config.Config) {
	// Initialize services
	shopConfigService := service.NewShopConfigService(db, log)
	productService := service.NewProductService(db, log, shopConfigService)
	categoryService := service.NewCategoryService(db, log)
	orderService := service.NewOrderService(db, log)
	memberService := service.NewMemberService(db, log)
	couponService := service.NewCouponService(db, log)
	liveRoomService := service.NewLiveRoomService(db, log)
	diyService := service.NewDIYService(db, log)

	// Initialize CRMEB adapter handler
	crmebHandler := handler.NewCRMEBAdapterHandler(
		productService,
		categoryService,
		orderService,
		memberService,
		couponService,
		liveRoomService,
		diyService,
	)

	// CRMEB API group - matches CRMEB's /api/ prefix
	api := e.Group("/api")
	api.Use(middleware.TenantMiddlewareWithConfig(db, cfg.TenantID))

	// ========== Public routes (no auth required) ==========

	// Homepage data
	api.GET("/v2/index", crmebHandler.GetIndexData)

	// Category
	api.GET("/category", crmebHandler.GetCategory)

	// Products
	api.GET("/products", crmebHandler.GetProducts)
	api.GET("/product/detail/:id", crmebHandler.GetProductDetail)
	api.GET("/product/hot", crmebHandler.GetProducts) // Hot products
	api.GET("/product/detail/activity/:id", crmebSuccessHandler(map[string]interface{}{
		"activity": []interface{}{},
	}))
	api.GET("/product/detail/recommend/:id", crmebSuccessHandler([]interface{}{}))
	api.GET("/v2/diy/product_detail", crmebSuccessHandler(map[string]interface{}{
		"status": 1,
	}))
	api.GET("/groom/list/:type", crmebSuccessHandler(map[string]interface{}{
		"banner": []interface{}{},
		"list":   []interface{}{},
	}))
	api.GET("/reply/config/:id", crmebSuccessHandler(map[string]interface{}{
		"sum_count":     0,
		"good_count":    0,
		"in_count":      0,
		"poor_count":    0,
		"reply_chance":  "100",
		"reply_star":    "5.0",
	}))
	api.GET("/v2/reply/list/:id", crmebSuccessHandler([]interface{}{}))
	api.GET("/search/recommend/:type", crmebSuccessHandler([]interface{}{}))
	api.GET("/store_list", crmebSuccessHandler([]interface{}{}))
	api.GET("/store_discounts/list/:id", crmebSuccessHandler([]interface{}{}))
	api.GET("/search/filter", crmebSuccessHandler(map[string]interface{}{
		"brand": []interface{}{},
		"price": []interface{}{},
	}))
	api.GET("/level_category", crmebSuccessHandler([]interface{}{}))
	api.GET("/product/rank/category", crmebSuccessHandler([]interface{}{}))
	api.GET("/product/rank/:type", crmebSuccessHandler([]interface{}{}))

	// DIY pages
	api.GET("/diy/get_diy/:id", crmebHandler.GetDIY)

	// Coupons
	api.GET("/v2/coupons", crmebHandler.GetCoupons)

	// Live
	api.GET("/wechat/live", crmebHandler.GetLiveList)
	api.GET("/wechat/live_detail/:room_id", crmebHandler.GetLiveDetail)

	// Search keywords
	api.GET("/search/keyword", crmebSuccessHandler([]string{}))
	api.GET("/search/hot_keyword", crmebSuccessHandler([]string{"热门", "推荐", "新品"}))

	// Config endpoints
	api.GET("/wechat/get_logo", crmebSuccessHandler(map[string]interface{}{
		"logo_url":        "/static/images/logo.png",
		"routine_logo":    "/static/images/logo.png",
		"site_name":       "直播商城",
		"login_logo":      "/static/images/logo.png",
		"record_No":       "",
		"site_url":        "http://127.0.0.1:8081",
		"wechat_qrcode":   "",
		"routine_qrcode":  "",
		"app_logo":        "/static/images/logo.png",
		"pc_logo":         "/static/images/logo.png",
		"pc_favicon":      "/static/images/favicon.ico",
	}))

	api.GET("/get_copyright", crmebSuccessHandler(map[string]interface{}{
		"copyright":     "© 2024 直播商城",
		"copyright_url": "",
		"record_No":     "",
	}))

	api.GET("/v2/site_serve", crmebSuccessHandler(map[string]interface{}{
		"site_serve": "aliyun",
	}))

	api.GET("/get_customer_type", crmebSuccessHandler(map[string]interface{}{
		"customer_type":  1,
		"customer_phone": "",
		"customer_url":   "",
	}))

	api.GET("/city_list", crmebSuccessHandler([]interface{}{}))

	// DIY version
	api.GET("/diy/diy_version/:id", crmebSuccessHandler(map[string]interface{}{
		"version": 1,
	}))

	// Theme color change
	api.GET("/v2/diy/color_change/:name", crmebColorChangeHandler())

	// Shop config
	api.GET("/wechat/config", crmebSuccessHandler(map[string]interface{}{
		"appId":     "",
		"timestamp": 0,
		"nonceStr":  "",
		"signature": "",
	}))

	// Public API
	api.GET("/public/share", crmebSuccessHandler(map[string]interface{}{
		"title":    "直播商城",
		"synopsis": "欢迎来到直播商城",
		"img":      "/static/images/logo.png",
	}))

	// New user coupon
	api.GET("/v2/new_coupon", crmebSuccessHandler(map[string]interface{}{
		"list": []interface{}{},
	}))

	// Today coupon popup
	api.GET("/v2/get_today_coupon", crmebSuccessHandler(map[string]interface{}{
		"list": []interface{}{},
	}))

	// ========== Auth routes ==========
	api.POST("/login/mobile", crmebLoginHandler(memberService, cfg))
	api.POST("/login", crmebLoginHandler(memberService, cfg))
	api.POST("/register", crmebSuccessHandler(map[string]interface{}{}))
	api.POST("/register/verify", crmebSuccessHandler(map[string]interface{}{}))
	api.GET("/verify_code", crmebSuccessHandler(map[string]interface{}{
		"key": "verify_key_123",
	}))

	// Share info
	api.GET("/share", crmebSuccessHandler(map[string]interface{}{
		"title":    "直播商城",
		"synopsis": "欢迎来到直播商城",
		"img":      "/static/images/logo.png",
	}))

	// Navigation (bottom menu)
	api.GET("/navigation", crmebSuccessHandler(map[string]interface{}{
		"status": 1,
		"navigation": []map[string]interface{}{
			{"id": 1, "name": "首页", "link": "/pages/index/index", "icon": "/static/images/home.png", "active_icon": "/static/images/home_active.png"},
			{"id": 2, "name": "分类", "link": "/pages/goods_cate/goods_cate", "icon": "/static/images/cate.png", "active_icon": "/static/images/cate_active.png"},
			{"id": 3, "name": "直播", "link": "/pages/activity/live_list/index", "icon": "/static/images/live.png", "active_icon": "/static/images/live_active.png"},
			{"id": 4, "name": "购物车", "link": "/pages/order_addcart/order_addcart", "icon": "/static/images/cart.png", "active_icon": "/static/images/cart_active.png"},
			{"id": 5, "name": "我的", "link": "/pages/user/index", "icon": "/static/images/user.png", "active_icon": "/static/images/user_active.png"},
		},
	}))

	// Subscribe config
	api.GET("/subscribe", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))

	// System config
	api.GET("/system/config", crmebSuccessHandler(map[string]interface{}{
		"site_name":                      "直播商城",
		"site_logo":                      "/static/images/logo.png",
		"site_url":                       "http://127.0.0.1:8081",
		"customer_type":                  1,
		"store_self_mention":             0,
		"store_func_status":              1,
		"product_video_status":           true,
		"brokerage_func_status":          0,
		"store_brokerage_statu":          1,
		"store_brokerage_price":          "0",
		"system_channel_style":           1,
		"division_apply_phone_verify":    0,
		"brokerage_apply_phone_verify":   0,
		"channel_apply_phone_verify":     0,
		"supplier_apply_phone_verify":    0,
		"brokerage_apply_explain":        "",
		"division_apply_explain":         "",
		"channel_apply_explain":          "",
		"supplier_apply_explain":         "",
		"channel_func_status":            0,
		"product_detail": map[string]interface{}{
			"navList":              []int{0, 1, 2, 3, 4},
			"openShare":            1,
			"pictureConfig":        0,
			"swiperDot":            1,
			"showPrice":            []int{0, 1},
			"isOpen":               []int{0, 1, 2},
			"showSvip":             1,
			"showRank":             1,
			"showService":          []int{0, 1, 2, 3},
			"showReply":            1,
			"replyNum":             3,
			"showMatch":            1,
			"matchNum":             3,
			"showRecommend":        1,
			"recommendNum":         12,
			"menuList":             []int{0, 1, 2},
			"showCart":             1,
			"showCommunity":        0,
			"communityNum":         3,
			"showPromoter":         1,
			"showPromoterType":     0,
			"menuStatus":           0,
			"showMenuPromoterShare": 0,
			"system_channel_style": 1,
		},
		"product_category": map[string]interface{}{
			"level": 2,
			"index": 0,
		},
	}))

	// Bind status
	api.GET("/v2/bind_status", crmebSuccessHandler(map[string]interface{}{
		"bind_status": 0,
	}))

	// Wechat auth routes
	api.GET("/v2/wechat/silence_auth", crmebSilenceAuthHandler())
	api.GET("/v2/wechat/wx_silence_auth", crmebSilenceAuthHandler())
	api.GET("/v2/wechat/routine_auth", crmebSilenceAuthHandler())
	api.GET("/v2/routine/auth_type", crmebSuccessHandler(map[string]interface{}{
		"type": "routine",
	}))
	api.GET("/v2/routine/auth_login", crmebSilenceAuthHandler())
	api.POST("/v2/routine/phone_login", crmebLoginHandler(memberService, cfg))
	api.POST("/v2/routine/auth_binding_phone", crmebSuccessHandler(map[string]interface{}{}))
	api.POST("/v2/wechat/auth_binding_phone", crmebSuccessHandler(map[string]interface{}{}))
	api.POST("/wechat/mp_auth", crmebLoginHandler(memberService, cfg))

	// Activity modal
	api.GET("/diy/get_activity_modal", crmebSuccessHandler(map[string]interface{}{
		"list": []interface{}{},
	}))

	// Marketing holiday gift (activity modal)
	api.GET("/marketing/holiday_gift/list", crmebSuccessHandler(map[string]interface{}{
		"list": []interface{}{},
	}))
	api.POST("/marketing/holiday_gift/record", crmebSuccessHandler(map[string]interface{}{}))

	// Newcomer marketing
	api.GET("/marketing/newcomer/info", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))
	api.GET("/marketing/newcomer/product_list", crmebSuccessHandler([]interface{}{}))
	api.GET("/marketing/newcomer/gift", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))

	// Seckill
	api.GET("/seckill/index", crmebSuccessHandler(map[string]interface{}{
		"seckillTime": []interface{}{},
	}))
	api.GET("/seckill/list/:time", crmebSuccessHandler([]interface{}{}))
	api.GET("/seckill/detail/:id", crmebSuccessHandler(map[string]interface{}{}))

	// Combination (group buy)
	api.GET("/combination/list", crmebSuccessHandler([]interface{}{}))
	api.GET("/combination/detail/:id", crmebSuccessHandler(map[string]interface{}{}))
	api.GET("/combination/banner_list", crmebSuccessHandler([]interface{}{}))
	api.GET("/pink", crmebSuccessHandler(map[string]interface{}{
		"list": []interface{}{},
	}))

	// Bargain
	api.GET("/bargain/list", crmebSuccessHandler([]interface{}{}))
	api.GET("/bargain/detail/:id", crmebSuccessHandler(map[string]interface{}{}))

	// Presale
	api.GET("/presale/list", crmebSuccessHandler([]interface{}{}))

	// Integral store
	api.GET("/store_integral/index", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))
	api.GET("/store_integral/list", crmebSuccessHandler([]interface{}{}))
	api.GET("/store_integral/detail/:id", crmebSuccessHandler(map[string]interface{}{}))
	api.GET("/store_integral/category", crmebSuccessHandler([]interface{}{}))

	// DIY rank
	api.GET("/diy/product_rank", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))

	// Suspended button
	api.GET("/diy/get_suspended", crmebSuccessHandler(map[string]interface{}{
		"is_show": 0,
	}))

	// Get script (for H5 analytics)
	api.GET("/get_script", func(c echo.Context) error {
		// Return empty JavaScript
		c.Response().Header().Set("Content-Type", "application/javascript")
		return c.String(200, "// CRMEB Analytics Script")
	})

	// DIY user info
	api.GET("/diy/user_info", crmebSuccessHandler(map[string]interface{}{
		"uid":      0,
		"nickname": "",
		"avatar":   "",
	}))

	// DIY sign
	api.GET("/diy/sign", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))

	// Open advertisement
	api.GET("/get_open_adv", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
		"list":    []interface{}{},
	}))

	// ========== Authenticated routes ==========
	// Initialize JWT config service for SaaS multi-tenant support
	jwtConfigService := service.NewJWTConfigService(db, log, cfg.JWT.Secret)
	
	// For backward compatibility, also load global config
	userJWTSecret := cfg.JWT.Secret
	sysConfigService := service.NewSystemConfigService(db, log)
	if jwtConfig, err := sysConfigService.GetGlobalJWTConfig(context.Background()); err == nil && jwtConfig != nil {
		if jwtConfig.UserSecret != "" {
			userJWTSecret = jwtConfig.UserSecret
		} else if jwtConfig.OperatorSecret != "" {
			userJWTSecret = jwtConfig.OperatorSecret
		}
	}
	
	auth := api.Group("")
	auth.Use(crmebDynamicAuthMiddleware(jwtConfigService, userJWTSecret))

	// Initialize OSS client for user uploads
	var ossClient *oss.Client
	dbOSSConfig, err := sysConfigService.GetOSSConfig(context.Background())
	if err == nil && dbOSSConfig != nil {
		ossClient, _ = oss.NewClient(*dbOSSConfig)
	} else if cfg.OSS.Enabled {
		ossCfg := oss.Config{
			Endpoint:        cfg.OSS.Endpoint,
			AccessKeyID:     cfg.OSS.AccessKeyID,
			AccessKeySecret: cfg.OSS.AccessKeySecret,
			BucketName:      cfg.OSS.BucketName,
		}
		ossClient, _ = oss.NewClient(ossCfg)
	}

	// Upload routes for users (CRMEB compatible)
	auth.POST("/upload/image", crmebUploadImageHandler(ossClient))

	// User
	auth.GET("/user", crmebHandler.GetUserInfo)
	auth.POST("/user/edit", crmebSuccessHandler(map[string]interface{}{}))
	auth.GET("/logout", crmebSuccessHandler(map[string]interface{}{}))
	auth.GET("/menu/date", crmebSuccessHandler(map[string]interface{}{
		"order_count":     0,
		"sum_price":       "0.00",
		"unpaid_count":    0,
		"unshipped_count": 0,
		"received_count":  0,
		"evaluated_count": 0,
		"complete_count":  0,
		"refund_count":    0,
	}))
	auth.GET("/user/activity", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))
	auth.GET("/commission", crmebSuccessHandler(map[string]interface{}{
		"last_brokerage_price": "0.00",
		"extract_price":        "0.00",
		"brokerage_price":      "0.00",
	}))
	auth.GET("/user/level/grade", crmebSuccessHandler([]interface{}{}))
	auth.GET("/user/level/info", crmebSuccessHandler(map[string]interface{}{
		"level": 0,
	}))
	auth.GET("/user/level/expList", crmebSuccessHandler([]interface{}{}))
	auth.GET("/user/level/detection", crmebSuccessHandler(map[string]interface{}{
		"level": 0,
	}))
	auth.GET("/user/member/card/index", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))
	auth.GET("/user/spread_info", crmebSuccessHandler(map[string]interface{}{
		"spread_uid": 0,
	}))
	auth.GET("/user/message", crmebSuccessHandler([]interface{}{}))
	auth.GET("/user/message_system/list", crmebSuccessHandler([]interface{}{}))
	auth.GET("/sign/config", crmebSuccessHandler(map[string]interface{}{
		"is_open": 0,
	}))
	auth.GET("/sign/list", crmebSuccessHandler([]interface{}{}))
	auth.GET("/sign/month", crmebSuccessHandler([]interface{}{}))
	auth.GET("/sign/calendar", crmebSuccessHandler([]interface{}{}))
	auth.POST("/sign/integral", crmebSuccessHandler(map[string]interface{}{}))
	auth.GET("/integral/list", crmebSuccessHandler([]interface{}{}))
	auth.GET("/spread/banner", crmebSuccessHandler([]interface{}{}))
	auth.POST("/spread/people", crmebSuccessHandler([]interface{}{}))
	auth.GET("/spread/count/:type", crmebSuccessHandler(map[string]interface{}{
		"count": 0,
	}))
	auth.POST("/spread/order", crmebSuccessHandler([]interface{}{}))
	auth.GET("/rank", crmebSuccessHandler([]interface{}{}))
	auth.GET("/brokerage_rank", crmebSuccessHandler([]interface{}{}))
	auth.GET("/extract/bank", crmebSuccessHandler(map[string]interface{}{
		"min_price": "1.00",
		"bank":      []interface{}{},
	}))
	auth.POST("/extract/cash", crmebSuccessHandler(map[string]interface{}{}))
	auth.GET("/v2/user/money_list/:type", crmebSuccessHandler([]interface{}{}))
	auth.GET("/recharge/index", crmebSuccessHandler(map[string]interface{}{
		"recharge_price_ways": []interface{}{},
	}))
	auth.POST("/recharge/recharge", crmebSuccessHandler(map[string]interface{}{}))
	auth.POST("/user/set_visit", crmebSuccessHandler(map[string]interface{}{}))
	auth.GET("/user/service/list", crmebSuccessHandler([]interface{}{}))
	auth.GET("/v2/user/service/record", crmebSuccessHandler([]interface{}{}))
	auth.POST("/user/spread", crmebSuccessHandler(map[string]interface{}{}))
	auth.GET("/user_agreement/:type", crmebSuccessHandler(map[string]interface{}{
		"content": "",
	}))
	auth.GET("/agreement/:id", crmebSuccessHandler(map[string]interface{}{
		"content": "",
	}))
	auth.GET("/v2/agent/level_list", crmebSuccessHandler([]interface{}{}))
	auth.GET("/v2/agent/level_task_list", crmebSuccessHandler([]interface{}{}))
	auth.GET("/v2/agent/agent_info", crmebSuccessHandler(map[string]interface{}{
		"brokerage_price": "0.00",
	}))
	auth.GET("/v2/agent/agent_user_list/:type", crmebSuccessHandler([]interface{}{}))

	// Cart
	auth.GET("/cart/list", crmebHandler.GetCartList)
	auth.POST("/cart/add", crmebHandler.AddToCart)
	auth.GET("/cart/count", crmebSuccessHandler(map[string]interface{}{"count": 0}))

	// Orders
	auth.GET("/order/list", crmebHandler.GetOrderList)
	auth.GET("/order/detail/:uni", crmebHandler.GetOrderDetail)
	auth.GET("/order/data", crmebSuccessHandler(map[string]interface{}{
		"order_count":     0,
		"sum_price":       "0.00",
		"unpaid_count":    0,
		"unshipped_count": 0,
		"received_count":  0,
		"evaluated_count": 0,
		"complete_count":  0,
		"refund_count":    0,
	}))

	// Coupons (user)
	auth.GET("/coupons/user/:type", crmebSuccessHandler([]interface{}{}))
	auth.POST("/coupon/receive", crmebSuccessHandler(map[string]interface{}{}))

	// Address
	auth.GET("/address/list", crmebSuccessHandler([]interface{}{}))
	auth.POST("/address/edit", crmebSuccessHandler(map[string]interface{}{"id": "1"}))
	auth.GET("/address/default", crmebSuccessHandler(nil))

	// Collection (favorites)
	auth.GET("/collect/user", crmebSuccessHandler([]interface{}{}))
	auth.POST("/collect/add", crmebSuccessHandler(map[string]interface{}{}))
	auth.POST("/collect/del", crmebSuccessHandler(map[string]interface{}{}))

	// User menu
	auth.GET("/menu/user", crmebSuccessHandler([]map[string]interface{}{
		{"id": 1, "name": "我的订单", "pic": "/static/images/order.png", "url": "/pages/users/order_list/index"},
		{"id": 2, "name": "我的优惠券", "pic": "/static/images/coupon.png", "url": "/pages/users/user_coupon/index"},
		{"id": 3, "name": "我的收藏", "pic": "/static/images/collect.png", "url": "/pages/users/user_goods_collection/index"},
		{"id": 4, "name": "收货地址", "pic": "/static/images/address.png", "url": "/pages/users/user_address_list/index"},
	}))
}

// crmebSuccessHandler returns a handler that always returns success with given data
func crmebSuccessHandler(data interface{}) echo.HandlerFunc {
	return func(c echo.Context) error {
		return c.JSON(200, map[string]interface{}{
			"status": 200,
			"msg":    "success",
			"data":   data,
		})
	}
}

// crmebLoginHandler handles login requests
func crmebLoginHandler(memberService *service.MemberService, cfg *config.Config) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req struct {
			Phone    string `json:"phone"`
			Account  string `json:"account"`
			Captcha  string `json:"captcha"`
			Password string `json:"password"`
		}
		if err := c.Bind(&req); err != nil {
			return c.JSON(200, map[string]interface{}{
				"status": 400,
				"msg":    "参数错误",
			})
		}

		phone := req.Phone
		if phone == "" {
			phone = req.Account
		}

		if phone == "" {
			return c.JSON(200, map[string]interface{}{
				"status": 400,
				"msg":    "请输入手机号",
			})
		}

		// For demo, just return a mock token
		return c.JSON(200, map[string]interface{}{
			"status": 200,
			"msg":    "登录成功",
			"data": map[string]interface{}{
				"token":        "demo_token_" + phone,
				"expires_time": 86400 * 7,
				"userInfo": map[string]interface{}{
					"uid":      "user_" + phone,
					"nickname": "用户" + phone[len(phone)-4:],
					"avatar":   "/static/images/avatar.png",
					"phone":    phone,
				},
			},
		})
	}
}

// crmebSilenceAuthHandler handles silence auth for mini-program
func crmebSilenceAuthHandler() echo.HandlerFunc {
	return func(c echo.Context) error {
		code := c.QueryParam("code")
		if code == "" {
			return c.JSON(200, map[string]interface{}{
				"status": 200,
				"msg":    "success",
				"data": map[string]interface{}{
					"is_new": true,
				},
			})
		}

		// For demo, return a mock user
		return c.JSON(200, map[string]interface{}{
			"status": 200,
			"msg":    "success",
			"data": map[string]interface{}{
				"token":        "demo_token_" + code,
				"expires_time": 86400 * 7,
				"is_new":       false,
				"userInfo": map[string]interface{}{
					"uid":      "user_" + code,
					"nickname": "用户",
					"avatar":   "/static/images/avatar.png",
					"phone":    "",
				},
			},
		})
	}
}

// crmebColorChangeHandler returns theme color configuration
func crmebColorChangeHandler() echo.HandlerFunc {
	return func(c echo.Context) error {
		name := c.Param("name")
		_ = name // name can be "color_change" or specific theme name

		return c.JSON(200, map[string]interface{}{
			"status": 200,
			"msg":    "success",
			"data": map[string]interface{}{
				"status": 3, // 1=blue, 2=green, 3=red, 4=pink, 5=orange, 6=gold
				"color_data": map[string]interface{}{
					"theme_type":     1,
					"theme_color":    "#e93323",
					"light_color":    "rgba(233, 51, 35, 0.1)",
					"aux_color":      "#FE960F",
					"gradient_color": "#FF7931",
				},
			},
		})
	}
}

// crmebAuthMiddleware is the JWT middleware for CRMEB routes
func crmebAuthMiddleware(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Try both header formats: CRMEB uses "Authori-zation", standard is "Authorization"
			auth := c.Request().Header.Get("Authori-zation")
			if auth == "" {
				auth = c.Request().Header.Get("Authorization")
			}
			if auth == "" {
				return c.JSON(200, map[string]interface{}{
					"status": 410000,
					"msg":    "请先登录",
				})
			}

			// Remove "Bearer " prefix
			token := auth
			if len(auth) > 7 && auth[:7] == "Bearer " {
				token = auth[7:]
			}

			// For demo, extract member ID from token
			if len(token) > 11 && token[:11] == "demo_token_" {
				c.Set("member_id", "user_"+token[11:])
			} else {
				return c.JSON(200, map[string]interface{}{
					"status": 410001,
					"msg":    "登录已过期，请重新登录",
				})
			}

			return next(c)
		}
	}
}

// crmebDynamicAuthMiddleware is the dynamic JWT middleware for CRMEB routes
// It supports SaaS multi-tenant architecture where each tenant can have their own JWT secret
func crmebDynamicAuthMiddleware(jwtConfigService *service.JWTConfigService, defaultSecret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Try both header formats: CRMEB uses "Authori-zation", standard is "Authorization"
			auth := c.Request().Header.Get("Authori-zation")
			if auth == "" {
				auth = c.Request().Header.Get("Authorization")
			}
			if auth == "" {
				return c.JSON(200, map[string]interface{}{
					"status": 410000,
					"msg":    "请先登录",
				})
			}

			// Remove "Bearer " prefix
			tokenString := auth
			if len(auth) > 7 && auth[:7] == "Bearer " {
				tokenString = auth[7:]
			}

			// For demo tokens, handle them directly
			if len(tokenString) > 11 && tokenString[:11] == "demo_token_" {
				c.Set("member_id", "user_"+tokenString[11:])
				return next(c)
			}

			// Get tenant ID from context (set by TenantMiddleware)
			tenantID := middleware.GetTenantID(c)

			// Get the appropriate secret for this tenant
			secret := defaultSecret
			if jwtConfigService != nil && tenantID != "" {
				secret = jwtConfigService.GetUserSecret(c.Request().Context(), tenantID)
			}

			// Parse JWT token
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				return c.JSON(200, map[string]interface{}{
					"status": 410001,
					"msg":    "登录已过期，请重新登录",
				})
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return c.JSON(200, map[string]interface{}{
					"status": 410001,
					"msg":    "登录已过期，请重新登录",
				})
			}

			// Extract user_id from claims
			userID, _ := claims["user_id"].(string)
			if userID == "" {
				return c.JSON(200, map[string]interface{}{
					"status": 410001,
					"msg":    "登录已过期，请重新登录",
				})
			}

			// Set user info in context
			c.Set("member_id", userID)
			c.Set(string(middleware.UserIDKey), userID)

			// Extract tenant_id and schema from claims
			tokenTenantID, _ := claims["tenant_id"].(string)
			schemaName, _ := claims["schema"].(string)

			if schemaName == "" && tokenTenantID != "" {
				schemaName = database.GetSchemaName(tokenTenantID)
			}

			// SECURITY: validate claims before they flow into dynamic SQL.
			if tokenTenantID != "" {
				if err := database.ValidateTenantID(tokenTenantID); err != nil {
					return c.JSON(200, map[string]interface{}{"status": 410001, "msg": "登录已过期，请重新登录"})
				}
			}
			if schemaName != "" {
				if err := database.ValidateSchemaName(schemaName); err != nil {
					return c.JSON(200, map[string]interface{}{"status": 410001, "msg": "登录已过期，请重新登录"})
				}
			}

			if tokenTenantID != "" {
				c.Set(string(middleware.TenantIDKey), tokenTenantID)
			}
			if schemaName != "" {
				c.Set(string(middleware.SchemaKey), schemaName)
			}

			return next(c)
		}
	}
}

// crmebUploadImageHandler handles image upload for CRMEB mini-program
func crmebUploadImageHandler(ossClient *oss.Client) echo.HandlerFunc {
	return func(c echo.Context) error {
		file, err := c.FormFile("file")
		if err != nil {
			return c.JSON(200, map[string]interface{}{
				"status": 400,
				"msg":    "请选择文件",
			})
		}

		// Check file size (max 5MB)
		if file.Size > 5*1024*1024 {
			return c.JSON(200, map[string]interface{}{
				"status": 400,
				"msg":    "文件大小不能超过5MB",
			})
		}

		// Check file extension
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
			return c.JSON(200, map[string]interface{}{
				"status": 400,
				"msg":    "只支持 jpg, png, gif, webp 格式",
			})
		}

		// Get category from form data
		category := c.FormValue("type")
		if category == "" {
			category = "avatar"
		}

		src, err := file.Open()
		if err != nil {
			return c.JSON(200, map[string]interface{}{
				"status": 500,
				"msg":    "读取文件失败",
			})
		}
		defer src.Close()

		var url string
		if ossClient != nil {
			// Upload to OSS
			url, err = ossClient.UploadImage(c.Request().Context(), src, file.Filename, category)
			if err != nil {
				return c.JSON(200, map[string]interface{}{
					"status": 500,
					"msg":    "上传失败: " + err.Error(),
				})
			}
		} else {
			// Save to local storage
			url, err = saveImageToLocal(src, file.Filename, category)
			if err != nil {
				return c.JSON(200, map[string]interface{}{
					"status": 500,
					"msg":    "上传失败: " + err.Error(),
				})
			}
		}

		// Return CRMEB compatible response
		return c.JSON(200, map[string]interface{}{
			"status": 200,
			"msg":    "success",
			"data": map[string]interface{}{
				"url":      url,
				"filename": file.Filename,
				"size":     file.Size,
			},
		})
	}
}

// saveImageToLocal saves image to local storage
func saveImageToLocal(src io.Reader, filename string, category string) (string, error) {
	dateDir := time.Now().Format("2006/01/02")
	dir := filepath.Join("storage", "uploads", "images", category, dateDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败: %w", err)
	}

	ext := filepath.Ext(filename)
	newFilename := uuid.New().String() + ext
	filePath := filepath.Join(dir, newFilename)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("写入文件失败: %w", err)
	}

	return "/uploads/images/" + category + "/" + dateDir + "/" + newFilename, nil
}
