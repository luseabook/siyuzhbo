// Package security provides password hashing utilities using bcrypt.
// Validates: Requirements 13.3
package security

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// Password hashing errors
var (
	ErrPasswordTooShort   = errors.New("password must be at least 8 characters")
	ErrPasswordTooLong    = errors.New("password must be at most 72 characters")
	ErrPasswordMismatch   = errors.New("password does not match")
	ErrInvalidHash        = errors.New("invalid password hash")
)

// PasswordConfig holds password hashing configuration
type PasswordConfig struct {
	MinLength int // Minimum password length
	MaxLength int // Maximum password length (bcrypt limit is 72)
	Cost      int // bcrypt cost factor
}

// DefaultPasswordConfig returns default password configuration
// Validates: Requirements 13.3 - bcrypt with cost factor 12
var DefaultPasswordConfig = PasswordConfig{
	MinLength: 8,
	MaxLength: 72,
	Cost:      12, // Cost factor 12 as per requirements
}

// PasswordHasher handles password hashing and verification
type PasswordHasher struct {
	config PasswordConfig
}

// NewPasswordHasher creates a new password hasher
func NewPasswordHasher(config *PasswordConfig) *PasswordHasher {
	if config == nil {
		config = &DefaultPasswordConfig
	}
	// Ensure cost is at least 12
	if config.Cost < 12 {
		config.Cost = 12
	}
	return &PasswordHasher{config: *config}
}

// HashPassword hashes a password using bcrypt
// Validates: Requirements 13.3 - hash using bcrypt with cost factor 12
func (h *PasswordHasher) HashPassword(password string) (string, error) {
	// Validate password length
	if err := h.validatePasswordLength(password); err != nil {
		return "", err
	}

	// Hash password with bcrypt
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.config.Cost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// VerifyPassword verifies a password against a hash
func (h *PasswordHasher) VerifyPassword(password, hash string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		if err == bcrypt.ErrMismatchedHashAndPassword {
			return ErrPasswordMismatch
		}
		return ErrInvalidHash
	}
	return nil
}

// validatePasswordLength validates password length
func (h *PasswordHasher) validatePasswordLength(password string) error {
	if len(password) < h.config.MinLength {
		return ErrPasswordTooShort
	}
	if len(password) > h.config.MaxLength {
		return ErrPasswordTooLong
	}
	return nil
}

// GetCost returns the cost factor used for hashing
func (h *PasswordHasher) GetCost() int {
	return h.config.Cost
}

// GetHashCost extracts the cost factor from a bcrypt hash
func GetHashCost(hash string) (int, error) {
	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		return 0, ErrInvalidHash
	}
	return cost, nil
}

// IsValidBcryptHash checks if a string is a valid bcrypt hash
func IsValidBcryptHash(hash string) bool {
	// bcrypt hashes start with $2a$, $2b$, or $2y$
	if len(hash) < 60 {
		return false
	}
	prefix := hash[:4]
	return prefix == "$2a$" || prefix == "$2b$" || prefix == "$2y$"
}

// NeedsRehash checks if a hash needs to be rehashed with a higher cost
func (h *PasswordHasher) NeedsRehash(hash string) bool {
	cost, err := GetHashCost(hash)
	if err != nil {
		return true
	}
	return cost < h.config.Cost
}

// HashPasswordWithCost hashes a password with a specific cost factor
func HashPasswordWithCost(password string, cost int) (string, error) {
	if cost < bcrypt.MinCost {
		cost = bcrypt.MinCost
	}
	if cost > bcrypt.MaxCost {
		cost = bcrypt.MaxCost
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPasswordSimple is a simple password verification function
func VerifyPasswordSimple(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
