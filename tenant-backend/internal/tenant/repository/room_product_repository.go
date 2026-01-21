package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrRoomProductNotFound      = errors.New("room product not found")
	ErrRoomProductAlreadyExists = errors.New("product already exists in this room")
)

// RoomProductRepository handles room product database operations
// Requirements 14.1, 14.2, 14.3: Room product association management
type RoomProductRepository struct {
	db *database.PostgresPool
}

// NewRoomProductRepository creates a new RoomProductRepository
func NewRoomProductRepository(db *database.PostgresPool) *RoomProductRepository {
	return &RoomProductRepository{db: db}
}

// Create adds a product to a live room
// Requirements 14.1: Add product to live room with display order
func (r *RoomProductRepository) Create(ctx context.Context, tenantID string, rp *models.RoomProduct) error {
	if rp.ID == "" {
		rp.ID = uuid.New().String()
	}
	rp.CreatedAt = time.Now()
	if rp.Sort == 0 {
		// Get max sort value and add 1
		maxSort, _ := r.getMaxSort(ctx, tenantID, rp.RoomID)
		rp.Sort = maxSort + 1
	}

	schema := database.GetSchemaName(tenantID)

	// Check if product already exists in room
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.room_products WHERE room_id = $1 AND product_id = $2`, schema)
	var count int
	if err := r.db.Pool().QueryRow(ctx, checkQuery, rp.RoomID, rp.ProductID).Scan(&count); err != nil {
		return fmt.Errorf("failed to check existing room product: %w", err)
	}
	if count > 0 {
		return ErrRoomProductAlreadyExists
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.room_products (id, room_id, product_id, sort, is_online, is_explaining, sales_count, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		rp.ID, rp.RoomID, rp.ProductID, rp.Sort, rp.IsOnline, rp.IsExplaining, rp.SalesCount, rp.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create room product: %w", err)
	}
	return nil
}

// getMaxSort gets the maximum sort value for a room
func (r *RoomProductRepository) getMaxSort(ctx context.Context, tenantID, roomID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT COALESCE(MAX(sort), 0) FROM %s.room_products WHERE room_id = $1`, schema)
	var maxSort int
	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(&maxSort)
	return maxSort, err
}


// GetByID gets a room product by ID
func (r *RoomProductRepository) GetByID(ctx context.Context, tenantID, id string) (*models.RoomProduct, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT rp.id, rp.room_id, rp.product_id, rp.sort, rp.is_online, rp.is_explaining, rp.sales_count, rp.created_at,
			   p.name, p.main_image, p.price
		FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		WHERE rp.id = $1
	`, schema, schema)

	rp := &models.RoomProduct{}
	var productName, productImage sql.NullString
	var productPrice sql.NullFloat64

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&rp.ID, &rp.RoomID, &rp.ProductID, &rp.Sort, &rp.IsOnline, &rp.IsExplaining, &rp.SalesCount, &rp.CreatedAt,
		&productName, &productImage, &productPrice,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomProductNotFound
		}
		return nil, fmt.Errorf("failed to get room product: %w", err)
	}

	if productName.Valid {
		rp.ProductName = productName.String
	}
	if productImage.Valid {
		rp.ProductImage = productImage.String
	}
	if productPrice.Valid {
		rp.ProductPrice = productPrice.Float64
	}

	return rp, nil
}

// GetByRoomAndProduct gets a room product by room ID and product ID
func (r *RoomProductRepository) GetByRoomAndProduct(ctx context.Context, tenantID, roomID, productID string) (*models.RoomProduct, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT rp.id, rp.room_id, rp.product_id, rp.sort, rp.is_online, rp.is_explaining, COALESCE(rp.in_cart, false), rp.sales_count, rp.created_at,
			   p.name, p.main_image, p.price, p.original_price, COALESCE(p.stock, 0)
		FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		WHERE rp.room_id = $1 AND rp.product_id = $2
	`, schema, schema)

	rp := &models.RoomProduct{}
	var productName, productImage sql.NullString
	var productPrice, originalPrice sql.NullFloat64
	var stock int

	err := r.db.Pool().QueryRow(ctx, query, roomID, productID).Scan(
		&rp.ID, &rp.RoomID, &rp.ProductID, &rp.Sort, &rp.IsOnline, &rp.IsExplaining, &rp.InCart, &rp.SalesCount, &rp.CreatedAt,
		&productName, &productImage, &productPrice, &originalPrice, &stock,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomProductNotFound
		}
		return nil, fmt.Errorf("failed to get room product: %w", err)
	}

	if productName.Valid {
		rp.ProductName = productName.String
	}
	if productImage.Valid {
		rp.ProductImage = productImage.String
	}
	if productPrice.Valid {
		rp.ProductPrice = productPrice.Float64
		rp.Price = productPrice.Float64
		rp.LivePrice = productPrice.Float64 // 直播价默认等于商品价格
	}
	rp.Stock = stock
	rp.IsSoldOut = stock <= 0

	return rp, nil
}

