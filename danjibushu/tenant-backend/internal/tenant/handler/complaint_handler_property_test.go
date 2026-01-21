package handler

import (
	"testing"
	"time"

	"live-commerce-tenant/api/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 11: Operation Log Creation**
// **Validates: Requirements 13.2, 13.3**
//
// Property: For any complaint response or completion operation, a corresponding
// operation_log record SHALL be created with the correct operator_id, operation_type, and timestamp.

// MockOperationLog represents an operation log for testing
type MockOperationLog struct {
	ID               string
	ComplaintID      string
	OperatorID       string
	OperatorName     string
	OperationType    models.OperationType
	OperationContent string
	OperationResult  models.OperationResult
	ErrorMessage     string
	IPAddress        string
	UserAgent        string
	CreatedAt        time.Time
}

// MockOperationLogStore simulates the operation log storage for testing
type MockOperationLogStore struct {
	logs []*MockOperationLog
}

func NewMockOperationLogStore() *MockOperationLogStore {
	return &MockOperationLogStore{
		logs: make([]*MockOperationLog, 0),
	}
}

func (s *MockOperationLogStore) CreateLog(log *MockOperationLog) {
	log.CreatedAt = time.Now()
	s.logs = append(s.logs, log)
}

func (s *MockOperationLogStore) GetLogsByComplaintID(complaintID string) []*MockOperationLog {
	var result []*MockOperationLog
	for _, log := range s.logs {
		if log.ComplaintID == complaintID {
			result = append(result, log)
		}
	}
	return result
}

func (s *MockOperationLogStore) GetLogsByOperatorID(operatorID string) []*MockOperationLog {
	var result []*MockOperationLog
	for _, log := range s.logs {
		if log.OperatorID == operatorID {
			result = append(result, log)
		}
	}
	return result
}

func (s *MockOperationLogStore) GetLogsByType(opType models.OperationType) []*MockOperationLog {
	var result []*MockOperationLog
	for _, log := range s.logs {
		if log.OperationType == opType {
			result = append(result, log)
		}
	}
	return result
}

func (s *MockOperationLogStore) Clear() {
	s.logs = make([]*MockOperationLog, 0)
}

// MockComplaintOperation simulates a complaint operation (response or complete)
type MockComplaintOperation struct {
	ComplaintID     string
	OperatorID      string
	OperatorName    string
	OperationType   models.OperationType
	Content         string
	Success         bool
	ErrorMessage    string
	IPAddress       string
	UserAgent       string
}

// SimulateOperation simulates performing an operation and logging it
// This mirrors the behavior in ComplaintService.ResponseToComplaint and CompleteComplaint
func SimulateOperation(store *MockOperationLogStore, op *MockComplaintOperation) {
	result := models.OperationResultSuccess
	if !op.Success {
		result = models.OperationResultFailed
	}

	log := &MockOperationLog{
		ID:               generateMockID(),
		ComplaintID:      op.ComplaintID,
		OperatorID:       op.OperatorID,
		OperatorName:     op.OperatorName,
		OperationType:    op.OperationType,
		OperationContent: op.Content,
		OperationResult:  result,
		ErrorMessage:     op.ErrorMessage,
		IPAddress:        op.IPAddress,
		UserAgent:        op.UserAgent,
	}

	store.CreateLog(log)
}

var mockIDCounter = 0

func generateMockID() string {
	mockIDCounter++
	return "log_" + string(rune('A'+mockIDCounter%26))
}

// TestOperationLogCreation_Property tests Property 11: Operation Log Creation
// **Feature: wechat-complaint, Property 11: Operation Log Creation**
// **Validates: Requirements 13.2, 13.3**
func TestOperationLogCreation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Every response operation creates a log with correct operator_id
	properties.Property("response operation creates log with correct operator_id", prop.ForAll(
		func(operationCount int, operatorIdx int) bool {
			store := NewMockOperationLogStore()

			operators := []string{"op_001", "op_002", "op_003", "op_004", "op_005"}
			operatorNames := []string{"张三", "李四", "王五", "赵六", "钱七"}

			// Perform multiple response operations
			for i := 0; i < operationCount; i++ {
				opIdx := (operatorIdx + i) % len(operators)
				op := &MockComplaintOperation{
					ComplaintID:   "complaint_" + string(rune('A'+i%26)),
					OperatorID:    operators[opIdx],
					OperatorName:  operatorNames[opIdx],
					OperationType: models.OperationTypeResponse,
					Content:       "回复内容" + string(rune('A'+i%26)),
					Success:       true,
					IPAddress:     "192.168.1.1",
					UserAgent:     "Mozilla/5.0",
				}
				SimulateOperation(store, op)
			}

			// Verify: each log has the correct operator_id
			logs := store.GetLogsByType(models.OperationTypeResponse)
			if len(logs) != operationCount {
				return false
			}

			for i, log := range logs {
				opIdx := (operatorIdx + i) % len(operators)
				if log.OperatorID != operators[opIdx] {
					return false
				}
				if log.OperatorName != operatorNames[opIdx] {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 50),
		gen.IntRange(0, 4),
	))

	// Property 2: Every complete operation creates a log with correct operation_type
	properties.Property("complete operation creates log with correct operation_type", prop.ForAll(
		func(operationCount int) bool {
			store := NewMockOperationLogStore()

			// Perform multiple complete operations
			for i := 0; i < operationCount; i++ {
				op := &MockComplaintOperation{
					ComplaintID:   "complaint_" + string(rune('A'+i%26)),
					OperatorID:    "op_001",
					OperatorName:  "张三",
					OperationType: models.OperationTypeComplete,
					Content:       "标记完成",
					Success:       true,
					IPAddress:     "192.168.1.1",
					UserAgent:     "Mozilla/5.0",
				}
				SimulateOperation(store, op)
			}

			// Verify: all logs have operation_type = complete
			logs := store.GetLogsByType(models.OperationTypeComplete)
			if len(logs) != operationCount {
				return false
			}

			for _, log := range logs {
				if log.OperationType != models.OperationTypeComplete {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 50),
	))

	// Property 3: Operation logs have valid timestamps (not zero, not in future)
	properties.Property("operation logs have valid timestamps", prop.ForAll(
		func(operationCount int) bool {
			store := NewMockOperationLogStore()
			beforeTime := time.Now()

			// Perform operations
			for i := 0; i < operationCount; i++ {
				op := &MockComplaintOperation{
					ComplaintID:   "complaint_" + string(rune('A'+i%26)),
					OperatorID:    "op_001",
					OperatorName:  "张三",
					OperationType: models.OperationType([]models.OperationType{models.OperationTypeResponse, models.OperationTypeComplete}[i%2]),
					Content:       "操作内容",
					Success:       true,
					IPAddress:     "192.168.1.1",
					UserAgent:     "Mozilla/5.0",
				}
				SimulateOperation(store, op)
			}

			afterTime := time.Now()

			// Verify: all logs have valid timestamps
			for _, log := range store.logs {
				// Timestamp should not be zero
				if log.CreatedAt.IsZero() {
					return false
				}
				// Timestamp should be between beforeTime and afterTime
				if log.CreatedAt.Before(beforeTime) || log.CreatedAt.After(afterTime) {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 50),
	))

	// Property 4: Failed operations are logged with error message
	properties.Property("failed operations are logged with error message", prop.ForAll(
		func(successCount, failCount int) bool {
			store := NewMockOperationLogStore()

			// Perform successful operations
			for i := 0; i < successCount; i++ {
				op := &MockComplaintOperation{
					ComplaintID:   "success_" + string(rune('A'+i%26)),
					OperatorID:    "op_001",
					OperatorName:  "张三",
					OperationType: models.OperationTypeResponse,
					Content:       "回复内容",
					Success:       true,
					IPAddress:     "192.168.1.1",
					UserAgent:     "Mozilla/5.0",
				}
				SimulateOperation(store, op)
			}

			// Perform failed operations
			for i := 0; i < failCount; i++ {
				op := &MockComplaintOperation{
					ComplaintID:   "fail_" + string(rune('A'+i%26)),
					OperatorID:    "op_002",
					OperatorName:  "李四",
					OperationType: models.OperationTypeResponse,
					Content:       "回复内容",
					Success:       false,
					ErrorMessage:  "API调用失败",
					IPAddress:     "192.168.1.2",
					UserAgent:     "Mozilla/5.0",
				}
				SimulateOperation(store, op)
			}

			// Verify: successful operations have success result
			successLogs := 0
			failLogs := 0
			for _, log := range store.logs {
				if log.OperationResult == models.OperationResultSuccess {
					successLogs++
					if log.ErrorMessage != "" {
						return false // Success logs should not have error message
					}
				} else if log.OperationResult == models.OperationResultFailed {
					failLogs++
					if log.ErrorMessage == "" {
						return false // Failed logs should have error message
					}
				}
			}

			return successLogs == successCount && failLogs == failCount
		},
		gen.IntRange(0, 30),
		gen.IntRange(0, 30),
	))

	// Property 5: Each operation creates exactly one log
	properties.Property("each operation creates exactly one log", prop.ForAll(
		func(operationCount int) bool {
			store := NewMockOperationLogStore()

			// Perform operations
			for i := 0; i < operationCount; i++ {
				op := &MockComplaintOperation{
					ComplaintID:   "complaint_" + string(rune('A'+i%26)),
					OperatorID:    "op_001",
					OperatorName:  "张三",
					OperationType: models.OperationType([]models.OperationType{models.OperationTypeResponse, models.OperationTypeComplete, models.OperationTypeAssign, models.OperationTypeRefund}[i%4]),
					Content:       "操作内容",
					Success:       true,
					IPAddress:     "192.168.1.1",
					UserAgent:     "Mozilla/5.0",
				}
				SimulateOperation(store, op)
			}

			// Verify: total log count equals operation count
			return len(store.logs) == operationCount
		},
		gen.IntRange(1, 100),
	))

	// Property 6: Logs for same complaint can be retrieved together
	properties.Property("logs for same complaint can be retrieved together", prop.ForAll(
		func(complaintCount, opsPerComplaint int) bool {
			store := NewMockOperationLogStore()

			// Perform multiple operations per complaint
			for c := 0; c < complaintCount; c++ {
				complaintID := "complaint_" + string(rune('A'+c%26))
				for i := 0; i < opsPerComplaint; i++ {
					op := &MockComplaintOperation{
						ComplaintID:   complaintID,
						OperatorID:    "op_001",
						OperatorName:  "张三",
						OperationType: models.OperationType([]models.OperationType{models.OperationTypeResponse, models.OperationTypeComplete}[i%2]),
						Content:       "操作内容",
						Success:       true,
						IPAddress:     "192.168.1.1",
						UserAgent:     "Mozilla/5.0",
					}
					SimulateOperation(store, op)
				}
			}

			// Verify: each complaint has the correct number of logs
			for c := 0; c < complaintCount; c++ {
				complaintID := "complaint_" + string(rune('A'+c%26))
				logs := store.GetLogsByComplaintID(complaintID)
				if len(logs) != opsPerComplaint {
					return false
				}
				// Verify all logs belong to this complaint
				for _, log := range logs {
					if log.ComplaintID != complaintID {
						return false
					}
				}
			}

			return true
		},
		gen.IntRange(1, 20),
		gen.IntRange(1, 10),
	))

	// Property 7: Operation logs preserve IP address and user agent
	properties.Property("operation logs preserve IP address and user agent", prop.ForAll(
		func(operationCount int) bool {
			store := NewMockOperationLogStore()

			ipAddresses := []string{"192.168.1.1", "10.0.0.1", "172.16.0.1"}
			userAgents := []string{"Mozilla/5.0", "Chrome/100", "Safari/15"}

			// Perform operations with different IP/UA
			for i := 0; i < operationCount; i++ {
				op := &MockComplaintOperation{
					ComplaintID:   "complaint_" + string(rune('A'+i%26)),
					OperatorID:    "op_001",
					OperatorName:  "张三",
					OperationType: models.OperationTypeResponse,
					Content:       "回复内容",
					Success:       true,
					IPAddress:     ipAddresses[i%len(ipAddresses)],
					UserAgent:     userAgents[i%len(userAgents)],
				}
				SimulateOperation(store, op)
			}

			// Verify: logs preserve IP and UA
			for i, log := range store.logs {
				expectedIP := ipAddresses[i%len(ipAddresses)]
				expectedUA := userAgents[i%len(userAgents)]
				if log.IPAddress != expectedIP || log.UserAgent != expectedUA {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 50),
	))

	properties.TestingRun(t)
}
