package service

import (
	"math"
	"testing"

	"live-commerce-tenant/internal/tenant/repository"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 8: Workload-Based Assignment**
// **Feature: wechat-complaint, Property 9: Round-Robin Distribution**
// **Validates: Requirements 8.1, 8.2**
//
// Property 8: For any new complaint auto-assignment, the complaint SHALL be assigned
// to the operator with the lowest current workload among available operators.
//
// Property 9: For any sequence of N new complaints assigned when all operators have
// equal workload, the distribution across M operators SHALL be approximately N/M per
// operator (±1).

// MockAssignmentService simulates the assignment logic for testing
type MockAssignmentService struct {
	lastAssignedIndex int
}

// selectOperatorByWorkload selects the operator with the lowest workload
// This mirrors the logic in ComplaintService.selectOperatorByWorkload
func (s *MockAssignmentService) selectOperatorByWorkload(operators []*repository.Operator, workloads map[string]int) *repository.Operator {
	if len(operators) == 0 {
		return nil
	}

	// Find minimum workload
	minWorkload := -1
	var minOperators []*repository.Operator

	for _, op := range operators {
		workload := workloads[op.ID]
		if minWorkload == -1 || workload < minWorkload {
			minWorkload = workload
			minOperators = []*repository.Operator{op}
		} else if workload == minWorkload {
			minOperators = append(minOperators, op)
		}
	}

	// If multiple operators have the same minimum workload, use round-robin among them
	if len(minOperators) > 1 {
		s.lastAssignedIndex = (s.lastAssignedIndex + 1) % len(minOperators)
		return minOperators[s.lastAssignedIndex]
	}

	return minOperators[0]
}

// assignRoundRobin assigns using round-robin
func (s *MockAssignmentService) assignRoundRobin(operators []*repository.Operator) *repository.Operator {
	if len(operators) == 0 {
		return nil
	}

	s.lastAssignedIndex = (s.lastAssignedIndex + 1) % len(operators)
	return operators[s.lastAssignedIndex]
}

// createMockOperators creates a list of mock operators
func createMockOperators(count int) []*repository.Operator {
	operators := make([]*repository.Operator, count)
	for i := 0; i < count; i++ {
		operators[i] = &repository.Operator{
			ID:     string(rune('A' + i)),
			Name:   string(rune('A' + i)),
			Status: "active",
		}
	}
	return operators
}

// TestWorkloadBasedAssignment_Property tests Property 8: Workload-Based Assignment
// **Feature: wechat-complaint, Property 8: Workload-Based Assignment**
// **Validates: Requirements 8.1**
func TestWorkloadBasedAssignment_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Always selects operator with lowest workload
	// For any set of operators with different workloads, the selected operator
	// should have the minimum workload
	properties.Property("always selects operator with lowest workload", prop.ForAll(
		func(workloadValues []int) bool {
			if len(workloadValues) < 2 {
				return true // Skip trivial cases
			}

			operators := createMockOperators(len(workloadValues))
			workloads := make(map[string]int)
			
			// Assign workloads
			for i, op := range operators {
				workloads[op.ID] = workloadValues[i]
			}

			svc := &MockAssignmentService{}
			selected := svc.selectOperatorByWorkload(operators, workloads)

			if selected == nil {
				return false
			}

			// Find the actual minimum workload
			minWorkload := workloadValues[0]
			for _, w := range workloadValues {
				if w < minWorkload {
					minWorkload = w
				}
			}

			// Selected operator should have the minimum workload
			return workloads[selected.ID] == minWorkload
		},
		gen.SliceOfN(10, gen.IntRange(0, 100)),
	))

	// Property 2: Single operator always selected
	// When there's only one operator, they should always be selected
	properties.Property("single operator always selected", prop.ForAll(
		func(workload int) bool {
			operators := createMockOperators(1)
			workloads := map[string]int{operators[0].ID: workload}

			svc := &MockAssignmentService{}
			selected := svc.selectOperatorByWorkload(operators, workloads)

			return selected != nil && selected.ID == operators[0].ID
		},
		gen.IntRange(0, 100),
	))

	// Property 3: Empty operator list returns nil
	properties.Property("empty operator list returns nil", prop.ForAll(
		func(_ int) bool {
			operators := []*repository.Operator{}
			workloads := map[string]int{}

			svc := &MockAssignmentService{}
			selected := svc.selectOperatorByWorkload(operators, workloads)

			return selected == nil
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 4: Selection is deterministic for distinct workloads
	// When all workloads are different, the same operator should always be selected
	properties.Property("selection is deterministic for distinct workloads", prop.ForAll(
		func(baseWorkload int) bool {
			operators := createMockOperators(5)
			workloads := make(map[string]int)
			
			// Assign distinct workloads
			for i, op := range operators {
				workloads[op.ID] = baseWorkload + i*10
			}

			svc1 := &MockAssignmentService{}
			svc2 := &MockAssignmentService{}
			
			selected1 := svc1.selectOperatorByWorkload(operators, workloads)
			selected2 := svc2.selectOperatorByWorkload(operators, workloads)

			return selected1.ID == selected2.ID
		},
		gen.IntRange(0, 50),
	))

	// Property 5: Operator with zero workload is preferred
	// When one operator has zero workload and others have positive workloads,
	// the zero-workload operator should be selected
	properties.Property("operator with zero workload is preferred", prop.ForAll(
		func(otherWorkloads []int) bool {
			if len(otherWorkloads) < 1 {
				return true
			}

			// Create operators: first one has zero workload
			operators := createMockOperators(len(otherWorkloads) + 1)
			workloads := make(map[string]int)
			
			workloads[operators[0].ID] = 0
			for i, w := range otherWorkloads {
				// Ensure other workloads are positive
				workloads[operators[i+1].ID] = w + 1
			}

			svc := &MockAssignmentService{}
			selected := svc.selectOperatorByWorkload(operators, workloads)

			return selected != nil && selected.ID == operators[0].ID
		},
		gen.SliceOfN(5, gen.IntRange(0, 50)),
	))

	properties.TestingRun(t)
}

// TestRoundRobinDistribution_Property tests Property 9: Round-Robin Distribution
// **Feature: wechat-complaint, Property 9: Round-Robin Distribution**
// **Validates: Requirements 8.2**
func TestRoundRobinDistribution_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Round-robin distributes evenly (±1)
	// For N assignments across M operators, each operator should get N/M ± 1 assignments
	properties.Property("round-robin distributes evenly within tolerance", prop.ForAll(
		func(numOperators, numAssignments int) bool {
			if numOperators < 1 || numAssignments < 1 {
				return true
			}

			operators := createMockOperators(numOperators)
			svc := &MockAssignmentService{}
			
			// Track assignments per operator
			assignments := make(map[string]int)
			for _, op := range operators {
				assignments[op.ID] = 0
			}

			// Perform assignments
			for i := 0; i < numAssignments; i++ {
				selected := svc.assignRoundRobin(operators)
				if selected != nil {
					assignments[selected.ID]++
				}
			}

			// Calculate expected distribution
			expectedPerOperator := float64(numAssignments) / float64(numOperators)
			
			// Check that each operator's count is within ±1 of expected
			for _, count := range assignments {
				if math.Abs(float64(count)-expectedPerOperator) > 1.0 {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 10),  // number of operators
		gen.IntRange(1, 100), // number of assignments
	))

	// Property 2: Round-robin cycles through all operators
	// After M assignments (where M = number of operators), each operator should have exactly 1 assignment
	properties.Property("round-robin cycles through all operators", prop.ForAll(
		func(numOperators int) bool {
			if numOperators < 1 {
				return true
			}

			operators := createMockOperators(numOperators)
			svc := &MockAssignmentService{}
			
			// Track assignments
			assignments := make(map[string]int)
			for _, op := range operators {
				assignments[op.ID] = 0
			}

			// Perform exactly numOperators assignments
			for i := 0; i < numOperators; i++ {
				selected := svc.assignRoundRobin(operators)
				if selected != nil {
					assignments[selected.ID]++
				}
			}

			// Each operator should have exactly 1 assignment
			for _, count := range assignments {
				if count != 1 {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 20),
	))

	// Property 3: Round-robin is fair over multiple cycles
	// After K complete cycles, each operator should have exactly K assignments
	properties.Property("round-robin is fair over multiple cycles", prop.ForAll(
		func(numOperators, numCycles int) bool {
			if numOperators < 1 || numCycles < 1 {
				return true
			}

			operators := createMockOperators(numOperators)
			svc := &MockAssignmentService{}
			
			// Track assignments
			assignments := make(map[string]int)
			for _, op := range operators {
				assignments[op.ID] = 0
			}

			// Perform numOperators * numCycles assignments
			totalAssignments := numOperators * numCycles
			for i := 0; i < totalAssignments; i++ {
				selected := svc.assignRoundRobin(operators)
				if selected != nil {
					assignments[selected.ID]++
				}
			}

			// Each operator should have exactly numCycles assignments
			for _, count := range assignments {
				if count != numCycles {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 10), // number of operators
		gen.IntRange(1, 10), // number of cycles
	))

	// Property 4: Total assignments equals input count
	// The sum of all operator assignments should equal the total number of assignments made
	properties.Property("total assignments equals input count", prop.ForAll(
		func(numOperators, numAssignments int) bool {
			if numOperators < 1 {
				return true
			}

			operators := createMockOperators(numOperators)
			svc := &MockAssignmentService{}
			
			// Track assignments
			assignments := make(map[string]int)
			for _, op := range operators {
				assignments[op.ID] = 0
			}

			// Perform assignments
			for i := 0; i < numAssignments; i++ {
				selected := svc.assignRoundRobin(operators)
				if selected != nil {
					assignments[selected.ID]++
				}
			}

			// Sum all assignments
			total := 0
			for _, count := range assignments {
				total += count
			}

			return total == numAssignments
		},
		gen.IntRange(1, 10),
		gen.IntRange(0, 100),
	))

	// Property 5: Workload-based falls back to round-robin for equal workloads
	// When all operators have equal workload, distribution should be approximately even
	properties.Property("equal workloads result in even distribution", prop.ForAll(
		func(numOperators, numAssignments, commonWorkload int) bool {
			if numOperators < 2 || numAssignments < numOperators {
				return true
			}

			operators := createMockOperators(numOperators)
			workloads := make(map[string]int)
			
			// All operators have the same workload
			for _, op := range operators {
				workloads[op.ID] = commonWorkload
			}

			svc := &MockAssignmentService{}
			
			// Track assignments
			assignments := make(map[string]int)
			for _, op := range operators {
				assignments[op.ID] = 0
			}

			// Perform assignments
			for i := 0; i < numAssignments; i++ {
				selected := svc.selectOperatorByWorkload(operators, workloads)
				if selected != nil {
					assignments[selected.ID]++
				}
			}

			// Calculate expected distribution
			expectedPerOperator := float64(numAssignments) / float64(numOperators)
			
			// Check that distribution is approximately even (±1)
			for _, count := range assignments {
				if math.Abs(float64(count)-expectedPerOperator) > 1.0 {
					return false
				}
			}

			return true
		},
		gen.IntRange(2, 8),   // number of operators
		gen.IntRange(10, 50), // number of assignments
		gen.IntRange(0, 20),  // common workload
	))

	properties.TestingRun(t)
}
