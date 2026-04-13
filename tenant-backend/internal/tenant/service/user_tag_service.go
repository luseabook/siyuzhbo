package service

import (
	"context"
	"errors"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/jackc/pgx/v5"
)

// UserTagService handles user tag business logic
type UserTagService struct {
	db   *database.PostgresPool
	repo *repository.UserTagRepository
	log  *logger.Logger
}

// NewUserTagService creates a new UserTagService
func NewUserTagService(db *database.PostgresPool, log *logger.Logger) *UserTagService {
	return &UserTagService{
		db:   db,
		repo: repository.NewUserTagRepository(db),
		log:  log,
	}
}

// Create creates a new user tag
// Requirements 48.1: Create user tag with name, color, description
func (s *UserTagService) Create(ctx context.Context, tenantID string, req *models.CreateUserTagRequest) (*models.UserTag, error) {
	tag := &models.UserTag{
		Name:        req.Name,
		Color:       req.Color,
		Description: req.Description,
	}

	if err := s.repo.Create(ctx, tenantID, tag); err != nil {
		if errors.Is(err, repository.ErrUserTagAlreadyExists) {
			return nil, err
		}
		s.log.Error("Failed to create user tag", "error", err, "tenant_id", tenantID)
		return nil, err
	}

	s.log.Info("User tag created", "tag_id", tag.ID, "name", tag.Name, "tenant_id", tenantID)
	return tag, nil
}

// GetByID gets a user tag by ID
func (s *UserTagService) GetByID(ctx context.Context, tenantID, id string) (*models.UserTag, error) {
	tag, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserTagNotFound) {
			return nil, err
		}
		s.log.Error("Failed to get user tag", "error", err, "tag_id", id, "tenant_id", tenantID)
		return nil, err
	}
	return tag, nil
}

// Update updates a user tag
// Requirements 48.2: Update user tag information
func (s *UserTagService) Update(ctx context.Context, tenantID, id string, req *models.UpdateUserTagRequest) (*models.UserTag, error) {
	tag, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		if errors.Is(err, repository.ErrUserTagNotFound) || errors.Is(err, repository.ErrUserTagAlreadyExists) {
			return nil, err
		}
		s.log.Error("Failed to update user tag", "error", err, "tag_id", id, "tenant_id", tenantID)
		return nil, err
	}

	s.log.Info("User tag updated", "tag_id", id, "tenant_id", tenantID)
	return tag, nil
}

// Delete deletes a user tag
// Requirements 48.3: Delete tag and remove all user associations
func (s *UserTagService) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.DeleteWithTx(ctx, tx, schema, id)
	}); err != nil {
		if errors.Is(err, repository.ErrUserTagNotFound) {
			return err
		}
		s.log.Error("Failed to delete user tag", "error", err, "tag_id", id, "tenant_id", tenantID)
		return err
	}

	s.log.Info("User tag deleted", "tag_id", id, "tenant_id", tenantID)
	return nil
}

// List lists user tags with pagination and filtering
func (s *UserTagService) List(ctx context.Context, tenantID string, filter *models.UserTagFilter) (*models.UserTagListResponse, error) {
	// Set default pagination
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}

	return s.repo.List(ctx, tenantID, filter)
}

// ListAll lists all user tags (for dropdowns)
func (s *UserTagService) ListAll(ctx context.Context, tenantID string) ([]*models.UserTag, error) {
	return s.repo.ListAll(ctx, tenantID)
}

// AddMemberTags adds tags to a member
// Requirements 48.4: Add multiple tags to a single user
func (s *UserTagService) AddMemberTags(ctx context.Context, tenantID string, req *models.AddMemberTagRequest) error {
	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		for _, tagID := range req.TagIDs {
			if err := s.repo.AddMemberTagWithTx(ctx, tx, schema, req.MemberID, tagID); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		s.log.Error("Failed to add member tags", "error", err, "member_id", req.MemberID, "tenant_id", tenantID)
		return err
	}

	s.log.Info("Tags added to member", "member_id", req.MemberID, "tag_count", len(req.TagIDs), "tenant_id", tenantID)
	return nil
}

// BatchAddMemberTags adds tags to multiple members
// Requirements 48.5: Batch add tags to multiple users
func (s *UserTagService) BatchAddMemberTags(ctx context.Context, tenantID string, req *models.BatchAddMemberTagRequest) error {
	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		for _, memberID := range req.MemberIDs {
			for _, tagID := range req.TagIDs {
				if err := s.repo.AddMemberTagWithTx(ctx, tx, schema, memberID, tagID); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		s.log.Error("Failed to batch add member tags", "error", err, "member_count", len(req.MemberIDs), "tenant_id", tenantID)
		return err
	}

	s.log.Info("Tags batch added to members", "member_count", len(req.MemberIDs), "tag_count", len(req.TagIDs), "tenant_id", tenantID)
	return nil
}

// RemoveMemberTag removes a tag from a member
// Requirements 48.6: Remove tag from user
func (s *UserTagService) RemoveMemberTag(ctx context.Context, tenantID string, req *models.RemoveMemberTagRequest) error {
	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.RemoveMemberTagWithTx(ctx, tx, schema, req.MemberID, req.TagID)
	}); err != nil {
		s.log.Error("Failed to remove member tag", "error", err, "member_id", req.MemberID, "tag_id", req.TagID, "tenant_id", tenantID)
		return err
	}

	s.log.Info("Tag removed from member", "member_id", req.MemberID, "tag_id", req.TagID, "tenant_id", tenantID)
	return nil
}

