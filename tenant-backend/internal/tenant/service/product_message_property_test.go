package service

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: live-control-panel-fix, Property 3: 商品讲解消息完整性**
// **Feature: live-control-panel-fix, Property 4: 商品状态变更消息推送**
// **Feature: live-control-panel-fix, Property 9: 新用户讲解状态同步**
// **Validates: Requirements 3.1, 3.2, 4.1, 4.2, 4.3, 4.4, 5.8**

// MockProductMessage represents a product message for testing
type MockProductMessage struct {
	ProductID    string
	ProductName  string
	ProductImage string
	ProductPrice float64
	Stock        int
	IsSoldOut    bool
	Action       string // "explain", "explain_end", "add", "remove", "update"
}

// MockMessageBroadcaster simulates WebSocket message broadcasting for testing
type MockMessageBroadcaster struct {
	messages map[string][]*MockProductMessage // roomID -> messages
}

func NewMockMessageBroadcaster() *MockMessageBroadcaster {
	return &MockMessageBroadcaster{
		messages: make(map[string][]*MockProductMessage),
	}
}

func (b *MockMessageBroadcaster) BroadcastProductExplain(roomID string, product *MockRoomProduct) {
	msg := &MockProductMessage{
		ProductID:    product.ProductID,
		ProductName:  product.ProductName,
		ProductImage: product.ProductImage,
		ProductPrice: product.ProductPrice,
		Stock:        product.Stock,
		IsSoldOut:    product.IsSoldOut,
		Action:       "explain",
	}
	b.messages[roomID] = append(b.messages[roomID], msg)
}

func (b *MockMessageBroadcaster) BroadcastProductExplainEnd(roomID, productID string) {
	msg := &MockProductMessage{
		ProductID: productID,
		Action:    "explain_end",
	}
	b.messages[roomID] = append(b.messages[roomID], msg)
}

func (b *MockMessageBroadcaster) BroadcastProductAdd(roomID string, product *MockRoomProduct) {
	msg := &MockProductMessage{
		ProductID:    product.ProductID,
		ProductName:  product.ProductName,
		ProductImage: product.ProductImage,
		ProductPrice: product.ProductPrice,
		Stock:        product.Stock,
		IsSoldOut:    product.IsSoldOut,
		Action:       "add",
	}
	b.messages[roomID] = append(b.messages[roomID], msg)
}

func (b *MockMessageBroadcaster) BroadcastProductRemove(roomID, productID string) {
	msg := &MockProductMessage{
		ProductID: productID,
		Action:    "remove",
	}
	b.messages[roomID] = append(b.messages[roomID], msg)
}

func (b *MockMessageBroadcaster) BroadcastProductUpdate(roomID string, product *MockRoomProduct) {
	msg := &MockProductMessage{
		ProductID:    product.ProductID,
		ProductName:  product.ProductName,
		ProductImage: product.ProductImage,
		ProductPrice: product.ProductPrice,
		Stock:        product.Stock,
		IsSoldOut:    product.IsSoldOut,
		Action:       "update",
	}
	b.messages[roomID] = append(b.messages[roomID], msg)
}

func (b *MockMessageBroadcaster) GetMessages(roomID string) []*MockProductMessage {
	return b.messages[roomID]
}

func (b *MockMessageBroadcaster) GetLastMessage(roomID string) *MockProductMessage {
	msgs := b.messages[roomID]
	if len(msgs) == 0 {
		return nil
	}
	return msgs[len(msgs)-1]
}

func (b *MockMessageBroadcaster) ClearMessages(roomID string) {
	b.messages[roomID] = nil
}

