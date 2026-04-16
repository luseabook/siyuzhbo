<template>
  <el-card class="type-distribution-card">
    <template #header>
      <div class="chart-header">
        <span class="chart-title">{{ title }}</span>
        <slot name="header-extra"></slot>
      </div>
    </template>
    <div 
      ref="chartRef" 
      class="chart-container"
      :style="{ height: height + 'px' }"
    ></div>
    <div v-if="!hasData" class="no-data">
      <el-empty description="暂无数据" :image-size="80" />
    </div>
  </el-card>
</template>

<script setup lang="ts">
/**
 * 投诉类型分布图表组件
 * 
 * 功能：
 * - 使用ECharts实现饼图
 * - 展示投诉类型分布
 * - 支持自定义配置
 * - 响应式调整大小
 * 
 * Requirements: 16.3
 */

import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { PieChart } from 'echarts/charts'
import { LegendComponent, TooltipComponent } from 'echarts/components'
import { type ECharts, type EChartsOption, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import type { TypeDistribution } from '@/api/complaint'

use([PieChart, LegendComponent, TooltipComponent, CanvasRenderer])

interface Props {
  /** 图表标题 */
  title?: string
  /** 分布数据 */
  data: TypeDistribution[]
  /** 图表高度 */
  height?: number
  /** 是否显示为环形图 */
  doughnut?: boolean
  /** 内半径（环形图） */
  innerRadius?: string
  /** 外半径 */
  outerRadius?: string
  /** 颜色列表 */
  colors?: string[]
}

const props = withDefaults(defineProps<Props>(), {
  title: '投诉类型分布',
  height: 300,
  doughnut: true,
  innerRadius: '40%',
  outerRadius: '70%',
  colors: () => ['#409eff', '#67c23a', '#e6a23c', '#f56c6c', '#909399', '#00d4ff', '#ff6b6b', '#ffd93d']
})

const chartRef = ref<HTMLElement | null>(null)
let chartInstance: ECharts | null = null

// 是否有数据
const hasData = computed(() => {
  return props.data && props.data.length > 0
})

// 初始化图表
const initChart = () => {
  if (!chartRef.value) return
  
  // 销毁旧实例
  if (chartInstance) {
    chartInstance.dispose()
  }
  
  chartInstance = init(chartRef.value)
  updateChart()
}

// 更新图表
const updateChart = () => {
  if (!chartInstance || !hasData.value) return
  
  const chartData = props.data.map((item, index) => ({
    name: item.type || '未知类型',
    value: item.count,
    itemStyle: {
      color: props.colors[index % props.colors.length]
    }
  }))
  
  const option: EChartsOption = {
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        return `${params.name}<br/>数量: <strong>${params.value}</strong><br/>占比: <strong>${params.percent}%</strong>`
      }
    },
    legend: {
      orient: 'vertical',
      right: '5%',
      top: 'center',
      itemWidth: 12,
      itemHeight: 12,
      textStyle: {
        color: '#606266',
        fontSize: 12
      },
      formatter: (name: string) => {
        const item = props.data.find(d => d.type === name)
        if (item) {
          return `${name} (${item.percentage?.toFixed(1) || 0}%)`
        }
        return name
      }
    },
    series: [{
      type: 'pie',
      radius: props.doughnut ? [props.innerRadius, props.outerRadius] : props.outerRadius,
      center: ['35%', '50%'],
      avoidLabelOverlap: true,
      itemStyle: {
        borderRadius: 8,
        borderColor: '#fff',
        borderWidth: 2
      },
      label: {
        show: false
      },
      emphasis: {
        label: {
          show: true,
          fontSize: 14,
          fontWeight: 'bold',
          formatter: '{b}\n{d}%'
        },
        itemStyle: {
          shadowBlur: 10,
          shadowOffsetX: 0,
          shadowColor: 'rgba(0, 0, 0, 0.2)'
        }
      },
      labelLine: {
        show: false
      },
      data: chartData
    }]
  }
  
  chartInstance.setOption(option)
}

// 调整大小
const handleResize = () => {
  chartInstance?.resize()
}

// 监听数据变化
watch(() => props.data, () => {
  nextTick(() => {
    updateChart()
  })
}, { deep: true })

onMounted(() => {
  nextTick(() => {
    initChart()
  })
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  chartInstance?.dispose()
  chartInstance = null
})

// 暴露方法供外部调用
defineExpose({
  resize: handleResize,
  refresh: updateChart
})
</script>

<style scoped lang="scss">
.type-distribution-card {
  height: 100%;
  
  :deep(.el-card__header) {
    padding: 16px 20px;
    border-bottom: 1px solid #ebeef5;
  }
  
  :deep(.el-card__body) {
    padding: 16px 20px;
    position: relative;
  }
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chart-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.chart-container {
  width: 100%;
}

.no-data {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}
</style>
