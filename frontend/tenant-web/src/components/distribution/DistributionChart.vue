<template>
  <div class="distribution-chart">
    <div class="chart-header">
      <h4>{{ title }}</h4>
      <div class="chart-controls">
        <el-radio-group v-model="currentPeriod" size="small" @change="handlePeriodChange">
          <el-radio-button value="day">按天</el-radio-button>
          <el-radio-button value="week">按周</el-radio-button>
          <el-radio-button value="month">按月</el-radio-button>
        </el-radio-group>
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          size="small"
          style="width: 240px; margin-left: 12px;"
          @change="handleDateChange"
        />
      </div>
    </div>
    
    <div class="chart-container" v-loading="loading">
      <div ref="chartRef" class="chart"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { BarChart, LineChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { type ECharts, type EChartsOption, graphic, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import {
  getDistributionTrend,
  type DistributionTrendPeriod,
  type DistributionTrendItem
} from '@/api/distribution'

use([BarChart, LineChart, GridComponent, LegendComponent, TooltipComponent, CanvasRenderer])

interface Props {
  title?: string
  period?: DistributionTrendPeriod
  startDate?: string
  endDate?: string
}

const props = withDefaults(defineProps<Props>(), {
  title: '分销趋势',
  period: 'day'
})

const emit = defineEmits<{
  (e: 'period-change', period: DistributionTrendPeriod): void
  (e: 'date-change', dates: [string, string] | null): void
}>()

const loading = ref(false)
const chartRef = ref<HTMLElement | null>(null)
const currentPeriod = ref<DistributionTrendPeriod>(props.period)
const dateRange = ref<[string, string] | null>(null)
const trendData = ref<DistributionTrendItem[]>([])

let chartInstance: ECharts | null = null

// Initialize default date range (last 30 days)
function initDateRange() {
  const end = new Date()
  const start = new Date()
  start.setDate(start.getDate() - 30)
  dateRange.value = [
    start.toISOString().slice(0, 10),
    end.toISOString().slice(0, 10)
  ]
}

// Watch for prop changes
watch(() => props.period, (newPeriod) => {
  currentPeriod.value = newPeriod
})

// Load trend data
async function loadTrend() {
  if (!dateRange.value) return
  
  loading.value = true
  try {
    const res = await getDistributionTrend({
      period: currentPeriod.value,
      start_date: dateRange.value[0],
      end_date: dateRange.value[1]
    })
    trendData.value = res.items || []
    await nextTick()
    renderChart()
  } catch (error) {
    console.error('Failed to load distribution trend:', error)
    trendData.value = []
  } finally {
    loading.value = false
  }
}

// Handle period change
function handlePeriodChange(period: DistributionTrendPeriod) {
  emit('period-change', period)
  loadTrend()
}

// Handle date change
function handleDateChange(dates: [string, string] | null) {
  emit('date-change', dates)
  if (dates) {
    loadTrend()
  }
}

// Render chart
function renderChart() {
  if (!chartRef.value || trendData.value.length === 0) return

  if (!chartInstance) {
    chartInstance = init(chartRef.value)
  }

  const option: EChartsOption = {
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'cross' }
    },
    legend: {
      data: ['新增推广员', '新增佣金', '新增订单'],
      bottom: 0
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '15%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: trendData.value.map(d => d.date)
    },
    yAxis: [
      {
        type: 'value',
        name: '人数/订单',
        position: 'left',
        axisLine: {
          show: true,
          lineStyle: { color: '#409EFF' }
        }
      },
      {
        type: 'value',
        name: '佣金(元)',
        position: 'right',
        axisLine: {
          show: true,
          lineStyle: { color: '#67C23A' }
        }
      }
    ],
    series: [
      {
        name: '新增推广员',
        type: 'bar',
        yAxisIndex: 0,
        data: trendData.value.map(d => d.new_promoters),
        itemStyle: { color: '#409EFF' }
      },
      {
        name: '新增佣金',
        type: 'line',
        smooth: true,
        yAxisIndex: 1,
        data: trendData.value.map(d => d.new_commission),
        areaStyle: {
          color: new graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(103, 194, 58, 0.3)' },
            { offset: 1, color: 'rgba(103, 194, 58, 0.05)' }
          ])
        },
        lineStyle: { color: '#67C23A' },
        itemStyle: { color: '#67C23A' }
      },
      {
        name: '新增订单',
        type: 'line',
        smooth: true,
        yAxisIndex: 0,
        data: trendData.value.map(d => d.new_orders),
        lineStyle: { color: '#E6A23C' },
        itemStyle: { color: '#E6A23C' }
      }
    ]
  }

  chartInstance.setOption(option)
}

// Handle window resize
function handleResize() {
  chartInstance?.resize()
}

// Expose refresh method
defineExpose({
  refresh: loadTrend
})

onMounted(() => {
  initDateRange()
  loadTrend()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  chartInstance?.dispose()
})
</script>

<style scoped>
.distribution-chart {
  background: var(--el-bg-color);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
  padding: 16px;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  flex-wrap: wrap;
  gap: 12px;
}

.chart-header h4 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.chart-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.chart-container {
  min-height: 350px;
}

.chart {
  width: 100%;
  height: 350px;
}

@media (max-width: 768px) {
  .chart-header {
    flex-direction: column;
    align-items: flex-start;
  }
  
  .chart-controls {
    width: 100%;
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
