package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// DIYConfig represents a DIY page configuration (legacy)
type DIYConfig struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Type       string                 `json:"type"` // home, category, user, custom
	Config     map[string]interface{} `json:"config"`
	Components []DIYComponent         `json:"components"`
	IsDefault  bool                   `json:"is_default"`
	Status     string                 `json:"status"`
}

// DIYComponent represents a DIY component
type DIYComponent struct {
	ID    string                 `json:"id"`
	Type  string                 `json:"type"`
	Name  string                 `json:"name"`
	Props map[string]interface{} `json:"props"`
}

// DiyPage represents a DIY page for the new editor
type DiyPage struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Type        string         `json:"type"` // home, custom
	Config      *DiyPageConfig `json:"config"`
	IsPublished bool           `json:"is_published"`
	IsHome      bool           `json:"is_home"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// DiyPageConfig represents the page configuration
type DiyPageConfig struct {
	Page       PageSettings   `json:"page"`
	Components []DIYComponent `json:"components"`
	Footer     *FooterConfig  `json:"footer,omitempty"`
}

// PageSettings represents page-level settings
type PageSettings struct {
	Title           string `json:"title"`
	BackgroundColor string `json:"backgroundColor"`
	BackgroundImage string `json:"backgroundImage"`
}

// FooterConfig represents bottom navigation settings for DIY pages.
type FooterConfig struct {
	Enabled         bool         `json:"enabled"`
	Style           string       `json:"style"`
	BackgroundColor string       `json:"backgroundColor"`
	ActiveColor     string       `json:"activeColor"`
	InactiveColor   string       `json:"inactiveColor"`
	Items           []FooterItem `json:"items"`
}

// FooterItem represents one bottom navigation item.
type FooterItem struct {
	Icon       string `json:"icon"`
	ActiveIcon string `json:"activeIcon"`
	Text       string `json:"text"`
	Link       string `json:"link"`
}

// DiyPageListResponse represents paginated list response
type DiyPageListResponse struct {
	Total   int       `json:"total"`
	Page    int       `json:"page"`
	PerPage int       `json:"per_page"`
	Data    []DiyPage `json:"data"`
}

// FeatureSwitchReader 读取功能开关配置。
// 由 router 注入带 Redis 缓存的实现（CachedFeatureSwitchService），
// 使公开首页在启用过滤时不必每次请求都查一次 feature_switch_configs。
type FeatureSwitchReader interface {
	GetConfig(ctx context.Context, tenantSchema string) (*FeatureSwitchConfig, error)
}

// DIYService handles DIY page operations
type DIYService struct {
	db  *database.PostgresPool
	log *logger.Logger
	// featureSwitchReader 可选；未注入时 loadFeatureSwitchConfig 直接读库
	featureSwitchReader FeatureSwitchReader
}

// SetFeatureSwitchReader 注入功能开关读取器（带缓存实现）。
func (s *DIYService) SetFeatureSwitchReader(reader FeatureSwitchReader) {
	s.featureSwitchReader = reader
}

// NewDIYService creates a new DIY service
func NewDIYService(db *database.PostgresPool, log *logger.Logger) *DIYService {
	return &DIYService{
		db:  db,
		log: log,
	}
}

// GetHomePage returns the default homepage DIY config
func (s *DIYService) GetHomePage(ctx context.Context) (*DIYConfig, error) {
	var configJSON string
	err := s.db.Pool().QueryRow(ctx, `
		SELECT config FROM diy_pages 
		WHERE type = 'home' AND is_default = true AND status = 'active'
		LIMIT 1
	`).Scan(&configJSON)

	if err != nil {
		// Return default config if not found
		return s.getDefaultHomeConfig(), nil
	}

	var config DIYConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return s.getDefaultHomeConfig(), nil
	}

	return &config, nil
}

// GetByID returns a DIY page by ID
func (s *DIYService) GetByID(ctx context.Context, id string) (*DIYConfig, error) {
	var configJSON string
	err := s.db.Pool().QueryRow(ctx, `
		SELECT config FROM diy_pages WHERE id = $1
	`, id).Scan(&configJSON)

	if err != nil {
		return nil, err
	}

	var config DIYConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// getDefaultHomeConfig returns a default homepage configuration
func (s *DIYService) getDefaultHomeConfig() *DIYConfig {
	return &DIYConfig{
		ID:        "default",
		Name:      "榛樿棣栭〉",
		Type:      "home",
		IsDefault: true,
		Status:    "active",
		Config: map[string]interface{}{
			"backgroundColor": "#f5f5f5",
		},
		Components: []DIYComponent{
			{
				ID:   "banner_1",
				Type: "banner",
				Name: "轮播图",
				Props: map[string]interface{}{
					"list":   []map[string]interface{}{},
					"height": 300,
				},
			},
			{
				ID:   "menu_1",
				Type: "category-nav",
				Name: "功能菜单",
				Props: map[string]interface{}{
					"list": []map[string]interface{}{
						{"name": "分类", "icon": "/assets/icons/category.png", "link": "/pages/category/index"},
						{"name": "直播", "icon": "/assets/icons/live.png", "link": "/packageLive/pages/list/index"},
						{"name": "优惠券", "icon": "/assets/images/default-product.png", "link": "/packageUser/pages/coupon/list"},
						{"name": "我的订单", "icon": "/assets/images/default-product.png", "link": "/packageOrder/pages/list/index"},
					},
				},
			},
			{
				ID:   "product_1",
				Type: "product-list",
				Name: "热门商品",
				Props: map[string]interface{}{
					"title":    "热门推荐",
					"type":     "hot",
					"limit":    10,
					"showMore": true,
				},
			},
		},
	}
}

// ============ 主题风格配置 ============

// ThemeConfig represents theme configuration
type ThemeConfig struct {
	PrimaryColor        string `json:"primaryColor"`
	GradientColor       string `json:"gradientColor"`
	NavStyle            string `json:"navStyle"`
	NavBgColor          string `json:"navBgColor"`
	NavTextColor        string `json:"navTextColor"`
	TabBarActiveColor   string `json:"tabBarActiveColor"`
	TabBarInactiveColor string `json:"tabBarInactiveColor"`
	PageBgColor         string `json:"pageBgColor"`
	CardRadius          int    `json:"cardRadius"`
	ButtonRadius        int    `json:"buttonRadius"`
	ButtonStyle         string `json:"buttonStyle"`
}

// GetThemeConfig returns theme configuration
func (s *DIYService) GetThemeConfig(ctx context.Context, tenantSchema string) (*ThemeConfig, error) {
	// Validate schema name to prevent SQL injection
	if err := database.ValidateSchemaName(tenantSchema); err != nil {
		return nil, fmt.Errorf("invalid schema name: %w", err)
	}

	var configJSON string
	query := fmt.Sprintf(`
		SELECT config FROM %s.shop_diy_configs
		WHERE config_type = 'theme'
		LIMIT 1
	`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, query).Scan(&configJSON)

	if err != nil {
		return s.getDefaultThemeConfig(), nil
	}

	var config ThemeConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return s.getDefaultThemeConfig(), nil
	}

	return &config, nil
}

// SaveThemeConfig saves theme configuration
func (s *DIYService) SaveThemeConfig(ctx context.Context, tenantSchema string, config *ThemeConfig) error {
	// Validate schema name to prevent SQL injection
	if err := database.ValidateSchemaName(tenantSchema); err != nil {
		return fmt.Errorf("invalid schema name: %w", err)
	}

	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.shop_diy_configs (tenant_id, config_type, config, created_at, updated_at)
		VALUES ('default', 'theme', $1, NOW(), NOW())
		ON CONFLICT (tenant_id, config_type)
		DO UPDATE SET config = $1, updated_at = NOW()
	`, tenantSchema)
	_, err = s.db.Pool().Exec(ctx, query, configJSON)

	return err
}

