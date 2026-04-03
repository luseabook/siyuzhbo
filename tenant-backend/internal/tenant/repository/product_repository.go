package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrProductNotFound      = errors.New("product not found")
	ErrProductAlreadyExists = errors.New("product with this name already exists")
	ErrSKUNotFound          = errors.New("SKU not found")
	ErrInsufficientStock    = errors.New("insufficient stock")
)

// ProductRepository handles product database operations
type ProductRepository struct {
	db *database.PostgresPool
}

// NewProductRepository creates a new ProductRepository
func NewProductRepository(db *database.PostgresPool) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create creates a new product
// Requirements 9.1: Create product with name, price, stock, images, description, category
func (r *ProductRepository) Create(ctx context.Context, tenantID string, product *models.Product) error {
	if product.ID == "" {
		product.ID = uuid.New().String()
	}
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()
	if product.Status == "" {
		product.Status = models.ProductStatusDraft
	}
	if product.MinBuy < 1 {
		product.MinBuy = 1
	}

	schema := database.GetSchemaName(tenantID)

	// Convert slices to JSON
	imagesJSON, _ := json.Marshal(product.Images)
	virtualFieldsJSON, _ := json.Marshal(product.VirtualFields)
	labelsJSON, _ := json.Marshal(product.Labels)

	query := fmt.Sprintf(`
		INSERT INTO %s.products (
			id, name, description, main_image, images, video,
			price, original_price, stock, sales, virtual_sales,
			status, category_id, brand_id, is_virtual, virtual_fields,
			limit_buy, min_buy, sort, is_hot, is_new, is_best, is_recommend,
			show_stock, freight_type, unified_freight, freight_tpl_id, labels, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22, $23,
			$24, $25, $26, $27, $28, $29, $30
		)
	`, schema)

	// Default freight type to "template" if not set
	freightType := product.FreightType
	if freightType == "" {
		freightType = "template"
	}

	_, err := r.db.Pool().Exec(ctx, query,
		product.ID, product.Name, product.Description, product.MainImage, imagesJSON, product.Video,
		product.Price, product.OriginalPrice, product.Stock, product.Sales, product.VirtualSales,
		product.Status, nullString(product.CategoryID), nullString(product.BrandID), product.IsVirtual, virtualFieldsJSON,
		product.LimitBuy, product.MinBuy, product.Sort, product.IsHot, product.IsNew, product.IsBest, product.IsRecommend,
		product.ShowStock, freightType, product.UnifiedFreight, nullString(product.FreightTplID), labelsJSON, product.CreatedAt, product.UpdatedAt,
	)
	if err != nil {
		if isProductUniqueViolation(err) {
			return ErrProductAlreadyExists
		}
		return fmt.Errorf("failed to create product: %w", err)
	}
	return nil
}

// nullString returns sql.NullString for empty strings
func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

