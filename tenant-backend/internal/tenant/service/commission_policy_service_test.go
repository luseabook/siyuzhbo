package service

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"github.com/shopspring/decimal"
)

// **Feature: distribution-enhancement, Property 8: 未关联政策使用默认比例**
// **Validates: Requirements 5.3**
//
// Property: For any promoter without associated policy and order,
// the calculated commission should use system default rates.

// mockPolicyStore simulates the database for testing policy fallback
type mockPolicyStore struct {
	policies  map[string]*mockCommissionPolicy
	promoters map[string]*mockPromoterWithPolicy
}

type mockCommissionPolicy struct {
	ID           string
	TenantID     string
	Name         string
	Level1Rate   decimal.Decimal
	Level2Rate   decimal.Decimal
	TeamRate     decimal.Decimal
	DirectorRate decimal.Decimal
	IsDefault    bool
	Status       int
}

type mockPromoterWithPolicy struct {
	ID         string
	TenantID   string
	Nickname   string
	PolicyID   string // Empty string means no associated policy
	IsPromoter int
}

func newMockPolicyStore() *mockPolicyStore {
	return &mockPolicyStore{
		policies:  make(map[string]*mockCommissionPolicy),
		promoters: make(map[string]*mockPromoterWithPolicy),
	}
}

func (m *mockPolicyStore) addPolicy(policy *mockCommissionPolicy) {
	m.policies[policy.ID] = policy
}

func (m *mockPolicyStore) addPromoter(promoter *mockPromoterWithPolicy) {
	m.promoters[promoter.ID] = promoter
}

func (m *mockPolicyStore) getPolicy(id string) (*mockCommissionPolicy, bool) {
	policy, ok := m.policies[id]
	if !ok {
		return nil, false
	}
	return &mockCommissionPolicy{
		ID:           policy.ID,
		TenantID:     policy.TenantID,
		Name:         policy.Name,
		Level1Rate:   policy.Level1Rate,
		Level2Rate:   policy.Level2Rate,
		TeamRate:     policy.TeamRate,
		DirectorRate: policy.DirectorRate,
		IsDefault:    policy.IsDefault,
		Status:       policy.Status,
	}, true
}

func (m *mockPolicyStore) getPromoter(id string) (*mockPromoterWithPolicy, bool) {
	promoter, ok := m.promoters[id]
	if !ok {
		return nil, false
	}
	return &mockPromoterWithPolicy{
		ID:         promoter.ID,
		TenantID:   promoter.TenantID,
		Nickname:   promoter.Nickname,
		PolicyID:   promoter.PolicyID,
		IsPromoter: promoter.IsPromoter,
	}, true
}

// getDefaultPolicy returns the default policy for the tenant
func (m *mockPolicyStore) getDefaultPolicy(tenantID string) (*mockCommissionPolicy, bool) {
	for _, policy := range m.policies {
		if policy.TenantID == tenantID && policy.IsDefault && policy.Status == 1 {
			return &mockCommissionPolicy{
				ID:           policy.ID,
				TenantID:     policy.TenantID,
				Name:         policy.Name,
				Level1Rate:   policy.Level1Rate,
				Level2Rate:   policy.Level2Rate,
				TeamRate:     policy.TeamRate,
				DirectorRate: policy.DirectorRate,
				IsDefault:    policy.IsDefault,
				Status:       policy.Status,
			}, true
		}
	}
	return nil, false
}

// getPromoterPolicy simulates the GetPromoterPolicy method
// Returns the promoter's associated policy, or the default policy if none associated
func (m *mockPolicyStore) getPromoterPolicy(tenantID, promoterID string) (*mockCommissionPolicy, error) {
	// Get promoter
	promoter, ok := m.getPromoter(promoterID)
	if !ok {
		return nil, nil // Promoter not found
	}

	// If promoter has associated policy, return it
	if promoter.PolicyID != "" {
		policy, ok := m.getPolicy(promoter.PolicyID)
		if ok && policy.Status == 1 {
			return policy, nil
		}
	}

	// Otherwise return default policy
	defaultPolicy, ok := m.getDefaultPolicy(tenantID)
	if ok {
		return defaultPolicy, nil
	}

	return nil, nil // No default policy
}

// genPolicyID generates valid policy IDs
func genPolicyID() gopter.Gen {
	return gen.IntRange(1, 10000).Map(func(n int) string {
		return "policy_" + string(rune('a'+n%26)) + string(rune('0'+n%10))
	})
}

// genPromoterID generates valid promoter IDs
func genPromoterID() gopter.Gen {
	return gen.IntRange(1, 10000).Map(func(n int) string {
		return "promoter_" + string(rune('a'+n%26)) + string(rune('0'+n%10))
	})
}

// genDecimalRate generates valid commission rates (0-100%)
func genDecimalRate() gopter.Gen {
	return gen.IntRange(0, 10000).Map(func(n int) decimal.Decimal {
		return decimal.NewFromInt(int64(n)).Div(decimal.NewFromInt(100))
	})
}

