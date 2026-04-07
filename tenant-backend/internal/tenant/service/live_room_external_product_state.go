package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"live-commerce-tenant/api/models"
	pkgredis "live-commerce-tenant/pkg/redis"

	goredis "github.com/go-redis/redis/v8"
)

const liveRoomExternalProductTTL = 24 * time.Hour

// LiveRoomExternalProductStateService stores the current external product card
// for a room so reconnecting viewers can restore the latest state.
type LiveRoomExternalProductStateService struct {
	redisClient *pkgredis.Client

	mu       sync.RWMutex
	fallback map[string]*models.LiveRoomExternalProduct
}

func NewLiveRoomExternalProductStateService(redisClient *pkgredis.Client) *LiveRoomExternalProductStateService {
	return &LiveRoomExternalProductStateService{
		redisClient: redisClient,
		fallback:    make(map[string]*models.LiveRoomExternalProduct),
	}
}

func (s *LiveRoomExternalProductStateService) Set(ctx context.Context, tenantID, roomID string, product *models.LiveRoomExternalProduct) error {
	if product == nil {
		return s.Clear(ctx, tenantID, roomID)
	}

	s.setFallback(tenantID, roomID, product)

	if s.redisClient == nil {
		return nil
	}

	payload, err := json.Marshal(product)
	if err != nil {
		return fmt.Errorf("marshal external product: %w", err)
	}

	if err := s.redisClient.Set(ctx, s.redisKey(tenantID, roomID), string(payload), liveRoomExternalProductTTL); err != nil {
		return fmt.Errorf("persist external product: %w", err)
	}

	return nil
}

func (s *LiveRoomExternalProductStateService) Get(ctx context.Context, tenantID, roomID string) (*models.LiveRoomExternalProduct, error) {
	if s.redisClient != nil {
		payload, err := s.redisClient.Get(ctx, s.redisKey(tenantID, roomID))
		switch {
		case err == nil:
			var product models.LiveRoomExternalProduct
			if err := json.Unmarshal([]byte(payload), &product); err != nil {
				return nil, fmt.Errorf("unmarshal external product: %w", err)
			}
			s.setFallback(tenantID, roomID, &product)
			return cloneExternalProduct(&product), nil
		case errors.Is(err, goredis.Nil):
			s.clearFallback(tenantID, roomID)
			return nil, nil
		default:
			fallback := s.getFallback(tenantID, roomID)
			if fallback != nil {
				return fallback, nil
			}
			return nil, fmt.Errorf("load external product: %w", err)
		}
	}

	return s.getFallback(tenantID, roomID), nil
}

func (s *LiveRoomExternalProductStateService) Clear(ctx context.Context, tenantID, roomID string) error {
	s.clearFallback(tenantID, roomID)

	if s.redisClient == nil {
		return nil
	}

	if err := s.redisClient.Delete(ctx, s.redisKey(tenantID, roomID)); err != nil {
		return fmt.Errorf("clear external product: %w", err)
	}

	return nil
}

func (s *LiveRoomExternalProductStateService) redisKey(tenantID, roomID string) string {
	return fmt.Sprintf("live:external-product:%s:%s", tenantID, roomID)
}

func (s *LiveRoomExternalProductStateService) stateKey(tenantID, roomID string) string {
	return tenantID + ":" + roomID
}

func (s *LiveRoomExternalProductStateService) setFallback(tenantID, roomID string, product *models.LiveRoomExternalProduct) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.fallback[s.stateKey(tenantID, roomID)] = cloneExternalProduct(product)
}

func (s *LiveRoomExternalProductStateService) getFallback(tenantID, roomID string) *models.LiveRoomExternalProduct {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return cloneExternalProduct(s.fallback[s.stateKey(tenantID, roomID)])
}

func (s *LiveRoomExternalProductStateService) clearFallback(tenantID, roomID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.fallback, s.stateKey(tenantID, roomID))
}

func cloneExternalProduct(product *models.LiveRoomExternalProduct) *models.LiveRoomExternalProduct {
	if product == nil {
		return nil
	}

	cloned := *product
	return &cloned
}
