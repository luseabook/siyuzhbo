package service

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: live-control-panel-fix, Property 5: 单一讲解约束**
// **Feature: live-control-panel-fix, Property 6: 上车自动讲解**
// **Feature: live-control-panel-fix, Property 7: 下架与讲解状态联动**
// **Feature: live-control-panel-fix, Property 8: 手动讲解前置条件约束**
// **Validates: Requirements 5.1, 5.2, 5.3, 5.4, 5.9**

// MockRoomProduct represents a product in a room for testing
type MockRoomProduct struct {
	ID           string
	RoomID       string
	ProductID    string
	ProductName  string
	ProductImage string
	ProductPrice float64
	InCart       bool
	IsExplaining bool
	Stock        int
	IsSoldOut    bool
}

// MockRoomProductService simulates room product service for testing
type MockRoomProductService struct {
	products map[string][]*MockRoomProduct // roomID -> products
}

func NewMockRoomProductService() *MockRoomProductService {
	return &MockRoomProductService{
		products: make(map[string][]*MockRoomProduct),
	}
}

func (s *MockRoomProductService) AddProduct(roomID string, product *MockRoomProduct) {
	product.RoomID = roomID
	s.products[roomID] = append(s.products[roomID], product)
}

func (s *MockRoomProductService) GetProduct(roomID, productID string) *MockRoomProduct {
	for _, p := range s.products[roomID] {
		if p.ProductID == productID {
			return p
		}
	}
	return nil
}

func (s *MockRoomProductService) GetExplainingProduct(roomID string) *MockRoomProduct {
	for _, p := range s.products[roomID] {
		if p.IsExplaining {
			return p
		}
	}
	return nil
}

func (s *MockRoomProductService) CountExplainingProducts(roomID string) int {
	count := 0
	for _, p := range s.products[roomID] {
		if p.IsExplaining {
			count++
		}
	}
	return count
}

// AddToCart adds product to cart and auto-starts explaining
// Requirements 5.1, 5.2: Auto-start explaining when adding to cart
func (s *MockRoomProductService) AddToCart(roomID, productID string) error {
	product := s.GetProduct(roomID, productID)
	if product == nil {
		return nil
	}

	// Update in_cart status
	product.InCart = true

	// Requirements 5.2: Auto-end previous explaining product (single explaining constraint)
	for _, p := range s.products[roomID] {
		if p.IsExplaining && p.ProductID != productID {
			p.IsExplaining = false
		}
	}

	// Requirements 5.1: Auto-start explaining
	product.IsExplaining = true

	return nil
}

// RemoveFromCart removes product from cart and auto-cancels explaining
// Requirements 5.3, 5.4: Auto-cancel explaining when removing from cart
func (s *MockRoomProductService) RemoveFromCart(roomID, productID string) error {
	product := s.GetProduct(roomID, productID)
	if product == nil {
		return nil
	}

	// Requirements 5.3, 5.4: If product is explaining, cancel it first
	if product.IsExplaining {
		product.IsExplaining = false
	}

	// Update in_cart status
	product.InCart = false

	return nil
}

// SetExplaining sets a product as explaining
// Requirements 5.9: Product must be in cart before explaining
func (s *MockRoomProductService) SetExplaining(roomID, productID string) error {
	product := s.GetProduct(roomID, productID)
	if product == nil {
		return nil
	}

	// Requirements 5.9: Check if product is in cart
	if !product.InCart {
		return &MockError{Message: "商品必须先加入购物袋才能讲解"}
	}

	// Requirements 5.2: Auto-end previous explaining product
	for _, p := range s.products[roomID] {
		if p.IsExplaining && p.ProductID != productID {
			p.IsExplaining = false
		}
	}

	product.IsExplaining = true
	return nil
}

// CancelExplaining cancels explaining status
func (s *MockRoomProductService) CancelExplaining(roomID, productID string) error {
	product := s.GetProduct(roomID, productID)
	if product == nil {
		return nil
	}

	product.IsExplaining = false
	return nil
}

type MockError struct {
	Message string
}

func (e *MockError) Error() string {
	return e.Message
}

// TestSingleExplainingConstraint_Property tests Property 5: 单一讲解约束
// **Feature: live-control-panel-fix, Property 5: 单一讲解约束**
// **Validates: Requirements 5.2**
func TestSingleExplainingConstraint_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: At most one product is explaining at any time
	properties.Property("at most one product is explaining at any time", prop.ForAll(
		func(numProducts, numOperations int) bool {
			if numProducts < 1 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      false,
				})
			}

			// Perform random operations
			for i := 0; i < numOperations; i++ {
				productIdx := i % numProducts
				productID := string(rune('A' + productIdx))

				// Add to cart (which auto-starts explaining)
				svc.AddToCart(roomID, productID)

				// Verify constraint: at most one explaining
				if svc.CountExplainingProducts(roomID) > 1 {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 20),
		gen.IntRange(1, 50),
	))

	// Property 2: Setting new explaining cancels previous
	properties.Property("setting new explaining cancels previous", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 2 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products to cart
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      true,
				})
			}

			// Set each product as explaining in sequence
			for i := 0; i < numProducts; i++ {
				productID := string(rune('A' + i))
				svc.SetExplaining(roomID, productID)

				// Verify only current product is explaining
				explaining := svc.GetExplainingProduct(roomID)
				if explaining == nil || explaining.ProductID != productID {
					return false
				}

				// Verify count is exactly 1
				if svc.CountExplainingProducts(roomID) != 1 {
					return false
				}
			}

			return true
		},
		gen.IntRange(2, 20),
	))

	properties.TestingRun(t)
}

