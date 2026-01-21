package service

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: distribution-enhancement, Property 1: 客户换绑后推广关系正确更新**
// **Validates: Requirements 1.1**
//
// Property: For any customer and valid new promoter, after rebind operation,
// the customer's spread_uid should equal the new promoter's ID.

// mockMemberStore simulates the database for testing rebind operations
type mockMemberStore struct {
	members map[string]*mockMember
}

type mockMember struct {
	ID         string
	Nickname   string
	Phone      string
	SpreadUID  string // The promoter ID this customer is bound to
	IsPromoter int    // 1 = is a promoter, 0 = not a promoter
}

func newMockMemberStore() *mockMemberStore {
	return &mockMemberStore{
		members: make(map[string]*mockMember),
	}
}

func (m *mockMemberStore) addMember(member *mockMember) {
	m.members[member.ID] = member
}

func (m *mockMemberStore) getMember(id string) (*mockMember, bool) {
	member, ok := m.members[id]
	if !ok {
		return nil, false
	}
	// Return a copy to avoid mutation
	return &mockMember{
		ID:         member.ID,
		Nickname:   member.Nickname,
		Phone:      member.Phone,
		SpreadUID:  member.SpreadUID,
		IsPromoter: member.IsPromoter,
	}, true
}

func (m *mockMemberStore) isValidPromoter(id string) bool {
	member, ok := m.members[id]
	return ok && member.IsPromoter == 1
}

// rebindCustomer simulates the RebindCustomer operation
// Returns error message if operation fails, empty string if successful
func (m *mockMemberStore) rebindCustomer(customerID, newPromoterID string) string {
	// Check customer exists
	customer, ok := m.members[customerID]
	if !ok {
		return "客户不存在"
	}

	// Check new promoter exists and is valid
	if !m.isValidPromoter(newPromoterID) {
		return "新推广员不存在或不是有效推广员"
	}

	// Check for circular binding (simplified: customer cannot be bound to themselves)
	if customerID == newPromoterID {
		return "不能形成循环推广关系"
	}

	// Perform the rebind
	customer.SpreadUID = newPromoterID
	return ""
}

