package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// FreightService handles freight template and express company management
type FreightService struct {
	db          *database.PostgresPool
	repo        *repository.FreightRepository
	productRepo *repository.ProductRepository
	log         *logger.Logger
}

// NewFreightService creates a new FreightService
func NewFreightService(db *database.PostgresPool, log *logger.Logger) *FreightService {
	return &FreightService{
		db:          db,
		repo:        repository.NewFreightRepository(db),
		productRepo: repository.NewProductRepository(db),
		log:         log,
	}
}

// Freight Template Operations

// CreateTemplate creates a new freight template
// Requirements 40.1: Create freight template with name and charge type
func (s *FreightService) CreateTemplate(ctx context.Context, tenantID string, req *models.CreateFreightTemplateRequest) (*models.FreightTemplate, error) {
	template := &models.FreightTemplate{
		Name:       req.Name,
		ChargeType: req.ChargeType,
		IsDefault:  req.IsDefault,
		Sort:       req.Sort,
		NoDelivery: req.NoDelivery,
	}

	// Convert region requests to models
	if len(req.Regions) > 0 {
		template.Regions = make([]*models.FreightRegion, len(req.Regions))
		for i, regionReq := range req.Regions {
			template.Regions[i] = &models.FreightRegion{
				Regions:       regionReq.Regions,
				FirstUnit:     regionReq.FirstUnit,
				FirstPrice:    regionReq.FirstPrice,
				ContinueUnit:  regionReq.ContinueUnit,
				ContinuePrice: regionReq.ContinuePrice,
			}
		}
	}

	// Convert free rule requests to models
	if len(req.FreeRules) > 0 {
		template.FreeRules = make([]*models.FreightFreeRule, len(req.FreeRules))
		for i, ruleReq := range req.FreeRules {
			template.FreeRules[i] = &models.FreightFreeRule{
				Regions:   ruleReq.Regions,
				FreeType:  ruleReq.FreeType,
				FreeValue: ruleReq.FreeValue,
			}
		}
	}

	if err := s.repo.CreateTemplate(ctx, tenantID, template); err != nil {
		return nil, err
	}

	s.log.Info("Freight template created", "tenant_id", tenantID, "template_id", template.ID, "name", template.Name)

	return s.repo.GetTemplateByID(ctx, tenantID, template.ID)
}

// GetTemplateByID gets a freight template by ID
func (s *FreightService) GetTemplateByID(ctx context.Context, tenantID, id string) (*models.FreightTemplate, error) {
	return s.repo.GetTemplateByID(ctx, tenantID, id)
}

