package aliyun

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: traffic-optimization, Property 2: 时间范围查询正确性**
// **Validates: Requirements 1.4, 4.3**
// For any traffic query request, all returned data points' timestamps should be
// within the requested startTime and endTime range (inclusive).
func TestTimeRangeQueryCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for time ranges within valid bounds (up to 90 days)
	// Generate start time within the last 90 days
	startTimeGen := gen.Int64Range(1, 89).Map(func(daysAgo int64) time.Time {
		return time.Now().AddDate(0, 0, -int(daysAgo)).Truncate(time.Hour)
	})

	// Generator for duration (1 hour to 30 days)
	durationGen := gen.Int64Range(1, 720).Map(func(hours int64) time.Duration {
		return time.Duration(hours) * time.Hour
	})

	// Property: ValidateTimeRange accepts valid time ranges
	properties.Property("ValidateTimeRange accepts valid time ranges within 90 days", prop.ForAll(
		func(startTime time.Time, duration time.Duration) bool {
			endTime := startTime.Add(duration)
			
			// Ensure we don't exceed 90 days
			if endTime.Sub(startTime) > 90*24*time.Hour {
				return true // Skip this case
			}
			
			err := ValidateTimeRange(startTime, endTime)
			return err == nil
		},
		startTimeGen,
		durationGen,
	))

	// Property: End time must be after start time
	properties.Property("ValidateTimeRange rejects end time before start time", prop.ForAll(
		func(startTime time.Time, hoursBack int64) bool {
			endTime := startTime.Add(-time.Duration(hoursBack) * time.Hour)
			err := ValidateTimeRange(startTime, endTime)
			return err != nil
		},
		startTimeGen,
		gen.Int64Range(1, 100),
	))

	// Property: FilterDataByTimeRange only returns data within range
	properties.Property("FilterDataByTimeRange returns only data within specified range", prop.ForAll(
		func(startOffset, endOffset int64, dataPoints []int64) bool {
			baseTime := time.Now().Truncate(time.Hour)
			startTime := baseTime.Add(-time.Duration(startOffset) * time.Hour)
			endTime := baseTime.Add(-time.Duration(endOffset) * time.Hour)
			
			// Ensure valid range
			if endTime.Before(startTime) {
				startTime, endTime = endTime, startTime
			}
			
			// Create test data with timestamps
			type testData struct {
				timestamp time.Time
				value     int64
			}
			
			var data []testData
			for i, v := range dataPoints {
				// Spread data points across a wider range than the query
				ts := baseTime.Add(-time.Duration(i*2) * time.Hour)
				data = append(data, testData{timestamp: ts, value: v})
			}
			
			// Filter the data
			filtered := FilterDataByTimeRange(data, startTime, endTime, func(d testData) time.Time {
				return d.timestamp
			})
			
			// Verify all filtered data is within range
			for _, d := range filtered {
				if d.timestamp.Before(startTime) || d.timestamp.After(endTime) {
					return false
				}
			}
			
			return true
		},
		gen.Int64Range(1, 48),
		gen.Int64Range(0, 24),
		gen.SliceOfN(20, gen.Int64Range(0, 1000000)),
	))

	// Property: Time range validation is consistent
	properties.Property("time range validation is consistent for same inputs", prop.ForAll(
		func(startOffset, durationHours int64) bool {
			baseTime := time.Now().Truncate(time.Hour)
			startTime := baseTime.Add(-time.Duration(startOffset) * time.Hour)
			endTime := startTime.Add(time.Duration(durationHours) * time.Hour)
			
			err1 := ValidateTimeRange(startTime, endTime)
			err2 := ValidateTimeRange(startTime, endTime)
			
			// Both calls should return the same result
			return (err1 == nil) == (err2 == nil)
		},
		gen.Int64Range(0, 100),
		gen.Int64Range(1, 100),
	))

	properties.TestingRun(t)
}