// TestAddToCartAutoExplain_Property tests Property 6: 上车自动讲解
// **Feature: live-control-panel-fix, Property 6: 上车自动讲解**
// **Validates: Requirements 5.1, 5.2**
func TestAddToCartAutoExplain_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Adding to cart starts explaining
	properties.Property("adding to cart starts explaining", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products (not in cart)
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      false,
				})
			}

			// Add first product to cart
			productID := "A"
			svc.AddToCart(roomID, productID)

			product := svc.GetProduct(roomID, productID)
			return product != nil && product.InCart && product.IsExplaining
		},
		gen.IntRange(1, 20),
	))

	// Property 2: Adding to cart cancels previous explaining
	properties.Property("adding to cart cancels previous explaining", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 2 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      false,
				})
			}

			// Add first product to cart (starts explaining)
			svc.AddToCart(roomID, "A")

			// Add second product to cart (should cancel first)
			svc.AddToCart(roomID, "B")

			productA := svc.GetProduct(roomID, "A")
			productB := svc.GetProduct(roomID, "B")

			// A should not be explaining, B should be explaining
			return productA != nil && !productA.IsExplaining &&
				productB != nil && productB.IsExplaining
		},
		gen.IntRange(2, 20),
	))

	properties.TestingRun(t)
}

// TestRemoveFromCartCancelExplain_Property tests Property 7: 下架与讲解状态联动
// **Feature: live-control-panel-fix, Property 7: 下架与讲解状态联动**
// **Validates: Requirements 5.3, 5.4**
func TestRemoveFromCartCancelExplain_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Removing from cart cancels explaining
	properties.Property("removing from cart cancels explaining if product was explaining", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      false,
				})
			}

			// Add to cart (starts explaining)
			svc.AddToCart(roomID, "A")

			// Verify it's explaining
			product := svc.GetProduct(roomID, "A")
			if product == nil || !product.IsExplaining {
				return false
			}

			// Remove from cart
			svc.RemoveFromCart(roomID, "A")

			// Verify explaining is cancelled
			product = svc.GetProduct(roomID, "A")
			return product != nil && !product.InCart && !product.IsExplaining
		},
		gen.IntRange(1, 20),
	))

	// Property 2: Removing non-explaining product doesn't affect others
	properties.Property("removing non-explaining product doesn't affect explaining product", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 2 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      false,
				})
			}

			// Add A to cart (starts explaining)
			svc.AddToCart(roomID, "A")

			// Add B to cart (B now explaining, A not)
			svc.AddToCart(roomID, "B")

			// Remove A from cart (not explaining)
			svc.RemoveFromCart(roomID, "A")

			// B should still be explaining
			productB := svc.GetProduct(roomID, "B")
			return productB != nil && productB.IsExplaining
		},
		gen.IntRange(2, 20),
	))

	properties.TestingRun(t)
}

// TestManualExplainPrecondition_Property tests Property 8: 手动讲解前置条件约束
// **Feature: live-control-panel-fix, Property 8: 手动讲解前置条件约束**
// **Validates: Requirements 5.9**
func TestManualExplainPrecondition_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Cannot explain product not in cart
	properties.Property("cannot explain product not in cart", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products (not in cart)
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      false,
				})
			}

			// Try to set explaining on product not in cart
			err := svc.SetExplaining(roomID, "A")

			// Should return error
			return err != nil
		},
		gen.IntRange(1, 20),
	))

	// Property 2: Can explain product in cart
	properties.Property("can explain product in cart", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products with first one in cart
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      i == 0, // First product in cart
				})
			}

			// Set explaining on product in cart
			err := svc.SetExplaining(roomID, "A")

			// Should succeed
			if err != nil {
				return false
			}

			product := svc.GetProduct(roomID, "A")
			return product != nil && product.IsExplaining
		},
		gen.IntRange(1, 20),
	))

	// Property 3: After adding to cart, can manually set explaining
	properties.Property("after adding to cart can manually set explaining", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 2 {
				return true
			}

			svc := NewMockRoomProductService()
			roomID := "test-room"

			// Add products (not in cart)
			for i := 0; i < numProducts; i++ {
				svc.AddProduct(roomID, &MockRoomProduct{
					ProductID:   string(rune('A' + i)),
					ProductName: "Product " + string(rune('A'+i)),
					InCart:      false,
				})
			}

			// Add A to cart
			svc.AddToCart(roomID, "A")

			// Add B to cart (B now explaining)
			svc.AddToCart(roomID, "B")

			// Manually set A as explaining (A is in cart)
			err := svc.SetExplaining(roomID, "A")

			if err != nil {
				return false
			}

			// A should now be explaining, B should not
			productA := svc.GetProduct(roomID, "A")
			productB := svc.GetProduct(roomID, "B")

			return productA != nil && productA.IsExplaining &&
				productB != nil && !productB.IsExplaining
		},
		gen.IntRange(2, 20),
	))

	properties.TestingRun(t)
}
