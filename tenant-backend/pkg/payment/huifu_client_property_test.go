package payment

import (
	"regexp"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: payment-risk-control-optimization, Property 4: 请求流水号格式正确性**
// **Validates: Requirements 3.1, 3.2, 3.3**
//
// Property 4: 请求流水号格式正确性
// *For any* 调用 GenerateReqSeqID()：
// - 结果前 14 位是有效的日期时间格式（yyyyMMddHHmmss）
// - 结果包含字母数字混合的随机部分
// - 结果总长度不超过 32 个字符
func TestReqSeqIDFormat_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: ReqSeqID length is exactly 20 characters and never exceeds 32
	properties.Property("req_seq_id length is 20 and does not exceed 32 characters", prop.ForAll(
		func(_ int) bool {
			seqID := GenerateReqSeqID()
			return len(seqID) == 20 && len(seqID) <= 32
		},
		gen.IntRange(0, 100), // dummy generator to run 100 times
	))

	// Property: First 14 characters are valid datetime format (yyyyMMddHHmmss)
	properties.Property("first 14 characters are valid datetime format", prop.ForAll(
		func(_ int) bool {
			seqID := GenerateReqSeqID()
			if len(seqID) < 14 {
				return false
			}

			datetimePart := seqID[:14]
			// Try to parse as yyyyMMddHHmmss format
			_, err := time.Parse("20060102150405", datetimePart)
			return err == nil
		},
		gen.IntRange(0, 100),
	))

	// Property: Last 6 characters are alphanumeric (letters and digits mixed)
	properties.Property("last 6 characters are alphanumeric", prop.ForAll(
		func(_ int) bool {
			seqID := GenerateReqSeqID()
			if len(seqID) < 20 {
				return false
			}

			randomPart := seqID[14:]
			// Check that all characters are alphanumeric
			alphanumericRegex := regexp.MustCompile(`^[A-Za-z0-9]{6}$`)
			return alphanumericRegex.MatchString(randomPart)
		},
		gen.IntRange(0, 100),
	))

	// Property: Multiple calls produce unique IDs (high probability)
	properties.Property("multiple calls produce different IDs", prop.ForAll(
		func(count int) bool {
			if count <= 1 {
				count = 2
			}
			if count > 20 {
				count = 20
			}

			seen := make(map[string]bool)
			for i := 0; i < count; i++ {
				seqID := GenerateReqSeqID()
				if seen[seqID] {
					// Collision detected - this is very unlikely but possible
					// We allow a small chance of collision in property tests
					return false
				}
				seen[seqID] = true
			}
			return true
		},
		gen.IntRange(2, 10),
	))

	// Property: Random part contains at least one letter (high probability over many runs)
	// Note: This is a probabilistic property - with 6 alphanumeric chars from 62 possibilities,
	// the chance of all 6 being digits is (10/62)^6 ≈ 0.00003, so very unlikely
	properties.Property("random part likely contains letters", prop.ForAll(
		func(_ int) bool {
			// Generate multiple IDs and check that at least some have letters
			hasLetter := false
			letterRegex := regexp.MustCompile(`[A-Za-z]`)
			for i := 0; i < 10; i++ {
				seqID := GenerateReqSeqID()
				randomPart := seqID[14:]
				if letterRegex.MatchString(randomPart) {
					hasLetter = true
					break
				}
			}
			return hasLetter
		},
		gen.IntRange(0, 10),
	))

	properties.TestingRun(t)
}