// GetMemberTags gets all tags for a member
func (s *UserTagService) GetMemberTags(ctx context.Context, tenantID, memberID string) ([]*models.MemberTag, error) {
	return s.repo.GetMemberTags(ctx, tenantID, memberID)
}

// ListMembersByTag lists members that have a specific tag
// Requirements 48.7: Filter users by tag
func (s *UserTagService) ListMembersByTag(ctx context.Context, tenantID string, filter *models.MembersByTagFilter) (*models.MemberListResponse, error) {
	// Set default pagination
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}

	return s.repo.ListMembersByTag(ctx, tenantID, filter)
}

// GetStatistics gets user tag statistics
// Requirements 48.10: View tag statistics
func (s *UserTagService) GetStatistics(ctx context.Context, tenantID string) (*models.UserTagStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

// CreateAutoTagRule creates a new auto-tag rule
// Requirements 48.8: Configure auto-tag rules
func (s *UserTagService) CreateAutoTagRule(ctx context.Context, tenantID string, req *models.CreateAutoTagRuleRequest) (*models.AutoTagRule, error) {
	rule := &models.AutoTagRule{
		Name:       req.Name,
		TagID:      req.TagID,
		Conditions: req.Conditions,
		IsEnabled:  req.IsEnabled,
	}

	if err := s.repo.CreateAutoTagRule(ctx, tenantID, rule); err != nil {
		s.log.Error("Failed to create auto-tag rule", "error", err, "tenant_id", tenantID)
		return nil, err
	}

	s.log.Info("Auto-tag rule created", "rule_id", rule.ID, "name", rule.Name, "tenant_id", tenantID)
	return rule, nil
}

// GetAutoTagRuleByID gets an auto-tag rule by ID
func (s *UserTagService) GetAutoTagRuleByID(ctx context.Context, tenantID, id string) (*models.AutoTagRule, error) {
	return s.repo.GetAutoTagRuleByID(ctx, tenantID, id)
}

// UpdateAutoTagRule updates an auto-tag rule
func (s *UserTagService) UpdateAutoTagRule(ctx context.Context, tenantID, id string, req *models.UpdateAutoTagRuleRequest) (*models.AutoTagRule, error) {
	rule, err := s.repo.UpdateAutoTagRule(ctx, tenantID, id, req)
	if err != nil {
		s.log.Error("Failed to update auto-tag rule", "error", err, "rule_id", id, "tenant_id", tenantID)
		return nil, err
	}

	s.log.Info("Auto-tag rule updated", "rule_id", id, "tenant_id", tenantID)
	return rule, nil
}

// DeleteAutoTagRule deletes an auto-tag rule
func (s *UserTagService) DeleteAutoTagRule(ctx context.Context, tenantID, id string) error {
	if err := s.repo.DeleteAutoTagRule(ctx, tenantID, id); err != nil {
		s.log.Error("Failed to delete auto-tag rule", "error", err, "rule_id", id, "tenant_id", tenantID)
		return err
	}

	s.log.Info("Auto-tag rule deleted", "rule_id", id, "tenant_id", tenantID)
	return nil
}

// ListAutoTagRules lists auto-tag rules with pagination
func (s *UserTagService) ListAutoTagRules(ctx context.Context, tenantID string, filter *models.AutoTagRuleFilter) (*models.AutoTagRuleListResponse, error) {
	// Set default pagination
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}

	return s.repo.ListAutoTagRules(ctx, tenantID, filter)
}

// ExecuteAutoTagRule executes an auto-tag rule
// Requirements 48.9: Automatically add tags when users meet conditions
func (s *UserTagService) ExecuteAutoTagRule(ctx context.Context, tenantID, ruleID string) (int64, error) {
	rule, err := s.repo.GetAutoTagRuleByID(ctx, tenantID, ruleID)
	if err != nil {
		return 0, err
	}

	var affected int64
	err = s.db.Transaction(ctx, func(tx pgx.Tx) error {
		var execErr error
		affected, execErr = s.repo.ExecuteAutoTagRuleWithTx(ctx, tx, tenantID, rule)
		return execErr
	})
	if err != nil {
		s.log.Error("Failed to execute auto-tag rule", "error", err, "rule_id", ruleID, "tenant_id", tenantID)
		return 0, err
	}

	s.log.Info("Auto-tag rule executed", "rule_id", ruleID, "affected_count", affected, "tenant_id", tenantID)
	return affected, nil
}

// ExecuteAllEnabledAutoTagRules executes all enabled auto-tag rules
// Requirements 48.9: Automatically add tags when users meet conditions
func (s *UserTagService) ExecuteAllEnabledAutoTagRules(ctx context.Context, tenantID string) (map[string]int64, error) {
	rules, err := s.repo.GetEnabledAutoTagRules(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	results := make(map[string]int64)
	for _, rule := range rules {
		var affected int64
		err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
			var execErr error
			affected, execErr = s.repo.ExecuteAutoTagRuleWithTx(ctx, tx, tenantID, rule)
			return execErr
		})
		if err != nil {
			s.log.Error("Failed to execute auto-tag rule", "error", err, "rule_id", rule.ID, "tenant_id", tenantID)
			continue
		}
		results[rule.ID] = affected
	}

	s.log.Info("All enabled auto-tag rules executed", "rule_count", len(rules), "tenant_id", tenantID)
	return results, nil
}
