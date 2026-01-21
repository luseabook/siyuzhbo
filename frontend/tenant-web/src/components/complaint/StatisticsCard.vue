<template>
  <el-card 
    class="statistics-card" 
    :class="[type, { clickable: clickable }]"
    @click="handleClick"
  >
    <div class="card-content">
      <div class="card-icon">{{ icon }}</div>
      <div class="card-info">
        <div class="card-value" :class="valueClass">{{ formattedValue }}</div>
        <div class="card-label">{{ label }}</div>
        <div v-if="description" class="card-description">{{ description }}</div>
      </div>
    </div>
    <div v-if="showProgress" class="card-progress">
      <el-progress
        :percentage="progressPercentage"
        :color="progressColor"
        :stroke-width="6"
        :show-text="false"
      />
    </div>
  </el-card>
</template>

<script setup lang="ts">
/**
 * 统计卡片组件
 * 
 * 功能：
 * - 展示各状态数量
 * - 展示SLA指标
 * - 支持点击跳转
 * - 支持进度条展示
 * 
 * Requirements: 6.1, 6.3, 16.1, 16.4
 */

import { computed } from 'vue'

interface Props {
  /** 卡片类型 */
  type?: 'pending' | 'processing' | 'processed' | 'risk' | 'breached' | 'compliance' | 'default'
  /** 图标 */
  icon?: string
  /** 标签文字 */
  label: string
  /** 数值 */
  value: number | string
  /** 描述文字 */
  description?: string
  /** 是否可点击 */
  clickable?: boolean
  /** 是否显示进度条 */
  showProgress?: boolean
  /** 进度百分比 */
  progressPercentage?: number
  /** 进度条颜色 */
  progressColor?: string
  /** 是否为百分比值 */
  isPercentage?: boolean
  /** 小数位数 */
  decimals?: number
  /** 后缀 */
  suffix?: string
}

const props = withDefaults(defineProps<Props>(), {
  type: 'default',
  icon: '📊',
  clickable: false,
  showProgress: false,
  progressPercentage: 0,
  progressColor: '#409eff',
  isPercentage: false,
  decimals: 0,
  suffix: ''
})

const emit = defineEmits<{
  (e: 'click'): void
}>()

// 格式化数值
const formattedValue = computed(() => {
  if (typeof props.value === 'string') {
    return props.value
  }
  
  if (props.isPercentage) {
    return `${(props.value * 100).toFixed(props.decimals)}%`
  }
  
  if (props.decimals > 0) {
    return props.value.toFixed(props.decimals) + props.suffix
  }
  
  return props.value.toString() + props.suffix
})

// 数值样式类
const valueClass = computed(() => {
  return `value-${props.type}`
})

// 点击处理
const handleClick = () => {
  if (props.clickable) {
    emit('click')
  }
}
</script>

<style scoped lang="scss">
.statistics-card {
  transition: all 0.3s ease;
  
  &.clickable {
    cursor: pointer;
    
    &:hover {
      transform: translateY(-4px);
      box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
    }
  }
  
  :deep(.el-card__body) {
    padding: 20px;
  }
}

.card-content {
  display: flex;
  align-items: center;
}

.card-icon {
  font-size: 40px;
  margin-right: 16px;
  flex-shrink: 0;
}

.card-info {
  flex: 1;
  min-width: 0;
}

.card-value {
  font-size: 32px;
  font-weight: bold;
  line-height: 1.2;
  color: #303133;
  
  &.value-pending {
    color: #e6a23c;
  }
  
  &.value-processing {
    color: #409eff;
  }
  
  &.value-processed {
    color: #67c23a;
  }
  
  &.value-risk {
    color: #f56c6c;
  }
  
  &.value-breached {
    color: #f56c6c;
  }
  
  &.value-compliance {
    color: #67c23a;
  }
}

.card-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.card-description {
  font-size: 12px;
  color: #c0c4cc;
  margin-top: 2px;
}

.card-progress {
  margin-top: 12px;
}

// 卡片类型样式
.statistics-card {
  &.pending {
    border-left: 4px solid #e6a23c;
  }
  
  &.processing {
    border-left: 4px solid #409eff;
  }
  
  &.processed {
    border-left: 4px solid #67c23a;
  }
  
  &.risk {
    border-left: 4px solid #f56c6c;
  }
  
  &.breached {
    border-left: 4px solid #f56c6c;
    background: linear-gradient(135deg, #fff 0%, #fff5f5 100%);
  }
  
  &.compliance {
    border-left: 4px solid #67c23a;
  }
}
</style>
