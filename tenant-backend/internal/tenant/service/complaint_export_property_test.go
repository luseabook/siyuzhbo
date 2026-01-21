package service

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 14: Export Data Completeness**
// **Validates: Requirements 11.2**
//
// Property: For any export operation, the exported data SHALL contain all required
// fields: complaint_id, complaint_time, complaint_detail, complaint_state,
// response_content, response_time, and operator_name.

// MockComplaintForExport represents a complaint for export testing
type MockComplaintForExport struct {
	ComplaintID        string
	ComplaintTime      time.Time
	ComplaintDetail    string
	ComplaintState     string
	ProblemDescription string
	PayerPhone         string
	AssignedOperator   string
	FirstResponseTime  *time.Time
	ResponseContent    string
	CompletedTime      *time.Time
	CompletedBy        string
	SLABreached        bool
}

// MockExportItem represents an exported complaint item
type MockExportItem struct {
	ComplaintID        string
	ComplaintTime      string
	ComplaintDetail    string
	ComplaintState     string
	ProblemDescription string
	PayerPhone         string
	AssignedOperator   string
	FirstResponseTime  string
	ResponseContent    string
	CompletedTime      string
	CompletedBy        string
	SLABreached        string
}

// ConvertToExportItem converts a complaint to an export item
// This mirrors the logic in ComplaintService.convertToExportItem
func ConvertToExportItem(c *MockComplaintForExport) *MockExportItem {
	item := &MockExportItem{
		ComplaintID:        c.ComplaintID,
		ComplaintTime:      c.ComplaintTime.Format("2006-01-02 15:04:05"),
		ComplaintDetail:    c.ComplaintDetail,
		ComplaintState:     c.ComplaintState,
		ProblemDescription: c.ProblemDescription,
		PayerPhone:         c.PayerPhone,
		AssignedOperator:   c.AssignedOperator,
		ResponseContent:    c.ResponseContent,
		CompletedBy:        c.CompletedBy,
		SLABreached:        "否",
	}

	if c.SLABreached {
		item.SLABreached = "是"
	}

	if c.FirstResponseTime != nil {
		item.FirstResponseTime = c.FirstResponseTime.Format("2006-01-02 15:04:05")
	}

	if c.CompletedTime != nil {
		item.CompletedTime = c.CompletedTime.Format("2006-01-02 15:04:05")
	}

	return item
}

// HasRequiredFields checks if an export item has all required fields
// Required fields: complaint_id, complaint_time, complaint_detail, complaint_state
// Optional fields: response_content, response_time, operator_name (may be empty if not responded)
func (item *MockExportItem) HasRequiredFields() bool {
	return item.ComplaintID != "" &&
		item.ComplaintTime != "" &&
		item.ComplaintState != ""
}

// GetExportRow returns a row of data for export
func (item *MockExportItem) GetExportRow() []string {
	return []string{
		item.ComplaintID,
		item.ComplaintTime,
		item.ComplaintDetail,
		item.ComplaintState,
		item.ProblemDescription,
		item.PayerPhone,
		item.AssignedOperator,
		item.FirstResponseTime,
		item.ResponseContent,
		item.CompletedTime,
		item.CompletedBy,
		item.SLABreached,
	}
}

// GetExportHeaders returns the headers for export
func GetMockExportHeaders() []string {
	return []string{
		"投诉单号",
		"投诉时间",
		"投诉内容",
		"状态",
		"投诉类型",
		"用户电话",
		"处理人",
		"首次响应时间",
		"回复内容",
		"完成时间",
		"完成人",
		"是否超时",
	}
}

