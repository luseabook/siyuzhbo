// Package security provides JWT token validation and security utilities.
// Validates: Requirements 13.1
package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// JWT errors
var (
	ErrInvalidToken       = errors.New("invalid token format")
	ErrTokenExpired       = errors.New("token has expired")
	ErrInvalidSignature   = errors.New("invalid token signature")
	ErrInvalidClaims      = errors.New("invalid token claims")
	ErrMissingClaim       = errors.New("missing required claim")
	ErrInvalidIssuer      = errors.New("invalid token issuer")
	ErrInvalidAudience    = errors.New("invalid token audience")
	ErrTokenNotYetValid   = errors.New("token not yet valid")
)

// JWTConfig holds JWT configuration
type JWTConfig struct {
	SecretKey       string        // Secret key for signing
	Issuer          string        // Expected issuer
	Audience        string        // Expected audience
	ExpiryDuration  time.Duration // Token expiry duration
	RefreshDuration time.Duration // Refresh token expiry duration
	AllowedSkew     time.Duration // Allowed clock skew
}

// DefaultJWTConfig returns default JWT configuration
var DefaultJWTConfig = JWTConfig{
	ExpiryDuration:  24 * time.Hour,
	RefreshDuration: 7 * 24 * time.Hour,
	AllowedSkew:     1 * time.Minute,
}

// JWTHeader represents JWT header
type JWTHeader struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
}

// JWTClaims represents JWT claims
// Validates: Requirements 13.1 - validate claims
type JWTClaims struct {
	// Standard claims
	Issuer    string `json:"iss,omitempty"` // Issuer
	Subject   string `json:"sub,omitempty"` // Subject (user ID)
	Audience  string `json:"aud,omitempty"` // Audience
	ExpiresAt int64  `json:"exp,omitempty"` // Expiration time
	NotBefore int64  `json:"nbf,omitempty"` // Not before
	IssuedAt  int64  `json:"iat,omitempty"` // Issued at

	// Custom claims
	UserID   string `json:"user_id,omitempty"`
	TenantID string `json:"tenant_id,omitempty"`
	Role     string `json:"role,omitempty"`
	Scope    string `json:"scope,omitempty"`
}

// JWTValidator validates JWT tokens
type JWTValidator struct {
	config JWTConfig
}

// NewJWTValidator creates a new JWT validator
func NewJWTValidator(config JWTConfig) (*JWTValidator, error) {
	if config.SecretKey == "" {
		return nil, errors.New("secret key is required")
	}
	return &JWTValidator{config: config}, nil
}

// ValidateToken validates a JWT token and returns the claims
// Validates: Requirements 13.1 - validate signature, expiry, and claims
func (v *JWTValidator) ValidateToken(tokenString string) (*JWTClaims, error) {
	// Split token into parts
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerPart := parts[0]
	payloadPart := parts[1]
	signaturePart := parts[2]

	// Verify signature
	if err := v.verifySignature(headerPart, payloadPart, signaturePart); err != nil {
		return nil, err
	}

	// Decode and validate header
	header, err := v.decodeHeader(headerPart)
	if err != nil {
		return nil, err
	}
	if header.Algorithm != "HS256" {
		return nil, fmt.Errorf("unsupported algorithm: %s", header.Algorithm)
	}

	// Decode claims
	claims, err := v.decodeClaims(payloadPart)
	if err != nil {
		return nil, err
	}

	// Validate claims
	if err := v.validateClaims(claims); err != nil {
		return nil, err
	}

	return claims, nil
}

// verifySignature verifies the JWT signature
// Validates: Requirements 13.1 - validate signature
func (v *JWTValidator) verifySignature(header, payload, signature string) error {
	// Calculate expected signature
	message := header + "." + payload
	expectedSignature := v.calculateSignature(message)

	// Decode provided signature
	providedSignature, err := base64URLDecode(signature)
	if err != nil {
		return ErrInvalidSignature
	}

	// Compare signatures using constant-time comparison
	if !hmac.Equal([]byte(expectedSignature), providedSignature) {
		return ErrInvalidSignature
	}

	return nil
}

