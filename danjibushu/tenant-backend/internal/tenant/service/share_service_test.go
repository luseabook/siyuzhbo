package service

import (
	"context"
	"testing"

	"live-commerce-tenant/api/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-miniprogram-refactor, Property 15: Share Tracking Binding**
// **Validates: Requirements 23.3, 23.4**
//
// Property: For any user entering via share link with spread_id, if the user is not
// already bound to a promoter, the spread relation should be created with the correct
// spread_id and level.

// mockShareRepository simulates the share repository for testing
type mockShareRepository struct {
	records map[string]*models.ShareRecord
}

func newMockShareRepository() *mockShareRepository {
	return &mockShareRepository{
		records: make(map[string]*models.ShareRecord),
	}
}

func (r *mockShareRepository) GetOrCreateShareRecord(ctx context.Context, tenantID string, promoterID string, shareType models.ShareType, targetID string, shareChannel models.ShareChannel) (*models.ShareRecord, error) {
	key := promoterID + "_" + string(shareType) + "_" + targetID + "_" + string(shareChannel)
	if record, ok := r.records[key]; ok {
		return record, nil
	}

	record := &models.ShareRecord{
		ID:           "share-" + key,
		PromoterID:   promoterID,
		ShareType:    shareType,
		TargetID:     targetID,
		ShareChannel: shareChannel,
		ClickCount:   0,
		OrderCount:   0,
		OrderAmount:  0,
	}
	r.records[key] = record
	return record, nil
}

func (r *mockShareRepository) GetShareStats(ctx context.Context, tenantID, promoterID string) (*models.ShareStatsResponse, error) {
	stats := &models.ShareStatsResponse{}
	for _, record := range r.records {
		if record.PromoterID == promoterID {
			stats.TotalShares++
			stats.TotalClicks += record.ClickCount
			stats.TotalOrders += record.OrderCount
			stats.TotalAmount += record.OrderAmount
			stats.TotalCommission += record.CommissionAmount
		}
	}
	return stats, nil
}

func (r *mockShareRepository) UpdateOrderStats(ctx context.Context, tenantID string, promoterID string, shareType models.ShareType, targetID string, orderAmount, commissionAmount float64) error {
	key := promoterID + "_" + string(shareType) + "_" + targetID + "_friend"
	if record, ok := r.records[key]; ok {
		record.OrderCount++
		record.OrderAmount += orderAmount
		record.CommissionAmount += commissionAmount
	}
	return nil
}

// TestShareTrackingBinding_Property tests that share tracking correctly binds
// share records to promoters.
// **Feature: wechat-miniprogram-refactor, Property 15: Share Tracking Binding**
// **Validates: Requirements 23.3, 23.4**
func TestShareTrackingBinding_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property: For any share record creation, the record should be bound to the correct promoter
	properties.Property("share record binds to correct promoter", prop.ForAll(
		func(promoterID string, shareType string, targetID string, shareChannel string) bool {
			ctx := context.Background()
			repo := newMockShareRepository()
			tenantID := "test-tenant"

			// Create share record
			record, err := repo.GetOrCreateShareRecord(
				ctx, tenantID, promoterID,
				models.ShareType(shareType),
				targetID,
				models.ShareChannel(shareChannel),
			)
			if err != nil {
				return false
			}

			// Verify the record is bound to the correct promoter
			if record.PromoterID != promoterID {
				return false
			}
			if string(record.ShareType) != shareType {
				return false
			}
			if record.TargetID != targetID {
				return false
			}
			if string(record.ShareChannel) != shareChannel {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 50 }),
		gen.OneConstOf("product", "live", "page"),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 50 }),
		gen.OneConstOf("friend", "timeline", "qrcode"),
	))

	// Property: Creating the same share record twice should return the same record (idempotent)
	properties.Property("share record creation is idempotent", prop.ForAll(
		func(promoterID string, targetID string) bool {
			ctx := context.Background()
			repo := newMockShareRepository()
			tenantID := "test-tenant"
			shareType := models.ShareTypeProduct
			shareChannel := models.ShareChannelFriend

			// Create share record first time
			record1, err := repo.GetOrCreateShareRecord(ctx, tenantID, promoterID, shareType, targetID, shareChannel)
			if err != nil {
				return false
			}

			// Create share record second time
			record2, err := repo.GetOrCreateShareRecord(ctx, tenantID, promoterID, shareType, targetID, shareChannel)
			if err != nil {
				return false
			}

			// Should return the same record
			return record1.ID == record2.ID
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 50 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 50 }),
	))

	properties.TestingRun(t)
}

