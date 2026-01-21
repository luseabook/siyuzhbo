package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/wechat"
)

// ProductService handles product management operations
type ProductService struct {
	db              *database.PostgresPool
	repo            *repository.ProductRepository
	log             *logger.Logger
	shopConfigSvc   *ShopConfigService
}

// NewProductService creates a new ProductService
func NewProductService(db *database.PostgresPool, log *logger.Logger, shopConfigSvc *ShopConfigService) *ProductService {
	return &ProductService{
		db:            db,
		repo:          repository.NewProductRepository(db),
		log:           log,
		shopConfigSvc: shopConfigSvc,
	}
}

// Create creates a new product
// Requirements 9.1: Create product with name, price, stock, images, description, category
func (s *ProductService) Create(ctx context.Context, tenantID string, req *models.CreateProductRequest) (*models.Product, error) {
	// Validate min buy
	minBuy := req.MinBuy
	if minBuy < 1 {
		minBuy = 1
	}

	product := &models.Product{
		Name:          req.Name,
		Description:   req.Description,
		MainImage:     req.MainImage,
		Images:        req.Images,
		Video:         req.Video,
		Price:         req.Price,
		OriginalPrice: req.OriginalPrice,
		Stock:         req.Stock,
		Status:        models.ProductStatusDraft,
		CategoryID:    req.CategoryID,
		BrandID:       req.BrandID,
		IsVirtual:     req.IsVirtual,
		VirtualFields: req.VirtualFields,
		LimitBuy:      req.LimitBuy,
		MinBuy:        minBuy,
		Sort:          req.Sort,
		IsHot:         req.IsHot,
		IsNew:         req.IsNew,
		IsBest:        req.IsBest,
		IsRecommend:   req.IsRecommend,
		ShowStock:     req.ShowStock,
		FreightTplID:  req.FreightTplID,
		Labels:        req.Labels,
	}

	if err := s.repo.Create(ctx, tenantID, product); err != nil {
		return nil, err
	}

	// Create SKUs if provided
	if len(req.SKUs) > 0 {
		for _, skuReq := range req.SKUs {
			sku := &models.ProductSKU{
				ProductID:  product.ID,
				SKUCode:    skuReq.SKUCode,
				SpecValues: skuReq.SpecValues,
				Price:      skuReq.Price,
				Stock:      skuReq.Stock,
			}
			if err := s.repo.CreateSKU(ctx, tenantID, sku); err != nil {
				s.log.Error("Failed to create SKU", "error", err, "product_id", product.ID)
			}
		}
	}

	s.log.Info("Product created", "tenant_id", tenantID, "product_id", product.ID, "name", product.Name)

	// Reload product with SKUs
	return s.repo.GetByID(ctx, tenantID, product.ID)
}

