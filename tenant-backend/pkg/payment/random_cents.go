package payment

import (
	"math/rand"
	"time"
)

// 随机零头范围常量（单位：分）
const (
	MinRandomCents = 1  // 最小随机分（1分 = 0.01元）
	MaxRandomCents = 99 // 最大随机分（99分 = 0.99元）
)

// 初始化随机数种子
func init() {
	rand.Seed(time.Now().UnixNano())
}

// GenerateRandomCents 生成随机零头（单位：分）
// 返回值范围：[MinRandomCents, MaxRandomCents]，即 [1, 99]
func GenerateRandomCents() int {
	return rand.Intn(MaxRandomCents-MinRandomCents+1) + MinRandomCents
}

// ApplyRandomCents 将随机零头应用到金额上
// 参数：originalAmount - 原始金额（单位：元）
// 返回：actualAmount - 实际支付金额（单位：元），randomCents - 随机零头（单位：分）
func ApplyRandomCents(originalAmount float64) (actualAmount float64, randomCents int) {
	randomCents = GenerateRandomCents()
	actualAmount = originalAmount + float64(randomCents)/100.0
	return actualAmount, randomCents
}
