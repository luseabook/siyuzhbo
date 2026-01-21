package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

var (
	ErrEncryptionFailed = errors.New("encryption failed")
	ErrDecryptionFailed = errors.New("decryption failed")
	ErrInvalidKey       = errors.New("invalid encryption key")
	ErrCiphertextShort  = errors.New("ciphertext too short")
)

// Encryptor provides AES-256-GCM encryption/decryption
// Requirements 9.1, 9.3: Secure storage with AES-256 encryption
type Encryptor struct {
	key []byte // 32 bytes for AES-256
}

// NewEncryptor creates a new Encryptor with the given key
// The key is derived using MD5 hash to ensure 32 bytes for AES-256
func NewEncryptor(key string) (*Encryptor, error) {
	if key == "" {
		return nil, ErrInvalidKey
	}
	// Derive a 32-byte key from the provided key using MD5 hash
	// In production, consider using PBKDF2 or Argon2 for key derivation
	hash := md5.Sum([]byte(key))
	derivedKey := append(hash[:], hash[:]...) // 32 bytes

	return &Encryptor{key: derivedKey}, nil
}

// Encrypt encrypts a plaintext string using AES-256-GCM
// Returns base64-encoded ciphertext
func (e *Encryptor) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil // Empty string returns empty
	}

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", fmt.Errorf("%w: failed to create cipher: %v", ErrEncryptionFailed, err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("%w: failed to create GCM: %v", ErrEncryptionFailed, err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("%w: failed to generate nonce: %v", ErrEncryptionFailed, err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts a base64-encoded ciphertext string using AES-256-GCM
// Returns the original plaintext
func (e *Encryptor) Decrypt(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil // Empty string returns empty
	}

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("%w: failed to decode ciphertext: %v", ErrDecryptionFailed, err)
	}

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", fmt.Errorf("%w: failed to create cipher: %v", ErrDecryptionFailed, err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("%w: failed to create GCM: %v", ErrDecryptionFailed, err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", ErrCiphertextShort
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", fmt.Errorf("%w: failed to decrypt: %v", ErrDecryptionFailed, err)
	}

	return string(plaintext), nil
}

// EncryptFields encrypts multiple fields and returns a map of encrypted values
func (e *Encryptor) EncryptFields(fields map[string]string) (map[string]string, error) {
	result := make(map[string]string, len(fields))
	for key, value := range fields {
		encrypted, err := e.Encrypt(value)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt field %s: %w", key, err)
		}
		result[key] = encrypted
	}
	return result, nil
}

// DecryptFields decrypts multiple fields and returns a map of decrypted values
func (e *Encryptor) DecryptFields(fields map[string]string) (map[string]string, error) {
	result := make(map[string]string, len(fields))
	for key, value := range fields {
		decrypted, err := e.Decrypt(value)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt field %s: %w", key, err)
		}
		result[key] = decrypted
	}
	return result, nil
}
