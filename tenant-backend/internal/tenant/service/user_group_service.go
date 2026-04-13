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

// UserGroupService handles user group business logic
type UserGroupService struct {
	db   *database.PostgresPool
	repo *repository.UserGroupRepository
	log  *logger.Logger
}

// NewUserGroupService creates a new UserGroupService
func NewUserGroupService(db *database.PostgresPool, log *logger.Logger) *UserGroupService {
	return &UserGroupService{
		db:   db,
		repo: repository.NewUserGroupRepository(db),
		log:  log,
	}
}

// CreateGroup creates a new user group
// Requirements 49.1: Create group with name and description
func (s *UserGroupService) CreateGroup(ctx context.Context, tenantID string, req *models.CreateUserGroupRequest) (*models.UserGroup, error) {
	group := &models.UserGroup{
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Conditions:  req.Conditions,
		IsEnabled:   req.IsEnabled,
	}

	if err := s.repo.Create(ctx, tenantID, group); err != nil {
		if errors.Is(err, repository.ErrUserGroupAlreadyExists) {
			return nil, err
		}
		return nil, err
	}

	// If it's a dynamic group, sync members immediately
	if group.Type == "dynamic" && len(group.Conditions) > 0 {
		if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
			_, syncErr := s.repo.SyncDynamicGroupWithTx(ctx, tx, tenantID, group)
			return syncErr
		}); err != nil {
			// Log error but don't fail the creation
			// The group is created, sync can be retried
		}
		// Refresh group to get updated member count
		group, _ = s.repo.GetByID(ctx, tenantID, group.ID)
	}

	return group, nil
}

// GetGroup gets a user group by ID
func (s *UserGroupService) GetGroup(ctx context.Context, tenantID, id string) (*models.UserGroup, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// UpdateGroup updates a user group
func (s *UserGroupService) UpdateGroup(ctx context.Context, tenantID, id string, req *models.UpdateUserGroupRequest) (*models.UserGroup, error) {
	group, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	// If conditions were updated for a dynamic group, re-sync
	if req.Conditions != nil && group.Type == "dynamic" {
		if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
			_, syncErr := s.repo.SyncDynamicGroupWithTx(ctx, tx, tenantID, group)
			return syncErr
		}); err != nil {
			// Log error but don't fail the update
		}
		// Refresh group to get updated member count
		group, _ = s.repo.GetByID(ctx, tenantID, group.ID)
	}

	return group, nil
}

// DeleteGroup deletes a user group
// Requirements 49.8: Delete group without affecting users
func (s *UserGroupService) DeleteGroup(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	return s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.DeleteWithTx(ctx, tx, schema, id)
	})
}

// ListGroups lists user groups with pagination
func (s *UserGroupService) ListGroups(ctx context.Context, tenantID string, filter *models.UserGroupFilter) (*models.UserGroupListResponse, error) {
	// Set defaults
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}
	if filter.PerPage > 100 {
		filter.PerPage = 100
	}

	return s.repo.List(ctx, tenantID, filter)
}

// ListAllGroups lists all enabled user groups
func (s *UserGroupService) ListAllGroups(ctx context.Context, tenantID string) ([]*models.UserGroup, error) {
	return s.repo.ListAll(ctx, tenantID)
}

// GetStatistics gets user group statistics
func (s *UserGroupService) GetStatistics(ctx context.Context, tenantID string) (*models.UserGroupStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

// AddMember adds a member to a group
// Requirements 49.3: Manually add user to group
func (s *UserGroupService) AddMember(ctx context.Context, tenantID string, req *models.AddGroupMemberRequest) error {
	// Verify group exists and is static (or allow manual additions to dynamic groups)
	group, err := s.repo.GetByID(ctx, tenantID, req.GroupID)
	if err != nil {
		return err
	}

	// For dynamic groups, manual additions are allowed but marked differently
	addedType := "manual"
	if group.Type == "dynamic" {
		addedType = "manual" // Manual additions to dynamic groups are preserved during sync
	}

	schema := database.GetSchemaName(tenantID)
	return s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.AddGroupMemberWithTx(ctx, tx, schema, req.GroupID, req.MemberID, addedType)
	})
}

// BatchAddMembers adds multiple members to a group
// Requirements 49.4: Batch add users to group
func (s *UserGroupService) BatchAddMembers(ctx context.Context, tenantID string, req *models.BatchAddGroupMembersRequest) (int64, error) {
	// Verify group exists
	_, err := s.repo.GetByID(ctx, tenantID, req.GroupID)
	if err != nil {
		return 0, err
	}

	schema := database.GetSchemaName(tenantID)
	var addedCount int64
	err = s.db.Transaction(ctx, func(tx pgx.Tx) error {
		for _, memberID := range req.MemberIDs {
			if err := s.repo.AddGroupMemberWithTx(ctx, tx, schema, req.GroupID, memberID, "manual"); err != nil {
				return err
			}
			addedCount++
		}
		return nil
	})
	return addedCount, err
}

// RemoveMember removes a member from a group
// Requirements 49.5: Remove user from group
func (s *UserGroupService) RemoveMember(ctx context.Context, tenantID string, req *models.RemoveGroupMemberRequest) error {
	schema := database.GetSchemaName(tenantID)
	return s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.RemoveGroupMemberWithTx(ctx, tx, schema, req.GroupID, req.MemberID)
	})
}