// Delete removes a product from a live room
// Requirements 14.2: Remove product from live room
func (r *RoomProductRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.room_products WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete room product: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomProductNotFound
	}
	return nil
}

// DeleteByRoomAndProduct removes a product from a room by room ID and product ID
func (r *RoomProductRepository) DeleteByRoomAndProduct(ctx context.Context, tenantID, roomID, productID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.room_products WHERE room_id = $1 AND product_id = $2`, schema)

	result, err := r.db.Pool().Exec(ctx, query, roomID, productID)
	if err != nil {
		return fmt.Errorf("failed to delete room product: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomProductNotFound
	}
	return nil
}

// ListByRoom lists all products in a live room
// Requirements 14.9: Support filtering by product name
func (r *RoomProductRepository) ListByRoom(ctx context.Context, tenantID, roomID string, filter *models.RoomProductFilter) (*models.RoomProductListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"rp.room_id = $1"}
	args := []interface{}{roomID}
	argIndex := 2

	if filter.ProductName != "" {
		conditions = append(conditions, fmt.Sprintf("p.name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.ProductName+"%")
		argIndex++
	}
	if filter.IsOnline != nil {
		conditions = append(conditions, fmt.Sprintf("rp.is_online = $%d", argIndex))
		args = append(args, *filter.IsOnline)
		argIndex++
	}
	if filter.InCart != nil {
		conditions = append(conditions, fmt.Sprintf("COALESCE(rp.in_cart, false) = $%d", argIndex))
		args = append(args, *filter.InCart)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		%s
	`, schema, schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count room products: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT rp.id, rp.room_id, rp.product_id, rp.sort, rp.is_online, rp.is_explaining, COALESCE(rp.in_cart, false), rp.sales_count, rp.created_at,
			   p.name, p.main_image, p.price
		FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		%s
		ORDER BY rp.sort ASC, rp.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list room products: %w", err)
	}
	defer rows.Close()

	products := []*models.RoomProduct{}
	for rows.Next() {
		rp := &models.RoomProduct{}
		var productName, productImage sql.NullString
		var productPrice sql.NullFloat64

		err := rows.Scan(
			&rp.ID, &rp.RoomID, &rp.ProductID, &rp.Sort, &rp.IsOnline, &rp.IsExplaining, &rp.InCart, &rp.SalesCount, &rp.CreatedAt,
			&productName, &productImage, &productPrice,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan room product: %w", err)
		}

		if productName.Valid {
			rp.ProductName = productName.String
		}
		if productImage.Valid {
			rp.ProductImage = productImage.String
		}
		if productPrice.Valid {
			rp.ProductPrice = productPrice.Float64
		}

		products = append(products, rp)
	}

	return &models.RoomProductListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    products,
	}, nil
}

// UpdateSort updates the sort order of a room product
// Requirements 14.3: Adjust product display order
func (r *RoomProductRepository) UpdateSort(ctx context.Context, tenantID, id string, sort int) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.room_products SET sort = $1 WHERE id = $2`, schema)

	result, err := r.db.Pool().Exec(ctx, query, sort, id)
	if err != nil {
		return fmt.Errorf("failed to update room product sort: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomProductNotFound
	}
	return nil
}

// BatchUpdateSort updates sort order for multiple room products
// Requirements 14.3: Batch update product display order
func (r *RoomProductRepository) BatchUpdateSort(ctx context.Context, tenantID string, sortUpdates []models.RoomProductSortUpdate) error {
	schema := database.GetSchemaName(tenantID)

	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := fmt.Sprintf(`UPDATE %s.room_products SET sort = $1 WHERE id = $2`, schema)
	for _, update := range sortUpdates {
		_, err := tx.Exec(ctx, query, update.Sort, update.ID)
		if err != nil {
			return fmt.Errorf("failed to update sort for product %s: %w", update.ID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}


// UpdateOnlineStatus updates the online status of a room product
// Requirements 14.6, 14.7, 14.8: Set product sold out, hide, show
func (r *RoomProductRepository) UpdateOnlineStatus(ctx context.Context, tenantID, id string, isOnline bool) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.room_products SET is_online = $1 WHERE id = $2`, schema)

	result, err := r.db.Pool().Exec(ctx, query, isOnline, id)
	if err != nil {
		return fmt.Errorf("failed to update room product online status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomProductNotFound
	}
	return nil
}

