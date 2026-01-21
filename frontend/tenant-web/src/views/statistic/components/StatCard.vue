<template>
  <div class="stat-card-item">
    <div 
      class="icon-circle" 
      :style="{ background: iconColors[colorIndex % 4] }"
    >
      <i :class="['iconfont', icon]"></i>
    </div>
    <div class="stat-info">
      <div class="stat-name">
        <span>{{ name }}</span>
        <el-tooltip v-if="tooltip" :content="tooltip" placement="right">
          <el-icon class="info-icon"><InfoFilled /></el-icon>
        </el-tooltip>
      </div>
      <div class="stat-value">{{ formatValue(value) }}</div>
      <div class="stat-percent">
        <span>环比增长：</span>
        <span :class="percentClass">{{ formatPercent(percent) }}%</span>
        <el-icon :class="percentClass">
          <CaretTop v-if="percent >= 0" />
          <CaretBottom v-else />
        </el-icon>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { InfoFilled, CaretTop, CaretBottom } from '@element-plus/icons-vue'

interface Props {
  name: string
  value: number | string
  percent: number
  icon?: string
  colorIndex?: number
  tooltip?: string
}

const props = withDefaults(defineProps<Props>(), {
  icon: 'iconshangpinliulanliang',
  colorIndex: 0,
  tooltip: ''
})

// 四色循环：蓝、绿、橙、紫
const iconColors = [
  '#1890ff',
  '#00c050', 
  '#ffab2b',
  '#b37feb'
]

const percentClass = computed(() => {
  return props.percent >= 0 ? 'up' : 'down'
})

function formatValue(val: number | string): string {
  if (typeof val === 'string') return val
  if (val >= 10000) {
    return (val / 10000).toFixed(2) + '万'
  }
  return val.toFixed(2)
}

function formatPercent(val: number): string {
  return Math.abs(val).toFixed(2)
}
</script>

<style scoped lang="scss">
.stat-card-item {
  display: flex;
  align-items: flex-start;
  margin-bottom: 30px;
}

.icon-circle {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 15px;
  opacity: 0.7;
  flex-shrink: 0;
  
  .iconfont {
    font-size: 16px;
    color: #fff;
  }
}

.stat-info {
  flex: 1;
  min-width: 0;
}

.stat-name {
  display: flex;
  align-items: center;
  font-size: 14px;
  color: #666;
  margin-bottom: 4px;
  
  .info-icon {
    margin-left: 5px;
    font-size: 14px;
    color: #909399;
    cursor: pointer;
  }
}

.stat-value {
  font-size: 30px;
  font-weight: 400;
  color: rgba(0, 0, 0, 0.85);
  line-height: 1.2;
  margin-bottom: 4px;
}

.stat-percent {
  font-size: 12px;
  color: #8c8c8c;
  display: flex;
  align-items: center;
  
  .up {
    color: #F5222D;
  }
  
  .down {
    color: #39C15B;
  }
  
  .el-icon {
    margin-left: 2px;
    font-size: 12px;
  }
}
</style>
