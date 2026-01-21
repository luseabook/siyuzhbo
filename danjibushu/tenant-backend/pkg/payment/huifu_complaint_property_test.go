package payment

import (
	"reflect"
	"testing"
	"unicode/utf8"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 3: Response Content Length Validation**
// **Validates: Requirements 4.2**
//
// Property 3: Response Content Length Validation
// *For any* response submission request, if the response_content exceeds 200 characters,
// the system SHALL reject the request with a validation error.
func TestResponseContentLengthValidation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 500

	properties := gopter.NewProperties(parameters)

	// Property 1: Content with more than 200 characters should be rejected
	properties.Property("content exceeding 200 characters is rejected", prop.ForAll(
		func(content string) bool {
			charCount := utf8.RuneCountInString(content)
			err := ValidateResponseContent(content)

			if charCount > 200 {
				// Should return ErrResponseContentTooLong
				return err == ErrResponseContentTooLong
			}
			// Content within limit should not return length error
			// (may return empty error if content is empty)
			return err != ErrResponseContentTooLong
		},
		genUTF8String(1, 500),
	))

	// Property 2: Content with exactly 200 characters should be accepted
	properties.Property("content with exactly 200 characters is accepted", prop.ForAll(
		func(content string) bool {
			// Ensure exactly 200 characters
			runes := []rune(content)
			if len(runes) < 200 {
				// Pad with spaces to reach 200
				for len(runes) < 200 {
					runes = append(runes, 'a')
				}
			} else if len(runes) > 200 {
				runes = runes[:200]
			}
			exactContent := string(runes)

			err := ValidateResponseContent(exactContent)
			// Should not return length error (200 is the limit, not exceeded)
			return err != ErrResponseContentTooLong
		},
		genUTF8String(1, 300),
	))

	// Property 3: Content with 201 characters should be rejected
	properties.Property("content with 201 characters is rejected", prop.ForAll(
		func(content string) bool {
			// Ensure exactly 201 characters
			runes := []rune(content)
			if len(runes) < 201 {
				for len(runes) < 201 {
					runes = append(runes, 'a')
				}
			} else if len(runes) > 201 {
				runes = runes[:201]
			}
			exactContent := string(runes)

			err := ValidateResponseContent(exactContent)
			return err == ErrResponseContentTooLong
		},
		genUTF8String(1, 300),
	))

	// Property 4: Empty content should be rejected with empty error
	properties.Property("empty content is rejected", prop.ForAll(
		func(_ int) bool {
			err := ValidateResponseContent("")
			return err == ErrEmptyResponseContent
		},
		gen.IntRange(0, 10), // dummy generator
	))

	// Property 5: Content with only whitespace should be accepted (not empty)
	properties.Property("whitespace-only content is accepted as non-empty", prop.ForAll(
		func(spaces int) bool {
			if spaces <= 0 {
				spaces = 1
			}
			if spaces > 200 {
				spaces = 200
			}
			content := ""
			for i := 0; i < spaces; i++ {
				content += " "
			}
			err := ValidateResponseContent(content)
			// Whitespace is not empty, so should not return empty error
			// And if within 200 chars, should not return length error
			return err == nil
		},
		gen.IntRange(1, 200),
	))

	// Property 6: Chinese characters count as single characters
	properties.Property("Chinese characters count correctly", prop.ForAll(
		func(count int) bool {
			if count <= 0 {
				count = 1
			}
			// Generate Chinese characters
			content := ""
			for i := 0; i < count; i++ {
				content += "中"
			}

			err := ValidateResponseContent(content)
			if count > 200 {
				return err == ErrResponseContentTooLong
			}
			return err == nil
		},
		gen.IntRange(1, 250),
	))

	properties.TestingRun(t)
}

// genUTF8String generates a UTF-8 string with length between minLen and maxLen characters
func genUTF8String(minLen, maxLen int) gopter.Gen {
	return gen.IntRange(minLen, maxLen).FlatMap(func(n interface{}) gopter.Gen {
		length := n.(int)
		return gen.SliceOfN(length, genUTF8Char()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}

// genUTF8Char generates a random UTF-8 character (ASCII, Chinese, or emoji)
func genUTF8Char() gopter.Gen {
	return gen.Weighted([]gen.WeightedGen{
		{Weight: 70, Gen: gen.Rune()},                           // ASCII and basic chars
		{Weight: 20, Gen: gen.RuneRange('一', '龥')},              // Chinese characters
		{Weight: 10, Gen: gen.OneConstOf('😀', '🎉', '✅', '❌')}, // Emojis
	})
}
