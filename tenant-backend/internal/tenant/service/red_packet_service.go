package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/jackc/pgx/v5"
)

// RedPacketService handles red packet business logic
type RedPacketService struct {
	db    *database.PostgresPool
	repo  *repository.RedPacketRepository
	log   *logger.Logger
	wxPay *WxPayService // 微信支付服务
}

// NewRedPacketService creates a new red packet service
func NewRedPacketService(db *database.PostgresPool, log *logger.Logger) *RedPacketService {
	return &RedPacketService{
		db:   db,
		repo: repository.NewRedPacketRepository(db, log),
		log:  log,
	}
}

// SetWxPayService sets the WeChat pay service
func (s *RedPacketService) SetWxPayService(wxPay *WxPayService) {
	s.wxPay = wxPay
}

// Create creates a new red packet
func (s *RedPacketService) Create(ctx context.Context, tenantID string, req *models.CreateRedPacketRequest) (*models.RedPacket, error) {
	if req.Name == "" {
		return nil, errors.New("red packet name is required")
	}
	if req.TotalAmount <= 0 {
		return nil, errors.New("total amount must be greater than 0")
	}
	if req.TotalNum <= 0 {
		return nil, errors.New("total number must be greater than 0")
	}
	// Set default values for type and cashout_type
	if req.Type == "" || (req.Type != "random" && req.Type != "fixed") {
		req.Type = "random"
	}
	if req.CashoutType == "" || (req.CashoutType != "balance" && req.CashoutType != "wechat") {
		req.CashoutType = "balance"
	}
	// Set default countdown (10 seconds)
	if req.Countdown <= 0 {
		req.Countdown = 10
	}

	// For fixed type, check if amount is divisible
	if req.Type == "fixed" {
		perAmount := req.TotalAmount / float64(req.TotalNum)
		if perAmount < 0.01 {
			return nil, errors.New("per packet amount must be at least 0.01")
		}
	}

	return s.repo.Create(ctx, tenantID, req)
}

// List lists red packets with pagination
func (s *RedPacketService) List(ctx context.Context, tenantID string, req *models.ListRedPacketRequest) (*models.RedPacketListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PerPage <= 0 {
		req.PerPage = 20
	}
	return s.repo.List(ctx, tenantID, req)
}

