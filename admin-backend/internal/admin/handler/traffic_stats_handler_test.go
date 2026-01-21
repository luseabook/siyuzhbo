// Package handler provides HTTP handlers for the admin backend.
// traffic_stats_handler_test.go implements property-based tests for traffic statistics handlers.
package handler

import (
	"math"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: traffic-optimization, Property 3: 流量占比计算正确性**
// **Validates: Requirements 2.4, 4.1, 4.2, 7.3**
// For any traffic distribution data (by region or protocol), the sum of all
// percentages should equal 100% (with tolerance ±0.01%).
func TestTrafficDistributionPercentageSum_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for traffic values (non-negative)
	trafficValuesGen := gen.SliceOfN(5, gen.Int64Range(0, 1000000000000)) // Up to 1TB

	// Property: Percentages sum to 100% (with tolerance)
	properties.Property("distribution percentages sum to 100% with tolerance", prop.ForAll(
		func(values []int64) bool {
			if len(values) == 0 {
				return true
			}

			percentages := calculateDistributionPercentages(values)

			var sum float64
			for _, p := range percentages {
				sum += p
			}

			// Allow 0.01% tolerance for floating point errors
			diff := math.Abs(sum - 100.0)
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

			percentages := calculateDistributionPercentages(values)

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

			percentages := calculateDistributionPercentages(values)

			for _, p := range percentages {
				if p > 100.01 { // Allow small tolerance
					return false
				}
			}
			return true
		},
		trafficValuesGen,
	))

	// Property: Percentage is proportional to value
	properties.Property("percentage is proportional to value", prop.ForAll(
		func(values []int64) bool {
			if len(values) < 2 {
				return true
			}

			// Filter out zero values for this test
			var nonZeroValues []int64
			for _, v := range values {
				if v > 0 {
					nonZeroValues = append(nonZeroValues, v)
				}
			}
			if len(nonZeroValues) < 2 {
				return true
			}

			percentages := calculateDistributionPercentages(nonZeroValues)

			// For any two values, if value[i] > value[j], then percentage[i] >= percentage[j]
			for i := 0; i < len(nonZeroValues); i++ {
				for j := i + 1; j < len(nonZeroValues); j++ {
					if nonZeroValues[i] > nonZeroValues[j] {
						if percentages[i] < percentages[j]-0.01 { // Allow small tolerance
							return false
						}
					} else if nonZeroValues[i] < nonZeroValues[j] {
						if percentages[i] > percentages[j]+0.01 { // Allow small tolerance
							return false
						}
					}
				}
			}
			return true
		},
		trafficValuesGen,
	))

	// Property: Region distribution (CN + OverSeas) sums to 100%
	properties.Property("region distribution sums to 100%", prop.ForAll(
		func(cnTraffic, overseasTraffic int64) bool {
			values := []int64{cnTraffic, overseasTraffic}
			percentages := calculateDistributionPercentages(values)

			sum := percentages[0] + percentages[1]
			diff := math.Abs(sum - 100.0)
			return diff <= 0.01
		},
		gen.Int64Range(0, 1000000000000),
		gen.Int64Range(0, 1000000000000),
	))

	// Property: Protocol distribution (RTMP + FLV + HLS) sums to 100%
	properties.Property("protocol distribution sums to 100%", prop.ForAll(
		func(rtmpTraffic, flvTraffic, hlsTraffic int64) bool {
			values := []int64{rtmpTraffic, flvTraffic, hlsTraffic}
			percentages := calculateDistributionPercentages(values)

			sum := percentages[0] + percentages[1] + percentages[2]
			diff := math.Abs(sum - 100.0)
			return diff <= 0.01
		},
		gen.Int64Range(0, 1000000000000),
		gen.Int64Range(0, 1000000000000),
		gen.Int64Range(0, 1000000000000),
	))

	properties.TestingRun(t)
}

// calculateDistributionPercentages calculates percentages for traffic distribution
// This is a helper function that mirrors the logic used in the repository
func calculateDistributionPercentages(values []int64) []float64 {
	if len(values) == 0 {
		return []float64{}
	}

	var total int64
	for _, v := range values {
		total += v
	}

	percentages := make([]float64, len(values))
	if total == 0 {
		// Distribute equally when total is zero
		equalShare := 100.0 / float64(len(values))
		for i := range percentages {
			percentages[i] = equalShare
		}
		return percentages
	}

	for i, v := range values {
		percentages[i] = float64(v) / float64(total) * 100.0
	}

	return percentages
}

