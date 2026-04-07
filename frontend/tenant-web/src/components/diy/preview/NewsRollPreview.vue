<template>
  <div class="newsroll-preview" :style="wrapperStyle">
    <div v-if="props.showIcon" class="roll-icon">
      <svg viewBox="0 0 24 24" width="16" height="16">
        <path fill="#ff9800" d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z"/>
      </svg>
    </div>
    <div class="roll-content">
      <transition-group name="roll">
        <div :key="currentIndex" class="roll-text" :style="{ color: props.textColor || '#666' }">
          {{ currentText }}
        </div>
      </transition-group>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import type { NewsRollProps } from '../components/types'

const { props } = defineProps<{ props: NewsRollProps }>()

const currentIndex = ref(0)
let timer: number | undefined

const items = computed(() => {
  if (props.items?.length) return props.items
  return [
    { text: '用户***8 刚刚购买了商品', link: { type: 'none' as const, value: '' } },
    { text: '用户***2 刚刚购买了商品', link: { type: 'none' as const, value: '' } }
  ]
})

const currentText = computed(() => items.value[currentIndex.value]?.text || '')

const wrapperStyle = computed(() => ({
  marginTop: `${props.marginTop || 0}px`,
  marginBottom: `${props.marginBottom || 0}px`,
  backgroundColor: props.bgColor || '#FFF9E6'
}))

function startRoll() {
  timer = window.setInterval(() => {
    currentIndex.value = (currentIndex.value + 1) % items.value.length
  }, props.speed || 3000)
}

onMounted(() => { startRoll() })
onUnmounted(() => {
  if (timer) {
    clearInterval(timer)
  }
})
</script>

<style scoped lang="scss">
.newsroll-preview {
  display: flex; align-items: center; gap: 8px;
  padding: 8px 12px; border-radius: 20px; margin: 0 10px; overflow: hidden;
}
.roll-icon { flex-shrink: 0; display: flex; }
.roll-content { flex: 1; overflow: hidden; height: 20px; position: relative; }
.roll-text { font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; position: absolute; width: 100%; }
.roll-enter-active, .roll-leave-active { transition: all 0.3s ease; }
.roll-enter-from { transform: translateY(100%); opacity: 0; }
.roll-leave-to { transform: translateY(-100%); opacity: 0; }
</style>