// isProductUniqueViolation checks if the error is a unique constraint violation
func isProductUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a product by ID
func (r *ProductRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Product, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT p.id, p.name, p.description, p.main_image, p.images, p.video,
			   p.price, p.original_price, p.stock, p.sales, p.virtual_sales,
			   p.status, p.category_id, p.brand_id, p.is_virtual, p.virtual_fields,
			   p.limit_buy, p.min_buy, p.sort, p.is_hot, p.is_new, p.is_best, p.is_recommend,
			   p.show_stock, p.freight_type, p.unified_freight, p.freight_tpl_id, p.labels, p.created_at, p.updated_at,
			   c.name as category_name
		FROM %s.products p
		LEFT JOIN %s.categories c ON p.category_id = c.id
		WHERE p.id = $1 AND p.status != 'deleted'
	`, schema, schema)

	product := &models.Product{}
	var (
		mainImage, video, categoryID, brandID, freightTplID, freightType sql.NullString
		originalPrice, unifiedFreight                                     sql.NullFloat64
		imagesJSON, virtualFieldsJSON, labelsJSON                         []byte
		categoryName                                                      sql.NullString
	)

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&product.ID, &product.Name, &product.Description, &mainImage, &imagesJSON, &video,
		&product.Price, &originalPrice, &product.Stock, &product.Sales, &product.VirtualSales,
		&product.Status, &categoryID, &brandID, &product.IsVirtual, &virtualFieldsJSON,
		&product.LimitBuy, &product.MinBuy, &product.Sort, &product.IsHot, &product.IsNew, &product.IsBest, &product.IsRecommend,
		&product.ShowStock, &freightType, &unifiedFreight, &freightTplID, &labelsJSON, &product.CreatedAt, &product.UpdatedAt,
		&categoryName,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Set nullable fields
	if mainImage.Valid {
		product.MainImage = mainImage.String
	}
	if video.Valid {
		product.Video = video.String
	}
	if categoryID.Valid {
		product.CategoryID = categoryID.String
	}
	if brandID.Valid {
		product.BrandID = brandID.String
	}
	if freightType.Valid {
		product.FreightType = freightType.String
	} else {
		product.FreightType = "template"
	}
	if unifiedFreight.Valid {
		product.UnifiedFreight = unifiedFreight.Float64
	}
	if freightTplID.Valid {
		product.FreightTplID = freightTplID.String
	}
	if originalPrice.Valid {
		product.OriginalPrice = originalPrice.Float64
	}
	if categoryName.Valid {
		product.CategoryName = categoryName.String
	}

	// Parse JSON fields
	if len(imagesJSON) > 0 {
		json.Unmarshal(imagesJSON, &product.Images)
	}
	if len(virtualFieldsJSON) > 0 {
		json.Unmarshal(virtualFieldsJSON, &product.VirtualFields)
	}
	if len(labelsJSON) > 0 {
		json.Unmarshal(labelsJSON, &product.Labels)
	}

	// Load SKUs
	skus, err := r.GetSKUsByProductID(ctx, tenantID, id)
	if err == nil {
		product.SKUs = skus
	}

	return product, nil
}


// Update updates a product
// Requirements 9.2: Update product information and record modification log
func (r *ProductRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateProductRequest) (*models.Product, error) {
	schema := database.GetSchemaName(tenantID)

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *req.Name)
		argIndex++
	}
	if req.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *req.Description)
		argIndex++
	}
	if req.MainImage != nil {
		updates = append(updates, fmt.Sprintf("main_image = $%d", argIndex))
		args = append(args, *req.MainImage)
		argIndex++
	}
	if req.Images != nil {
		imagesJSON, _ := json.Marshal(req.Images)
		updates = append(updates, fmt.Sprintf("images = $%d", argIndex))
		args = append(args, imagesJSON)
		argIndex++
	}
	if req.Video != nil {
		updates = append(updates, fmt.Sprintf("video = $%d", argIndex))
		args = append(args, *req.Video)
		argIndex++
	}
	if req.Price != nil {
		updates = append(updates, fmt.Sprintf("price = $%d", argIndex))
		args = append(args, *req.Price)
		argIndex++
	}
	if req.OriginalPrice != nil {
		updates = append(updates, fmt.Sprintf("original_price = $%d", argIndex))
		args = append(args, *req.OriginalPrice)
		argIndex++
	}
	if req.Stock != nil {
		updates = append(updates, fmt.Sprintf("stock = $%d", argIndex))
		args = append(args, *req.Stock)
		argIndex++
	}
	if req.CategoryID != nil {
		updates = append(updates, fmt.Sprintf("category_id = $%d", argIndex))
		args = append(args, nullString(*req.CategoryID))
		argIndex++
	}
	if req.BrandID != nil {
		updates = append(updates, fmt.Sprintf("brand_id = $%d", argIndex))
		args = append(args, nullString(*req.BrandID))
		argIndex++
	}
	if req.IsVirtual != nil {
		updates = append(updates, fmt.Sprintf("is_virtual = $%d", argIndex))
		args = append(args, *req.IsVirtual)
		argIndex++
	}
	if req.VirtualFields != nil {
		virtualFieldsJSON, _ := json.Marshal(req.VirtualFields)
		updates = append(updates, fmt.Sprintf("virtual_fields = $%d", argIndex))
		args = append(args, virtualFieldsJSON)
		argIndex++
	}
	if req.LimitBuy != nil {
		updates = append(updates, fmt.Sprintf("limit_buy = $%d", argIndex))
		args = append(args, *req.LimitBuy)
		argIndex++
	}
	if req.MinBuy != nil {
		updates = append(updates, fmt.Sprintf("min_buy = $%d", argIndex))
		args = append(args, *req.MinBuy)
		argIndex++
	}
	if req.Sort != nil {
		updates = append(updates, fmt.Sprintf("sort = $%d", argIndex))
		args = append(args, *req.Sort)
		argIndex++
	}
	if req.IsHot != nil {
		updates = append(updates, fmt.Sprintf("is_hot = $%d", argIndex))
		args = append(args, *req.IsHot)
		argIndex++
	}
	if req.IsNew != nil {
		updates = append(updates, fmt.Sprintf("is_new = $%d", argIndex))
		args = append(args, *req.IsNew)
		argIndex++
	}
	if req.IsBest != nil {
		updates = append(updates, fmt.Sprintf("is_best = $%d", argIndex))
		args = append(args, *req.IsBest)
		argIndex++
	}
	if req.IsRecommend != nil {
		updates = append(updates, fmt.Sprintf("is_recommend = $%d", argIndex))
		args = append(args, *req.IsRecommend)
		argIndex++
	}
	if req.ShowStock != nil {
		updates = append(updates, fmt.Sprintf("show_stock = $%d", argIndex))
		args = append(args, *req.ShowStock)
		argIndex++
	}
	if req.FreightType != nil {
		updates = append(updates, fmt.Sprintf("freight_type = $%d", argIndex))
		args = append(args, *req.FreightType)
		argIndex++
	}
	if req.UnifiedFreight != nil {
		updates = append(updates, fmt.Sprintf("unified_freight = $%d", argIndex))
		args = append(args, *req.UnifiedFreight)
		argIndex++
	}
	if req.FreightTplID != nil {
		updates = append(updates, fmt.Sprintf("freight_tpl_id = $%d", argIndex))
		args = append(args, nullString(*req.FreightTplID))
		argIndex++
	}
	if req.Labels != nil {
		labelsJSON, _ := json.Marshal(req.Labels)
		updates = append(updates, fmt.Sprintf("labels = $%d", argIndex))
		args = append(args, labelsJSON)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.products SET %s WHERE id = $%d AND status != 'deleted'", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrProductNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete soft deletes a product
// Requirements 9.3: Soft delete product, preserve data for associated orders
func (r *ProductRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.products SET status = 'deleted', updated_at = $1 WHERE id = $2 AND status != 'deleted'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// UpdateStatus updates product status
// Requirements 9.4, 9.5: Online/offline product
func (r *ProductRepository) UpdateStatus(ctx context.Context, tenantID, id string, status models.ProductStatus) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.products SET status = $1, updated_at = $2 WHERE id = $3 AND status != 'deleted'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update product status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// BatchUpdateStatus batch updates product status
// Requirements 9.14, 9.15, 9.16: Batch online/offline/delete
func (r *ProductRepository) BatchUpdateStatus(ctx context.Context, tenantID string, ids []string, status models.ProductStatus) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	schema := database.GetSchemaName(tenantID)

	// Build placeholders for IN clause
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids)+2)
	args[0] = status
	args[1] = time.Now()
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+3)
		args[i+2] = id
	}

	query := fmt.Sprintf(`UPDATE %s.products SET status = $1, updated_at = $2 WHERE id IN (%s) AND status != 'deleted'`,
		schema, strings.Join(placeholders, ", "))

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to batch update product status: %w", err)
	}
	return result.RowsAffected(), nil
}


// List lists products with pagination and filtering
func (r *ProductRepository) List(ctx context.Context, tenantID string, filter *models.ProductFilter) (*models.ProductListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"p.status != 'deleted'"}
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("p.name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}
	if filter.CategoryID != "" {
		conditions = append(conditions, fmt.Sprintf("p.category_id = $%d", argIndex))
		args = append(args, filter.CategoryID)
		argIndex++
	}
	if filter.BrandID != "" {
		conditions = append(conditions, fmt.Sprintf("p.brand_id = $%d", argIndex))
		args = append(args, filter.BrandID)
		argIndex++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("p.status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.IsVirtual != nil {
		conditions = append(conditions, fmt.Sprintf("p.is_virtual = $%d", argIndex))
		args = append(args, *filter.IsVirtual)
		argIndex++
	}
	if filter.IsHot != nil {
		conditions = append(conditions, fmt.Sprintf("p.is_hot = $%d", argIndex))
		args = append(args, *filter.IsHot)
		argIndex++
	}
	if filter.IsNew != nil {
		conditions = append(conditions, fmt.Sprintf("p.is_new = $%d", argIndex))
		args = append(args, *filter.IsNew)
		argIndex++
	}
	if filter.IsBest != nil {
		conditions = append(conditions, fmt.Sprintf("p.is_best = $%d", argIndex))
		args = append(args, *filter.IsBest)
		argIndex++
	}
	if filter.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("p.price >= $%d", argIndex))
		args = append(args, *filter.MinPrice)
		argIndex++
	}
	if filter.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("p.price <= $%d", argIndex))
		args = append(args, *filter.MaxPrice)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.products p %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count products: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT p.id, p.name, p.description, p.main_image, p.images, p.video,
			   p.price, p.original_price, p.stock, p.sales, p.virtual_sales,
			   p.status, p.category_id, p.brand_id, p.is_virtual, p.virtual_fields,
			   p.limit_buy, p.min_buy, p.sort, p.is_hot, p.is_new, p.is_best, p.is_recommend,
			   p.show_stock, p.freight_type, p.unified_freight, p.freight_tpl_id, p.labels, p.created_at, p.updated_at,
			   c.name as category_name
		FROM %s.products p
		LEFT JOIN %s.categories c ON p.category_id = c.id
		%s
		ORDER BY p.sort ASC, p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	products := []*models.Product{}
	for rows.Next() {
		product := &models.Product{}
		var (
			mainImage, video, categoryID, brandID, freightTplID, freightType sql.NullString
			originalPrice, unifiedFreight                                     sql.NullFloat64
			imagesJSON, virtualFieldsJSON, labelsJSON                         []byte
			categoryName                                                      sql.NullString
		)

		err := rows.Scan(
			&product.ID, &product.Name, &product.Description, &mainImage, &imagesJSON, &video,
			&product.Price, &originalPrice, &product.Stock, &product.Sales, &product.VirtualSales,
			&product.Status, &categoryID, &brandID, &product.IsVirtual, &virtualFieldsJSON,
			&product.LimitBuy, &product.MinBuy, &product.Sort, &product.IsHot, &product.IsNew, &product.IsBest, &product.IsRecommend,
			&product.ShowStock, &freightType, &unifiedFreight, &freightTplID, &labelsJSON, &product.CreatedAt, &product.UpdatedAt,
			&categoryName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		// Set nullable fields
		if mainImage.Valid {
			product.MainImage = mainImage.String
		}
		if video.Valid {
			product.Video = video.String
		}
		if categoryID.Valid {
			product.CategoryID = categoryID.String
		}
		if brandID.Valid {
			product.BrandID = brandID.String
		}
		if freightType.Valid {
			product.FreightType = freightType.String
		} else {
			product.FreightType = "template"
		}
		if unifiedFreight.Valid {
			product.UnifiedFreight = unifiedFreight.Float64
		}
		if freightTplID.Valid {
			product.FreightTplID = freightTplID.String
		}
		if originalPrice.Valid {
			product.OriginalPrice = originalPrice.Float64
		}
		if categoryName.Valid {
			product.CategoryName = categoryName.String
		}

		// Parse JSON fields
		if len(imagesJSON) > 0 {
			json.Unmarshal(imagesJSON, &product.Images)
		}
		if len(virtualFieldsJSON) > 0 {
			json.Unmarshal(virtualFieldsJSON, &product.VirtualFields)
		}
		if len(labelsJSON) > 0 {
			json.Unmarshal(labelsJSON, &product.Labels)
		}

		products = append(products, product)
	}

	return &models.ProductListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    products,
	}, nil
}

// SKU Operations

// CreateSKU creates a new product SKU
func (r *ProductRepository) CreateSKU(ctx context.Context, tenantID string, sku *models.ProductSKU) error {
	if sku.ID == "" {
		sku.ID = uuid.New().String()
	}
	sku.CreatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	specValuesJSON, _ := json.Marshal(sku.SpecValues)

	query := fmt.Sprintf(`
		INSERT INTO %s.product_skus (id, product_id, sku_code, spec_values, price, stock, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		sku.ID, sku.ProductID, sku.SKUCode, specValuesJSON, sku.Price, sku.Stock, sku.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create SKU: %w", err)
	}
	return nil
}