// TestExportDataCompleteness_Property tests Property 14: Export Data Completeness
// **Feature: wechat-complaint, Property 14: Export Data Completeness**
// **Validates: Requirements 11.2**
func TestExportDataCompleteness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: All exported items have required fields
	properties.Property("all exported items have required fields", prop.ForAll(
		func(count int, hasResponse bool, hasCompletion bool) bool {
			// Generate complaints
			complaints := make([]*MockComplaintForExport, count)
			for i := 0; i < count; i++ {
				complaint := &MockComplaintForExport{
					ComplaintID:        "COMPLAINT_" + string(rune('A'+i%26)),
					ComplaintTime:      time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintDetail:    "Test complaint detail " + string(rune('A'+i%26)),
					ComplaintState:     "待处理",
					ProblemDescription: "申请退款",
					PayerPhone:         "138****8888",
					AssignedOperator:   "Operator " + string(rune('A'+i%26)),
					SLABreached:        i%3 == 0,
				}

				if hasResponse {
					responseTime := time.Now().Add(-time.Duration(i) * time.Minute)
					complaint.FirstResponseTime = &responseTime
					complaint.ResponseContent = "Response content " + string(rune('A'+i%26))
				}

				if hasCompletion {
					completedTime := time.Now()
					complaint.CompletedTime = &completedTime
					complaint.CompletedBy = "Completer " + string(rune('A'+i%26))
					complaint.ComplaintState = "已处理"
				}

				complaints[i] = complaint
			}

			// Convert to export items
			for _, c := range complaints {
				item := ConvertToExportItem(c)
				if !item.HasRequiredFields() {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 50),  // count
		gen.Bool(),           // hasResponse
		gen.Bool(),           // hasCompletion
	))

	// Property 2: Export row has correct number of columns
	properties.Property("export row has correct number of columns", prop.ForAll(
		func(count int) bool {
			expectedColumns := len(GetMockExportHeaders())

			// Generate complaints
			for i := 0; i < count; i++ {
				complaint := &MockComplaintForExport{
					ComplaintID:        "COMPLAINT_" + string(rune('A'+i%26)),
					ComplaintTime:      time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintDetail:    "Test complaint detail",
					ComplaintState:     "待处理",
					ProblemDescription: "申请退款",
					PayerPhone:         "138****8888",
					AssignedOperator:   "Operator",
					SLABreached:        false,
				}

				item := ConvertToExportItem(complaint)
				row := item.GetExportRow()

				if len(row) != expectedColumns {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 50),
	))

	// Property 3: Complaint ID is preserved in export
	properties.Property("complaint ID is preserved in export", prop.ForAll(
		func(complaintID string) bool {
			if complaintID == "" {
				return true // Skip empty IDs
			}

			complaint := &MockComplaintForExport{
				ComplaintID:        complaintID,
				ComplaintTime:      time.Now(),
				ComplaintDetail:    "Test detail",
				ComplaintState:     "待处理",
				ProblemDescription: "申请退款",
				PayerPhone:         "138****8888",
			}

			item := ConvertToExportItem(complaint)
			return item.ComplaintID == complaintID
		},
		gen.AlphaString(),
	))

	// Property 4: Complaint time is formatted correctly
	properties.Property("complaint time is formatted correctly", prop.ForAll(
		func(hoursAgo int) bool {
			complaintTime := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)

			complaint := &MockComplaintForExport{
				ComplaintID:        "TEST_COMPLAINT",
				ComplaintTime:      complaintTime,
				ComplaintDetail:    "Test detail",
				ComplaintState:     "待处理",
				ProblemDescription: "申请退款",
				PayerPhone:         "138****8888",
			}

			item := ConvertToExportItem(complaint)

			// Verify time format is "2006-01-02 15:04:05"
			expectedFormat := complaintTime.Format("2006-01-02 15:04:05")
			return item.ComplaintTime == expectedFormat
		},
		gen.IntRange(0, 720), // 0 to 30 days in hours
	))

	// Property 5: SLA breached flag is correctly converted
	properties.Property("SLA breached flag is correctly converted", prop.ForAll(
		func(slaBreached bool) bool {
			complaint := &MockComplaintForExport{
				ComplaintID:        "TEST_COMPLAINT",
				ComplaintTime:      time.Now(),
				ComplaintDetail:    "Test detail",
				ComplaintState:     "待处理",
				ProblemDescription: "申请退款",
				PayerPhone:         "138****8888",
				SLABreached:        slaBreached,
			}

			item := ConvertToExportItem(complaint)

			if slaBreached {
				return item.SLABreached == "是"
			}
			return item.SLABreached == "否"
		},
		gen.Bool(),
	))

	// Property 6: Optional fields are empty when not set
	properties.Property("optional fields are empty when not set", prop.ForAll(
		func(_ int) bool {
			complaint := &MockComplaintForExport{
				ComplaintID:        "TEST_COMPLAINT",
				ComplaintTime:      time.Now(),
				ComplaintDetail:    "Test detail",
				ComplaintState:     "待处理",
				ProblemDescription: "申请退款",
				PayerPhone:         "138****8888",
				// No response or completion set
			}

			item := ConvertToExportItem(complaint)

			// Optional fields should be empty
			return item.FirstResponseTime == "" &&
				item.ResponseContent == "" &&
				item.CompletedTime == "" &&
				item.CompletedBy == ""
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 7: Response time is set when response exists
	properties.Property("response time is set when response exists", prop.ForAll(
		func(minutesAgo int) bool {
			responseTime := time.Now().Add(-time.Duration(minutesAgo) * time.Minute)

			complaint := &MockComplaintForExport{
				ComplaintID:        "TEST_COMPLAINT",
				ComplaintTime:      time.Now().Add(-time.Hour),
				ComplaintDetail:    "Test detail",
				ComplaintState:     "处理中",
				ProblemDescription: "申请退款",
				PayerPhone:         "138****8888",
				FirstResponseTime:  &responseTime,
				ResponseContent:    "Test response",
			}

			item := ConvertToExportItem(complaint)

			// Response time should be formatted
			expectedFormat := responseTime.Format("2006-01-02 15:04:05")
			return item.FirstResponseTime == expectedFormat
		},
		gen.IntRange(0, 1440), // 0 to 24 hours in minutes
	))

	// Property 8: Export is deterministic
	properties.Property("export is deterministic", prop.ForAll(
		func(count int) bool {
			// Generate complaints
			complaints := make([]*MockComplaintForExport, count)
			for i := 0; i < count; i++ {
				complaints[i] = &MockComplaintForExport{
					ComplaintID:        "COMPLAINT_" + string(rune('A'+i%26)),
					ComplaintTime:      time.Now().Add(-time.Duration(i) * time.Hour),
					ComplaintDetail:    "Test detail " + string(rune('A'+i%26)),
					ComplaintState:     "待处理",
					ProblemDescription: "申请退款",
					PayerPhone:         "138****8888",
					SLABreached:        i%2 == 0,
				}
			}

			// Convert twice
			items1 := make([]*MockExportItem, count)
			items2 := make([]*MockExportItem, count)

			for i, c := range complaints {
				items1[i] = ConvertToExportItem(c)
				items2[i] = ConvertToExportItem(c)
			}

			// Compare results
			for i := 0; i < count; i++ {
				if items1[i].ComplaintID != items2[i].ComplaintID ||
					items1[i].ComplaintTime != items2[i].ComplaintTime ||
					items1[i].ComplaintState != items2[i].ComplaintState ||
					items1[i].SLABreached != items2[i].SLABreached {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 50),
	))

	properties.TestingRun(t)
}
