package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// MemberService handles member management operations
type MemberService struct {
	db   *database.PostgresPool
	repo *repository.MemberRepository
	log  *logger.Logger
}

// NewMemberService creates a new MemberService
func NewMemberService(db *database.PostgresPool, log *logger.Logger) *MemberService {
	return &MemberService{
		db:   db,
		repo: repository.NewMemberRepository(db),
		log:  log,
	}
}

// Create creates a new member
// Requirements 25.4: Manual member creation
func (s *MemberService) Create(ctx context.Context, tenantID string, req *models.CreateMemberRequest) (*models.Member, error) {
	member := &models.Member{
		Nickname:   req.Nickname,
		Phone:      req.Phone,
		RealName:   req.RealName,
		Gender:     req.Gender,
		Birthday:   req.Birthday,
		PromoterID: req.PromoterID,
		Remark:     req.Remark,
		Level:      models.MemberLevelNormal,
		Status:     "active",
	}

	if err := s.repo.Create(ctx, tenantID, member); err != nil {
		return nil, err
	}

	s.log.Info("Member created", "tenant_id", tenantID, "member_id", member.ID, "nickname", member.Nickname)

	return s.repo.GetByID(ctx, tenantID, member.ID)
}

// GetByID gets a member by ID
// Requirements 25.3: View member details
func (s *MemberService) GetByID(ctx context.Context, tenantID, id string) (*models.Member, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Update updates a member
// Requirements 25.6: Update member information
func (s *MemberService) Update(ctx context.Context, tenantID, id string, req *models.UpdateMemberRequest) (*models.Member, error) {
	member, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Member updated", "tenant_id", tenantID, "member_id", id)
	return member, nil
}

// Remove marks a member as removed
// Requirements 25.7: Remove member
func (s *MemberService) Remove(ctx context.Context, tenantID, id string) error {
	// Get member first to log the nickname
	member, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Remove(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Member removed", "tenant_id", tenantID, "member_id", id, "nickname", member.Nickname)
	return nil
}

// List lists members with pagination and filtering
// Requirements 25.1, 25.2: Member list with filtering and search
func (s *MemberService) List(ctx context.Context, tenantID string, filter *models.MemberFilter) (*models.MemberListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// Import imports members from Excel data
// Requirements 25.5: Excel batch import
func (s *MemberService) Import(ctx context.Context, tenantID string, req *models.MemberImportRequest) (*models.MemberImportResponse, error) {
	result := &models.MemberImportResponse{
		Total:  len(req.Members),
		Errors: []string{},
	}

	for i, item := range req.Members {
		// Use provided level or default to normal
		level := item.Level
		if level == "" {
			level = models.MemberLevelNormal
		}
		
		member := &models.Member{
			Nickname:   item.Nickname,
			Phone:      item.Phone,
			RealName:   item.RealName,
			Gender:     item.Gender,
			PromoterID: item.PromoterID,
			Remark:     item.Remark,
			Level:      level,
			Status:     "active",
		}

		if err := s.repo.Create(ctx, tenantID, member); err != nil {
			result.Failed++
			errMsg := fmt.Sprintf("Row %d: %s", i+1, err.Error())
			result.Errors = append(result.Errors, errMsg)
			s.log.Warn("Failed to import member", "tenant_id", tenantID, "row", i+1, "error", err)
		} else {
			result.Success++
		}
	}

	s.log.Info("Member import completed", "tenant_id", tenantID, "total", result.Total, "success", result.Success, "failed", result.Failed)
	return result, nil
}

// CalculateLevel calculates and updates member level based on spending
// Requirements 25.8: Automatic level calculation
func (s *MemberService) CalculateLevel(ctx context.Context, tenantID, memberID string) (*models.Member, error) {
	member, err := s.repo.GetByID(ctx, tenantID, memberID)
	if err != nil {
		return nil, err
	}

	newLevel := models.CalculateMemberLevel(member.TotalSpent, member.OrderCount)
	
	if newLevel != member.Level {
		if err := s.repo.UpdateLevel(ctx, tenantID, memberID, newLevel); err != nil {
			return nil, err
		}
		s.log.Info("Member level updated", "tenant_id", tenantID, "member_id", memberID, 
			"old_level", member.Level, "new_level", newLevel)
		member.Level = newLevel
	}

	return member, nil
}

// RecalculateAllLevels recalculates levels for all members
// Requirements 25.8: Automatic level calculation
func (s *MemberService) RecalculateAllLevels(ctx context.Context, tenantID string) (int, error) {
	// Get all active members
	filter := &models.MemberFilter{
		Status:  "active",
		Page:    1,
		PerPage: 1000, // Process in batches
	}

	updated := 0
	for {
		result, err := s.repo.List(ctx, tenantID, filter)
		if err != nil {
			return updated, err
		}

		if len(result.Data) == 0 {
			break
		}

		for _, member := range result.Data {
			newLevel := models.CalculateMemberLevel(member.TotalSpent, member.OrderCount)
			if newLevel != member.Level {
				if err := s.repo.UpdateLevel(ctx, tenantID, member.ID, newLevel); err != nil {
					s.log.Warn("Failed to update member level", "member_id", member.ID, "error", err)
					continue
				}
				updated++
			}
		}

		if int64(filter.Page*filter.PerPage) >= result.Total {
			break
		}
		filter.Page++
	}

	s.log.Info("Member levels recalculated", "tenant_id", tenantID, "updated", updated)
	return updated, nil
}

// AdjustLevel manually adjusts member level
func (s *MemberService) AdjustLevel(ctx context.Context, tenantID, memberID string, req *models.AdjustLevelRequest) (*models.Member, error) {
	member, err := s.repo.GetByID(ctx, tenantID, memberID)
	if err != nil {
		return nil, err
	}

	oldLevel := member.Level
	if err := s.repo.UpdateLevel(ctx, tenantID, memberID, req.Level); err != nil {
		return nil, err
	}

	s.log.Info("Member level manually adjusted", "tenant_id", tenantID, "member_id", memberID,
		"old_level", oldLevel, "new_level", req.Level, "remark", req.Remark)

	return s.repo.GetByID(ctx, tenantID, memberID)
}

// AdjustPoints adjusts member points balance
// Note: This requires 'points' column in members table
func (s *MemberService) AdjustPoints(ctx context.Context, tenantID, memberID string, req *models.AdjustPointsRequest) (int, error) {
	// Points feature not implemented yet - return error
	return 0, fmt.Errorf("points feature not available")
}

// UpdateSpentAndOrders updates member's spending and recalculates level
// Called when an order is completed
func (s *MemberService) UpdateSpentAndOrders(ctx context.Context, tenantID, memberID string, spentDelta float64, orderDelta int) error {
	if err := s.repo.UpdateSpentAndOrders(ctx, tenantID, memberID, spentDelta, orderDelta); err != nil {
		return err
	}

	// Recalculate level after spending update
	_, err := s.CalculateLevel(ctx, tenantID, memberID)
	return err
}

// GetByPhone gets a member by phone number
func (s *MemberService) GetByPhone(ctx context.Context, tenantID, phone string) (*models.Member, error) {
	return s.repo.GetByPhone(ctx, tenantID, phone)
}

// GetByOpenID gets a member by OpenID
func (s *MemberService) GetByOpenID(ctx context.Context, tenantID, openID string) (*models.Member, error) {
	return s.repo.GetByOpenID(ctx, tenantID, openID)
}

// GetStatistics gets member statistics
func (s *MemberService) GetStatistics(ctx context.Context, tenantID string) (*models.MemberStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}


// ImportPreview previews member import data and validates
// Requirements 4.3, 4.4, 4.6: Import preview with validation
func (s *MemberService) ImportPreview(ctx context.Context, tenantID string, req *models.MemberImportPreviewRequest) (*models.MemberImportPreviewResponse, error) {
	result := &models.MemberImportPreviewResponse{
		Total: len(req.Members),
		Items: make([]models.MemberImportPreviewItem, 0, len(req.Members)),
	}

	for _, item := range req.Members {
		previewItem := models.MemberImportPreviewItem{
			MemberID: item.MemberID,
			NewLevel: string(item.Level),
			Status:   "valid",
		}

		// Validate member exists
		member, err := s.repo.GetByID(ctx, tenantID, item.MemberID)
		if err != nil {
			if err == repository.ErrMemberNotFound {
				previewItem.Status = "not_found"
				previewItem.Error = "会员不存在"
				result.Invalid++
			} else {
				previewItem.Status = "invalid"
				previewItem.Error = "查询会员失败"
				result.Invalid++
			}
		} else {
			previewItem.Nickname = member.Nickname
			previewItem.CurrentLevel = string(member.Level)

			// Validate level
			if item.Level != "" && !isValidMemberLevel(item.Level) {
				previewItem.Status = "invalid"
				previewItem.Error = "无效的会员等级"
				result.Invalid++
			} else {
				result.Valid++
			}
		}

		result.Items = append(result.Items, previewItem)
	}

	return result, nil
}

// ImportConfirm confirms and executes member level updates
// Requirements 4.5, 4.6, 6.4: Confirm import - only update level and remark
func (s *MemberService) ImportConfirm(ctx context.Context, tenantID string, req *models.MemberImportConfirmRequest) (*models.MemberImportConfirmResponse, error) {
	result := &models.MemberImportConfirmResponse{
		Total:  len(req.Members),
		Errors: []string{},
	}

	for i, item := range req.Members {
		// Skip if no level specified
		if item.Level == "" {
			continue
		}

		// Validate level
		if !isValidMemberLevel(item.Level) {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("Row %d: invalid level %s", i+1, item.Level))
			continue
		}

		// Update member level only (Requirements 4.6, 6.4: only update specified fields)
		err := s.repo.UpdateLevel(ctx, tenantID, item.MemberID, item.Level)
		if err != nil {
			result.Failed++
			errMsg := fmt.Sprintf("Row %d: %s", i+1, err.Error())
			result.Errors = append(result.Errors, errMsg)
			s.log.Warn("Failed to update member level", "tenant_id", tenantID, "member_id", item.MemberID, "error", err)
		} else {
			result.Success++
			s.log.Info("Member level updated via import", "tenant_id", tenantID, "member_id", item.MemberID, "new_level", item.Level)
		}
	}

	return result, nil
}

// isValidMemberLevel checks if the level is valid
func isValidMemberLevel(level models.MemberLevel) bool {
	switch level {
	case models.MemberLevelNormal, models.MemberLevelSilver, models.MemberLevelGold, models.MemberLevelPlatinum, models.MemberLevelDiamond:
		return true
	default:
		return false
	}
}