// **Feature: traffic-optimization, Property 7: 历史数据查询范围限制**
// **Validates: Requirements 6.3**
// For any historical data sync request, when the time range exceeds 90 days,
// the system should reject the request and return an error.
func TestHistoryQueryRangeLimit_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for start time
	startTimeGen := gen.Int64Range(1, 365).Map(func(daysAgo int64) time.Time {
		return time.Now().AddDate(0, 0, -int(daysAgo)).Truncate(time.Hour)
	})

	// Property: Queries exceeding 90 days are rejected
	properties.Property("queries exceeding 90 days are rejected", prop.ForAll(
		func(startTime time.Time, extraDays int64) bool {
			// Create an end time that exceeds 90 days from start
			endTime := startTime.Add(time.Duration(90+extraDays) * 24 * time.Hour)
			
			err := ValidateTimeRange(startTime, endTime)
			return err == ErrHistoryQueryRangeExceeded
		},
		startTimeGen,
		gen.Int64Range(1, 100), // 1 to 100 extra days beyond 90
	))

	// Property: Queries within 90 days are accepted
	properties.Property("queries within 90 days are accepted", prop.ForAll(
		func(startTime time.Time, days int64) bool {
			// Create an end time within 90 days
			endTime := startTime.Add(time.Duration(days) * 24 * time.Hour)
			
			err := ValidateTimeRange(startTime, endTime)
			return err == nil
		},
		startTimeGen,
		gen.Int64Range(0, 89), // 0 to 89 days (within 90 day limit)
	))

	// Property: Exactly 90 days is accepted
	properties.Property("exactly 90 days is accepted", prop.ForAll(
		func(startTime time.Time) bool {
			endTime := startTime.Add(90 * 24 * time.Hour)
			
			err := ValidateTimeRange(startTime, endTime)
			return err == nil
		},
		startTimeGen,
	))

	// Property: 90 days + 1 second is rejected
	properties.Property("90 days plus 1 second is rejected", prop.ForAll(
		func(startTime time.Time) bool {
			endTime := startTime.Add(90*24*time.Hour + time.Second)
			
			err := ValidateTimeRange(startTime, endTime)
			return err == ErrHistoryQueryRangeExceeded
		},
		startTimeGen,
	))

	// Property: MaxHistoryQueryDays constant is 90
	properties.Property("MaxHistoryQueryDays constant equals 90", prop.ForAll(
		func(_ int) bool {
			return MaxHistoryQueryDays == 90
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestCalculatePercentages_Property tests the percentage calculation correctness
// **Feature: traffic-optimization, Property 3: 流量占比计算正确性**
// **Validates: Requirements 2.4, 4.1, 4.2, 7.3**
func TestCalculatePercentages_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for traffic values (non-negative)
	trafficValuesGen := gen.SliceOfN(5, gen.Int64Range(0, 1000000000))

	// Property: Percentages sum to 100% (with tolerance)
	properties.Property("percentages sum to 100% with tolerance", prop.ForAll(
		func(values []int64) bool {
			if len(values) == 0 {
				return true
			}
			
			percentages := CalculatePercentages(values)
			
			var sum float64
			for _, p := range percentages {
				sum += p
			}
			
			// Allow 0.01% tolerance for floating point errors
			diff := sum - 100.0
			if diff < 0 {
				diff = -diff
			}
			return diff <= 0.01
		},
		trafficValuesGen,
	))

	// Property: Each percentage is non-negative
	properties.Property("each percentage is non-negative", prop.ForAll(
		func(values []int64) bool {
			if len(values) == 0 {
				return true
			}
			
			percentages := CalculatePercentages(values)
			
			for _, p := range percentages {
				if p < 0 {
					return false
				}
			}
			return true
		},
		trafficValuesGen,
	))

	// Property: Each percentage is at most 100%
	properties.Property("each percentage is at most 100%", prop.ForAll(
		func(values []int64) bool {
			if len(values) == 0 {
				return true
			}
			
			percentages := CalculatePercentages(values)
			
			for _, p := range percentages {
				if p > 100.01 { // Allow small tolerance
					return false
				}
			}
			return true
		},
		trafficValuesGen,
	))

	// Property: Zero total distributes equally
	properties.Property("zero total distributes equally", prop.ForAll(
		func(count int) bool {
			if count <= 0 || count > 10 {
				return true
			}
			
			values := make([]int64, count)
			percentages := CalculatePercentages(values)
			
			expectedShare := 100.0 / float64(count)
			for _, p := range percentages {
				diff := p - expectedShare
				if diff < 0 {
					diff = -diff
				}
				if diff > 0.01 {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// Unit tests for basic functionality
func TestValidateTimeRange(t *testing.T) {
	tests := []struct {
		name      string
		startTime time.Time
		endTime   time.Time
		wantErr   bool
		errType   error
	}{
		{
			name:      "valid range within 90 days",
			startTime: time.Now().Add(-24 * time.Hour),
			endTime:   time.Now(),
			wantErr:   false,
		},
		{
			name:      "exactly 90 days",
			startTime: time.Now().Add(-90 * 24 * time.Hour),
			endTime:   time.Now(),
			wantErr:   false,
		},
		{
			name:      "exceeds 90 days",
			startTime: time.Now().Add(-91 * 24 * time.Hour),
			endTime:   time.Now(),
			wantErr:   true,
			errType:   ErrHistoryQueryRangeExceeded,
		},
		{
			name:      "end before start",
			startTime: time.Now(),
			endTime:   time.Now().Add(-24 * time.Hour),
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTimeRange(tt.startTime, tt.endTime)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTimeRange() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errType != nil && err != tt.errType {
				t.Errorf("ValidateTimeRange() error = %v, want %v", err, tt.errType)
			}
		})
	}
}

func TestCalculatePercentages(t *testing.T) {
	tests := []struct {
		name   string
		values []int64
		want   []float64
	}{
		{
			name:   "equal values",
			values: []int64{100, 100, 100},
			want:   []float64{33.333333333333336, 33.333333333333336, 33.333333333333336},
		},
		{
			name:   "single value",
			values: []int64{100},
			want:   []float64{100.0},
		},
		{
			name:   "zero values",
			values: []int64{0, 0, 0},
			want:   []float64{33.333333333333336, 33.333333333333336, 33.333333333333336},
		},
		{
			name:   "empty slice",
			values: []int64{},
			want:   []float64{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculatePercentages(tt.values)
			if len(got) != len(tt.want) {
				t.Errorf("CalculatePercentages() length = %v, want %v", len(got), len(tt.want))
				return
			}
			
			// Check sum is approximately 100 (or 0 for empty)
			var sum float64
			for _, p := range got {
				sum += p
			}
			if len(got) > 0 {
				diff := sum - 100.0
				if diff < 0 {
					diff = -diff
				}
				if diff > 0.01 {
					t.Errorf("CalculatePercentages() sum = %v, want ~100", sum)
				}
			}
		})
	}
}

func TestFormatAliyunTime(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	expected := "2024-01-15T10:30:00Z"
	
	result := formatAliyunTime(testTime)
	if result != expected {
		t.Errorf("formatAliyunTime() = %v, want %v", result, expected)
	}
}

func TestParseAliyunTime(t *testing.T) {
	input := "2024-01-15T10:30:00Z"
	expected := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	
	result, err := parseAliyunTime(input)
	if err != nil {
		t.Errorf("parseAliyunTime() error = %v", err)
		return
	}
	if !result.Equal(expected) {
		t.Errorf("parseAliyunTime() = %v, want %v", result, expected)
	}
}
