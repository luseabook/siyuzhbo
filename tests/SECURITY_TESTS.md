# Security Test Suite

This directory contains tests to verify security fixes are working correctly.

## Running Security Tests

### 1. Test Schema Validation

```bash
cd tenant-backend
go test ./pkg/database -v -run TestValidateSchemaName
```

Expected output:
```
=== RUN   TestValidateSchemaName
--- PASS: TestValidateSchemaName (0.00s)
```

### 2. Test Environment Variable Loading

```bash
# Test migration tool requires DB_PASSWORD
cd tenant-backend
unset DB_PASSWORD
go run cmd/migrate/main.go
# Expected: "DB_PASSWORD environment variable is required"

# Test with password set
export DB_PASSWORD=test_password
export DB_HOST=localhost
go run cmd/migrate/main.go
# Expected: Attempts to connect (will fail if DB not running, but validates env vars work)
```

### 3. Check for Remaining Secrets

```bash
# Run from project root
./scripts/check_secrets.sh
```

### 4. Verify .gitignore

```bash
# Ensure .env is ignored
git check-ignore .env
# Expected: .env

# Ensure .env is not tracked
git ls-files | grep "^\.env$"
# Expected: (no output)
```

## Test Cases

### Schema Validation Tests

Create `tenant-backend/pkg/database/schema_validator_test.go`:

```go
package database

import (
    "testing"
)

func TestValidateSchemaName(t *testing.T) {
    tests := []struct {
        name      string
        schema    string
        wantError bool
    }{
        {"Valid tenant schema", "tenant_123", false},
        {"Valid tenant schema with long ID", "tenant_123456789", false},
        {"Invalid - no prefix", "123", true},
        {"Invalid - wrong prefix", "schema_123", true},
        {"Invalid - SQL injection attempt", "tenant_123; DROP TABLE users; --", true},
        {"Invalid - contains letters", "tenant_abc", true},
        {"Invalid - empty", "", true},
        {"Invalid - too long", "tenant_" + string(make([]byte, 50)), true},
        {"Invalid - public schema", "public", true},
        {"Invalid - information_schema", "information_schema", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateSchemaName(tt.schema)
            if (err != nil) != tt.wantError {
                t.Errorf("ValidateSchemaName(%q) error = %v, wantError %v", tt.schema, err, tt.wantError)
            }
        })
    }
}

func TestValidateTenantID(t *testing.T) {
    tests := []struct {
        name      string
        tenantID  string
        wantError bool
    }{
        {"Valid UUID", "69947e17-bf10-cf53-de12-a6082a1fe610", false},
        {"Valid alphanumeric", "tenant123", false},
        {"Valid with underscore", "tenant_123", false},
        {"Valid with hyphen", "tenant-123", false},
        {"Invalid - SQL injection", "'; DROP TABLE users; --", true},
        {"Invalid - special chars", "tenant@123", true},
        {"Invalid - spaces", "tenant 123", true},
        {"Invalid - empty", "", true},
        {"Invalid - too long", string(make([]byte, 40)), true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateTenantID(tt.tenantID)
            if (err != nil) != tt.wantError {
                t.Errorf("ValidateTenantID(%q) error = %v, wantError %v", tt.tenantID, err, tt.wantError)
            }
        })
    }
}
```

### Integration Tests

Create `tenant-backend/internal/tenant/service/distribution_service_test.go`:

```go
package service

import (
    "context"
    "testing"
)

func TestGetSettings_SQLInjectionPrevention(t *testing.T) {
    // This test verifies SQL injection is prevented
    service := &DistributionService{}

    maliciousTenantIDs := []string{
        "'; DROP TABLE users; --",
        "1 OR 1=1",
        "tenant_123; DELETE FROM system_configs",
        "../../../etc/passwd",
    }

    for _, tenantID := range maliciousTenantIDs {
        _, err := service.GetSettings(context.Background(), tenantID)
        if err == nil {
            t.Errorf("Expected error for malicious tenant ID: %s", tenantID)
        }
    }
}
```

## Manual Security Verification

### 1. Verify No Secrets in Git History

```bash
# Check current files for common credential shapes
git grep -I -E "LTAI[0-9A-Za-z]{16,}|postgres(ql)?://[^:@[:space:]]+:[^@[:space:]]+@" -- '*.go' '*.js' '*.ts' '*.yml' '*.yaml' '*.md' || echo "✓ No obvious credentials"

# Check git history (WARNING: This may take time)
git log -p | grep -E "LTAI[0-9A-Za-z]{16,}|postgres(ql)?://[^:@[:space:]]+:[^@[:space:]]+@" && echo "⚠ Found possible secrets in history - consider history cleanup"
```

### 2. Verify Environment Variable Usage

```bash
# Check migration tool
grep -n "os.Getenv" tenant-backend/cmd/migrate/main.go
# Expected: Should see DB_PASSWORD, DB_HOST, etc.

# Check no hardcoded DSN with password
grep -nE "postgres(ql)?://[^:@[:space:]]+:[^@[:space:]]+@" tenant-backend/cmd/migrate/main.go
# Expected: (no output)
```

### 3. Verify Schema Validation

```bash
# Check services use validation
grep -r "ValidateSchemaName\|GetSafeSchemaName" tenant-backend/internal/tenant/service/
# Expected: Multiple matches in distribution_service.go, diy_service.go

grep -r "validateTenantID" admin-backend/internal/admin/service/
# Expected: Matches in traffic_auto_sync_service.go
```

## Security Regression Tests

Add these to your CI/CD pipeline:

```yaml
# .github/workflows/security.yml
name: Security Checks

on: [push, pull_request]

jobs:
  security:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Check for secrets
        run: |
          ! git grep -I -E "LTAI[0-9A-Za-z]{16,}|postgres(ql)?://[^:@[:space:]]+:[^@[:space:]]+@" -- '*.go' '*.js' '*.ts' '*.yml' '*.yaml' '*.md'

      - name: Run Go security tests
        run: |
          cd tenant-backend
          go test ./pkg/database -v
          go test ./internal/tenant/service -v

      - name: Check dependencies
        run: |
          cd tenant-backend
          go list -json -m all | nancy sleuth
```

## Expected Test Results

All tests should pass:
- ✓ Schema validation rejects malicious input
- ✓ Tenant ID validation rejects SQL injection attempts
- ✓ No hardcoded credentials in code files
- ✓ Environment variables properly loaded
- ✓ .env file properly ignored by git

## Troubleshooting

### Test fails: "DB_PASSWORD environment variable is required"
**Solution:** This is expected behavior. The fix is working correctly.

### Test fails: Schema validation not found
**Solution:** Ensure `tenant-backend/pkg/database/schema_validator.go` exists and is compiled.

### Test fails: Import cycle
**Solution:** Ensure validation functions are in the `database` package, not in service packages.
