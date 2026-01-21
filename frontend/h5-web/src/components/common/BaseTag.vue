<template>
  <view
    class="base-tag"
    :class="[`tag-${type}`, `tag-${size}`, { plain, round }]"
    :style="customStyle"
  >
    <slot>{{ text }}</slot>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  text?: string
  type?: 'primary' | 'success' | 'warning' | 'danger' | 'info'
  size?: 'small' | 'medium' | 'large'
  plain?: boolean
  round?: boolean
  color?: string
  bgColor?: string
}>(), {
  type: 'primary',
  size: 'medium',
  plain: false,
  round: false
})

const customStyle = computed(() => {
  const style: Record<string, string> = {}
  if (props.color) style.color = props.color
  if (props.bgColor) style.backgroundColor = props.bgColor
  return style
})
</script>

<style scoped lang="scss">
.base-tag {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  white-space: nowrap;
  
  // 尺寸
  &.tag-small {
    padding: 2px 6px;
    font-size: 10px;
  }
  
  &.tag-medium {
    padding: 4px 8px;
    font-size: 12px;
  }
  
  &.tag-large {
    padding: 6px 12px;
    font-size: 14px;
  }
  
  // 圆角
  &.round {
    border-radius: 100px;
  }
  
  // 类型
  &.tag-primary {
    color: #fff;
    background: #ff6b35;
    &.plain {
      color: #ff6b35;
      background: rgba(255, 107, 53, 0.1);
      border: 1px solid #ff6b35;
    }
  }
  
  &.tag-success {
    color: #fff;
    background: #52c41a;
    &.plain {
      color: #52c41a;
      background: rgba(82, 196, 26, 0.1);
      border: 1px solid #52c41a;
    }
  }
  
  &.tag-warning {
    color: #fff;
    background: #faad14;
    &.plain {
      color: #faad14;
      background: rgba(250, 173, 20, 0.1);
      border: 1px solid #faad14;
    }
  }
  
  &.tag-danger {
    color: #fff;
    background: #ff4d4f;
    &.plain {
      color: #ff4d4f;
      background: rgba(255, 77, 79, 0.1);
      border: 1px solid #ff4d4f;
    }
  }
  
  &.tag-info {
    color: #fff;
    background: #909399;
    &.plain {
      color: #909399;
      background: rgba(144, 147, 153, 0.1);
      border: 1px solid #909399;
    }
  }
}
</style>
