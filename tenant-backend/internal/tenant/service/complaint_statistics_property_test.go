package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 5: Statistics Count Consistency**
// **Validates: Requirements 6.1, 6.2**
//
// Property: For any statistics query, the sum of pending_count, processing_count,
// and processed_count SHALL equal total_count.

// ComplaintState represents the state of a complaint
type ComplaintState string

const (
	ComplaintStatePending    ComplaintState = "PENDING"
	ComplaintStateProcessing ComplaintState = "PROCESSING"
	ComplaintStateProcessed  ComplaintState = "PROCESSED"
)

// MockComplaint represents a complaint for testing
type MockComplaint struct {
	ID              string
	ComplaintID     string
	ComplaintTime   time.Time
	ComplaintState  ComplaintState
	SLABreached     bool
	FirstResponseAt *time.Time
}

// ComplaintStatistics represents the statistics result
type ComplaintStatistics struct {
	TotalCount       int     `json:"total_count"`
	PendingCount     int     `json:"pending_count"`
	ProcessingCount  int     `json:"processing_count"`
	ProcessedCount   int     `json:"processed_count"`
	SLAAtRiskCount   int     `json:"sla_at_risk_count"`
	SLABreachedCount int     `json:"sla_breached_count"`
	AvgResponseTime  float64 `json:"avg_response_time_hours"`
	SLAComplianceRate float64 `json:"sla_compliance_rate"`
}

// MockComplaintStore simulates the database for testing statistics
type MockComplaintStore struct {
	complaints []*MockComplaint
}

func NewMockComplaintStore() *MockComplaintStore {
	return &MockComplaintStore{
		complaints: make([]*MockComplaint, 0),
	}
}

func (s *MockComplaintStore) AddComplaint(c *MockComplaint) {
	s.complaints = append(s.complaints, c)
}

func (s *MockComplaintStore) Clear() {
	s.complaints = make([]*MockComplaint, 0)
}

// GetStatistics calculates statistics from the stored complaints
// This mirrors the logic that would be in ComplaintRepository.GetStatistics
func (s *MockComplaintStore) GetStatistics() *ComplaintStatistics {
	stats := &ComplaintStatistics{}
	
	for _, c := range s.complaints {
		stats.TotalCount++
		
		switch c.ComplaintState {
		case ComplaintStatePending:
			stats.PendingCount++
		case ComplaintStateProcessing:
			stats.ProcessingCount++
		case ComplaintStateProcessed:
			stats.ProcessedCount++
		}
		
		if c.SLABreached {
			stats.SLABreachedCount++
		}
		
		// Check if at risk (within 4 hours of SLA deadline)
		if c.ComplaintState != ComplaintStateProcessed && !c.SLABreached {
			slaDeadline := c.ComplaintTime.Add(24 * time.Hour)
			timeRemaining := time.Until(slaDeadline)
			if timeRemaining > 0 && timeRemaining <= 4*time.Hour {
				stats.SLAAtRiskCount++
			}
		}
	}
	
	// Calculate SLA compliance rate
	if stats.TotalCount > 0 {
		compliantCount := stats.TotalCount - stats.SLABreachedCount
		stats.SLAComplianceRate = float64(compliantCount) / float64(stats.TotalCount) * 100
	}
	
	return stats
}

// genComplaintState generates a random complaint state
func genComplaintState() gopter.Gen {
	return gen.OneConstOf(ComplaintStatePending, ComplaintStateProcessing, ComplaintStateProcessed)
}