// TestPolicyFallback_Property tests that promoters without associated policy use default rates
// **Feature: distribution-enhancement, Property 8: 未关联政策使用默认比例**
// **Validates: Requirements 5.3**
func TestPolicyFallback_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Promoter without associated policy gets default policy
	properties.Property("promoter without policy gets default policy", prop.ForAll(
		func(promoterSuffix int, defaultLevel1 int, defaultLevel2 int) bool {
			tenantID := "tenant_test"
			promoterID := "promoter_" + string(rune('a'+promoterSuffix%26))
			defaultPolicyID := "default_policy"

			store := newMockPolicyStore()

			// Setup: Create default policy with specific rates
			defaultLevel1Rate := decimal.NewFromInt(int64(defaultLevel1 % 100))
			defaultLevel2Rate := decimal.NewFromInt(int64(defaultLevel2 % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           defaultPolicyID,
				TenantID:     tenantID,
				Name:         "默认政策",
				Level1Rate:   defaultLevel1Rate,
				Level2Rate:   defaultLevel2Rate,
				TeamRate:     decimal.NewFromInt(5),
				DirectorRate: decimal.NewFromInt(2),
				IsDefault:    true,
				Status:       1,
			})

			// Setup: Create promoter WITHOUT associated policy
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   "", // No associated policy
				IsPromoter: 1,
			})

			// Action: Get promoter's policy
			policy, err := store.getPromoterPolicy(tenantID, promoterID)
			if err != nil {
				return false
			}

			// Verify: Should return default policy
			if policy == nil {
				return false
			}
			if !policy.IsDefault {
				return false
			}
			if !policy.Level1Rate.Equal(defaultLevel1Rate) {
				return false
			}
			if !policy.Level2Rate.Equal(defaultLevel2Rate) {
				return false
			}

			return true
		},
		gen.IntRange(1, 100),  // promoter suffix
		gen.IntRange(1, 100),  // default level1 rate
		gen.IntRange(1, 100),  // default level2 rate
	))

	// Property 2: Promoter with associated policy gets that policy (not default)
	properties.Property("promoter with policy gets associated policy not default", prop.ForAll(
		func(promoterSuffix int, customLevel1 int, defaultLevel1 int) bool {
			tenantID := "tenant_test"
			promoterID := "promoter_" + string(rune('a'+promoterSuffix%26))
			customPolicyID := "custom_policy"
			defaultPolicyID := "default_policy"

			store := newMockPolicyStore()

			// Setup: Create default policy
			defaultLevel1Rate := decimal.NewFromInt(int64(defaultLevel1 % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           defaultPolicyID,
				TenantID:     tenantID,
				Name:         "默认政策",
				Level1Rate:   defaultLevel1Rate,
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    true,
				Status:       1,
			})

			// Setup: Create custom policy with different rates
			customLevel1Rate := decimal.NewFromInt(int64(customLevel1%100 + 100)) // Ensure different from default
			store.addPolicy(&mockCommissionPolicy{
				ID:           customPolicyID,
				TenantID:     tenantID,
				Name:         "自定义政策",
				Level1Rate:   customLevel1Rate,
				Level2Rate:   decimal.NewFromInt(8),
				TeamRate:     decimal.NewFromInt(4),
				DirectorRate: decimal.NewFromInt(2),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create promoter WITH associated policy
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   customPolicyID, // Has associated policy
				IsPromoter: 1,
			})

			// Action: Get promoter's policy
			policy, err := store.getPromoterPolicy(tenantID, promoterID)
			if err != nil {
				return false
			}

			// Verify: Should return custom policy, not default
			if policy == nil {
				return false
			}
			if policy.IsDefault {
				return false // Should NOT be default
			}
			if policy.ID != customPolicyID {
				return false
			}
			if !policy.Level1Rate.Equal(customLevel1Rate) {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // promoter suffix
		gen.IntRange(1, 50),  // custom level1 rate
		gen.IntRange(1, 50),  // default level1 rate
	))

	// Property 3: Multiple promoters without policy all get same default policy
	properties.Property("multiple promoters without policy get same default", prop.ForAll(
		func(promoterCount int, defaultLevel1 int) bool {
			tenantID := "tenant_test"
			defaultPolicyID := "default_policy"

			store := newMockPolicyStore()

			// Setup: Create default policy
			defaultLevel1Rate := decimal.NewFromInt(int64(defaultLevel1 % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           defaultPolicyID,
				TenantID:     tenantID,
				Name:         "默认政策",
				Level1Rate:   defaultLevel1Rate,
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    true,
				Status:       1,
			})

			// Setup: Create multiple promoters without associated policy
			promoterIDs := make([]string, promoterCount)
			for i := 0; i < promoterCount; i++ {
				promoterID := "promoter_" + string(rune('a'+i%26)) + string(rune('0'+i%10))
				promoterIDs[i] = promoterID
				store.addPromoter(&mockPromoterWithPolicy{
					ID:         promoterID,
					TenantID:   tenantID,
					Nickname:   "TestPromoter",
					PolicyID:   "", // No associated policy
					IsPromoter: 1,
				})
			}

			// Action & Verify: All promoters should get the same default policy
			for _, promoterID := range promoterIDs {
				policy, err := store.getPromoterPolicy(tenantID, promoterID)
				if err != nil {
					return false
				}
				if policy == nil {
					return false
				}
				if !policy.IsDefault {
					return false
				}
				if policy.ID != defaultPolicyID {
					return false
				}
				if !policy.Level1Rate.Equal(defaultLevel1Rate) {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 10),  // promoter count
		gen.IntRange(1, 100), // default level1 rate
	))

	// Property 4: Promoter with disabled policy falls back to default
	properties.Property("promoter with disabled policy falls back to default", prop.ForAll(
		func(promoterSuffix int, defaultLevel1 int) bool {
			tenantID := "tenant_test"
			promoterID := "promoter_" + string(rune('a'+promoterSuffix%26))
			disabledPolicyID := "disabled_policy"
			defaultPolicyID := "default_policy"

			store := newMockPolicyStore()

			// Setup: Create default policy
			defaultLevel1Rate := decimal.NewFromInt(int64(defaultLevel1 % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           defaultPolicyID,
				TenantID:     tenantID,
				Name:         "默认政策",
				Level1Rate:   defaultLevel1Rate,
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    true,
				Status:       1,
			})

			// Setup: Create disabled policy
			store.addPolicy(&mockCommissionPolicy{
				ID:           disabledPolicyID,
				TenantID:     tenantID,
				Name:         "禁用政策",
				Level1Rate:   decimal.NewFromInt(50),
				Level2Rate:   decimal.NewFromInt(10),
				TeamRate:     decimal.NewFromInt(5),
				DirectorRate: decimal.NewFromInt(3),
				IsDefault:    false,
				Status:       0, // Disabled
			})

			// Setup: Create promoter with disabled policy
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   disabledPolicyID, // Associated with disabled policy
				IsPromoter: 1,
			})

			// Action: Get promoter's policy
			policy, err := store.getPromoterPolicy(tenantID, promoterID)
			if err != nil {
				return false
			}

			// Verify: Should fall back to default policy since associated policy is disabled
			if policy == nil {
				return false
			}
			if !policy.IsDefault {
				return false
			}
			if policy.ID != defaultPolicyID {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // promoter suffix
		gen.IntRange(1, 100), // default level1 rate
	))

	// Property 5: No default policy returns nil for promoter without associated policy
	properties.Property("no default policy returns nil for promoter without policy", prop.ForAll(
		func(promoterSuffix int) bool {
			tenantID := "tenant_test"
			promoterID := "promoter_" + string(rune('a'+promoterSuffix%26))

			store := newMockPolicyStore()

			// Setup: Create non-default policy only
			store.addPolicy(&mockCommissionPolicy{
				ID:           "non_default_policy",
				TenantID:     tenantID,
				Name:         "非默认政策",
				Level1Rate:   decimal.NewFromInt(10),
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    false, // Not default
				Status:       1,
			})

			// Setup: Create promoter without associated policy
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   "", // No associated policy
				IsPromoter: 1,
			})

			// Action: Get promoter's policy
			policy, err := store.getPromoterPolicy(tenantID, promoterID)
			if err != nil {
				return false
			}

			// Verify: Should return nil since no default policy exists
			return policy == nil
		},
		gen.IntRange(1, 100), // promoter suffix
	))

	properties.TestingRun(t)
}

// **Feature: distribution-enhancement, Property 7: 分佣政策正确应用于佣金计算**
// **Validates: Requirements 5.2, 5.4**
//
// Property: For any promoter with associated policy and order,
// the calculated commission should use the policy's rates instead of default rates.

// mockCommissionCalculator simulates the commission calculation logic
type mockCommissionCalculator struct {
	store *mockPolicyStore
}

func newMockCommissionCalculator(store *mockPolicyStore) *mockCommissionCalculator {
	return &mockCommissionCalculator{store: store}
}

// calculateCommission calculates commission for a promoter based on their policy
// This mirrors the logic in CalculateOrderCommission
// level: 1 for level1_rate, 2 for level2_rate
func (c *mockCommissionCalculator) calculateCommission(tenantID, promoterID string, orderAmount decimal.Decimal, level int) (decimal.Decimal, *mockCommissionPolicy, error) {
	// Get promoter's policy
	policy, err := c.store.getPromoterPolicy(tenantID, promoterID)
	if err != nil {
		return decimal.Zero, nil, err
	}
	if policy == nil {
		return decimal.Zero, nil, nil // No policy available
	}

	// Select rate based on level
	var rate decimal.Decimal
	if level == 1 {
		rate = policy.Level1Rate
	} else {
		rate = policy.Level2Rate
	}

	// Calculate commission: orderAmount * rate / 100, rounded to 2 decimal places
	commission := orderAmount.Mul(rate).Div(decimal.NewFromInt(100)).Round(2)

	return commission, policy, nil
}

// TestCommissionCalculation_Property tests that commission is correctly calculated using policy rates
// **Feature: distribution-enhancement, Property 7: 分佣政策正确应用于佣金计算**
// **Validates: Requirements 5.2, 5.4**
func TestCommissionCalculation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Commission uses associated policy's level1 rate for level 1
	properties.Property("commission uses associated policy level1 rate", prop.ForAll(
		func(orderAmountCents int, level1RatePct int) bool {
			tenantID := "tenant_test"
			promoterID := "promoter_test"
			policyID := "custom_policy"

			store := newMockPolicyStore()
			calculator := newMockCommissionCalculator(store)

			// Setup: Create policy with specific level1 rate
			level1Rate := decimal.NewFromInt(int64(level1RatePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           policyID,
				TenantID:     tenantID,
				Name:         "自定义政策",
				Level1Rate:   level1Rate,
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create promoter with associated policy
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   policyID,
				IsPromoter: 1,
			})

			// Setup: Order amount (in cents to avoid floating point issues)
			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action: Calculate commission
			commission, usedPolicy, err := calculator.calculateCommission(tenantID, promoterID, orderAmount, 1)
			if err != nil {
				return false
			}

			// Verify: Policy used should be the associated policy
			if usedPolicy == nil || usedPolicy.ID != policyID {
				return false
			}

			// Verify: Commission should be orderAmount * level1Rate / 100
			expectedCommission := orderAmount.Mul(level1Rate).Div(decimal.NewFromInt(100)).Round(2)
			if !commission.Equal(expectedCommission) {
				return false
			}

			return true
		},
		gen.IntRange(100, 1000000), // order amount in cents (1.00 to 10000.00)
		gen.IntRange(1, 100),       // level1 rate percentage
	))

	// Property 2: Commission uses associated policy's level2 rate for level 2
	properties.Property("commission uses associated policy level2 rate", prop.ForAll(
		func(orderAmountCents int, level2RatePct int) bool {
			tenantID := "tenant_test"
			promoterID := "promoter_test"
			policyID := "custom_policy"

			store := newMockPolicyStore()
			calculator := newMockCommissionCalculator(store)

			// Setup: Create policy with specific level2 rate
			level2Rate := decimal.NewFromInt(int64(level2RatePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           policyID,
				TenantID:     tenantID,
				Name:         "自定义政策",
				Level1Rate:   decimal.NewFromInt(10),
				Level2Rate:   level2Rate,
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create promoter with associated policy
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   policyID,
				IsPromoter: 1,
			})

			// Setup: Order amount
			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action: Calculate commission for level 2
			commission, usedPolicy, err := calculator.calculateCommission(tenantID, promoterID, orderAmount, 2)
			if err != nil {
				return false
			}

			// Verify: Policy used should be the associated policy
			if usedPolicy == nil || usedPolicy.ID != policyID {
				return false
			}

			// Verify: Commission should be orderAmount * level2Rate / 100
			expectedCommission := orderAmount.Mul(level2Rate).Div(decimal.NewFromInt(100)).Round(2)
			if !commission.Equal(expectedCommission) {
				return false
			}

			return true
		},
		gen.IntRange(100, 1000000), // order amount in cents
		gen.IntRange(1, 100),       // level2 rate percentage
	))

	// Property 3: Different promoters with different policies get different commissions
	properties.Property("different policies produce different commissions for same order", prop.ForAll(
		func(orderAmountCents int, rate1Pct int, rate2Pct int) bool {
			// Skip if rates are the same
			if rate1Pct%100 == rate2Pct%100 {
				return true
			}

			tenantID := "tenant_test"
			promoter1ID := "promoter_1"
			promoter2ID := "promoter_2"
			policy1ID := "policy_1"
			policy2ID := "policy_2"

			store := newMockPolicyStore()
			calculator := newMockCommissionCalculator(store)

			// Setup: Create two policies with different rates
			rate1 := decimal.NewFromInt(int64(rate1Pct % 100))
			rate2 := decimal.NewFromInt(int64(rate2Pct % 100))

			store.addPolicy(&mockCommissionPolicy{
				ID:           policy1ID,
				TenantID:     tenantID,
				Name:         "政策1",
				Level1Rate:   rate1,
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    false,
				Status:       1,
			})

			store.addPolicy(&mockCommissionPolicy{
				ID:           policy2ID,
				TenantID:     tenantID,
				Name:         "政策2",
				Level1Rate:   rate2,
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create two promoters with different policies
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoter1ID,
				TenantID:   tenantID,
				Nickname:   "Promoter1",
				PolicyID:   policy1ID,
				IsPromoter: 1,
			})

			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoter2ID,
				TenantID:   tenantID,
				Nickname:   "Promoter2",
				PolicyID:   policy2ID,
				IsPromoter: 1,
			})

			// Setup: Same order amount
			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action: Calculate commission for both promoters
			commission1, _, err1 := calculator.calculateCommission(tenantID, promoter1ID, orderAmount, 1)
			commission2, _, err2 := calculator.calculateCommission(tenantID, promoter2ID, orderAmount, 1)

			if err1 != nil || err2 != nil {
				return false
			}

			// Verify: Commissions should be different (since rates are different)
			// Note: They could be equal if orderAmount is 0, but we generate positive amounts
			expectedCommission1 := orderAmount.Mul(rate1).Div(decimal.NewFromInt(100)).Round(2)
			expectedCommission2 := orderAmount.Mul(rate2).Div(decimal.NewFromInt(100)).Round(2)

			if !commission1.Equal(expectedCommission1) {
				return false
			}
			if !commission2.Equal(expectedCommission2) {
				return false
			}

			// If rates are different and order amount > 0, commissions should be different
			if orderAmountCents > 0 && !rate1.Equal(rate2) {
				if commission1.Equal(commission2) {
					return false
				}
			}

			return true
		},
		gen.IntRange(100, 1000000), // order amount in cents
		gen.IntRange(1, 50),        // rate1 percentage
		gen.IntRange(51, 100),      // rate2 percentage (different range to ensure different)
	))

	// Property 4: Commission is always non-negative
	properties.Property("commission is always non-negative", prop.ForAll(
		func(orderAmountCents int, ratePct int) bool {
			tenantID := "tenant_test"
			promoterID := "promoter_test"
			policyID := "test_policy"

			store := newMockPolicyStore()
			calculator := newMockCommissionCalculator(store)

			// Setup: Create policy
			rate := decimal.NewFromInt(int64(ratePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           policyID,
				TenantID:     tenantID,
				Name:         "测试政策",
				Level1Rate:   rate,
				Level2Rate:   rate,
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create promoter
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   policyID,
				IsPromoter: 1,
			})

			// Setup: Order amount (always positive)
			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action: Calculate commission
			commission, _, err := calculator.calculateCommission(tenantID, promoterID, orderAmount, 1)
			if err != nil {
				return false
			}

			// Verify: Commission should be non-negative
			return commission.GreaterThanOrEqual(decimal.Zero)
		},
		gen.IntRange(0, 1000000), // order amount in cents (including 0)
		gen.IntRange(0, 100),     // rate percentage (including 0)
	))

	// Property 5: Commission calculation is deterministic
	properties.Property("commission calculation is deterministic", prop.ForAll(
		func(orderAmountCents int, ratePct int) bool {
			tenantID := "tenant_test"
			promoterID := "promoter_test"
			policyID := "test_policy"

			store := newMockPolicyStore()
			calculator := newMockCommissionCalculator(store)

			// Setup: Create policy
			rate := decimal.NewFromInt(int64(ratePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           policyID,
				TenantID:     tenantID,
				Name:         "测试政策",
				Level1Rate:   rate,
				Level2Rate:   rate,
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create promoter
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   policyID,
				IsPromoter: 1,
			})

			// Setup: Order amount
			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action: Calculate commission multiple times
			commission1, _, err1 := calculator.calculateCommission(tenantID, promoterID, orderAmount, 1)
			commission2, _, err2 := calculator.calculateCommission(tenantID, promoterID, orderAmount, 1)
			commission3, _, err3 := calculator.calculateCommission(tenantID, promoterID, orderAmount, 1)

			if err1 != nil || err2 != nil || err3 != nil {
				return false
			}

			// Verify: All calculations should produce the same result
			return commission1.Equal(commission2) && commission2.Equal(commission3)
		},
		gen.IntRange(100, 1000000), // order amount in cents
		gen.IntRange(1, 100),       // rate percentage
	))

	// Property 6: Commission scales linearly with order amount
	properties.Property("commission scales linearly with order amount", prop.ForAll(
		func(baseAmountCents int, multiplier int, ratePct int) bool {
			// Ensure multiplier is at least 1
			if multiplier < 1 {
				multiplier = 1
			}

			tenantID := "tenant_test"
			promoterID := "promoter_test"
			policyID := "test_policy"

			store := newMockPolicyStore()
			calculator := newMockCommissionCalculator(store)

			// Setup: Create policy
			rate := decimal.NewFromInt(int64(ratePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           policyID,
				TenantID:     tenantID,
				Name:         "测试政策",
				Level1Rate:   rate,
				Level2Rate:   rate,
				TeamRate:     decimal.NewFromInt(3),
				DirectorRate: decimal.NewFromInt(1),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create promoter
			store.addPromoter(&mockPromoterWithPolicy{
				ID:         promoterID,
				TenantID:   tenantID,
				Nickname:   "TestPromoter",
				PolicyID:   policyID,
				IsPromoter: 1,
			})

			// Setup: Two order amounts where one is a multiple of the other
			baseAmount := decimal.NewFromInt(int64(baseAmountCents)).Div(decimal.NewFromInt(100))
			multipliedAmount := baseAmount.Mul(decimal.NewFromInt(int64(multiplier)))

			// Action: Calculate commission for both amounts
			baseCommission, _, err1 := calculator.calculateCommission(tenantID, promoterID, baseAmount, 1)
			multipliedCommission, _, err2 := calculator.calculateCommission(tenantID, promoterID, multipliedAmount, 1)

			if err1 != nil || err2 != nil {
				return false
			}

			// Verify: multipliedCommission should be approximately multiplier * baseCommission
			// Due to rounding, we allow a small tolerance
			expectedMultipliedCommission := baseCommission.Mul(decimal.NewFromInt(int64(multiplier)))
			diff := multipliedCommission.Sub(expectedMultipliedCommission).Abs()

			// Allow tolerance of 0.01 * multiplier for rounding errors
			tolerance := decimal.NewFromFloat(0.01).Mul(decimal.NewFromInt(int64(multiplier)))
			return diff.LessThanOrEqual(tolerance)
		},
		gen.IntRange(100, 10000), // base amount in cents
		gen.IntRange(1, 10),      // multiplier
		gen.IntRange(1, 100),     // rate percentage
	))

	properties.TestingRun(t)
}

// **Feature: distribution-enhancement, Property 9: 团队佣金按层级正确计算**
// **Validates: Requirements 7.1, 7.2**
//
// Property: For any order from a customer bound to a promoter with parent,
// the parent should receive team commission based on their policy.

// mockPromoterHierarchy represents a promoter with parent relationship
type mockPromoterHierarchy struct {
	ID               string
	TenantID         string
	Nickname         string
	PolicyID         string
	ParentPromoterID string // Empty string means no parent
	IsPromoter       int
}

// mockTeamCommissionStore simulates the database for testing team commission
type mockTeamCommissionStore struct {
	policies  map[string]*mockCommissionPolicy
	promoters map[string]*mockPromoterHierarchy
}

func newMockTeamCommissionStore() *mockTeamCommissionStore {
	return &mockTeamCommissionStore{
		policies:  make(map[string]*mockCommissionPolicy),
		promoters: make(map[string]*mockPromoterHierarchy),
	}
}

func (m *mockTeamCommissionStore) addPolicy(policy *mockCommissionPolicy) {
	m.policies[policy.ID] = policy
}

func (m *mockTeamCommissionStore) addPromoter(promoter *mockPromoterHierarchy) {
	m.promoters[promoter.ID] = promoter
}

func (m *mockTeamCommissionStore) getPolicy(id string) (*mockCommissionPolicy, bool) {
	policy, ok := m.policies[id]
	if !ok {
		return nil, false
	}
	return &mockCommissionPolicy{
		ID:           policy.ID,
		TenantID:     policy.TenantID,
		Name:         policy.Name,
		Level1Rate:   policy.Level1Rate,
		Level2Rate:   policy.Level2Rate,
		TeamRate:     policy.TeamRate,
		DirectorRate: policy.DirectorRate,
		IsDefault:    policy.IsDefault,
		Status:       policy.Status,
	}, true
}

func (m *mockTeamCommissionStore) getPromoter(id string) (*mockPromoterHierarchy, bool) {
	promoter, ok := m.promoters[id]
	if !ok {
		return nil, false
	}
	return &mockPromoterHierarchy{
		ID:               promoter.ID,
		TenantID:         promoter.TenantID,
		Nickname:         promoter.Nickname,
		PolicyID:         promoter.PolicyID,
		ParentPromoterID: promoter.ParentPromoterID,
		IsPromoter:       promoter.IsPromoter,
	}, true
}

func (m *mockTeamCommissionStore) getDefaultPolicy(tenantID string) (*mockCommissionPolicy, bool) {
	for _, policy := range m.policies {
		if policy.TenantID == tenantID && policy.IsDefault && policy.Status == 1 {
			return &mockCommissionPolicy{
				ID:           policy.ID,
				TenantID:     policy.TenantID,
				Name:         policy.Name,
				Level1Rate:   policy.Level1Rate,
				Level2Rate:   policy.Level2Rate,
				TeamRate:     policy.TeamRate,
				DirectorRate: policy.DirectorRate,
				IsDefault:    policy.IsDefault,
				Status:       policy.Status,
			}, true
		}
	}
	return nil, false
}

func (m *mockTeamCommissionStore) getPromoterPolicy(tenantID, promoterID string) (*mockCommissionPolicy, error) {
	promoter, ok := m.getPromoter(promoterID)
	if !ok {
		return nil, nil
	}

	if promoter.PolicyID != "" {
		policy, ok := m.getPolicy(promoter.PolicyID)
		if ok && policy.Status == 1 {
			return policy, nil
		}
	}

	defaultPolicy, ok := m.getDefaultPolicy(tenantID)
	if ok {
		return defaultPolicy, nil
	}

	return nil, nil
}

// mockTeamCommissionDetail represents team commission detail
type mockTeamCommissionDetail struct {
	PromoterID     string
	PromoterName   string
	PolicyID       string
	PolicyName     string
	Level          int             // Team level (1=direct parent, 2=grandparent...)
	Rate           decimal.Decimal // Team commission rate (%)
	Amount         decimal.Decimal // Commission amount
	SourcePromoter string          // Source promoter ID
}

// mockTeamCommissionCalculator simulates team commission calculation
type mockTeamCommissionCalculator struct {
	store *mockTeamCommissionStore
}

func newMockTeamCommissionCalculator(store *mockTeamCommissionStore) *mockTeamCommissionCalculator {
	return &mockTeamCommissionCalculator{store: store}
}

// calculateTeamCommissions calculates team commissions for all parent promoters
// This mirrors the logic in calculateTeamCommissions method
func (c *mockTeamCommissionCalculator) calculateTeamCommissions(tenantID, sourcePromoterID string, orderAmount decimal.Decimal) []*mockTeamCommissionDetail {
	var teamCommissions []*mockTeamCommissionDetail

	currentPromoterID := sourcePromoterID
	level := 0
	maxLevels := 10
	visited := make(map[string]bool)

	for level < maxLevels {
		// Get current promoter's parent
		currentPromoter, ok := c.store.getPromoter(currentPromoterID)
		if !ok || currentPromoter.ParentPromoterID == "" {
			break
		}

		parentPromoterID := currentPromoter.ParentPromoterID

		// Prevent cycles
		if visited[parentPromoterID] {
			break
		}
		visited[parentPromoterID] = true

		level++

		// Check if parent is valid promoter
		parentPromoter, ok := c.store.getPromoter(parentPromoterID)
		if !ok || parentPromoter.IsPromoter != 1 {
			currentPromoterID = parentPromoterID
			continue
		}

		// Get parent's policy
		policy, err := c.store.getPromoterPolicy(tenantID, parentPromoterID)
		if err != nil || policy == nil {
			currentPromoterID = parentPromoterID
			continue
		}

		// Select rate based on level: level 1 uses team_rate, higher levels use director_rate
		var rate decimal.Decimal
		if level == 1 {
			rate = policy.TeamRate
		} else {
			rate = policy.DirectorRate
		}

		// Skip if rate is 0
		if rate.LessThanOrEqual(decimal.Zero) {
			currentPromoterID = parentPromoterID
			continue
		}

		// Calculate team commission amount
		amount := orderAmount.Mul(rate).Div(decimal.NewFromInt(100)).Round(2)

		if amount.GreaterThan(decimal.Zero) {
			teamCommissions = append(teamCommissions, &mockTeamCommissionDetail{
				PromoterID:     parentPromoterID,
				PromoterName:   parentPromoter.Nickname,
				PolicyID:       policy.ID,
				PolicyName:     policy.Name,
				Level:          level,
				Rate:           rate,
				Amount:         amount,
				SourcePromoter: sourcePromoterID,
			})
		}

		currentPromoterID = parentPromoterID
	}

	return teamCommissions
}

// TestTeamCommission_Property tests that team commission is correctly calculated by level
// **Feature: distribution-enhancement, Property 9: 团队佣金按层级正确计算**
// **Validates: Requirements 7.1, 7.2**
func TestTeamCommission_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Direct parent (level 1) receives team commission using team_rate
	properties.Property("direct parent receives team commission using team_rate", prop.ForAll(
		func(orderAmountCents int, teamRatePct int) bool {
			tenantID := "tenant_test"
			childPromoterID := "child_promoter"
			parentPromoterID := "parent_promoter"
			parentPolicyID := "parent_policy"

			store := newMockTeamCommissionStore()
			calculator := newMockTeamCommissionCalculator(store)

			// Setup: Create parent's policy with specific team_rate
			teamRate := decimal.NewFromInt(int64(teamRatePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           parentPolicyID,
				TenantID:     tenantID,
				Name:         "父级政策",
				Level1Rate:   decimal.NewFromInt(10),
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     teamRate,
				DirectorRate: decimal.NewFromInt(2),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create parent promoter with policy
			store.addPromoter(&mockPromoterHierarchy{
				ID:               parentPromoterID,
				TenantID:         tenantID,
				Nickname:         "ParentPromoter",
				PolicyID:         parentPolicyID,
				ParentPromoterID: "", // No parent
				IsPromoter:       1,
			})

			// Setup: Create child promoter with parent
			store.addPromoter(&mockPromoterHierarchy{
				ID:               childPromoterID,
				TenantID:         tenantID,
				Nickname:         "ChildPromoter",
				PolicyID:         "",
				ParentPromoterID: parentPromoterID,
				IsPromoter:       1,
			})

			// Setup: Order amount
			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action: Calculate team commissions
			teamCommissions := calculator.calculateTeamCommissions(tenantID, childPromoterID, orderAmount)

			// Skip verification if team rate is 0 (no commission expected)
			if teamRate.LessThanOrEqual(decimal.Zero) {
				return len(teamCommissions) == 0
			}

			// Verify: Should have exactly one team commission for parent
			if len(teamCommissions) != 1 {
				return false
			}

			tc := teamCommissions[0]

			// Verify: Commission is for parent promoter
			if tc.PromoterID != parentPromoterID {
				return false
			}

			// Verify: Level is 1 (direct parent)
			if tc.Level != 1 {
				return false
			}

			// Verify: Rate used is team_rate
			if !tc.Rate.Equal(teamRate) {
				return false
			}

			// Verify: Amount is correctly calculated
			expectedAmount := orderAmount.Mul(teamRate).Div(decimal.NewFromInt(100)).Round(2)
			if !tc.Amount.Equal(expectedAmount) {
				return false
			}

			return true
		},
		gen.IntRange(100, 1000000), // order amount in cents
		gen.IntRange(1, 100),       // team rate percentage
	))

	// Property 2: Grandparent (level 2) receives team commission using director_rate
	properties.Property("grandparent receives team commission using director_rate", prop.ForAll(
		func(orderAmountCents int, teamRatePct int, directorRatePct int) bool {
			tenantID := "tenant_test"
			childPromoterID := "child_promoter"
			parentPromoterID := "parent_promoter"
			grandparentPromoterID := "grandparent_promoter"
			parentPolicyID := "parent_policy"
			grandparentPolicyID := "grandparent_policy"

			store := newMockTeamCommissionStore()
			calculator := newMockTeamCommissionCalculator(store)

			// Setup: Create parent's policy
			teamRate := decimal.NewFromInt(int64(teamRatePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           parentPolicyID,
				TenantID:     tenantID,
				Name:         "父级政策",
				Level1Rate:   decimal.NewFromInt(10),
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     teamRate,
				DirectorRate: decimal.NewFromInt(2),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create grandparent's policy with specific director_rate
			directorRate := decimal.NewFromInt(int64(directorRatePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           grandparentPolicyID,
				TenantID:     tenantID,
				Name:         "祖父级政策",
				Level1Rate:   decimal.NewFromInt(15),
				Level2Rate:   decimal.NewFromInt(8),
				TeamRate:     decimal.NewFromInt(5),
				DirectorRate: directorRate,
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create grandparent promoter
			store.addPromoter(&mockPromoterHierarchy{
				ID:               grandparentPromoterID,
				TenantID:         tenantID,
				Nickname:         "GrandparentPromoter",
				PolicyID:         grandparentPolicyID,
				ParentPromoterID: "", // No parent
				IsPromoter:       1,
			})

			// Setup: Create parent promoter with grandparent as parent
			store.addPromoter(&mockPromoterHierarchy{
				ID:               parentPromoterID,
				TenantID:         tenantID,
				Nickname:         "ParentPromoter",
				PolicyID:         parentPolicyID,
				ParentPromoterID: grandparentPromoterID,
				IsPromoter:       1,
			})

			// Setup: Create child promoter with parent
			store.addPromoter(&mockPromoterHierarchy{
				ID:               childPromoterID,
				TenantID:         tenantID,
				Nickname:         "ChildPromoter",
				PolicyID:         "",
				ParentPromoterID: parentPromoterID,
				IsPromoter:       1,
			})

			// Setup: Order amount
			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action: Calculate team commissions
			teamCommissions := calculator.calculateTeamCommissions(tenantID, childPromoterID, orderAmount)

			// Count expected commissions
			expectedCount := 0
			if teamRate.GreaterThan(decimal.Zero) {
				expectedCount++
			}
			if directorRate.GreaterThan(decimal.Zero) {
				expectedCount++
			}

			if len(teamCommissions) != expectedCount {
				return false
			}

			// Find grandparent's commission
			var grandparentCommission *mockTeamCommissionDetail
			for _, tc := range teamCommissions {
				if tc.PromoterID == grandparentPromoterID {
					grandparentCommission = tc
					break
				}
			}

			// If director rate is 0, grandparent should not receive commission
			if directorRate.LessThanOrEqual(decimal.Zero) {
				return grandparentCommission == nil
			}

			// Verify grandparent commission
			if grandparentCommission == nil {
				return false
			}

			// Verify: Level is 2 (grandparent)
			if grandparentCommission.Level != 2 {
				return false
			}

			// Verify: Rate used is director_rate
			if !grandparentCommission.Rate.Equal(directorRate) {
				return false
			}

			// Verify: Amount is correctly calculated
			expectedAmount := orderAmount.Mul(directorRate).Div(decimal.NewFromInt(100)).Round(2)
			if !grandparentCommission.Amount.Equal(expectedAmount) {
				return false
			}

			return true
		},
		gen.IntRange(100, 1000000), // order amount in cents
		gen.IntRange(1, 100),       // team rate percentage
		gen.IntRange(1, 100),       // director rate percentage
	))

	// Property 3: Each level uses the correct rate from their own policy
	properties.Property("each level uses rate from their own policy", prop.ForAll(
		func(orderAmountCents int, parentTeamRate int, grandparentDirectorRate int) bool {
			tenantID := "tenant_test"
			childPromoterID := "child_promoter"
			parentPromoterID := "parent_promoter"
			grandparentPromoterID := "grandparent_promoter"
			parentPolicyID := "parent_policy"
			grandparentPolicyID := "grandparent_policy"

			store := newMockTeamCommissionStore()
			calculator := newMockTeamCommissionCalculator(store)

			// Setup: Create different policies for parent and grandparent
			parentTeamRateDecimal := decimal.NewFromInt(int64(parentTeamRate % 100))
			grandparentDirectorRateDecimal := decimal.NewFromInt(int64(grandparentDirectorRate % 100))

			store.addPolicy(&mockCommissionPolicy{
				ID:           parentPolicyID,
				TenantID:     tenantID,
				Name:         "父级政策",
				Level1Rate:   decimal.NewFromInt(10),
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     parentTeamRateDecimal,
				DirectorRate: decimal.NewFromInt(1), // Different from grandparent
				IsDefault:    false,
				Status:       1,
			})

			store.addPolicy(&mockCommissionPolicy{
				ID:           grandparentPolicyID,
				TenantID:     tenantID,
				Name:         "祖父级政策",
				Level1Rate:   decimal.NewFromInt(15),
				Level2Rate:   decimal.NewFromInt(8),
				TeamRate:     decimal.NewFromInt(10), // Different from parent
				DirectorRate: grandparentDirectorRateDecimal,
				IsDefault:    false,
				Status:       1,
			})

			// Setup promoter hierarchy
			store.addPromoter(&mockPromoterHierarchy{
				ID:               grandparentPromoterID,
				TenantID:         tenantID,
				Nickname:         "GrandparentPromoter",
				PolicyID:         grandparentPolicyID,
				ParentPromoterID: "",
				IsPromoter:       1,
			})

			store.addPromoter(&mockPromoterHierarchy{
				ID:               parentPromoterID,
				TenantID:         tenantID,
				Nickname:         "ParentPromoter",
				PolicyID:         parentPolicyID,
				ParentPromoterID: grandparentPromoterID,
				IsPromoter:       1,
			})

			store.addPromoter(&mockPromoterHierarchy{
				ID:               childPromoterID,
				TenantID:         tenantID,
				Nickname:         "ChildPromoter",
				PolicyID:         "",
				ParentPromoterID: parentPromoterID,
				IsPromoter:       1,
			})

			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action
			teamCommissions := calculator.calculateTeamCommissions(tenantID, childPromoterID, orderAmount)

			// Verify each commission uses the correct policy rate
			for _, tc := range teamCommissions {
				if tc.PromoterID == parentPromoterID {
					// Parent (level 1) should use their own team_rate
					if !tc.Rate.Equal(parentTeamRateDecimal) {
						return false
					}
					expectedAmount := orderAmount.Mul(parentTeamRateDecimal).Div(decimal.NewFromInt(100)).Round(2)
					if !tc.Amount.Equal(expectedAmount) {
						return false
					}
				} else if tc.PromoterID == grandparentPromoterID {
					// Grandparent (level 2) should use their own director_rate
					if !tc.Rate.Equal(grandparentDirectorRateDecimal) {
						return false
					}
					expectedAmount := orderAmount.Mul(grandparentDirectorRateDecimal).Div(decimal.NewFromInt(100)).Round(2)
					if !tc.Amount.Equal(expectedAmount) {
						return false
					}
				}
			}

			return true
		},
		gen.IntRange(100, 1000000), // order amount in cents
		gen.IntRange(1, 100),       // parent team rate
		gen.IntRange(1, 100),       // grandparent director rate
	))

	// Property 4: No team commission when promoter has no parent
	properties.Property("no team commission when promoter has no parent", prop.ForAll(
		func(orderAmountCents int) bool {
			tenantID := "tenant_test"
			promoterID := "solo_promoter"
			policyID := "solo_policy"

			store := newMockTeamCommissionStore()
			calculator := newMockTeamCommissionCalculator(store)

			// Setup: Create policy with non-zero team rate
			store.addPolicy(&mockCommissionPolicy{
				ID:           policyID,
				TenantID:     tenantID,
				Name:         "独立政策",
				Level1Rate:   decimal.NewFromInt(10),
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(5),
				DirectorRate: decimal.NewFromInt(2),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create promoter without parent
			store.addPromoter(&mockPromoterHierarchy{
				ID:               promoterID,
				TenantID:         tenantID,
				Nickname:         "SoloPromoter",
				PolicyID:         policyID,
				ParentPromoterID: "", // No parent
				IsPromoter:       1,
			})

			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action
			teamCommissions := calculator.calculateTeamCommissions(tenantID, promoterID, orderAmount)

			// Verify: No team commissions
			return len(teamCommissions) == 0
		},
		gen.IntRange(100, 1000000), // order amount in cents
	))

	// Property 5: Team commission is non-negative
	properties.Property("team commission is always non-negative", prop.ForAll(
		func(orderAmountCents int, teamRatePct int) bool {
			tenantID := "tenant_test"
			childPromoterID := "child_promoter"
			parentPromoterID := "parent_promoter"
			parentPolicyID := "parent_policy"

			store := newMockTeamCommissionStore()
			calculator := newMockTeamCommissionCalculator(store)

			teamRate := decimal.NewFromInt(int64(teamRatePct % 100))
			store.addPolicy(&mockCommissionPolicy{
				ID:           parentPolicyID,
				TenantID:     tenantID,
				Name:         "父级政策",
				Level1Rate:   decimal.NewFromInt(10),
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     teamRate,
				DirectorRate: decimal.NewFromInt(2),
				IsDefault:    false,
				Status:       1,
			})

			store.addPromoter(&mockPromoterHierarchy{
				ID:               parentPromoterID,
				TenantID:         tenantID,
				Nickname:         "ParentPromoter",
				PolicyID:         parentPolicyID,
				ParentPromoterID: "",
				IsPromoter:       1,
			})

			store.addPromoter(&mockPromoterHierarchy{
				ID:               childPromoterID,
				TenantID:         tenantID,
				Nickname:         "ChildPromoter",
				PolicyID:         "",
				ParentPromoterID: parentPromoterID,
				IsPromoter:       1,
			})

			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			teamCommissions := calculator.calculateTeamCommissions(tenantID, childPromoterID, orderAmount)

			// Verify all commissions are non-negative
			for _, tc := range teamCommissions {
				if tc.Amount.LessThan(decimal.Zero) {
					return false
				}
			}

			return true
		},
		gen.IntRange(0, 1000000), // order amount in cents (including 0)
		gen.IntRange(0, 100),     // team rate percentage (including 0)
	))

	// Property 6: Circular hierarchy is handled (no infinite loop)
	properties.Property("circular hierarchy does not cause infinite loop", prop.ForAll(
		func(orderAmountCents int) bool {
			tenantID := "tenant_test"
			promoter1ID := "promoter_1"
			promoter2ID := "promoter_2"
			promoter3ID := "promoter_3"
			policyID := "test_policy"

			store := newMockTeamCommissionStore()
			calculator := newMockTeamCommissionCalculator(store)

			// Setup: Create policy
			store.addPolicy(&mockCommissionPolicy{
				ID:           policyID,
				TenantID:     tenantID,
				Name:         "测试政策",
				Level1Rate:   decimal.NewFromInt(10),
				Level2Rate:   decimal.NewFromInt(5),
				TeamRate:     decimal.NewFromInt(5),
				DirectorRate: decimal.NewFromInt(2),
				IsDefault:    false,
				Status:       1,
			})

			// Setup: Create circular hierarchy: 1 -> 2 -> 3 -> 1
			store.addPromoter(&mockPromoterHierarchy{
				ID:               promoter1ID,
				TenantID:         tenantID,
				Nickname:         "Promoter1",
				PolicyID:         policyID,
				ParentPromoterID: promoter3ID, // Creates cycle
				IsPromoter:       1,
			})

			store.addPromoter(&mockPromoterHierarchy{
				ID:               promoter2ID,
				TenantID:         tenantID,
				Nickname:         "Promoter2",
				PolicyID:         policyID,
				ParentPromoterID: promoter1ID,
				IsPromoter:       1,
			})

			store.addPromoter(&mockPromoterHierarchy{
				ID:               promoter3ID,
				TenantID:         tenantID,
				Nickname:         "Promoter3",
				PolicyID:         policyID,
				ParentPromoterID: promoter2ID,
				IsPromoter:       1,
			})

			orderAmount := decimal.NewFromInt(int64(orderAmountCents)).Div(decimal.NewFromInt(100))

			// Action: This should not hang due to cycle detection
			teamCommissions := calculator.calculateTeamCommissions(tenantID, promoter1ID, orderAmount)

			// Verify: Should have at most 3 commissions (one per promoter in cycle)
			// and no duplicate promoter IDs
			seen := make(map[string]bool)
			for _, tc := range teamCommissions {
				if seen[tc.PromoterID] {
					return false // Duplicate means cycle wasn't properly handled
				}
				seen[tc.PromoterID] = true
			}

			return len(teamCommissions) <= 3
		},
		gen.IntRange(100, 1000000), // order amount in cents
	))

	properties.TestingRun(t)
}