func (s *DIYService) getDefaultThemeConfig() *ThemeConfig {
	return &ThemeConfig{
		PrimaryColor:        "#e93323",
		GradientColor:       "#ff6b35",
		NavStyle:            "gradient",
		NavBgColor:          "#e93323",
		NavTextColor:        "white",
		TabBarActiveColor:   "#e93323",
		TabBarInactiveColor: "#999999",
		PageBgColor:         "#f5f5f5",
		CardRadius:          12,
		ButtonRadius:        20,
		ButtonStyle:         "gradient",
	}
}

// ============ 鎮诞鑿滃崟閰嶇疆 ============

// FloatingMenuItem represents a floating menu item
type FloatingMenuItem struct {
	Icon      string `json:"icon"`
	Name      string `json:"name"`
	LinkType  string `json:"linkType"`
	LinkValue string `json:"linkValue"`
}

// FloatingMenuConfig represents floating menu configuration
type FloatingMenuConfig struct {
	Enabled   bool               `json:"enabled"`
	Position  string             `json:"position"`
	Style     string             `json:"style"`
	MainIcon  string             `json:"mainIcon"`
	MainColor string             `json:"mainColor"`
	MenuItems []FloatingMenuItem `json:"menuItems"`
}

// GetFloatingMenuConfig returns floating menu configuration
func (s *DIYService) GetFloatingMenuConfig(ctx context.Context, tenantSchema string) (*FloatingMenuConfig, error) {
	var configJSON string
	query := fmt.Sprintf(`
		SELECT config FROM %s.shop_diy_configs 
		WHERE config_type = 'floating_menu'
		LIMIT 1
	`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, query).Scan(&configJSON)

	if err != nil {
		return s.getDefaultFloatingMenuConfig(), nil
	}

	var config FloatingMenuConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return s.getDefaultFloatingMenuConfig(), nil
	}

	return &config, nil
}

