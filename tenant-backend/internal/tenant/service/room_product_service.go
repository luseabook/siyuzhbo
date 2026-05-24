package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/jackc/pgx/v5"
)

// RoomProductService handles room product management operations
// Requirements 14.1-14.9: Live room product management
type RoomProductService struct {
	db           *database.PostgresPool
	repo         *repository.RoomProductRepository
	liveRoomRepo *repository.LiveRoomRepository
	productRepo  *repository.ProductRepository
	log          *logger.Logger
}

var ErrRoomProductCartUnsupported = errors.New("external product does not support cart operations")

// NewRoomProductService creates a new RoomProductService
func NewRoomProductService(db *database.PostgresPool, log *logger.Logger) *RoomProductService {
	return &RoomProductService{
		db:           db,
		repo:         repository.NewRoomProductRepository(db),
		liveRoomRepo: repository.NewLiveRoomRepository(db),
		productRepo:  repository.NewProductRepository(db),
		log:          log,
	}
}

// AddProduct adds a product to a live room
// Requirements 14.1: Add product to live room with display order
func (s *RoomProductService) AddProduct(ctx context.Context, tenantID, roomID string, req *models.AddRoomProductRequest) (*models.RoomProduct, error) {
	// Verify room exists
	_, err := s.liveRoomRepo.GetByID(ctx, tenantID, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	if req.ProductType == "" {
		req.ProductType = models.RoomProductTypeInternal
	}

	rp := &models.RoomProduct{
		RoomID:        roomID,
		ProductType:   req.ProductType,
		ProductID:     strings.TrimSpace(req.ProductID),
		ExternalURL:   strings.TrimSpace(req.ExternalURL),
		ExternalTitle: strings.TrimSpace(req.ExternalTitle),
		ExternalImage: strings.TrimSpace(req.ExternalImage),
		ExternalPrice: strings.TrimSpace(req.ExternalPrice),
		Sort:          req.Sort,
		IsOnline:      true,
		IsExplaining:  false,
		SalesCount:    0,
	}

	if req.ProductType == models.RoomProductTypeInternal {
		// Verify product exists and is online
		product, err := s.productRepo.GetByID(ctx, tenantID, req.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}
		if product.Status != models.ProductStatusOnline {
			return nil, fmt.Errorf("product is not online")
		}
	} else if req.ProductType != models.RoomProductTypeExternal {
		return nil, fmt.Errorf("unsupported room product type")
	}

	if err := s.repo.Create(ctx, tenantID, rp); err != nil {
		return nil, err
	}

	s.log.Info("Product added to room", "tenant_id", tenantID, "room_id", roomID, "product_id", req.ProductID, "product_type", req.ProductType)

	return s.repo.GetByID(ctx, tenantID, rp.ID)
}

// BatchAddProducts adds multiple products to a live room
func (s *RoomProductService) BatchAddProducts(ctx context.Context, tenantID, roomID string, req *models.BatchAddRoomProductsRequest) ([]*models.RoomProduct, error) {
	// Verify room exists
	_, err := s.liveRoomRepo.GetByID(ctx, tenantID, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	results := []*models.RoomProduct{}
	for _, productID := range req.ProductIDs {
		// Verify product exists and is online
		product, err := s.productRepo.GetByID(ctx, tenantID, productID)
		if err != nil {
			s.log.Warn("Product not found, skipping", "product_id", productID)
			continue
		}
		if product.Status != models.ProductStatusOnline {
			s.log.Warn("Product not online, skipping", "product_id", productID)
			continue
		}

		rp := &models.RoomProduct{
			RoomID:       roomID,
			ProductID:    productID,
			ProductType:  models.RoomProductTypeInternal,
			IsOnline:     true,
			IsExplaining: false,
			SalesCount:   0,
		}

		if err := s.repo.Create(ctx, tenantID, rp); err != nil {
			if err == repository.ErrRoomProductAlreadyExists {
				s.log.Warn("Product already in room, skipping", "product_id", productID)
				continue
			}
			s.log.Error("Failed to add product to room", "product_id", productID, "error", err)
			continue
		}

		result, _ := s.repo.GetByID(ctx, tenantID, rp.ID)
		if result != nil {
			results = append(results, result)
		}
	}

	s.log.Info("Batch added products to room", "tenant_id", tenantID, "room_id", roomID, "count", len(results))
	return results, nil
}

// RemoveProduct removes a product from a live room
// Requirements 14.2: Remove product from live room
func (s *RoomProductService) RemoveProduct(ctx context.Context, tenantID, roomID, productID string) error {
	if err := s.repo.DeleteByRoomAndIdentifier(ctx, tenantID, roomID, productID); err != nil {
		return err
	}

	s.log.Info("Product removed from room", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

// ListProducts lists all products in a live room
// Requirements 14.9: Support filtering by product name
func (s *RoomProductService) ListProducts(ctx context.Context, tenantID, roomID string, filter *models.RoomProductFilter) (*models.RoomProductListResponse, error) {
	return s.repo.ListByRoom(ctx, tenantID, roomID, filter)
}

// UpdateSort updates the sort order of products in a room
// Requirements 14.3: Adjust product display order
func (s *RoomProductService) UpdateSort(ctx context.Context, tenantID string, req *models.UpdateRoomProductSortRequest) error {
	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.BatchUpdateSortWithTx(ctx, tx, schema, req.Updates)
	}); err != nil {
		return err
	}

	s.log.Info("Room product sort updated", "tenant_id", tenantID, "count", len(req.Updates))
	return nil
}

// SetExplaining sets a product as the currently explaining product
// Requirements 14.4: Recommend product on screen (highlight at top)
// Requirements 5.9: Product must be in cart before explaining
// Requirements 5.2: Auto-end previous explaining product (single explaining constraint)
func (s *RoomProductService) SetExplaining(ctx context.Context, tenantID, roomID, productID string) error {
	// Get the room product
	rp, err := s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return err
	}

	// Requirements 5.9: Check if product is in cart before allowing explaining
	if rp.ProductType == models.RoomProductTypeInternal && !rp.InCart {
		return fmt.Errorf("商品必须先加入购物袋才能讲解")
	}

	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.UpdateExplainingStatusWithTx(ctx, tx, schema, roomID, rp.ID, true)
	}); err != nil {
		return err
	}

	s.log.Info("Product set as explaining", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

// CancelExplaining cancels the explaining status of a product
// Requirements 14.5: Cancel product recommendation
func (s *RoomProductService) CancelExplaining(ctx context.Context, tenantID, roomID, productID string) error {
	// Get the room product
	rp, err := s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return err
	}

	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.UpdateExplainingStatusWithTx(ctx, tx, schema, roomID, rp.ID, false)
	}); err != nil {
		return err
	}

	s.log.Info("Product explaining cancelled", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

// SetSoldOut marks a product as sold out (hidden from users)
// Requirements 14.6: Set product as sold out
func (s *RoomProductService) SetSoldOut(ctx context.Context, tenantID, roomID, productID string) error {
	rp, err := s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return err
	}

	if err := s.repo.UpdateOnlineStatus(ctx, tenantID, rp.ID, false); err != nil {
		return err
	}

	s.log.Info("Product set as sold out", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

// HideProduct hides a product from the live room
// Requirements 14.7: Hide product from live room
func (s *RoomProductService) HideProduct(ctx context.Context, tenantID, roomID, productID string) error {
	rp, err := s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return err
	}

	if err := s.repo.UpdateOnlineStatus(ctx, tenantID, rp.ID, false); err != nil {
		return err
	}

	s.log.Info("Product hidden", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

// ShowProduct shows a product in the live room
// Requirements 14.8: Show product in live room
func (s *RoomProductService) ShowProduct(ctx context.Context, tenantID, roomID, productID string) error {
	rp, err := s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return err
	}

	if err := s.repo.UpdateOnlineStatus(ctx, tenantID, rp.ID, true); err != nil {
		return err
	}

	s.log.Info("Product shown", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

// UpdateStatus updates the status of a room product
// Requirements 14.4-14.8: Product status management
func (s *RoomProductService) UpdateStatus(ctx context.Context, tenantID, roomID, productID string, req *models.UpdateRoomProductStatusRequest) error {
	rp, err := s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return err
	}

	if req.IsOnline != nil {
		if err := s.repo.UpdateOnlineStatus(ctx, tenantID, rp.ID, *req.IsOnline); err != nil {
			return err
		}
	}

	if req.IsExplaining != nil {
		schema := database.GetSchemaName(tenantID)
		if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
			return s.repo.UpdateExplainingStatusWithTx(ctx, tx, schema, roomID, rp.ID, *req.IsExplaining)
		}); err != nil {
			return err
		}
	}

	s.log.Info("Room product status updated", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

// GetExplainingProduct gets the currently explaining product in a room
func (s *RoomProductService) GetExplainingProduct(ctx context.Context, tenantID, roomID string) (*models.RoomProduct, error) {
	return s.repo.GetExplainingProduct(ctx, tenantID, roomID)
}

// IncrementSalesCount increments the sales count for a room product
func (s *RoomProductService) IncrementSalesCount(ctx context.Context, tenantID, roomID, productID string, count int) error {
	return s.repo.IncrementSalesCount(ctx, tenantID, roomID, productID, count)
}

// GetByRoomAndProduct gets a room product by room ID and product ID
func (s *RoomProductService) GetByRoomAndProduct(ctx context.Context, tenantID, roomID, productID string) (*models.RoomProduct, error) {
	return s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
}

// AddToCart adds a product to the shopping cart (visible in mini program)
// Requirements 5.1, 5.2: Auto-start explaining when adding to cart
func (s *RoomProductService) AddToCart(ctx context.Context, tenantID, roomID, productID string) error {
	rp, err := s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return err
	}
	if err := ensureRoomProductCartSupported(rp); err != nil {
		return err
	}

	// Update in_cart status
	if err := s.repo.UpdateInCartStatus(ctx, tenantID, rp.ID, true); err != nil {
		return err
	}

	// Requirements 5.1: Auto-start explaining when adding to cart
	// Requirements 5.2: Auto-end previous explaining product (single explaining constraint)
	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.UpdateExplainingStatusWithTx(ctx, tx, schema, roomID, rp.ID, true)
	}); err != nil {
		s.log.Warn("Failed to auto-start explaining", "error", err, "product_id", productID)
		// Don't fail the cart operation if explaining fails
	}

	s.log.Info("Product added to cart with auto-explaining", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

// RemoveFromCart removes a product from the shopping cart
// Requirements 5.3, 5.4: Auto-cancel explaining when removing from cart
func (s *RoomProductService) RemoveFromCart(ctx context.Context, tenantID, roomID, productID string) error {
	rp, err := s.repo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return err
	}
	if err := ensureRoomProductCartSupported(rp); err != nil {
		return err
	}

	// Requirements 5.3, 5.4: If product is explaining, cancel it first
	if rp.IsExplaining {
		schema := database.GetSchemaName(tenantID)
		if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
			return s.repo.UpdateExplainingStatusWithTx(ctx, tx, schema, roomID, rp.ID, false)
		}); err != nil {
			s.log.Warn("Failed to auto-cancel explaining", "error", err, "product_id", productID)
			// Don't fail the cart operation if explaining cancel fails
		}
	}

	// Update in_cart status
	if err := s.repo.UpdateInCartStatus(ctx, tenantID, rp.ID, false); err != nil {
		return err
	}

	s.log.Info("Product removed from cart with auto-cancel explaining", "tenant_id", tenantID, "room_id", roomID, "product_id", productID)
	return nil
}

func ensureRoomProductCartSupported(rp *models.RoomProduct) error {
	if rp != nil && rp.ProductType == models.RoomProductTypeExternal {
		return ErrRoomProductCartUnsupported
	}

	return nil
}
