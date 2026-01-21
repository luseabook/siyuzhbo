package crypto

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: multi-merchant-payment, Property 14: Sensitive Data Encryption Round-Trip**
// **Validates: Requirements 9.1, 9.3, 9.5**
//
// Property 14: Sensitive Data Encryption Round-Trip
// *For any* merchant account configuration, encrypting then decrypting sensitive fields
// (api_key, private_key, certificate) SHALL produce the original values.
func TestEncryptionRoundTrip_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Create encryptor with a test key
	encryptor, err := NewEncryptor("test-encryption-key-for-property-testing")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	// Property: Encrypting then decrypting any string produces the original string
	properties.Property("encrypt then decrypt produces original value", prop.ForAll(
		func(plaintext string) bool {
			// Skip empty strings as they are handled specially
			if plaintext == "" {
				return true
			}

			encrypted, err := encryptor.Encrypt(plaintext)
			if err != nil {
				return false
			}

			decrypted, err := encryptor.Decrypt(encrypted)
			if err != nil {
				return false
			}

			return decrypted == plaintext
		},
		gen.AnyString(),
	))

	// Property: Encrypting the same value twice produces different ciphertexts (due to random nonce)
	properties.Property("same plaintext produces different ciphertexts", prop.ForAll(
		func(plaintext string) bool {
			// Skip empty strings
			if plaintext == "" {
				return true
			}

			encrypted1, err := encryptor.Encrypt(plaintext)
			if err != nil {
				return false
			}

			encrypted2, err := encryptor.Encrypt(plaintext)
			if err != nil {
				return false
			}

			// Ciphertexts should be different due to random nonce
			return encrypted1 != encrypted2
		},
		gen.AnyString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	// Property: Both different ciphertexts decrypt to the same original value
	properties.Property("different ciphertexts of same plaintext decrypt to same value", prop.ForAll(
		func(plaintext string) bool {
			if plaintext == "" {
				return true
			}

			encrypted1, err := encryptor.Encrypt(plaintext)
			if err != nil {
				return false
			}

			encrypted2, err := encryptor.Encrypt(plaintext)
			if err != nil {
				return false
			}

			decrypted1, err := encryptor.Decrypt(encrypted1)
			if err != nil {
				return false
			}

			decrypted2, err := encryptor.Decrypt(encrypted2)
			if err != nil {
				return false
			}

			return decrypted1 == decrypted2 && decrypted1 == plaintext
		},
		gen.AnyString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.TestingRun(t)
}

// Property test for API key encryption (simulating merchant account sensitive data)
func TestAPIKeyEncryption_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	encryptor, err := NewEncryptor("merchant-account-encryption-key")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	// Property: API key round-trip preserves the original key
	properties.Property("API key round-trip preserves original", prop.ForAll(
		func(apiKey string) bool {
			if apiKey == "" {
				return true
			}

			encrypted, err := encryptor.Encrypt(apiKey)
			if err != nil {
				return false
			}

			decrypted, err := encryptor.Decrypt(encrypted)
			if err != nil {
				return false
			}

			return decrypted == apiKey
		},
		// Generate API key-like strings (32 character hex strings)
		gen.SliceOfN(32, gen.Rune()).Map(func(runes []rune) string {
			return string(runes)
		}),
	))

	properties.TestingRun(t)
}

// Property test for certificate/private key encryption (longer content)
func TestCertificateEncryption_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	encryptor, err := NewEncryptor("certificate-encryption-key")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	// Property: Certificate/private key round-trip preserves the original content
	properties.Property("certificate round-trip preserves original", prop.ForAll(
		func(certContent string) bool {
			if certContent == "" {
				return true
			}

			encrypted, err := encryptor.Encrypt(certContent)
			if err != nil {
				return false
			}

			decrypted, err := encryptor.Decrypt(encrypted)
			if err != nil {
				return false
			}

			return decrypted == certContent
		},
		// Generate certificate-like content (longer strings with newlines)
		gen.SliceOfN(500, gen.AlphaNumChar()).Map(func(chars []rune) string {
			return string(chars)
		}),
	))

	properties.TestingRun(t)
}

// Property test for multiple fields encryption (simulating merchant account)
func TestMultipleFieldsEncryption_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	encryptor, err := NewEncryptor("multi-field-encryption-key")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	// Property: Multiple fields round-trip preserves all original values
	properties.Property("multiple fields round-trip preserves all values", prop.ForAll(
		func(apiKey, apiKeyV3, privateKey, certificate string) bool {
			fields := map[string]string{
				"api_key":     apiKey,
				"api_key_v3":  apiKeyV3,
				"private_key": privateKey,
				"certificate": certificate,
			}

			encrypted, err := encryptor.EncryptFields(fields)
			if err != nil {
				return false
			}

			decrypted, err := encryptor.DecryptFields(encrypted)
			if err != nil {
				return false
			}

			// Verify all fields match
			for key, originalValue := range fields {
				if decrypted[key] != originalValue {
					return false
				}
			}

			return true
		},
		gen.AnyString(),
		gen.AnyString(),
		gen.AnyString(),
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// Property test for empty string handling
func TestEmptyStringEncryption_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	encryptor, err := NewEncryptor("empty-string-test-key")
	if err != nil {
		t.Fatalf("Failed to create encryptor: %v", err)
	}

	// Property: Empty string encryption returns empty string
	properties.Property("empty string encrypts to empty string", prop.ForAll(
		func(_ int) bool {
			encrypted, err := encryptor.Encrypt("")
			if err != nil {
				return false
			}
			return encrypted == ""
		},
		gen.IntRange(0, 100),
	))

	// Property: Empty string decryption returns empty string
	properties.Property("empty string decrypts to empty string", prop.ForAll(
		func(_ int) bool {
			decrypted, err := encryptor.Decrypt("")
			if err != nil {
				return false
			}
			return decrypted == ""
		},
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}
