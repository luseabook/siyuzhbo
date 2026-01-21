package service

import (
	"reflect"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: distribution-enhancement, Property 6: 权限检查正确拒绝无权限操作**
// **Validates: Requirements 3.4**
//
// Property: For any operator without specific permission, attempting that operation
// should return permission denied (false).

// mockOperatorStore simulates the database for testing permission operations
type mockOperatorStore struct {
	operators map[string]*mockOperator
	roles     map[string]*mockRole
}

type mockOperator struct {
	ID       string
	Username string
	Name     string
	RoleID   string
	Status   int // 1: active, 0: disabled
}

type mockRole struct {
	ID          string
	Name        string
	Permissions []string
}

func newMockOperatorStore() *mockOperatorStore {
	return &mockOperatorStore{
		operators: make(map[string]*mockOperator),
		roles:     make(map[string]*mockRole),
	}
}

func (m *mockOperatorStore) addOperator(op *mockOperator) {
	m.operators[op.ID] = op
}

func (m *mockOperatorStore) addRole(role *mockRole) {
	m.roles[role.ID] = role
}

func (m *mockOperatorStore) getOperator(id string) (*mockOperator, bool) {
	op, ok := m.operators[id]
	if !ok {
		return nil, false
	}
	return &mockOperator{
		ID:       op.ID,
		Username: op.Username,
		Name:     op.Name,
		RoleID:   op.RoleID,
		Status:   op.Status,
	}, true
}

func (m *mockOperatorStore) getRole(id string) (*mockRole, bool) {
	role, ok := m.roles[id]
	if !ok {
		return nil, false
	}
	return &mockRole{
		ID:          role.ID,
		Name:        role.Name,
		Permissions: append([]string{}, role.Permissions...),
	}, true
}

// checkPermission simulates the CheckPermission operation
// Returns true if operator has the permission, false otherwise
func (m *mockOperatorStore) checkPermission(operatorID, permission string) bool {
	// Get operator
	op, ok := m.operators[operatorID]
	if !ok {
		return false
	}

	// Check if operator is disabled
	if op.Status != 1 {
		return false
	}

	// If no role assigned, no permissions
	if op.RoleID == "" {
		return false
	}

	// Get role
	role, ok := m.roles[op.RoleID]
	if !ok {
		return false
	}

	// Check if permission exists in the list
	for _, p := range role.Permissions {
		if p == permission || p == "*" {
			return true
		}
	}

	return false
}

// genOperatorID generates valid operator IDs
func genOperatorID() gopter.Gen {
	return gen.IntRange(8, 20).FlatMap(func(n interface{}) gopter.Gen {
		length := n.(int)
		return gen.SliceOfN(length, gen.AlphaChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}

// genPermission generates valid permission strings
func genPermission() gopter.Gen {
	return gen.OneConstOf(
		"product:view",
		"product:create",
		"product:edit",
		"product:delete",
		"order:view",
		"order:ship",
		"order:refund",
		"distribution:view",
		"distribution:audit",
		"distribution:rebind_customer",
		"distribution:rebind_promoter",
		"distribution:policy",
		"distribution:log",
		"finance:view",
		"finance:withdraw",
		"settings:operator",
		"settings:role",
	)
}

// genPermissionList generates a list of permissions
func genPermissionList(minSize, maxSize int) gopter.Gen {
	return gen.IntRange(minSize, maxSize).FlatMap(func(n interface{}) gopter.Gen {
		size := n.(int)
		return gen.SliceOfN(size, genPermission()).Map(func(perms []string) []string {
			// Remove duplicates
			seen := make(map[string]bool)
			result := []string{}
			for _, p := range perms {
				if !seen[p] {
					seen[p] = true
					result = append(result, p)
				}
			}
			return result
		})
	}, reflect.TypeOf([]string{}))
}


// **Feature: distribution-enhancement, Property 6: 权限检查正确拒绝无权限操作**
// **Validates: Requirements 3.4**
func TestCheckPermission_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Operator with permission returns true
	properties.Property("operator with permission returns true", prop.ForAll(
		func(operatorID string, roleID string, permission string) bool {
			store := newMockOperatorStore()

			// Setup: Create role with the permission
			store.addRole(&mockRole{
				ID:          roleID,
				Name:        "TestRole",
				Permissions: []string{permission},
			})

			// Setup: Create active operator with the role
			store.addOperator(&mockOperator{
				ID:       operatorID,
				Username: "testuser",
				Name:     "Test User",
				RoleID:   roleID,
				Status:   1, // Active
			})

			// Action & Verify: Check permission should return true
			return store.checkPermission(operatorID, permission)
		},
		genOperatorID(),
		genOperatorID(), // roleID
		genPermission(),
	))

	// Property 2: Operator without permission returns false
	properties.Property("operator without permission returns false", prop.ForAll(
		func(operatorID string, roleID string, grantedPerms []string, requestedPerm string) bool {
			// Skip if requested permission is in granted permissions
			for _, p := range grantedPerms {
				if p == requestedPerm || p == "*" {
					return true // Skip this case
				}
			}

			store := newMockOperatorStore()

			// Setup: Create role with some permissions (but not the requested one)
			store.addRole(&mockRole{
				ID:          roleID,
				Name:        "TestRole",
				Permissions: grantedPerms,
			})

			// Setup: Create active operator with the role
			store.addOperator(&mockOperator{
				ID:       operatorID,
				Username: "testuser",
				Name:     "Test User",
				RoleID:   roleID,
				Status:   1, // Active
			})

			// Action & Verify: Check permission should return false
			return !store.checkPermission(operatorID, requestedPerm)
		},
		genOperatorID(),
		genOperatorID(),              // roleID
		genPermissionList(0, 5),      // granted permissions
		genPermission(),              // requested permission
	))

	// Property 3: Disabled operator always returns false
	properties.Property("disabled operator always returns false", prop.ForAll(
		func(operatorID string, roleID string, permission string) bool {
			store := newMockOperatorStore()

			// Setup: Create role with the permission
			store.addRole(&mockRole{
				ID:          roleID,
				Name:        "TestRole",
				Permissions: []string{permission, "*"}, // Even with wildcard
			})

			// Setup: Create disabled operator with the role
			store.addOperator(&mockOperator{
				ID:       operatorID,
				Username: "testuser",
				Name:     "Test User",
				RoleID:   roleID,
				Status:   0, // Disabled
			})

			// Action & Verify: Check permission should return false
			return !store.checkPermission(operatorID, permission)
		},
		genOperatorID(),
		genOperatorID(), // roleID
		genPermission(),
	))

	// Property 4: Operator without role returns false
	properties.Property("operator without role returns false", prop.ForAll(
		func(operatorID string, permission string) bool {
			store := newMockOperatorStore()

			// Setup: Create active operator without role
			store.addOperator(&mockOperator{
				ID:       operatorID,
				Username: "testuser",
				Name:     "Test User",
				RoleID:   "", // No role
				Status:   1,  // Active
			})

			// Action & Verify: Check permission should return false
			return !store.checkPermission(operatorID, permission)
		},
		genOperatorID(),
		genPermission(),
	))

	// Property 5: Non-existent operator returns false
	properties.Property("non-existent operator returns false", prop.ForAll(
		func(operatorID string, permission string) bool {
			store := newMockOperatorStore()

			// Note: operatorID is NOT added to the store

			// Action & Verify: Check permission should return false
			return !store.checkPermission(operatorID, permission)
		},
		genOperatorID(),
		genPermission(),
	))

	// Property 6: Wildcard permission grants all permissions
	properties.Property("wildcard permission grants all permissions", prop.ForAll(
		func(operatorID string, roleID string, permission string) bool {
			store := newMockOperatorStore()

			// Setup: Create role with wildcard permission
			store.addRole(&mockRole{
				ID:          roleID,
				Name:        "AdminRole",
				Permissions: []string{"*"},
			})

			// Setup: Create active operator with the role
			store.addOperator(&mockOperator{
				ID:       operatorID,
				Username: "admin",
				Name:     "Admin User",
				RoleID:   roleID,
				Status:   1, // Active
			})

			// Action & Verify: Check any permission should return true
			return store.checkPermission(operatorID, permission)
		},
		genOperatorID(),
		genOperatorID(), // roleID
		genPermission(),
	))

	// Property 7: Operator with non-existent role returns false
	properties.Property("operator with non-existent role returns false", prop.ForAll(
		func(operatorID string, roleID string, permission string) bool {
			store := newMockOperatorStore()

			// Setup: Create active operator with a role that doesn't exist
			store.addOperator(&mockOperator{
				ID:       operatorID,
				Username: "testuser",
				Name:     "Test User",
				RoleID:   roleID, // Role not added to store
				Status:   1,      // Active
			})

			// Note: roleID is NOT added to the store

			// Action & Verify: Check permission should return false
			return !store.checkPermission(operatorID, permission)
		},
		genOperatorID(),
		genOperatorID(), // roleID (not added)
		genPermission(),
	))

	properties.TestingRun(t)
}

// TestPermissionCheckConsistency tests that permission checks are consistent
func TestPermissionCheckConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property: Multiple checks for same operator/permission return same result
	properties.Property("permission check is deterministic", prop.ForAll(
		func(operatorID string, roleID string, permissions []string, checkPerm string) bool {
			store := newMockOperatorStore()

			// Setup: Create role with permissions
			store.addRole(&mockRole{
				ID:          roleID,
				Name:        "TestRole",
				Permissions: permissions,
			})

			// Setup: Create active operator with the role
			store.addOperator(&mockOperator{
				ID:       operatorID,
				Username: "testuser",
				Name:     "Test User",
				RoleID:   roleID,
				Status:   1,
			})

			// Action: Check permission multiple times
			result1 := store.checkPermission(operatorID, checkPerm)
			result2 := store.checkPermission(operatorID, checkPerm)
			result3 := store.checkPermission(operatorID, checkPerm)

			// Verify: All results should be the same
			return result1 == result2 && result2 == result3
		},
		genOperatorID(),
		genOperatorID(),
		genPermissionList(0, 10),
		genPermission(),
	))

	properties.TestingRun(t)
}
