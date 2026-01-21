package repository

import (
	"context"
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
	ErrUserGroupNotFound      = errors.New("user group not found")
	ErrUserGroupAlreadyExists = errors.New("user group with this name already exists")
)

// UserGroupRepository handles user group database operations
type UserGroupRepository struct {
	db *database.PostgresPool
}

// NewUserGroupRepository creates a new UserGroupRepository
func NewUserGroupRepository(db *database.PostgresPool) *UserGroupRepository {
	return &UserGroupRepository{db: db}
}

// Create creates a new user group
// Requirements 49.1: Create group with name and description
func (r *UserGroupRepository) Create(ctx context.Context, tenantID string, group *models.UserGroup) error {
	if group.ID == "" {
		group.ID = uuid.New().String()
	}
	group.CreatedAt = time.Now()
	group.UpdatedAt = time.Now()
	group.MemberCount = 0

	schema := database.GetSchemaName(tenantID)

	// Convert conditions to JSON
	var conditionsJSON []byte
	var err error
	if len(group.Conditions) > 0 {
		conditionsJSON, err = json.Marshal(group.Conditions)
		if err != nil {
			return fmt.Errorf("failed to marshal conditions: %w", err)
		}
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.user_groups (id, name, description, type, conditions, member_count, is_enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, schema)

	_, err = r.db.Pool().Exec(ctx, query,
		group.ID, group.Name, nullString(group.Description), group.Type,
		conditionsJSON, group.MemberCount, group.IsEnabled,
		group.CreatedAt, group.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrUserGroupAlreadyExists
		}
		return fmt.Errorf("failed to create user group: %w", err)
	}
	return nil
}


