package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// CartItem represents a shopping cart item
type CartItem struct {
	ID        string          `json:"id" db:"id"`
	UserID    string          `json:"user_id" db:"user_id"`
	ProductID string          `json:"product_id" db:"product_id"`
	SkuID     *string         `json:"sku_id" db:"sku_id"`
	Quantity  int             `json:"quantity" db:"quantity"`
	Selected  bool            `json:"selected" db:"selected"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt time.Time       `json:"updated_at" db:"updated_at"`
	// Joined fields
	ProductName  string          `json:"name"`
	ProductImage string          `json:"image"`
	Price        decimal.Decimal `json:"price"`
	Spec         string          `json:"spec"`
	Stock        int             `json:"stock"`
}

type CartSummary struct {
	Items       []*CartItem     `json:"list"`
	TotalAmount decimal.Decimal `json:"totalAmount"`
	TotalCount  int             `json:"totalCount"`
}

type UserCartService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewUserCartService(db *database.PostgresPool, log *logger.Logger) *UserCartService {
	return &UserCartService{db: db, log: log}
}

// List returns all cart items for a user with product details
func (s *UserCartService) List(ctx context.Context, userID string) (*CartSummary, error) {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`
		SELECT c.id, c.user_id, c.product_id, c.sku_id, c.quantity, c.selected, c.created_at, c.updated_at,
			   p.name, COALESCE(p.main_image, '') as image, 
			   COALESCE(s.price, p.price) as price,
			   COALESCE(s.spec_values::text, '默认规格') as spec,
			   COALESCE(s.stock, p.stock) as stock
		FROM %s.cart_items c
		JOIN %s.products p ON c.product_id = p.id
		LEFT JOIN %s.product_skus s ON c.sku_id = s.id
		WHERE c.user_id = $1
		ORDER BY c.created_at DESC
	`, schema, schema, schema)

	rows, err := s.db.Pool().Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*CartItem
	totalAmount := decimal.Zero
	totalCount := 0

	for rows.Next() {
		var item CartItem
		err := rows.Scan(&item.ID, &item.UserID, &item.ProductID, &item.SkuID, &item.Quantity, &item.Selected, &item.CreatedAt, &item.UpdatedAt,
			&item.ProductName, &item.ProductImage, &item.Price, &item.Spec, &item.Stock)
		if err != nil {
			return nil, err
		}
		items = append(items, &item)
		if item.Selected {
			totalAmount = totalAmount.Add(item.Price.Mul(decimal.NewFromInt(int64(item.Quantity))))
			totalCount += item.Quantity
		}
	}

	return &CartSummary{
		Items:       items,
		TotalAmount: totalAmount,
		TotalCount:  totalCount,
	}, nil
}

// Add adds a product to cart
func (s *UserCartService) Add(ctx context.Context, userID string, req *AddToCartRequest) (*CartItem, error) {
	schema := ctx.Value("tenant_schema").(string)
	
	// Check if item already exists
	checkQuery := fmt.Sprintf(`
		SELECT id, quantity FROM %s.cart_items 
		WHERE user_id = $1 AND product_id = $2 AND (sku_id = $3 OR (sku_id IS NULL AND $3 IS NULL))
	`, schema)
	
	var existingID string
	var existingQty int
	err := s.db.Pool().QueryRow(ctx, checkQuery, userID, req.ProductID, req.SkuID).Scan(&existingID, &existingQty)
	
	if err == nil {
		// Update existing item
		updateQuery := fmt.Sprintf(`
			UPDATE %s.cart_items SET quantity = $1, updated_at = $2 WHERE id = $3
		`, schema)
		newQty := existingQty + req.Quantity
		_, err = s.db.Pool().Exec(ctx, updateQuery, newQty, time.Now(), existingID)
		if err != nil {
			return nil, err
		}
		return &CartItem{ID: existingID, Quantity: newQty}, nil
	}

	// Create new item
	id := uuid.New().String()
	now := time.Now()
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.cart_items (id, user_id, product_id, sku_id, quantity, selected, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, true, $6, $7)
	`, schema)

	_, err = s.db.Pool().Exec(ctx, insertQuery, id, userID, req.ProductID, req.SkuID, req.Quantity, now, now)
	if err != nil {
		return nil, err
	}

	return &CartItem{
		ID:        id,
		UserID:    userID,
		ProductID: req.ProductID,
		SkuID:     req.SkuID,
		Quantity:  req.Quantity,
		Selected:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Update updates a cart item
func (s *UserCartService) Update(ctx context.Context, userID, itemID string, req *UpdateCartRequest) error {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`
		UPDATE %s.cart_items SET quantity = $1, selected = $2, updated_at = $3
		WHERE id = $4 AND user_id = $5
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, req.Quantity, req.Selected, time.Now(), itemID, userID)
	return err
}

// Delete removes a cart item
func (s *UserCartService) Delete(ctx context.Context, userID, itemID string) error {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`DELETE FROM %s.cart_items WHERE id = $1 AND user_id = $2`, schema)
	_, err := s.db.Pool().Exec(ctx, query, itemID, userID)
	return err
}

// SelectAll selects or deselects all cart items
func (s *UserCartService) SelectAll(ctx context.Context, userID string, selected bool) error {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`UPDATE %s.cart_items SET selected = $1, updated_at = $2 WHERE user_id = $3`, schema)
	_, err := s.db.Pool().Exec(ctx, query, selected, time.Now(), userID)
	return err
}

// Clear removes all cart items for a user
func (s *UserCartService) Clear(ctx context.Context, userID string) error {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`DELETE FROM %s.cart_items WHERE user_id = $1`, schema)
	_, err := s.db.Pool().Exec(ctx, query, userID)
	return err
}

// Count returns the total number of items in the cart
func (s *UserCartService) Count(ctx context.Context, userID string) (int, error) {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`SELECT COALESCE(SUM(quantity), 0) FROM %s.cart_items WHERE user_id = $1`, schema)
	var count int
	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// Request types
type AddToCartRequest struct {
	ProductID string  `json:"product_id"`
	SkuID     *string `json:"sku_id"`
	Quantity  int     `json:"quantity"`
}

type UpdateCartRequest struct {
	Quantity int  `json:"quantity"`
	Selected bool `json:"selected"`
}
