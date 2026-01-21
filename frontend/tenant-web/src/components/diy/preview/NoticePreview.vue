<template>
  <div
    class="notice-preview"
    :style="{ backgroundColor: props.backgroundColor, color: props.textColor }"
  >
    <el-icon><Bell /></el-icon>
    <div class="notice-content">
      <span v-for="(notice, index) in displayNotices" :key="index">
        {{ notice.text }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Bell } from '@element-plus/icons-vue'

const props = defineProps<{
  props: {
    notices: Array<{ text: string; link: string }>
    backgroundColor: string
    textColor: string
    speed: number
  }
}>()

const displayNotices = computed(() => {
  return props.props.notices?.length > 0
    ? props.props.notices
    : [{ text: '这里是公告内容', link: '' }]
})
</script>

<style scoped lang="scss">
.notice-preview {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 15px;
  font-size: 13px;
}
.notice-content {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
</style>
