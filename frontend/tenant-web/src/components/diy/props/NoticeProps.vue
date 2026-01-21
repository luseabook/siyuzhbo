<template>
  <el-form label-position="top" size="small">
    <el-form-item label="背景颜色">
      <el-color-picker v-model="localProps.backgroundColor" />
    </el-form-item>
    <el-form-item label="文字颜色">
      <el-color-picker v-model="localProps.textColor" />
    </el-form-item>
    <el-form-item label="滚动速度">
      <el-slider v-model="localProps.speed" :min="20" :max="100" show-input />
    </el-form-item>
    <el-form-item label="公告列表">
      <div class="notice-list">
        <div v-for="(notice, index) in localProps.notices" :key="index" class="notice-item">
          <el-input v-model="notice.text" placeholder="公告内容" />
          <el-input v-model="notice.link" placeholder="链接(可选)" style="margin-top: 8px" />
          <el-button type="danger" text size="small" @click="removeNotice(index)">删除</el-button>
        </div>
        <el-button type="primary" plain @click="addNotice">
          <el-icon><Plus /></el-icon> 添加公告
        </el-button>
      </div>
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Plus } from '@element-plus/icons-vue'

const props = defineProps<{
  modelValue: {
    notices: Array<{ text: string; link: string }>
    backgroundColor: string
    textColor: string
    speed: number
  }
}>()
const emit = defineEmits<{ (e: 'update:modelValue', value: any): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

function addNotice() {
  localProps.value.notices.push({ text: '', link: '' })
}

function removeNotice(index: number) {
  localProps.value.notices.splice(index, 1)
}
</script>

<style scoped lang="scss">
.notice-list { width: 100%; }
.notice-item {
  padding: 12px;
  background: #f5f5f5;
  border-radius: 6px;
  margin-bottom: 10px;
}
</style>
