package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// WatchRewardRepository handles watch reward data operations
type WatchRewardRepository struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewWatchRewardRepository creates a new watch reward repository
func NewWatchRewardRepository(db *database.PostgresPool, log *logger.Logger) *WatchRewardRepository {
	return &WatchRewardRepository{db: db, log: log}
}

// Create creates a new watch reward
func (r *WatchRewardRepository) Create(ctx context.Context, schema string, reward *models.WatchReward) error {
	reward.ID = uuid.New().String()
	reward.CreatedAt = time.Now()
	reward.UpdatedAt = time.Now()

	levelRewardsJSON, err := json.Marshal(reward.LevelRewards)
	if err != nil {
		return fmt.Errorf("failed to marshal level rewards: %w", err)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.watch_rewards (
			id, room_id, name, type, status, start_time, end_time,
			watch_duration, auto_claim, auto_claim_delay, total_budget,
			used_budget, max_participants, participants, level_rewards,
			coupon_id, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`, schema)

	var couponID *string
	if reward.CouponID != "" {
		couponID = &reward.CouponID
	}

	_, err = r.db.Pool().Exec(ctx, query,
		reward.ID, reward.RoomID, reward.Name, reward.Type, reward.Status,
		reward.StartTime, reward.EndTime, reward.WatchDuration, reward.AutoClaim,
		reward.AutoClaimDelay, reward.TotalBudget, reward.UsedBudget,
		reward.MaxParticipants, reward.Participants, levelRewardsJSON,
		couponID, reward.CreatedAt, reward.UpdatedAt,
	)
	return err
}

// GetByID retrieves a watch reward by ID
func (r *WatchRewardRepository) GetByID(ctx context.Context, schema, id string) (*models.WatchReward, error) {
	query := fmt.Sprintf(`
		SELECT id, room_id, name, type, status, start_time, end_time,
			watch_duration, auto_claim, auto_claim_delay, total_budget,
			used_budget, max_participants, participants, level_rewards,
			coupon_id, created_at, updated_at
		FROM %s.watch_rewards WHERE id = $1
	`, schema)

	var reward models.WatchReward
	var levelRewardsJSON []byte
	var couponID *string

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&reward.ID, &reward.RoomID, &reward.Name, &reward.Type, &reward.Status,
		&reward.StartTime, &reward.EndTime, &reward.WatchDuration, &reward.AutoClaim,
		&reward.AutoClaimDelay, &reward.TotalBudget, &reward.UsedBudget,
		&reward.MaxParticipants, &reward.Participants, &levelRewardsJSON,
		&couponID, &reward.CreatedAt, &reward.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if couponID != nil {
		reward.CouponID = *couponID
	}

	if err := json.Unmarshal(levelRewardsJSON, &reward.LevelRewards); err != nil {
		return nil, fmt.Errorf("failed to unmarshal level rewards: %w", err)
	}

	return &reward, nil
}

// GetByRoomID retrieves active watch rewards for a room
func (r *WatchRewardRepository) GetByRoomID(ctx context.Context, schema, roomID string) ([]*models.WatchReward, error) {
	query := fmt.Sprintf(`
		SELECT id, room_id, name, type, status, start_time, end_time,
			watch_duration, auto_claim, auto_claim_delay, total_budget,
			used_budget, max_participants, participants, level_rewards,
			coupon_id, created_at, updated_at
		FROM %s.watch_rewards 
		WHERE room_id = $1 AND status = 'active'
		ORDER BY created_at DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []*models.WatchReward
	for rows.Next() {
		var reward models.WatchReward
		var levelRewardsJSON []byte
		var couponID *string

		if err := rows.Scan(
			&reward.ID, &reward.RoomID, &reward.Name, &reward.Type, &reward.Status,
			&reward.StartTime, &reward.EndTime, &reward.WatchDuration, &reward.AutoClaim,
			&reward.AutoClaimDelay, &reward.TotalBudget, &reward.UsedBudget,
			&reward.MaxParticipants, &reward.Participants, &levelRewardsJSON,
			&couponID, &reward.CreatedAt, &reward.UpdatedAt,
		); err != nil {
			return nil, err
		}

		if couponID != nil {
			reward.CouponID = *couponID
		}

		if err := json.Unmarshal(levelRewardsJSON, &reward.LevelRewards); err != nil {
			return nil, fmt.Errorf("failed to unmarshal level rewards: %w", err)
		}

		rewards = append(rewards, &reward)
	}

	return rewards, nil
}


// List retrieves watch rewards with filtering and pagination
func (r *WatchRewardRepository) List(ctx context.Context, schema string, filter *models.WatchRewardFilter) (*models.WatchRewardListResponse, error) {
	// Build WHERE clause
	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if filter.RoomID != "" {
		where += fmt.Sprintf(" AND room_id = $%d", argIndex)
		args = append(args, filter.RoomID)
		argIndex++
	}
	if filter.Status != "" {
		where += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Type != "" {
		where += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, filter.Type)
		argIndex++
	}
	if filter.StartDate != nil {
		where += fmt.Sprintf(" AND start_time >= $%d", argIndex)
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != nil {
		where += fmt.Sprintf(" AND end_time <= $%d", argIndex)
		args = append(args, filter.EndDate)
		argIndex++
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.watch_rewards %s", schema, where)
	var total int64
	if err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, err
	}

	// Pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	// Query with pagination
	query := fmt.Sprintf(`
		SELECT id, room_id, name, type, status, start_time, end_time,
			watch_duration, auto_claim, auto_claim_delay, total_budget,
			used_budget, max_participants, participants, level_rewards,
			coupon_id, created_at, updated_at
		FROM %s.watch_rewards %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, where, argIndex, argIndex+1)
	args = append(args, perPage, offset)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []*models.WatchReward
	for rows.Next() {
		var reward models.WatchReward
		var levelRewardsJSON []byte
		var couponID *string

		if err := rows.Scan(
			&reward.ID, &reward.RoomID, &reward.Name, &reward.Type, &reward.Status,
			&reward.StartTime, &reward.EndTime, &reward.WatchDuration, &reward.AutoClaim,
			&reward.AutoClaimDelay, &reward.TotalBudget, &reward.UsedBudget,
			&reward.MaxParticipants, &reward.Participants, &levelRewardsJSON,
			&couponID, &reward.CreatedAt, &reward.UpdatedAt,
		); err != nil {
			return nil, err
		}

		if couponID != nil {
			reward.CouponID = *couponID
		}

		if err := json.Unmarshal(levelRewardsJSON, &reward.LevelRewards); err != nil {
			return nil, fmt.Errorf("failed to unmarshal level rewards: %w", err)
		}

		rewards = append(rewards, &reward)
	}

	return &models.WatchRewardListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    rewards,
	}, nil
}

// Update updates a watch reward
func (r *WatchRewardRepository) Update(ctx context.Context, schema string, reward *models.WatchReward) error {
	reward.UpdatedAt = time.Now()

	levelRewardsJSON, err := json.Marshal(reward.LevelRewards)
	if err != nil {
		return fmt.Errorf("failed to marshal level rewards: %w", err)
	}

	query := fmt.Sprintf(`
		UPDATE %s.watch_rewards SET
			name = $1, status = $2, start_time = $3, end_time = $4,
			watch_duration = $5, auto_claim = $6, auto_claim_delay = $7,
			total_budget = $8, used_budget = $9, max_participants = $10,
			participants = $11, level_rewards = $12, updated_at = $13
		WHERE id = $14
	`, schema)

	_, err = r.db.Pool().Exec(ctx, query,
		reward.Name, reward.Status, reward.StartTime, reward.EndTime,
		reward.WatchDuration, reward.AutoClaim, reward.AutoClaimDelay,
		reward.TotalBudget, reward.UsedBudget, reward.MaxParticipants,
		reward.Participants, levelRewardsJSON, reward.UpdatedAt, reward.ID,
	)
	return err
}

// Delete deletes a watch reward
func (r *WatchRewardRepository) Delete(ctx context.Context, schema, id string) error {
	query := fmt.Sprintf("DELETE FROM %s.watch_rewards WHERE id = $1", schema)
	_, err := r.db.Pool().Exec(ctx, query, id)
	return err
}

// IncrementParticipants increments the participants count
func (r *WatchRewardRepository) IncrementParticipants(ctx context.Context, schema, id string) error {
	query := fmt.Sprintf(`
		UPDATE %s.watch_rewards SET participants = participants + 1, updated_at = $1
		WHERE id = $2
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	return err
}

// IncrementUsedBudget increments the used budget
func (r *WatchRewardRepository) IncrementUsedBudget(ctx context.Context, schema, id string, amount float64) error {
	query := fmt.Sprintf(`
		UPDATE %s.watch_rewards SET used_budget = used_budget + $1, updated_at = $2
		WHERE id = $3 AND used_budget + $1 <= total_budget
	`, schema)
	result, err := r.db.Pool().Exec(ctx, query, amount, time.Now(), id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("reward budget exhausted or not found")
	}
	return nil
}

// CreateRecord creates a new watch reward record
func (r *WatchRewardRepository) CreateRecord(ctx context.Context, schema string, record *models.WatchRewardRecord) error {
	record.ID = uuid.New().String()
	record.CreatedAt = time.Now()
	record.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.watch_reward_records (
			id, reward_id, room_id, member_id, watch_duration, amount,
			status, joined_at, eligible_at, claimed_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		record.ID, record.RewardID, record.RoomID, record.MemberID,
		record.WatchDuration, record.Amount, record.Status, record.JoinedAt,
		record.EligibleAt, record.ClaimedAt, record.CreatedAt, record.UpdatedAt,
	)
	return err
}

// GetRecordByMemberAndReward retrieves a record by member and reward ID
func (r *WatchRewardRepository) GetRecordByMemberAndReward(ctx context.Context, schema, memberID, rewardID string) (*models.WatchRewardRecord, error) {
	query := fmt.Sprintf(`
		SELECT r.id, r.reward_id, r.room_id, r.member_id, r.watch_duration, r.amount,
			r.status, r.joined_at, r.eligible_at, r.claimed_at, r.created_at, r.updated_at,
			COALESCE(m.nickname, '') as member_name, COALESCE(m.avatar, '') as member_avatar,
			COALESCE(m.level, '') as member_level
		FROM %s.watch_reward_records r
		LEFT JOIN %s.members m ON r.member_id = m.id
		WHERE r.member_id = $1 AND r.reward_id = $2
	`, schema, schema)

	var record models.WatchRewardRecord
	err := r.db.Pool().QueryRow(ctx, query, memberID, rewardID).Scan(
		&record.ID, &record.RewardID, &record.RoomID, &record.MemberID,
		&record.WatchDuration, &record.Amount, &record.Status, &record.JoinedAt,
		&record.EligibleAt, &record.ClaimedAt, &record.CreatedAt, &record.UpdatedAt,
		&record.MemberName, &record.MemberAvatar, &record.MemberLevel,
	)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// UpdateRecord updates a watch reward record
func (r *WatchRewardRepository) UpdateRecord(ctx context.Context, schema string, record *models.WatchRewardRecord) error {
	record.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.watch_reward_records SET
			watch_duration = $1, amount = $2, status = $3,
			eligible_at = $4, claimed_at = $5, updated_at = $6
		WHERE id = $7
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		record.WatchDuration, record.Amount, record.Status,
		record.EligibleAt, record.ClaimedAt, record.UpdatedAt, record.ID,
	)
	return err
}

// ListRecords retrieves watch reward records with filtering and pagination
func (r *WatchRewardRepository) ListRecords(ctx context.Context, schema string, filter *models.WatchRewardRecordFilter) (*models.WatchRewardRecordListResponse, error) {
	// Build WHERE clause
	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if filter.RewardID != "" {
		where += fmt.Sprintf(" AND r.reward_id = $%d", argIndex)
		args = append(args, filter.RewardID)
		argIndex++
	}
	if filter.RoomID != "" {
		where += fmt.Sprintf(" AND r.room_id = $%d", argIndex)
		args = append(args, filter.RoomID)
		argIndex++
	}
	if filter.MemberID != "" {
		where += fmt.Sprintf(" AND r.member_id = $%d", argIndex)
		args = append(args, filter.MemberID)
		argIndex++
	}
	if filter.Status != "" {
		where += fmt.Sprintf(" AND r.status = $%d", argIndex)
		args = append(args, filter.Status)
		argIndex++
	}

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.watch_reward_records r %s
	`, schema, where)
	var total int64
	if err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, err
	}

	// Pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	// Query with pagination
	query := fmt.Sprintf(`
		SELECT r.id, r.reward_id, r.room_id, r.member_id, r.watch_duration, r.amount,
			r.status, r.joined_at, r.eligible_at, r.claimed_at, r.created_at, r.updated_at,
			COALESCE(m.nickname, '') as member_name, COALESCE(m.avatar, '') as member_avatar,
			COALESCE(m.level, '') as member_level
		FROM %s.watch_reward_records r
		LEFT JOIN %s.members m ON r.member_id = m.id
		%s
		ORDER BY r.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, where, argIndex, argIndex+1)
	args = append(args, perPage, offset)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*models.WatchRewardRecord
	for rows.Next() {
		var record models.WatchRewardRecord
		if err := rows.Scan(
			&record.ID, &record.RewardID, &record.RoomID, &record.MemberID,
			&record.WatchDuration, &record.Amount, &record.Status, &record.JoinedAt,
			&record.EligibleAt, &record.ClaimedAt, &record.CreatedAt, &record.UpdatedAt,
			&record.MemberName, &record.MemberAvatar, &record.MemberLevel,
		); err != nil {
			return nil, err
		}
		records = append(records, &record)
	}

	return &models.WatchRewardRecordListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    records,
	}, nil
}

// GetStatistics retrieves statistics for a watch reward
func (r *WatchRewardRepository) GetStatistics(ctx context.Context, schema, rewardID string) (*models.WatchRewardStatistics, error) {
	// Get reward info
	reward, err := r.GetByID(ctx, schema, rewardID)
	if err != nil {
		return nil, err
	}

	// Get record counts
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as participants,
			COUNT(CASE WHEN status = 'eligible' THEN 1 END) as eligible_count,
			COUNT(CASE WHEN status = 'claimed' THEN 1 END) as claimed_count,
			COALESCE(SUM(CASE WHEN status = 'claimed' THEN amount ELSE 0 END), 0) as total_claimed
		FROM %s.watch_reward_records
		WHERE reward_id = $1
	`, schema)

	var stats models.WatchRewardStatistics
	var participants, eligibleCount, claimedCount int
	var totalClaimed float64

	err = r.db.Pool().QueryRow(ctx, query, rewardID).Scan(
		&participants, &eligibleCount, &claimedCount, &totalClaimed,
	)
	if err != nil {
		return nil, err
	}

	stats.RewardID = rewardID
	stats.TotalBudget = reward.TotalBudget
	stats.UsedBudget = reward.UsedBudget
	stats.RemainingBudget = reward.TotalBudget - reward.UsedBudget
	stats.Participants = participants
	stats.EligibleCount = eligibleCount
	stats.ClaimedCount = claimedCount
	stats.TotalClaimed = totalClaimed

	return &stats, nil
}

// GetEligibleRecordsForAutoClaim retrieves records eligible for auto claim
func (r *WatchRewardRepository) GetEligibleRecordsForAutoClaim(ctx context.Context, schema string) ([]*models.WatchRewardRecord, error) {
	query := fmt.Sprintf(`
		SELECT r.id, r.reward_id, r.room_id, r.member_id, r.watch_duration, r.amount,
			r.status, r.joined_at, r.eligible_at, r.claimed_at, r.created_at, r.updated_at
		FROM %s.watch_reward_records r
		JOIN %s.watch_rewards w ON r.reward_id = w.id
		WHERE r.status = 'eligible' 
			AND w.auto_claim = true
			AND r.eligible_at IS NOT NULL
			AND r.eligible_at + (w.auto_claim_delay || ' seconds')::interval <= NOW()
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*models.WatchRewardRecord
	for rows.Next() {
		var record models.WatchRewardRecord
		if err := rows.Scan(
			&record.ID, &record.RewardID, &record.RoomID, &record.MemberID,
			&record.WatchDuration, &record.Amount, &record.Status, &record.JoinedAt,
			&record.EligibleAt, &record.ClaimedAt, &record.CreatedAt, &record.UpdatedAt,
		); err != nil {
			return nil, err
		}
		records = append(records, &record)
	}

	return records, nil
}

// DB returns the database pool
func (r *WatchRewardRepository) DB() *database.PostgresPool {
	return r.db
}
