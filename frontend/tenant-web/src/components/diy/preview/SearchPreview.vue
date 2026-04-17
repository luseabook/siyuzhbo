<template>
  <div class="search-preview">
    <div
      class="search-box"
      :style="searchBoxStyle"
    >
      <el-icon><Search /></el-icon>
      <span class="placeholder">{{ props.placeholder || '搜索商品' }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { CSSProperties } from 'vue'
import { Search } from '@element-plus/icons-vue'

const { props } = defineProps<{
  props: {
    placeholder: string
    borderRadius: number
    backgroundColor: string
    textAlign: string
  }
}>()

const searchBoxStyle = computed<CSSProperties>(() => ({
  borderRadius: `${props.borderRadius}px`,
  backgroundColor: props.backgroundColor,
  textAlign: props.textAlign as CSSProperties['textAlign'],
}))
</script>

<style scoped lang="scss">
.search-preview {
  padding: 10px 15px;
  background: #fff;
}
.search-box {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 10px 15px;
  color: #999;
  font-size: 14px;
}
</style>
