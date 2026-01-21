<template>
  <el-form label-position="top" size="small">
    <el-form-item label="导航样式">
      <el-radio-group v-model="localProps.style">
        <el-radio-button value="icon">图标</el-radio-button>
        <el-radio-button value="image">图片</el-radio-button>
      </el-radio-group>
    </el-form-item>
    <el-form-item label="每行数量">
      <el-radio-group v-model="localProps.columns">
        <el-radio-button :value="4">4个</el-radio-button>
        <el-radio-button :value="5">5个</el-radio-button>
      </el-radio-group>
    </el-form-item>
    <el-form-item label="分类列表">
      <div class="category-list">
        <div v-for="(cat, index) in localProps.categories" :key="index" class="category-item">
          <el-input v-model="cat.name" placeholder="分类名称" />
          <el-input v-model="cat.image" placeholder="图片URL" style="margin-top: 8px" />
          <el-button type="danger" text size="small" @click="removeCategory(index)">删除</el-button>
        </div>
        <el-button type="primary" plain @click="addCategory">
          <el-icon><Plus /></el-icon> 添加分类
        </el-button>
      </div>
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import type { CategoryNavProps } from '@/api/diy'

const props = defineProps<{ modelValue: CategoryNavProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: CategoryNavProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

function addCategory() {
  localProps.value.categories.push({ id: 0, name: '', icon: '', image: '', link: '' })
}

function removeCategory(index: number) {
  localProps.value.categories.splice(index, 1)
}
</script>

<style scoped lang="scss">
.category-list { width: 100%; }
.category-item {
  padding: 12px;
  background: #f5f5f5;
  border-radius: 6px;
  margin-bottom: 10px;
}
</style>
