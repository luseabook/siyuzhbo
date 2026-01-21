<template>
  <view class="seckill-countdown" v-if="showCountdown">
    <text class="countdown-label">{{ label }}</text>
    <view class="countdown-timer">
      <view class="time-block">
        <text class="time-value">{{ countdown.hours }}</text>
      </view>
      <text class="time-separator">:</text>
      <view class="time-block">
        <text class="time-value">{{ countdown.minutes }}</text>
      </view>
      <text class="time-separator">:</text>
      <view class="time-block">
        <text class="time-value">{{ countdown.seconds }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { 
  type Seckill, 
  getSeckillTimeStatus, 
  formatCountdown, 
  getSecondsUntil 
} from '../../api/seckill'

const props = defineProps<{
  seckill: Seckill
}>()

const emit = defineEmits<{
  (e: 'status-change', status: 'not_started' | 'ongoing' | 'ended'): void
}>()

// State
const remainingSeconds = ref(0)
const currentStatus = ref<'not_started' | 'ongoing' | 'ended'>('ongoing')
let timer: number | null = null

// Computed
const showCountdown = computed(() => {
  return currentStatus.value !== 'ended'
})

const label = computed(() => {
  return currentStatus.value === 'not_started' ? '距开始' : '距结束'
})

const countdown = computed(() => {
  return formatCountdown(remainingSeconds.value)
})

// Update countdown
const updateCountdown = () => {
  const status = getSeckillTimeStatus(props.seckill)
  
  if (status !== currentStatus.value) {
    currentStatus.value = status
    emit('status-change', status)
  }
  
  if (status === 'not_started') {
    remainingSeconds.value = getSecondsUntil(props.seckill.start_time)
  } else if (status === 'ongoing') {
    remainingSeconds.value = getSecondsUntil(props.seckill.end_time)
  } else {
    remainingSeconds.value = 0
    stopTimer()
  }
}

// Start timer
const startTimer = () => {
  stopTimer()
  updateCountdown()
  timer = setInterval(() => {
    if (remainingSeconds.value > 0) {
      remainingSeconds.value--
    }
    // Check status change every second
    const newStatus = getSeckillTimeStatus(props.seckill)
    if (newStatus !== currentStatus.value) {
      updateCountdown()
    }
  }, 1000) as unknown as number
}

// Stop timer
const stopTimer = () => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

// Watch seckill changes
watch(() => props.seckill, () => {
  updateCountdown()
}, { deep: true })

// Lifecycle
onMounted(() => {
  startTimer()
})

onUnmounted(() => {
  stopTimer()
})
</script>

<style lang="scss" scoped>
.seckill-countdown {
  display: flex;
  align-items: center;
  gap: 8rpx;
}

.countdown-label {
  font-size: 22rpx;
  color: #666;
}

.countdown-timer {
  display: flex;
  align-items: center;
}

.time-block {
  background: #333;
  border-radius: 6rpx;
  padding: 4rpx 8rpx;
  min-width: 40rpx;
  text-align: center;
}

.time-value {
  font-size: 22rpx;
  color: #fff;
  font-weight: bold;
  font-family: 'Courier New', monospace;
}

.time-separator {
  font-size: 22rpx;
  color: #333;
  font-weight: bold;
  margin: 0 4rpx;
}
</style>
