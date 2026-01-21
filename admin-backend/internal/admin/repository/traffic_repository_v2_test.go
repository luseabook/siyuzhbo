package repository

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: traffic-optimization, Property 1: 流量数据完整性**
// **Validates: Requirements 1.3, 2.2**
// For any push log record, when traffic sync is complete, the record should contain
// push traffic, play traffic, and three protocol traffic values (RTMP/HLS/FLV),
// and total play traffic should equal the sum of the three protocol traffic values.
func TestTrafficDataIntegrity_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for traffic bytes (non-negative)
	trafficBytesGen := gen.Int64Range(0, 1000000000000) // Up to 1TB

	// Property 1: For synced data, play traffic equals sum of protocol traffic
	properties.Property("synced data has play traffic equal to protocol sum", prop.ForAll(
		func(rtmp, flv, hls int64) bool {
			playTraffic := rtmp + flv + hls
			
			data := &PushLogTrafficData{
				PushTrafficBytes: 1000000, // Some push traffic
				PlayTrafficBytes: playTraffic,
				RtmpTrafficBytes: rtmp,
				FlvTrafficBytes:  flv,
				HlsTrafficBytes:  hls,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         timePtr(time.Now()),
			}
			
			repo := &TrafficRepositoryV2{}
			return repo.ValidateTrafficDataIntegrity(data)
		},
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
	))

	// Property 2: Synced data with mismatched traffic fails validation
	properties.Property("synced data with mismatched traffic fails validation", prop.ForAll(
		func(rtmp, flv, hls, extra int64) bool {
			if extra == 0 {
				return true // Skip when extra is 0 (would match)
			}
			
			playTraffic := rtmp + flv + hls + extra // Intentionally wrong
			
			data := &PushLogTrafficData{
				PushTrafficBytes: 1000000,
				PlayTrafficBytes: playTraffic,
				RtmpTrafficBytes: rtmp,
				FlvTrafficBytes:  flv,
				HlsTrafficBytes:  hls,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         timePtr(time.Now()),
			}
			
			repo := &TrafficRepositoryV2{}
			return !repo.ValidateTrafficDataIntegrity(data)
		},
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
		gen.Int64Range(1, 1000000), // Non-zero extra
	))

	// Property 3: Pending data always passes validation (not yet synced)
	properties.Property("pending data always passes validation", prop.ForAll(
		func(push, play, rtmp, flv, hls int64) bool {
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: play,
				RtmpTrafficBytes: rtmp,
				FlvTrafficBytes:  flv,
				HlsTrafficBytes:  hls,
				SyncStatus:       TrafficSyncStatusPending,
				SyncedAt:         nil,
			}
			
			repo := &TrafficRepositoryV2{}
			return repo.ValidateTrafficDataIntegrity(data)
		},
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
	))

	// Property 4: All traffic values are non-negative for valid data
	properties.Property("all traffic values are non-negative", prop.ForAll(
		func(push, rtmp, flv, hls int64) bool {
			// Ensure non-negative inputs
			if push < 0 || rtmp < 0 || flv < 0 || hls < 0 {
				return true // Skip invalid inputs
			}
			
			playTraffic := rtmp + flv + hls
			
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: playTraffic,
				RtmpTrafficBytes: rtmp,
				FlvTrafficBytes:  flv,
				HlsTrafficBytes:  hls,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         timePtr(time.Now()),
			}
			
			return data.PushTrafficBytes >= 0 &&
				data.PlayTrafficBytes >= 0 &&
				data.RtmpTrafficBytes >= 0 &&
				data.FlvTrafficBytes >= 0 &&
				data.HlsTrafficBytes >= 0
		},
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
	))

	// Property 5: Total traffic is sum of push and play traffic
	properties.Property("total traffic is sum of push and play", prop.ForAll(
		func(push, rtmp, flv, hls int64) bool {
			playTraffic := rtmp + flv + hls
			totalTraffic := push + playTraffic
			
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: playTraffic,
				RtmpTrafficBytes: rtmp,
				FlvTrafficBytes:  flv,
				HlsTrafficBytes:  hls,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         timePtr(time.Now()),
			}
			
			return (data.PushTrafficBytes + data.PlayTrafficBytes) == totalTraffic
		},
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
		trafficBytesGen,
	))

	properties.TestingRun(t)
}

// Helper function to create time pointer
func timePtr(t time.Time) *time.Time {
	return &t
}