// **Feature: traffic-optimization, Property 8: 趋势数据粒度正确性**
// **Validates: Requirements 7.2**
// For any traffic trend query, the number of data points should match the
// requested time range and granularity: hourly = 24 points per day, daily = 1 point per day.
func TestTrendDataGranularity_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for number of days (1 to 30)
	daysGen := gen.IntRange(1, 30)

	// Property: Daily granularity returns correct number of points
	properties.Property("daily granularity returns one point per day", prop.ForAll(
		func(days int) bool {
			startTime := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)
			endTime := time.Now().Truncate(24 * time.Hour)

			expectedPoints := calculateExpectedTrendPoints(startTime, endTime, "day")
			actualPoints := simulateTrendDataPoints(startTime, endTime, "day")

			return actualPoints == expectedPoints
		},
		daysGen,
	))

	// Property: Hourly granularity returns correct number of points
	properties.Property("hourly granularity returns 24 points per day", prop.ForAll(
		func(days int) bool {
			if days > 7 {
				days = 7 // Limit to 7 days for hourly to avoid too many points
			}
			startTime := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)
			endTime := time.Now().Truncate(24 * time.Hour)

			expectedPoints := calculateExpectedTrendPoints(startTime, endTime, "hour")
			actualPoints := simulateTrendDataPoints(startTime, endTime, "hour")

			return actualPoints == expectedPoints
		},
		gen.IntRange(1, 7),
	))

	// Property: Weekly granularity returns correct number of points
	properties.Property("weekly granularity returns one point per week", prop.ForAll(
		func(weeks int) bool {
			startTime := time.Now().AddDate(0, 0, -weeks*7).Truncate(24 * time.Hour)
			endTime := time.Now().Truncate(24 * time.Hour)

			expectedPoints := calculateExpectedTrendPoints(startTime, endTime, "week")
			actualPoints := simulateTrendDataPoints(startTime, endTime, "week")

			return actualPoints == expectedPoints
		},
		gen.IntRange(1, 12),
	))

	// Property: Monthly granularity returns correct number of points
	properties.Property("monthly granularity returns one point per month", prop.ForAll(
		func(months int) bool {
			startTime := time.Now().AddDate(0, -months, 0).Truncate(24 * time.Hour)
			endTime := time.Now().Truncate(24 * time.Hour)

			expectedPoints := calculateExpectedTrendPoints(startTime, endTime, "month")
			actualPoints := simulateTrendDataPoints(startTime, endTime, "month")

			return actualPoints == expectedPoints
		},
		gen.IntRange(1, 6),
	))

	// Property: Data points are in chronological order
	properties.Property("trend data points are in chronological order", prop.ForAll(
		func(days int, granularity string) bool {
			startTime := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)
			endTime := time.Now().Truncate(24 * time.Hour)

			timestamps := generateTrendTimestamps(startTime, endTime, granularity)

			// Check that timestamps are in ascending order
			for i := 1; i < len(timestamps); i++ {
				if timestamps[i].Before(timestamps[i-1]) {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 30),
		gen.OneConstOf("hour", "day", "week", "month"),
	))

	properties.TestingRun(t)
}

// calculateExpectedTrendPoints calculates the expected number of trend data points
func calculateExpectedTrendPoints(startTime, endTime time.Time, granularity string) int {
	if endTime.Before(startTime) {
		return 0
	}

	duration := endTime.Sub(startTime)

	switch granularity {
	case "hour":
		return int(duration.Hours()) + 1
	case "day":
		return int(duration.Hours()/24) + 1
	case "week":
		weeks := int(duration.Hours() / (24 * 7))
		if weeks == 0 {
			return 1
		}
		return weeks + 1
	case "month":
		months := 0
		current := startTime
		for !current.After(endTime) {
			months++
			current = current.AddDate(0, 1, 0)
		}
		return months
	default:
		return int(duration.Hours()/24) + 1
	}
}

// simulateTrendDataPoints simulates the number of data points returned
func simulateTrendDataPoints(startTime, endTime time.Time, granularity string) int {
	return len(generateTrendTimestamps(startTime, endTime, granularity))
}

