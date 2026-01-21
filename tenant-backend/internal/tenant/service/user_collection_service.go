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

// Collection represents a user's product collection
type Collection struct {
	ID            string          `json:"id" db:"id"`
	UserID        string          `json:"user_id" db:"user_id"`
	ProductID     string          `json:"product_id" db:"product_id"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	// Joined fields
	ProductName   string          `json:"name"`
	ProductImage  string          `json:"image"`
	Price         decimal.Decimal `json:"price"`
	OriginalPrice decimal.Decimal `json:"originalPrice"`
}

type UserCollectionService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewUserCollectionService(db *database.PostgresPool, log *logger.Logger) *UserCollectionService {
	return &UserCollectionService{db: db, log: log}
}

// List returns all collections for a user with product details
func (s *UserCollectionService) List(ctx context.Context, userID string, page, pageSize int) ([]*Collection, int, error) {
	schema := ctx.Value("tenant_schema").(string)
	offset := (page - 1) * pageSize

	// Count total
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_collections WHERE user_id = $1`, schema)
	var total int
	err := s.db.Pool().QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get list with product details
	// Use COALESCE with main_image field as primary, then try images jsonb array
	query := fmt.Sprintf(`
		SELECT c.id, c.user_id, c.product_id, c.created_at,
			   p.name, 
			   COALESCE(
			       p.main_image,
			       CASE 
			           WHEN p.images IS NOT NULL AND jsonb_array_length(p.images) > 0 THEN p.images->>0
			           ELSE ''
			       END
			   ) as image, 
			   p.price, p.original_price
		FROM %s.user_collections c
		JOIN %s.products p ON c.product_id = p.id
		WHERE c.user_id = $1 AND p.status = 'on_sale'
		ORDER BY c.created_at DESC
		LIMIT $2 OFFSET $3
	`, schema, schema)

	rows, err := s.db.Pool().Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var collections []*Collection
	for rows.Next() {
		var c Collection
		err := rows.Scan(&c.ID, &c.UserID, &c.ProductID, &c.CreatedAt, &c.ProductName, &c.ProductImage, &c.Price, &c.OriginalPrice)
		if err != nil {
			return nil, 0, err
		}
		collections = append(collections, &c)
	}

	return collections, total, nil
}

// Add adds a product to collection
func (s *UserCollectionService) Add(ctx context.Context, userID, productID string) (*Collection, error) {
	schema := ctx.Value("tenant_schema").(string)

	// Check if already collected
	checkQuery := fmt.Sprintf(`SELECT id FROM %s.user_collections WHERE user_id = $1 AND product_id = $2`, schema)
	var existingID string
	err := s.db.Pool().QueryRow(ctx, checkQuery, userID, productID).Scan(&existingID)
	if err == nil {
		return &Collection{ID: existingID, UserID: userID, ProductID: productID}, nil
	}

	// Create new collection
	id := uuid.New().String()
	now := time.Now()
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.user_collections (id, user_id, product_id, created_at)
		VALUES ($1, $2, $3, $4)
	`, schema)

	_, err = s.db.Pool().Exec(ctx, insertQuery, id, userID, productID, now)
	if err != nil {
		return nil, err
	}

	return &Collection{
		ID:        id,
		UserID:    userID,
		ProductID: productID,
		CreatedAt: now,
	}, nil
}

// Remove removes a product from collection
func (s *UserCollectionService) Remove(ctx context.Context, userID, collectionID string) error {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`DELETE FROM %s.user_collections WHERE id = $1 AND user_id = $2`, schema)
	_, err := s.db.Pool().Exec(ctx, query, collectionID, userID)
	return err
}

// RemoveByProductID removes a product from collection by product ID
func (s *UserCollectionService) RemoveByProductID(ctx context.Context, userID, productID string) error {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`DELETE FROM %s.user_collections WHERE product_id = $1 AND user_id = $2`, schema)
	_, err := s.db.Pool().Exec(ctx, query, productID, userID)
	return err
}

// IsCollected checks if a product is collected by user
func (s *UserCollectionService) IsCollected(ctx context.Context, userID, productID string) (bool, error) {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.user_collections WHERE user_id = $1 AND product_id = $2)`, schema)
	var exists bool
	err := s.db.Pool().QueryRow(ctx, query, userID, productID).Scan(&exists)
	return exists, err
}