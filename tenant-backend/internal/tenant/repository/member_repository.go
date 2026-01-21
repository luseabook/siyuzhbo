package repository

import (
	"context"
	"database/sql"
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
	ErrMemberNotFound      = errors.New("member not found")
	ErrMemberAlreadyExists = errors.New("member with this phone already exists")
	ErrMemberRemoved       = errors.New("member has been removed")
)

// MemberRepository handles member database operations
type MemberRepository struct {
	db *database.PostgresPool
}

// NewMemberRepository creates a new MemberRepository
func NewMemberRepository(db *database.PostgresPool) *MemberRepository {
	return &MemberRepository{db: db}
}

// Create creates a new member
// Requirements 25.4: Manual member creation
func (r *MemberRepository) Create(ctx context.Context, tenantID string, member *models.Member) error {
	if member.ID == "" {
		member.ID = uuid.New().String()
	}
	member.CreatedAt = time.Now()
	member.UpdatedAt = time.Now()
	if member.Level == "" {
		member.Level = models.MemberLevelNormal
	}
	if member.Status == "" {
		member.Status = "active"
	}

	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.members (
			id, openid, unionid, nickname, avatar, phone, real_name, gender,
			birthday, level, total_spent, order_count, promoter_id,
			first_room_id, first_room_time, last_login_at, status, remark,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, $20
		)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		member.ID, nullString(member.OpenID), nullString(member.UnionID),
		member.Nickname, nullString(member.Avatar), nullString(member.Phone),
		nullString(member.RealName), member.Gender,
		nullTime(member.Birthday), member.Level, member.TotalSpent, member.OrderCount,
		nullString(member.PromoterID),
		nullString(member.FirstRoomID), nullTime(member.FirstRoomTime),
		nullTime(member.LastLoginAt), member.Status, nullString(member.Remark),
		member.CreatedAt, member.UpdatedAt,
	)
	if err != nil {
		if isMemberUniqueViolation(err) {
			return ErrMemberAlreadyExists
		}
		return fmt.Errorf("failed to create member: %w", err)
	}
	return nil
}

// nullTime returns sql.NullTime for nil time pointers
func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

