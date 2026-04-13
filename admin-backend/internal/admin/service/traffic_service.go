package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"

	"github.com/jackc/pgx/v5"
)

var (
	ErrInsufficientPoolTraffic   = errors.New("insufficient traffic in pool")
	ErrInsufficientTenantTraffic = errors.New("insufficient tenant traffic")
	ErrTenantTrafficDepleted     = errors.New("tenant traffic depleted")
	ErrInvalidTrafficAmount      = errors.New("invalid traffic amount")
)

const (
	// TrafficAlertThreshold is the threshold for traffic warning (GB)
	TrafficAlertThreshold = 10.0
	// TrafficCriticalThreshold is the threshold for critical traffic alert (GB)
	TrafficCriticalThreshold = 1.0
)

// TrafficService handles traffic management operations
type TrafficService struct {
	db         *database.PostgresPool
	repo       *repository.TrafficRepository
	configRepo *repository.SystemConfigRepository
	log        *logger.Logger
}

// NewTrafficService creates a new TrafficService
func NewTrafficService(db *database.PostgresPool, log *logger.Logger) *TrafficService {
	return &TrafficService{
		db:         db,
		repo:       repository.NewTrafficRepository(db),
		configRepo: repository.NewSystemConfigRepository(db),
		log:        log,
	}
}

// getTrafficPrice gets the traffic price per GB from system config
func (s *TrafficService) getTrafficPrice(ctx context.Context) (float64, error) {
	config, err := s.configRepo.GetByKey(ctx, "PRICING", "traffic_price_per_gb")
	if err != nil {
		// Default price if not configured
		return 0.5, nil // 0.5 CNY per GB
	}
	price, err := strconv.ParseFloat(config.Value, 64)
	if err != nil {
		return 0.5, nil
	}
	return price, nil
}

// GetTrafficOverview gets the traffic overview for admin dashboard
func (s *TrafficService) GetTrafficOverview(ctx context.Context) (*models.TrafficOverview, error) {
	overview, err := s.repo.GetTrafficOverview(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get traffic overview: %w", err)
	}
	return overview, nil
}

// PurchaseTraffic adds traffic to the platform pool
func (s *TrafficService) PurchaseTraffic(ctx context.Context, req *models.PurchaseTrafficRequest) error {
	if req.Amount <= 0 {
		return ErrInvalidTrafficAmount
	}

	// Add traffic to pool
	if err := s.repo.AddTrafficToPool(ctx, req.Amount); err != nil {
		return fmt.Errorf("failed to add traffic to pool: %w", err)
	}

	// Log the purchase (ignore error as it's not critical)
	_ = s.repo.CreateTrafficPurchaseLog(ctx, req.Amount, req.Note)

	s.log.Info("Traffic purchased", "amount_gb", req.Amount, "note", req.Note)
	return nil
}

// ListPurchaseLogs lists traffic purchase logs with pagination
func (s *TrafficService) ListPurchaseLogs(ctx context.Context, page, perPage int) (*models.TrafficPurchaseLogListResponse, error) {
	logs, total, err := s.repo.ListTrafficPurchaseLogs(ctx, page, perPage)
	if err != nil {
		return nil, err
	}
	return &models.TrafficPurchaseLogListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    logs,
	}, nil
}

// DeletePurchaseLog deletes a traffic purchase log and adjusts the pool
func (s *TrafficService) DeletePurchaseLog(ctx context.Context, id string) error {
	// Get the log first to know the amount
	log, err := s.repo.GetTrafficPurchaseLog(ctx, id)
	if err != nil {
		return err
	}

	// Delete and adjust pool
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.DeleteTrafficPurchaseLogWithTx(ctx, tx, id, log.Amount)
	}); err != nil {
		return err
	}

	s.log.Info("Traffic purchase log deleted", "id", id, "amount_gb", log.Amount)
	return nil
}

