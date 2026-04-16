<template>
  <el-card class="trend-chart-card">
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
 * 投诉趋势图表组件
 * 
 * 功能：
 * - 使用ECharts实现折线图
 * - 展示投诉趋势数据
 * - 支持自定义配置
 * - 响应式调整大小
 * 
 * Requirements: 6.5, 16.2
 */

import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import { type ECharts, type EChartsOption, graphic, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import type { TrendDataPoint } from '@/api/complaint'

use([LineChart, GridComponent, TooltipComponent, CanvasRenderer])

interface Props {
  /** 图表标题 */
  title?: string
  /** 趋势数据 */
  data: TrendDataPoint[]
  /** 图表高度 */
  height?: number
  /** 线条颜色 */
  lineColor?: string
  /** 区域填充颜色 */
  areaColor?: string
  /** 是否平滑曲线 */
  smooth?: boolean
  /** 系列名称 */
  seriesName?: string
}

const props = withDefaults(defineProps<Props>(), {
  title: '投诉趋势',
  height: 300,
  lineColor: '#409eff',
  areaColor: 'rgba(64, 158, 255, 0.2)',
  smooth: true,
  seriesName: '投诉数'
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
  
  const dates = props.data.map(d => formatDate(d.date))
  const values = props.data.map(d => d.count)
  
  const option: EChartsOption = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross',
        label: {
          backgroundColor: '#6a7985'
        }
      },
      formatter: (params: any) => {
        const data = params[0]
        return `${data.name}<br/>${props.seriesName}: <strong>${data.value}</strong>`
      }
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: dates,
      axisLine: {
        lineStyle: {
          color: '#dcdfe6'
        }
      },
      axisLabel: {
        color: '#606266',
        fontSize: 12
      }
    },
    yAxis: {
      type: 'value',
      axisLine: {
        show: false
      },
      axisTick: {
        show: false
      },
      axisLabel: {
        color: '#909399',
        fontSize: 12
      },
      splitLine: {
        lineStyle: {
          color: '#ebeef5',
          type: 'dashed'
        }
      }
    },
    series: [{
      name: props.seriesName,
      type: 'line',
      smooth: props.smooth,
      symbol: 'circle',
      symbolSize: 8,
      showSymbol: true,
      data: values,
      lineStyle: {
        color: props.lineColor,
        width: 2
      },
      itemStyle: {
        color: props.lineColor,
        borderColor: '#fff',
        borderWidth: 2
      },
      areaStyle: {
        color: new graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: props.areaColor },
          { offset: 1, color: 'rgba(255, 255, 255, 0.1)' }
        ])
      },
      emphasis: {
        itemStyle: {
          color: props.lineColor,
          borderColor: props.lineColor,
          borderWidth: 3,
          shadowBlur: 10,
          shadowColor: 'rgba(0, 0, 0, 0.2)'
        }
      }
    }]
  }
  
  chartInstance.setOption(option)
}

// 格式化日期
const formatDate = (dateStr: string): string => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const month = (date.getMonth() + 1).toString().padStart(2, '0')
  const day = date.getDate().toString().padStart(2, '0')
  return `${month}-${day}`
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

// 监听配置变化
watch([() => props.lineColor, () => props.areaColor, () => props.smooth], () => {
  updateChart()
})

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
.trend-chart-card {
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