// SaveFloatingMenuConfig saves floating menu configuration
func (s *DIYService) SaveFloatingMenuConfig(ctx context.Context, tenantSchema string, config *FloatingMenuConfig) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.shop_diy_configs (tenant_id, config_type, config, created_at, updated_at)
		VALUES ('default', 'floating_menu', $1, NOW(), NOW())
		ON CONFLICT (tenant_id, config_type) 
		DO UPDATE SET config = $1, updated_at = NOW()
	`, tenantSchema)
	_, err = s.db.Pool().Exec(ctx, query, configJSON)

	return err
}

func (s *DIYService) getDefaultFloatingMenuConfig() *FloatingMenuConfig {
	return &FloatingMenuConfig{
		Enabled:   true,
		Position:  "right-bottom",
		Style:     "circle",
		MainIcon:  "menu",
		MainColor: "#e93323",
		MenuItems: []FloatingMenuItem{
			{Icon: "service", Name: "瀹㈡湇", LinkType: "service", LinkValue: ""},
			{Icon: "phone", Name: "鐢佃瘽", LinkType: "phone", LinkValue: "400-123-4567"},
			{Icon: "home", Name: "棣栭〉", LinkType: "page", LinkValue: "/pages/index/index"},
		},
	}
}

// ============ 涓汉涓績閰嶇疆 ============

// UserCenterConfig represents user center page configuration
type UserCenterConfig struct {
	Header struct {
		BgType        string `json:"bgType"`
		BgColor       string `json:"bgColor"`
		GradientStart string `json:"gradientStart"`
		GradientEnd   string `json:"gradientEnd"`
		BgImage       string `json:"bgImage"`
		Height        int    `json:"height"`
	} `json:"header"`
	Order struct {
		Show  bool     `json:"show"`
		Style string   `json:"style"`
		Items []string `json:"items"`
	} `json:"order"`
	Menus []struct {
		Icon string `json:"icon"`
		Name string `json:"name"`
		Link string `json:"link"`
	} `json:"menus"`
	Member struct {
		ShowLevel   bool `json:"showLevel"`
		ShowPoints  bool `json:"showPoints"`
		ShowBalance bool `json:"showBalance"`
		ShowCoupon  bool `json:"showCoupon"`
		ShowCollect bool `json:"showCollect"`
		ShowHistory bool `json:"showHistory"`
	} `json:"member"`
}

// GetUserCenterConfig returns user center configuration
func (s *DIYService) GetUserCenterConfig(ctx context.Context, tenantSchema string) (*UserCenterConfig, error) {
	var configJSON string
	query := fmt.Sprintf(`
		SELECT config FROM %s.shop_diy_configs 
		WHERE config_type = 'user_center'
		LIMIT 1
	`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, query).Scan(&configJSON)

	if err != nil {
		return s.getDefaultUserCenterConfig(), nil
	}

	var config UserCenterConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return s.getDefaultUserCenterConfig(), nil
	}

	return &config, nil
}

// SaveUserCenterConfig saves user center configuration
func (s *DIYService) SaveUserCenterConfig(ctx context.Context, tenantSchema string, config *UserCenterConfig) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.shop_diy_configs (tenant_id, config_type, config, created_at, updated_at)
		VALUES ('default', 'user_center', $1, NOW(), NOW())
		ON CONFLICT (tenant_id, config_type) 
		DO UPDATE SET config = $1, updated_at = NOW()
	`, tenantSchema)
	_, err = s.db.Pool().Exec(ctx, query, configJSON)

	return err
}

