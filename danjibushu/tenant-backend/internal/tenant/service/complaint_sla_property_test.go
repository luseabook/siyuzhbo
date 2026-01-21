package service

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 4: SLA Breach Detection**
// **Validates: Requirements 9.2**
//
// Property: For any complaint where the elapsed time since complaint_time exceeds 24 hours
// AND first_response_at is null, the system SHALL mark sla_breached as true.

// TestSLABreachDetection_Property tests Property 4: SLA Breach Detection
// **Feature: wechat-complaint, Property 4: SLA Breach Detection**
// **Validates: Requirements 9.2**
func TestSLABreachDetection_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 100

	properties := gopter.NewProperties(parameters)

	// Property 1: Complaints older than 24 hours without response are breached
	// For any complaint time more than 24 hours ago with no first response,
	// IsSLABreached should return true
	properties.Property("complaints older than 24h without response are breached", prop.ForAll(
		func(hoursAgo int) bool {
			// Generate complaint time more than 24 hours ago
			complaintTime := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
			
			// No first response
			var firstResponseAt *time.Time = nil
			
			// Check SLA breach
			breached := IsSLABreached(complaintTime, firstResponseAt)
			
			// Should be breached if more than 24 hours have passed
			return breached == true
		},
		gen.IntRange(25, 168), // 25 to 168 hours ago (more than 24h)
	))

	// Property 2: Complaints within 24 hours without response are not breached
	// For any complaint time less than 24 hours ago with no first response,
	// IsSLABreached should return false
	properties.Property("complaints within 24h without response are not breached", prop.ForAll(
		func(hoursAgo int) bool {
			// Generate complaint time less than 24 hours ago
			complaintTime := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
			
			// No first response
			var firstResponseAt *time.Time = nil
			
			// Check SLA breach
			breached := IsSLABreached(complaintTime, firstResponseAt)
			
			// Should not be breached if less than 24 hours have passed
			return breached == false
		},
		gen.IntRange(0, 23), // 0 to 23 hours ago (less than 24h)
	))

	// Property 3: Complaints with first response are never breached
	// For any complaint with a first response time, regardless of complaint age,
	// IsSLABreached should return false
	properties.Property("complaints with first response are never breached", prop.ForAll(
		func(hoursAgo int, responseHoursAfter int) bool {
			// Generate complaint time
			complaintTime := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
			
			// Generate first response time (after complaint time)
			responseTime := complaintTime.Add(time.Duration(responseHoursAfter) * time.Hour)
			
			// Check SLA breach
			breached := IsSLABreached(complaintTime, &responseTime)
			
			// Should never be breached if there's a first response
			return breached == false
		},
		gen.IntRange(1, 168),  // complaint hours ago
		gen.IntRange(1, 48),   // response hours after complaint
	))

	// Property 4: SLA breach is deterministic
	// For the same inputs, IsSLABreached should always return the same result
	properties.Property("SLA breach detection is deterministic", prop.ForAll(
		func(hoursAgo int, hasResponse bool) bool {
			complaintTime := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
			
			var firstResponseAt *time.Time
			if hasResponse {
				responseTime := complaintTime.Add(1 * time.Hour)
				firstResponseAt = &responseTime
			}
			
			// Call multiple times
			result1 := IsSLABreached(complaintTime, firstResponseAt)
			result2 := IsSLABreached(complaintTime, firstResponseAt)
			result3 := IsSLABreached(complaintTime, firstResponseAt)
			
			// All results should be identical
			return result1 == result2 && result2 == result3
		},
		gen.IntRange(1, 100),
		gen.Bool(),
	))

	// Property 5: SLA remaining time is non-negative for non-breached complaints
	// For any complaint that hasn't breached SLA, remaining time should be >= 0
	properties.Property("SLA remaining time is non-negative for non-breached complaints", prop.ForAll(
		func(hoursAgo int) bool {
			// Generate complaint time within 24 hours (strictly less than 24)
			complaintTime := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
			
			// No first response
			var firstResponseAt *time.Time = nil
			
			// Calculate remaining time
			remainingMs := CalculateSLARemainingMs(complaintTime, firstResponseAt)
			
			// If not breached, remaining should be positive
			if !IsSLABreached(complaintTime, firstResponseAt) {
				return remainingMs > 0
			}
			
			// If breached, remaining should be 0
			return remainingMs == 0
		},
		gen.IntRange(0, 23), // 0 to 23 hours ago (strictly less than 24h to avoid boundary)
	))

	// Property 6: SLA remaining time is 0 for responded complaints
	// For any complaint with a first response, remaining time should be 0
	properties.Property("SLA remaining time is 0 for responded complaints", prop.ForAll(
		func(hoursAgo int) bool {
			complaintTime := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
			responseTime := complaintTime.Add(1 * time.Hour)
			
			remainingMs := CalculateSLARemainingMs(complaintTime, &responseTime)
			
			return remainingMs == 0
		},
		gen.IntRange(1, 100),
	))

	// Property 7: SLA breach boundary condition at exactly 24 hours
	// At exactly 24 hours, the complaint should be breached
	properties.Property("SLA breach at exactly 24 hours boundary", prop.ForAll(
		func(secondsOver int) bool {
			// Generate complaint time at exactly 24 hours + some seconds
			complaintTime := time.Now().Add(-24*time.Hour - time.Duration(secondsOver)*time.Second)
			
			var firstResponseAt *time.Time = nil
			
			breached := IsSLABreached(complaintTime, firstResponseAt)
			
			// Should be breached if any time over 24 hours
			return breached == true
		},
		gen.IntRange(1, 3600), // 1 second to 1 hour over
	))

	properties.TestingRun(t)
}