// isMemberUniqueViolation checks if the error is a unique constraint violation
func isMemberUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a member by ID
// Requirements 25.3: View member details
func (r *MemberRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Member, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT m.id, m.openid, m.unionid, m.nickname, m.avatar, m.phone, m.real_name,
			   m.gender, m.birthday, m.level, m.total_spent, m.order_count, m.promoter_id,
			   m.first_room_id, m.first_room_time, m.last_login_at, m.status, m.remark,
			   m.created_at, m.updated_at,
			   p.name as promoter_name
		FROM %s.members m
		LEFT JOIN %s.promoters p ON m.promoter_id = p.id
		WHERE m.id = $1
	`, schema, schema)

	member := &models.Member{}
	var (
		openID, unionID, avatar, phone, realName, promoterID sql.NullString
		firstRoomID, remark, promoterName                    sql.NullString
		birthday, firstRoomTime, lastLoginAt                 sql.NullTime
	)

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&member.ID, &openID, &unionID, &member.Nickname, &avatar, &phone, &realName,
		&member.Gender, &birthday, &member.Level, &member.TotalSpent, &member.OrderCount, &promoterID,
		&firstRoomID, &firstRoomTime, &lastLoginAt, &member.Status, &remark,
		&member.CreatedAt, &member.UpdatedAt,
		&promoterName,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, fmt.Errorf("failed to get member: %w", err)
	}

	// Set nullable fields
	if openID.Valid {
		member.OpenID = openID.String
	}
	if unionID.Valid {
		member.UnionID = unionID.String
	}
	if avatar.Valid {
		member.Avatar = avatar.String
	}
	if phone.Valid {
		member.Phone = phone.String
	}
	if realName.Valid {
		member.RealName = realName.String
	}
	if promoterID.Valid {
		member.PromoterID = promoterID.String
	}
	if firstRoomID.Valid {
		member.FirstRoomID = firstRoomID.String
	}
	if remark.Valid {
		member.Remark = remark.String
	}
	if promoterName.Valid {
		member.PromoterName = promoterName.String
	}
	if birthday.Valid {
		member.Birthday = &birthday.Time
	}
	if firstRoomTime.Valid {
		member.FirstRoomTime = &firstRoomTime.Time
	}
	if lastLoginAt.Valid {
		member.LastLoginAt = &lastLoginAt.Time
	}

	return member, nil
}

// Update updates a member
// Requirements 25.6: Update member information
func (r *MemberRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateMemberRequest) (*models.Member, error) {
	schema := database.GetSchemaName(tenantID)

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Nickname != nil {
		updates = append(updates, fmt.Sprintf("nickname = $%d", argIndex))
		args = append(args, *req.Nickname)
		argIndex++
	}
	if req.Phone != nil {
		updates = append(updates, fmt.Sprintf("phone = $%d", argIndex))
		args = append(args, nullString(*req.Phone))
		argIndex++
	}
	if req.RealName != nil {
		updates = append(updates, fmt.Sprintf("real_name = $%d", argIndex))
		args = append(args, nullString(*req.RealName))
		argIndex++
	}
	if req.Gender != nil {
		updates = append(updates, fmt.Sprintf("gender = $%d", argIndex))
		args = append(args, *req.Gender)
		argIndex++
	}
	if req.Birthday != nil {
		updates = append(updates, fmt.Sprintf("birthday = $%d", argIndex))
		args = append(args, nullTime(req.Birthday))
		argIndex++
	}
	if req.PromoterID != nil {
		updates = append(updates, fmt.Sprintf("promoter_id = $%d", argIndex))
		args = append(args, nullString(*req.PromoterID))
		argIndex++
	}
	if req.Remark != nil {
		updates = append(updates, fmt.Sprintf("remark = $%d", argIndex))
		args = append(args, nullString(*req.Remark))
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.members SET %s WHERE id = $%d AND status != 'removed'",
		schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		if isMemberUniqueViolation(err) {
			return nil, ErrMemberAlreadyExists
		}
		return nil, fmt.Errorf("failed to update member: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrMemberNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Remove marks a member as removed
// Requirements 25.7: Remove member (soft delete)
func (r *MemberRepository) Remove(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.members SET status = 'removed', updated_at = $1 WHERE id = $2 AND status != 'removed'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// List lists members with pagination and filtering
// Requirements 25.1, 25.2: Member list with filtering and search
func (r *MemberRepository) List(ctx context.Context, tenantID string, filter *models.MemberFilter) (*models.MemberListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	// Default to active members
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("m.status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	} else {
		conditions = append(conditions, "m.status != 'removed'")
	}

	// Member ID exact search (精确匹配会员ID)
	// Requirements 3.2: 会员ID搜索精确匹配
	if filter.MemberID != "" {
		conditions = append(conditions, fmt.Sprintf("m.id::text = $%d", argIndex))
		args = append(args, filter.MemberID)
		argIndex++
	}

	// Keyword search (nickname, ID, phone)
	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("(m.nickname ILIKE $%d OR m.id::text ILIKE $%d OR m.phone ILIKE $%d)", argIndex, argIndex, argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}

	if filter.Level != "" {
		conditions = append(conditions, fmt.Sprintf("m.level = $%d", argIndex))
		args = append(args, filter.Level)
		argIndex++
	}

	if filter.PromoterID != "" {
		conditions = append(conditions, fmt.Sprintf("m.promoter_id = $%d", argIndex))
		args = append(args, filter.PromoterID)
		argIndex++
	}

	if filter.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("m.created_at >= $%d", argIndex))
		args = append(args, *filter.StartDate)
		argIndex++
	}

	if filter.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("m.created_at <= $%d", argIndex))
		args = append(args, *filter.EndDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.members m %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count members: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT m.id, m.openid, m.unionid, m.nickname, m.avatar, m.phone, m.real_name,
			   m.gender, m.birthday, m.level, m.total_spent, m.order_count, m.promoter_id,
			   m.first_room_id, m.first_room_time, m.last_login_at, m.status, m.remark,
			   m.created_at, m.updated_at,
			   p.name as promoter_name
		FROM %s.members m
		LEFT JOIN %s.promoters p ON m.promoter_id = p.id
		%s
		ORDER BY m.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list members: %w", err)
	}
	defer rows.Close()

	members := []*models.Member{}
	for rows.Next() {
		member := &models.Member{}
		var (
			openID, unionID, avatar, phone, realName, promoterID sql.NullString
			firstRoomID, remark, promoterName                    sql.NullString
			birthday, firstRoomTime, lastLoginAt                 sql.NullTime
		)

		err := rows.Scan(
			&member.ID, &openID, &unionID, &member.Nickname, &avatar, &phone, &realName,
			&member.Gender, &birthday, &member.Level, &member.TotalSpent, &member.OrderCount, &promoterID,
			&firstRoomID, &firstRoomTime, &lastLoginAt, &member.Status, &remark,
			&member.CreatedAt, &member.UpdatedAt,
			&promoterName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}

		// Set nullable fields
		if openID.Valid {
			member.OpenID = openID.String
		}
		if unionID.Valid {
			member.UnionID = unionID.String
		}
		if avatar.Valid {
			member.Avatar = avatar.String
		}
		if phone.Valid {
			member.Phone = phone.String
		}
		if realName.Valid {
			member.RealName = realName.String
		}
		if promoterID.Valid {
			member.PromoterID = promoterID.String
		}
		if firstRoomID.Valid {
			member.FirstRoomID = firstRoomID.String
		}
		if remark.Valid {
			member.Remark = remark.String
		}
		if promoterName.Valid {
			member.PromoterName = promoterName.String
		}
		if birthday.Valid {
			member.Birthday = &birthday.Time
		}
		if firstRoomTime.Valid {
			member.FirstRoomTime = &firstRoomTime.Time
		}
		if lastLoginAt.Valid {
			member.LastLoginAt = &lastLoginAt.Time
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

// UpdateLevel updates member level
// Requirements 25.8: Member level calculation
func (r *MemberRepository) UpdateLevel(ctx context.Context, tenantID, id string, level models.MemberLevel) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.members SET level = $1, updated_at = $2 WHERE id = $3 AND status != 'removed'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, level, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update member level: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// UpdatePoints updates member points balance
func (r *MemberRepository) UpdatePoints(ctx context.Context, tenantID, id string, points int) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.members SET points = $1, updated_at = $2 WHERE id = $3 AND status != 'removed'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, points, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update member points: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// UpdateSpentAndOrders updates member's total spent and order count
func (r *MemberRepository) UpdateSpentAndOrders(ctx context.Context, tenantID, id string, spentDelta float64, orderDelta int) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.members 
		SET total_spent = total_spent + $1, order_count = order_count + $2, updated_at = $3 
		WHERE id = $4 AND status != 'removed'
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, spentDelta, orderDelta, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update member spent: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// GetByPhone gets a member by phone number
func (r *MemberRepository) GetByPhone(ctx context.Context, tenantID, phone string) (*models.Member, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id FROM %s.members WHERE phone = $1 AND status != 'removed'
	`, schema)

	var id string
	err := r.db.Pool().QueryRow(ctx, query, phone).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, fmt.Errorf("failed to get member by phone: %w", err)
	}

	return r.GetByID(ctx, tenantID, id)
}

