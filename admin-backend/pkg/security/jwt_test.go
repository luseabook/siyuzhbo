package security

import (
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 14: JWT Token Validation**
// **Validates: Requirements 13.1**
// For any API request with JWT token, the system should validate signature, expiry, and claims correctly.
func TestJWTTokenValidation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	config := JWTConfig{
		SecretKey:      "test-secret-key-for-testing-purposes",
		Issuer:         "test-issuer",
		Audience:       "test-audience",
		ExpiryDuration: 1 * time.Hour,
		AllowedSkew:    1 * time.Minute,
	}
	validator, _ := NewJWTValidator(config)

	// Generator for user IDs
	userIDGen := gen.RegexMatch(`user_[a-z0-9]{1,10}`)

	// Generator for tenant IDs
	tenantIDGen := gen.RegexMatch(`tenant_[a-z0-9]{1,10}`)

	// Generator for roles
	roleGen := gen.OneConstOf("admin", "operator", "user")

	// Property: Valid tokens can be validated
	properties.Property("valid tokens can be validated", prop.ForAll(
		func(userID, tenantID, role string) bool {
			claims := &JWTClaims{
				UserID:   userID,
				TenantID: tenantID,
				Role:     role,
			}
			token, err := validator.GenerateToken(claims)
			if err != nil {
				return false
			}
			validatedClaims, err := validator.ValidateToken(token)
			if err != nil {
				return false
			}
			return validatedClaims.UserID == userID &&
				validatedClaims.TenantID == tenantID &&
				validatedClaims.Role == role
		},
		userIDGen,
		tenantIDGen,
		roleGen,
	))

	// Property: Expired tokens are rejected
	properties.Property("expired tokens are rejected", prop.ForAll(
		func(userID string) bool {
			claims := &JWTClaims{
				UserID:    userID,
				ExpiresAt: time.Now().Add(-1 * time.Hour).Unix(), // Expired 1 hour ago
			}
			token, err := validator.GenerateToken(claims)
			if err != nil {
				return false
			}
			_, err = validator.ValidateToken(token)
			return err == ErrTokenExpired
		},
		userIDGen,
	))

	// Property: Tokens with invalid signature are rejected
	properties.Property("tokens with invalid signature are rejected", prop.ForAll(
		func(userID string) bool {
			claims := &JWTClaims{UserID: userID}
			token, err := validator.GenerateToken(claims)
			if err != nil {
				return false
			}
			// Tamper with the signature
			parts := strings.Split(token, ".")
			parts[2] = "invalid_signature"
			tamperedToken := strings.Join(parts, ".")
			_, err = validator.ValidateToken(tamperedToken)
			return err == ErrInvalidSignature
		},
		userIDGen,
	))

	// Property: Tokens with wrong issuer are rejected
	properties.Property("tokens with wrong issuer are rejected", prop.ForAll(
		func(userID string) bool {
			claims := &JWTClaims{
				UserID: userID,
				Issuer: "wrong-issuer",
			}
			token, err := validator.GenerateToken(claims)
			if err != nil {
				return false
			}
			_, err = validator.ValidateToken(token)
			return err == ErrInvalidIssuer
		},
		userIDGen,
	))

	// Property: Token claims are preserved after round-trip
	properties.Property("token claims are preserved after round-trip", prop.ForAll(
		func(userID, tenantID, role, scope string) bool {
			claims := &JWTClaims{
				UserID:   userID,
				TenantID: tenantID,
				Role:     role,
				Scope:    scope,
			}
			token, err := validator.GenerateToken(claims)
			if err != nil {
				return false
			}
			validatedClaims, err := validator.ValidateToken(token)
			if err != nil {
				return false
			}
			return validatedClaims.UserID == userID &&
				validatedClaims.TenantID == tenantID &&
				validatedClaims.Role == role &&
				validatedClaims.Scope == scope
		},
		userIDGen,
		tenantIDGen,
		roleGen,
		gen.RegexMatch(`[a-z:]{1,20}`),
	))

	// Property: Generated tokens have correct format (3 parts)
	properties.Property("generated tokens have correct format", prop.ForAll(
		func(userID string) bool {
			claims := &JWTClaims{UserID: userID}
			token, err := validator.GenerateToken(claims)
			if err != nil {
				return false
			}
			parts := strings.Split(token, ".")
			return len(parts) == 3
		},
		userIDGen,
	))

	// Property: Invalid token format is rejected
	properties.Property("invalid token format is rejected", prop.ForAll(
		func(invalidToken string) bool {
			_, err := validator.ValidateToken(invalidToken)
			return err != nil
		},
		gen.OneConstOf("invalid", "a.b", "a.b.c.d", "", "..."),
	))

	properties.TestingRun(t)
}