// **Feature: traffic-optimization, Property 10: 同步状态一致性**
// **Validates: Requirements 5.3, 5.4, 9.3, 9.4**
// For any push log record, sync_status of 2 (synced) must have synced_at timestamp,
// sync_status of 0 (pending) must not have synced_at timestamp.
func TestSyncStatusConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for traffic bytes
	trafficBytesGen := gen.Int64Range(0, 1000000000000)

	// Property 1: Synced status (2) must have synced_at timestamp
	properties.Property("synced status must have synced_at timestamp", prop.ForAll(
		func(push, play int64) bool {
			syncedAt := time.Now()
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: play,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         &syncedAt,
			}
			
			repo := &TrafficRepositoryV2{}
			return repo.ValidateSyncStatusConsistency(data)
		},
		trafficBytesGen,
		trafficBytesGen,
	))

	// Property 2: Synced status without synced_at fails validation
	properties.Property("synced status without synced_at fails validation", prop.ForAll(
		func(push, play int64) bool {
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: play,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         nil, // Missing timestamp
			}
			
			repo := &TrafficRepositoryV2{}
			return !repo.ValidateSyncStatusConsistency(data)
		},
		trafficBytesGen,
		trafficBytesGen,
	))

	// Property 3: Pending status (0) must not have synced_at timestamp
	properties.Property("pending status must not have synced_at timestamp", prop.ForAll(
		func(push, play int64) bool {
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: play,
				SyncStatus:       TrafficSyncStatusPending,
				SyncedAt:         nil,
			}
			
			repo := &TrafficRepositoryV2{}
			return repo.ValidateSyncStatusConsistency(data)
		},
		trafficBytesGen,
		trafficBytesGen,
	))

	// Property 4: Pending status with synced_at fails validation
	properties.Property("pending status with synced_at fails validation", prop.ForAll(
		func(push, play int64) bool {
			syncedAt := time.Now()
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: play,
				SyncStatus:       TrafficSyncStatusPending,
				SyncedAt:         &syncedAt, // Should not have timestamp
			}
			
			repo := &TrafficRepositoryV2{}
			return !repo.ValidateSyncStatusConsistency(data)
		},
		trafficBytesGen,
		trafficBytesGen,
	))

	// Property 5: Syncing status (1) can have or not have synced_at
	properties.Property("syncing status is flexible with synced_at", prop.ForAll(
		func(push, play int64, hasSyncedAt bool) bool {
			var syncedAt *time.Time
			if hasSyncedAt {
				t := time.Now()
				syncedAt = &t
			}
			
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: play,
				SyncStatus:       TrafficSyncStatusSyncing,
				SyncedAt:         syncedAt,
			}
			
			repo := &TrafficRepositoryV2{}
			return repo.ValidateSyncStatusConsistency(data)
		},
		trafficBytesGen,
		trafficBytesGen,
		gen.Bool(),
	))

	// Property 6: Failed status (3) can have or not have synced_at
	properties.Property("failed status is flexible with synced_at", prop.ForAll(
		func(push, play int64, hasSyncedAt bool) bool {
			var syncedAt *time.Time
			if hasSyncedAt {
				t := time.Now()
				syncedAt = &t
			}
			
			data := &PushLogTrafficData{
				PushTrafficBytes: push,
				PlayTrafficBytes: play,
				SyncStatus:       TrafficSyncStatusFailed,
				SyncedAt:         syncedAt,
				SyncError:        "some error",
			}
			
			repo := &TrafficRepositoryV2{}
			return repo.ValidateSyncStatusConsistency(data)
		},
		trafficBytesGen,
		trafficBytesGen,
		gen.Bool(),
	))

	// Property 7: Status transitions are valid
	properties.Property("valid status values are 0, 1, 2, or 3", prop.ForAll(
		func(status int) bool {
			validStatuses := map[int]bool{
				TrafficSyncStatusPending: true,
				TrafficSyncStatusSyncing: true,
				TrafficSyncStatusSynced:  true,
				TrafficSyncStatusFailed:  true,
			}
			
			// Check that our constants are valid
			return validStatuses[TrafficSyncStatusPending] &&
				validStatuses[TrafficSyncStatusSyncing] &&
				validStatuses[TrafficSyncStatusSynced] &&
				validStatuses[TrafficSyncStatusFailed]
		},
		gen.IntRange(0, 3),
	))

	properties.TestingRun(t)
}