// UpdateTemplate updates a freight template
// Requirements 40.5: Update template configuration
func (s *FreightService) UpdateTemplate(ctx context.Context, tenantID, id string, req *models.UpdateFreightTemplateRequest) (*models.FreightTemplate, error) {
	template, err := s.repo.UpdateTemplate(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Freight template updated", "tenant_id", tenantID, "template_id", id)
	return template, nil
}

// DeleteTemplate deletes a freight template
// Requirements 40.6: Check if template has associated products before deletion
func (s *FreightService) DeleteTemplate(ctx context.Context, tenantID, id string) error {
	// Get template first to log the name
	template, err := s.repo.GetTemplateByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.DeleteTemplate(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Freight template deleted", "tenant_id", tenantID, "template_id", id, "name", template.Name)
	return nil
}

// ListTemplates lists freight templates with pagination
func (s *FreightService) ListTemplates(ctx context.Context, tenantID string, filter *models.FreightTemplateFilter) (*models.FreightTemplateListResponse, error) {
	return s.repo.ListTemplates(ctx, tenantID, filter)
}

// ListAllTemplates lists all freight templates (for dropdowns)
func (s *FreightService) ListAllTemplates(ctx context.Context, tenantID string) ([]*models.FreightTemplate, error) {
	return s.repo.ListAllTemplates(ctx, tenantID)
}

// CalculateFreight calculates freight based on template rules
// Requirements 40.7: Calculate order freight based on template rules
func (s *FreightService) CalculateFreight(ctx context.Context, tenantID string, req *models.CalculateFreightRequest) (*models.CalculateFreightResponse, error) {
	template, err := s.repo.GetTemplateByID(ctx, tenantID, req.TemplateID)
	if err != nil {
		return nil, err
	}

	response := &models.CalculateFreightResponse{
		CanDeliver: true,
	}

	// Check if region is in no-delivery list
	for _, noDeliveryRegion := range template.NoDelivery {
		if noDeliveryRegion == req.Province || noDeliveryRegion == req.City {
			response.CanDeliver = false
			response.NoDeliverMsg = "该地区暂不支持配送"
			return response, nil
		}
	}

	// Check free shipping rules first
	for _, rule := range template.FreeRules {
		if s.regionMatches(req.Province, req.City, rule.Regions) {
			if rule.FreeType == "amount" && req.Amount >= rule.FreeValue {
				response.IsFree = true
				response.FreeReason = "满额包邮"
				response.Freight = 0
				return response, nil
			}
			if rule.FreeType == "quantity" && float64(req.Quantity) >= rule.FreeValue {
				response.IsFree = true
				response.FreeReason = "满件包邮"
				response.Freight = 0
				return response, nil
			}
		}
	}

	// Find matching region for freight calculation
	var matchedRegion *models.FreightRegion
	for _, region := range template.Regions {
		if s.regionMatches(req.Province, req.City, region.Regions) {
			matchedRegion = region
			break
		}
	}

	// If no specific region matched, use default (first region or calculate based on first unit)
	if matchedRegion == nil && len(template.Regions) > 0 {
		matchedRegion = template.Regions[0]
	}

	if matchedRegion == nil {
		// No region configuration, return 0 freight
		response.Freight = 0
		return response, nil
	}

	// Calculate freight based on charge type
	var freight float64
	if template.ChargeType == models.ChargeTypeByPiece {
		freight = s.calculateByPiece(req.Quantity, matchedRegion)
	} else {
		freight = s.calculateByWeight(req.Weight, matchedRegion)
	}

	response.Freight = freight
	return response, nil
}

// regionMatches checks if province/city matches any region in the list
func (s *FreightService) regionMatches(province, city string, regions []string) bool {
	for _, region := range regions {
		if region == province || region == city || region == "全国" {
			return true
		}
	}
	return false
}

// calculateByPiece calculates freight by piece/quantity
func (s *FreightService) calculateByPiece(quantity int, region *models.FreightRegion) float64 {
	if quantity <= 0 {
		return 0
	}

	firstUnit := int(region.FirstUnit)
	if firstUnit <= 0 {
		firstUnit = 1
	}

	if quantity <= firstUnit {
		return region.FirstPrice
	}

	// Calculate continue units
	remainingQuantity := quantity - firstUnit
	continueUnit := int(region.ContinueUnit)
	if continueUnit <= 0 {
		continueUnit = 1
	}

	continueUnits := (remainingQuantity + continueUnit - 1) / continueUnit // Round up
	return region.FirstPrice + float64(continueUnits)*region.ContinuePrice
}

// calculateByWeight calculates freight by weight
func (s *FreightService) calculateByWeight(weight float64, region *models.FreightRegion) float64 {
	if weight <= 0 {
		return region.FirstPrice
	}

	if weight <= region.FirstUnit {
		return region.FirstPrice
	}

	// Calculate continue units
	remainingWeight := weight - region.FirstUnit
	continueUnit := region.ContinueUnit
	if continueUnit <= 0 {
		continueUnit = 1
	}

	continueUnits := int((remainingWeight + continueUnit - 0.001) / continueUnit) // Round up
	return region.FirstPrice + float64(continueUnits)*region.ContinuePrice
}

// Express Company Operations

// CreateExpressCompany creates a new express company
func (s *FreightService) CreateExpressCompany(ctx context.Context, tenantID string, req *models.CreateExpressCompanyRequest) (*models.ExpressCompany, error) {
	company := &models.ExpressCompany{
		Name:      req.Name,
		Code:      req.Code,
		Logo:      req.Logo,
		IsEnabled: req.IsEnabled,
		IsDefault: req.IsDefault,
		Sort:      req.Sort,
	}

	if err := s.repo.CreateExpressCompany(ctx, tenantID, company); err != nil {
		return nil, err
	}

	s.log.Info("Express company created", "tenant_id", tenantID, "company_id", company.ID, "name", company.Name)

	return s.repo.GetExpressCompanyByID(ctx, tenantID, company.ID)
}

// GetExpressCompanyByID gets an express company by ID
func (s *FreightService) GetExpressCompanyByID(ctx context.Context, tenantID, id string) (*models.ExpressCompany, error) {
	return s.repo.GetExpressCompanyByID(ctx, tenantID, id)
}

// UpdateExpressCompany updates an express company
func (s *FreightService) UpdateExpressCompany(ctx context.Context, tenantID, id string, req *models.UpdateExpressCompanyRequest) (*models.ExpressCompany, error) {
	company, err := s.repo.UpdateExpressCompany(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Express company updated", "tenant_id", tenantID, "company_id", id)
	return company, nil
}

// DeleteExpressCompany deletes an express company
func (s *FreightService) DeleteExpressCompany(ctx context.Context, tenantID, id string) error {
	company, err := s.repo.GetExpressCompanyByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.DeleteExpressCompany(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Express company deleted", "tenant_id", tenantID, "company_id", id, "name", company.Name)
	return nil
}

// ListExpressCompanies lists express companies with pagination
// Requirements 41.1: View express company list
func (s *FreightService) ListExpressCompanies(ctx context.Context, tenantID string, filter *models.ExpressCompanyFilter) (*models.ExpressCompanyListResponse, error) {
	return s.repo.ListExpressCompanies(ctx, tenantID, filter)
}

// ListEnabledExpressCompanies lists all enabled express companies (for dropdowns)
func (s *FreightService) ListEnabledExpressCompanies(ctx context.Context, tenantID string) ([]*models.ExpressCompany, error) {
	return s.repo.ListEnabledExpressCompanies(ctx, tenantID)
}

// SetExpressCompanyEnabled enables or disables an express company
// Requirements 41.2, 41.3: Enable/disable express company
func (s *FreightService) SetExpressCompanyEnabled(ctx context.Context, tenantID, id string, enabled bool) error {
	if err := s.repo.SetExpressCompanyEnabled(ctx, tenantID, id, enabled); err != nil {
		return err
	}

	action := "enabled"
	if !enabled {
		action = "disabled"
	}
	s.log.Info("Express company "+action, "tenant_id", tenantID, "company_id", id)
	return nil
}

// SetExpressCompanyDefault sets an express company as default
// Requirements 41.4: Set default express company
func (s *FreightService) SetExpressCompanyDefault(ctx context.Context, tenantID, id string) error {
	if err := s.repo.SetExpressCompanyDefault(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Express company set as default", "tenant_id", tenantID, "company_id", id)
	return nil
}

// UserCalculateFreight calculates freight for user based on address and items
// This is the user-facing API that handles address lookup and product freight config
func (s *FreightService) UserCalculateFreight(ctx context.Context, tenantID string, req *models.UserCalculateFreightRequest, province, city string) (*models.UserCalculateFreightResponse, error) {
	response := &models.UserCalculateFreightResponse{
		CanDeliver: true,
		Freight:    0,
		Details:    make([]*models.FreightCalculationDetail, 0),
	}

	if len(req.Items) == 0 {
		return response, nil
	}

	var totalFreight float64
	canDeliver := true
	var noDeliverMsg string

	for _, item := range req.Items {
		// Get product info
		product, err := s.productRepo.GetByID(ctx, tenantID, item.ProductID)
		if err != nil {
			s.log.Warn("Failed to get product for freight calculation", "product_id", item.ProductID, "error", err)
			continue
		}

		detail := &models.FreightCalculationDetail{
			ProductID:   product.ID,
			ProductName: product.Name,
			Freight:     0,
			IsFree:      false,
		}

		// Calculate freight based on product's freight config
		if product.FreightType == "unified" {
			// Unified freight - use product's unified freight amount
			detail.Freight = product.UnifiedFreight * float64(item.Quantity)
			if product.UnifiedFreight == 0 {
				detail.IsFree = true
				detail.FreeReason = "包邮商品"
			}
		} else if product.FreightType == "template" && product.FreightTplID != "" {
			// Template-based freight
			template, err := s.repo.GetTemplateByID(ctx, tenantID, product.FreightTplID)
			if err != nil {
				s.log.Warn("Failed to get freight template", "template_id", product.FreightTplID, "error", err)
				// Fallback to free shipping if template not found
				detail.IsFree = true
				detail.FreeReason = "运费模板未配置"
			} else {
				// Check if region is in no-delivery list
				for _, noDeliveryRegion := range template.NoDelivery {
					if noDeliveryRegion == province || noDeliveryRegion == city {
						canDeliver = false
						noDeliverMsg = fmt.Sprintf("商品 %s 不支持配送到该地区", product.Name)
						break
					}
				}

				if canDeliver {
					// Calculate using template
					calcReq := &models.CalculateFreightRequest{
						TemplateID: product.FreightTplID,
						Province:   province,
						City:       city,
						Quantity:   item.Quantity,
						Weight:     0, // TODO: add weight support if needed
						Amount:     product.Price * float64(item.Quantity),
					}
					calcResult, err := s.CalculateFreight(ctx, tenantID, calcReq)
					if err != nil {
						s.log.Warn("Failed to calculate freight", "error", err)
					} else {
						detail.Freight = calcResult.Freight
						detail.IsFree = calcResult.IsFree
						detail.FreeReason = calcResult.FreeReason
						if !calcResult.CanDeliver {
							canDeliver = false
							noDeliverMsg = calcResult.NoDeliverMsg
						}
					}
				}
			}
		} else {
			// No freight config - default to free shipping
			detail.IsFree = true
			detail.FreeReason = "包邮"
		}

		totalFreight += detail.Freight
		response.Details = append(response.Details, detail)
	}

	response.Freight = totalFreight
	response.CanDeliver = canDeliver
	response.NoDeliverMsg = noDeliverMsg

	return response, nil
}

// GetAddressInfo gets address province and city by address ID
func (s *FreightService) GetAddressInfo(ctx context.Context, userID, addressID string) (province, city string, err error) {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`
		SELECT province, city FROM %s.user_addresses WHERE id = $1 AND user_id = $2
	`, schema)

	err = s.db.Pool().QueryRow(ctx, query, addressID, userID).Scan(&province, &city)
	return
}
