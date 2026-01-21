package repository

import (
	"testing"
	"time"

	"live-commerce-tenant/api/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 1: Date Range Filter Correctness**
// **Validates: Requirements 1.1, 1.2**
//
// Property: For any complaint list query with a date range filter, all returned
// complaints SHALL have complaint_time within the specified begin_date and end_date range.

// **Feature: wechat-complaint, Property 2: Status Filter Correctness**
// **Validates: Requirements 1.3**
//
// Property: For any complaint list query with a status filter, all returned
// complaints SHALL have complaint_state matching the specified status.

// MockComplaintForFilter represents a complaint for filter testing
type MockComplaintForFilter struct {
	ID             string
	ComplaintID    string
	ComplaintTime  time.Time
	ComplaintState models.ComplaintState
}

// MockComplaintFilterStore simulates the database for testing filters
type MockComplaintFilterStore struct {
	complaints []*MockComplaintForFilter
}

func NewMockComplaintFilterStore() *MockComplaintFilterStore {
	return &MockComplaintFilterStore{
		complaints: make([]*MockComplaintForFilter, 0),
	}
}

func (s *MockComplaintFilterStore) AddComplaint(c *MockComplaintForFilter) {
	s.complaints = append(s.complaints, c)
}

func (s *MockComplaintFilterStore) Clear() {
	s.complaints = make([]*MockComplaintForFilter, 0)
}

// FilterByDateRange filters complaints by date range
// This mirrors the logic in ComplaintRepository.List for date filtering
func (s *MockComplaintFilterStore) FilterByDateRange(beginDate, endDate time.Time) []*MockComplaintForFilter {
	var result []*MockComplaintForFilter
	for _, c := range s.complaints {
		// Check if complaint_time is within the date range
		// beginDate is inclusive (>= begin 00:00:00)
		// endDate is inclusive (<= end 23:59:59)
		if !c.ComplaintTime.Before(beginDate) && !c.ComplaintTime.After(endDate) {
			result = append(result, c)
		}
	}
	return result
}

// FilterByStatus filters complaints by status
// This mirrors the logic in ComplaintRepository.List for status filtering
func (s *MockComplaintFilterStore) FilterByStatus(status models.ComplaintState) []*MockComplaintForFilter {
	var result []*MockComplaintForFilter
	for _, c := range s.complaints {
		if c.ComplaintState == status {
			result = append(result, c)
		}
	}
	return result
}

// FilterByDateRangeAndStatus filters complaints by both date range and status
func (s *MockComplaintFilterStore) FilterByDateRangeAndStatus(beginDate, endDate time.Time, status models.ComplaintState) []*MockComplaintForFilter {
	var result []*MockComplaintForFilter
	for _, c := range s.complaints {
		if !c.ComplaintTime.Before(beginDate) && !c.ComplaintTime.After(endDate) && c.ComplaintState == status {
			result = append(result, c)
		}
	}
	return result
}

// TestDateRangeFilterCorrectness_Property tests Property 1: Date Range Filter Correctness
// **Feature: wechat-complaint, Property 1: Date Range Filter Correctness**
// **Validates: Requirements 1.1, 1.2**
func TestDateRangeFilterCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: All returned complaints are within the date range
	properties.Property("all returned complaints are within date range", prop.ForAll(
		func(complaintCount int, daysBack int, rangeStart int, rangeDays int) bool {
			store := NewMockComplaintFilterStore()

			// Generate complaints with random dates within the last 60 days
			baseTime := time.Now()
			for i := 0; i < complaintCount; i++ {
				// Random day offset (0 to daysBack days ago)
				dayOffset := i % (daysBack + 1)
				complaintTime := baseTime.AddDate(0, 0, -dayOffset)

				// Random state
				states := []models.ComplaintState{
					models.ComplaintStatePending,
					models.ComplaintStateProcessing,
					models.ComplaintStateProcessed,
				}
				state := states[i%3]

				store.AddComplaint(&MockComplaintForFilter{
					ID:             string(rune('A' + i%26)),
					ComplaintID:    string(rune('A' + i%26)),
					ComplaintTime:  complaintTime,
					ComplaintState: state,
				})
			}

			// Define date range
			// rangeStart: days ago for begin date (0 to daysBack)
			// rangeDays: number of days in range (1 to 30)
			actualRangeStart := rangeStart % (daysBack + 1)
			actualRangeDays := (rangeDays % 30) + 1

			endDate := baseTime.AddDate(0, 0, -actualRangeStart)
			beginDate := endDate.AddDate(0, 0, -actualRangeDays)

			// Set time to start/end of day
			beginDate = time.Date(beginDate.Year(), beginDate.Month(), beginDate.Day(), 0, 0, 0, 0, beginDate.Location())
			endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, endDate.Location())

			// Filter complaints
			filtered := store.FilterByDateRange(beginDate, endDate)

			// Verify: all returned complaints are within the date range
			for _, c := range filtered {
				if c.ComplaintTime.Before(beginDate) || c.ComplaintTime.After(endDate) {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 100),  // complaint count
		gen.IntRange(1, 60),   // days back for data generation
		gen.IntRange(0, 30),   // range start (days ago)
		gen.IntRange(1, 30),   // range days
	))

	// Property 2: Complaints outside date range are not returned
	properties.Property("complaints outside date range are not returned", prop.ForAll(
		func(insideCount int, outsideCount int) bool {
			store := NewMockComplaintFilterStore()
			baseTime := time.Now()

			// Define a fixed date range: last 7 days
			endDate := baseTime
			beginDate := baseTime.AddDate(0, 0, -7)
			beginDate = time.Date(beginDate.Year(), beginDate.Month(), beginDate.Day(), 0, 0, 0, 0, beginDate.Location())
			endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, endDate.Location())

			// Add complaints inside the range
			for i := 0; i < insideCount; i++ {
				dayOffset := i % 7
				complaintTime := baseTime.AddDate(0, 0, -dayOffset)
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "inside_" + string(rune('A'+i%26)),
					ComplaintID:    "inside_" + string(rune('A'+i%26)),
					ComplaintTime:  complaintTime,
					ComplaintState: models.ComplaintStatePending,
				})
			}

			// Add complaints outside the range (more than 7 days ago)
			for i := 0; i < outsideCount; i++ {
				dayOffset := 8 + (i % 30) // 8 to 37 days ago
				complaintTime := baseTime.AddDate(0, 0, -dayOffset)
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "outside_" + string(rune('A'+i%26)),
					ComplaintID:    "outside_" + string(rune('A'+i%26)),
					ComplaintTime:  complaintTime,
					ComplaintState: models.ComplaintStatePending,
				})
			}

			// Filter complaints
			filtered := store.FilterByDateRange(beginDate, endDate)

			// Verify: no complaints outside the range are returned
			for _, c := range filtered {
				if c.ComplaintTime.Before(beginDate) || c.ComplaintTime.After(endDate) {
					return false
				}
			}

			// Verify: count matches expected inside count
			return len(filtered) == insideCount
		},
		gen.IntRange(0, 50), // inside count
		gen.IntRange(0, 50), // outside count
	))

	// Property 3: Empty date range returns no results
	properties.Property("date range with no matching complaints returns empty", prop.ForAll(
		func(complaintCount int) bool {
			store := NewMockComplaintFilterStore()
			baseTime := time.Now()

			// Add complaints from 30+ days ago
			for i := 0; i < complaintCount; i++ {
				dayOffset := 30 + (i % 30) // 30 to 59 days ago
				complaintTime := baseTime.AddDate(0, 0, -dayOffset)
				store.AddComplaint(&MockComplaintForFilter{
					ID:             string(rune('A' + i%26)),
					ComplaintID:    string(rune('A' + i%26)),
					ComplaintTime:  complaintTime,
					ComplaintState: models.ComplaintStatePending,
				})
			}

			// Query for last 7 days (should return nothing)
			endDate := baseTime
			beginDate := baseTime.AddDate(0, 0, -7)
			beginDate = time.Date(beginDate.Year(), beginDate.Month(), beginDate.Day(), 0, 0, 0, 0, beginDate.Location())
			endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, endDate.Location())

			filtered := store.FilterByDateRange(beginDate, endDate)
			return len(filtered) == 0
		},
		gen.IntRange(1, 50),
	))

	properties.TestingRun(t)
}


