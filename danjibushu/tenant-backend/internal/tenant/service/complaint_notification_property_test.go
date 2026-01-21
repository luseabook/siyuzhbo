package service

import (
	"testing"
	"time"

	"live-commerce-tenant/api/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 15: Notification Trigger on New Complaint**
// **Feature: wechat-complaint, Property 16: SLA Warning Trigger**
// **Validates: Requirements 7.1, 7.2**
//
// Property 15: For any newly synced complaint that does not exist in the local database,
// a notification SHALL be created for the assigned operator or all operators if unassigned.
//
// Property 16: For any complaint where sla_remaining_time is less than 4 hours AND
// sla_breached is false AND no warning has been sent, a warning notification SHALL be triggered.

// NotificationTriggerResult represents the result of notification trigger logic
type NotificationTriggerResult struct {
	ShouldNotify     bool
	TargetOperatorID string // Empty means all operators
	NotificationType NotificationType
}

// ShouldTriggerNewComplaintNotification determines if a new complaint notification should be triggered
// Property 15: Notification Trigger on New Complaint
// Requirements: 7.1 - Send notification to assigned operator or all operators
func ShouldTriggerNewComplaintNotification(complaint *models.Complaint, existsInDB bool) *NotificationTriggerResult {
	// Only trigger for new complaints (not existing in DB)
	if existsInDB {
		return &NotificationTriggerResult{ShouldNotify: false}
	}

	return &NotificationTriggerResult{
		ShouldNotify:     true,
		TargetOperatorID: complaint.AssignedOperatorID, // Empty if unassigned
		NotificationType: NotificationTypeNewComplaint,
	}
}

// ShouldTriggerSLAWarning determines if an SLA warning notification should be triggered
// Property 16: SLA Warning Trigger
// Requirements: 7.2 - Send urgent reminder when approaching SLA breach (within 4 hours)
func ShouldTriggerSLAWarning(complaint *models.Complaint) *NotificationTriggerResult {
	// Don't trigger if already breached
	if complaint.SLABreached {
		return &NotificationTriggerResult{ShouldNotify: false}
	}

	// Don't trigger if warning already sent
	if complaint.SLAWarningSent {
		return &NotificationTriggerResult{ShouldNotify: false}
	}

	// Don't trigger if already responded
	if complaint.FirstResponseAt != nil {
		return &NotificationTriggerResult{ShouldNotify: false}
	}

	// Don't trigger if no SLA deadline
	if complaint.SLADeadline == nil {
		return &NotificationTriggerResult{ShouldNotify: false}
	}

	// Check if within 4 hours of SLA deadline
	remainingTime := time.Until(*complaint.SLADeadline)
	
	// Trigger if remaining time is between 0 and 4 hours
	if remainingTime > 0 && remainingTime <= 4*time.Hour {
		return &NotificationTriggerResult{
			ShouldNotify:     true,
			TargetOperatorID: complaint.AssignedOperatorID,
			NotificationType: NotificationTypeSLAWarning,
		}
	}

	return &NotificationTriggerResult{ShouldNotify: false}
}

// ShouldTriggerSLABreach determines if an SLA breach notification should be triggered
// Requirements: 7.3 - Send escalation notification to supervisor
func ShouldTriggerSLABreach(complaint *models.Complaint) *NotificationTriggerResult {
	// Don't trigger if already marked as breached (notification already sent)
	if complaint.SLABreached {
		return &NotificationTriggerResult{ShouldNotify: false}
	}

	// Don't trigger if already responded
	if complaint.FirstResponseAt != nil {
		return &NotificationTriggerResult{ShouldNotify: false}
	}

	// Don't trigger if no SLA deadline
	if complaint.SLADeadline == nil {
		return &NotificationTriggerResult{ShouldNotify: false}
	}

	// Check if past SLA deadline
	if time.Now().After(*complaint.SLADeadline) {
		return &NotificationTriggerResult{
			ShouldNotify:     true,
			TargetOperatorID: complaint.AssignedOperatorID,
			NotificationType: NotificationTypeSLABreach,
		}
	}

	return &NotificationTriggerResult{ShouldNotify: false}
}

// createTestComplaint creates a test complaint with the given parameters
func createTestComplaint(complaintID, assignedOperatorID string, complaintTime time.Time, slaBreached, slaWarningSent bool, firstResponseAt, slaDeadline *time.Time) *models.Complaint {
	return &models.Complaint{
		ID:                 "test-id",
		ComplaintID:        complaintID,
		ComplaintTime:      complaintTime,
		ComplaintState:     models.ComplaintStatePending,
		AssignedOperatorID: assignedOperatorID,
		SLABreached:        slaBreached,
		SLAWarningSent:     slaWarningSent,
		FirstResponseAt:    firstResponseAt,
		SLADeadline:        slaDeadline,
	}
}

// TestNewComplaintNotificationTrigger_Property tests Property 15: Notification Trigger on New Complaint
// **Feature: wechat-complaint, Property 15: Notification Trigger on New Complaint**
// **Validates: Requirements 7.1**
func TestNewComplaintNotificationTrigger_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: New complaints (not in DB) always trigger notification
	// For any complaint that doesn't exist in the database, a notification should be triggered
	properties.Property("new complaints always trigger notification", prop.ForAll(
		func(complaintID string, hasAssignedOperator bool) bool {
			assignedOperatorID := ""
			if hasAssignedOperator {
				assignedOperatorID = "operator-123"
			}

			complaint := createTestComplaint(
				complaintID,
				assignedOperatorID,
				time.Now(),
				false, false, nil, nil,
			)

			result := ShouldTriggerNewComplaintNotification(complaint, false) // Not in DB

			return result.ShouldNotify == true && result.NotificationType == NotificationTypeNewComplaint
		},
		gen.AlphaString(),
		gen.Bool(),
	))

	// Property 2: Existing complaints (in DB) never trigger new complaint notification
	// For any complaint that already exists in the database, no notification should be triggered
	properties.Property("existing complaints never trigger new notification", prop.ForAll(
		func(complaintID string, hasAssignedOperator bool) bool {
			assignedOperatorID := ""
			if hasAssignedOperator {
				assignedOperatorID = "operator-123"
			}

			complaint := createTestComplaint(
				complaintID,
				assignedOperatorID,
				time.Now(),
				false, false, nil, nil,
			)

			result := ShouldTriggerNewComplaintNotification(complaint, true) // Already in DB

			return result.ShouldNotify == false
		},
		gen.AlphaString(),
		gen.Bool(),
	))

	// Property 3: Assigned complaints target specific operator
	// For new complaints with an assigned operator, the notification should target that operator
	properties.Property("assigned complaints target specific operator", prop.ForAll(
		func(complaintID, operatorID string) bool {
			if operatorID == "" {
				return true // Skip empty operator IDs
			}

			complaint := createTestComplaint(
				complaintID,
				operatorID,
				time.Now(),
				false, false, nil, nil,
			)

			result := ShouldTriggerNewComplaintNotification(complaint, false)

			return result.ShouldNotify == true && result.TargetOperatorID == operatorID
		},
		gen.AlphaString(),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	// Property 4: Unassigned complaints target all operators (empty target)
	// For new complaints without an assigned operator, the notification should target all operators
	properties.Property("unassigned complaints target all operators", prop.ForAll(
		func(complaintID string) bool {
			complaint := createTestComplaint(
				complaintID,
				"", // No assigned operator
				time.Now(),
				false, false, nil, nil,
			)

			result := ShouldTriggerNewComplaintNotification(complaint, false)

			return result.ShouldNotify == true && result.TargetOperatorID == ""
		},
		gen.AlphaString(),
	))

	// Property 5: Notification trigger is deterministic
	// For the same inputs, the result should always be the same
	properties.Property("notification trigger is deterministic", prop.ForAll(
		func(complaintID string, existsInDB bool) bool {
			complaint := createTestComplaint(
				complaintID,
				"operator-123",
				time.Now(),
				false, false, nil, nil,
			)

			result1 := ShouldTriggerNewComplaintNotification(complaint, existsInDB)
			result2 := ShouldTriggerNewComplaintNotification(complaint, existsInDB)
			result3 := ShouldTriggerNewComplaintNotification(complaint, existsInDB)

			return result1.ShouldNotify == result2.ShouldNotify &&
				result2.ShouldNotify == result3.ShouldNotify &&
				result1.TargetOperatorID == result2.TargetOperatorID &&
				result2.TargetOperatorID == result3.TargetOperatorID
		},
		gen.AlphaString(),
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestSLAWarningTrigger_Property tests Property 16: SLA Warning Trigger
// **Feature: wechat-complaint, Property 16: SLA Warning Trigger**
// **Validates: Requirements 7.2**
func TestSLAWarningTrigger_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Complaints within 4 hours of SLA deadline trigger warning
	// For any complaint with remaining time between 0 and 4 hours, warning should trigger
	properties.Property("complaints within 4 hours of deadline trigger warning", prop.ForAll(
		func(hoursRemaining float64) bool {
			// Generate SLA deadline within 4 hours from now
			slaDeadline := time.Now().Add(time.Duration(hoursRemaining * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-20*time.Hour), // Complaint time 20 hours ago
				false,                          // Not breached
				false,                          // Warning not sent
				nil,                            // No first response
				&slaDeadline,
			)

			result := ShouldTriggerSLAWarning(complaint)

			return result.ShouldNotify == true && result.NotificationType == NotificationTypeSLAWarning
		},
		gen.Float64Range(0.1, 3.9), // 0.1 to 3.9 hours remaining (within 4 hours)
	))

	// Property 2: Complaints with more than 4 hours remaining don't trigger warning
	// For any complaint with remaining time > 4 hours, warning should not trigger
	properties.Property("complaints with more than 4 hours remaining don't trigger warning", prop.ForAll(
		func(hoursRemaining float64) bool {
			// Generate SLA deadline more than 4 hours from now
			slaDeadline := time.Now().Add(time.Duration(hoursRemaining * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-20*time.Hour),
				false, false, nil,
				&slaDeadline,
			)

			result := ShouldTriggerSLAWarning(complaint)

			return result.ShouldNotify == false
		},
		gen.Float64Range(4.1, 24.0), // 4.1 to 24 hours remaining (more than 4 hours)
	))

	// Property 3: Already breached complaints don't trigger warning
	// For any complaint that's already breached, warning should not trigger
	properties.Property("already breached complaints don't trigger warning", prop.ForAll(
		func(hoursRemaining float64) bool {
			slaDeadline := time.Now().Add(time.Duration(hoursRemaining * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-25*time.Hour),
				true, // Already breached
				false, nil,
				&slaDeadline,
			)

			result := ShouldTriggerSLAWarning(complaint)

			return result.ShouldNotify == false
		},
		gen.Float64Range(0.1, 3.9),
	))

	// Property 4: Complaints with warning already sent don't trigger again
	// For any complaint where warning was already sent, warning should not trigger again
	properties.Property("complaints with warning already sent don't trigger again", prop.ForAll(
		func(hoursRemaining float64) bool {
			slaDeadline := time.Now().Add(time.Duration(hoursRemaining * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-20*time.Hour),
				false,
				true, // Warning already sent
				nil,
				&slaDeadline,
			)

			result := ShouldTriggerSLAWarning(complaint)

			return result.ShouldNotify == false
		},
		gen.Float64Range(0.1, 3.9),
	))

	// Property 5: Complaints with first response don't trigger warning
	// For any complaint that has been responded to, warning should not trigger
	properties.Property("complaints with first response don't trigger warning", prop.ForAll(
		func(hoursRemaining float64) bool {
			slaDeadline := time.Now().Add(time.Duration(hoursRemaining * float64(time.Hour)))
			responseTime := time.Now().Add(-1 * time.Hour)

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-20*time.Hour),
				false, false,
				&responseTime, // Has first response
				&slaDeadline,
			)

			result := ShouldTriggerSLAWarning(complaint)

			return result.ShouldNotify == false
		},
		gen.Float64Range(0.1, 3.9),
	))

	// Property 6: Complaints without SLA deadline don't trigger warning
	// For any complaint without an SLA deadline, warning should not trigger
	properties.Property("complaints without SLA deadline don't trigger warning", prop.ForAll(
		func(complaintID string) bool {
			complaint := createTestComplaint(
				complaintID,
				"operator-123",
				time.Now().Add(-20*time.Hour),
				false, false, nil,
				nil, // No SLA deadline
			)

			result := ShouldTriggerSLAWarning(complaint)

			return result.ShouldNotify == false
		},
		gen.AlphaString(),
	))

	// Property 7: Past deadline complaints don't trigger warning (they trigger breach instead)
	// For any complaint past its SLA deadline, warning should not trigger
	properties.Property("past deadline complaints don't trigger warning", prop.ForAll(
		func(hoursOverdue float64) bool {
			// Generate SLA deadline in the past
			slaDeadline := time.Now().Add(-time.Duration(hoursOverdue * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-25*time.Hour),
				false, false, nil,
				&slaDeadline,
			)

			result := ShouldTriggerSLAWarning(complaint)

			return result.ShouldNotify == false
		},
		gen.Float64Range(0.1, 10.0), // 0.1 to 10 hours overdue
	))

	// Property 8: Warning targets assigned operator
	// For complaints with an assigned operator, warning should target that operator
	properties.Property("warning targets assigned operator", prop.ForAll(
		func(operatorID string, hoursRemaining float64) bool {
			if operatorID == "" {
				return true // Skip empty operator IDs
			}

			slaDeadline := time.Now().Add(time.Duration(hoursRemaining * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				operatorID,
				time.Now().Add(-20*time.Hour),
				false, false, nil,
				&slaDeadline,
			)

			result := ShouldTriggerSLAWarning(complaint)

			if result.ShouldNotify {
				return result.TargetOperatorID == operatorID
			}
			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
		gen.Float64Range(0.1, 3.9),
	))

	// Property 9: SLA warning trigger is deterministic
	// For the same inputs, the result should always be the same
	properties.Property("SLA warning trigger is deterministic", prop.ForAll(
		func(hoursRemaining float64) bool {
			slaDeadline := time.Now().Add(time.Duration(hoursRemaining * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-20*time.Hour),
				false, false, nil,
				&slaDeadline,
			)

			result1 := ShouldTriggerSLAWarning(complaint)
			result2 := ShouldTriggerSLAWarning(complaint)
			result3 := ShouldTriggerSLAWarning(complaint)

			return result1.ShouldNotify == result2.ShouldNotify &&
				result2.ShouldNotify == result3.ShouldNotify
		},
		gen.Float64Range(0.1, 10.0),
	))

	properties.TestingRun(t)
}

// TestSLABreachTrigger_Property tests SLA breach notification trigger
// This is a supplementary test for the breach notification logic
func TestSLABreachTrigger_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Past deadline complaints trigger breach notification
	properties.Property("past deadline complaints trigger breach notification", prop.ForAll(
		func(hoursOverdue float64) bool {
			// Generate SLA deadline in the past
			slaDeadline := time.Now().Add(-time.Duration(hoursOverdue * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-25*time.Hour),
				false, // Not yet marked as breached
				false, nil,
				&slaDeadline,
			)

			result := ShouldTriggerSLABreach(complaint)

			return result.ShouldNotify == true && result.NotificationType == NotificationTypeSLABreach
		},
		gen.Float64Range(0.1, 10.0), // 0.1 to 10 hours overdue
	))

	// Property 2: Already marked breached complaints don't trigger again
	properties.Property("already marked breached complaints don't trigger again", prop.ForAll(
		func(hoursOverdue float64) bool {
			slaDeadline := time.Now().Add(-time.Duration(hoursOverdue * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-25*time.Hour),
				true, // Already marked as breached
				false, nil,
				&slaDeadline,
			)

			result := ShouldTriggerSLABreach(complaint)

			return result.ShouldNotify == false
		},
		gen.Float64Range(0.1, 10.0),
	))

	// Property 3: Responded complaints don't trigger breach
	properties.Property("responded complaints don't trigger breach", prop.ForAll(
		func(hoursOverdue float64) bool {
			slaDeadline := time.Now().Add(-time.Duration(hoursOverdue * float64(time.Hour)))
			responseTime := time.Now().Add(-1 * time.Hour)

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-25*time.Hour),
				false, false,
				&responseTime, // Has first response
				&slaDeadline,
			)

			result := ShouldTriggerSLABreach(complaint)

			return result.ShouldNotify == false
		},
		gen.Float64Range(0.1, 10.0),
	))

	// Property 4: Future deadline complaints don't trigger breach
	properties.Property("future deadline complaints don't trigger breach", prop.ForAll(
		func(hoursRemaining float64) bool {
			slaDeadline := time.Now().Add(time.Duration(hoursRemaining * float64(time.Hour)))

			complaint := createTestComplaint(
				"complaint-123",
				"operator-123",
				time.Now().Add(-20*time.Hour),
				false, false, nil,
				&slaDeadline,
			)

			result := ShouldTriggerSLABreach(complaint)

			return result.ShouldNotify == false
		},
		gen.Float64Range(0.1, 24.0), // 0.1 to 24 hours remaining
	))

	properties.TestingRun(t)
}
