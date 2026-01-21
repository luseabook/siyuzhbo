<template>
  <el-form label-position="top" size="small">
    <!-- 分割线样式 -->
    <el-divider content-position="left">分割线样式</el-divider>
    
    <el-form-item label="线条样式">
      <el-radio-group v-model="localProps.style">
        <el-radio-button value="solid">实线</el-radio-button>
        <el-radio-button value="dashed">虚线</el-radio-button>
        <el-radio-button value="dotted">点线</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item label="线条颜色">
      <el-color-picker v-model="localProps.color" />
    </el-form-item>
    
    <el-form-item label="线条粗细">
      <el-slider v-model="localProps.thickness" :min="1" :max="10" show-input />
    </el-form-item>
    
    <el-form-item label="左右边距">
      <el-slider v-model="localProps.paddingHorizontal" :min="0" :max="50" show-input />
    </el-form-item>
    
    <!-- 边距设置 -->
    <el-divider content-position="left">边距设置</el-divider>
    
    <el-form-item label="上边距">
      <el-slider v-model="localProps.marginTop" :min="0" :max="50" show-input />
    </el-form-item>
    
    <el-form-item label="下边距">
      <el-slider v-model="localProps.marginBottom" :min="0" :max="50" show-input />
    </el-form-item>
    
    <el-form-item label="背景颜色">
      <el-color-picker v-model="localProps.backgroundColor" show-alpha />
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { DividerProps } from '../components/types'

const props = defineProps<{ modelValue: DividerProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: DividerProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})
</script>

<style scoped lang="scss">
</style>