func TestNewJWTValidator(t *testing.T) {
	tests := []struct {
		name    string
		config  JWTConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: JWTConfig{
				SecretKey: "test-secret",
			},
			wantErr: false,
		},
		{
			name:    "missing secret key",
			config:  JWTConfig{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewJWTValidator(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewJWTValidator() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGenerateAndValidateToken(t *testing.T) {
	config := JWTConfig{
		SecretKey:      "test-secret-key",
		Issuer:         "test-issuer",
		Audience:       "test-audience",
		ExpiryDuration: 1 * time.Hour,
	}
	validator, _ := NewJWTValidator(config)

	claims := &JWTClaims{
		UserID:   "user123",
		TenantID: "tenant456",
		Role:     "admin",
	}

	token, err := validator.GenerateToken(claims)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	validatedClaims, err := validator.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}

	if validatedClaims.UserID != "user123" {
		t.Errorf("UserID = %v, want user123", validatedClaims.UserID)
	}
	if validatedClaims.TenantID != "tenant456" {
		t.Errorf("TenantID = %v, want tenant456", validatedClaims.TenantID)
	}
	if validatedClaims.Role != "admin" {
		t.Errorf("Role = %v, want admin", validatedClaims.Role)
	}
	if validatedClaims.Issuer != "test-issuer" {
		t.Errorf("Issuer = %v, want test-issuer", validatedClaims.Issuer)
	}
}

func TestExpiredToken(t *testing.T) {
	config := JWTConfig{
		SecretKey:   "test-secret-key",
		AllowedSkew: 0, // No skew allowed
	}
	validator, _ := NewJWTValidator(config)

	claims := &JWTClaims{
		UserID:    "user123",
		ExpiresAt: time.Now().Add(-1 * time.Hour).Unix(),
	}

	token, _ := validator.GenerateToken(claims)
	_, err := validator.ValidateToken(token)

	if err != ErrTokenExpired {
		t.Errorf("Expected ErrTokenExpired, got %v", err)
	}
}

func TestInvalidSignature(t *testing.T) {
	config := JWTConfig{SecretKey: "test-secret-key"}
	validator, _ := NewJWTValidator(config)

	claims := &JWTClaims{UserID: "user123"}
	token, _ := validator.GenerateToken(claims)

	// Tamper with payload
	parts := strings.Split(token, ".")
	parts[1] = "dGFtcGVyZWQ" // "tampered" in base64
	tamperedToken := strings.Join(parts, ".")

	_, err := validator.ValidateToken(tamperedToken)
	if err != ErrInvalidSignature {
		t.Errorf("Expected ErrInvalidSignature, got %v", err)
	}
}

func TestIsTokenExpired(t *testing.T) {
	tests := []struct {
		name   string
		claims *JWTClaims
		want   bool
	}{
		{
			name:   "expired token",
			claims: &JWTClaims{ExpiresAt: time.Now().Add(-1 * time.Hour).Unix()},
			want:   true,
		},
		{
			name:   "valid token",
			claims: &JWTClaims{ExpiresAt: time.Now().Add(1 * time.Hour).Unix()},
			want:   false,
		},
		{
			name:   "no expiry",
			claims: &JWTClaims{},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsTokenExpired(tt.claims); got != tt.want {
				t.Errorf("IsTokenExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetTokenRemainingValidity(t *testing.T) {
	// Token expiring in 1 hour
	claims := &JWTClaims{ExpiresAt: time.Now().Add(1 * time.Hour).Unix()}
	remaining := GetTokenRemainingValidity(claims)

	// Should be approximately 1 hour (allow 1 second tolerance)
	if remaining < 59*time.Minute || remaining > 61*time.Minute {
		t.Errorf("GetTokenRemainingValidity() = %v, want ~1h", remaining)
	}

	// Expired token
	expiredClaims := &JWTClaims{ExpiresAt: time.Now().Add(-1 * time.Hour).Unix()}
	expiredRemaining := GetTokenRemainingValidity(expiredClaims)
	if expiredRemaining != 0 {
		t.Errorf("GetTokenRemainingValidity() for expired token = %v, want 0", expiredRemaining)
	}
}

func TestTokenNotYetValid(t *testing.T) {
	config := JWTConfig{
		SecretKey:   "test-secret-key",
		AllowedSkew: 0,
	}
	validator, _ := NewJWTValidator(config)

	claims := &JWTClaims{
		UserID:    "user123",
		NotBefore: time.Now().Add(1 * time.Hour).Unix(),
		ExpiresAt: time.Now().Add(2 * time.Hour).Unix(),
	}

	token, _ := validator.GenerateToken(claims)
	_, err := validator.ValidateToken(token)

	if err != ErrTokenNotYetValid {
		t.Errorf("Expected ErrTokenNotYetValid, got %v", err)
	}
}