// calculateSignature calculates HMAC-SHA256 signature
func (v *JWTValidator) calculateSignature(message string) string {
	h := hmac.New(sha256.New, []byte(v.config.SecretKey))
	h.Write([]byte(message))
	return string(h.Sum(nil))
}

// decodeHeader decodes the JWT header
func (v *JWTValidator) decodeHeader(headerPart string) (*JWTHeader, error) {
	headerBytes, err := base64URLDecode(headerPart)
	if err != nil {
		return nil, ErrInvalidToken
	}

	var header JWTHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, ErrInvalidToken
	}

	return &header, nil
}

// decodeClaims decodes the JWT claims
func (v *JWTValidator) decodeClaims(payloadPart string) (*JWTClaims, error) {
	payloadBytes, err := base64URLDecode(payloadPart)
	if err != nil {
		return nil, ErrInvalidClaims
	}

	var claims JWTClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrInvalidClaims
	}

	return &claims, nil
}

// validateClaims validates the JWT claims
// Validates: Requirements 13.1 - validate expiry and claims
func (v *JWTValidator) validateClaims(claims *JWTClaims) error {
	now := time.Now().Unix()

	// Validate expiration
	if claims.ExpiresAt > 0 {
		// Allow for clock skew
		expiryWithSkew := claims.ExpiresAt + int64(v.config.AllowedSkew.Seconds())
		if now > expiryWithSkew {
			return ErrTokenExpired
		}
	}

	// Validate not before
	if claims.NotBefore > 0 {
		// Allow for clock skew
		nbfWithSkew := claims.NotBefore - int64(v.config.AllowedSkew.Seconds())
		if now < nbfWithSkew {
			return ErrTokenNotYetValid
		}
	}

	// Validate issuer if configured
	if v.config.Issuer != "" && claims.Issuer != v.config.Issuer {
		return ErrInvalidIssuer
	}

	// Validate audience if configured
	if v.config.Audience != "" && claims.Audience != v.config.Audience {
		return ErrInvalidAudience
	}

	return nil
}

// GenerateToken generates a new JWT token
func (v *JWTValidator) GenerateToken(claims *JWTClaims) (string, error) {
	// Set standard claims if not set
	now := time.Now()
	if claims.IssuedAt == 0 {
		claims.IssuedAt = now.Unix()
	}
	if claims.ExpiresAt == 0 {
		claims.ExpiresAt = now.Add(v.config.ExpiryDuration).Unix()
	}
	if claims.Issuer == "" && v.config.Issuer != "" {
		claims.Issuer = v.config.Issuer
	}
	if claims.Audience == "" && v.config.Audience != "" {
		claims.Audience = v.config.Audience
	}

	// Create header
	header := JWTHeader{
		Algorithm: "HS256",
		Type:      "JWT",
	}

	// Encode header
	headerBytes, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	headerPart := base64URLEncode(headerBytes)

	// Encode claims
	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payloadPart := base64URLEncode(claimsBytes)

	// Calculate signature
	message := headerPart + "." + payloadPart
	signature := v.calculateSignature(message)
	signaturePart := base64URLEncode([]byte(signature))

	return headerPart + "." + payloadPart + "." + signaturePart, nil
}

// IsTokenExpired checks if a token is expired
func IsTokenExpired(claims *JWTClaims) bool {
	if claims.ExpiresAt == 0 {
		return false
	}
	return time.Now().Unix() > claims.ExpiresAt
}

// GetTokenRemainingValidity returns the remaining validity of a token
func GetTokenRemainingValidity(claims *JWTClaims) time.Duration {
	if claims.ExpiresAt == 0 {
		return 0
	}
	remaining := time.Until(time.Unix(claims.ExpiresAt, 0))
	if remaining < 0 {
		return 0
	}
	return remaining
}

// base64URLEncode encodes data using base64 URL encoding
func base64URLEncode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// base64URLDecode decodes base64 URL encoded data
func base64URLDecode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}
