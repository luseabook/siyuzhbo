package service

import (
	"context"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// ReviewService handles product review operations
type ReviewService struct {
	db   *database.PostgresPool
	repo *repository.ReviewRepository
	log  *logger.Logger
}

// NewReviewService creates a new ReviewService
func NewReviewService(db *database.PostgresPool, log *logger.Logger) *ReviewService {
	return &ReviewService{
		db:   db,
		repo: repository.NewReviewRepository(db),
		log:  log,
	}
}

// ListByProduct lists reviews for a product
func (s *ReviewService) ListByProduct(ctx context.Context, tenantID, productID string, page, perPage int) (*models.ProductReviewListResponse, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	filter := &models.ProductReviewFilter{
		ProductID: productID,
		Page:      page,
		PerPage:   perPage,
	}

	return s.repo.ListByProduct(ctx, tenantID, filter)
}

// GetByID gets a review by ID
func (s *ReviewService) GetByID(ctx context.Context, tenantID, id string) (*models.ProductReview, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Create creates a new review
func (s *ReviewService) Create(ctx context.Context, tenantID string, memberID string, req *models.CreateProductReviewRequest) (*models.ProductReview, error) {
	review := &models.ProductReview{
		ProductID:   req.ProductID,
		OrderID:     req.OrderID,
		OrderItemID: req.OrderItemID,
		MemberID:    memberID,
		Rating:      req.Rating,
		Content:     req.Content,
		Images:      req.Images,
		SpecText:    req.SpecText,
		IsAnonymous: req.IsAnonymous,
		Status:      "approved",
	}

	if err := s.repo.Create(ctx, tenantID, review); err != nil {
		return nil, err
	}

	s.log.Info("Review created", "tenant_id", tenantID, "product_id", req.ProductID, "member_id", memberID)
	return s.repo.GetByID(ctx, tenantID, review.ID)
}
