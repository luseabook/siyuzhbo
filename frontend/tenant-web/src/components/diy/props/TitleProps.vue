<template>
  <el-form label-position="top" size="small">
    <el-form-item label="标题文字">
      <el-input v-model="localProps.text" placeholder="请输入标题" />
    </el-form-item>
    <el-form-item label="字体大小">
      <el-slider v-model="localProps.fontSize" :min="12" :max="24" show-input />
    </el-form-item>
    <el-form-item label="字体粗细">
      <el-radio-group v-model="localProps.fontWeight">
        <el-radio-button value="normal">常规</el-radio-button>
        <el-radio-button value="bold">加粗</el-radio-button>
      </el-radio-group>
    </el-form-item>
    <el-form-item label="文字颜色">
      <el-color-picker v-model="localProps.color" />
    </el-form-item>
    <el-form-item label="对齐方式">
      <el-radio-group v-model="localProps.align">
        <el-radio-button value="left">左</el-radio-button>
        <el-radio-button value="center">中</el-radio-button>
        <el-radio-button value="right">右</el-radio-button>
      </el-radio-group>
    </el-form-item>
    <el-form-item label="显示更多">
      <el-switch v-model="localProps.showMore" />
    </el-form-item>
    <template v-if="localProps.showMore">
      <el-form-item label="更多文字">
        <el-input v-model="localProps.moreText" placeholder="查看更多" />
      </el-form-item>
      <el-form-item label="更多链接">
        <el-input v-model="localProps.moreLink" placeholder="请输入链接" />
      </el-form-item>
    </template>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  modelValue: {
    text: string
    fontSize: number
    fontWeight: string
    color: string
    align: string
    showMore: boolean
    moreText: string
    moreLink: string
  }
}>()
const emit = defineEmits<{ (e: 'update:modelValue', value: any): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})
</script>
