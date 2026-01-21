package payment

import (
	"strings"
	"time"
	"unicode/utf8"
)

// DefaultGoodsDescPrefix 默认商品描述前缀（当商品名称为空时使用）
const DefaultGoodsDescPrefix = "商品"

// MaxProductNameLength 商品名称最大截取长度（字符数）
const MaxProductNameLength = 8

// BuildGoodsDesc 构建差异化商品描述
// 格式：商品名前8字符-HHMMSS
// 参数：productName - 商品名称
// 返回：格式化的商品描述
func BuildGoodsDesc(productName string) string {
	// 处理空商品名称情况
	name := strings.TrimSpace(productName)
	if name == "" {
		name = DefaultGoodsDescPrefix
	}

	// 截取商品名前8个字符（按 UTF-8 字符计算，支持中文）
	name = truncateString(name, MaxProductNameLength)

	// 添加 HHMMSS 格式时间戳
	timestamp := time.Now().Format("150405")

	return name + "-" + timestamp
}

// truncateString 截取字符串到指定长度（按 UTF-8 字符计算）
func truncateString(s string, maxLen int) string {
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}

	runes := []rune(s)
	return string(runes[:maxLen])
}