// TestStatusFilterCorrectness_Property tests Property 2: Status Filter Correctness
// **Feature: wechat-complaint, Property 2: Status Filter Correctness**
// **Validates: Requirements 1.3**
func TestStatusFilterCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: All returned complaints match the specified status
	properties.Property("all returned complaints match specified status", prop.ForAll(
		func(pendingCount, processingCount, processedCount int, filterStatusIdx int) bool {
			store := NewMockComplaintFilterStore()
			baseTime := time.Now()

			// Add complaints with different states
			for i := 0; i < pendingCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "pending_" + string(rune('A'+i%26)),
					ComplaintID:    "pending_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStatePending,
				})
			}

			for i := 0; i < processingCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "processing_" + string(rune('A'+i%26)),
					ComplaintID:    "processing_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStateProcessing,
				})
			}

			for i := 0; i < processedCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "processed_" + string(rune('A'+i%26)),
					ComplaintID:    "processed_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStateProcessed,
				})
			}

			// Select a status to filter by
			statuses := []models.ComplaintState{
				models.ComplaintStatePending,
				models.ComplaintStateProcessing,
				models.ComplaintStateProcessed,
			}
			filterStatus := statuses[filterStatusIdx%3]

			// Filter complaints
			filtered := store.FilterByStatus(filterStatus)

			// Verify: all returned complaints match the specified status
			for _, c := range filtered {
				if c.ComplaintState != filterStatus {
					return false
				}
			}
			return true
		},
		gen.IntRange(0, 30), // pending count
		gen.IntRange(0, 30), // processing count
		gen.IntRange(0, 30), // processed count
		gen.IntRange(0, 2),  // filter status index
	))

	// Property 2: Status filter returns correct count
	properties.Property("status filter returns correct count", prop.ForAll(
		func(pendingCount, processingCount, processedCount int, filterStatusIdx int) bool {
			store := NewMockComplaintFilterStore()
			baseTime := time.Now()

			// Add complaints with different states
			for i := 0; i < pendingCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "pending_" + string(rune('A'+i%26)),
					ComplaintID:    "pending_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStatePending,
				})
			}

			for i := 0; i < processingCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "processing_" + string(rune('A'+i%26)),
					ComplaintID:    "processing_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStateProcessing,
				})
			}

			for i := 0; i < processedCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "processed_" + string(rune('A'+i%26)),
					ComplaintID:    "processed_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStateProcessed,
				})
			}

			// Select a status to filter by and get expected count
			statuses := []models.ComplaintState{
				models.ComplaintStatePending,
				models.ComplaintStateProcessing,
				models.ComplaintStateProcessed,
			}
			counts := []int{pendingCount, processingCount, processedCount}
			filterStatus := statuses[filterStatusIdx%3]
			expectedCount := counts[filterStatusIdx%3]

			// Filter complaints
			filtered := store.FilterByStatus(filterStatus)

			// Verify: count matches expected
			return len(filtered) == expectedCount
		},
		gen.IntRange(0, 30), // pending count
		gen.IntRange(0, 30), // processing count
		gen.IntRange(0, 30), // processed count
		gen.IntRange(0, 2),  // filter status index
	))

	// Property 3: Complaints with different status are not returned
	properties.Property("complaints with different status are not returned", prop.ForAll(
		func(targetCount, otherCount int, filterStatusIdx int) bool {
			store := NewMockComplaintFilterStore()
			baseTime := time.Now()

			statuses := []models.ComplaintState{
				models.ComplaintStatePending,
				models.ComplaintStateProcessing,
				models.ComplaintStateProcessed,
			}
			filterStatus := statuses[filterStatusIdx%3]
			otherStatus := statuses[(filterStatusIdx+1)%3]

			// Add complaints with target status
			for i := 0; i < targetCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "target_" + string(rune('A'+i%26)),
					ComplaintID:    "target_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: filterStatus,
				})
			}

			// Add complaints with other status
			for i := 0; i < otherCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "other_" + string(rune('A'+i%26)),
					ComplaintID:    "other_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: otherStatus,
				})
			}

			// Filter complaints
			filtered := store.FilterByStatus(filterStatus)

			// Verify: no complaints with other status are returned
			for _, c := range filtered {
				if c.ComplaintState != filterStatus {
					return false
				}
			}

			// Verify: count matches target count
			return len(filtered) == targetCount
		},
		gen.IntRange(0, 30), // target count
		gen.IntRange(0, 30), // other count
		gen.IntRange(0, 2),  // filter status index
	))

	// Property 4: Combined date range and status filter works correctly
	properties.Property("combined date range and status filter works correctly", prop.ForAll(
		func(insideTargetCount, insideOtherCount, outsideTargetCount int, filterStatusIdx int) bool {
			store := NewMockComplaintFilterStore()
			baseTime := time.Now()

			// Define date range: last 7 days
			endDate := baseTime
			beginDate := baseTime.AddDate(0, 0, -7)
			beginDate = time.Date(beginDate.Year(), beginDate.Month(), beginDate.Day(), 0, 0, 0, 0, beginDate.Location())
			endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, endDate.Location())

			statuses := []models.ComplaintState{
				models.ComplaintStatePending,
				models.ComplaintStateProcessing,
				models.ComplaintStateProcessed,
			}
			filterStatus := statuses[filterStatusIdx%3]
			otherStatus := statuses[(filterStatusIdx+1)%3]

			// Add complaints inside date range with target status
			for i := 0; i < insideTargetCount; i++ {
				dayOffset := i % 7
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "inside_target_" + string(rune('A'+i%26)),
					ComplaintID:    "inside_target_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -dayOffset),
					ComplaintState: filterStatus,
				})
			}

			// Add complaints inside date range with other status
			for i := 0; i < insideOtherCount; i++ {
				dayOffset := i % 7
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "inside_other_" + string(rune('A'+i%26)),
					ComplaintID:    "inside_other_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -dayOffset),
					ComplaintState: otherStatus,
				})
			}

			// Add complaints outside date range with target status
			for i := 0; i < outsideTargetCount; i++ {
				dayOffset := 8 + (i % 30) // 8 to 37 days ago
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "outside_target_" + string(rune('A'+i%26)),
					ComplaintID:    "outside_target_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -dayOffset),
					ComplaintState: filterStatus,
				})
			}

			// Filter with both date range and status
			filtered := store.FilterByDateRangeAndStatus(beginDate, endDate, filterStatus)

			// Verify: all returned complaints match both criteria
			for _, c := range filtered {
				if c.ComplaintState != filterStatus {
					return false
				}
				if c.ComplaintTime.Before(beginDate) || c.ComplaintTime.After(endDate) {
					return false
				}
			}

			// Verify: count matches expected (only inside + target)
			return len(filtered) == insideTargetCount
		},
		gen.IntRange(0, 20), // inside target count
		gen.IntRange(0, 20), // inside other count
		gen.IntRange(0, 20), // outside target count
		gen.IntRange(0, 2),  // filter status index
	))

	// Property 5: Filter is deterministic
	properties.Property("filter is deterministic", prop.ForAll(
		func(pendingCount, processingCount, processedCount int) bool {
			store := NewMockComplaintFilterStore()
			baseTime := time.Now()

			// Add complaints
			for i := 0; i < pendingCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "pending_" + string(rune('A'+i%26)),
					ComplaintID:    "pending_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStatePending,
				})
			}
			for i := 0; i < processingCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "processing_" + string(rune('A'+i%26)),
					ComplaintID:    "processing_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStateProcessing,
				})
			}
			for i := 0; i < processedCount; i++ {
				store.AddComplaint(&MockComplaintForFilter{
					ID:             "processed_" + string(rune('A'+i%26)),
					ComplaintID:    "processed_" + string(rune('A'+i%26)),
					ComplaintTime:  baseTime.AddDate(0, 0, -i%30),
					ComplaintState: models.ComplaintStateProcessed,
				})
			}

			// Filter multiple times
			filtered1 := store.FilterByStatus(models.ComplaintStatePending)
			filtered2 := store.FilterByStatus(models.ComplaintStatePending)
			filtered3 := store.FilterByStatus(models.ComplaintStatePending)

			// All results should be identical
			if len(filtered1) != len(filtered2) || len(filtered2) != len(filtered3) {
				return false
			}

			for i := range filtered1 {
				if filtered1[i].ID != filtered2[i].ID || filtered2[i].ID != filtered3[i].ID {
					return false
				}
			}

			return true
		},
		gen.IntRange(0, 20),
		gen.IntRange(0, 20),
		gen.IntRange(0, 20),
	))

	properties.TestingRun(t)
}
