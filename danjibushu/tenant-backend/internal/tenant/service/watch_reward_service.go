package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// WatchRewardService handles watch reward business logic
type WatchRewardService struct {
	repo       *repository.WatchRewardRepository
	memberRepo *repository.MemberRepository
	log        *logger.Logger
}

// NewWatchRewardService creates a new watch reward service
func NewWatchRewardService(db *database.PostgresPool, log *logger.Logger) *WatchRewardService {
	return &WatchRewardService{
		repo:       repository.NewWatchRewardRepository(db, log),
		memberRepo: repository.NewMemberRepository(db),
		log:        log,
	}
}

// Create creates a new watch reward
// Requirements 13.1: Configure reward start time, end time, and amount
func (s *WatchRewardService) Create(ctx context.Context, tenantID string, req *models.CreateWatchRewardRequest) (*models.WatchReward, error) {
	schema := database.GetSchemaName(tenantID)
	
	// Validate time range
	if req.EndTime.Before(req.StartTime) {
		return nil, errors.New("end time must be after start time")
	}

	// Validate level rewards
	if len(req.LevelRewards) == 0 {
		return nil, errors.New("at least one level reward is required")
	}

	reward := &models.WatchReward{
		RoomID:          req.RoomID,
		Name:            req.Name,
		Type:            req.Type,
		Status:          models.WatchRewardStatusDraft,
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		WatchDuration:   req.WatchDuration,
		AutoClaim:       req.AutoClaim,
		AutoClaimDelay:  req.AutoClaimDelay,
		TotalBudget:     req.TotalBudget,
		UsedBudget:      0,
		MaxParticipants: req.MaxParticipants,
		Participants:    0,
		LevelRewards:    req.LevelRewards,
		CouponID:        req.CouponID,
	}

	if err := s.repo.Create(ctx, schema, reward); err != nil {
		s.log.Error("Failed to create watch reward", "error", err)
		return nil, err
	}

	return reward, nil
}

// GetByID retrieves a watch reward by ID
func (s *WatchRewardService) GetByID(ctx context.Context, tenantID, id string) (*models.WatchReward, error) {
	schema := database.GetSchemaName(tenantID)
	return s.repo.GetByID(ctx, schema, id)
}

// GetByRoomID retrieves active watch rewards for a room
func (s *WatchRewardService) GetByRoomID(ctx context.Context, tenantID, roomID string) ([]*models.WatchReward, error) {
	schema := database.GetSchemaName(tenantID)
	return s.repo.GetByRoomID(ctx, schema, roomID)
}

// List retrieves watch rewards with filtering and pagination
func (s *WatchRewardService) List(ctx context.Context, tenantID string, filter *models.WatchRewardFilter) (*models.WatchRewardListResponse, error) {
	schema := database.GetSchemaName(tenantID)
	return s.repo.List(ctx, schema, filter)
}

// Update updates a watch reward
func (s *WatchRewardService) Update(ctx context.Context, tenantID, id string, req *models.UpdateWatchRewardRequest) (*models.WatchReward, error) {
	schema := database.GetSchemaName(tenantID)
	reward, err := s.repo.GetByID(ctx, schema, id)
	if err != nil {
		return nil, err
	}

	// Cannot update active reward's critical fields
	if reward.Status == models.WatchRewardStatusActive {
		if req.TotalBudget != nil && *req.TotalBudget < reward.UsedBudget {
			return nil, errors.New("cannot reduce total budget below used budget")
		}
	}

	// Apply updates
	if req.Name != nil {
		reward.Name = *req.Name
	}
	if req.StartTime != nil {
		reward.StartTime = *req.StartTime
	}
	if req.EndTime != nil {
		reward.EndTime = *req.EndTime
	}
	if req.WatchDuration != nil {
		reward.WatchDuration = *req.WatchDuration
	}
	if req.AutoClaim != nil {
		reward.AutoClaim = *req.AutoClaim
	}
	if req.AutoClaimDelay != nil {
		reward.AutoClaimDelay = *req.AutoClaimDelay
	}
	if req.TotalBudget != nil {
		reward.TotalBudget = *req.TotalBudget
	}
	if req.MaxParticipants != nil {
		reward.MaxParticipants = *req.MaxParticipants
	}
	if req.LevelRewards != nil {
		reward.LevelRewards = req.LevelRewards
	}
	if req.Status != nil {
		reward.Status = *req.Status
	}

	// Validate time range
	if reward.EndTime.Before(reward.StartTime) {
		return nil, errors.New("end time must be after start time")
	}

	if err := s.repo.Update(ctx, schema, reward); err != nil {
		s.log.Error("Failed to update watch reward", "error", err)
		return nil, err
	}

	return reward, nil
}

