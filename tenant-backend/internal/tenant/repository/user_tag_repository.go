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
	ErrUserTagNotFound      = errors.New("user tag not found")
	ErrUserTagAlreadyExists = errors.New("user tag with this name already exists")
	ErrUserTagHasUsers      = errors.New("cannot delete tag that has associated users")
)

// UserTagRepository handles user tag database operations
type UserTagRepository struct {
	db *database.PostgresPool
}

// NewUserTagRepository creates a new UserTagRepository
func NewUserTagRepository(db *database.PostgresPool) *UserTagRepository {
	return &UserTagRepository{db: db}
}

// Create creates a new user tag
// Requirements 48.1: Create user tag with name, color, description
func (r *UserTagRepository) Create(ctx context.Context, tenantID string, tag *models.UserTag) error {
	if tag.ID == "" {
		tag.ID = uuid.New().String()
	}
	tag.CreatedAt = time.Now()
	tag.UpdatedAt = time.Now()
	tag.UserCount = 0

	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.user_tags (id, name, color, description, user_count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		tag.ID, tag.Name, nullString(tag.Color), nullString(tag.Description),
		tag.UserCount, tag.CreatedAt, tag.UpdatedAt,
	)
	if err != nil {
		if isUserTagUniqueViolation(err) {
			return ErrUserTagAlreadyExists
		}
		return fmt.Errorf("failed to create user tag: %w", err)
	}
	return nil
}