// genMemberID generates valid member IDs (UUID-like strings)
func genMemberID() gopter.Gen {
	return gen.IntRange(8, 20).FlatMap(func(n interface{}) gopter.Gen {
		length := n.(int)
		return gen.SliceOfN(length, gen.AlphaChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}

// genDistinctMemberIDs generates two distinct member IDs
func genDistinctMemberIDs() gopter.Gen {
	return gopter.CombineGens(
		genMemberID(),
		gen.IntRange(1, 100),
	).Map(func(vals []interface{}) []string {
		base := vals[0].(string)
		suffix := vals[1].(int)
		return []string{
			base + "customer",
			base + "promoter" + string(rune('0'+suffix%10)),
		}
	})
}

// TestSingleCustomerRebind_Property tests that after rebinding a customer,
// the customer's spread_uid equals the new promoter's ID.
// **Feature: distribution-enhancement, Property 1: 客户换绑后推广关系正确更新**
// **Validates: Requirements 1.1**
func TestSingleCustomerRebind_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: After rebind, customer's spread_uid equals new promoter ID
	properties.Property("customer spread_uid equals new promoter ID after rebind", prop.ForAll(
		func(ids []string, originalPromoterID string) bool {
			customerID := ids[0]
			newPromoterID := ids[1]

			store := newMockMemberStore()

			// Setup: Create customer with original promoter binding
			store.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  originalPromoterID,
				IsPromoter: 0,
			})

			// Setup: Create original promoter (if not empty)
			if originalPromoterID != "" {
				store.addMember(&mockMember{
					ID:         originalPromoterID,
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Setup: Create new promoter (must be valid promoter)
			store.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Perform rebind
			errMsg := store.rebindCustomer(customerID, newPromoterID)
			if errMsg != "" {
				// Rebind failed - this is unexpected for valid inputs
				return false
			}

			// Verify: Customer's spread_uid should equal new promoter ID
			customer, ok := store.getMember(customerID)
			if !ok {
				return false
			}

			return customer.SpreadUID == newPromoterID
		},
		genDistinctMemberIDs(),                                                    // customerID, newPromoterID (guaranteed distinct)
		gen.OneConstOf("", "original_promoter_1", "original_promoter_2", "orig3"), // originalPromoterID (can be empty)
	))

	// Property 2: Rebind to invalid promoter fails and preserves original binding
	properties.Property("rebind to invalid promoter fails and preserves original binding", prop.ForAll(
		func(ids []string, originalPromoterID string) bool {
			customerID := ids[0]
			invalidPromoterID := ids[1]

			store := newMockMemberStore()

			// Setup: Create customer with original promoter binding
			store.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  originalPromoterID,
				IsPromoter: 0,
			})

			// Setup: Create original promoter (if not empty)
			if originalPromoterID != "" {
				store.addMember(&mockMember{
					ID:         originalPromoterID,
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Setup: Create invalid promoter (is_promoter = 0)
			store.addMember(&mockMember{
				ID:         invalidPromoterID,
				Nickname:   "InvalidPromoter",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 0, // Not a valid promoter
			})

			// Action: Attempt rebind to invalid promoter
			errMsg := store.rebindCustomer(customerID, invalidPromoterID)

			// Verify: Should fail
			if errMsg == "" {
				return false
			}

			// Verify: Original binding should be preserved
			customer, ok := store.getMember(customerID)
			if !ok {
				return false
			}

			return customer.SpreadUID == originalPromoterID
		},
		genDistinctMemberIDs(), // customerID, invalidPromoterID (guaranteed distinct)
		gen.OneConstOf("", "original_promoter_1", "original_promoter_2"), // originalPromoterID
	))

	// Property 3: Rebind to non-existent promoter fails
	properties.Property("rebind to non-existent promoter fails", prop.ForAll(
		func(ids []string, originalPromoterID string) bool {
			customerID := ids[0]
			nonExistentPromoterID := ids[1]

			store := newMockMemberStore()

			// Setup: Create customer with original promoter binding
			store.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  originalPromoterID,
				IsPromoter: 0,
			})

			// Setup: Create original promoter (if not empty)
			if originalPromoterID != "" {
				store.addMember(&mockMember{
					ID:         originalPromoterID,
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Note: nonExistentPromoterID is NOT added to the store

			// Action: Attempt rebind to non-existent promoter
			errMsg := store.rebindCustomer(customerID, nonExistentPromoterID)

			// Verify: Should fail
			if errMsg == "" {
				return false
			}

			// Verify: Original binding should be preserved
			customer, ok := store.getMember(customerID)
			if !ok {
				return false
			}

			return customer.SpreadUID == originalPromoterID
		},
		genDistinctMemberIDs(), // customerID, nonExistentPromoterID (guaranteed distinct)
		gen.OneConstOf("", "original_promoter_1", "original_promoter_2"), // originalPromoterID
	))

	// Property 4: Rebind for non-existent customer fails
	properties.Property("rebind for non-existent customer fails", prop.ForAll(
		func(ids []string) bool {
			nonExistentCustomerID := ids[0]
			promoterID := ids[1]

			store := newMockMemberStore()

			// Setup: Create valid promoter
			store.addMember(&mockMember{
				ID:         promoterID,
				Nickname:   "ValidPromoter",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Note: nonExistentCustomerID is NOT added to the store

			// Action: Attempt rebind for non-existent customer
			errMsg := store.rebindCustomer(nonExistentCustomerID, promoterID)

			// Verify: Should fail with customer not found error
			return errMsg == "客户不存在"
		},
		genDistinctMemberIDs(), // nonExistentCustomerID, promoterID (guaranteed distinct)
	))

	// Property 5: Self-binding (circular) is rejected
	properties.Property("self-binding is rejected", prop.ForAll(
		func(memberID string) bool {
			store := newMockMemberStore()

			// Setup: Create member who is both customer and promoter
			store.addMember(&mockMember{
				ID:         memberID,
				Nickname:   "TestMember",
				Phone:      "13800138000",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Attempt to bind customer to themselves
			errMsg := store.rebindCustomer(memberID, memberID)

			// Verify: Should fail with circular binding error
			return errMsg == "不能形成循环推广关系"
		},
		genMemberID(),
	))

	properties.TestingRun(t)
}

// TestRebindPreservesOtherFields_Property tests that rebind only changes spread_uid
// and preserves all other customer fields.
func TestRebindPreservesOtherFields_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	properties.Property("rebind only changes spread_uid, preserves other fields", prop.ForAll(
		func(ids []string, nickname string) bool {
			customerID := ids[0]
			newPromoterID := ids[1]
			phone := "13800138000"

			store := newMockMemberStore()

			// Setup: Create customer with specific field values
			store.addMember(&mockMember{
				ID:         customerID,
				Nickname:   nickname,
				Phone:      phone,
				SpreadUID:  "original_promoter",
				IsPromoter: 0,
			})

			// Setup: Create original promoter
			store.addMember(&mockMember{
				ID:         "original_promoter",
				Nickname:   "OriginalPromoter",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Setup: Create new promoter
			store.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Perform rebind
			errMsg := store.rebindCustomer(customerID, newPromoterID)
			if errMsg != "" {
				return false
			}

			// Verify: Other fields should be preserved
			customer, ok := store.getMember(customerID)
			if !ok {
				return false
			}

			// Check that only spread_uid changed
			if customer.ID != customerID {
				return false
			}
			if customer.Nickname != nickname {
				return false
			}
			if customer.Phone != phone {
				return false
			}
			if customer.IsPromoter != 0 {
				return false
			}
			// spread_uid should be the new promoter
			if customer.SpreadUID != newPromoterID {
				return false
			}

			return true
		},
		genDistinctMemberIDs(),
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}

// genNonEmptyAlphaStringForRebind generates non-empty alpha strings with specified max length
func genNonEmptyAlphaStringForRebind(maxLen int) gopter.Gen {
	return gen.IntRange(1, maxLen).FlatMap(func(n interface{}) gopter.Gen {
		length := n.(int)
		return gen.SliceOfN(length, gen.Rune()).Map(func(runes []rune) string {
			for i := range runes {
				runes[i] = 'a' + rune(i%26)
			}
			return string(runes)
		})
	}, reflect.TypeOf(""))
}

// batchRebindCustomers simulates the BatchRebindCustomers operation
// Returns affected count and error message
func (m *mockMemberStore) batchRebindCustomers(customerIDs []string, newPromoterID string) (int, string) {
	if len(customerIDs) == 0 {
		return 0, "请选择要换绑的客户"
	}

	// Check new promoter exists and is valid
	if !m.isValidPromoter(newPromoterID) {
		return 0, "新推广员不存在或不是有效推广员"
	}

	affectedCount := 0
	for _, customerID := range customerIDs {
		// Check customer exists
		customer, ok := m.members[customerID]
		if !ok {
			continue
		}

		// Check for circular binding (simplified: customer cannot be bound to themselves)
		if customerID == newPromoterID {
			continue
		}

		// Perform the rebind
		customer.SpreadUID = newPromoterID
		affectedCount++
	}

	return affectedCount, ""
}

// genCustomerIDList generates a list of distinct customer IDs
func genCustomerIDList(minSize, maxSize int) gopter.Gen {
	return gen.IntRange(minSize, maxSize).FlatMap(func(n interface{}) gopter.Gen {
		size := n.(int)
		return gen.SliceOfN(size, gen.IntRange(1, 1000)).Map(func(nums []int) []string {
			ids := make([]string, len(nums))
			seen := make(map[string]bool)
			for i, num := range nums {
				// Generate unique IDs by combining index and random number
				id := fmt.Sprintf("customer_%d_%d", i, num)
				for seen[id] {
					num++
					id = fmt.Sprintf("customer_%d_%d", i, num)
				}
				seen[id] = true
				ids[i] = id
			}
			return ids
		})
	}, reflect.TypeOf([]string{}))
}

// **Feature: distribution-enhancement, Property 2: 批量换绑影响所有选中客户**
// **Validates: Requirements 1.2**
//
// Property: For any set of customers and valid new promoter, after batch rebind,
// all customers in the set should have spread_uid equal to the new promoter's ID.
func TestBatchCustomerRebind_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: After batch rebind, all customers' spread_uid equals new promoter ID
	properties.Property("all customers spread_uid equals new promoter ID after batch rebind", prop.ForAll(
		func(customerIDs []string, promoterSuffix int) bool {
			newPromoterID := fmt.Sprintf("promoter_%d", promoterSuffix)

			store := newMockMemberStore()

			// Setup: Create all customers with various original bindings
			for i, customerID := range customerIDs {
				originalPromoter := ""
				if i%2 == 0 {
					originalPromoter = fmt.Sprintf("original_promoter_%d", i)
					// Create original promoter
					store.addMember(&mockMember{
						ID:         originalPromoter,
						Nickname:   "OriginalPromoter",
						Phone:      "13800138001",
						SpreadUID:  "",
						IsPromoter: 1,
					})
				}
				store.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  originalPromoter,
					IsPromoter: 0,
				})
			}

			// Setup: Create new promoter (must be valid promoter)
			store.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800139999",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Perform batch rebind
			affectedCount, errMsg := store.batchRebindCustomers(customerIDs, newPromoterID)
			if errMsg != "" {
				// Batch rebind failed - this is unexpected for valid inputs
				return false
			}

			// Verify: Affected count should equal number of customers
			if affectedCount != len(customerIDs) {
				return false
			}

			// Verify: All customers' spread_uid should equal new promoter ID
			for _, customerID := range customerIDs {
				customer, ok := store.getMember(customerID)
				if !ok {
					return false
				}
				if customer.SpreadUID != newPromoterID {
					return false
				}
			}

			return true
		},
		genCustomerIDList(1, 10), // Generate 1-10 customer IDs
		gen.IntRange(1, 1000),    // promoter suffix
	))

	// Property 2: Batch rebind to invalid promoter fails and preserves all original bindings
	properties.Property("batch rebind to invalid promoter fails and preserves all original bindings", prop.ForAll(
		func(customerIDs []string, invalidPromoterSuffix int) bool {
			invalidPromoterID := fmt.Sprintf("invalid_promoter_%d", invalidPromoterSuffix)

			store := newMockMemberStore()

			// Setup: Create all customers with original bindings and track them
			originalBindings := make(map[string]string)
			for i, customerID := range customerIDs {
				originalPromoter := fmt.Sprintf("original_promoter_%d", i)
				originalBindings[customerID] = originalPromoter

				// Create original promoter
				store.addMember(&mockMember{
					ID:         originalPromoter,
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})

				store.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  originalPromoter,
					IsPromoter: 0,
				})
			}

			// Setup: Create invalid promoter (is_promoter = 0)
			store.addMember(&mockMember{
				ID:         invalidPromoterID,
				Nickname:   "InvalidPromoter",
				Phone:      "13800139999",
				SpreadUID:  "",
				IsPromoter: 0, // Not a valid promoter
			})

			// Action: Attempt batch rebind to invalid promoter
			_, errMsg := store.batchRebindCustomers(customerIDs, invalidPromoterID)

			// Verify: Should fail
			if errMsg == "" {
				return false
			}

			// Verify: All original bindings should be preserved
			for _, customerID := range customerIDs {
				customer, ok := store.getMember(customerID)
				if !ok {
					return false
				}
				if customer.SpreadUID != originalBindings[customerID] {
					return false
				}
			}

			return true
		},
		genCustomerIDList(1, 10), // Generate 1-10 customer IDs
		gen.IntRange(1, 1000),    // invalid promoter suffix
	))

	// Property 3: Batch rebind with empty customer list fails
	properties.Property("batch rebind with empty customer list fails", prop.ForAll(
		func(promoterSuffix int) bool {
			newPromoterID := fmt.Sprintf("promoter_%d", promoterSuffix)

			store := newMockMemberStore()

			// Setup: Create valid promoter
			store.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800139999",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Attempt batch rebind with empty list
			_, errMsg := store.batchRebindCustomers([]string{}, newPromoterID)

			// Verify: Should fail with appropriate error
			return errMsg == "请选择要换绑的客户"
		},
		gen.IntRange(1, 1000), // promoter suffix
	))

	// Property 4: Batch rebind skips non-existent customers but processes valid ones
	properties.Property("batch rebind processes only existing customers", prop.ForAll(
		func(existingIDs []string, nonExistentCount int, promoterSuffix int) bool {
			newPromoterID := fmt.Sprintf("promoter_%d", promoterSuffix)

			store := newMockMemberStore()

			// Setup: Create only some customers (existing ones)
			for i, customerID := range existingIDs {
				store.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  "",
					IsPromoter: 0,
				})
			}

			// Setup: Create new promoter
			store.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800139999",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Create mixed list with existing and non-existent IDs
			allIDs := make([]string, len(existingIDs)+nonExistentCount)
			copy(allIDs, existingIDs)
			for i := 0; i < nonExistentCount; i++ {
				allIDs[len(existingIDs)+i] = fmt.Sprintf("nonexistent_%d", i)
			}

			// Action: Perform batch rebind
			affectedCount, errMsg := store.batchRebindCustomers(allIDs, newPromoterID)
			if errMsg != "" {
				return false
			}

			// Verify: Affected count should equal number of existing customers
			if affectedCount != len(existingIDs) {
				return false
			}

			// Verify: All existing customers' spread_uid should equal new promoter ID
			for _, customerID := range existingIDs {
				customer, ok := store.getMember(customerID)
				if !ok {
					return false
				}
				if customer.SpreadUID != newPromoterID {
					return false
				}
			}

			return true
		},
		genCustomerIDList(1, 5),  // Generate 1-5 existing customer IDs
		gen.IntRange(1, 5),       // Number of non-existent customers
		gen.IntRange(1, 1000),    // promoter suffix
	))

	// Property 5: Batch rebind preserves other customer fields
	properties.Property("batch rebind only changes spread_uid, preserves other fields", prop.ForAll(
		func(customerIDs []string, promoterSuffix int) bool {
			newPromoterID := fmt.Sprintf("promoter_%d", promoterSuffix)

			store := newMockMemberStore()

			// Setup: Create all customers with specific field values and track them
			originalData := make(map[string]*mockMember)
			for i, customerID := range customerIDs {
				member := &mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  fmt.Sprintf("original_%d", i),
					IsPromoter: 0,
				}
				store.addMember(member)
				// Store a copy of original data
				originalData[customerID] = &mockMember{
					ID:         member.ID,
					Nickname:   member.Nickname,
					Phone:      member.Phone,
					SpreadUID:  member.SpreadUID,
					IsPromoter: member.IsPromoter,
				}

				// Create original promoter
				store.addMember(&mockMember{
					ID:         fmt.Sprintf("original_%d", i),
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Setup: Create new promoter
			store.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800139999",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Perform batch rebind
			_, errMsg := store.batchRebindCustomers(customerIDs, newPromoterID)
			if errMsg != "" {
				return false
			}

			// Verify: Other fields should be preserved for all customers
			for _, customerID := range customerIDs {
				customer, ok := store.getMember(customerID)
				if !ok {
					return false
				}
				original := originalData[customerID]

				// Check that only spread_uid changed
				if customer.ID != original.ID {
					return false
				}
				if customer.Nickname != original.Nickname {
					return false
				}
				if customer.Phone != original.Phone {
					return false
				}
				if customer.IsPromoter != original.IsPromoter {
					return false
				}
				// spread_uid should be the new promoter
				if customer.SpreadUID != newPromoterID {
					return false
				}
			}

			return true
		},
		genCustomerIDList(1, 10), // Generate 1-10 customer IDs
		gen.IntRange(1, 1000),    // promoter suffix
	))

	properties.TestingRun(t)
}


// clearCustomerBinding simulates the ClearCustomerBinding operation
// Returns error message if operation fails, empty string if successful
func (m *mockMemberStore) clearCustomerBinding(customerID string) string {
	// Check customer exists
	customer, ok := m.members[customerID]
	if !ok {
		return "客户不存在"
	}

	// Clear the binding
	customer.SpreadUID = ""
	return ""
}

// batchClearCustomerBindings simulates the BatchClearCustomerBindings operation
// Returns affected count and error message
func (m *mockMemberStore) batchClearCustomerBindings(customerIDs []string) (int, string) {
	if len(customerIDs) == 0 {
		return 0, "请选择要清除绑定的客户"
	}

	affectedCount := 0
	for _, customerID := range customerIDs {
		// Check customer exists
		customer, ok := m.members[customerID]
		if !ok {
			continue
		}

		// Clear the binding
		customer.SpreadUID = ""
		affectedCount++
	}

	return affectedCount, ""
}

// **Feature: distribution-enhancement, Property 3: 清除绑定后推广关系为空**
// **Validates: Requirements 1.3, 1.4**
//
// Property: For any customer with existing spread_uid, after clear binding operation,
// the customer's spread_uid should be empty.
func TestClearCustomerBinding_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: After clear binding, customer's spread_uid is empty
	properties.Property("customer spread_uid is empty after clear binding", prop.ForAll(
		func(customerID string, originalPromoterID string) bool {
			store := newMockMemberStore()

			// Setup: Create customer with original promoter binding
			store.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  originalPromoterID,
				IsPromoter: 0,
			})

			// Setup: Create original promoter (if not empty)
			if originalPromoterID != "" {
				store.addMember(&mockMember{
					ID:         originalPromoterID,
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Action: Clear binding
			errMsg := store.clearCustomerBinding(customerID)
			if errMsg != "" {
				// Clear binding failed - this is unexpected for valid inputs
				return false
			}

			// Verify: Customer's spread_uid should be empty
			customer, ok := store.getMember(customerID)
			if !ok {
				return false
			}

			return customer.SpreadUID == ""
		},
		genMemberID(),
		gen.OneConstOf("", "promoter_1", "promoter_2", "promoter_3", "promoter_abc"),
	))

	// Property 2: Clear binding for non-existent customer fails
	properties.Property("clear binding for non-existent customer fails", prop.ForAll(
		func(nonExistentCustomerID string) bool {
			store := newMockMemberStore()

			// Note: nonExistentCustomerID is NOT added to the store

			// Action: Attempt clear binding for non-existent customer
			errMsg := store.clearCustomerBinding(nonExistentCustomerID)

			// Verify: Should fail with customer not found error
			return errMsg == "客户不存在"
		},
		genMemberID(),
	))

	// Property 3: Clear binding preserves other customer fields
	properties.Property("clear binding only changes spread_uid, preserves other fields", prop.ForAll(
		func(customerID string, nickname string, originalPromoterID string) bool {
			phone := "13800138000"

			store := newMockMemberStore()

			// Setup: Create customer with specific field values
			store.addMember(&mockMember{
				ID:         customerID,
				Nickname:   nickname,
				Phone:      phone,
				SpreadUID:  originalPromoterID,
				IsPromoter: 0,
			})

			// Setup: Create original promoter (if not empty)
			if originalPromoterID != "" {
				store.addMember(&mockMember{
					ID:         originalPromoterID,
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Action: Clear binding
			errMsg := store.clearCustomerBinding(customerID)
			if errMsg != "" {
				return false
			}

			// Verify: Other fields should be preserved
			customer, ok := store.getMember(customerID)
			if !ok {
				return false
			}

			// Check that only spread_uid changed
			if customer.ID != customerID {
				return false
			}
			if customer.Nickname != nickname {
				return false
			}
			if customer.Phone != phone {
				return false
			}
			if customer.IsPromoter != 0 {
				return false
			}
			// spread_uid should be empty
			if customer.SpreadUID != "" {
				return false
			}

			return true
		},
		genMemberID(),
		gen.AlphaString(),
		gen.OneConstOf("promoter_1", "promoter_2", "promoter_3"),
	))

	// Property 4: Clear binding is idempotent (clearing already empty binding succeeds)
	properties.Property("clear binding is idempotent", prop.ForAll(
		func(customerID string) bool {
			store := newMockMemberStore()

			// Setup: Create customer with no binding
			store.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  "", // Already empty
				IsPromoter: 0,
			})

			// Action: Clear binding (should succeed even though already empty)
			errMsg := store.clearCustomerBinding(customerID)
			if errMsg != "" {
				return false
			}

			// Verify: Customer's spread_uid should still be empty
			customer, ok := store.getMember(customerID)
			if !ok {
				return false
			}

			return customer.SpreadUID == ""
		},
		genMemberID(),
	))

	properties.TestingRun(t)
}

// **Feature: distribution-enhancement, Property 3: 清除绑定后推广关系为空 (批量)**
// **Validates: Requirements 1.4**
//
// Property: For any set of customers with existing spread_uid, after batch clear binding,
// all customers' spread_uid should be empty.
func TestBatchClearCustomerBindings_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: After batch clear binding, all customers' spread_uid is empty
	properties.Property("all customers spread_uid is empty after batch clear binding", prop.ForAll(
		func(customerIDs []string) bool {
			store := newMockMemberStore()

			// Setup: Create all customers with various original bindings
			for i, customerID := range customerIDs {
				originalPromoter := fmt.Sprintf("original_promoter_%d", i)
				// Create original promoter
				store.addMember(&mockMember{
					ID:         originalPromoter,
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})

				store.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  originalPromoter,
					IsPromoter: 0,
				})
			}

			// Action: Perform batch clear binding
			affectedCount, errMsg := store.batchClearCustomerBindings(customerIDs)
			if errMsg != "" {
				// Batch clear failed - this is unexpected for valid inputs
				return false
			}

			// Verify: Affected count should equal number of customers
			if affectedCount != len(customerIDs) {
				return false
			}

			// Verify: All customers' spread_uid should be empty
			for _, customerID := range customerIDs {
				customer, ok := store.getMember(customerID)
				if !ok {
					return false
				}
				if customer.SpreadUID != "" {
					return false
				}
			}

			return true
		},
		genCustomerIDList(1, 10), // Generate 1-10 customer IDs
	))

	// Property 2: Batch clear binding with empty customer list fails
	properties.Property("batch clear binding with empty customer list fails", prop.ForAll(
		func(dummy int) bool {
			store := newMockMemberStore()

			// Action: Attempt batch clear binding with empty list
			_, errMsg := store.batchClearCustomerBindings([]string{})

			// Verify: Should fail with appropriate error
			return errMsg == "请选择要清除绑定的客户"
		},
		gen.IntRange(1, 100), // dummy value to satisfy property requirement
	))

	// Property 3: Batch clear binding skips non-existent customers but processes valid ones
	properties.Property("batch clear binding processes only existing customers", prop.ForAll(
		func(existingIDs []string, nonExistentCount int) bool {
			store := newMockMemberStore()

			// Setup: Create only some customers (existing ones)
			for i, customerID := range existingIDs {
				store.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  fmt.Sprintf("promoter_%d", i),
					IsPromoter: 0,
				})

				// Create promoter
				store.addMember(&mockMember{
					ID:         fmt.Sprintf("promoter_%d", i),
					Nickname:   "Promoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Create mixed list with existing and non-existent IDs
			allIDs := make([]string, len(existingIDs)+nonExistentCount)
			copy(allIDs, existingIDs)
			for i := 0; i < nonExistentCount; i++ {
				allIDs[len(existingIDs)+i] = fmt.Sprintf("nonexistent_%d", i)
			}

			// Action: Perform batch clear binding
			affectedCount, errMsg := store.batchClearCustomerBindings(allIDs)
			if errMsg != "" {
				return false
			}

			// Verify: Affected count should equal number of existing customers
			if affectedCount != len(existingIDs) {
				return false
			}

			// Verify: All existing customers' spread_uid should be empty
			for _, customerID := range existingIDs {
				customer, ok := store.getMember(customerID)
				if !ok {
					return false
				}
				if customer.SpreadUID != "" {
					return false
				}
			}

			return true
		},
		genCustomerIDList(1, 5), // Generate 1-5 existing customer IDs
		gen.IntRange(1, 5),      // Number of non-existent customers
	))

	// Property 4: Batch clear binding preserves other customer fields
	properties.Property("batch clear binding only changes spread_uid, preserves other fields", prop.ForAll(
		func(customerIDs []string) bool {
			store := newMockMemberStore()

			// Setup: Create all customers with specific field values and track them
			originalData := make(map[string]*mockMember)
			for i, customerID := range customerIDs {
				member := &mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  fmt.Sprintf("original_%d", i),
					IsPromoter: 0,
				}
				store.addMember(member)
				// Store a copy of original data
				originalData[customerID] = &mockMember{
					ID:         member.ID,
					Nickname:   member.Nickname,
					Phone:      member.Phone,
					SpreadUID:  member.SpreadUID,
					IsPromoter: member.IsPromoter,
				}

				// Create original promoter
				store.addMember(&mockMember{
					ID:         fmt.Sprintf("original_%d", i),
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Action: Perform batch clear binding
			_, errMsg := store.batchClearCustomerBindings(customerIDs)
			if errMsg != "" {
				return false
			}

			// Verify: Other fields should be preserved for all customers
			for _, customerID := range customerIDs {
				customer, ok := store.getMember(customerID)
				if !ok {
					return false
				}
				original := originalData[customerID]

				// Check that only spread_uid changed
				if customer.ID != original.ID {
					return false
				}
				if customer.Nickname != original.Nickname {
					return false
				}
				if customer.Phone != original.Phone {
					return false
				}
				if customer.IsPromoter != original.IsPromoter {
					return false
				}
				// spread_uid should be empty
				if customer.SpreadUID != "" {
					return false
				}
			}

			return true
		},
		genCustomerIDList(1, 10), // Generate 1-10 customer IDs
	))

	// Property 5: Batch clear binding is idempotent (clearing already empty bindings succeeds)
	properties.Property("batch clear binding is idempotent", prop.ForAll(
		func(customerIDs []string) bool {
			store := newMockMemberStore()

			// Setup: Create all customers with no binding
			for i, customerID := range customerIDs {
				store.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  "", // Already empty
					IsPromoter: 0,
				})
			}

			// Action: Clear binding (should succeed even though already empty)
			affectedCount, errMsg := store.batchClearCustomerBindings(customerIDs)
			if errMsg != "" {
				return false
			}

			// Verify: Affected count should equal number of customers
			if affectedCount != len(customerIDs) {
				return false
			}

			// Verify: All customers' spread_uid should still be empty
			for _, customerID := range customerIDs {
				customer, ok := store.getMember(customerID)
				if !ok {
					return false
				}
				if customer.SpreadUID != "" {
					return false
				}
			}

			return true
		},
		genCustomerIDList(1, 10), // Generate 1-10 customer IDs
	))

	properties.TestingRun(t)
}


// mockMemberStoreWithChain extends mockMemberStore to support relationship chains
type mockMemberStoreWithChain struct {
	members map[string]*mockMemberWithParent
}

type mockMemberWithParent struct {
	ID               string
	Nickname         string
	Phone            string
	SpreadUID        string // The promoter ID this customer is bound to
	ParentPromoterID string // The parent promoter ID (for promoter hierarchy)
	IsPromoter       int    // 1 = is a promoter, 0 = not a promoter
}

func newMockMemberStoreWithChain() *mockMemberStoreWithChain {
	return &mockMemberStoreWithChain{
		members: make(map[string]*mockMemberWithParent),
	}
}

func (m *mockMemberStoreWithChain) addMember(member *mockMemberWithParent) {
	m.members[member.ID] = member
}

func (m *mockMemberStoreWithChain) getMember(id string) (*mockMemberWithParent, bool) {
	member, ok := m.members[id]
	if !ok {
		return nil, false
	}
	// Return a copy to avoid mutation
	return &mockMemberWithParent{
		ID:               member.ID,
		Nickname:         member.Nickname,
		Phone:            member.Phone,
		SpreadUID:        member.SpreadUID,
		ParentPromoterID: member.ParentPromoterID,
		IsPromoter:       member.IsPromoter,
	}, true
}

func (m *mockMemberStoreWithChain) isValidPromoter(id string) bool {
	member, ok := m.members[id]
	return ok && member.IsPromoter == 1
}

// checkCircularBinding checks if binding customerID to newPromoterID would create a cycle
// This simulates the CheckCircularBinding method in SpreadRebindService
// It traverses the spread_uid chain starting from newPromoterID and checks if customerID is encountered
func (m *mockMemberStoreWithChain) checkCircularBinding(customerID, newPromoterID string) bool {
	current := newPromoterID
	visited := make(map[string]bool)
	visited[customerID] = true

	for i := 0; i < 10; i++ {
		if current == "" {
			return false
		}
		if visited[current] {
			return true
		}
		visited[current] = true

		member, ok := m.members[current]
		if !ok {
			return false
		}
		current = member.SpreadUID
	}
	return false
}

// checkPromoterCircularBinding checks if setting promoterID's parent to newParentID would create a cycle
// This simulates the checkPromoterCircularBinding method in SpreadRebindService
// It traverses the parent_promoter_id chain starting from newParentID and checks if promoterID is encountered
func (m *mockMemberStoreWithChain) checkPromoterCircularBinding(promoterID, newParentID string) bool {
	current := newParentID
	visited := make(map[string]bool)
	visited[promoterID] = true

	for i := 0; i < 10; i++ {
		if current == "" {
			return false
		}
		if visited[current] {
			return true
		}
		visited[current] = true

		member, ok := m.members[current]
		if !ok {
			return false
		}
		current = member.ParentPromoterID
	}
	return false
}

// rebindCustomerWithCircularCheck simulates RebindCustomer with circular binding check
func (m *mockMemberStoreWithChain) rebindCustomerWithCircularCheck(customerID, newPromoterID string) string {
	// Check customer exists
	customer, ok := m.members[customerID]
	if !ok {
		return "客户不存在"
	}

	// Check new promoter exists and is valid
	if !m.isValidPromoter(newPromoterID) {
		return "新推广员不存在或不是有效推广员"
	}

	// Check for circular binding
	if m.checkCircularBinding(customerID, newPromoterID) {
		return "不能形成循环推广关系"
	}

	// Perform the rebind
	customer.SpreadUID = newPromoterID
	return ""
}

// rebindPromoterParentWithCircularCheck simulates RebindPromoterParent with circular binding check
func (m *mockMemberStoreWithChain) rebindPromoterParentWithCircularCheck(promoterID, newParentID string) string {
	// Check promoter exists
	promoter, ok := m.members[promoterID]
	if !ok {
		return "推广员不存在"
	}

	if promoter.IsPromoter != 1 {
		return "该用户不是推广员"
	}

	// Check new parent exists and is valid promoter
	if !m.isValidPromoter(newParentID) {
		return "新上级不存在或不是有效推广员"
	}

	// Check for circular binding
	if m.checkPromoterCircularBinding(promoterID, newParentID) {
		return "不能形成循环上下级关系"
	}

	// Perform the rebind
	promoter.ParentPromoterID = newParentID
	return ""
}

// **Feature: distribution-enhancement, Property 4: 循环绑定检测**
// **Validates: Requirements 1.5, 2.3**
//
// Property: For any chain of promoter relationships A→B→C, attempting to bind C→A should be rejected.
// This tests both customer spread_uid chains and promoter parent_promoter_id chains.
func TestCircularBindingDetection_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Direct self-binding is detected as circular (A→A)
	properties.Property("direct self-binding is detected as circular", prop.ForAll(
		func(memberID string) bool {
			store := newMockMemberStoreWithChain()

			// Setup: Create a member who is both customer and promoter
			store.addMember(&mockMemberWithParent{
				ID:         memberID,
				Nickname:   "TestMember",
				Phone:      "13800138000",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Verify: Self-binding should be detected as circular
			return store.checkCircularBinding(memberID, memberID) == true
		},
		genMemberID(),
	))

	// Property 2: Two-node cycle is detected (A→B, then B→A)
	properties.Property("two-node cycle is detected", prop.ForAll(
		func(ids []string) bool {
			memberA := ids[0]
			memberB := ids[1]

			store := newMockMemberStoreWithChain()

			// Setup: Create A bound to B (A→B)
			store.addMember(&mockMemberWithParent{
				ID:         memberA,
				Nickname:   "MemberA",
				Phone:      "13800138000",
				SpreadUID:  memberB, // A is bound to B
				IsPromoter: 1,
			})

			store.addMember(&mockMemberWithParent{
				ID:         memberB,
				Nickname:   "MemberB",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Verify: Binding B→A should be detected as circular
			// Because if B binds to A, and A is already bound to B, we have B→A→B cycle
			return store.checkCircularBinding(memberB, memberA) == true
		},
		genDistinctMemberIDs(),
	))

	// Property 3: Three-node cycle is detected (A→B→C, then C→A)
	properties.Property("three-node cycle is detected", prop.ForAll(
		func(suffix int) bool {
			memberA := fmt.Sprintf("memberA_%d", suffix)
			memberB := fmt.Sprintf("memberB_%d", suffix)
			memberC := fmt.Sprintf("memberC_%d", suffix)

			store := newMockMemberStoreWithChain()

			// Setup: Create chain A→B→C
			store.addMember(&mockMemberWithParent{
				ID:         memberA,
				Nickname:   "MemberA",
				Phone:      "13800138000",
				SpreadUID:  memberB, // A is bound to B
				IsPromoter: 1,
			})

			store.addMember(&mockMemberWithParent{
				ID:         memberB,
				Nickname:   "MemberB",
				Phone:      "13800138001",
				SpreadUID:  memberC, // B is bound to C
				IsPromoter: 1,
			})

			store.addMember(&mockMemberWithParent{
				ID:         memberC,
				Nickname:   "MemberC",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Verify: Binding C→A should be detected as circular
			// Because if C binds to A, we have C→A→B→C cycle
			return store.checkCircularBinding(memberC, memberA) == true
		},
		gen.IntRange(1, 1000),
	))

	// Property 4: Non-circular binding is allowed (A→B, C→A where C is not in the chain)
	properties.Property("non-circular binding is allowed", prop.ForAll(
		func(suffix int) bool {
			memberA := fmt.Sprintf("memberA_%d", suffix)
			memberB := fmt.Sprintf("memberB_%d", suffix)
			memberC := fmt.Sprintf("memberC_%d", suffix)

			store := newMockMemberStoreWithChain()

			// Setup: Create chain A→B (A is bound to B)
			store.addMember(&mockMemberWithParent{
				ID:         memberA,
				Nickname:   "MemberA",
				Phone:      "13800138000",
				SpreadUID:  memberB,
				IsPromoter: 1,
			})

			store.addMember(&mockMemberWithParent{
				ID:         memberB,
				Nickname:   "MemberB",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Setup: Create C with no binding
			store.addMember(&mockMemberWithParent{
				ID:         memberC,
				Nickname:   "MemberC",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 0, // C is a customer, not a promoter
			})

			// Verify: Binding C→A should NOT be detected as circular
			// Because C is not in the A→B chain
			return store.checkCircularBinding(memberC, memberA) == false
		},
		gen.IntRange(1, 1000),
	))

	// Property 5: Rebind operation rejects circular binding
	properties.Property("rebind operation rejects circular binding", prop.ForAll(
		func(ids []string) bool {
			memberA := ids[0]
			memberB := ids[1]

			store := newMockMemberStoreWithChain()

			// Setup: Create A bound to B (A→B)
			store.addMember(&mockMemberWithParent{
				ID:         memberA,
				Nickname:   "MemberA",
				Phone:      "13800138000",
				SpreadUID:  memberB,
				IsPromoter: 1,
			})

			store.addMember(&mockMemberWithParent{
				ID:         memberB,
				Nickname:   "MemberB",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Attempt to rebind B→A (would create cycle)
			errMsg := store.rebindCustomerWithCircularCheck(memberB, memberA)

			// Verify: Should be rejected with circular binding error
			return errMsg == "不能形成循环推广关系"
		},
		genDistinctMemberIDs(),
	))

	// Property 6: Rebind operation allows non-circular binding
	properties.Property("rebind operation allows non-circular binding", prop.ForAll(
		func(suffix int) bool {
			memberA := fmt.Sprintf("memberA_%d", suffix)
			memberB := fmt.Sprintf("memberB_%d", suffix)
			memberC := fmt.Sprintf("memberC_%d", suffix)

			store := newMockMemberStoreWithChain()

			// Setup: Create A→B chain
			store.addMember(&mockMemberWithParent{
				ID:         memberA,
				Nickname:   "MemberA",
				Phone:      "13800138000",
				SpreadUID:  memberB,
				IsPromoter: 1,
			})

			store.addMember(&mockMemberWithParent{
				ID:         memberB,
				Nickname:   "MemberB",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Setup: Create C with no binding
			store.addMember(&mockMemberWithParent{
				ID:         memberC,
				Nickname:   "MemberC",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 0,
			})

			// Action: Rebind C→A (should succeed, no cycle)
			errMsg := store.rebindCustomerWithCircularCheck(memberC, memberA)

			// Verify: Should succeed
			if errMsg != "" {
				return false
			}

			// Verify: C's spread_uid should be A
			member, ok := store.getMember(memberC)
			if !ok {
				return false
			}
			return member.SpreadUID == memberA
		},
		gen.IntRange(1, 1000),
	))

	// Property 7: Promoter parent circular binding is detected (A→B→C parent chain, then C→A)
	properties.Property("promoter parent circular binding is detected", prop.ForAll(
		func(suffix int) bool {
			memberA := fmt.Sprintf("promoterA_%d", suffix)
			memberB := fmt.Sprintf("promoterB_%d", suffix)
			memberC := fmt.Sprintf("promoterC_%d", suffix)

			store := newMockMemberStoreWithChain()

			// Setup: Create parent chain A→B→C (A's parent is B, B's parent is C)
			store.addMember(&mockMemberWithParent{
				ID:               memberA,
				Nickname:         "PromoterA",
				Phone:            "13800138000",
				ParentPromoterID: memberB, // A's parent is B
				IsPromoter:       1,
			})

			store.addMember(&mockMemberWithParent{
				ID:               memberB,
				Nickname:         "PromoterB",
				Phone:            "13800138001",
				ParentPromoterID: memberC, // B's parent is C
				IsPromoter:       1,
			})

			store.addMember(&mockMemberWithParent{
				ID:               memberC,
				Nickname:         "PromoterC",
				Phone:            "13800138002",
				ParentPromoterID: "",
				IsPromoter:       1,
			})

			// Verify: Setting C's parent to A should be detected as circular
			// Because if C's parent is A, we have C→A→B→C cycle
			return store.checkPromoterCircularBinding(memberC, memberA) == true
		},
		gen.IntRange(1, 1000),
	))

	// Property 8: Promoter parent rebind rejects circular binding
	properties.Property("promoter parent rebind rejects circular binding", prop.ForAll(
		func(ids []string) bool {
			memberA := ids[0]
			memberB := ids[1]

			store := newMockMemberStoreWithChain()

			// Setup: Create A with parent B (A→B)
			store.addMember(&mockMemberWithParent{
				ID:               memberA,
				Nickname:         "PromoterA",
				Phone:            "13800138000",
				ParentPromoterID: memberB,
				IsPromoter:       1,
			})

			store.addMember(&mockMemberWithParent{
				ID:               memberB,
				Nickname:         "PromoterB",
				Phone:            "13800138001",
				ParentPromoterID: "",
				IsPromoter:       1,
			})

			// Action: Attempt to set B's parent to A (would create cycle)
			errMsg := store.rebindPromoterParentWithCircularCheck(memberB, memberA)

			// Verify: Should be rejected with circular binding error
			return errMsg == "不能形成循环上下级关系"
		},
		genDistinctMemberIDs(),
	))

	// Property 9: Long chain cycle detection (chain of N nodes, then last→first)
	properties.Property("long chain cycle detection works", prop.ForAll(
		func(chainLength int, suffix int) bool {
			if chainLength < 2 {
				chainLength = 2
			}
			if chainLength > 8 { // Keep within the 10 iteration limit
				chainLength = 8
			}

			store := newMockMemberStoreWithChain()

			// Create a chain of members: M0→M1→M2→...→M(n-1)
			memberIDs := make([]string, chainLength)
			for i := 0; i < chainLength; i++ {
				memberIDs[i] = fmt.Sprintf("member_%d_%d", suffix, i)
			}

			for i := 0; i < chainLength; i++ {
				nextSpread := ""
				if i < chainLength-1 {
					nextSpread = memberIDs[i+1]
				}
				store.addMember(&mockMemberWithParent{
					ID:         memberIDs[i],
					Nickname:   fmt.Sprintf("Member%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  nextSpread,
					IsPromoter: 1,
				})
			}

			// Verify: Binding last member to first should be detected as circular
			// M(n-1)→M0 would create M(n-1)→M0→M1→...→M(n-1) cycle
			return store.checkCircularBinding(memberIDs[chainLength-1], memberIDs[0]) == true
		},
		gen.IntRange(2, 8),
		gen.IntRange(1, 1000),
	))

	// Property 10: Binding to member not in chain is allowed
	properties.Property("binding to member not in chain is allowed", prop.ForAll(
		func(chainLength int, suffix int) bool {
			if chainLength < 2 {
				chainLength = 2
			}
			if chainLength > 5 {
				chainLength = 5
			}

			store := newMockMemberStoreWithChain()

			// Create a chain of members: M0→M1→M2→...→M(n-1)
			memberIDs := make([]string, chainLength)
			for i := 0; i < chainLength; i++ {
				memberIDs[i] = fmt.Sprintf("member_%d_%d", suffix, i)
			}

			for i := 0; i < chainLength; i++ {
				nextSpread := ""
				if i < chainLength-1 {
					nextSpread = memberIDs[i+1]
				}
				store.addMember(&mockMemberWithParent{
					ID:         memberIDs[i],
					Nickname:   fmt.Sprintf("Member%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  nextSpread,
					IsPromoter: 1,
				})
			}

			// Create an outsider member not in the chain
			outsiderID := fmt.Sprintf("outsider_%d", suffix)
			store.addMember(&mockMemberWithParent{
				ID:         outsiderID,
				Nickname:   "Outsider",
				Phone:      "13800139999",
				SpreadUID:  "",
				IsPromoter: 0,
			})

			// Verify: Binding outsider to any member in the chain should NOT be circular
			// Because outsider is not in the chain
			for _, memberID := range memberIDs {
				if store.checkCircularBinding(outsiderID, memberID) {
					return false
				}
			}
			return true
		},
		gen.IntRange(2, 5),
		gen.IntRange(1, 1000),
	))

	properties.TestingRun(t)
}


// mockRebindLogStore simulates the rebind log storage for testing log completeness
type mockRebindLogStore struct {
	logs []*mockRebindLog
}

type mockRebindLog struct {
	ID            string
	TenantID      string
	OperationType string
	OperatorID    string
	OperatorName  string
	TargetIDs     []string
	OldValue      string
	NewValue      string
	AffectedCount int
	Remark        string
	CreatedAt     string
}

func newMockRebindLogStore() *mockRebindLogStore {
	return &mockRebindLogStore{
		logs: make([]*mockRebindLog, 0),
	}
}

func (s *mockRebindLogStore) addLog(log *mockRebindLog) {
	s.logs = append(s.logs, log)
}

func (s *mockRebindLogStore) getLogs() []*mockRebindLog {
	return s.logs
}

func (s *mockRebindLogStore) getLastLog() *mockRebindLog {
	if len(s.logs) == 0 {
		return nil
	}
	return s.logs[len(s.logs)-1]
}

// mockRebindServiceWithLogging simulates the SpreadRebindService with logging capability
type mockRebindServiceWithLogging struct {
	members  map[string]*mockMember
	logStore *mockRebindLogStore
}

func newMockRebindServiceWithLogging() *mockRebindServiceWithLogging {
	return &mockRebindServiceWithLogging{
		members:  make(map[string]*mockMember),
		logStore: newMockRebindLogStore(),
	}
}

func (s *mockRebindServiceWithLogging) addMember(member *mockMember) {
	s.members[member.ID] = member
}

func (s *mockRebindServiceWithLogging) getMember(id string) (*mockMember, bool) {
	member, ok := s.members[id]
	if !ok {
		return nil, false
	}
	return &mockMember{
		ID:         member.ID,
		Nickname:   member.Nickname,
		Phone:      member.Phone,
		SpreadUID:  member.SpreadUID,
		IsPromoter: member.IsPromoter,
	}, true
}

func (s *mockRebindServiceWithLogging) isValidPromoter(id string) bool {
	member, ok := s.members[id]
	return ok && member.IsPromoter == 1
}

// logRebind simulates the logRebind method in SpreadRebindService
func (s *mockRebindServiceWithLogging) logRebind(tenantID string, opType string, operatorID, operatorName string, targetIDs []string, oldValue, newValue string, affectedCount int, remark string) {
	log := &mockRebindLog{
		ID:            fmt.Sprintf("log_%d", len(s.logStore.logs)+1),
		TenantID:      tenantID,
		OperationType: opType,
		OperatorID:    operatorID,
		OperatorName:  operatorName,
		TargetIDs:     targetIDs,
		OldValue:      oldValue,
		NewValue:      newValue,
		AffectedCount: affectedCount,
		Remark:        remark,
		CreatedAt:     "2024-01-01T00:00:00Z", // Simulated timestamp
	}
	s.logStore.addLog(log)
}

// rebindCustomerWithLogging simulates RebindCustomer with logging
func (s *mockRebindServiceWithLogging) rebindCustomerWithLogging(tenantID, customerID, newPromoterID, operatorID, operatorName, remark string) string {
	// Check customer exists
	customer, ok := s.members[customerID]
	if !ok {
		return "客户不存在"
	}

	// Check new promoter exists and is valid
	if !s.isValidPromoter(newPromoterID) {
		return "新推广员不存在或不是有效推广员"
	}

	// Check for circular binding (simplified)
	if customerID == newPromoterID {
		return "不能形成循环推广关系"
	}

	// Get old value before update
	oldSpreadUID := customer.SpreadUID

	// Perform the rebind
	customer.SpreadUID = newPromoterID

	// Log the rebind operation
	s.logRebind(tenantID, "rebind_customer", operatorID, operatorName, []string{customerID}, oldSpreadUID, newPromoterID, 1, remark)

	return ""
}

// batchRebindCustomersWithLogging simulates BatchRebindCustomers with logging
func (s *mockRebindServiceWithLogging) batchRebindCustomersWithLogging(tenantID string, customerIDs []string, newPromoterID, operatorID, operatorName, remark string) (int, string) {
	if len(customerIDs) == 0 {
		return 0, "请选择要换绑的客户"
	}

	// Check new promoter exists and is valid
	if !s.isValidPromoter(newPromoterID) {
		return 0, "新推广员不存在或不是有效推广员"
	}

	// Get old value from first customer
	var oldSpreadUID string
	if customer, ok := s.members[customerIDs[0]]; ok {
		oldSpreadUID = customer.SpreadUID
	}

	affectedCount := 0
	for _, customerID := range customerIDs {
		customer, ok := s.members[customerID]
		if !ok {
			continue
		}
		if customerID == newPromoterID {
			continue
		}
		customer.SpreadUID = newPromoterID
		affectedCount++
	}

	// Log the batch rebind operation
	s.logRebind(tenantID, "rebind_customer", operatorID, operatorName, customerIDs, oldSpreadUID, newPromoterID, affectedCount, remark)

	return affectedCount, ""
}

// clearCustomerBindingWithLogging simulates ClearCustomerBinding with logging
func (s *mockRebindServiceWithLogging) clearCustomerBindingWithLogging(tenantID, customerID, operatorID, operatorName, remark string) string {
	// Check customer exists
	customer, ok := s.members[customerID]
	if !ok {
		return "客户不存在"
	}

	// Get old value before update
	oldSpreadUID := customer.SpreadUID

	// Clear the binding
	customer.SpreadUID = ""

	// Log the clear operation
	s.logRebind(tenantID, "clear_customer", operatorID, operatorName, []string{customerID}, oldSpreadUID, "", 1, remark)

	return ""
}

// batchClearCustomerBindingsWithLogging simulates BatchClearCustomerBindings with logging
func (s *mockRebindServiceWithLogging) batchClearCustomerBindingsWithLogging(tenantID string, customerIDs []string, operatorID, operatorName, remark string) (int, string) {
	if len(customerIDs) == 0 {
		return 0, "请选择要清除绑定的客户"
	}

	// Get old value from first customer
	var oldSpreadUID string
	if customer, ok := s.members[customerIDs[0]]; ok {
		oldSpreadUID = customer.SpreadUID
	}

	affectedCount := 0
	for _, customerID := range customerIDs {
		customer, ok := s.members[customerID]
		if !ok {
			continue
		}
		customer.SpreadUID = ""
		affectedCount++
	}

	// Log the batch clear operation
	s.logRebind(tenantID, "clear_customer", operatorID, operatorName, customerIDs, oldSpreadUID, "", affectedCount, remark)

	return affectedCount, ""
}

// **Feature: distribution-enhancement, Property 5: 换绑操作产生完整日志**
// **Validates: Requirements 1.6, 6.1, 6.4**
//
// Property: For any rebind operation, a log entry should exist containing
// operator_id, operation_type, old_value, new_value, and target_ids.
func TestRebindLogCompleteness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Single customer rebind produces complete log
	properties.Property("single customer rebind produces complete log", prop.ForAll(
		func(ids []string, operatorSuffix int, remarkSuffix int) bool {
			customerID := ids[0]
			newPromoterID := ids[1]
			tenantID := "tenant_test"
			operatorID := fmt.Sprintf("operator_%d", operatorSuffix)
			operatorName := fmt.Sprintf("Operator%d", operatorSuffix)
			remark := fmt.Sprintf("Test rebind remark %d", remarkSuffix)
			originalPromoterID := "original_promoter"

			service := newMockRebindServiceWithLogging()

			// Setup: Create customer with original binding
			service.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  originalPromoterID,
				IsPromoter: 0,
			})

			// Setup: Create original promoter
			service.addMember(&mockMember{
				ID:         originalPromoterID,
				Nickname:   "OriginalPromoter",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Setup: Create new promoter
			service.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Perform rebind
			errMsg := service.rebindCustomerWithLogging(tenantID, customerID, newPromoterID, operatorID, operatorName, remark)
			if errMsg != "" {
				return false
			}

			// Verify: Log should exist and contain all required fields
			log := service.logStore.getLastLog()
			if log == nil {
				return false
			}

			// Check all required fields are present and correct
			if log.OperatorID != operatorID {
				return false
			}
			if log.OperatorName != operatorName {
				return false
			}
			if log.OperationType != "rebind_customer" {
				return false
			}
			if log.OldValue != originalPromoterID {
				return false
			}
			if log.NewValue != newPromoterID {
				return false
			}
			if len(log.TargetIDs) != 1 || log.TargetIDs[0] != customerID {
				return false
			}
			if log.AffectedCount != 1 {
				return false
			}
			if log.Remark != remark {
				return false
			}
			if log.TenantID != tenantID {
				return false
			}

			return true
		},
		genDistinctMemberIDs(),
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	// Property 2: Batch customer rebind produces complete log with all target IDs
	properties.Property("batch customer rebind produces complete log with all target IDs", prop.ForAll(
		func(customerIDs []string, promoterSuffix int, operatorSuffix int) bool {
			newPromoterID := fmt.Sprintf("promoter_%d", promoterSuffix)
			tenantID := "tenant_test"
			operatorID := fmt.Sprintf("operator_%d", operatorSuffix)
			operatorName := fmt.Sprintf("Operator%d", operatorSuffix)
			remark := "Batch rebind test"

			service := newMockRebindServiceWithLogging()

			// Setup: Create all customers
			for i, customerID := range customerIDs {
				service.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  fmt.Sprintf("original_%d", i),
					IsPromoter: 0,
				})
				// Create original promoter
				service.addMember(&mockMember{
					ID:         fmt.Sprintf("original_%d", i),
					Nickname:   "OriginalPromoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Setup: Create new promoter
			service.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800139999",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Perform batch rebind
			affectedCount, errMsg := service.batchRebindCustomersWithLogging(tenantID, customerIDs, newPromoterID, operatorID, operatorName, remark)
			if errMsg != "" {
				return false
			}

			// Verify: Log should exist and contain all required fields
			log := service.logStore.getLastLog()
			if log == nil {
				return false
			}

			// Check all required fields
			if log.OperatorID != operatorID {
				return false
			}
			if log.OperationType != "rebind_customer" {
				return false
			}
			if log.NewValue != newPromoterID {
				return false
			}
			// Target IDs should contain all customer IDs
			if len(log.TargetIDs) != len(customerIDs) {
				return false
			}
			for i, id := range log.TargetIDs {
				if id != customerIDs[i] {
					return false
				}
			}
			if log.AffectedCount != affectedCount {
				return false
			}

			return true
		},
		genCustomerIDList(1, 10),
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	// Property 3: Clear customer binding produces complete log
	properties.Property("clear customer binding produces complete log", prop.ForAll(
		func(customerID string, operatorSuffix int) bool {
			tenantID := "tenant_test"
			operatorID := fmt.Sprintf("operator_%d", operatorSuffix)
			operatorName := fmt.Sprintf("Operator%d", operatorSuffix)
			remark := "Clear binding test"
			originalPromoterID := "original_promoter"

			service := newMockRebindServiceWithLogging()

			// Setup: Create customer with original binding
			service.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  originalPromoterID,
				IsPromoter: 0,
			})

			// Setup: Create original promoter
			service.addMember(&mockMember{
				ID:         originalPromoterID,
				Nickname:   "OriginalPromoter",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Clear binding
			errMsg := service.clearCustomerBindingWithLogging(tenantID, customerID, operatorID, operatorName, remark)
			if errMsg != "" {
				return false
			}

			// Verify: Log should exist and contain all required fields
			log := service.logStore.getLastLog()
			if log == nil {
				return false
			}

			// Check all required fields
			if log.OperatorID != operatorID {
				return false
			}
			if log.OperationType != "clear_customer" {
				return false
			}
			if log.OldValue != originalPromoterID {
				return false
			}
			if log.NewValue != "" {
				return false
			}
			if len(log.TargetIDs) != 1 || log.TargetIDs[0] != customerID {
				return false
			}
			if log.AffectedCount != 1 {
				return false
			}

			return true
		},
		genMemberID(),
		gen.IntRange(1, 1000),
	))

	// Property 4: Batch clear customer bindings produces complete log
	properties.Property("batch clear customer bindings produces complete log", prop.ForAll(
		func(customerIDs []string, operatorSuffix int) bool {
			tenantID := "tenant_test"
			operatorID := fmt.Sprintf("operator_%d", operatorSuffix)
			operatorName := fmt.Sprintf("Operator%d", operatorSuffix)
			remark := "Batch clear test"

			service := newMockRebindServiceWithLogging()

			// Setup: Create all customers with bindings
			for i, customerID := range customerIDs {
				service.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  fmt.Sprintf("promoter_%d", i),
					IsPromoter: 0,
				})
				// Create promoter
				service.addMember(&mockMember{
					ID:         fmt.Sprintf("promoter_%d", i),
					Nickname:   "Promoter",
					Phone:      "13800138001",
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Action: Batch clear bindings
			affectedCount, errMsg := service.batchClearCustomerBindingsWithLogging(tenantID, customerIDs, operatorID, operatorName, remark)
			if errMsg != "" {
				return false
			}

			// Verify: Log should exist and contain all required fields
			log := service.logStore.getLastLog()
			if log == nil {
				return false
			}

			// Check all required fields
			if log.OperatorID != operatorID {
				return false
			}
			if log.OperationType != "clear_customer" {
				return false
			}
			if log.NewValue != "" {
				return false
			}
			// Target IDs should contain all customer IDs
			if len(log.TargetIDs) != len(customerIDs) {
				return false
			}
			if log.AffectedCount != affectedCount {
				return false
			}

			return true
		},
		genCustomerIDList(1, 10),
		gen.IntRange(1, 1000),
	))

	// Property 5: Log contains correct old_value (original promoter ID)
	properties.Property("log contains correct old_value", prop.ForAll(
		func(ids []string, originalPromoterSuffix int) bool {
			customerID := ids[0]
			newPromoterID := ids[1]
			originalPromoterID := fmt.Sprintf("original_promoter_%d", originalPromoterSuffix)
			tenantID := "tenant_test"
			operatorID := "operator_1"
			operatorName := "Operator1"

			service := newMockRebindServiceWithLogging()

			// Setup: Create customer with specific original binding
			service.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  originalPromoterID,
				IsPromoter: 0,
			})

			// Setup: Create original promoter
			service.addMember(&mockMember{
				ID:         originalPromoterID,
				Nickname:   "OriginalPromoter",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Setup: Create new promoter
			service.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Perform rebind
			errMsg := service.rebindCustomerWithLogging(tenantID, customerID, newPromoterID, operatorID, operatorName, "")
			if errMsg != "" {
				return false
			}

			// Verify: Log's old_value should match the original promoter ID
			log := service.logStore.getLastLog()
			if log == nil {
				return false
			}

			return log.OldValue == originalPromoterID
		},
		genDistinctMemberIDs(),
		gen.IntRange(1, 1000),
	))

	// Property 6: Log contains correct new_value (new promoter ID)
	properties.Property("log contains correct new_value", prop.ForAll(
		func(ids []string, newPromoterSuffix int) bool {
			customerID := ids[0]
			newPromoterID := fmt.Sprintf("new_promoter_%d", newPromoterSuffix)
			tenantID := "tenant_test"
			operatorID := "operator_1"
			operatorName := "Operator1"

			service := newMockRebindServiceWithLogging()

			// Setup: Create customer
			service.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  "original_promoter",
				IsPromoter: 0,
			})

			// Setup: Create original promoter
			service.addMember(&mockMember{
				ID:         "original_promoter",
				Nickname:   "OriginalPromoter",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Setup: Create new promoter with specific ID
			service.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800138002",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Action: Perform rebind
			errMsg := service.rebindCustomerWithLogging(tenantID, customerID, newPromoterID, operatorID, operatorName, "")
			if errMsg != "" {
				return false
			}

			// Verify: Log's new_value should match the new promoter ID
			log := service.logStore.getLastLog()
			if log == nil {
				return false
			}

			return log.NewValue == newPromoterID
		},
		genDistinctMemberIDs(),
		gen.IntRange(1, 1000),
	))

	// Property 7: Failed operations do not produce logs
	properties.Property("failed operations do not produce logs", prop.ForAll(
		func(customerID string, invalidPromoterID string) bool {
			tenantID := "tenant_test"
			operatorID := "operator_1"
			operatorName := "Operator1"

			service := newMockRebindServiceWithLogging()

			// Setup: Create customer
			service.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  "",
				IsPromoter: 0,
			})

			// Setup: Create invalid promoter (is_promoter = 0)
			service.addMember(&mockMember{
				ID:         invalidPromoterID,
				Nickname:   "InvalidPromoter",
				Phone:      "13800138001",
				SpreadUID:  "",
				IsPromoter: 0, // Not a valid promoter
			})

			initialLogCount := len(service.logStore.getLogs())

			// Action: Attempt rebind to invalid promoter (should fail)
			errMsg := service.rebindCustomerWithLogging(tenantID, customerID, invalidPromoterID, operatorID, operatorName, "")

			// Verify: Operation should fail
			if errMsg == "" {
				return false
			}

			// Verify: No new log should be created
			return len(service.logStore.getLogs()) == initialLogCount
		},
		genMemberID(),
		genMemberID(),
	))

	// Property 8: Each operation produces exactly one log entry
	properties.Property("each operation produces exactly one log entry", prop.ForAll(
		func(ids []string, operationCount int) bool {
			if operationCount < 1 {
				operationCount = 1
			}
			if operationCount > 5 {
				operationCount = 5
			}

			customerID := ids[0]
			tenantID := "tenant_test"
			operatorID := "operator_1"
			operatorName := "Operator1"

			service := newMockRebindServiceWithLogging()

			// Setup: Create customer
			service.addMember(&mockMember{
				ID:         customerID,
				Nickname:   "TestCustomer",
				Phone:      "13800138000",
				SpreadUID:  "",
				IsPromoter: 0,
			})

			// Setup: Create multiple promoters
			for i := 0; i < operationCount; i++ {
				service.addMember(&mockMember{
					ID:         fmt.Sprintf("promoter_%d", i),
					Nickname:   fmt.Sprintf("Promoter%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  "",
					IsPromoter: 1,
				})
			}

			// Action: Perform multiple rebind operations
			for i := 0; i < operationCount; i++ {
				service.rebindCustomerWithLogging(tenantID, customerID, fmt.Sprintf("promoter_%d", i), operatorID, operatorName, "")
			}

			// Verify: Number of logs should equal number of operations
			return len(service.logStore.getLogs()) == operationCount
		},
		genDistinctMemberIDs(),
		gen.IntRange(1, 5),
	))

	// Property 9: Log affected_count matches actual affected customers
	properties.Property("log affected_count matches actual affected customers", prop.ForAll(
		func(existingIDs []string, nonExistentCount int, promoterSuffix int) bool {
			newPromoterID := fmt.Sprintf("promoter_%d", promoterSuffix)
			tenantID := "tenant_test"
			operatorID := "operator_1"
			operatorName := "Operator1"

			service := newMockRebindServiceWithLogging()

			// Setup: Create only existing customers
			for i, customerID := range existingIDs {
				service.addMember(&mockMember{
					ID:         customerID,
					Nickname:   fmt.Sprintf("Customer%d", i),
					Phone:      fmt.Sprintf("1380013%04d", i),
					SpreadUID:  "",
					IsPromoter: 0,
				})
			}

			// Setup: Create new promoter
			service.addMember(&mockMember{
				ID:         newPromoterID,
				Nickname:   "NewPromoter",
				Phone:      "13800139999",
				SpreadUID:  "",
				IsPromoter: 1,
			})

			// Create mixed list with existing and non-existent IDs
			allIDs := make([]string, len(existingIDs)+nonExistentCount)
			copy(allIDs, existingIDs)
			for i := 0; i < nonExistentCount; i++ {
				allIDs[len(existingIDs)+i] = fmt.Sprintf("nonexistent_%d", i)
			}

			// Action: Perform batch rebind
			affectedCount, errMsg := service.batchRebindCustomersWithLogging(tenantID, allIDs, newPromoterID, operatorID, operatorName, "")
			if errMsg != "" {
				return false
			}

			// Verify: Log's affected_count should match actual affected count
			log := service.logStore.getLastLog()
			if log == nil {
				return false
			}

			// Affected count should equal number of existing customers
			return log.AffectedCount == affectedCount && affectedCount == len(existingIDs)
		},
		genCustomerIDList(1, 5),
		gen.IntRange(1, 5),
		gen.IntRange(1, 1000),
	))

	properties.TestingRun(t)
}