// AllocateTraffic allocates traffic from the pool to a tenant
func (s *TrafficService) AllocateTraffic(ctx context.Context, req *models.AllocateTrafficRequest) error {
	if req.Amount <= 0 {
		return ErrInvalidTrafficAmount
	}

	// Get current pool status
	overview, err := s.repo.GetTrafficOverview(ctx)
	if err != nil {
		return fmt.Errorf("failed to get traffic overview: %w", err)
	}

	// Check if there's enough unallocated traffic
	if overview.UnallocatedTraffic < req.Amount {
		return ErrInsufficientPoolTraffic
	}

	// Get traffic price and check balance
	price, err := s.getTrafficPrice(ctx)
	if err != nil {
		return fmt.Errorf("failed to get traffic price: %w", err)
	}
	totalCost := price * req.Amount

	// Get tenant's prepaid balance
	balance, err := s.repo.GetTenantPrepaidBalance(ctx, req.TenantID)
	if err != nil {
		return fmt.Errorf("failed to get tenant balance: %w", err)
	}

	// Check if tenant has enough balance
	if balance.Balance < totalCost {
		return fmt.Errorf("%w: need %.2f CNY, have %.2f CNY", ErrInsufficientBalance, totalCost, balance.Balance)
	}

	// Deduct from prepaid balance
	if err := s.repo.UpdateTenantPrepaidBalance(ctx, req.TenantID, -totalCost); err != nil {
		return fmt.Errorf("failed to deduct balance: %w", err)
	}

	// Log the deduction
	note := fmt.Sprintf("流量分配扣费: %.2f GB x %.2f CNY/GB = %.2f CNY", req.Amount, price, totalCost)
	_ = s.repo.CreatePrepaidRechargeLog(ctx, req.TenantID, -totalCost, note)

	// Create allocation for tenant
	_, err = s.repo.CreateTrafficAllocation(ctx, req.TenantID, req.Amount)
	if err != nil {
		// Rollback balance deduction
		_ = s.repo.UpdateTenantPrepaidBalance(ctx, req.TenantID, totalCost)
		return fmt.Errorf("failed to create traffic allocation: %w", err)
	}

	// Update pool allocated traffic
	if err := s.repo.UpdateAllocatedTraffic(ctx, req.Amount); err != nil {
		return fmt.Errorf("failed to update allocated traffic: %w", err)
	}

	s.log.Info("Traffic allocated to tenant", "tenant_id", req.TenantID, "amount_gb", req.Amount, "cost_cny", totalCost)
	return nil
}

// AdjustTraffic manually adjusts a tenant's traffic allocation
func (s *TrafficService) AdjustTraffic(ctx context.Context, req *models.AdjustTrafficRequest) error {
	if req.Delta == 0 {
		return ErrInvalidTrafficAmount
	}

	// If adding traffic, check pool availability
	if req.Delta > 0 {
		overview, err := s.repo.GetTrafficOverview(ctx)
		if err != nil {
			return fmt.Errorf("failed to get traffic overview: %w", err)
		}
		if overview.UnallocatedTraffic < req.Delta {
			return ErrInsufficientPoolTraffic
		}
	}

	// Adjust tenant traffic
	if err := s.repo.AdjustTenantTraffic(ctx, req.TenantID, req.Delta); err != nil {
		if errors.Is(err, repository.ErrInsufficientTenantTraffic) {
			return ErrInsufficientTenantTraffic
		}
		return fmt.Errorf("failed to adjust tenant traffic: %w", err)
	}

	// Update pool allocated traffic
	if err := s.repo.UpdateAllocatedTraffic(ctx, req.Delta); err != nil {
		return fmt.Errorf("failed to update allocated traffic: %w", err)
	}

	// Log the adjustment
	_ = s.repo.CreateTrafficAdjustmentLog(ctx, req.TenantID, req.Delta, req.Reason)

	s.log.Info("Traffic adjusted for tenant", "tenant_id", req.TenantID, "delta_gb", req.Delta, "reason", req.Reason)
	return nil
}