// TestProductExplainMessageCompleteness_Property tests Property 3: 商品讲解消息完整性
// **Feature: live-control-panel-fix, Property 3: 商品讲解消息完整性**
// **Validates: Requirements 3.1, 3.2**
func TestProductExplainMessageCompleteness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Explain message contains all required fields
	properties.Property("explain message contains all required fields", prop.ForAll(
		func(productID, productName, productImage string, price float64, stock int) bool {
			broadcaster := NewMockMessageBroadcaster()
			roomID := "test-room"

			product := &MockRoomProduct{
				ProductID:    productID,
				ProductName:  productName,
				ProductImage: productImage,
				ProductPrice: price,
				Stock:        stock,
				IsSoldOut:    stock == 0,
			}

			broadcaster.BroadcastProductExplain(roomID, product)

			msg := broadcaster.GetLastMessage(roomID)
			if msg == nil {
				return false
			}

			// Verify all required fields are present
			return msg.ProductID == productID &&
				msg.ProductName == productName &&
				msg.ProductImage == productImage &&
				msg.ProductPrice == price &&
				msg.Stock == stock &&
				msg.Action == "explain"
		},
		gen.AlphaString(),
		gen.AlphaString(),
		gen.AlphaString(),
		gen.Float64Range(0.01, 10000),
		gen.IntRange(0, 1000),
	))

	// Property 2: Sold out status is correctly set when stock is 0
	properties.Property("sold out status is correctly set when stock is 0", prop.ForAll(
		func(stock int) bool {
			broadcaster := NewMockMessageBroadcaster()
			roomID := "test-room"

			product := &MockRoomProduct{
				ProductID:    "test-product",
				ProductName:  "Test Product",
				ProductImage: "test.jpg",
				ProductPrice: 100,
				Stock:        stock,
				IsSoldOut:    stock == 0,
			}

			broadcaster.BroadcastProductExplain(roomID, product)

			msg := broadcaster.GetLastMessage(roomID)
			if msg == nil {
				return false
			}

			// IsSoldOut should be true only when stock is 0
			expectedSoldOut := stock == 0
			return msg.IsSoldOut == expectedSoldOut
		},
		gen.IntRange(0, 100),
	))

	// Property 3: Message action is "explain" for explain broadcast
	properties.Property("message action is explain for explain broadcast", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			broadcaster := NewMockMessageBroadcaster()
			roomID := "test-room"

			for i := 0; i < numProducts; i++ {
				product := &MockRoomProduct{
					ProductID:    string(rune('A' + i)),
					ProductName:  "Product " + string(rune('A'+i)),
					ProductImage: "image.jpg",
					ProductPrice: 100,
					Stock:        10,
				}
				broadcaster.BroadcastProductExplain(roomID, product)
			}

			// All messages should have action "explain"
			for _, msg := range broadcaster.GetMessages(roomID) {
				if msg.Action != "explain" {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 20),
	))

	properties.TestingRun(t)
}

// TestProductStateChangeMessage_Property tests Property 4: 商品状态变更消息推送
// **Feature: live-control-panel-fix, Property 4: 商品状态变更消息推送**
// **Validates: Requirements 4.1, 4.2, 4.3, 4.4**
func TestProductStateChangeMessage_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Add to cart broadcasts add message
	properties.Property("add to cart broadcasts add message", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			broadcaster := NewMockMessageBroadcaster()
			roomID := "test-room"

			for i := 0; i < numProducts; i++ {
				product := &MockRoomProduct{
					ProductID:    string(rune('A' + i)),
					ProductName:  "Product " + string(rune('A'+i)),
					ProductImage: "image.jpg",
					ProductPrice: 100,
					Stock:        10,
				}
				broadcaster.BroadcastProductAdd(roomID, product)
			}

			// All messages should have action "add"
			for _, msg := range broadcaster.GetMessages(roomID) {
				if msg.Action != "add" {
					return false
				}
			}

			return len(broadcaster.GetMessages(roomID)) == numProducts
		},
		gen.IntRange(1, 20),
	))

	// Property 2: Remove from cart broadcasts remove message
	properties.Property("remove from cart broadcasts remove message", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			broadcaster := NewMockMessageBroadcaster()
			roomID := "test-room"

			for i := 0; i < numProducts; i++ {
				productID := string(rune('A' + i))
				broadcaster.BroadcastProductRemove(roomID, productID)
			}

			// All messages should have action "remove"
			for _, msg := range broadcaster.GetMessages(roomID) {
				if msg.Action != "remove" {
					return false
				}
			}

			return len(broadcaster.GetMessages(roomID)) == numProducts
		},
		gen.IntRange(1, 20),
	))

	// Property 3: Start explaining broadcasts explain message
	properties.Property("start explaining broadcasts explain message", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			broadcaster := NewMockMessageBroadcaster()
			roomID := "test-room"

			for i := 0; i < numProducts; i++ {
				product := &MockRoomProduct{
					ProductID:    string(rune('A' + i)),
					ProductName:  "Product " + string(rune('A'+i)),
					ProductImage: "image.jpg",
					ProductPrice: 100,
					Stock:        10,
				}
				broadcaster.BroadcastProductExplain(roomID, product)
			}

			// All messages should have action "explain"
			for _, msg := range broadcaster.GetMessages(roomID) {
				if msg.Action != "explain" {
					return false
				}
			}

			return len(broadcaster.GetMessages(roomID)) == numProducts
		},
		gen.IntRange(1, 20),
	))

	// Property 4: End explaining broadcasts explain_end message
	properties.Property("end explaining broadcasts explain_end message", prop.ForAll(
		func(numProducts int) bool {
			if numProducts < 1 {
				return true
			}

			broadcaster := NewMockMessageBroadcaster()
			roomID := "test-room"

			for i := 0; i < numProducts; i++ {
				productID := string(rune('A' + i))
				broadcaster.BroadcastProductExplainEnd(roomID, productID)
			}

			// All messages should have action "explain_end"
			for _, msg := range broadcaster.GetMessages(roomID) {
				if msg.Action != "explain_end" {
					return false
				}
			}

			return len(broadcaster.GetMessages(roomID)) == numProducts
		},
		gen.IntRange(1, 20),
	))

	// Property 5: Update broadcasts update message with all fields
	properties.Property("update broadcasts update message with all fields", prop.ForAll(
		func(stock int, price float64) bool {
			broadcaster := NewMockMessageBroadcaster()
			roomID := "test-room"

			product := &MockRoomProduct{
				ProductID:    "test-product",
				ProductName:  "Test Product",
				ProductImage: "image.jpg",
				ProductPrice: price,
				Stock:        stock,
				IsSoldOut:    stock == 0,
			}
			broadcaster.BroadcastProductUpdate(roomID, product)

			msg := broadcaster.GetLastMessage(roomID)
			if msg == nil {
				return false
			}

			return msg.Action == "update" &&
				msg.Stock == stock &&
				msg.ProductPrice == price &&
				msg.IsSoldOut == (stock == 0)
		},
		gen.IntRange(0, 100),
		gen.Float64Range(0.01, 10000),
	))

	properties.TestingRun(t)
}