func (s *DIYService) getDefaultUserCenterConfig() *UserCenterConfig {
	config := &UserCenterConfig{}
	config.Header.BgType = "gradient"
	config.Header.BgColor = "#e93323"
	config.Header.GradientStart = "#e93323"
	config.Header.GradientEnd = "#ff6b35"
	config.Header.Height = 200
	config.Order.Show = true
	config.Order.Style = "icon"
	config.Order.Items = []string{"pending_payment", "pending_shipment", "pending_receipt", "pending_review", "after_sale"}
	config.Menus = []struct {
		Icon string `json:"icon"`
		Name string `json:"name"`
		Link string `json:"link"`
	}{
		{Icon: "address", Name: "收货地址", Link: "/pages/users/address/list"},
		{Icon: "coupon", Name: "优惠券", Link: "/pages/users/coupon/list"},
		{Icon: "collect", Name: "我的收藏", Link: "/pages/users/collect/list"},
		{Icon: "service", Name: "联系客服", Link: ""},
	}
	config.Member.ShowLevel = true
	config.Member.ShowPoints = true
	config.Member.ShowBalance = true
	config.Member.ShowCoupon = true
	config.Member.ShowCollect = true
	return config
}

// ============ 鍟嗗搧鍒嗙被閰嶇疆 ============

// CategoryConfig represents category page configuration
type CategoryConfig struct {
	Style         string `json:"style"`
	LeftWidth     int    `json:"leftWidth"`
	LeftBgColor   string `json:"leftBgColor"`
	ActiveStyle   string `json:"activeStyle"`
	TopStyle      string `json:"topStyle"`
	TopCount      int    `json:"topCount"`
	GridColumns   int    `json:"gridColumns"`
	ShowIcon      bool   `json:"showIcon"`
	IconShape     string `json:"iconShape"`
	IconSize      int    `json:"iconSize"`
	ProductLayout string `json:"productLayout"`
	ShowSales     bool   `json:"showSales"`
	ShowCart      bool   `json:"showCart"`
}

// GetCategoryConfig returns category page configuration
func (s *DIYService) GetCategoryConfig(ctx context.Context, tenantSchema string) (*CategoryConfig, error) {
	var configJSON string
	query := fmt.Sprintf(`
		SELECT config FROM %s.shop_diy_configs 
		WHERE config_type = 'category'
		LIMIT 1
	`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, query).Scan(&configJSON)

	if err != nil {
		return s.getDefaultCategoryConfig(), nil
	}

	var config CategoryConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return s.getDefaultCategoryConfig(), nil
	}

	return &config, nil
}