// isUserTagUniqueViolation checks if the error is a unique constraint violation
func isUserTagUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a user tag by ID
func (r *UserTagRepository) GetByID(ctx context.Context, tenantID, id string) (*models.UserTag, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, color, description, user_count, created_at, updated_at
		FROM %s.user_tags WHERE id = $1
	`, schema)

	tag := &models.UserTag{}
	var color, description *string

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&tag.ID, &tag.Name, &color, &description,
		&tag.UserCount, &tag.CreatedAt, &tag.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserTagNotFound
		}
		return nil, fmt.Errorf("failed to get user tag: %w", err)
	}

	if color != nil {
		tag.Color = *color
	}
	if description != nil {
		tag.Description = *description
	}

	return tag, nil
}

// Update updates a user tag
// Requirements 48.2: Update user tag information
func (r *UserTagRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateUserTagRequest) (*models.UserTag, error) {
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
	if req.Color != nil {
		updates = append(updates, fmt.Sprintf("color = $%d", argIndex))
		args = append(args, nullString(*req.Color))
		argIndex++
	}
	if req.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, nullString(*req.Description))
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.user_tags SET %s WHERE id = $%d",
		schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		if isUserTagUniqueViolation(err) {
			return nil, ErrUserTagAlreadyExists
		}
		return nil, fmt.Errorf("failed to update user tag: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrUserTagNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete deletes a user tag and removes all associations
// Requirements 48.3: Delete tag and remove all user associations
func (r *UserTagRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete all member-tag associations first
	deleteAssocQuery := fmt.Sprintf(`DELETE FROM %s.member_tags WHERE tag_id = $1`, schema)
	_, err = tx.Exec(ctx, deleteAssocQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete member-tag associations: %w", err)
	}

	// Delete auto-tag rules associated with this tag
	deleteRulesQuery := fmt.Sprintf(`DELETE FROM %s.auto_tag_rules WHERE tag_id = $1`, schema)
	_, err = tx.Exec(ctx, deleteRulesQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete auto-tag rules: %w", err)
	}

	// Delete the tag
	deleteTagQuery := fmt.Sprintf(`DELETE FROM %s.user_tags WHERE id = $1`, schema)
	result, err := tx.Exec(ctx, deleteTagQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete user tag: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrUserTagNotFound
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// List lists user tags with pagination and filtering
func (r *UserTagRepository) List(ctx context.Context, tenantID string, filter *models.UserTagFilter) (*models.UserTagListResponse, error) {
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

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.user_tags %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count user tags: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, name, color, description, user_count, created_at, updated_at
		FROM %s.user_tags %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list user tags: %w", err)
	}
	defer rows.Close()

	tags := []*models.UserTag{}
	for rows.Next() {
		tag := &models.UserTag{}
		var color, description *string

		err := rows.Scan(
			&tag.ID, &tag.Name, &color, &description,
			&tag.UserCount, &tag.CreatedAt, &tag.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user tag: %w", err)
		}

		if color != nil {
			tag.Color = *color
		}
		if description != nil {
			tag.Description = *description
		}

		tags = append(tags, tag)
	}

	return &models.UserTagListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    tags,
	}, nil
}

// ListAll lists all user tags (for dropdowns)
func (r *UserTagRepository) ListAll(ctx context.Context, tenantID string) ([]*models.UserTag, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, color, description, user_count, created_at, updated_at
		FROM %s.user_tags ORDER BY name ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list all user tags: %w", err)
	}
	defer rows.Close()

	tags := []*models.UserTag{}
	for rows.Next() {
		tag := &models.UserTag{}
		var color, description *string

		err := rows.Scan(
			&tag.ID, &tag.Name, &color, &description,
			&tag.UserCount, &tag.CreatedAt, &tag.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user tag: %w", err)
		}

		if color != nil {
			tag.Color = *color
		}
		if description != nil {
			tag.Description = *description
		}

		tags = append(tags, tag)
	}

	return tags, nil
}


// AddMemberTag adds a tag to a member
// Requirements 48.4: Add tags to a single user
func (r *UserTagRepository) AddMemberTag(ctx context.Context, tenantID, memberID, tagID string) error {
	schema := database.GetSchemaName(tenantID)

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert member-tag association (ignore if already exists)
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.member_tags (id, member_id, tag_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (member_id, tag_id) DO NOTHING
	`, schema)

	result, err := tx.Exec(ctx, insertQuery, uuid.New().String(), memberID, tagID, time.Now())
	if err != nil {
		return fmt.Errorf("failed to add member tag: %w", err)
	}

	// Update user count if a new association was created
	if result.RowsAffected() > 0 {
		updateCountQuery := fmt.Sprintf(`
			UPDATE %s.user_tags SET user_count = user_count + 1, updated_at = $1 WHERE id = $2
		`, schema)
		_, err = tx.Exec(ctx, updateCountQuery, time.Now(), tagID)
		if err != nil {
			return fmt.Errorf("failed to update tag user count: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// AddMemberTags adds multiple tags to a member
// Requirements 48.4: Add multiple tags to a single user
func (r *UserTagRepository) AddMemberTags(ctx context.Context, tenantID, memberID string, tagIDs []string) error {
	for _, tagID := range tagIDs {
		if err := r.AddMemberTag(ctx, tenantID, memberID, tagID); err != nil {
			return err
		}
	}
	return nil
}

// BatchAddMemberTags adds tags to multiple members
// Requirements 48.5: Batch add tags to multiple users
func (r *UserTagRepository) BatchAddMemberTags(ctx context.Context, tenantID string, memberIDs, tagIDs []string) error {
	for _, memberID := range memberIDs {
		for _, tagID := range tagIDs {
			if err := r.AddMemberTag(ctx, tenantID, memberID, tagID); err != nil {
				return err
			}
		}
	}
	return nil
}

// RemoveMemberTag removes a tag from a member
// Requirements 48.6: Remove tag from user
func (r *UserTagRepository) RemoveMemberTag(ctx context.Context, tenantID, memberID, tagID string) error {
	schema := database.GetSchemaName(tenantID)

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete member-tag association
	deleteQuery := fmt.Sprintf(`DELETE FROM %s.member_tags WHERE member_id = $1 AND tag_id = $2`, schema)
	result, err := tx.Exec(ctx, deleteQuery, memberID, tagID)
	if err != nil {
		return fmt.Errorf("failed to remove member tag: %w", err)
	}

	// Update user count if an association was deleted
	if result.RowsAffected() > 0 {
		updateCountQuery := fmt.Sprintf(`
			UPDATE %s.user_tags SET user_count = GREATEST(user_count - 1, 0), updated_at = $1 WHERE id = $2
		`, schema)
		_, err = tx.Exec(ctx, updateCountQuery, time.Now(), tagID)
		if err != nil {
			return fmt.Errorf("failed to update tag user count: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetMemberTags gets all tags for a member
func (r *UserTagRepository) GetMemberTags(ctx context.Context, tenantID, memberID string) ([]*models.MemberTag, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT mt.id, mt.member_id, mt.tag_id, ut.name, ut.color, mt.created_at
		FROM %s.member_tags mt
		JOIN %s.user_tags ut ON mt.tag_id = ut.id
		WHERE mt.member_id = $1
		ORDER BY mt.created_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, memberID)
	if err != nil {
		return nil, fmt.Errorf("failed to get member tags: %w", err)
	}
	defer rows.Close()

	tags := []*models.MemberTag{}
	for rows.Next() {
		tag := &models.MemberTag{}
		var color *string

		err := rows.Scan(&tag.ID, &tag.MemberID, &tag.TagID, &tag.TagName, &color, &tag.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan member tag: %w", err)
		}

		if color != nil {
			tag.TagColor = *color
		}

		tags = append(tags, tag)
	}

	return tags, nil
}

// ListMembersByTag lists members that have a specific tag
// Requirements 48.7: Filter users by tag
func (r *UserTagRepository) ListMembersByTag(ctx context.Context, tenantID string, filter *models.MembersByTagFilter) (*models.MemberListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT m.id) 
		FROM %s.members m
		JOIN %s.member_tags mt ON m.id = mt.member_id
		WHERE mt.tag_id = $1 AND m.status != 'removed'
	`, schema, schema)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, filter.TagID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count members by tag: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	query := fmt.Sprintf(`
		SELECT m.id, m.openid, m.unionid, m.nickname, m.avatar, m.phone, m.real_name,
			   m.gender, m.birthday, m.level, m.total_spent, m.order_count, m.promoter_id,
			   m.first_room_id, m.first_room_time, m.last_login_at, m.status, m.remark,
			   m.created_at, m.updated_at
		FROM %s.members m
		JOIN %s.member_tags mt ON m.id = mt.member_id
		WHERE mt.tag_id = $1 AND m.status != 'removed'
		ORDER BY m.created_at DESC
		LIMIT $2 OFFSET $3
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, filter.TagID, filter.PerPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list members by tag: %w", err)
	}
	defer rows.Close()

	members := []*models.Member{}
	for rows.Next() {
		member := &models.Member{}
		var (
			openID, unionID, avatar, phone, realName, promoterID *string
			firstRoomID, remark                                  *string
			birthday, firstRoomTime, lastLoginAt                 *time.Time
		)

		err := rows.Scan(
			&member.ID, &openID, &unionID, &member.Nickname, &avatar, &phone, &realName,
			&member.Gender, &birthday, &member.Level, &member.TotalSpent, &member.OrderCount, &promoterID,
			&firstRoomID, &firstRoomTime, &lastLoginAt, &member.Status, &remark,
			&member.CreatedAt, &member.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}

		if openID != nil {
			member.OpenID = *openID
		}
		if unionID != nil {
			member.UnionID = *unionID
		}
		if avatar != nil {
			member.Avatar = *avatar
		}
		if phone != nil {
			member.Phone = *phone
		}
		if realName != nil {
			member.RealName = *realName
		}
		if promoterID != nil {
			member.PromoterID = *promoterID
		}
		if firstRoomID != nil {
			member.FirstRoomID = *firstRoomID
		}
		if remark != nil {
			member.Remark = *remark
		}
		if birthday != nil {
			member.Birthday = birthday
		}
		if firstRoomTime != nil {
			member.FirstRoomTime = firstRoomTime
		}
		if lastLoginAt != nil {
			member.LastLoginAt = lastLoginAt
		}

		members = append(members, member)
	}

	return &models.MemberListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    members,
	}, nil
}

// GetStatistics gets user tag statistics
// Requirements 48.10: View tag statistics
func (r *UserTagRepository) GetStatistics(ctx context.Context, tenantID string) (*models.UserTagStatistics, error) {
	schema := database.GetSchemaName(tenantID)

	stats := &models.UserTagStatistics{}

	// Total tags
	countTagsQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_tags`, schema)
	r.db.Pool().QueryRow(ctx, countTagsQuery).Scan(&stats.TotalTags)

	// Total tagged users (distinct)
	countUsersQuery := fmt.Sprintf(`SELECT COUNT(DISTINCT member_id) FROM %s.member_tags`, schema)
	r.db.Pool().QueryRow(ctx, countUsersQuery).Scan(&stats.TotalTaggedUsers)

	// Tag distribution
	distributionQuery := fmt.Sprintf(`
		SELECT ut.id, ut.name, ut.color, ut.user_count
		FROM %s.user_tags ut
		ORDER BY ut.user_count DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, distributionQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag distribution: %w", err)
	}
	defer rows.Close()

	stats.TagDistribution = []models.TagDistribution{}
	for rows.Next() {
		dist := models.TagDistribution{}
		var color *string

		err := rows.Scan(&dist.TagID, &dist.TagName, &color, &dist.UserCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tag distribution: %w", err)
		}

		if color != nil {
			dist.TagColor = *color
		}

		stats.TagDistribution = append(stats.TagDistribution, dist)
	}

	return stats, nil
}


// CreateAutoTagRule creates a new auto-tag rule
// Requirements 48.8: Configure auto-tag rules
func (r *UserTagRepository) CreateAutoTagRule(ctx context.Context, tenantID string, rule *models.AutoTagRule) error {
	if rule.ID == "" {
		rule.ID = uuid.New().String()
	}
	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()
	rule.AffectedCount = 0

	schema := database.GetSchemaName(tenantID)

	// Convert conditions to JSON
	conditionsJSON, err := json.Marshal(rule.Conditions)
	if err != nil {
		return fmt.Errorf("failed to marshal conditions: %w", err)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.auto_tag_rules (id, name, tag_id, conditions, is_enabled, affected_count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err = r.db.Pool().Exec(ctx, query,
		rule.ID, rule.Name, rule.TagID, conditionsJSON, rule.IsEnabled,
		rule.AffectedCount, rule.CreatedAt, rule.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create auto-tag rule: %w", err)
	}
	return nil
}

// GetAutoTagRuleByID gets an auto-tag rule by ID
func (r *UserTagRepository) GetAutoTagRuleByID(ctx context.Context, tenantID, id string) (*models.AutoTagRule, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT r.id, r.name, r.tag_id, t.name, t.color, r.conditions, r.is_enabled, 
		       r.last_run_at, r.affected_count, r.created_at, r.updated_at
		FROM %s.auto_tag_rules r
		JOIN %s.user_tags t ON r.tag_id = t.id
		WHERE r.id = $1
	`, schema, schema)

	rule := &models.AutoTagRule{}
	var conditionsJSON []byte
	var tagColor *string
	var lastRunAt *time.Time

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&rule.ID, &rule.Name, &rule.TagID, &rule.TagName, &tagColor, &conditionsJSON,
		&rule.IsEnabled, &lastRunAt, &rule.AffectedCount, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("auto-tag rule not found")
		}
		return nil, fmt.Errorf("failed to get auto-tag rule: %w", err)
	}

	if tagColor != nil {
		rule.TagColor = *tagColor
	}
	if lastRunAt != nil {
		rule.LastRunAt = lastRunAt
	}

	// Parse conditions JSON
	if err := json.Unmarshal(conditionsJSON, &rule.Conditions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
	}

	return rule, nil
}

// UpdateAutoTagRule updates an auto-tag rule
func (r *UserTagRepository) UpdateAutoTagRule(ctx context.Context, tenantID, id string, req *models.UpdateAutoTagRuleRequest) (*models.AutoTagRule, error) {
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
	if req.TagID != nil {
		updates = append(updates, fmt.Sprintf("tag_id = $%d", argIndex))
		args = append(args, *req.TagID)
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
		return r.GetAutoTagRuleByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.auto_tag_rules SET %s WHERE id = $%d",
		schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update auto-tag rule: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, errors.New("auto-tag rule not found")
	}

	return r.GetAutoTagRuleByID(ctx, tenantID, id)
}

// DeleteAutoTagRule deletes an auto-tag rule
func (r *UserTagRepository) DeleteAutoTagRule(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.auto_tag_rules WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete auto-tag rule: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errors.New("auto-tag rule not found")
	}
	return nil
}

// ListAutoTagRules lists auto-tag rules with pagination
func (r *UserTagRepository) ListAutoTagRules(ctx context.Context, tenantID string, filter *models.AutoTagRuleFilter) (*models.AutoTagRuleListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.TagID != "" {
		conditions = append(conditions, fmt.Sprintf("r.tag_id = $%d", argIndex))
		args = append(args, filter.TagID)
		argIndex++
	}
	if filter.IsEnabled != nil {
		conditions = append(conditions, fmt.Sprintf("r.is_enabled = $%d", argIndex))
		args = append(args, *filter.IsEnabled)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.auto_tag_rules r %s
	`, schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count auto-tag rules: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT r.id, r.name, r.tag_id, t.name, t.color, r.conditions, r.is_enabled,
		       r.last_run_at, r.affected_count, r.created_at, r.updated_at
		FROM %s.auto_tag_rules r
		JOIN %s.user_tags t ON r.tag_id = t.id
		%s
		ORDER BY r.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list auto-tag rules: %w", err)
	}
	defer rows.Close()

	rules := []*models.AutoTagRule{}
	for rows.Next() {
		rule := &models.AutoTagRule{}
		var conditionsJSON []byte
		var tagColor *string
		var lastRunAt *time.Time

		err := rows.Scan(
			&rule.ID, &rule.Name, &rule.TagID, &rule.TagName, &tagColor, &conditionsJSON,
			&rule.IsEnabled, &lastRunAt, &rule.AffectedCount, &rule.CreatedAt, &rule.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan auto-tag rule: %w", err)
		}

		if tagColor != nil {
			rule.TagColor = *tagColor
		}
		if lastRunAt != nil {
			rule.LastRunAt = lastRunAt
		}

		// Parse conditions JSON
		if err := json.Unmarshal(conditionsJSON, &rule.Conditions); err != nil {
			return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
		}

		rules = append(rules, rule)
	}

	return &models.AutoTagRuleListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    rules,
	}, nil
}

// ExecuteAutoTagRule executes an auto-tag rule and applies tags to matching members
// Requirements 48.9: Automatically add tags when users meet conditions
func (r *UserTagRepository) ExecuteAutoTagRule(ctx context.Context, tenantID string, rule *models.AutoTagRule) (int64, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause based on conditions
	conditions := []string{"m.status != 'removed'"}
	args := []interface{}{}
	argIndex := 1

	for _, cond := range rule.Conditions {
		var column string
		switch cond.Type {
		case models.AutoTagConditionTotalSpent:
			column = "m.total_spent"
		case models.AutoTagConditionOrderCount:
			column = "m.order_count"
		case models.AutoTagConditionRegisterDays:
			column = fmt.Sprintf("EXTRACT(DAY FROM NOW() - m.created_at)")
		case models.AutoTagConditionLastActive:
			column = fmt.Sprintf("EXTRACT(DAY FROM NOW() - COALESCE(m.last_login_at, m.created_at))")
		default:
			continue
		}

		var op string
		switch cond.Operator {
		case models.AutoTagOperatorGT:
			op = ">"
		case models.AutoTagOperatorGTE:
			op = ">="
		case models.AutoTagOperatorLT:
			op = "<"
		case models.AutoTagOperatorLTE:
			op = "<="
		case models.AutoTagOperatorEQ:
			op = "="
		default:
			continue
		}

		conditions = append(conditions, fmt.Sprintf("%s %s $%d", column, op, argIndex))
		args = append(args, cond.Value)
		argIndex++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Find members matching conditions who don't already have the tag
	selectQuery := fmt.Sprintf(`
		SELECT m.id FROM %s.members m
		WHERE %s
		AND NOT EXISTS (
			SELECT 1 FROM %s.member_tags mt WHERE mt.member_id = m.id AND mt.tag_id = $%d
		)
	`, schema, whereClause, schema, argIndex)
	args = append(args, rule.TagID)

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

	if len(memberIDs) == 0 {
		// Update last run time even if no members matched
		updateQuery := fmt.Sprintf(`
			UPDATE %s.auto_tag_rules SET last_run_at = $1, updated_at = $1 WHERE id = $2
		`, schema)
		_, err = tx.Exec(ctx, updateQuery, time.Now(), rule.ID)
		if err != nil {
			return 0, fmt.Errorf("failed to update rule last run time: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return 0, fmt.Errorf("failed to commit transaction: %w", err)
		}
		return 0, nil
	}

	// Insert member-tag associations
	now := time.Now()
	for _, memberID := range memberIDs {
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.member_tags (id, member_id, tag_id, created_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (member_id, tag_id) DO NOTHING
		`, schema)
		_, err = tx.Exec(ctx, insertQuery, uuid.New().String(), memberID, rule.TagID, now)
		if err != nil {
			return 0, fmt.Errorf("failed to add member tag: %w", err)
		}
	}

	// Update tag user count
	updateTagQuery := fmt.Sprintf(`
		UPDATE %s.user_tags SET user_count = user_count + $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err = tx.Exec(ctx, updateTagQuery, len(memberIDs), now, rule.TagID)
	if err != nil {
		return 0, fmt.Errorf("failed to update tag user count: %w", err)
	}

	// Update rule last run time and affected count
	updateRuleQuery := fmt.Sprintf(`
		UPDATE %s.auto_tag_rules SET last_run_at = $1, affected_count = affected_count + $2, updated_at = $1 WHERE id = $3
	`, schema)
	_, err = tx.Exec(ctx, updateRuleQuery, now, len(memberIDs), rule.ID)
	if err != nil {
		return 0, fmt.Errorf("failed to update rule: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return int64(len(memberIDs)), nil
}

// GetEnabledAutoTagRules gets all enabled auto-tag rules
func (r *UserTagRepository) GetEnabledAutoTagRules(ctx context.Context, tenantID string) ([]*models.AutoTagRule, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT r.id, r.name, r.tag_id, t.name, t.color, r.conditions, r.is_enabled,
		       r.last_run_at, r.affected_count, r.created_at, r.updated_at
		FROM %s.auto_tag_rules r
		JOIN %s.user_tags t ON r.tag_id = t.id
		WHERE r.is_enabled = true
		ORDER BY r.created_at ASC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get enabled auto-tag rules: %w", err)
	}
	defer rows.Close()

	rules := []*models.AutoTagRule{}
	for rows.Next() {
		rule := &models.AutoTagRule{}
		var conditionsJSON []byte
		var tagColor *string
		var lastRunAt *time.Time

		err := rows.Scan(
			&rule.ID, &rule.Name, &rule.TagID, &rule.TagName, &tagColor, &conditionsJSON,
			&rule.IsEnabled, &lastRunAt, &rule.AffectedCount, &rule.CreatedAt, &rule.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan auto-tag rule: %w", err)
		}

		if tagColor != nil {
			rule.TagColor = *tagColor
		}
		if lastRunAt != nil {
			rule.LastRunAt = lastRunAt
		}

		// Parse conditions JSON
		if err := json.Unmarshal(conditionsJSON, &rule.Conditions); err != nil {
			return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
		}

		rules = append(rules, rule)
	}

	return rules, nil
}
