package payment

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: payment-risk-control-optimization, Property 3: 商品描述格式正确性**
// **Validates: Requirements 2.1, 2.2, 2.3**
//
// Property 3: 商品描述格式正确性
// *For any* 商品名称 productName，调用 BuildGoodsDesc(productName) 后：
// - 结果包含 productName 的前 8 个字符（或全部字符如果不足8个）
// - 结果包含 6 位数字的时间戳（HHMMSS 格式）
// - 当 productName 为空时，使用"商品"作为前缀
func TestGoodsDescFormat_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: Result contains HHMMSS format timestamp (6 digits)
	properties.Property("goods desc contains 6-digit timestamp", prop.ForAll(
		func(productName string) bool {
			desc := BuildGoodsDesc(productName)
			// Check that the description ends with -HHMMSS pattern
			timestampPattern := regexp.MustCompile(`-\d{6}$`)
			return timestampPattern.MatchString(desc)
		},
		gen.AnyString(),
	))

	// Property: Result contains product name prefix (up to 8 characters)
	properties.Property("goods desc contains product name prefix", prop.ForAll(
		func(productName string) bool {
			desc := BuildGoodsDesc(productName)
			trimmedName := strings.TrimSpace(productName)

			var expectedPrefix string
			if trimmedName == "" {
				expectedPrefix = DefaultGoodsDescPrefix
			} else if utf8.RuneCountInString(trimmedName) <= MaxProductNameLength {
				expectedPrefix = trimmedName
			} else {
				runes := []rune(trimmedName)
				expectedPrefix = string(runes[:MaxProductNameLength])
			}

			return strings.HasPrefix(desc, expectedPrefix+"-")
		},
		gen.AnyString(),
	))

	// Property: Empty product name uses default prefix "商品"
	properties.Property("empty product name uses default prefix", prop.ForAll(
		func(whitespace string) bool {
			// Generate various whitespace-only strings
			desc := BuildGoodsDesc(whitespace)
			return strings.HasPrefix(desc, DefaultGoodsDescPrefix+"-")
		},
		gen.OneConstOf("", " ", "  ", "\t", "\n", "   \t\n"),
	))

	// Property: Product name longer than 8 characters is truncated
	properties.Property("long product name is truncated to 8 characters", prop.ForAll(
		func(productName string) bool {
			desc := BuildGoodsDesc(productName)
			trimmedName := strings.TrimSpace(productName)

			if trimmedName == "" {
				return true // Skip, handled by other property
			}

			// Extract prefix (everything before the last -HHMMSS)
			parts := strings.Split(desc, "-")
			if len(parts) < 2 {
				return false
			}
			// Rejoin all parts except the last one (timestamp)
			prefix := strings.Join(parts[:len(parts)-1], "-")

			prefixLen := utf8.RuneCountInString(prefix)
			return prefixLen <= MaxProductNameLength
		},
		gen.AnyString(),
	))

	// Property: Timestamp is valid HHMMSS format (00-23, 00-59, 00-59)
	properties.Property("timestamp is valid HHMMSS format", prop.ForAll(
		func(productName string) bool {
			desc := BuildGoodsDesc(productName)

			// Extract timestamp (last 6 characters)
			if len(desc) < 7 {
				return false
			}
			timestamp := desc[len(desc)-6:]

			// Parse HH, MM, SS
			if len(timestamp) != 6 {
				return false
			}

			hh := timestamp[0:2]
			mm := timestamp[2:4]
			ss := timestamp[4:6]

			// Validate ranges
			hhVal := (int(hh[0]-'0') * 10) + int(hh[1]-'0')
			mmVal := (int(mm[0]-'0') * 10) + int(mm[1]-'0')
			ssVal := (int(ss[0]-'0') * 10) + int(ss[1]-'0')

			return hhVal >= 0 && hhVal <= 23 &&
				mmVal >= 0 && mmVal <= 59 &&
				ssVal >= 0 && ssVal <= 59
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestGoodsDescWithChineseNames tests Chinese product names specifically
func TestGoodsDescWithChineseNames_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: Chinese names are correctly truncated by character count, not byte count
	properties.Property("chinese names truncated by character count", prop.ForAll(
		func(idx int) bool {
			chineseNames := []string{
				"测试商品名称很长很长",
				"中文商品",
				"超级无敌霹雳旋风商品",
				"商品A",
				"一二三四五六七八九十",
			}
			if idx < 0 {
				idx = -idx
			}
			productName := chineseNames[idx%len(chineseNames)]

			desc := BuildGoodsDesc(productName)

			// Extract prefix
			parts := strings.Split(desc, "-")
			prefix := strings.Join(parts[:len(parts)-1], "-")

			// Verify character count (not byte count)
			prefixLen := utf8.RuneCountInString(prefix)
			originalLen := utf8.RuneCountInString(productName)

			if originalLen <= MaxProductNameLength {
				return prefixLen == originalLen
			}
			return prefixLen == MaxProductNameLength
		},
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}