// GetSKUsByProductID gets all SKUs for a product
func (r *ProductRepository) GetSKUsByProductID(ctx context.Context, tenantID, productID string) ([]*models.ProductSKU, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, product_id, sku_code, spec_values, price, stock, created_at
		FROM %s.product_skus WHERE product_id = $1
		ORDER BY created_at ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to get SKUs: %w", err)
	}
	defer rows.Close()

	skus := []*models.ProductSKU{}
	for rows.Next() {
		sku := &models.ProductSKU{}
		var skuCode sql.NullString
		var specValuesJSON []byte

		err := rows.Scan(&sku.ID, &sku.ProductID, &skuCode, &specValuesJSON, &sku.Price, &sku.Stock, &sku.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan SKU: %w", err)
		}

		if skuCode.Valid {
			sku.SKUCode = skuCode.String
		}
		if len(specValuesJSON) > 0 {
			json.Unmarshal(specValuesJSON, &sku.SpecValues)
		}

		skus = append(skus, sku)
	}

	return skus, nil
}

// GetSKUByID gets a SKU by ID
func (r *ProductRepository) GetSKUByID(ctx context.Context, tenantID, skuID string) (*models.ProductSKU, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, product_id, sku_code, spec_values, price, stock, created_at
		FROM %s.product_skus WHERE id = $1
	`, schema)

	sku := &models.ProductSKU{}
	var skuCode sql.NullString
	var specValuesJSON []byte

	err := r.db.Pool().QueryRow(ctx, query, skuID).Scan(
		&sku.ID, &sku.ProductID, &skuCode, &specValuesJSON, &sku.Price, &sku.Stock, &sku.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSKUNotFound
		}
		return nil, fmt.Errorf("failed to get SKU: %w", err)
	}

	if skuCode.Valid {
		sku.SKUCode = skuCode.String
	}
	if len(specValuesJSON) > 0 {
		json.Unmarshal(specValuesJSON, &sku.SpecValues)
	}

	return sku, nil
}

// UpdateSKU updates a SKU
func (r *ProductRepository) UpdateSKU(ctx context.Context, tenantID string, sku *models.ProductSKU) error {
	schema := database.GetSchemaName(tenantID)
	specValuesJSON, _ := json.Marshal(sku.SpecValues)

	query := fmt.Sprintf(`
		UPDATE %s.product_skus SET sku_code = $1, spec_values = $2, price = $3, stock = $4
		WHERE id = $5
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, sku.SKUCode, specValuesJSON, sku.Price, sku.Stock, sku.ID)
	if err != nil {
		return fmt.Errorf("failed to update SKU: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrSKUNotFound
	}
	return nil
}

