package service

import (
	"context"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
)

// LogService handles log operations
type LogService struct {
	logRepo *repository.LogRepository
}

// NewLogService creates a new LogService
func NewLogService(logRepo *repository.LogRepository) *LogService {
	return &LogService{logRepo: logRepo}
}

// CreateOperationLog creates an operation log entry
func (s *LogService) CreateOperationLog(ctx context.Context, log *models.OperationLog) error {
	return s.logRepo.CreateOperationLog(ctx, log)
}

// CreateLoginLog creates a login log entry
func (s *LogService) CreateLoginLog(ctx context.Context, log *models.LoginLog) error {
	return s.logRepo.CreateLoginLog(ctx, log)
}

// ListOperationLogs lists operation logs with pagination and filters
func (s *LogService) ListOperationLogs(ctx context.Context, req *models.OperationLogListRequest) (*models.OperationLogListResponse, error) {
	return s.logRepo.ListOperationLogs(ctx, req)
}

// ListLoginLogs lists login logs with pagination and filters
func (s *LogService) ListLoginLogs(ctx context.Context, req *models.LoginLogListRequest) (*models.LoginLogListResponse, error) {
	return s.logRepo.ListLoginLogs(ctx, req)
}