// Delete deletes a watch reward
func (s *WatchRewardService) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	reward, err := s.repo.GetByID(ctx, schema, id)
	if err != nil {
		return err
	}

	// Cannot delete active reward
	if reward.Status == models.WatchRewardStatusActive {
		return errors.New("cannot delete active reward")
	}

	return s.repo.Delete(ctx, schema, id)
}

// Activate activates a watch reward
func (s *WatchRewardService) Activate(ctx context.Context, tenantID, id string) (*models.WatchReward, error) {
	schema := database.GetSchemaName(tenantID)
	reward, err := s.repo.GetByID(ctx, schema, id)
	if err != nil {
		return nil, err
	}

	if reward.Status == models.WatchRewardStatusActive {
		return reward, nil
	}

	reward.Status = models.WatchRewardStatusActive
	if err := s.repo.Update(ctx, schema, reward); err != nil {
		return nil, err
	}

	return reward, nil
}

// Pause pauses a watch reward
func (s *WatchRewardService) Pause(ctx context.Context, tenantID, id string) (*models.WatchReward, error) {
	schema := database.GetSchemaName(tenantID)
	reward, err := s.repo.GetByID(ctx, schema, id)
	if err != nil {
		return nil, err
	}

	if reward.Status != models.WatchRewardStatusActive {
		return nil, errors.New("can only pause active rewards")
	}

	reward.Status = models.WatchRewardStatusPaused
	if err := s.repo.Update(ctx, schema, reward); err != nil {
		return nil, err
	}

	return reward, nil
}

// End ends a watch reward
func (s *WatchRewardService) End(ctx context.Context, tenantID, id string) (*models.WatchReward, error) {
	schema := database.GetSchemaName(tenantID)
	reward, err := s.repo.GetByID(ctx, schema, id)
	if err != nil {
		return nil, err
	}

	reward.Status = models.WatchRewardStatusEnded
	if err := s.repo.Update(ctx, schema, reward); err != nil {
		return nil, err
	}

	return reward, nil
}


// JoinReward allows a user to join a watch reward
// Requirements 13.3: User participation in watch rewards
func (s *WatchRewardService) JoinReward(ctx context.Context, tenantID, memberID, rewardID string) (*models.WatchRewardRecord, error) {
	schema := database.GetSchemaName(tenantID)
	// Get reward
	reward, err := s.repo.GetByID(ctx, schema, rewardID)
	if err != nil {
		return nil, fmt.Errorf("reward not found: %w", err)
	}

	// Check if reward is active
	if reward.Status != models.WatchRewardStatusActive {
		return nil, errors.New("reward is not active")
	}

	// Check time range
	now := time.Now()
	if now.Before(reward.StartTime) {
		return nil, errors.New("reward has not started yet")
	}
	if now.After(reward.EndTime) {
		return nil, errors.New("reward has ended")
	}

	// Check max participants
	if reward.MaxParticipants > 0 && reward.Participants >= reward.MaxParticipants {
		return nil, errors.New("reward has reached maximum participants")
	}

	// Check if user already joined
	existing, err := s.repo.GetRecordByMemberAndReward(ctx, schema, memberID, rewardID)
	if err == nil && existing != nil {
		return existing, nil // Already joined
	}

	// Get member info for reward amount calculation
	member, err := s.memberRepo.GetByID(ctx, schema, memberID)
	if err != nil {
		return nil, fmt.Errorf("member not found: %w", err)
	}

	// Calculate reward amount based on member level
	amount := s.getRewardAmountForLevel(reward, member.Level)

	// Create record
	record := &models.WatchRewardRecord{
		RewardID:      rewardID,
		RoomID:        reward.RoomID,
		MemberID:      memberID,
		WatchDuration: 0,
		Amount:        amount,
		Status:        models.WatchRewardRecordStatusPending,
		JoinedAt:      now,
	}

	if err := s.repo.CreateRecord(ctx, schema, record); err != nil {
		return nil, err
	}

	// Increment participants count
	if err := s.repo.IncrementParticipants(ctx, schema, rewardID); err != nil {
		s.log.Error("Failed to increment participants", "error", err)
	}

	return record, nil
}

