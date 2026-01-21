<template>
  <text class="base-money" :style="{ color, fontSize: size + 'px' }">
    <text v-if="showSymbol" class="money-symbol" :style="{ fontSize: symbolSize + 'px' }">¥</text>
    <text class="money-integer">{{ integerPart }}</text>
    <text v-if="showDecimal" class="money-decimal" :style="{ fontSize: decimalSize + 'px' }">.{{ decimalPart }}</text>
  </text>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  value: number | string
  size?: number
  color?: string
  showSymbol?: boolean
  showDecimal?: boolean
  decimals?: number
}>(), {
  size: 16,
  color: '#ff4d4f',
  showSymbol: true,
  showDecimal: true,
  decimals: 2
})

const symbolSize = computed(() => Math.floor(props.size * 0.7))
const decimalSize = computed(() => Math.floor(props.size * 0.8))

const integerPart = computed(() => {
  const num = typeof props.value === 'string' ? parseFloat(props.value) : props.value
  if (isNaN(num)) return '0'
  return Math.floor(num).toString()
})

const decimalPart = computed(() => {
  const num = typeof props.value === 'string' ? parseFloat(props.value) : props.value
  if (isNaN(num)) return '00'
  const decimal = (num % 1).toFixed(props.decimals).slice(2)
  return decimal
})
</script>

<style scoped lang="scss">
.base-money {
  display: inline-flex;
  align-items: baseline;
  font-weight: 600;
}

.money-symbol {
  margin-right: 2px;
}

.money-decimal {
  margin-left: 1px;
}
</style>