// UpdateExplainingStatus updates the explaining status of a room product
// Requirements 14.4, 14.5: Recommend product on screen, cancel recommendation
func (r *RoomProductRepository) UpdateExplainingStatus(ctx context.Context, tenantID, roomID, id string, isExplaining bool) error {
	schema := database.GetSchemaName(tenantID)

	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// If setting to explaining, clear other explaining products in the same room
	if isExplaining {
		clearQuery := fmt.Sprintf(`UPDATE %s.room_products SET is_explaining = FALSE WHERE room_id = $1 AND is_explaining = TRUE`, schema)
		_, err := tx.Exec(ctx, clearQuery, roomID)
		if err != nil {
			return fmt.Errorf("failed to clear explaining status: %w", err)
		}
	}

	// Update the target product
	updateQuery := fmt.Sprintf(`UPDATE %s.room_products SET is_explaining = $1 WHERE id = $2`, schema)
	result, err := tx.Exec(ctx, updateQuery, isExplaining, id)
	if err != nil {
		return fmt.Errorf("failed to update explaining status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomProductNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

// IncrementSalesCount increments the sales count for a room product
func (r *RoomProductRepository) IncrementSalesCount(ctx context.Context, tenantID, roomID, productID string, count int) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.room_products SET sales_count = sales_count + $1 WHERE room_id = $2 AND product_id = $3`, schema)

	_, err := r.db.Pool().Exec(ctx, query, count, roomID, productID)
	if err != nil {
		return fmt.Errorf("failed to increment sales count: %w", err)
	}
	return nil
}

// GetExplainingProduct gets the currently explaining product in a room
func (r *RoomProductRepository) GetExplainingProduct(ctx context.Context, tenantID, roomID string) (*models.RoomProduct, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT rp.id, rp.room_id, rp.product_id, rp.sort, rp.is_online, rp.is_explaining, rp.sales_count, rp.created_at,
			   p.name, p.main_image, p.price
		FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		WHERE rp.room_id = $1 AND rp.is_explaining = TRUE
		LIMIT 1
	`, schema, schema)

	rp := &models.RoomProduct{}
	var productName, productImage sql.NullString
	var productPrice sql.NullFloat64

	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(
		&rp.ID, &rp.RoomID, &rp.ProductID, &rp.Sort, &rp.IsOnline, &rp.IsExplaining, &rp.SalesCount, &rp.CreatedAt,
		&productName, &productImage, &productPrice,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // No explaining product
		}
		return nil, fmt.Errorf("failed to get explaining product: %w", err)
	}

	if productName.Valid {
		rp.ProductName = productName.String
	}
	if productImage.Valid {
		rp.ProductImage = productImage.String
	}
	if productPrice.Valid {
		rp.ProductPrice = productPrice.Float64
	}

	return rp, nil
}

// CountByRoom counts the number of products in a room
func (r *RoomProductRepository) CountByRoom(ctx context.Context, tenantID, roomID string) (int64, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s.room_products WHERE room_id = $1`, schema)
	var count int64
	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(&count)
	return count, err
}

// DeleteAllByRoom removes all products from a room
func (r *RoomProductRepository) DeleteAllByRoom(ctx context.Context, tenantID, roomID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.room_products WHERE room_id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, roomID)
	if err != nil {
		return fmt.Errorf("failed to delete all room products: %w", err)
	}
	return nil
}

// UpdateInCartStatus updates the in_cart status of a room product
func (r *RoomProductRepository) UpdateInCartStatus(ctx context.Context, tenantID, id string, inCart bool) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.room_products SET in_cart = $1 WHERE id = $2`, schema)

	result, err := r.db.Pool().Exec(ctx, query, inCart, id)
	if err != nil {
		return fmt.Errorf("failed to update room product in_cart status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomProductNotFound
	}
	return nil
}