// DeleteSKUsByProductID deletes all SKUs for a product
func (r *ProductRepository) DeleteSKUsByProductID(ctx context.Context, tenantID, productID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.product_skus WHERE product_id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, productID)
	if err != nil {
		return fmt.Errorf("failed to delete SKUs: %w", err)
	}
	return nil
}

// UpdateSKUStock updates SKU stock
// Requirements 9.6, 9.18: Stock management
func (r *ProductRepository) UpdateSKUStock(ctx context.Context, tenantID, skuID string, delta int) (int, error) {
	schema := database.GetSchemaName(tenantID)

	// Use atomic update with returning
	query := fmt.Sprintf(`
		UPDATE %s.product_skus SET stock = stock + $1
		WHERE id = $2 AND stock + $1 >= 0
		RETURNING stock
	`, schema)

	var newStock int
	err := r.db.Pool().QueryRow(ctx, query, delta, skuID).Scan(&newStock)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrInsufficientStock
		}
		return 0, fmt.Errorf("failed to update SKU stock: %w", err)
	}
	return newStock, nil
}

// UpdateSKUStockWithTx updates SKU stock within a transaction
// Requirements 9.6, 9.18: Stock management
func (r *ProductRepository) UpdateSKUStockWithTx(ctx context.Context, tx pgx.Tx, tenantID, skuID string, delta int) (int, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.product_skus SET stock = stock + $1
		WHERE id = $2 AND stock + $1 >= 0
		RETURNING stock
	`, schema)

	var newStock int
	err := tx.QueryRow(ctx, query, delta, skuID).Scan(&newStock)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrInsufficientStock
		}
		return 0, fmt.Errorf("failed to update SKU stock: %w", err)
	}
	return newStock, nil
}

// SetSKUStock sets SKU stock to a specific value
func (r *ProductRepository) SetSKUStock(ctx context.Context, tenantID, skuID string, stock int) error {
	if stock < 0 {
		return ErrInsufficientStock
	}

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.product_skus SET stock = $1 WHERE id = $2`, schema)

	result, err := r.db.Pool().Exec(ctx, query, stock, skuID)
	if err != nil {
		return fmt.Errorf("failed to set SKU stock: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrSKUNotFound
	}
	return nil
}