// GetByID gets a red packet by ID
func (s *RedPacketService) GetByID(ctx context.Context, tenantID, id string) (*models.RedPacket, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Delete deletes a red packet (only pending ones)
func (s *RedPacketService) Delete(ctx context.Context, tenantID, id string) error {
	packet, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	if packet.Status != "pending" {
		return errors.New("can only delete pending red packets")
	}
	return s.repo.Delete(ctx, tenantID, id)
}

// Send sends a red packet to a live room
func (s *RedPacketService) Send(ctx context.Context, tenantID, roomID, packetID string) error {
	packet, err := s.repo.GetByID(ctx, tenantID, packetID)
	if err != nil {
		return err
	}
	if packet.Status != "pending" {
		return errors.New("red packet already sent or finished")
	}

	return s.repo.Send(ctx, tenantID, roomID, packetID)
}

// Claim claims a red packet
func (s *RedPacketService) Claim(ctx context.Context, tenantID, packetID, memberID, openID string) (*models.RedPacketClaimResult, error) {
	// Get packet info
	packet, err := s.repo.GetByID(ctx, tenantID, packetID)
	if err != nil {
		return nil, err
	}

	if packet.Status != "sent" {
		return nil, errors.New("red packet is not available")
	}
	if packet.RemainNum <= 0 {
		return nil, errors.New("red packet is empty")
	}

	// Check if already claimed
	claimed, err := s.repo.HasClaimed(ctx, tenantID, packetID, memberID)
	if err != nil {
		return nil, err
	}
	if claimed {
		return nil, errors.New("already claimed this red packet")
	}

	// Calculate amount
	var amount float64
	if packet.Type == "fixed" {
		amount = packet.TotalAmount / float64(packet.TotalNum)
	} else {
		amount, err = s.calculateRandomAmount(packet.RemainAmount, packet.RemainNum)
		if err != nil {
			return nil, err
		}
	}

	// Create claim record
	var claim *models.RedPacketClaim
	err = s.db.Transaction(ctx, func(tx pgx.Tx) error {
		var claimErr error
		claim, claimErr = s.repo.ClaimWithTx(ctx, tx, tenantID, packetID, memberID, amount)
		return claimErr
	})
	if err != nil {
		return nil, err
	}

	result := &models.RedPacketClaimResult{
		ClaimID:     claim.ID,
		Amount:      amount,
		CashoutType: packet.CashoutType,
		Status:      "success",
	}

	// Process cashout based on type
	if packet.CashoutType == "wechat" {
		if s.wxPay == nil {
			// Fallback to balance if wechat pay not configured
			result.CashoutType = "balance"
			err = s.repo.AddMemberBalance(ctx, tenantID, memberID, amount)
		} else if openID == "" {
			// No openID, fallback to balance
			result.CashoutType = "balance"
			err = s.repo.AddMemberBalance(ctx, tenantID, memberID, amount)
		} else {
			// Transfer to WeChat
			err = s.wxPay.TransferToWallet(ctx, openID, amount, fmt.Sprintf("直播红包-%s", packet.Name))
			if err != nil {
				// If WeChat transfer fails, fallback to balance
				s.log.Error("WeChat transfer failed, fallback to balance", "error", err)
				result.CashoutType = "balance"
				err = s.repo.AddMemberBalance(ctx, tenantID, memberID, amount)
			}
		}
	} else {
		// Add to member balance
		err = s.repo.AddMemberBalance(ctx, tenantID, memberID, amount)
	}

	if err != nil {
		result.Status = "failed"
		result.Message = err.Error()
	}

	return result, nil
}

// calculateRandomAmount calculates random amount for red packet
func (s *RedPacketService) calculateRandomAmount(remainAmount float64, remainNum int) (float64, error) {
	if remainNum == 1 {
		return remainAmount, nil
	}

	// Min amount is 0.01
	minAmount := 0.01
	// Max amount is 2 * average (to ensure fairness)
	maxAmount := (remainAmount / float64(remainNum)) * 2
	if maxAmount > remainAmount-minAmount*float64(remainNum-1) {
		maxAmount = remainAmount - minAmount*float64(remainNum-1)
	}

	// Generate random amount
	rangeAmount := int64((maxAmount - minAmount) * 100)
	if rangeAmount <= 0 {
		return minAmount, nil
	}

	n, err := rand.Int(rand.Reader, big.NewInt(rangeAmount))
	if err != nil {
		return minAmount, nil
	}

	amount := minAmount + float64(n.Int64())/100
	// Round to 2 decimal places
	amount = float64(int(amount*100)) / 100

	return amount, nil
}

// GetClaimHistory gets claim history for a red packet
func (s *RedPacketService) GetClaimHistory(ctx context.Context, tenantID, packetID string) ([]*models.RedPacketClaim, error) {
	return s.repo.GetClaimHistory(ctx, tenantID, packetID)
}

// ScheduleSend schedules a red packet to be sent at a specific time
func (s *RedPacketService) ScheduleSend(ctx context.Context, tenantID, roomID, packetID string, scheduledAt time.Time) error {
	packet, err := s.repo.GetByID(ctx, tenantID, packetID)
	if err != nil {
		return err
	}
	if packet.Status != "pending" {
		return errors.New("red packet already sent or finished")
	}

	return s.repo.ScheduleSend(ctx, tenantID, roomID, packetID, scheduledAt)
}

// GetStatistics gets red packet statistics
func (s *RedPacketService) GetStatistics(ctx context.Context, tenantID string) (*models.RedPacketStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

// GetActiveByRoomID gets active red packets for a room (status = 'sent' and remain_num > 0)
func (s *RedPacketService) GetActiveByRoomID(ctx context.Context, tenantID, roomID string) ([]*models.RedPacket, error) {
	return s.repo.GetActiveByRoomID(ctx, tenantID, roomID)
}

// GetUserBalance gets user's red packet balance
func (s *RedPacketService) GetUserBalance(ctx context.Context, tenantID, memberID string) (*models.UserRedPacketBalance, error) {
	return s.repo.GetUserBalance(ctx, tenantID, memberID)
}

// GetUserClaimRecords gets user's red packet claim records
func (s *RedPacketService) GetUserClaimRecords(ctx context.Context, tenantID, memberID string, page, perPage int) (*models.UserRedPacketRecordsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}
	return s.repo.GetUserClaimRecords(ctx, tenantID, memberID, page, perPage)
}