// ListGroupMembers lists members in a group
// Requirements 49.7: View group users
func (s *UserGroupService) ListGroupMembers(ctx context.Context, tenantID string, filter *models.GroupMembersFilter) (*models.GroupMembersResponse, error) {
	// Set defaults
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}
	if filter.PerPage > 100 {
		filter.PerPage = 100
	}

	return s.repo.ListGroupMembers(ctx, tenantID, filter)
}

// GetMemberGroups gets all groups for a member
func (s *UserGroupService) GetMemberGroups(ctx context.Context, tenantID, memberID string) ([]*models.UserGroup, error) {
	return s.repo.GetMemberGroups(ctx, tenantID, memberID)
}

// IsMemberInGroup checks if a member is in a group
func (s *UserGroupService) IsMemberInGroup(ctx context.Context, tenantID, groupID, memberID string) (bool, error) {
	return s.repo.IsMemberInGroup(ctx, tenantID, groupID, memberID)
}

// SyncDynamicGroup syncs members for a dynamic group
// Requirements 49.6: Automatically update group members based on conditions
func (s *UserGroupService) SyncDynamicGroup(ctx context.Context, tenantID, groupID string) (int64, error) {
	group, err := s.repo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return 0, err
	}

	if group.Type != "dynamic" {
		return 0, errors.New("can only sync dynamic groups")
	}

	var affected int64
	err = s.db.Transaction(ctx, func(tx pgx.Tx) error {
		var syncErr error
		affected, syncErr = s.repo.SyncDynamicGroupWithTx(ctx, tx, tenantID, group)
		return syncErr
	})
	return affected, err
}

// SyncAllDynamicGroups syncs all enabled dynamic groups
func (s *UserGroupService) SyncAllDynamicGroups(ctx context.Context, tenantID string) error {
	groups, err := s.repo.GetDynamicGroups(ctx, tenantID)
	if err != nil {
		return err
	}

	for _, group := range groups {
		err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
			_, syncErr := s.repo.SyncDynamicGroupWithTx(ctx, tx, tenantID, group)
			return syncErr
		})
		if err != nil {
			// Log error but continue with other groups
			continue
		}
	}

	return nil
}

// CreateGroupActivity creates a group-exclusive activity
// Requirements 49.10: Set up group-exclusive activities
func (s *UserGroupService) CreateGroupActivity(ctx context.Context, tenantID string, req *models.GroupActivityRequest) (*models.GroupActivity, error) {
	// Verify group exists
	group, err := s.repo.GetByID(ctx, tenantID, req.GroupID)
	if err != nil {
		return nil, err
	}

	activity := &models.GroupActivity{
		GroupID:     req.GroupID,
		GroupName:   group.Name,
		ActivityID:  req.ActivityID,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Description: req.Description,
	}

	if err := s.repo.CreateGroupActivity(ctx, tenantID, activity); err != nil {
		return nil, err
	}

	return activity, nil
}

// GetGroupActivities gets activities for a group
func (s *UserGroupService) GetGroupActivities(ctx context.Context, tenantID, groupID string) ([]*models.GroupActivity, error) {
	return s.repo.GetGroupActivities(ctx, tenantID, groupID)
}

// DeleteGroupActivity deletes a group activity
func (s *UserGroupService) DeleteGroupActivity(ctx context.Context, tenantID, activityID string) error {
	return s.repo.DeleteGroupActivity(ctx, tenantID, activityID)
}

// CanAccessActivity checks if a member can access a group-exclusive activity
func (s *UserGroupService) CanAccessActivity(ctx context.Context, tenantID, activityID, memberID string) (bool, error) {
	isExclusive, groupID, err := s.repo.IsActivityExclusiveToGroup(ctx, tenantID, activityID)
	if err != nil {
		return false, err
	}

	if !isExclusive {
		return true, nil // Activity is not exclusive, anyone can access
	}

	return s.repo.IsMemberInGroup(ctx, tenantID, groupID, memberID)
}

// GetGroupMemberIDs gets all member IDs in a group
// Requirements 49.9: For sending messages to group
func (s *UserGroupService) GetGroupMemberIDs(ctx context.Context, tenantID, groupID string) ([]string, error) {
	return s.repo.GetAllGroupMemberIDs(ctx, tenantID, groupID)
}

// SendGroupMessage sends a message to all members in a group
// Requirements 49.9: Send message to all users in group
func (s *UserGroupService) SendGroupMessage(ctx context.Context, tenantID string, memberIDs []string, req *models.SendGroupMessageRequest) (int, int) {
	sentCount := 0
	failedCount := 0

	for _, memberID := range memberIDs {
		// Create site message for each member
		if err := s.createSiteMessage(ctx, tenantID, memberID, req); err != nil {
			s.log.Error("Failed to send message to member", "member_id", memberID, "error", err)
			failedCount++
			continue
		}
		sentCount++
	}

	s.log.Info("Group message sent", "tenant_id", tenantID, "group_id", req.GroupID, "sent", sentCount, "failed", failedCount)
	return sentCount, failedCount
}

// createSiteMessage creates a site message for a member
func (s *UserGroupService) createSiteMessage(ctx context.Context, tenantID, memberID string, req *models.SendGroupMessageRequest) error {
	return s.repo.CreateSiteMessage(ctx, tenantID, &models.SiteMessage{
		MemberID:  memberID,
		Title:     req.Title,
		Content:   req.Content,
		Type:      "group_message",
		IsRead:    false,
		ExtraData: map[string]interface{}{"group_id": req.GroupID},
	})
}
