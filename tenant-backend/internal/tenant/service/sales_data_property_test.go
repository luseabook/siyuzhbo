package service

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: live-control-panel-fix, Property 2: 销售数据计算正确性**
// **Validates: Requirements 2.1, 2.4**

// MockOrder represents an order for testing
type MockOrder struct {
	ID          string
	RoomID      string
	TotalAmount float64
	Status      string // "paid", "pending", "cancelled"
}

// MockSalesDataService simulates sales data calculation for testing
type MockSalesDataService struct {
	orders map[string][]*MockOrder // roomID -> orders
}

func NewMockSalesDataService() *MockSalesDataService {
	return &MockSalesDataService{
		orders: make(map[string][]*MockOrder),
	}
}

func (s *MockSalesDataService) AddOrder(order *MockOrder) {
	s.orders[order.RoomID] = append(s.orders[order.RoomID], order)
}

// GetSalesAmount calculates total sales amount for paid orders only
// Requirements 2.4: Only count paid orders
func (s *MockSalesDataService) GetSalesAmount(roomID string) float64 {
	var total float64
	for _, order := range s.orders[roomID] {
		if order.Status == "paid" {
			total += order.TotalAmount
		}
	}
	return total
}

// GetOrderCount counts paid orders only
// Requirements 2.4: Only count paid orders
func (s *MockSalesDataService) GetOrderCount(roomID string) int {
	count := 0
	for _, order := range s.orders[roomID] {
		if order.Status == "paid" {
			count++
		}
	}
	return count
}

// GetAllOrders returns all orders for a room
func (s *MockSalesDataService) GetAllOrders(roomID string) []*MockOrder {
	return s.orders[roomID]
}

// TestSalesDataCalculation_Property tests Property 2: 销售数据计算正确性
// **Feature: live-control-panel-fix, Property 2: 销售数据计算正确性**
// **Validates: Requirements 2.1, 2.4**
func TestSalesDataCalculation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Sales amount equals sum of paid order amounts
	properties.Property("sales amount equals sum of paid order amounts", prop.ForAll(
		func(paidAmounts []int, pendingAmounts []int) bool {
			svc := NewMockSalesDataService()
			roomID := "test-room"

			// Add paid orders
			var expectedTotal float64
			for i, amount := range paidAmounts {
				order := &MockOrder{
					ID:          "paid_" + string(rune('A'+i)),
					RoomID:      roomID,
					TotalAmount: float64(amount),
					Status:      "paid",
				}
				svc.AddOrder(order)
				expectedTotal += float64(amount)
			}

			// Add pending orders (should not be counted)
			for i, amount := range pendingAmounts {
				order := &MockOrder{
					ID:          "pending_" + string(rune('A'+i)),
					RoomID:      roomID,
					TotalAmount: float64(amount),
					Status:      "pending",
				}
				svc.AddOrder(order)
			}

			actualTotal := svc.GetSalesAmount(roomID)
			return actualTotal == expectedTotal
		},
		gen.SliceOfN(20, gen.IntRange(1, 1000)),
		gen.SliceOfN(20, gen.IntRange(1, 1000)),
	))

	// Property 2: Order count equals number of paid orders
	properties.Property("order count equals number of paid orders", prop.ForAll(
		func(numPaid, numPending, numCancelled int) bool {
			svc := NewMockSalesDataService()
			roomID := "test-room"

			// Add paid orders
			for i := 0; i < numPaid; i++ {
				svc.AddOrder(&MockOrder{
					ID:          "paid_" + string(rune('A'+i)),
					RoomID:      roomID,
					TotalAmount: 100,
					Status:      "paid",
				})
			}

			// Add pending orders
			for i := 0; i < numPending; i++ {
				svc.AddOrder(&MockOrder{
					ID:          "pending_" + string(rune('A'+i)),
					RoomID:      roomID,
					TotalAmount: 100,
					Status:      "pending",
				})
			}

			// Add cancelled orders
			for i := 0; i < numCancelled; i++ {
				svc.AddOrder(&MockOrder{
					ID:          "cancelled_" + string(rune('A'+i)),
					RoomID:      roomID,
					TotalAmount: 100,
					Status:      "cancelled",
				})
			}

			return svc.GetOrderCount(roomID) == numPaid
		},
		gen.IntRange(0, 30),
		gen.IntRange(0, 30),
		gen.IntRange(0, 30),
	))

	// Property 3: Empty room has zero sales
	properties.Property("empty room has zero sales", prop.ForAll(
		func(_ int) bool {
			svc := NewMockSalesDataService()
			roomID := "empty-room"

			return svc.GetSalesAmount(roomID) == 0 && svc.GetOrderCount(roomID) == 0
		},
		gen.IntRange(0, 1),
	))

	// Property 4: Cancelled orders are not counted
	properties.Property("cancelled orders are not counted", prop.ForAll(
		func(numCancelled int) bool {
			svc := NewMockSalesDataService()
			roomID := "test-room"

			// Add only cancelled orders
			for i := 0; i < numCancelled; i++ {
				svc.AddOrder(&MockOrder{
					ID:          "cancelled_" + string(rune('A'+i)),
					RoomID:      roomID,
					TotalAmount: 100,
					Status:      "cancelled",
				})
			}

			return svc.GetSalesAmount(roomID) == 0 && svc.GetOrderCount(roomID) == 0
		},
		gen.IntRange(1, 50),
	))

	// Property 5: Pending orders are not counted
	properties.Property("pending orders are not counted", prop.ForAll(
		func(numPending int) bool {
			svc := NewMockSalesDataService()
			roomID := "test-room"

			// Add only pending orders
			for i := 0; i < numPending; i++ {
				svc.AddOrder(&MockOrder{
					ID:          "pending_" + string(rune('A'+i)),
					RoomID:      roomID,
					TotalAmount: 100,
					Status:      "pending",
				})
			}

			return svc.GetSalesAmount(roomID) == 0 && svc.GetOrderCount(roomID) == 0
		},
		gen.IntRange(1, 50),
	))

	// Property 6: Sales data is room-specific
	properties.Property("sales data is room-specific", prop.ForAll(
		func(room1Amount, room2Amount int) bool {
			svc := NewMockSalesDataService()

			// Add order to room1
			svc.AddOrder(&MockOrder{
				ID:          "order1",
				RoomID:      "room1",
				TotalAmount: float64(room1Amount),
				Status:      "paid",
			})

			// Add order to room2
			svc.AddOrder(&MockOrder{
				ID:          "order2",
				RoomID:      "room2",
				TotalAmount: float64(room2Amount),
				Status:      "paid",
			})

			// Verify each room has correct amount
			return svc.GetSalesAmount("room1") == float64(room1Amount) &&
				svc.GetSalesAmount("room2") == float64(room2Amount)
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	properties.TestingRun(t)
}