// GetByID gets a product by ID
func (s *ProductService) GetByID(ctx context.Context, tenantID, id string) (*models.Product, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Update updates a product
// Requirements 9.2: Update product information and record modification log
func (s *ProductService) Update(ctx context.Context, tenantID, id string, req *models.UpdateProductRequest) (*models.Product, error) {
	// Validate min buy if provided
	if req.MinBuy != nil && *req.MinBuy < 1 {
		minBuy := 1
		req.MinBuy = &minBuy
	}

	product, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	// Update SKUs if provided
	if req.SKUs != nil {
		// Delete existing SKUs and recreate
		if err := s.repo.DeleteSKUsByProductID(ctx, tenantID, id); err != nil {
			s.log.Error("Failed to delete existing SKUs", "error", err, "product_id", id)
		}

		for _, skuReq := range req.SKUs {
			sku := &models.ProductSKU{
				ProductID:  id,
				SKUCode:    skuReq.SKUCode,
				SpecValues: skuReq.SpecValues,
				Price:      skuReq.Price,
				Stock:      skuReq.Stock,
			}
			if skuReq.ID != "" {
				sku.ID = skuReq.ID
			}
			if err := s.repo.CreateSKU(ctx, tenantID, sku); err != nil {
				s.log.Error("Failed to create SKU", "error", err, "product_id", id)
			}
		}

		// Reload product with updated SKUs
		product, err = s.repo.GetByID(ctx, tenantID, id)
		if err != nil {
			return nil, err
		}
	}

	s.log.Info("Product updated", "tenant_id", tenantID, "product_id", id)
	return product, nil
}

// Delete soft deletes a product
// Requirements 9.3: Soft delete product, preserve data for associated orders
func (s *ProductService) Delete(ctx context.Context, tenantID, id string) error {
	// Get product first to log the name
	product, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Product deleted", "tenant_id", tenantID, "product_id", id, "name", product.Name)
	return nil
}

// List lists products with pagination and filtering
func (s *ProductService) List(ctx context.Context, tenantID string, filter *models.ProductFilter) (*models.ProductListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// SetOnline sets product status to online
// Requirements 9.4: Online product, visible and purchasable
func (s *ProductService) SetOnline(ctx context.Context, tenantID, id string) error {
	if err := s.repo.UpdateStatus(ctx, tenantID, id, models.ProductStatusOnline); err != nil {
		return err
	}
	s.log.Info("Product set online", "tenant_id", tenantID, "product_id", id)
	return nil
}

// SetOffline sets product status to offline
// Requirements 9.5: Offline product, not purchasable but data preserved
func (s *ProductService) SetOffline(ctx context.Context, tenantID, id string) error {
	if err := s.repo.UpdateStatus(ctx, tenantID, id, models.ProductStatusOffline); err != nil {
		return err
	}
	s.log.Info("Product set offline", "tenant_id", tenantID, "product_id", id)
	return nil
}


// BatchUpdateStatus batch updates product status
// Requirements 9.14, 9.15, 9.16: Batch online/offline/delete
func (s *ProductService) BatchUpdateStatus(ctx context.Context, tenantID string, req *models.BatchProductStatusRequest) (int64, error) {
	affected, err := s.repo.BatchUpdateStatus(ctx, tenantID, req.ProductIDs, req.Status)
	if err != nil {
		return 0, err
	}
	s.log.Info("Batch product status updated", "tenant_id", tenantID, "status", req.Status, "affected", affected)
	return affected, nil
}

// UpdateStock updates product or SKU stock
// Requirements 9.6, 9.18: Stock management with quick modification
func (s *ProductService) UpdateStock(ctx context.Context, tenantID, productID string, req *models.UpdateProductStockRequest) (*models.ProductStockResponse, error) {
	var newStock int
	var err error

	if req.SKUID != "" {
		// Update SKU stock
		if req.SetTo != nil {
			err = s.repo.SetSKUStock(ctx, tenantID, req.SKUID, *req.SetTo)
			if err == nil {
				newStock = *req.SetTo
			}
		} else {
			newStock, err = s.repo.UpdateSKUStock(ctx, tenantID, req.SKUID, req.Delta)
		}
	} else {
		// Update product stock
		if req.SetTo != nil {
			err = s.repo.SetProductStock(ctx, tenantID, productID, *req.SetTo)
			if err == nil {
				newStock = *req.SetTo
			}
		} else {
			newStock, err = s.repo.UpdateProductStock(ctx, tenantID, productID, req.Delta)
		}
	}

	if err != nil {
		return nil, err
	}

	s.log.Info("Stock updated", "tenant_id", tenantID, "product_id", productID, "sku_id", req.SKUID, "new_stock", newStock)

	return &models.ProductStockResponse{
		ProductID: productID,
		SKUID:     req.SKUID,
		Stock:     newStock,
	}, nil
}

// GenerateSKUs generates SKU combinations from specs
// Requirements 9.7: Generate SKU combinations from spec options
func (s *ProductService) GenerateSKUs(ctx context.Context, req *models.GenerateSKUsRequest) (*models.GenerateSKUsResponse, error) {
	if len(req.Specs) == 0 {
		return &models.GenerateSKUsResponse{SKUs: []*models.ProductSKU{}}, nil
	}

	// Generate all combinations
	combinations := generateCombinations(req.Specs)

	skus := make([]*models.ProductSKU, len(combinations))
	for i, combo := range combinations {
		skus[i] = &models.ProductSKU{
			SpecValues: combo,
			Price:      req.Price,
			Stock:      req.Stock,
		}
	}

	return &models.GenerateSKUsResponse{SKUs: skus}, nil
}

// generateCombinations generates all combinations of spec values
func generateCombinations(specs []models.ProductSpec) []map[string]string {
	if len(specs) == 0 {
		return []map[string]string{}
	}

	// Start with first spec
	result := []map[string]string{}
	for _, value := range specs[0].Values {
		result = append(result, map[string]string{specs[0].Name: value})
	}

	// Add remaining specs
	for i := 1; i < len(specs); i++ {
		spec := specs[i]
		newResult := []map[string]string{}
		for _, existing := range result {
			for _, value := range spec.Values {
				newCombo := make(map[string]string)
				for k, v := range existing {
					newCombo[k] = v
				}
				newCombo[spec.Name] = value
				newResult = append(newResult, newCombo)
			}
		}
		result = newResult
	}

	return result
}

// BatchSetLabels batch sets labels for products
// Requirements 9.17: Batch set product labels
func (s *ProductService) BatchSetLabels(ctx context.Context, tenantID string, req *models.BatchProductLabelRequest) (int64, error) {
	affected, err := s.repo.BatchSetLabels(ctx, tenantID, req.ProductIDs, req.Labels)
	if err != nil {
		return 0, err
	}
	s.log.Info("Batch labels set", "tenant_id", tenantID, "affected", affected, "labels", req.Labels)
	return affected, nil
}

// UpdateRecommendFlags updates product recommendation flags
// Requirements 9.20: Set product as hot/best/new/recommend
func (s *ProductService) UpdateRecommendFlags(ctx context.Context, tenantID, productID string, req *models.ProductRecommendRequest) error {
	if err := s.repo.UpdateRecommendFlags(ctx, tenantID, productID, req); err != nil {
		return err
	}
	s.log.Info("Product recommend flags updated", "tenant_id", tenantID, "product_id", productID)
	return nil
}

// UpdateLimits updates product purchase limits
// Requirements 9.8, 9.22: Set limit buy and min buy
func (s *ProductService) UpdateLimits(ctx context.Context, tenantID, productID string, req *models.ProductLimitRequest) error {
	minBuy := req.MinBuy
	if minBuy < 1 {
		minBuy = 1
	}

	if err := s.repo.UpdateLimits(ctx, tenantID, productID, req.LimitBuy, minBuy); err != nil {
		return err
	}
	s.log.Info("Product limits updated", "tenant_id", tenantID, "product_id", productID, "limit_buy", req.LimitBuy, "min_buy", minBuy)
	return nil
}

// UpdateVirtualConfig updates virtual product configuration
// Requirements 9.10: Virtual product field configuration
func (s *ProductService) UpdateVirtualConfig(ctx context.Context, tenantID, productID string, req *models.VirtualProductConfig) error {
	if err := s.repo.UpdateVirtualConfig(ctx, tenantID, productID, req.IsVirtual, req.VirtualFields); err != nil {
		return err
	}
	s.log.Info("Virtual config updated", "tenant_id", tenantID, "product_id", productID, "is_virtual", req.IsVirtual)
	return nil
}

// GetSKUs gets all SKUs for a product
func (s *ProductService) GetSKUs(ctx context.Context, tenantID, productID string) ([]*models.ProductSKU, error) {
	return s.repo.GetSKUsByProductID(ctx, tenantID, productID)
}

// IncrementSales increments product sales count (called when order is completed)
func (s *ProductService) IncrementSales(ctx context.Context, tenantID, productID string, quantity int) error {
	return s.repo.IncrementSales(ctx, tenantID, productID, quantity)
}

// GetMiniProgramQRCode generates mini program QR code for a product
func (s *ProductService) GetMiniProgramQRCode(ctx context.Context, tenantID, productID string) ([]byte, error) {
	// Get mini program config
	tenantSchema := database.GetSchemaName(tenantID)
	appID, appSecret, err := s.shopConfigSvc.GetMiniProgramConfig(ctx, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("获取小程序配置失败: %w", err)
	}
	if appID == "" || appSecret == "" {
		return nil, fmt.Errorf("请先在店铺设置中配置小程序AppID和AppSecret")
	}

	// Create mini program client
	client := wechat.NewMiniProgramClient(appID, appSecret)

	// Get access token
	tokenResp, err := client.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	// Generate QR code
	// scene参数最大32个字符，使用id=xxx格式
	scene := fmt.Sprintf("id=%s", productID)
	if len(scene) > 32 {
		scene = productID[:32]
	}

	qrReq := &wechat.GetUnlimitedQRCodeRequest{
		Scene:      scene,
		Page:       "packageGoods/pages/detail/index",
		CheckPath:  false,
		EnvVersion: "release",
		Width:      280,
	}

	qrcode, err := client.GetUnlimitedQRCode(tokenResp.AccessToken, qrReq)
	if err != nil {
		return nil, fmt.Errorf("生成小程序码失败: %w", err)
	}

	return qrcode, nil
}

// CopyProduct copies a product with all its data
// Requirements 1.1, 1.2, 1.3, 1.4, 1.5: Product copy functionality
func (s *ProductService) CopyProduct(ctx context.Context, tenantID, productID string) (*models.Product, error) {
	// Copy product using repository
	newProduct, err := s.repo.CopyProduct(ctx, tenantID, productID)
	if err != nil {
		s.log.Error("Failed to copy product", "error", err, "tenant_id", tenantID, "product_id", productID)
		return nil, err
	}

	s.log.Info("Product copied", "tenant_id", tenantID, "original_id", productID, "new_id", newProduct.ID, "name", newProduct.Name)
	return newProduct, nil
}
