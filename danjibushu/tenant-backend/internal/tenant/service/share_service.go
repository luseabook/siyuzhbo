package service

import (
	"context"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// ShareService handles share tracking operations
type ShareService struct {
	db   *database.PostgresPool
	repo *repository.ShareRepository
	log  *logger.Logger
}

// NewShareService creates a new ShareService
func NewShareService(db *database.PostgresPool, log *logger.Logger) *ShareService {
	return &ShareService{
		db:   db,
		repo: repository.NewShareRepository(db),
		log:  log,
	}
}

// RecordShare records a share action
// Requirements 23.3: Record share behavior
func (s *ShareService) RecordShare(ctx context.Context, tenantID string, promoterID string, req *models.RecordShareRequest) (*models.ShareRecord, error) {
	record, err := s.repo.GetOrCreateShareRecord(ctx, tenantID, promoterID, req.ShareType, req.TargetID, req.ShareChannel)
	if err != nil {
		return nil, err
	}

	s.log.Info("Share recorded", "tenant_id", tenantID, "promoter_id", promoterID, "share_type", req.ShareType, "target_id", req.TargetID)
	return record, nil
}

// IncrementClickCount increments the click count for a share
func (s *ShareService) IncrementClickCount(ctx context.Context, tenantID string, promoterID string, shareType models.ShareType, targetID string) error {
	if err := s.repo.IncrementClickCount(ctx, tenantID, promoterID, shareType, targetID); err != nil {
		return err
	}
	s.log.Info("Share click recorded", "tenant_id", tenantID, "promoter_id", promoterID, "share_type", shareType, "target_id", targetID)
	return nil
}

// UpdateOrderStats updates order statistics for a share
// Requirements 23.4: Track order and commission from shares
func (s *ShareService) UpdateOrderStats(ctx context.Context, tenantID string, promoterID string, shareType models.ShareType, targetID string, orderAmount, commissionAmount float64) error {
	if err := s.repo.UpdateOrderStats(ctx, tenantID, promoterID, shareType, targetID, orderAmount, commissionAmount); err != nil {
		return err
	}
	s.log.Info("Share order stats updated", "tenant_id", tenantID, "promoter_id", promoterID, "order_amount", orderAmount, "commission_amount", commissionAmount)
	return nil
}

// GetShareStats gets share statistics for a promoter
// Requirements 23.4: Share statistics for promoter
func (s *ShareService) GetShareStats(ctx context.Context, tenantID, promoterID string) (*models.ShareStatsResponse, error) {
	return s.repo.GetShareStats(ctx, tenantID, promoterID)
}

// ListShareRecords lists share records with pagination and filtering
func (s *ShareService) ListShareRecords(ctx context.Context, tenantID string, filter *models.ShareRecordFilter) (*models.ShareRecordListResponse, error) {
	return s.repo.ListShareRecords(ctx, tenantID, filter)
}

// GetShareRecordByID gets a share record by ID
func (s *ShareService) GetShareRecordByID(ctx context.Context, tenantID, id string) (*models.ShareRecord, error) {
	return s.repo.GetShareRecordByID(ctx, tenantID, id)
}