// GetByOpenID gets a member by OpenID
func (r *MemberRepository) GetByOpenID(ctx context.Context, tenantID, openID string) (*models.Member, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id FROM %s.members WHERE openid = $1 AND status != 'removed'
	`, schema)

	var id string
	err := r.db.Pool().QueryRow(ctx, query, openID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, fmt.Errorf("failed to get member by openid: %w", err)
	}

	return r.GetByID(ctx, tenantID, id)
}

// GetStatistics gets member statistics
func (r *MemberRepository) GetStatistics(ctx context.Context, tenantID string) (*models.MemberStatistics, error) {
	schema := database.GetSchemaName(tenantID)
	
	stats := &models.MemberStatistics{}
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekStart := todayStart.AddDate(0, 0, -int(now.Weekday()))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	thirtyDaysAgo := now.AddDate(0, 0, -30)

	// Total members
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE status != 'removed'`, schema)
	r.db.Pool().QueryRow(ctx, query).Scan(&stats.TotalMembers)

	// New today
	query = fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE status != 'removed' AND created_at >= $1`, schema)
	r.db.Pool().QueryRow(ctx, query, todayStart).Scan(&stats.NewToday)

	// New this week
	r.db.Pool().QueryRow(ctx, query, weekStart).Scan(&stats.NewThisWeek)

	// New this month
	r.db.Pool().QueryRow(ctx, query, monthStart).Scan(&stats.NewThisMonth)

	// Active members (with orders in last 30 days)
	query = fmt.Sprintf(`
		SELECT COUNT(DISTINCT m.id) FROM %s.members m
		INNER JOIN %s.orders o ON m.id = o.member_id
		WHERE m.status != 'removed' AND o.created_at >= $1
	`, schema, schema)
	r.db.Pool().QueryRow(ctx, query, thirtyDaysAgo).Scan(&stats.ActiveMembers)

	// Total and average spent
	query = fmt.Sprintf(`SELECT COALESCE(SUM(total_spent), 0), COALESCE(AVG(total_spent), 0) FROM %s.members WHERE status != 'removed'`, schema)
	r.db.Pool().QueryRow(ctx, query).Scan(&stats.TotalSpent, &stats.AverageSpent)

	return stats, nil
}

// AddBalance adds balance to a member's account
func (r *MemberRepository) AddBalance(ctx context.Context, tenantID, memberID string, amount float64) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.members 
		SET balance = COALESCE(balance, 0) + $1, updated_at = $2 
		WHERE id = $3
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, amount, time.Now(), memberID)
	if err != nil {
		return fmt.Errorf("failed to add balance: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// AddPoints adds points to a member's account
func (r *MemberRepository) AddPoints(ctx context.Context, tenantID, memberID string, points int) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.members 
		SET points = COALESCE(points, 0) + $1, updated_at = $2 
		WHERE id = $3
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, points, time.Now(), memberID)
	if err != nil {
		return fmt.Errorf("failed to add points: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrMemberNotFound
	}
	return nil
}