// SaveCategoryConfig saves category page configuration
func (s *DIYService) SaveCategoryConfig(ctx context.Context, tenantSchema string, config *CategoryConfig) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.shop_diy_configs (tenant_id, config_type, config, created_at, updated_at)
		VALUES ('default', 'category', $1, NOW(), NOW())
		ON CONFLICT (tenant_id, config_type) 
		DO UPDATE SET config = $1, updated_at = NOW()
	`, tenantSchema)
	_, err = s.db.Pool().Exec(ctx, query, configJSON)

	return err
}

func (s *DIYService) getDefaultCategoryConfig() *CategoryConfig {
	return &CategoryConfig{
		Style:         "left-right",
		LeftWidth:     100,
		LeftBgColor:   "#f5f5f5",
		ActiveStyle:   "line",
		TopStyle:      "scroll",
		TopCount:      5,
		GridColumns:   4,
		ShowIcon:      true,
		IconShape:     "circle",
		IconSize:      56,
		ProductLayout: "two",
		ShowSales:     true,
		ShowCart:      true,
	}
}

// ============ 鍟嗗搧璇︽儏閰嶇疆 ============

// ProductDetailConfig represents product detail page configuration
type ProductDetailConfig struct {
	BannerStyle       string   `json:"bannerStyle"`
	BannerHeight      int      `json:"bannerHeight"`
	IndicatorStyle    string   `json:"indicatorStyle"`
	PriceStyle        string   `json:"priceStyle"`
	ShowOriginalPrice bool     `json:"showOriginalPrice"`
	ShowSales         bool     `json:"showSales"`
	ShowStock         bool     `json:"showStock"`
	ShowCoupon        bool     `json:"showCoupon"`
	ShowPromotion     bool     `json:"showPromotion"`
	ShowVipPrice      bool     `json:"showVipPrice"`
	ShowPoints        bool     `json:"showPoints"`
	ShowShareEarn     bool     `json:"showShareEarn"`
	ShowServiceTags   bool     `json:"showServiceTags"`
	ServiceTags       []string `json:"serviceTags"`
	ShowShopInfo      bool     `json:"showShopInfo"`
	Footer            struct {
		ShowService bool   `json:"showService"`
		ShowCollect bool   `json:"showCollect"`
		ShowCart    bool   `json:"showCart"`
		ButtonStyle string `json:"buttonStyle"`
		CartColor   string `json:"cartColor"`
		BuyColor    string `json:"buyColor"`
	} `json:"footer"`
}

// GetProductDetailConfig returns product detail page configuration
func (s *DIYService) GetProductDetailConfig(ctx context.Context, tenantSchema string) (*ProductDetailConfig, error) {
	var configJSON string
	query := fmt.Sprintf(`
		SELECT config FROM %s.shop_diy_configs 
		WHERE config_type = 'product_detail'
		LIMIT 1
	`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, query).Scan(&configJSON)

	if err != nil {
		return s.getDefaultProductDetailConfig(), nil
	}

	var config ProductDetailConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return s.getDefaultProductDetailConfig(), nil
	}

	return &config, nil
}

// SaveProductDetailConfig saves product detail page configuration
func (s *DIYService) SaveProductDetailConfig(ctx context.Context, tenantSchema string, config *ProductDetailConfig) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.shop_diy_configs (tenant_id, config_type, config, created_at, updated_at)
		VALUES ('default', 'product_detail', $1, NOW(), NOW())
		ON CONFLICT (tenant_id, config_type) 
		DO UPDATE SET config = $1, updated_at = NOW()
	`, tenantSchema)
	_, err = s.db.Pool().Exec(ctx, query, configJSON)

	return err
}

func (s *DIYService) getDefaultProductDetailConfig() *ProductDetailConfig {
	config := &ProductDetailConfig{
		BannerStyle:       "normal",
		BannerHeight:      300,
		IndicatorStyle:    "dot",
		PriceStyle:        "normal",
		ShowOriginalPrice: true,
		ShowSales:         true,
		ShowStock:         true,
		ShowCoupon:        true,
		ShowPromotion:     true,
		ShowVipPrice:      true,
		ShowPoints:        true,
		ShowShareEarn:     false,
		ShowServiceTags:   true,
		ServiceTags:       []string{"genuine", "return7", "fast"},
		ShowShopInfo:      true,
	}
	config.Footer.ShowService = true
	config.Footer.ShowCollect = true
	config.Footer.ShowCart = true
	config.Footer.ButtonStyle = "round"
	config.Footer.CartColor = "#ff9500"
	config.Footer.BuyColor = "#e93323"
	return config
}

