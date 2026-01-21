<template>
  <div class="blank-preview" :style="containerStyle">
    <div class="blank-content" :style="blankStyle">
      <span class="blank-label">辅助空白 {{ props.props.height || 20 }}px</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { BlankProps } from '../components/types'

const props = defineProps<{ props: BlankProps }>()

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.props.marginTop || 0}px`,
  marginBottom: `${props.props.marginBottom || 0}px`,
  marginLeft: `${props.props.marginLeft || 0}px`,
  marginRight: `${props.props.marginRight || 0}px`,
  backgroundColor: props.props.backgroundColor || 'transparent',
  backgroundImage: props.props.backgroundImage ? `url(${props.props.backgroundImage})` : 'none'
}))

// 空白区域样式
const blankStyle = computed(() => ({
  height: `${props.props.height || 20}px`
}))
</script>

<style scoped lang="scss">
.blank-preview {
  position: relative;
}

.blank-content {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: repeating-linear-gradient(
    45deg,
    transparent,
    transparent 5px,
    rgba(0, 0, 0, 0.03) 5px,
    rgba(0, 0, 0, 0.03) 10px
  );
  border: 1px dashed #ddd;
  box-sizing: border-box;
}

.blank-label {
  font-size: 12px;
  color: #999;
  background: rgba(255, 255, 255, 0.8);
  padding: 2px 8px;
  border-radius: 4px;
}
</style>