// UpdateProductStock updates product stock (for products without SKUs)
func (r *ProductRepository) UpdateProductStock(ctx context.Context, tenantID, productID string, delta int) (int, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.products SET stock = stock + $1, updated_at = $2
		WHERE id = $3 AND stock + $1 >= 0 AND status != 'deleted'
		RETURNING stock
	`, schema)

	var newStock int
	err := r.db.Pool().QueryRow(ctx, query, delta, time.Now(), productID).Scan(&newStock)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrInsufficientStock
		}
		return 0, fmt.Errorf("failed to update product stock: %w", err)
	}
	return newStock, nil
}

// UpdateProductStockWithTx updates product stock within a transaction (for products without SKUs)
func (r *ProductRepository) UpdateProductStockWithTx(ctx context.Context, tx pgx.Tx, tenantID, productID string, delta int) (int, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.products SET stock = stock + $1, updated_at = $2
		WHERE id = $3 AND stock + $1 >= 0 AND status != 'deleted'
		RETURNING stock
	`, schema)

	var newStock int
	err := tx.QueryRow(ctx, query, delta, time.Now(), productID).Scan(&newStock)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrInsufficientStock
		}
		return 0, fmt.Errorf("failed to update product stock: %w", err)
	}
	return newStock, nil
}

// SetProductStock sets product stock to a specific value
func (r *ProductRepository) SetProductStock(ctx context.Context, tenantID, productID string, stock int) error {
	if stock < 0 {
		return ErrInsufficientStock
	}

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.products SET stock = $1, updated_at = $2 WHERE id = $3 AND status != 'deleted'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, stock, time.Now(), productID)
	if err != nil {
		return fmt.Errorf("failed to set product stock: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// BatchSetLabels batch sets labels for products
// Requirements 9.17: Batch set product labels
func (r *ProductRepository) BatchSetLabels(ctx context.Context, tenantID string, productIDs []string, labels []string) (int64, error) {
	if len(productIDs) == 0 {
		return 0, nil
	}

	schema := database.GetSchemaName(tenantID)
	labelsJSON, _ := json.Marshal(labels)

	// Build placeholders for IN clause
	placeholders := make([]string, len(productIDs))
	args := make([]interface{}, len(productIDs)+2)
	args[0] = labelsJSON
	args[1] = time.Now()
	for i, id := range productIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+3)
		args[i+2] = id
	}

	query := fmt.Sprintf(`UPDATE %s.products SET labels = $1, updated_at = $2 WHERE id IN (%s) AND status != 'deleted'`,
		schema, strings.Join(placeholders, ", "))

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to batch set labels: %w", err)
	}
	return result.RowsAffected(), nil
}

