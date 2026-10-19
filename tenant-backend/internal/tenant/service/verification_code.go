package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"time"

	"live-commerce-tenant/pkg/redis"
)

// Errors returned by the verification code flow.
var (
	ErrCodeMismatch = errors.New("verification code is incorrect or expired")
	ErrSMSNotReady  = errors.New("SMS service is not configured")
)

const (
	verificationCodeTTL      = 5 * time.Minute
	verificationCodeCooldown = 60 * time.Second
	verificationKeyPrefix    = "auth:verify:"
	verificationLimitPrefix  = "auth:verify:limit:"
)

// VerificationCodeStore issues and validates one-time SMS verification codes.
// Codes live in Redis so they expire automatically and are shared across
// processes; nothing is kept in memory.
type VerificationCodeStore struct {
	client *redis.Client
}

// NewVerificationCodeStore creates a code store backed by Redis.
func NewVerificationCodeStore(client *redis.Client) *VerificationCodeStore {
	return &VerificationCodeStore{client: client}
}

func (s *VerificationCodeStore) codeKey(tenantID, phone string) string {
	return verificationKeyPrefix + tenantID + ":" + phone
}

func (s *VerificationCodeStore) limitKey(tenantID, phone string) string {
	return verificationLimitPrefix + tenantID + ":" + phone
}

// Issue generates a six-digit code and stores it for five minutes. A second
// request inside the cooldown window is rejected instead of overwriting the
// first code.
func (s *VerificationCodeStore) Issue(ctx context.Context, tenantID, phone string) (string, error) {
	if s == nil || s.client == nil {
		return "", ErrSMSNotReady
	}

	allowed, err := s.client.SetNX(ctx, s.limitKey(tenantID, phone), "1", verificationCodeCooldown)
	if err != nil {
		return "", fmt.Errorf("failed to check verification code cooldown: %w", err)
	}
	if !allowed {
		return "", errors.New("please wait before requesting another code")
	}

	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("failed to generate verification code: %w", err)
	}
	code := fmt.Sprintf("%06d", n.Int64())

	if err := s.client.Set(ctx, s.codeKey(tenantID, phone), code, verificationCodeTTL); err != nil {
		return "", fmt.Errorf("failed to store verification code: %w", err)
	}
	return code, nil
}

// Discard removes a code that could not be delivered.
func (s *VerificationCodeStore) Discard(ctx context.Context, tenantID, phone string) {
	if s == nil || s.client == nil {
		return
	}
	_ = s.client.Delete(ctx, s.codeKey(tenantID, phone))
}

// Verify validates a submitted code in constant time and consumes it on success.
func (s *VerificationCodeStore) Verify(ctx context.Context, tenantID, phone, code string) error {
	if s == nil || s.client == nil {
		return ErrSMSNotReady
	}

	stored, err := s.client.Get(ctx, s.codeKey(tenantID, phone))
	if err != nil || stored == "" {
		return ErrCodeMismatch
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(code)) != 1 {
		return ErrCodeMismatch
	}

	_ = s.client.Delete(ctx, s.codeKey(tenantID, phone))
	return nil
}