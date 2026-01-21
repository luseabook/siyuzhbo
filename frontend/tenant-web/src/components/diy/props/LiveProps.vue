<template>
  <el-form label-position="top" size="small">
    <!-- 基础设置 -->
    <el-divider content-position="left">基础设置</el-divider>
    
    <el-form-item label="标题">
      <el-input v-model="localProps.title" placeholder="请输入标题" />
    </el-form-item>
    
    <el-form-item label="显示标题">
      <el-switch v-model="localProps.showTitle" />
    </el-form-item>
    
    <!-- 布局设置 -->
    <el-divider content-position="left">布局设置</el-divider>
    
    <el-form-item label="布局方式">
      <el-radio-group v-model="localProps.layout">
        <el-radio-button value="card">卡片</el-radio-button>
        <el-radio-button value="list">列表</el-radio-button>
        <el-radio-button value="float">悬浮按钮</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item v-if="localProps.layout === 'float'" label="悬浮位置">
      <el-radio-group v-model="localProps.floatPosition">
        <el-radio-button value="left-bottom">左下</el-radio-button>
        <el-radio-button value="right-bottom">右下</el-radio-button>
        <el-radio-button value="left-top">左上</el-radio-button>
        <el-radio-button value="right-top">右上</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <!-- 数据设置 -->
    <el-divider content-position="left">数据设置</el-divider>
    
    <el-form-item label="直播状态筛选">
      <el-radio-group v-model="localProps.source">
        <el-radio-button value="live">直播中</el-radio-button>
        <el-radio-button value="upcoming">预告</el-radio-button>
        <el-radio-button value="replay">回放</el-radio-button>
        <el-radio-button value="all">全部</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item v-if="localProps.layout !== 'float'" label="显示数量">
      <el-input-number v-model="localProps.limit" :min="1" :max="20" />
    </el-form-item>
    
    <!-- 显示设置 -->
    <el-divider content-position="left">显示设置</el-divider>
    
    <el-form-item label="显示状态标签">
      <el-switch v-model="localProps.showStatus" />
    </el-form-item>
    
    <el-form-item label="显示观看人数">
      <el-switch v-model="localProps.showViewers" />
    </el-form-item>
    
    <!-- 样式设置 -->
    <el-divider content-position="left">样式设置</el-divider>
    
    <el-form-item label="主题色">
      <el-color-picker v-model="localProps.themeColor" show-alpha />
    </el-form-item>
    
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
import type { LiveEntryProps } from '../components/types'

const props = defineProps<{ modelValue: LiveEntryProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: LiveEntryProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})
</script>

<style scoped lang="scss">
</style>
