package security

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 15: Password Hashing Security**
// **Validates: Requirements 13.3**
// For any stored password, it should be hashed with bcrypt and cost factor >= 12.
func TestPasswordHashingSecurity_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20 // Reduced due to bcrypt cost
	properties := gopter.NewProperties(parameters)

	hasher := NewPasswordHasher(nil)

	// Generator for valid passwords (8-72 characters)
	passwordGen := gen.RegexMatch(`[a-zA-Z0-9!@#$%^&*]{8,30}`)

	// Property: Hashed passwords can be verified
	properties.Property("hashed passwords can be verified", prop.ForAll(
		func(password string) bool {
			hash, err := hasher.HashPassword(password)
			if err != nil {
				return false
			}
			return hasher.VerifyPassword(password, hash) == nil
		},
		passwordGen,
	))

	// Property: Different passwords produce different hashes
	properties.Property("different passwords produce different hashes", prop.ForAll(
		func(password1, password2 string) bool {
			if password1 == password2 {
				return true // Skip if passwords are the same
			}
			hash1, _ := hasher.HashPassword(password1)
			hash2, _ := hasher.HashPassword(password2)
			return hash1 != hash2
		},
		passwordGen,
		passwordGen,
	))

	// Property: Same password produces different hashes (salt)
	properties.Property("same password produces different hashes due to salt", prop.ForAll(
		func(password string) bool {
			hash1, _ := hasher.HashPassword(password)
			hash2, _ := hasher.HashPassword(password)
			return hash1 != hash2
		},
		passwordGen,
	))

	// Property: Hash cost is at least 12
	properties.Property("hash cost is at least 12", prop.ForAll(
		func(password string) bool {
			hash, err := hasher.HashPassword(password)
			if err != nil {
				return false
			}
			cost, err := GetHashCost(hash)
			if err != nil {
				return false
			}
			return cost >= 12
		},
		passwordGen,
	))

	// Property: Hash is valid bcrypt format
	properties.Property("hash is valid bcrypt format", prop.ForAll(
		func(password string) bool {
			hash, err := hasher.HashPassword(password)
			if err != nil {
				return false
			}
			return IsValidBcryptHash(hash)
		},
		passwordGen,
	))

	// Property: Wrong password fails verification
	properties.Property("wrong password fails verification", prop.ForAll(
		func(password, wrongPassword string) bool {
			if password == wrongPassword {
				return true // Skip if passwords are the same
			}
			hash, _ := hasher.HashPassword(password)
			err := hasher.VerifyPassword(wrongPassword, hash)
			return err == ErrPasswordMismatch
		},
		passwordGen,
		passwordGen,
	))

	// Property: Short passwords are rejected
	properties.Property("short passwords are rejected", prop.ForAll(
		func(shortPassword string) bool {
			_, err := hasher.HashPassword(shortPassword)
			return err == ErrPasswordTooShort
		},
		gen.RegexMatch(`[a-zA-Z0-9]{1,7}`), // 1-7 characters
	))

	properties.TestingRun(t)
}

func TestNewPasswordHasher(t *testing.T) {
	// Test with default config
	hasher := NewPasswordHasher(nil)
	if hasher.GetCost() != 12 {
		t.Errorf("Default cost = %v, want 12", hasher.GetCost())
	}

	// Test with custom config
	customConfig := &PasswordConfig{
		MinLength: 10,
		MaxLength: 50,
		Cost:      14,
	}
	customHasher := NewPasswordHasher(customConfig)
	if customHasher.GetCost() != 14 {
		t.Errorf("Custom cost = %v, want 14", customHasher.GetCost())
	}

	// Test with low cost (should be upgraded to 12)
	lowCostConfig := &PasswordConfig{Cost: 4}
	lowCostHasher := NewPasswordHasher(lowCostConfig)
	if lowCostHasher.GetCost() != 12 {
		t.Errorf("Low cost should be upgraded to 12, got %v", lowCostHasher.GetCost())
	}
}

func TestHashPassword(t *testing.T) {
	hasher := NewPasswordHasher(nil)

	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{
			name:     "valid password",
			password: "validPassword123",
			wantErr:  nil,
		},
		{
			name:     "short password",
			password: "short",
			wantErr:  ErrPasswordTooShort,
		},
		{
			name:     "minimum length password",
			password: "12345678",
			wantErr:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := hasher.HashPassword(tt.password)
			if err != tt.wantErr {
				t.Errorf("HashPassword() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestVerifyPassword(t *testing.T) {
	hasher := NewPasswordHasher(nil)
	password := "testPassword123"
	hash, _ := hasher.HashPassword(password)

	tests := []struct {
		name     string
		password string
		hash     string
		wantErr  error
	}{
		{
			name:     "correct password",
			password: password,
			hash:     hash,
			wantErr:  nil,
		},
		{
			name:     "wrong password",
			password: "wrongPassword",
			hash:     hash,
			wantErr:  ErrPasswordMismatch,
		},
		{
			name:     "invalid hash",
			password: password,
			hash:     "invalid-hash",
			wantErr:  ErrInvalidHash,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := hasher.VerifyPassword(tt.password, tt.hash)
			if err != tt.wantErr {
				t.Errorf("VerifyPassword() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetHashCost(t *testing.T) {
	hasher := NewPasswordHasher(nil)
	hash, _ := hasher.HashPassword("testPassword123")

	cost, err := GetHashCost(hash)
	if err != nil {
		t.Fatalf("GetHashCost() error = %v", err)
	}
	if cost != 12 {
		t.Errorf("GetHashCost() = %v, want 12", cost)
	}
}

func TestIsValidBcryptHash(t *testing.T) {
	hasher := NewPasswordHasher(nil)
	validHash, _ := hasher.HashPassword("testPassword123")

	tests := []struct {
		name string
		hash string
		want bool
	}{
		{
			name: "valid bcrypt hash",
			hash: validHash,
			want: true,
		},
		{
			name: "invalid hash - too short",
			hash: "short",
			want: false,
		},
		{
			name: "invalid hash - wrong prefix",
			hash: "$1a$12$aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidBcryptHash(tt.hash); got != tt.want {
				t.Errorf("IsValidBcryptHash() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNeedsRehash(t *testing.T) {
	hasher := NewPasswordHasher(nil)

	// Hash with cost 12
	hash12, _ := hasher.HashPassword("testPassword123")
	if hasher.NeedsRehash(hash12) {
		t.Error("Hash with cost 12 should not need rehash")
	}

	// Hash with lower cost
	hash10, _ := HashPasswordWithCost("testPassword123", 10)
	if !hasher.NeedsRehash(hash10) {
		t.Error("Hash with cost 10 should need rehash")
	}
}

func TestVerifyPasswordSimple(t *testing.T) {
	hasher := NewPasswordHasher(nil)
	password := "testPassword123"
	hash, _ := hasher.HashPassword(password)

	if !VerifyPasswordSimple(password, hash) {
		t.Error("VerifyPasswordSimple should return true for correct password")
	}

	if VerifyPasswordSimple("wrongPassword", hash) {
		t.Error("VerifyPasswordSimple should return false for wrong password")
	}
}
