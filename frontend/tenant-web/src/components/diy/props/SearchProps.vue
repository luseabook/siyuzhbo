<template>
  <el-form label-position="top" size="small">
    <el-form-item label="占位文字">
      <el-input v-model="localProps.placeholder" placeholder="请输入占位文字" />
    </el-form-item>
    <el-form-item label="圆角大小">
      <el-slider v-model="localProps.borderRadius" :min="0" :max="30" show-input />
    </el-form-item>
    <el-form-item label="背景颜色">
      <el-color-picker v-model="localProps.backgroundColor" />
    </el-form-item>
    <el-form-item label="文字对齐">
      <el-radio-group v-model="localProps.textAlign">
        <el-radio-button value="left">左对齐</el-radio-button>
        <el-radio-button value="center">居中</el-radio-button>
      </el-radio-group>
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  modelValue: {
    placeholder: string
    borderRadius: number
    backgroundColor: string
    textAlign: string
  }
}>()
const emit = defineEmits<{ (e: 'update:modelValue', value: any): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})
</script>