// TestStatisticsCountConsistency_Property tests Property 5: Statistics Count Consistency
// **Feature: wechat-complaint, Property 5: Statistics Count Consistency**
// **Validates: Requirements 6.1, 6.2**
func TestStatisticsCountConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 100

	properties := gopter.NewProperties(parameters)

	// Property 1: Sum of status counts equals total count
	// For any set of complaints, pending_count + processing_count + processed_count == total_count
	properties.Property("sum of status counts equals total count", prop.ForAll(
		func(pendingCount, processingCount, processedCount int) bool {
			store := NewMockComplaintStore()
			
			// Add pending complaints
			for i := 0; i < pendingCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("pending_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_pending_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStatePending,
					SLABreached:    false,
				})
			}
			
			// Add processing complaints
			for i := 0; i < processingCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("processing_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_processing_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStateProcessing,
					SLABreached:    false,
				})
			}
			
			// Add processed complaints
			for i := 0; i < processedCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("processed_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_processed_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStateProcessed,
					SLABreached:    false,
				})
			}
			
			// Get statistics
			stats := store.GetStatistics()
			
			// Verify: sum of status counts equals total count
			sumOfCounts := stats.PendingCount + stats.ProcessingCount + stats.ProcessedCount
			return sumOfCounts == stats.TotalCount
		},
		gen.IntRange(0, 50),  // pending count
		gen.IntRange(0, 50),  // processing count
		gen.IntRange(0, 50),  // processed count
	))

	// Property 2: Individual status counts are accurate
	properties.Property("individual status counts are accurate", prop.ForAll(
		func(pendingCount, processingCount, processedCount int) bool {
			store := NewMockComplaintStore()
			
			// Add complaints with specific states
			for i := 0; i < pendingCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("pending_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_pending_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStatePending,
				})
			}
			
			for i := 0; i < processingCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("processing_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_processing_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStateProcessing,
				})
			}
			
			for i := 0; i < processedCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("processed_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_processed_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStateProcessed,
				})
			}
			
			stats := store.GetStatistics()
			
			// Verify each count matches expected
			return stats.PendingCount == pendingCount &&
				stats.ProcessingCount == processingCount &&
				stats.ProcessedCount == processedCount &&
				stats.TotalCount == pendingCount+processingCount+processedCount
		},
		gen.IntRange(0, 30),
		gen.IntRange(0, 30),
		gen.IntRange(0, 30),
	))

	// Property 3: Empty store returns zero counts
	properties.Property("empty store returns zero counts", prop.ForAll(
		func(_ int) bool {
			store := NewMockComplaintStore()
			stats := store.GetStatistics()
			
			return stats.TotalCount == 0 &&
				stats.PendingCount == 0 &&
				stats.ProcessingCount == 0 &&
				stats.ProcessedCount == 0 &&
				stats.SLABreachedCount == 0 &&
				stats.SLAAtRiskCount == 0
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 4: SLA breached count is subset of total
	properties.Property("SLA breached count is subset of total", prop.ForAll(
		func(totalCount int, breachedRatio int) bool {
			store := NewMockComplaintStore()
			
			// Calculate how many should be breached (0-100% ratio)
			breachedCount := (totalCount * (breachedRatio % 101)) / 100
			
			for i := 0; i < totalCount; i++ {
				isBreach := i < breachedCount
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("complaint_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_id_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStatePending,
					SLABreached:    isBreach,
				})
			}
			
			stats := store.GetStatistics()
			
			// SLA breached count should never exceed total count
			return stats.SLABreachedCount <= stats.TotalCount &&
				stats.SLABreachedCount == breachedCount
		},
		gen.IntRange(0, 50),  // total count
		gen.IntRange(0, 100), // breached ratio percentage
	))

	// Property 5: Statistics are deterministic
	properties.Property("statistics calculation is deterministic", prop.ForAll(
		func(pendingCount, processingCount, processedCount int) bool {
			store := NewMockComplaintStore()
			
			// Add complaints
			for i := 0; i < pendingCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("pending_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_pending_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStatePending,
				})
			}
			for i := 0; i < processingCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("processing_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_processing_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStateProcessing,
				})
			}
			for i := 0; i < processedCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("processed_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_processed_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStateProcessed,
				})
			}
			
			// Calculate statistics multiple times
			stats1 := store.GetStatistics()
			stats2 := store.GetStatistics()
			stats3 := store.GetStatistics()
			
			// All calculations should produce identical results
			return stats1.TotalCount == stats2.TotalCount &&
				stats2.TotalCount == stats3.TotalCount &&
				stats1.PendingCount == stats2.PendingCount &&
				stats2.PendingCount == stats3.PendingCount &&
				stats1.ProcessingCount == stats2.ProcessingCount &&
				stats2.ProcessingCount == stats3.ProcessingCount &&
				stats1.ProcessedCount == stats2.ProcessedCount &&
				stats2.ProcessedCount == stats3.ProcessedCount
		},
		gen.IntRange(0, 20),
		gen.IntRange(0, 20),
		gen.IntRange(0, 20),
	))

	// Property 6: SLA compliance rate is valid percentage
	properties.Property("SLA compliance rate is valid percentage", prop.ForAll(
		func(totalCount int, breachedCount int) bool {
			store := NewMockComplaintStore()
			
			// Ensure breached count doesn't exceed total
			actualBreached := breachedCount % (totalCount + 1)
			
			for i := 0; i < totalCount; i++ {
				store.AddComplaint(&MockComplaint{
					ID:             fmt.Sprintf("complaint_%d", i),
					ComplaintID:    fmt.Sprintf("complaint_id_%d", i),
					ComplaintTime:  time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintState: ComplaintStatePending,
					SLABreached:    i < actualBreached,
				})
			}
			
			stats := store.GetStatistics()
			
			// SLA compliance rate should be between 0 and 100
			if stats.TotalCount == 0 {
				return stats.SLAComplianceRate == 0
			}
			return stats.SLAComplianceRate >= 0 && stats.SLAComplianceRate <= 100
		},
		gen.IntRange(1, 50),  // total count (at least 1)
		gen.IntRange(0, 50),  // breached count
	))

	properties.TestingRun(t)
}