// ============ DIY Pages CRUD ============

// ListDiyPages returns paginated list of DIY pages
func (s *DIYService) ListDiyPages(ctx context.Context, tenantSchema string, pageType string, page, perPage int) (*DiyPageListResponse, error) {
	// Validate schema name to prevent SQL injection
	if err := database.ValidateSchemaName(tenantSchema); err != nil {
		return nil, fmt.Errorf("invalid schema name: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	offset := (page - 1) * perPage

	// Count total - use parameterized query for pageType
	var total int
	var countQuery string
	var countArgs []interface{}

	if pageType != "" {
		countQuery = fmt.Sprintf(`SELECT COUNT(*) FROM %s.diy_pages WHERE type = $1`, tenantSchema)
		countArgs = []interface{}{pageType}
	} else {
		countQuery = fmt.Sprintf(`SELECT COUNT(*) FROM %s.diy_pages`, tenantSchema)
		countArgs = []interface{}{}
	}

	err := s.db.Pool().QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		// Table might not exist, return empty list
		return &DiyPageListResponse{
			Total:   0,
			Page:    page,
			PerPage: perPage,
			Data:    []DiyPage{},
		}, nil
	}

	// Get pages - use parameterized query
	var query string
	var queryArgs []interface{}

	if pageType != "" {
		query = fmt.Sprintf(`
			SELECT id, name, type, config, is_published, is_home, created_at, updated_at
			FROM %s.diy_pages WHERE type = $1
			ORDER BY is_home DESC, updated_at DESC LIMIT $2 OFFSET $3
		`, tenantSchema)
		queryArgs = []interface{}{pageType, perPage, offset}
	} else {
		query = fmt.Sprintf(`
			SELECT id, name, type, config, is_published, is_home, created_at, updated_at
			FROM %s.diy_pages
			ORDER BY is_home DESC, updated_at DESC LIMIT $1 OFFSET $2
		`, tenantSchema)
		queryArgs = []interface{}{perPage, offset}
	}

	rows, err := s.db.Pool().Query(ctx, query, queryArgs...)
	if err != nil {
		return &DiyPageListResponse{
			Total:   0,
			Page:    page,
			PerPage: perPage,
			Data:    []DiyPage{},
		}, nil
	}
	defer rows.Close()

	var pages []DiyPage
	for rows.Next() {
		var p DiyPage
		var configJSON string
		err := rows.Scan(&p.ID, &p.Name, &p.Type, &configJSON, &p.IsPublished, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			continue
		}
		var config DiyPageConfig
		if err := json.Unmarshal([]byte(configJSON), &config); err == nil {
			p.Config = &config
		}
		pages = append(pages, p)
	}

	if pages == nil {
		pages = []DiyPage{}
	}

	return &DiyPageListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    pages,
	}, nil
}

// GetDiyPage returns a DIY page by ID
func (s *DIYService) GetDiyPage(ctx context.Context, tenantSchema, id string) (*DiyPage, error) {
	query := fmt.Sprintf(`
		SELECT id, name, type, config, is_published, is_home, created_at, updated_at 
		FROM %s.diy_pages WHERE id = $1
	`, tenantSchema)

	var p DiyPage
	var configJSON string
	err := s.db.Pool().QueryRow(ctx, query, id).Scan(&p.ID, &p.Name, &p.Type, &configJSON, &p.IsPublished, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}

	var config DiyPageConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err == nil {
		p.Config = &config
	}

	return &p, nil
}

