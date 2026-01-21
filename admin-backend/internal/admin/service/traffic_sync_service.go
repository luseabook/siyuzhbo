package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/aliyun"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
)

// TrafficSyncService handles syncing traffic data from Aliyun
type TrafficSyncService struct {
	db           *database.PostgresPool
	repo         *repository.TrafficRepository
	configRepo   *repository.SystemConfigRepository
	liveClient   *aliyun.LiveTrafficClient
	log          *logger.Logger
	syncInterval time.Duration
}

// NewTrafficSyncService creates a new TrafficSyncService
func NewTrafficSyncService(db *database.PostgresPool, log *logger.Logger) *TrafficSyncService {
	return &TrafficSyncService{
		db:           db,
		repo:         repository.NewTrafficRepository(db),
		configRepo:   repository.NewSystemConfigRepository(db),
		log:          log,
		syncInterval: 5 * time.Minute,
	}
}

// Initialize initializes the Aliyun Live client from system config
func (s *TrafficSyncService) Initialize(ctx context.Context) error {
	// Get Aliyun credentials from system config (LIVE category)
	accessKeyID, err := s.getConfig(ctx, "LIVE", "access_key_id")
	if err != nil {
		return fmt.Errorf("failed to get access_key_id: %w", err)
	}

	accessKeySecret, err := s.getConfig(ctx, "LIVE", "access_key_secret")
	if err != nil {
		return fmt.Errorf("failed to get access_key_secret: %w", err)
	}

	regionID, err := s.getConfig(ctx, "LIVE", "region_id")
	if err != nil {
		regionID = "cn-shanghai" // default region
	}

	// Use push_domain for traffic data (or pull_domain)
	liveDomain, err := s.getConfig(ctx, "LIVE", "push_domain")
	if err != nil {
		return fmt.Errorf("failed to get push_domain: %w", err)
	}

	client, err := aliyun.NewLiveTrafficClient(accessKeyID, accessKeySecret, regionID, liveDomain)
	if err != nil {
		return fmt.Errorf("failed to create live client: %w", err)
	}

	s.liveClient = client
	s.log.Info("Traffic sync service initialized", "domain", liveDomain)
	return nil
}

func (s *TrafficSyncService) getConfig(ctx context.Context, category, key string) (string, error) {
	config, err := s.configRepo.GetByKey(ctx, category, key)
	if err != nil {
		return "", err
	}
	return config.Value, nil
}

// SyncTrafficData syncs traffic data from Aliyun for a time range
func (s *TrafficSyncService) SyncTrafficData(ctx context.Context, startTime, endTime time.Time) error {
	if s.liveClient == nil {
		return fmt.Errorf("live client not initialized")
	}

	// Get domain-level traffic data
	trafficData, err := s.liveClient.GetDomainTrafficData(ctx, startTime, endTime)
	if err != nil {
		return fmt.Errorf("failed to get domain traffic data: %w", err)
	}

	s.log.Info("Synced domain traffic data", "count", len(trafficData), "start", startTime, "end", endTime)

	// TODO: Parse stream names to extract tenant_id and room_id
	// Stream name format: {tenant_id}_{room_id} or similar convention
	for _, data := range trafficData {
		if data.TrafficGB > 0 {
			// Parse tenant_id from stream name
			tenantID, roomID := s.parseStreamName(data.StreamName)
			if tenantID != "" {
				err := s.recordConsumption(ctx, tenantID, roomID, data.TrafficGB, int(endTime.Sub(startTime).Seconds()))
				if err != nil {
					s.log.Warn("Failed to record consumption", "tenant_id", tenantID, "error", err)
				}
			}
		}
	}

	return nil
}

// parseStreamName extracts tenant_id and room_id from stream name
// Expected format: {tenant_id}_{room_id} or {tenant_id}-{room_id}
func (s *TrafficSyncService) parseStreamName(streamName string) (tenantID, roomID string) {
	if streamName == "" {
		return "", ""
	}

	// Try underscore separator
	parts := strings.SplitN(streamName, "_", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}

	// Try dash separator
	parts = strings.SplitN(streamName, "-", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}

	return "", ""
}

// recordConsumption records traffic consumption for a tenant
func (s *TrafficSyncService) recordConsumption(ctx context.Context, tenantID, roomID string, amountGB float64, durationSec int) error {
	consumption := &models.TrafficConsumption{
		TenantID: tenantID,
		RoomID:   roomID,
		Amount:   amountGB,
		Duration: durationSec,
	}
	return s.repo.CreateTrafficConsumption(ctx, consumption)
}

// StartPeriodicSync starts periodic traffic data sync
func (s *TrafficSyncService) StartPeriodicSync(ctx context.Context) {
	ticker := time.NewTicker(s.syncInterval)
	defer ticker.Stop()

	s.log.Info("Starting periodic traffic sync", "interval", s.syncInterval)

	for {
		select {
		case <-ctx.Done():
			s.log.Info("Stopping periodic traffic sync")
			return
		case <-ticker.C:
			endTime := time.Now()
			startTime := endTime.Add(-s.syncInterval)

			if err := s.SyncTrafficData(ctx, startTime, endTime); err != nil {
				s.log.Error("Failed to sync traffic data", "error", err)
			}
		}
	}
}

// ManualSync performs a manual sync for a specific time range
func (s *TrafficSyncService) ManualSync(ctx context.Context, startTime, endTime time.Time) error {
	if s.liveClient == nil {
		if err := s.Initialize(ctx); err != nil {
			return err
		}
	}

	return s.SyncTrafficData(ctx, startTime, endTime)
}