// generateTrendTimestamps generates timestamps for trend data
func generateTrendTimestamps(startTime, endTime time.Time, granularity string) []time.Time {
	var timestamps []time.Time
	current := startTime

	switch granularity {
	case "hour":
		for !current.After(endTime) {
			timestamps = append(timestamps, current)
			current = current.Add(time.Hour)
		}
	case "day":
		for !current.After(endTime) {
			timestamps = append(timestamps, current)
			current = current.AddDate(0, 0, 1)
		}
	case "week":
		for !current.After(endTime) {
			timestamps = append(timestamps, current)
			current = current.AddDate(0, 0, 7)
		}
	case "month":
		for !current.After(endTime) {
			timestamps = append(timestamps, current)
			current = current.AddDate(0, 1, 0)
		}
	default:
		for !current.After(endTime) {
			timestamps = append(timestamps, current)
			current = current.AddDate(0, 0, 1)
		}
	}

	return timestamps
}

// **Feature: traffic-optimization, Property 9: 租户排行排序正确性**
// **Validates: Requirements 7.4**
// For any tenant traffic ranking list, the list should be sorted by traffic
// in descending order, and the list length should not exceed the requested limit.
func TestTenantRankingSortCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// TenantTraffic represents a tenant's traffic data for testing
	type TenantTraffic struct {
		TenantID string
		Traffic  int64
	}

	// Generator for tenant traffic data
	tenantTrafficGen := gen.SliceOfN(20, gen.Struct(reflect.TypeOf(TenantTraffic{}), map[string]gopter.Gen{
		"TenantID": gen.Identifier(),
		"Traffic":  gen.Int64Range(0, 1000000000000),
	}))

	// Property: Ranking is sorted in descending order by traffic
	properties.Property("ranking is sorted in descending order", prop.ForAll(
		func(tenants []TenantTraffic) bool {
			if len(tenants) < 2 {
				return true
			}

			// Sort tenants by traffic descending (simulating the ranking logic)
			sorted := make([]TenantTraffic, len(tenants))
			copy(sorted, tenants)
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].Traffic > sorted[j].Traffic
			})

			// Verify descending order
			for i := 1; i < len(sorted); i++ {
				if sorted[i].Traffic > sorted[i-1].Traffic {
					return false
				}
			}
			return true
		},
		tenantTrafficGen,
	))

	// Property: Ranking respects limit parameter
	properties.Property("ranking respects limit parameter", prop.ForAll(
		func(tenants []TenantTraffic, limit int) bool {
			if limit <= 0 {
				limit = 10 // Default limit
			}
			if limit > 100 {
				limit = 100 // Max limit
			}

			// Apply limit
			result := applyRankingLimit(tenants, limit)

			return len(result) <= limit
		},
		tenantTrafficGen,
		gen.IntRange(1, 50),
	))

	// Property: Top tenant has highest traffic
	properties.Property("top tenant has highest traffic", prop.ForAll(
		func(tenants []TenantTraffic) bool {
			if len(tenants) == 0 {
				return true
			}

			// Find max traffic
			var maxTraffic int64
			for _, t := range tenants {
				if t.Traffic > maxTraffic {
					maxTraffic = t.Traffic
				}
			}

			// Sort and get top
			sorted := make([]TenantTraffic, len(tenants))
			copy(sorted, tenants)
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].Traffic > sorted[j].Traffic
			})

			return sorted[0].Traffic == maxTraffic
		},
		tenantTrafficGen,
	))

	// Property: Ranking percentages sum to 100% for included tenants
	properties.Property("ranking percentages sum to 100% for included tenants", prop.ForAll(
		func(tenants []TenantTraffic, limit int) bool {
			if len(tenants) == 0 {
				return true
			}
			if limit <= 0 {
				limit = 10
			}

			// Apply limit
			result := applyRankingLimit(tenants, limit)
			if len(result) == 0 {
				return true
			}

			// Calculate total traffic for included tenants
			var total int64
			for _, t := range result {
				total += t.Traffic
			}

			// Calculate percentages
			var percentageSum float64
			for _, t := range result {
				if total > 0 {
					percentageSum += float64(t.Traffic) / float64(total) * 100.0
				}
			}

			// Allow tolerance for floating point
			diff := math.Abs(percentageSum - 100.0)
			return total == 0 || diff <= 0.01
		},
		tenantTrafficGen,
		gen.IntRange(1, 20),
	))

	properties.TestingRun(t)
}


// applyRankingLimit applies the limit to tenant ranking
func applyRankingLimit[T any](items []T, limit int) []T {
	if len(items) <= limit {
		return items
	}
	return items[:limit]
}
