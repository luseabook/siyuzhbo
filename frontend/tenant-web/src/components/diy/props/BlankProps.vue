<template>
  <el-form label-position="top" size="small">
    <!-- 空白设置 -->
    <el-divider content-position="left">空白设置</el-divider>
    
    <el-form-item label="空白高度">
      <el-slider v-model="localProps.height" :min="5" :max="200" show-input />
    </el-form-item>
    
    <div class="height-presets">
      <span class="preset-label">快捷设置：</span>
      <el-button 
        v-for="preset in heightPresets" 
        :key="preset" 
        size="small" 
        :type="localProps.height === preset ? 'primary' : 'default'"
        @click="localProps.height = preset"
      >
        {{ preset }}px
      </el-button>
    </div>
    
    <!-- 边距设置 -->
    <el-divider content-position="left">边距设置</el-divider>
    
    <el-form-item label="上边距">
      <el-slider v-model="localProps.marginTop" :min="0" :max="50" show-input />
    </el-form-item>
    
    <el-form-item label="下边距">
      <el-slider v-model="localProps.marginBottom" :min="0" :max="50" show-input />
    </el-form-item>
    
    <el-form-item label="左边距">
      <el-slider v-model="localProps.marginLeft" :min="0" :max="30" show-input />
    </el-form-item>
    
    <el-form-item label="右边距">
      <el-slider v-model="localProps.marginRight" :min="0" :max="30" show-input />
    </el-form-item>
    
    <el-form-item label="背景颜色">
      <el-color-picker v-model="localProps.backgroundColor" show-alpha />
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { BlankProps } from '../components/types'

const props = defineProps<{ modelValue: BlankProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: BlankProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// 高度预设值
const heightPresets = [10, 20, 30, 50, 80, 100]
</script>

<style scoped lang="scss">
.height-presets {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
  
  .preset-label {
    font-size: 12px;
    color: #666;
  }
}
</style>
