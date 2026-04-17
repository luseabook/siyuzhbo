<template>
  <div class="divider-preview" :style="containerStyle">
    <div class="divider-line" :style="dividerStyle"></div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { DividerProps } from '../components/types'

const { props } = defineProps<{ props: DividerProps }>()

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.marginTop || 0}px`,
  marginBottom: `${props.marginBottom || 0}px`,
  marginLeft: `${props.marginLeft || 0}px`,
  marginRight: `${props.marginRight || 0}px`,
  paddingLeft: `${props.paddingHorizontal || 15}px`,
  paddingRight: `${props.paddingHorizontal || 15}px`,
  backgroundColor: props.backgroundColor || 'transparent',
  backgroundImage: props.backgroundImage ? `url(${props.backgroundImage})` : 'none'
}))

// 分割线样式
const dividerStyle = computed(() => ({
  borderTopStyle: props.style || 'solid',
  borderTopColor: props.color || '#eeeeee',
  borderTopWidth: `${props.thickness || 1}px`
}))
</script>

<style scoped lang="scss">
.divider-preview {
  padding: 10px 0;
}

.divider-line {
  width: 100%;
  height: 0;
}
</style>