// ConsumeTraffic records traffic consumption and updates tenant's used traffic
func (s *TrafficService) ConsumeTraffic(ctx context.Context, req *models.ConsumeTrafficRequest) (*models.ConsumeTrafficResponse, error) {
	if req.Amount <= 0 {
		return nil, ErrInvalidTrafficAmount
	}

	// Get tenant's remaining traffic
	remaining, err := s.repo.GetTenantRemainingTraffic(ctx, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant remaining traffic: %w", err)
	}

	// Check if tenant has enough traffic
	if remaining <= 0 {
		return nil, ErrTenantTrafficDepleted
	}

	// Create consumption record
	consumption := &models.TrafficConsumption{
		TenantID: req.TenantID,
		RoomID:   req.RoomID,
		Amount:   req.Amount,
		Duration: req.Duration,
	}
	if err := s.repo.CreateTrafficConsumption(ctx, consumption); err != nil {
		return nil, fmt.Errorf("failed to create traffic consumption: %w", err)
	}

	// Update tenant's used traffic
	if err := s.repo.UpdateTenantUsedTraffic(ctx, req.TenantID, req.Amount); err != nil {
		return nil, fmt.Errorf("failed to update tenant used traffic: %w", err)
	}

	// Calculate new remaining traffic
	newRemaining := remaining - req.Amount

	// Determine alert level
	response := &models.ConsumeTrafficResponse{
		RemainingTraffic: newRemaining,
	}

	if newRemaining <= TrafficCriticalThreshold {
		response.AlertLevel = "critical"
	} else if newRemaining <= TrafficAlertThreshold {
		response.AlertLevel = "warning"
	}

	s.log.Info("Traffic consumed", "tenant_id", req.TenantID, "room_id", req.RoomID, "amount_gb", req.Amount, "remaining_gb", newRemaining)
	return response, nil
}

// GetTenantTraffic gets traffic information for a tenant
func (s *TrafficService) GetTenantTraffic(ctx context.Context, tenantID string) (*models.TrafficAllocation, error) {
	allocation, err := s.repo.GetTenantTrafficAllocation(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant traffic: %w", err)
	}
	return allocation, nil
}

// CheckTrafficAlert checks if a tenant needs a traffic alert
func (s *TrafficService) CheckTrafficAlert(ctx context.Context, tenantID string) (*models.TrafficAlert, error) {
	remaining, err := s.repo.GetTenantRemainingTraffic(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant remaining traffic: %w", err)
	}

	if remaining <= 0 {
		return &models.TrafficAlert{
			TenantID:  tenantID,
			Level:     "critical",
			Remaining: remaining,
			Threshold: 0,
			Message:   "Traffic depleted. Live streaming service is suspended.",
		}, nil
	}

	if remaining <= TrafficCriticalThreshold {
		return &models.TrafficAlert{
			TenantID:  tenantID,
			Level:     "critical",
			Remaining: remaining,
			Threshold: TrafficCriticalThreshold,
			Message:   fmt.Sprintf("Traffic critically low (%.2f GB remaining). Please add more traffic immediately.", remaining),
		}, nil
	}

	if remaining <= TrafficAlertThreshold {
		return &models.TrafficAlert{
			TenantID:  tenantID,
			Level:     "warning",
			Remaining: remaining,
			Threshold: TrafficAlertThreshold,
			Message:   fmt.Sprintf("Traffic running low (%.2f GB remaining). Consider adding more traffic.", remaining),
		}, nil
	}

	return nil, nil // No alert needed
}

// ListTenantConsumptions lists traffic consumption records for a tenant
func (s *TrafficService) ListTenantConsumptions(ctx context.Context, tenantID string, limit int) ([]*models.TrafficConsumption, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.ListTrafficConsumptions(ctx, tenantID, limit)
}

const (
	// PrepaidAlertThreshold is the threshold for prepaid balance warning (CNY)
	PrepaidAlertThreshold = 100.0
	// PrepaidCriticalThreshold is the threshold for critical prepaid balance alert (CNY)
	PrepaidCriticalThreshold = 10.0
)

