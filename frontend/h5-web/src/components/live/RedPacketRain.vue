<template>
  <view class="red-packet-rain" v-if="isActive">
    <!-- 红包雨动画 -->
    <view 
      v-for="packet in packets" 
      :key="packet.id" 
      class="rain-packet"
      :style="{ 
        left: packet.x + '%', 
        animationDuration: packet.duration + 's',
        animationDelay: packet.delay + 's'
      }"
      @click="handlePacketClick(packet)"
    >
      <view class="packet-body">
        <view class="packet-icon">🧧</view>
        <view class="packet-shine"></view>
      </view>
    </view>

    <!-- 倒计时提示 -->
    <view class="countdown-tip" v-if="countdown > 0">
      <text class="countdown-text">红包雨来袭！{{ countdown }}s</text>
    </view>

    <!-- 点击提示 -->
    <view class="click-tip" v-if="showClickTip">
      <text>快点击红包领取！</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'

interface RainPacket {
  id: number
  x: number
  duration: number
  delay: number
  clicked: boolean
}

const props = defineProps<{
  active?: boolean
  duration?: number // 红包雨持续时间(秒)
  packetCount?: number // 红包数量
}>()

const emit = defineEmits<{
  (e: 'packet-click', packetId: number): void
  (e: 'rain-end'): void
}>()

const isActive = ref(false)
const packets = ref<RainPacket[]>([])
const countdown = ref(0)
const showClickTip = ref(false)

let rainTimer: ReturnType<typeof setTimeout> | null = null
let countdownTimer: ReturnType<typeof setInterval> | null = null
let packetIdCounter = 0

// 生成红包
function generatePackets() {
  const count = props.packetCount || 20
  const newPackets: RainPacket[] = []
  
  for (let i = 0; i < count; i++) {
    newPackets.push({
      id: ++packetIdCounter,
      x: Math.random() * 90 + 5, // 5% - 95%
      duration: Math.random() * 2 + 2, // 2-4秒
      delay: Math.random() * (props.duration || 10), // 随机延迟
      clicked: false
    })
  }
  
  packets.value = newPackets
}

// 开始红包雨
function startRain() {
  isActive.value = true
  countdown.value = props.duration || 10
  showClickTip.value = true
  
  generatePackets()
  
  // 倒计时
  countdownTimer = setInterval(() => {
    countdown.value--
    if (countdown.value <= 0) {
      stopCountdown()
    }
  }, 1000)
  
  // 隐藏点击提示
  setTimeout(() => {
    showClickTip.value = false
  }, 3000)
  
  // 红包雨结束
  rainTimer = setTimeout(() => {
    endRain()
  }, (props.duration || 10) * 1000 + 4000) // 额外4秒让最后的红包落下
}

// 停止倒计时
function stopCountdown() {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
}

// 结束红包雨
function endRain() {
  stopCountdown()
  if (rainTimer) {
    clearTimeout(rainTimer)
    rainTimer = null
  }
  isActive.value = false
  packets.value = []
  emit('rain-end')
}

// 点击红包
function handlePacketClick(packet: RainPacket) {
  if (packet.clicked) return
  packet.clicked = true
  emit('packet-click', packet.id)
}

// 监听active属性
watch(() => props.active, (val) => {
  if (val) {
    startRain()
  } else {
    endRain()
  }
})

onMounted(() => {
  if (props.active) {
    startRain()
  }
})

onUnmounted(() => {
  endRain()
})

// 暴露方法
defineExpose({
  start: startRain,
  stop: endRain
})
</script>

<style scoped>
.red-packet-rain {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  pointer-events: none;
  z-index: 999;
  overflow: hidden;
}

.rain-packet {
  position: absolute;
  top: -120rpx;
  pointer-events: auto;
  animation: fall linear forwards;
  cursor: pointer;
}

@keyframes fall {
  0% {
    transform: translateY(0) rotate(0deg);
    opacity: 1;
  }
  100% {
    transform: translateY(calc(100vh + 120rpx)) rotate(360deg);
    opacity: 0.8;
  }
}

.packet-body {
  position: relative;
  width: 100rpx;
  height: 120rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.packet-icon {
  font-size: 80rpx;
  filter: drop-shadow(0 4rpx 8rpx rgba(0, 0, 0, 0.3));
  transition: transform 0.2s ease;
}

.rain-packet:active .packet-icon {
  transform: scale(1.2);
}

.packet-shine {
  position: absolute;
  top: 10rpx;
  left: 50%;
  width: 20rpx;
  height: 20rpx;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.8), transparent);
  border-radius: 50%;
  transform: translateX(-50%);
  animation: shine 1s ease-in-out infinite;
}

@keyframes shine {
  0%, 100% {
    opacity: 0.5;
    transform: translateX(-50%) scale(1);
  }
  50% {
    opacity: 1;
    transform: translateX(-50%) scale(1.2);
  }
}

.countdown-tip {
  position: absolute;
  top: 120rpx;
  left: 50%;
  transform: translateX(-50%);
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  padding: 16rpx 40rpx;
  border-radius: 40rpx;
  box-shadow: 0 4rpx 20rpx rgba(255, 77, 79, 0.4);
  animation: pulse 1s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% {
    transform: translateX(-50%) scale(1);
  }
  50% {
    transform: translateX(-50%) scale(1.05);
  }
}

.countdown-text {
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  white-space: nowrap;
}

.click-tip {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  background: rgba(0, 0, 0, 0.7);
  padding: 24rpx 48rpx;
  border-radius: 16rpx;
  animation: fadeInOut 3s ease forwards;
}

@keyframes fadeInOut {
  0% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.8);
  }
  20% {
    opacity: 1;
    transform: translate(-50%, -50%) scale(1);
  }
  80% {
    opacity: 1;
  }
  100% {
    opacity: 0;
  }
}

.click-tip text {
  color: #ffc107;
  font-size: 36rpx;
  font-weight: 600;
}
</style>
