<template>
  <view v-if="show" class="loading-wrapper" :class="{ fullscreen }">
    <view class="loading-content">
      <view class="loading-spinner">
        <view v-for="i in 12" :key="i" class="spinner-dot" :style="{ transform: `rotate(${i * 30}deg)` }"></view>
      </view>
      <text v-if="text" class="loading-text">{{ text }}</text>
    </view>
  </view>
</template>

<script setup lang="ts">
defineProps<{
  show?: boolean
  text?: string
  fullscreen?: boolean
}>()
</script>

<style scoped lang="scss">
.loading-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  
  &.fullscreen {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(255, 255, 255, 0.9);
    z-index: 9999;
  }
}

.loading-content {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  position: relative;
}

.spinner-dot {
  position: absolute;
  width: 100%;
  height: 100%;
  
  &::before {
    content: '';
    display: block;
    width: 4px;
    height: 10px;
    background: #ff6b35;
    border-radius: 2px;
    margin: 0 auto;
    animation: spinner-fade 1.2s linear infinite;
  }
  
  @for $i from 1 through 12 {
    &:nth-child(#{$i})::before {
      animation-delay: #{($i - 1) * 0.1}s;
    }
  }
}

@keyframes spinner-fade {
  0%, 100% { opacity: 0.2; }
  50% { opacity: 1; }
}

.loading-text {
  margin-top: 12px;
  font-size: 14px;
  color: #666;
}
</style>