// UpdateWatchDuration updates user's watch duration and checks eligibility
// Requirements 13.3: Check if user meets watch duration requirement
func (s *WatchRewardService) UpdateWatchDuration(ctx context.Context, tenantID, memberID, rewardID string, duration int) (*models.WatchRewardRecord, error) {
	schema := database.GetSchemaName(tenantID)
	// Get record
	record, err := s.repo.GetRecordByMemberAndReward(ctx, schema, memberID, rewardID)
	if err != nil {
		return nil, fmt.Errorf("record not found: %w", err)
	}

	// Get reward
	reward, err := s.repo.GetByID(ctx, schema, rewardID)
	if err != nil {
		return nil, err
	}

	// Update watch duration
	record.WatchDuration = duration

	// Check if user becomes eligible
	if record.Status == models.WatchRewardRecordStatusPending && duration >= reward.WatchDuration {
		now := time.Now()
		record.Status = models.WatchRewardRecordStatusEligible
		record.EligibleAt = &now
	}

	if err := s.repo.UpdateRecord(ctx, schema, record); err != nil {
		return nil, err
	}

	return record, nil
}

// ClaimReward allows a user to claim their reward
// Requirements 13.3: Automatically distribute reward to user account
func (s *WatchRewardService) ClaimReward(ctx context.Context, tenantID, memberID, rewardID string) (*models.WatchRewardRecord, error) {
	schema := database.GetSchemaName(tenantID)
	// Get record
	record, err := s.repo.GetRecordByMemberAndReward(ctx, schema, memberID, rewardID)
	if err != nil {
		return nil, fmt.Errorf("record not found: %w", err)
	}

	// Check if eligible
	if record.Status != models.WatchRewardRecordStatusEligible {
		return nil, errors.New("not eligible to claim reward")
	}

	// Get reward
	reward, err := s.repo.GetByID(ctx, schema, rewardID)
	if err != nil {
		return nil, err
	}

	// Check budget
	if reward.UsedBudget+record.Amount > reward.TotalBudget {
		return nil, errors.New("reward budget exhausted")
	}

	// Update record status
	now := time.Now()
	record.Status = models.WatchRewardRecordStatusClaimed
	record.ClaimedAt = &now

	if err := s.repo.UpdateRecord(ctx, schema, record); err != nil {
		return nil, err
	}

	// Increment used budget
	if err := s.repo.IncrementUsedBudget(ctx, schema, rewardID, record.Amount); err != nil {
		s.log.Error("Failed to increment used budget", "error", err)
	}

	// Distribute reward to user account
	if err := s.distributeReward(ctx, schema, record, reward); err != nil {
		s.log.Error("Failed to distribute reward", "error", err, "record_id", record.ID)
		// Don't fail the claim, reward distribution can be retried
	}

	return record, nil
}

// distributeReward distributes the reward to user's account
// Requirements 13.3, 13.4: Distribute reward (cash/points/coupon) to user account
func (s *WatchRewardService) distributeReward(ctx context.Context, schema string, record *models.WatchRewardRecord, reward *models.WatchReward) error {
	switch reward.Type {
	case models.WatchRewardTypeCash:
		// 增加用户余额
		return s.addUserBalance(ctx, schema, record.MemberID, record.Amount)
	case models.WatchRewardTypePoints:
		// 增加用户积分
		return s.addUserPoints(ctx, schema, record.MemberID, int(record.Amount))
	case models.WatchRewardTypeCoupon:
		// 发放优惠券
		return s.grantCoupon(ctx, schema, record.MemberID, reward.CouponID)
	default:
		s.log.Warn("Unknown reward type", "type", reward.Type)
		return nil
	}
}

// addUserBalance adds balance to user's wallet
func (s *WatchRewardService) addUserBalance(ctx context.Context, schema, memberID string, amount float64) error {
	// 更新会员余额
	if err := s.memberRepo.AddBalance(ctx, schema, memberID, amount); err != nil {
		return fmt.Errorf("failed to add balance: %w", err)
	}
	
	s.log.Info("User balance added", "schema", schema, "member_id", memberID, "amount", amount)
	return nil
}