// isUniqueViolation checks if the error is a unique constraint violation
func isUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a user group by ID
func (r *UserGroupRepository) GetByID(ctx context.Context, tenantID, id string) (*models.UserGroup, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, description, type, conditions, member_count, is_enabled, last_sync_at, created_at, updated_at
		FROM %s.user_groups WHERE id = $1
	`, schema)

	group := &models.UserGroup{}
	var description *string
	var conditionsJSON []byte
	var lastSyncAt *time.Time

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&group.ID, &group.Name, &description, &group.Type, &conditionsJSON,
		&group.MemberCount, &group.IsEnabled, &lastSyncAt,
		&group.CreatedAt, &group.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserGroupNotFound
		}
		return nil, fmt.Errorf("failed to get user group: %w", err)
	}

	if description != nil {
		group.Description = *description
	}
	if lastSyncAt != nil {
		group.LastSyncAt = lastSyncAt
	}
	if len(conditionsJSON) > 0 {
		if err := json.Unmarshal(conditionsJSON, &group.Conditions); err != nil {
			return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
		}
	}

	return group, nil
}

// Update updates a user group
func (r *UserGroupRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateUserGroupRequest) (*models.UserGroup, error) {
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
		args = append(args, nullString(*req.Description))
		argIndex++
	}
	if req.Conditions != nil {
		conditionsJSON, err := json.Marshal(*req.Conditions)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal conditions: %w", err)
		}
		updates = append(updates, fmt.Sprintf("conditions = $%d", argIndex))
		args = append(args, conditionsJSON)
		argIndex++
	}
	if req.IsEnabled != nil {
		updates = append(updates, fmt.Sprintf("is_enabled = $%d", argIndex))
		args = append(args, *req.IsEnabled)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.user_groups SET %s WHERE id = $%d",
		schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrUserGroupAlreadyExists
		}
		return nil, fmt.Errorf("failed to update user group: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrUserGroupNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete deletes a user group and removes all member associations
// Requirements 49.8: Delete group without affecting users
func (r *UserGroupRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete all group member associations first (cascade should handle this, but explicit is safer)
	deleteAssocQuery := fmt.Sprintf(`DELETE FROM %s.group_members WHERE group_id = $1`, schema)
	_, err = tx.Exec(ctx, deleteAssocQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete group member associations: %w", err)
	}

	// Delete group activities
	deleteActivitiesQuery := fmt.Sprintf(`DELETE FROM %s.group_activities WHERE group_id = $1`, schema)
	_, err = tx.Exec(ctx, deleteActivitiesQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete group activities: %w", err)
	}

	// Delete the group
	deleteGroupQuery := fmt.Sprintf(`DELETE FROM %s.user_groups WHERE id = $1`, schema)
	result, err := tx.Exec(ctx, deleteGroupQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete user group: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrUserGroupNotFound
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}


// List lists user groups with pagination and filtering
func (r *UserGroupRepository) List(ctx context.Context, tenantID string, filter *models.UserGroupFilter) (*models.UserGroupListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}
	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, filter.Type)
		argIndex++
	}
	if filter.IsEnabled != nil {
		conditions = append(conditions, fmt.Sprintf("is_enabled = $%d", argIndex))
		args = append(args, *filter.IsEnabled)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.user_groups %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count user groups: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, name, description, type, conditions, member_count, is_enabled, last_sync_at, created_at, updated_at
		FROM %s.user_groups %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list user groups: %w", err)
	}
	defer rows.Close()

	groups := []*models.UserGroup{}
	for rows.Next() {
		group := &models.UserGroup{}
		var description *string
		var conditionsJSON []byte
		var lastSyncAt *time.Time

		err := rows.Scan(
			&group.ID, &group.Name, &description, &group.Type, &conditionsJSON,
			&group.MemberCount, &group.IsEnabled, &lastSyncAt,
			&group.CreatedAt, &group.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user group: %w", err)
		}

		if description != nil {
			group.Description = *description
		}
		if lastSyncAt != nil {
			group.LastSyncAt = lastSyncAt
		}
		if len(conditionsJSON) > 0 {
			if err := json.Unmarshal(conditionsJSON, &group.Conditions); err != nil {
				return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
			}
		}

		groups = append(groups, group)
	}

	return &models.UserGroupListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    groups,
	}, nil
}

// ListAll lists all user groups (for dropdowns)
func (r *UserGroupRepository) ListAll(ctx context.Context, tenantID string) ([]*models.UserGroup, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, description, type, conditions, member_count, is_enabled, last_sync_at, created_at, updated_at
		FROM %s.user_groups WHERE is_enabled = true ORDER BY name ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list all user groups: %w", err)
	}
	defer rows.Close()

	groups := []*models.UserGroup{}
	for rows.Next() {
		group := &models.UserGroup{}
		var description *string
		var conditionsJSON []byte
		var lastSyncAt *time.Time

		err := rows.Scan(
			&group.ID, &group.Name, &description, &group.Type, &conditionsJSON,
			&group.MemberCount, &group.IsEnabled, &lastSyncAt,
			&group.CreatedAt, &group.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user group: %w", err)
		}

		if description != nil {
			group.Description = *description
		}
		if lastSyncAt != nil {
			group.LastSyncAt = lastSyncAt
		}
		if len(conditionsJSON) > 0 {
			if err := json.Unmarshal(conditionsJSON, &group.Conditions); err != nil {
				return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
			}
		}

		groups = append(groups, group)
	}

	return groups, nil
}

// GetStatistics gets user group statistics
func (r *UserGroupRepository) GetStatistics(ctx context.Context, tenantID string) (*models.UserGroupStatistics, error) {
	schema := database.GetSchemaName(tenantID)

	stats := &models.UserGroupStatistics{}

	// Total groups
	countGroupsQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_groups`, schema)
	r.db.Pool().QueryRow(ctx, countGroupsQuery).Scan(&stats.TotalGroups)

	// Static groups
	countStaticQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_groups WHERE type = 'static'`, schema)
	r.db.Pool().QueryRow(ctx, countStaticQuery).Scan(&stats.StaticGroups)

	// Dynamic groups
	countDynamicQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_groups WHERE type = 'dynamic'`, schema)
	r.db.Pool().QueryRow(ctx, countDynamicQuery).Scan(&stats.DynamicGroups)

	// Total grouped users (distinct)
	countUsersQuery := fmt.Sprintf(`SELECT COUNT(DISTINCT member_id) FROM %s.group_members`, schema)
	r.db.Pool().QueryRow(ctx, countUsersQuery).Scan(&stats.TotalGroupedUsers)

	// Group distribution
	distributionQuery := fmt.Sprintf(`
		SELECT ug.id, ug.name, ug.type, ug.member_count
		FROM %s.user_groups ug
		ORDER BY ug.member_count DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, distributionQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get group distribution: %w", err)
	}
	defer rows.Close()

	stats.GroupDistribution = []models.GroupDistribution{}
	for rows.Next() {
		dist := models.GroupDistribution{}
		err := rows.Scan(&dist.GroupID, &dist.GroupName, &dist.GroupType, &dist.MemberCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group distribution: %w", err)
		}
		stats.GroupDistribution = append(stats.GroupDistribution, dist)
	}

	return stats, nil
}


// AddGroupMember adds a member to a group
// Requirements 49.3: Manually add user to group
func (r *UserGroupRepository) AddGroupMember(ctx context.Context, tenantID, groupID, memberID, addedType string) error {
	schema := database.GetSchemaName(tenantID)

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert group member association (ignore if already exists)
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.group_members (id, group_id, member_id, added_type, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (group_id, member_id) DO NOTHING
	`, schema)

	result, err := tx.Exec(ctx, insertQuery, uuid.New().String(), groupID, memberID, addedType, time.Now())
	if err != nil {
		return fmt.Errorf("failed to add group member: %w", err)
	}

	// Update member count if a new association was created
	if result.RowsAffected() > 0 {
		updateCountQuery := fmt.Sprintf(`
			UPDATE %s.user_groups SET member_count = member_count + 1, updated_at = $1 WHERE id = $2
		`, schema)
		_, err = tx.Exec(ctx, updateCountQuery, time.Now(), groupID)
		if err != nil {
			return fmt.Errorf("failed to update group member count: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// BatchAddGroupMembers adds multiple members to a group
// Requirements 49.4: Batch add users to group
func (r *UserGroupRepository) BatchAddGroupMembers(ctx context.Context, tenantID, groupID string, memberIDs []string, addedType string) (int64, error) {
	var addedCount int64
	for _, memberID := range memberIDs {
		err := r.AddGroupMember(ctx, tenantID, groupID, memberID, addedType)
		if err != nil {
			return addedCount, err
		}
		addedCount++
	}
	return addedCount, nil
}

// RemoveGroupMember removes a member from a group
// Requirements 49.5: Remove user from group
func (r *UserGroupRepository) RemoveGroupMember(ctx context.Context, tenantID, groupID, memberID string) error {
	schema := database.GetSchemaName(tenantID)

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete group member association
	deleteQuery := fmt.Sprintf(`DELETE FROM %s.group_members WHERE group_id = $1 AND member_id = $2`, schema)
	result, err := tx.Exec(ctx, deleteQuery, groupID, memberID)
	if err != nil {
		return fmt.Errorf("failed to remove group member: %w", err)
	}

	// Update member count if an association was deleted
	if result.RowsAffected() > 0 {
		updateCountQuery := fmt.Sprintf(`
			UPDATE %s.user_groups SET member_count = GREATEST(member_count - 1, 0), updated_at = $1 WHERE id = $2
		`, schema)
		_, err = tx.Exec(ctx, updateCountQuery, time.Now(), groupID)
		if err != nil {
			return fmt.Errorf("failed to update group member count: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// ListGroupMembers lists members in a group
// Requirements 49.7: View group users
func (r *UserGroupRepository) ListGroupMembers(ctx context.Context, tenantID string, filter *models.GroupMembersFilter) (*models.GroupMembersResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"gm.group_id = $1"}
	args := []interface{}{filter.GroupID}
	argIndex := 2

	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("(m.nickname ILIKE $%d OR m.phone ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) 
		FROM %s.group_members gm
		JOIN %s.members m ON gm.member_id = m.id
		%s
	`, schema, schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count group members: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT gm.id, gm.group_id, gm.member_id, m.nickname, m.avatar, m.phone, gm.added_type, gm.created_at
		FROM %s.group_members gm
		JOIN %s.members m ON gm.member_id = m.id
		%s
		ORDER BY gm.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list group members: %w", err)
	}
	defer rows.Close()

	members := []*models.GroupMember{}
	for rows.Next() {
		member := &models.GroupMember{}
		var nickname, avatar, phone *string

		err := rows.Scan(
			&member.ID, &member.GroupID, &member.MemberID,
			&nickname, &avatar, &phone, &member.AddedType, &member.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group member: %w", err)
		}

		if nickname != nil {
			member.Nickname = *nickname
		}
		if avatar != nil {
			member.Avatar = *avatar
		}
		if phone != nil {
			member.Phone = *phone
		}

		members = append(members, member)
	}

	return &models.GroupMembersResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    members,
	}, nil
}

// GetMemberGroups gets all groups for a member
func (r *UserGroupRepository) GetMemberGroups(ctx context.Context, tenantID, memberID string) ([]*models.UserGroup, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT ug.id, ug.name, ug.description, ug.type, ug.conditions, ug.member_count, ug.is_enabled, ug.last_sync_at, ug.created_at, ug.updated_at
		FROM %s.user_groups ug
		JOIN %s.group_members gm ON ug.id = gm.group_id
		WHERE gm.member_id = $1
		ORDER BY ug.name ASC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, memberID)
	if err != nil {
		return nil, fmt.Errorf("failed to get member groups: %w", err)
	}
	defer rows.Close()

	groups := []*models.UserGroup{}
	for rows.Next() {
		group := &models.UserGroup{}
		var description *string
		var conditionsJSON []byte
		var lastSyncAt *time.Time

		err := rows.Scan(
			&group.ID, &group.Name, &description, &group.Type, &conditionsJSON,
			&group.MemberCount, &group.IsEnabled, &lastSyncAt,
			&group.CreatedAt, &group.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user group: %w", err)
		}

		if description != nil {
			group.Description = *description
		}
		if lastSyncAt != nil {
			group.LastSyncAt = lastSyncAt
		}
		if len(conditionsJSON) > 0 {
			if err := json.Unmarshal(conditionsJSON, &group.Conditions); err != nil {
				return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
			}
		}

		groups = append(groups, group)
	}

	return groups, nil
}

// IsMemberInGroup checks if a member is in a group
func (r *UserGroupRepository) IsMemberInGroup(ctx context.Context, tenantID, groupID, memberID string) (bool, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT EXISTS(SELECT 1 FROM %s.group_members WHERE group_id = $1 AND member_id = $2)
	`, schema)

	var exists bool
	err := r.db.Pool().QueryRow(ctx, query, groupID, memberID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check member in group: %w", err)
	}
	return exists, nil
}


// SyncDynamicGroup syncs members for a dynamic group based on conditions
// Requirements 49.6: Automatically update group members based on conditions
func (r *UserGroupRepository) SyncDynamicGroup(ctx context.Context, tenantID string, group *models.UserGroup) (int64, error) {
	if group.Type != "dynamic" || len(group.Conditions) == 0 {
		return 0, nil
	}

	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause based on conditions
	conditions := []string{"m.status != 'removed'"}
	args := []interface{}{}
	argIndex := 1

	for _, cond := range group.Conditions {
		condStr, condArgs, newIndex := r.buildConditionClause(cond, argIndex)
		if condStr != "" {
			conditions = append(conditions, condStr)
			args = append(args, condArgs...)
			argIndex = newIndex
		}
	}

	whereClause := strings.Join(conditions, " AND ")

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Remove all auto-added members first
	deleteQuery := fmt.Sprintf(`DELETE FROM %s.group_members WHERE group_id = $1 AND added_type = 'auto'`, schema)
	_, err = tx.Exec(ctx, deleteQuery, group.ID)
	if err != nil {
		return 0, fmt.Errorf("failed to remove auto members: %w", err)
	}

	// Find members matching conditions
	selectQuery := fmt.Sprintf(`
		SELECT m.id FROM %s.members m
		WHERE %s
		AND NOT EXISTS (
			SELECT 1 FROM %s.group_members gm WHERE gm.group_id = $%d AND gm.member_id = m.id AND gm.added_type = 'manual'
		)
	`, schema, whereClause, schema, argIndex)
	args = append(args, group.ID)

	rows, err := tx.Query(ctx, selectQuery, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to find matching members: %w", err)
	}

	memberIDs := []string{}
	for rows.Next() {
		var memberID string
		if err := rows.Scan(&memberID); err != nil {
			rows.Close()
			return 0, fmt.Errorf("failed to scan member ID: %w", err)
		}
		memberIDs = append(memberIDs, memberID)
	}
	rows.Close()

	// Insert new auto members
	now := time.Now()
	for _, memberID := range memberIDs {
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.group_members (id, group_id, member_id, added_type, created_at)
			VALUES ($1, $2, $3, 'auto', $4)
			ON CONFLICT (group_id, member_id) DO NOTHING
		`, schema)
		_, err = tx.Exec(ctx, insertQuery, uuid.New().String(), group.ID, memberID, now)
		if err != nil {
			return 0, fmt.Errorf("failed to add auto member: %w", err)
		}
	}

	// Update group member count and last sync time
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.group_members WHERE group_id = $1`, schema)
	var memberCount int64
	err = tx.QueryRow(ctx, countQuery, group.ID).Scan(&memberCount)
	if err != nil {
		return 0, fmt.Errorf("failed to count group members: %w", err)
	}

	updateQuery := fmt.Sprintf(`
		UPDATE %s.user_groups SET member_count = $1, last_sync_at = $2, updated_at = $2 WHERE id = $3
	`, schema)
	_, err = tx.Exec(ctx, updateQuery, memberCount, now, group.ID)
	if err != nil {
		return 0, fmt.Errorf("failed to update group: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return int64(len(memberIDs)), nil
}

// buildConditionClause builds SQL condition from GroupCondition
func (r *UserGroupRepository) buildConditionClause(cond models.GroupCondition, argIndex int) (string, []interface{}, int) {
	var column string
	var args []interface{}

	switch cond.Type {
	case models.GroupConditionTotalSpent:
		column = "m.total_spent"
	case models.GroupConditionOrderCount:
		column = "m.order_count"
	case models.GroupConditionRegisterDays:
		column = "EXTRACT(DAY FROM NOW() - m.created_at)"
	case models.GroupConditionMemberLevel:
		column = "m.level"
	case models.GroupConditionProvince:
		// This would require a province field in members table
		return "", nil, argIndex
	case models.GroupConditionTag:
		// Special handling for tag condition
		return r.buildTagCondition(cond, argIndex)
	default:
		return "", nil, argIndex
	}

	var op string
	switch cond.Operator {
	case models.GroupOperatorGT:
		op = ">"
	case models.GroupOperatorGTE:
		op = ">="
	case models.GroupOperatorLT:
		op = "<"
	case models.GroupOperatorLTE:
		op = "<="
	case models.GroupOperatorEQ:
		op = "="
	case models.GroupOperatorNEQ:
		op = "!="
	default:
		return "", nil, argIndex
	}

	args = append(args, cond.Value)
	return fmt.Sprintf("%s %s $%d", column, op, argIndex), args, argIndex + 1
}

// buildTagCondition builds SQL condition for tag-based filtering
func (r *UserGroupRepository) buildTagCondition(cond models.GroupCondition, argIndex int) (string, []interface{}, int) {
	// Value should be a tag ID or list of tag IDs
	switch cond.Operator {
	case models.GroupOperatorContains:
		// Member has the specified tag
		tagID, ok := cond.Value.(string)
		if !ok {
			return "", nil, argIndex
		}
		return fmt.Sprintf("EXISTS (SELECT 1 FROM member_tags mt WHERE mt.member_id = m.id AND mt.tag_id = $%d)", argIndex), []interface{}{tagID}, argIndex + 1
	case models.GroupOperatorIn:
		// Member has any of the specified tags
		tagIDs, ok := cond.Value.([]interface{})
		if !ok {
			return "", nil, argIndex
		}
		placeholders := make([]string, len(tagIDs))
		args := make([]interface{}, len(tagIDs))
		for i, tagID := range tagIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex+i)
			args[i] = tagID
		}
		return fmt.Sprintf("EXISTS (SELECT 1 FROM member_tags mt WHERE mt.member_id = m.id AND mt.tag_id IN (%s))", strings.Join(placeholders, ",")), args, argIndex + len(tagIDs)
	default:
		return "", nil, argIndex
	}
}

// GetDynamicGroups gets all enabled dynamic groups
func (r *UserGroupRepository) GetDynamicGroups(ctx context.Context, tenantID string) ([]*models.UserGroup, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, description, type, conditions, member_count, is_enabled, last_sync_at, created_at, updated_at
		FROM %s.user_groups
		WHERE type = 'dynamic' AND is_enabled = true
		ORDER BY created_at ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get dynamic groups: %w", err)
	}
	defer rows.Close()

	groups := []*models.UserGroup{}
	for rows.Next() {
		group := &models.UserGroup{}
		var description *string
		var conditionsJSON []byte
		var lastSyncAt *time.Time

		err := rows.Scan(
			&group.ID, &group.Name, &description, &group.Type, &conditionsJSON,
			&group.MemberCount, &group.IsEnabled, &lastSyncAt,
			&group.CreatedAt, &group.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user group: %w", err)
		}

		if description != nil {
			group.Description = *description
		}
		if lastSyncAt != nil {
			group.LastSyncAt = lastSyncAt
		}
		if len(conditionsJSON) > 0 {
			if err := json.Unmarshal(conditionsJSON, &group.Conditions); err != nil {
				return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
			}
		}

		groups = append(groups, group)
	}

	return groups, nil
}


// CreateGroupActivity creates a group-exclusive activity
// Requirements 49.10: Set up group-exclusive activities
func (r *UserGroupRepository) CreateGroupActivity(ctx context.Context, tenantID string, activity *models.GroupActivity) error {
	if activity.ID == "" {
		activity.ID = uuid.New().String()
	}
	activity.CreatedAt = time.Now()
	activity.Status = "pending"

	// Determine status based on time
	now := time.Now()
	if now.After(activity.EndTime) {
		activity.Status = "ended"
	} else if now.After(activity.StartTime) {
		activity.Status = "active"
	}

	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.group_activities (id, group_id, activity_id, start_time, end_time, description, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		activity.ID, activity.GroupID, activity.ActivityID,
		activity.StartTime, activity.EndTime, nullString(activity.Description),
		activity.Status, activity.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create group activity: %w", err)
	}
	return nil
}

// GetGroupActivities gets activities for a group
func (r *UserGroupRepository) GetGroupActivities(ctx context.Context, tenantID, groupID string) ([]*models.GroupActivity, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT ga.id, ga.group_id, ug.name, ga.activity_id, ga.start_time, ga.end_time, ga.description, ga.status, ga.created_at
		FROM %s.group_activities ga
		JOIN %s.user_groups ug ON ga.group_id = ug.id
		WHERE ga.group_id = $1
		ORDER BY ga.created_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get group activities: %w", err)
	}
	defer rows.Close()

	activities := []*models.GroupActivity{}
	for rows.Next() {
		activity := &models.GroupActivity{}
		var description *string

		err := rows.Scan(
			&activity.ID, &activity.GroupID, &activity.GroupName, &activity.ActivityID,
			&activity.StartTime, &activity.EndTime, &description, &activity.Status, &activity.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group activity: %w", err)
		}

		if description != nil {
			activity.Description = *description
		}

		activities = append(activities, activity)
	}

	return activities, nil
}

// DeleteGroupActivity deletes a group activity
func (r *UserGroupRepository) DeleteGroupActivity(ctx context.Context, tenantID, activityID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.group_activities WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, activityID)
	if err != nil {
		return fmt.Errorf("failed to delete group activity: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errors.New("group activity not found")
	}
	return nil
}

// IsActivityExclusiveToGroup checks if an activity is exclusive to a group
func (r *UserGroupRepository) IsActivityExclusiveToGroup(ctx context.Context, tenantID, activityID string) (bool, string, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT ga.group_id FROM %s.group_activities ga
		WHERE ga.activity_id = $1 AND ga.status = 'active'
		LIMIT 1
	`, schema)

	var groupID string
	err := r.db.Pool().QueryRow(ctx, query, activityID).Scan(&groupID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, "", nil
		}
		return false, "", fmt.Errorf("failed to check activity exclusivity: %w", err)
	}
	return true, groupID, nil
}

// GetAllGroupMemberIDs gets all member IDs in a group
// Requirements 49.9: For sending messages to group
func (r *UserGroupRepository) GetAllGroupMemberIDs(ctx context.Context, tenantID, groupID string) ([]string, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT member_id FROM %s.group_members WHERE group_id = $1
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get group member IDs: %w", err)
	}
	defer rows.Close()

	memberIDs := []string{}
	for rows.Next() {
		var memberID string
		if err := rows.Scan(&memberID); err != nil {
			return nil, fmt.Errorf("failed to scan member ID: %w", err)
		}
		memberIDs = append(memberIDs, memberID)
	}

	return memberIDs, nil
}

// CreateSiteMessage creates a site message for a member
func (r *UserGroupRepository) CreateSiteMessage(ctx context.Context, tenantID string, msg *models.SiteMessage) error {
	schema := database.GetSchemaName(tenantID)
	
	if msg.ID == "" {
		msg.ID = uuid.New().String()
	}
	msg.CreatedAt = time.Now()

	extraDataJSON, _ := json.Marshal(msg.ExtraData)

	query := fmt.Sprintf(`
		INSERT INTO %s.site_messages (id, member_id, title, content, type, is_read, extra_data, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		msg.ID, msg.MemberID, msg.Title, msg.Content, msg.Type, msg.IsRead, extraDataJSON, msg.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create site message: %w", err)
	}
	return nil
}