// RechargePrepaidBalance recharges or adjusts a tenant's prepaid balance
// Positive amount for recharge, negative amount for deduction
func (s *TrafficService) RechargePrepaidBalance(ctx context.Context, req *models.PrepaidRechargeRequest) (*models.PrepaidBalanceResponse, error) {
	if req.Amount == 0 {
		return nil, ErrInvalidTrafficAmount
	}

	// For deduction, check if balance is sufficient
	if req.Amount < 0 {
		balance, err := s.repo.GetTenantPrepaidBalance(ctx, req.TenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to get prepaid balance: %w", err)
		}
		if balance.Balance+req.Amount < 0 {
			return nil, fmt.Errorf("%w: current balance %.2f CNY, deduction %.2f CNY", ErrInsufficientBalance, balance.Balance, -req.Amount)
		}
	}

	// Update tenant's prepaid balance
	if err := s.repo.UpdateTenantPrepaidBalance(ctx, req.TenantID, req.Amount); err != nil {
		return nil, fmt.Errorf("failed to update prepaid balance: %w", err)
	}

	// Log the recharge/deduction
	_ = s.repo.CreatePrepaidRechargeLog(ctx, req.TenantID, req.Amount, req.Note)

	// Get updated balance
	balance, err := s.repo.GetTenantPrepaidBalance(ctx, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated balance: %w", err)
	}

	action := "recharged"
	if req.Amount < 0 {
		action = "adjusted"
	}
	s.log.Info("Prepaid balance "+action, "tenant_id", req.TenantID, "amount_cny", req.Amount, "new_balance", balance.Balance)

	return &models.PrepaidBalanceResponse{
		TenantID: req.TenantID,
		Balance:  balance.Balance,
	}, nil
}

// GetTenantPrepaidBalance gets a tenant's prepaid balance
func (s *TrafficService) GetTenantPrepaidBalance(ctx context.Context, tenantID string) (*models.PrepaidBalanceResponse, error) {
	balance, err := s.repo.GetTenantPrepaidBalance(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get prepaid balance: %w", err)
	}

	response := &models.PrepaidBalanceResponse{
		TenantID: tenantID,
		Balance:  balance.Balance,
	}

	// Determine alert level
	if balance.Balance <= PrepaidCriticalThreshold {
		response.AlertLevel = "critical"
	} else if balance.Balance <= PrepaidAlertThreshold {
		response.AlertLevel = "warning"
	}

	return response, nil
}

// CheckPrepaidAlert checks if a tenant needs a prepaid balance alert
func (s *TrafficService) CheckPrepaidAlert(ctx context.Context, tenantID string) (*models.PrepaidAlert, error) {
	balance, err := s.repo.GetTenantPrepaidBalance(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get prepaid balance: %w", err)
	}

	if balance.Balance <= 0 {
		return &models.PrepaidAlert{
			TenantID:  tenantID,
			Level:     "critical",
			Balance:   balance.Balance,
			Threshold: 0,
			Message:   "Prepaid balance depleted. Please recharge immediately.",
		}, nil
	}

	if balance.Balance <= PrepaidCriticalThreshold {
		return &models.PrepaidAlert{
			TenantID:  tenantID,
			Level:     "critical",
			Balance:   balance.Balance,
			Threshold: PrepaidCriticalThreshold,
			Message:   fmt.Sprintf("Prepaid balance critically low (%.2f CNY remaining). Please recharge immediately.", balance.Balance),
		}, nil
	}

	if balance.Balance <= PrepaidAlertThreshold {
		return &models.PrepaidAlert{
			TenantID:  tenantID,
			Level:     "warning",
			Balance:   balance.Balance,
			Threshold: PrepaidAlertThreshold,
			Message:   fmt.Sprintf("Prepaid balance running low (%.2f CNY remaining). Consider recharging.", balance.Balance),
		}, nil
	}

	return nil, nil // No alert needed
}

// ListPrepaidRechargeLogs lists prepaid recharge logs for a tenant
func (s *TrafficService) ListPrepaidRechargeLogs(ctx context.Context, tenantID string, limit int) ([]*models.PrepaidRechargeLog, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.ListPrepaidRechargeLogs(ctx, tenantID, limit)
}