// addUserPoints adds points to user's account
func (s *WatchRewardService) addUserPoints(ctx context.Context, schema, memberID string, points int) error {
	// 更新会员积分
	if err := s.memberRepo.AddPoints(ctx, schema, memberID, points); err != nil {
		return fmt.Errorf("failed to add points: %w", err)
	}
	
	s.log.Info("User points added", "schema", schema, "member_id", memberID, "points", points)
	return nil
}

// grantCoupon grants a coupon to user
func (s *WatchRewardService) grantCoupon(ctx context.Context, schema, memberID, couponID string) error {
	if couponID == "" {
		return errors.New("coupon ID is required for coupon reward")
	}
	
	// 创建用户优惠券记录
	couponRepo := repository.NewCouponRepository(s.repo.DB())
	if err := couponRepo.GrantToMember(ctx, schema, couponID, memberID, "watch_reward"); err != nil {
		return fmt.Errorf("failed to grant coupon: %w", err)
	}
	
	s.log.Info("Coupon granted", "schema", schema, "member_id", memberID, "coupon_id", couponID)
	return nil
}

// GetUserRecord retrieves a user's record for a reward
func (s *WatchRewardService) GetUserRecord(ctx context.Context, tenantID, memberID, rewardID string) (*models.WatchRewardRecord, error) {
	schema := database.GetSchemaName(tenantID)
	return s.repo.GetRecordByMemberAndReward(ctx, schema, memberID, rewardID)
}

// ListRecords retrieves watch reward records with filtering
// Requirements 13.5, 13.6: Query participation and claim details
func (s *WatchRewardService) ListRecords(ctx context.Context, tenantID string, filter *models.WatchRewardRecordFilter) (*models.WatchRewardRecordListResponse, error) {
	schema := database.GetSchemaName(tenantID)
	return s.repo.ListRecords(ctx, schema, filter)
}

// GetStatistics retrieves statistics for a watch reward
func (s *WatchRewardService) GetStatistics(ctx context.Context, tenantID, rewardID string) (*models.WatchRewardStatistics, error) {
	schema := database.GetSchemaName(tenantID)
	return s.repo.GetStatistics(ctx, schema, rewardID)
}

// ProcessAutoClaim processes auto-claim for eligible records
// Requirements 13.4: Auto-claim rewards at configured time
func (s *WatchRewardService) ProcessAutoClaim(ctx context.Context, tenantID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	records, err := s.repo.GetEligibleRecordsForAutoClaim(ctx, schema)
	if err != nil {
		return 0, err
	}

	claimed := 0
	for _, record := range records {
		_, err := s.ClaimReward(ctx, tenantID, record.MemberID, record.RewardID)
		if err != nil {
			s.log.Error("Failed to auto-claim reward", "recordID", record.ID, "error", err)
			continue
		}
		claimed++
	}

	return claimed, nil
}

// getRewardAmountForLevel returns the reward amount for a member level
// Requirements 13.2: Different reward amounts for different member levels
func (s *WatchRewardService) getRewardAmountForLevel(reward *models.WatchReward, level models.MemberLevel) float64 {
	// Find matching level reward
	for _, lr := range reward.LevelRewards {
		if lr.Level == level {
			return lr.Amount
		}
	}

	// Default to first level reward if no match
	if len(reward.LevelRewards) > 0 {
		return reward.LevelRewards[0].Amount
	}

	return 0
}

// GetActiveRewardsForRoom retrieves active rewards for a room that are currently running
func (s *WatchRewardService) GetActiveRewardsForRoom(ctx context.Context, tenantID, roomID string) ([]*models.WatchReward, error) {
	schema := database.GetSchemaName(tenantID)
	rewards, err := s.repo.GetByRoomID(ctx, schema, roomID)
	if err != nil {
		return nil, err
	}

	// Filter to only currently running rewards
	now := time.Now()
	var active []*models.WatchReward
	for _, r := range rewards {
		if r.Status == models.WatchRewardStatusActive && now.After(r.StartTime) && now.Before(r.EndTime) {
			active = append(active, r)
		}
	}

	return active, nil
}
