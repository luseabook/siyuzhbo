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
    
    <el-form-item label="显示倒计时">
      <el-switch v-model="localProps.showCountdown" />
    </el-form-item>
    
    <!-- 布局设置 -->
    <el-divider content-position="left">布局设置</el-divider>
    
    <el-form-item label="布局方式">
      <el-radio-group v-model="localProps.layout">
        <el-radio-button value="scroll">横向滚动</el-radio-button>
        <el-radio-button value="list">列表</el-radio-button>
        <el-radio-button value="grid">网格</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <!-- 数据设置 -->
    <el-divider content-position="left">数据设置</el-divider>
    
    <el-form-item label="数据源">
      <el-radio-group v-model="localProps.source">
        <el-radio-button value="current">进行中</el-radio-button>
        <el-radio-button value="upcoming">即将开始</el-radio-button>
        <el-radio-button value="manual">手动选择</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item v-if="localProps.source === 'manual'" label="选择活动">
      <el-select v-model="localProps.activityId" placeholder="请选择秒杀活动" clearable>
        <el-option label="秒杀活动1" :value="1" />
        <el-option label="秒杀活动2" :value="2" />
        <el-option label="秒杀活动3" :value="3" />
      </el-select>
      <div class="form-tip">实际使用时会从后端获取活动列表</div>
    </el-form-item>
    
    <el-form-item label="显示数量">
      <el-input-number v-model="localProps.limit" :min="1" :max="20" />
    </el-form-item>
    
    <!-- 样式设置 -->
    <el-divider content-position="left">样式设置</el-divider>
    
    <el-form-item label="主题色">
      <el-color-picker v-model="localProps.themeColor" show-alpha />
    </el-form-item>
    
    <el-form-item v-if="localProps.showCountdown" label="倒计时背景色">
      <el-color-picker v-model="localProps.countdownBgColor" show-alpha />
    </el-form-item>
    
    <el-form-item v-if="localProps.showCountdown" label="倒计时文字色">
      <el-color-picker v-model="localProps.countdownTextColor" show-alpha />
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
import type { SeckillProps } from '../components/types'

const props = defineProps<{ modelValue: SeckillProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: SeckillProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})
</script>

<style scoped lang="scss">
.form-tip {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}
</style>