// CreateDiyPage creates a new DIY page
func (s *DIYService) CreateDiyPage(ctx context.Context, tenantSchema string, page *DiyPage) (*DiyPage, error) {
	page.ID = uuid.New().String()
	page.CreatedAt = time.Now()
	page.UpdatedAt = time.Now()

	// 纭繚 type 鏈夊€硷紝榛樿涓?home
	if page.Type == "" {
		page.Type = "home"
	}

	if page.Config == nil {
		page.Config = &DiyPageConfig{
			Page: PageSettings{
				Title:           page.Name,
				BackgroundColor: "#f5f5f5",
				BackgroundImage: "",
			},
			Components: []DIYComponent{},
		}
	}

	configJSON, err := json.Marshal(page.Config)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.diy_pages (id, name, type, config, is_published, is_home, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, tenantSchema)

	_, err = s.db.Pool().Exec(ctx, query, page.ID, page.Name, page.Type, configJSON, page.IsPublished, page.IsHome, page.CreatedAt, page.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return page, nil
}

// UpdateDiyPage updates a DIY page
func (s *DIYService) UpdateDiyPage(ctx context.Context, tenantSchema, id string, page *DiyPage) (*DiyPage, error) {
	page.UpdatedAt = time.Now()

	configJSON, err := json.Marshal(page.Config)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		UPDATE %s.diy_pages 
		SET name = $1, type = $2, config = $3, is_published = $4, updated_at = $5
		WHERE id = $6
	`, tenantSchema)

	_, err = s.db.Pool().Exec(ctx, query, page.Name, page.Type, configJSON, page.IsPublished, page.UpdatedAt, id)
	if err != nil {
		return nil, err
	}

	page.ID = id
	return page, nil
}

// DeleteDiyPage deletes a DIY page
func (s *DIYService) DeleteDiyPage(ctx context.Context, tenantSchema, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s.diy_pages WHERE id = $1 AND is_home = false`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("cannot delete home page or page not found")
	}
	return nil
}