// UpdateRecommendFlags updates product recommendation flags
// Requirements 9.20: Set product as hot/best/new/recommend
func (r *ProductRepository) UpdateRecommendFlags(ctx context.Context, tenantID, productID string, req *models.ProductRecommendRequest) error {
	schema := database.GetSchemaName(tenantID)

	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.IsHot != nil {
		updates = append(updates, fmt.Sprintf("is_hot = $%d", argIndex))
		args = append(args, *req.IsHot)
		argIndex++
	}
	if req.IsNew != nil {
		updates = append(updates, fmt.Sprintf("is_new = $%d", argIndex))
		args = append(args, *req.IsNew)
		argIndex++
	}
	if req.IsBest != nil {
		updates = append(updates, fmt.Sprintf("is_best = $%d", argIndex))
		args = append(args, *req.IsBest)
		argIndex++
	}
	if req.IsRecommend != nil {
		updates = append(updates, fmt.Sprintf("is_recommend = $%d", argIndex))
		args = append(args, *req.IsRecommend)
		argIndex++
	}

	if len(updates) == 0 {
		return nil
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, productID)
	query := fmt.Sprintf("UPDATE %s.products SET %s WHERE id = $%d AND status != 'deleted'", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update recommend flags: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// UpdateLimits updates product purchase limits
// Requirements 9.8, 9.22: Set limit buy and min buy
func (r *ProductRepository) UpdateLimits(ctx context.Context, tenantID, productID string, limitBuy, minBuy int) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.products SET limit_buy = $1, min_buy = $2, updated_at = $3 WHERE id = $4 AND status != 'deleted'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, limitBuy, minBuy, time.Now(), productID)
	if err != nil {
		return fmt.Errorf("failed to update limits: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// UpdateVirtualConfig updates virtual product configuration
// Requirements 9.10: Virtual product field configuration
func (r *ProductRepository) UpdateVirtualConfig(ctx context.Context, tenantID, productID string, isVirtual bool, virtualFields []string) error {
	schema := database.GetSchemaName(tenantID)
	virtualFieldsJSON, _ := json.Marshal(virtualFields)

	query := fmt.Sprintf(`UPDATE %s.products SET is_virtual = $1, virtual_fields = $2, updated_at = $3 WHERE id = $4 AND status != 'deleted'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, isVirtual, virtualFieldsJSON, time.Now(), productID)
	if err != nil {
		return fmt.Errorf("failed to update virtual config: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// IncrementSales increments product sales count
func (r *ProductRepository) IncrementSales(ctx context.Context, tenantID, productID string, quantity int) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.products SET sales = sales + $1, updated_at = $2 WHERE id = $3 AND status != 'deleted'`, schema)

	_, err := r.db.Pool().Exec(ctx, query, quantity, time.Now(), productID)
	if err != nil {
		return fmt.Errorf("failed to increment sales: %w", err)
	}
	return nil
}

// CopyProduct copies a product with all its data
// Requirements 1.1, 1.2, 1.3, 1.4, 1.5: Product copy functionality
func (r *ProductRepository) CopyProduct(ctx context.Context, tenantID, productID string) (*models.Product, error) {
	// Get original product
	original, err := r.GetByID(ctx, tenantID, productID)
	if err != nil {
		return nil, err
	}

	// Create new product with copied data
	newProduct := &models.Product{
		ID:             uuid.New().String(),
		Name:           original.Name + "(副本)",
		Description:    original.Description,
		MainImage:      original.MainImage,
		Images:         original.Images,
		Video:          original.Video,
		Price:          original.Price,
		OriginalPrice:  original.OriginalPrice,
		Stock:          original.Stock,
		Sales:          0, // Reset sales to 0
		VirtualSales:   0,
		Status:         models.ProductStatusOffline, // Set to offline
		CategoryID:     original.CategoryID,
		BrandID:        original.BrandID,
		IsVirtual:      original.IsVirtual,
		VirtualFields:  original.VirtualFields,
		LimitBuy:       original.LimitBuy,
		MinBuy:         original.MinBuy,
		Sort:           original.Sort,
		IsHot:          original.IsHot,
		IsNew:          original.IsNew,
		IsBest:         original.IsBest,
		IsRecommend:    original.IsRecommend,
		ShowStock:      original.ShowStock,
		FreightType:    original.FreightType,
		UnifiedFreight: original.UnifiedFreight,
		FreightTplID:   original.FreightTplID,
		Labels:         original.Labels,
	}

	// Create the new product
	err = r.Create(ctx, tenantID, newProduct)
	if err != nil {
		return nil, fmt.Errorf("failed to create copied product: %w", err)
	}

	// Copy SKUs with new IDs and codes
	if len(original.SKUs) > 0 {
		for _, originalSKU := range original.SKUs {
			newSKU := &models.ProductSKU{
				ID:         uuid.New().String(),
				ProductID:  newProduct.ID,
				SKUCode:    fmt.Sprintf("SKU%d", time.Now().UnixNano()), // Generate new SKU code
				SpecValues: originalSKU.SpecValues,
				Price:      originalSKU.Price,
				Stock:      originalSKU.Stock,
			}
			err = r.CreateSKU(ctx, tenantID, newSKU)
			if err != nil {
				// Rollback: delete the created product
				r.Delete(ctx, tenantID, newProduct.ID)
				return nil, fmt.Errorf("failed to copy SKU: %w", err)
			}
		}
	}

	// Get the complete new product with SKUs
	return r.GetByID(ctx, tenantID, newProduct.ID)
}