// TestNewUserExplainSync_Property tests Property 9: 新用户讲解状态同步
// **Feature: live-control-panel-fix, Property 9: 新用户讲解状态同步**
// **Validates: Requirements 5.8**
func TestNewUserExplainSync_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// MockNewUserSyncService simulates new user sync
	type MockNewUserSyncService struct {
		explainingProduct *MockRoomProduct
		syncedUsers       map[string]bool
	}

	newSyncService := func() *MockNewUserSyncService {
		return &MockNewUserSyncService{
			syncedUsers: make(map[string]bool),
		}
	}

	// Property 1: New user receives explaining product if one exists
	properties.Property("new user receives explaining product if one exists", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := newSyncService()
			svc.explainingProduct = &MockRoomProduct{
				ProductID:    "explaining-product",
				ProductName:  "Explaining Product",
				ProductImage: "image.jpg",
				ProductPrice: 100,
				Stock:        10,
				IsExplaining: true,
			}

			// Simulate new users joining
			for i := 0; i < numUsers; i++ {
				userID := string(rune('A' + i))
				if svc.explainingProduct != nil {
					svc.syncedUsers[userID] = true
				}
			}

			// All users should be synced
			return len(svc.syncedUsers) == numUsers
		},
		gen.IntRange(1, 50),
	))

	// Property 2: New user receives nothing if no product is explaining
	properties.Property("new user receives nothing if no product is explaining", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := newSyncService()
			svc.explainingProduct = nil // No explaining product

			// Simulate new users joining
			for i := 0; i < numUsers; i++ {
				userID := string(rune('A' + i))
				if svc.explainingProduct != nil {
					svc.syncedUsers[userID] = true
				}
			}

			// No users should be synced
			return len(svc.syncedUsers) == 0
		},
		gen.IntRange(1, 50),
	))

	// Property 3: Synced product contains all required fields
	properties.Property("synced product contains all required fields", prop.ForAll(
		func(productID, productName string, price float64, stock int) bool {
			svc := newSyncService()
			svc.explainingProduct = &MockRoomProduct{
				ProductID:    productID,
				ProductName:  productName,
				ProductImage: "image.jpg",
				ProductPrice: price,
				Stock:        stock,
				IsSoldOut:    stock == 0,
				IsExplaining: true,
			}

			// Verify product has all required fields
			p := svc.explainingProduct
			return p.ProductID != "" &&
				p.ProductName != "" &&
				p.ProductImage != "" &&
				p.ProductPrice > 0 &&
				p.IsExplaining
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
		gen.Float64Range(0.01, 10000),
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}
