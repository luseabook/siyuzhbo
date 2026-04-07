<template>
  <div class="float-service-preview" :style="positionStyle">
    <div class="float-btn" :style="{ backgroundColor: props.themeColor || '#1890ff' }">
      <svg viewBox="0 0 24 24" width="24" height="24">
        <template v-if="props.serviceType === 'wechat'">
          <path fill="#fff" d="M9.5 4C5.36 4 2 6.69 2 10c0 1.89 1.08 3.56 2.78 4.66L4 17l2.5-1.18C7.61 16.27 8.54 16.5 9.5 16.5c.17 0 .33-.01.5-.02C10 16.32 10 16.16 10 16c0-3.31 3.13-6 7-6 .34 0 .67.03 1 .07C17.87 6.55 14.06 4 9.5 4zm-2 4.5a1 1 0 1 1 0-2 1 1 0 0 1 0 2zm5 0a1 1 0 1 1 0-2 1 1 0 0 1 0 2zM22 16c0-2.76-2.69-5-6-5s-6 2.24-6 5 2.69 5 6 5c.73 0 1.43-.11 2.09-.3L20.5 22l-.67-2.35C21.2 18.68 22 17.42 22 16zm-8-.5a.75.75 0 1 1 0-1.5.75.75 0 0 1 0 1.5zm4 0a.75.75 0 1 1 0-1.5.75.75 0 0 1 0 1.5z"/>
        </template>
        <template v-else-if="props.serviceType === 'phone'">
          <path fill="#fff" d="M6.62 10.79c1.44 2.83 3.76 5.14 6.59 6.59l2.2-2.2c.27-.27.67-.36 1.02-.24 1.12.37 2.33.57 3.57.57.55 0 1 .45 1 1V20c0 .55-.45 1-1 1-9.39 0-17-7.61-17-17 0-.55.45-1 1-1h3.5c.55 0 1 .45 1 1 0 1.25.2 2.45.57 3.57.11.35.03.74-.25 1.02l-2.2 2.2z"/>
        </template>
        <template v-else>
          <path fill="#fff" d="M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2zm0 14H5.17L4 17.17V4h16v12z"/>
          <path fill="#fff" d="M7 9h2v2H7zm4 0h2v2h-2zm4 0h2v2h-2z"/>
        </template>
      </svg>
      <span v-if="props.showText" class="btn-text">{{ props.buttonText || '客服' }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { FloatServiceProps } from '../components/types'

const { props } = defineProps<{ props: FloatServiceProps }>()

const positionStyle = computed(() => {
  const pos = props.position || 'right-bottom'
  return {
    position: 'absolute' as const,
    bottom: '80px',
    [pos === 'left-bottom' ? 'left' : 'right']: '12px',
    zIndex: 100
  }
})
</script>

<style scoped lang="scss">
.float-service-preview { pointer-events: none; }
.float-btn {
  display: flex; flex-direction: column; align-items: center; gap: 2px;
  padding: 10px; border-radius: 50%; box-shadow: 0 4px 12px rgba(0,0,0,0.15);
  cursor: pointer; transition: transform 0.2s;
  &:hover { transform: scale(1.1); }
  .btn-text { font-size: 10px; color: #fff; white-space: nowrap; }
}
</style>
