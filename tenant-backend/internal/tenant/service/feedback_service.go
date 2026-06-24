package service

import (
	"context"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// FeedbackService handles feedback management operations
type FeedbackService struct {
	db   *database.PostgresPool
	repo *repository.FeedbackRepository
	log  *logger.Logger
}

// NewFeedbackService creates a new FeedbackService
func NewFeedbackService(db *database.PostgresPool, log *logger.Logger) *FeedbackService {
	return &FeedbackService{
		db:   db,
		repo: repository.NewFeedbackRepository(db),
		log:  log,
	}
}

// CreateFeedback creates a new feedback
// Requirements 29.2, 29.3: Submit feedback with type, content, images
func (s *FeedbackService) CreateFeedback(ctx context.Context, tenantID string, req *models.CreateFeedbackRequest, memberID, nickname, avatar, phone string) (*models.Feedback, error) {
	feedback := &models.Feedback{
		MemberID: memberID,
		Nickname: nickname,
		Avatar:   avatar,
		Phone:    phone,
		Type:     req.Type,
		Content:  req.Content,
		Images:   req.Images,
		Contact:  req.Contact,
		Status:   models.FeedbackStatusPending,
	}

	if err := s.repo.CreateFeedback(ctx, tenantID, feedback); err != nil {
		return nil, err
	}

	s.log.Info("Feedback created", "tenant_id", tenantID, "feedback_id", feedback.ID, "type", feedback.Type)
	return s.repo.GetFeedbackByID(ctx, tenantID, feedback.ID)
}

// GetFeedbackByID gets a feedback by ID
// Requirements 29.5: View feedback detail with reply
func (s *FeedbackService) GetFeedbackByID(ctx context.Context, tenantID, id string) (*models.Feedback, error) {
	return s.repo.GetFeedbackByID(ctx, tenantID, id)
}

// ListFeedbacks lists feedbacks with pagination and filtering
// Requirements 29.4: View feedback list with status
func (s *FeedbackService) ListFeedbacks(ctx context.Context, tenantID string, filter *models.FeedbackFilter) (*models.FeedbackListResponse, error) {
	return s.repo.ListFeedbacks(ctx, tenantID, filter)
}

// ListUserFeedbacks lists feedbacks for a specific user
// Requirements 29.4: User can view their own feedback list
func (s *FeedbackService) ListUserFeedbacks(ctx context.Context, tenantID, memberID string, filter *models.FeedbackFilter) (*models.FeedbackListResponse, error) {
	filter.MemberID = memberID
	return s.repo.ListFeedbacks(ctx, tenantID, filter)
}

// UpdateFeedbackStatus updates feedback status
func (s *FeedbackService) UpdateFeedbackStatus(ctx context.Context, tenantID, id string, status models.FeedbackStatus) error {
	if err := s.repo.UpdateFeedbackStatus(ctx, tenantID, id, status); err != nil {
		return err
	}
	s.log.Info("Feedback status updated", "tenant_id", tenantID, "feedback_id", id, "status", status)
	return nil
}

// ReplyFeedback adds a reply to feedback
// Requirements 29.6: Admin reply to feedback and update status
func (s *FeedbackService) ReplyFeedback(ctx context.Context, tenantID, id, replyContent, repliedBy string) error {
	if err := s.repo.ReplyFeedback(ctx, tenantID, id, replyContent, repliedBy); err != nil {
		return err
	}
	s.log.Info("Feedback replied", "tenant_id", tenantID, "feedback_id", id, "replied_by", repliedBy)
	return nil
}

// DeleteFeedback deletes a feedback
func (s *FeedbackService) DeleteFeedback(ctx context.Context, tenantID, id string) error {
	if err := s.repo.DeleteFeedback(ctx, tenantID, id); err != nil {
		return err
	}
	s.log.Info("Feedback deleted", "tenant_id", tenantID, "feedback_id", id)
	return nil
}

// CloseFeedback closes a feedback
func (s *FeedbackService) CloseFeedback(ctx context.Context, tenantID, id string) error {
	if err := s.repo.UpdateFeedbackStatus(ctx, tenantID, id, models.FeedbackStatusClosed); err != nil {
		return err
	}
	s.log.Info("Feedback closed", "tenant_id", tenantID, "feedback_id", id)
	return nil
}

func (s *FeedbackService) GetStatistics(ctx context.Context, tenantID string) (*models.FeedbackStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}