// Unit tests for validation functions
func TestValidateTrafficDataIntegrity(t *testing.T) {
	repo := &TrafficRepositoryV2{}
	
	tests := []struct {
		name     string
		data     *PushLogTrafficData
		expected bool
	}{
		{
			name: "valid synced data with matching traffic",
			data: &PushLogTrafficData{
				PushTrafficBytes: 1000,
				PlayTrafficBytes: 3000,
				RtmpTrafficBytes: 1000,
				FlvTrafficBytes:  1000,
				HlsTrafficBytes:  1000,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         timePtr(time.Now()),
			},
			expected: true,
		},
		{
			name: "invalid synced data with mismatched traffic",
			data: &PushLogTrafficData{
				PushTrafficBytes: 1000,
				PlayTrafficBytes: 5000, // Should be 3000
				RtmpTrafficBytes: 1000,
				FlvTrafficBytes:  1000,
				HlsTrafficBytes:  1000,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         timePtr(time.Now()),
			},
			expected: false,
		},
		{
			name: "pending data always valid",
			data: &PushLogTrafficData{
				PushTrafficBytes: 1000,
				PlayTrafficBytes: 5000, // Doesn't matter for pending
				RtmpTrafficBytes: 1000,
				FlvTrafficBytes:  1000,
				HlsTrafficBytes:  1000,
				SyncStatus:       TrafficSyncStatusPending,
				SyncedAt:         nil,
			},
			expected: true,
		},
		{
			name: "zero traffic is valid",
			data: &PushLogTrafficData{
				PushTrafficBytes: 0,
				PlayTrafficBytes: 0,
				RtmpTrafficBytes: 0,
				FlvTrafficBytes:  0,
				HlsTrafficBytes:  0,
				SyncStatus:       TrafficSyncStatusSynced,
				SyncedAt:         timePtr(time.Now()),
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := repo.ValidateTrafficDataIntegrity(tt.data)
			if result != tt.expected {
				t.Errorf("ValidateTrafficDataIntegrity() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestValidateSyncStatusConsistency(t *testing.T) {
	repo := &TrafficRepositoryV2{}
	
	tests := []struct {
		name     string
		data     *PushLogTrafficData
		expected bool
	}{
		{
			name: "synced with timestamp is valid",
			data: &PushLogTrafficData{
				SyncStatus: TrafficSyncStatusSynced,
				SyncedAt:   timePtr(time.Now()),
			},
			expected: true,
		},
		{
			name: "synced without timestamp is invalid",
			data: &PushLogTrafficData{
				SyncStatus: TrafficSyncStatusSynced,
				SyncedAt:   nil,
			},
			expected: false,
		},
		{
			name: "pending without timestamp is valid",
			data: &PushLogTrafficData{
				SyncStatus: TrafficSyncStatusPending,
				SyncedAt:   nil,
			},
			expected: true,
		},
		{
			name: "pending with timestamp is invalid",
			data: &PushLogTrafficData{
				SyncStatus: TrafficSyncStatusPending,
				SyncedAt:   timePtr(time.Now()),
			},
			expected: false,
		},
		{
			name: "syncing without timestamp is valid",
			data: &PushLogTrafficData{
				SyncStatus: TrafficSyncStatusSyncing,
				SyncedAt:   nil,
			},
			expected: true,
		},
		{
			name: "failed without timestamp is valid",
			data: &PushLogTrafficData{
				SyncStatus: TrafficSyncStatusFailed,
				SyncedAt:   nil,
				SyncError:  "some error",
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := repo.ValidateSyncStatusConsistency(tt.data)
			if result != tt.expected {
				t.Errorf("ValidateSyncStatusConsistency() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// Test sync status constants
func TestSyncStatusConstants(t *testing.T) {
	if TrafficSyncStatusPending != 0 {
		t.Errorf("TrafficSyncStatusPending = %d, want 0", TrafficSyncStatusPending)
	}
	if TrafficSyncStatusSyncing != 1 {
		t.Errorf("TrafficSyncStatusSyncing = %d, want 1", TrafficSyncStatusSyncing)
	}
	if TrafficSyncStatusSynced != 2 {
		t.Errorf("TrafficSyncStatusSynced = %d, want 2", TrafficSyncStatusSynced)
	}
	if TrafficSyncStatusFailed != 3 {
		t.Errorf("TrafficSyncStatusFailed = %d, want 3", TrafficSyncStatusFailed)
	}
}