// CopyDiyPage creates a copy of an existing DIY page
func (s *DIYService) CopyDiyPage(ctx context.Context, tenantSchema, id string) (*DiyPage, error) {
	// Get the original page
	original, err := s.GetDiyPage(ctx, tenantSchema, id)
	if err != nil {
		return nil, fmt.Errorf("original page not found: %w", err)
	}

	// Create a new page with copied configuration
	// 淇濇寔鍘熼〉闈㈢殑绫诲瀷锛岃繖鏍烽椤靛鍒跺悗浠嶇劧鏄椤电被鍨?
	newPage := &DiyPage{
		ID:          uuid.New().String(),
		Name:        original.Name + " (鍓湰)",
		Type:        original.Type, // 淇濇寔鍘熼〉闈㈢被鍨?
		Config:      original.Config,
		IsPublished: false, // Copied pages start as draft
		IsHome:      false, // Copied pages are never home
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	configJSON, err := json.Marshal(newPage.Config)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.diy_pages (id, name, type, config, is_published, is_home, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, tenantSchema)

	_, err = s.db.Pool().Exec(ctx, query, newPage.ID, newPage.Name, newPage.Type, configJSON, newPage.IsPublished, newPage.IsHome, newPage.CreatedAt, newPage.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return newPage, nil
}

// PublishDiyPage publishes a DIY page
func (s *DIYService) PublishDiyPage(ctx context.Context, tenantSchema, id string) (*DiyPage, error) {
	query := fmt.Sprintf(`
		UPDATE %s.diy_pages SET is_published = true, updated_at = NOW() WHERE id = $1
	`, tenantSchema)
	_, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return nil, err
	}
	return s.GetDiyPage(ctx, tenantSchema, id)
}

// SetHomePage sets a DIY page as home page
func (s *DIYService) SetHomePage(ctx context.Context, tenantSchema, id string) (*DiyPage, error) {
	// First, verify the page exists and is published
	checkQuery := fmt.Sprintf(`SELECT is_published, config FROM %s.diy_pages WHERE id = $1`, tenantSchema)
	var isPublished bool
	var configJSON string
	err := s.db.Pool().QueryRow(ctx, checkQuery, id).Scan(&isPublished, &configJSON)
	if err != nil {
		return nil, fmt.Errorf("页面不存在")
	}

	// Validate page is published
	if !isPublished {
		return nil, fmt.Errorf("请先发布页面后再设为首页")
	}

	// Validate page has valid config with components
	if configJSON != "" && configJSON != "{}" {
		var config DiyPageConfig
		if err := json.Unmarshal([]byte(configJSON), &config); err == nil {
			if len(config.Components) == 0 {
				return nil, fmt.Errorf("页面没有任何组件，请先添加组件后再设为首页")
			}
		}
	} else {
		return nil, fmt.Errorf("页面配置为空，请先编辑页面后再设为首页")
	}

	// Unset all home pages
	query1 := fmt.Sprintf(`UPDATE %s.diy_pages SET is_home = false WHERE is_home = true`, tenantSchema)
	_, _ = s.db.Pool().Exec(ctx, query1)

	// Set the new home page
	query2 := fmt.Sprintf(`UPDATE %s.diy_pages SET is_home = true, updated_at = NOW() WHERE id = $1`, tenantSchema)
	_, err = s.db.Pool().Exec(ctx, query2, id)
	if err != nil {
		return nil, err
	}

	return s.GetDiyPage(ctx, tenantSchema, id)
}

// GetHomePageConfig returns the current home page
func (s *DIYService) GetHomePageConfig(ctx context.Context, tenantSchema string) (*DiyPage, error) {
	// 璋冭瘯鏃ュ織
	s.log.Info("[DIY Service] GetHomePageConfig called", "tenantSchema", tenantSchema)
	fmt.Printf("[DIY Service] GetHomePageConfig called, tenantSchema: %s\n", tenantSchema)

	query := fmt.Sprintf(`
		SELECT id, name, type, config, is_published, is_home, created_at, updated_at 
		FROM %s.diy_pages WHERE is_home = true LIMIT 1
	`, tenantSchema)

	s.log.Info("[DIY Service] Executing query", "query", query)
	fmt.Printf("[DIY Service] Query: %s\n", query)

	var p DiyPage
	var configJSON string
	err := s.db.Pool().QueryRow(ctx, query).Scan(&p.ID, &p.Name, &p.Type, &configJSON, &p.IsPublished, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		// 璋冭瘯鏃ュ織
		s.log.Warn("[DIY Service] Query error, returning default", "error", err)
		fmt.Printf("[DIY Service] Query error: %v, returning default\n", err)
		// Return default home page
		return s.getDefaultDiyHomePage(), nil
	}

	s.log.Info("[DIY Service] Found page", "id", p.ID, "name", p.Name, "config_len", len(configJSON))
	fmt.Printf("[DIY Service] Found page: id=%s, name=%s, config_len=%d\n", p.ID, p.Name, len(configJSON))

	var config DiyPageConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err == nil {
		p.Config = &config
		s.log.Info("[DIY Service] Parsed config", "components_count", len(config.Components))
		fmt.Printf("[DIY Service] Parsed config, components count: %d\n", len(config.Components))
	} else {
		s.log.Error("[DIY Service] Failed to parse config", "error", err)
		fmt.Printf("[DIY Service] Failed to parse config: %v\n", err)
	}

	return &p, nil
}

func (s *DIYService) getDefaultDiyHomePage() *DiyPage {
	return &DiyPage{
		ID:          "default",
		Name:        "榛樿棣栭〉",
		Type:        "home",
		IsPublished: true,
		IsHome:      true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Config: &DiyPageConfig{
			Page: PageSettings{
				Title:           "首页",
				BackgroundColor: "#f5f5f5",
				BackgroundImage: "",
			},
			Components: []DIYComponent{
				{
					ID:   "banner_1",
					Type: "banner",
					Name: "轮播图",
					Props: map[string]interface{}{
						"images":        []interface{}{},
						"height":        300,
						"autoplay":      true,
						"interval":      3000,
						"indicatorType": "dot",
					},
				},
			},
		},
	}
}