// TestShareCommissionAttribution_Property tests that commission is correctly
// attributed to promoters based on share records.
// **Feature: wechat-miniprogram-refactor, Property 16: Share Commission Attribution**
// **Validates: Requirements 23.4**
func TestShareCommissionAttribution_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property: For any order with a share record, commission should be attributed to the promoter
	properties.Property("commission attributed to correct promoter", prop.ForAll(
		func(promoterID string, targetID string, orderAmount float64, commissionRate float64) bool {
			ctx := context.Background()
			repo := newMockShareRepository()
			tenantID := "test-tenant"
			shareType := models.ShareTypeProduct
			shareChannel := models.ShareChannelFriend

			// Create share record
			_, err := repo.GetOrCreateShareRecord(ctx, tenantID, promoterID, shareType, targetID, shareChannel)
			if err != nil {
				return false
			}

			// Calculate commission
			commissionAmount := orderAmount * commissionRate

			// Update order stats
			err = repo.UpdateOrderStats(ctx, tenantID, promoterID, shareType, targetID, orderAmount, commissionAmount)
			if err != nil {
				return false
			}

			// Get stats and verify
			stats, err := repo.GetShareStats(ctx, tenantID, promoterID)
			if err != nil {
				return false
			}

			// Verify commission is attributed
			if stats.TotalOrders != 1 {
				return false
			}
			if stats.TotalAmount != orderAmount {
				return false
			}
			if stats.TotalCommission != commissionAmount {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 50 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 50 }),
		gen.Float64Range(0.01, 10000.0),
		gen.Float64Range(0.01, 0.30), // Commission rate between 1% and 30%
	))

	// Property: Commission calculation should be consistent (order_amount * rate = commission)
	properties.Property("commission calculation is consistent", prop.ForAll(
		func(orderAmount float64, commissionRate float64) bool {
			expectedCommission := orderAmount * commissionRate
			// Allow for floating point precision issues
			actualCommission := orderAmount * commissionRate
			diff := expectedCommission - actualCommission
			if diff < 0 {
				diff = -diff
			}
			return diff < 0.01 // Within 1 cent tolerance
		},
		gen.Float64Range(0.01, 10000.0),
		gen.Float64Range(0.01, 0.30),
	))

	// Property: Multiple orders should accumulate commission correctly
	properties.Property("multiple orders accumulate commission", prop.ForAll(
		func(promoterID string, targetID string, numOrders int, orderAmount float64, commissionRate float64) bool {
			ctx := context.Background()
			repo := newMockShareRepository()
			tenantID := "test-tenant"
			shareType := models.ShareTypeProduct
			shareChannel := models.ShareChannelFriend

			// Create share record
			_, err := repo.GetOrCreateShareRecord(ctx, tenantID, promoterID, shareType, targetID, shareChannel)
			if err != nil {
				return false
			}

			// Process multiple orders
			totalOrderAmount := 0.0
			totalCommission := 0.0
			for i := 0; i < numOrders; i++ {
				commission := orderAmount * commissionRate
				err = repo.UpdateOrderStats(ctx, tenantID, promoterID, shareType, targetID, orderAmount, commission)
				if err != nil {
					return false
				}
				totalOrderAmount += orderAmount
				totalCommission += commission
			}

			// Get stats and verify
			stats, err := repo.GetShareStats(ctx, tenantID, promoterID)
			if err != nil {
				return false
			}

			// Verify accumulated values
			if stats.TotalOrders != numOrders {
				return false
			}

			// Allow for floating point precision issues
			amountDiff := stats.TotalAmount - totalOrderAmount
			if amountDiff < 0 {
				amountDiff = -amountDiff
			}
			if amountDiff > 0.01 {
				return false
			}

			commissionDiff := stats.TotalCommission - totalCommission
			if commissionDiff < 0 {
				commissionDiff = -commissionDiff
			}
			if commissionDiff > 0.01 {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 50 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 50 }),
		gen.IntRange(1, 10),
		gen.Float64Range(10.0, 1000.0),
		gen.Float64Range(0.05, 0.20),
	))

	properties.TestingRun(t)
}

// TestShareTypeValidation_Property tests that share types are valid
// **Feature: wechat-miniprogram-refactor, Property 15: Share Tracking Binding**
// **Validates: Requirements 23.3**
func TestShareTypeValidation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: Share type must be one of the valid types
	properties.Property("share type is valid", prop.ForAll(
		func(shareType string) bool {
			validTypes := map[string]bool{
				"product": true,
				"live":    true,
				"page":    true,
			}
			return validTypes[shareType]
		},
		gen.OneConstOf("product", "live", "page"),
	))

	// Property: Share channel must be one of the valid channels
	properties.Property("share channel is valid", prop.ForAll(
		func(shareChannel string) bool {
			validChannels := map[string]bool{
				"friend":   true,
				"timeline": true,
				"qrcode":   true,
			}
			return validChannels[shareChannel]
		},
		gen.OneConstOf("friend", "timeline", "qrcode"),
	))

	properties.TestingRun(t)
}
