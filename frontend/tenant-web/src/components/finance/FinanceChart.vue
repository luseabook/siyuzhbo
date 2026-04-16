<template>
  <div class="finance-chart">
    <el-card shadow="never">
      <template #header>
        <div class="chart-header">
          <div class="chart-title">
            <span class="title-bar"></span>
            <span>财务趋势</span>
          </div>
          <div class="chart-controls">
            <el-radio-group v-model="chartType" size="small" @change="updateChart">
              <el-radio-button label="income">收入</el-radio-button>
              <el-radio-button label="expense">支出</el-radio-button>
              <el-radio-button label="profit">利润</el-radio-button>
              <el-radio-button label="all">综合</el-radio-button>
            </el-radio-group>
            <el-radio-group v-model="period" size="small" @change="loadTrendData" style="margin-left: 15px">
              <el-radio-button label="day">按日</el-radio-button>
              <el-radio-button label="week">按周</el-radio-button>
              <el-radio-button label="month">按月</el-radio-button>
            </el-radio-group>
          </div>
        </div>
      </template>
      <div ref="chartRef" class="chart-container" v-loading="loading"></div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { BarChart, LineChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { type ECharts, graphic, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { getFinanceTrend, type FinanceTrendItem, type FinanceTrendPeriod } from '@/api/financeStat'

use([BarChart, LineChart, GridComponent, LegendComponent, TooltipComponent, CanvasRenderer])

// Props
const props = defineProps<{
  autoLoad?: boolean
}>()

// Emits
const emit = defineEmits<{
  (e: 'loaded'): void
  (e: 'error', error: Error): void
}>()

// State
const loading = ref(false)
const chartRef = ref<HTMLElement>()
const chartType = ref<'income' | 'expense' | 'profit' | 'all'>('all')
const period = ref<FinanceTrendPeriod>('day')
const trendData = ref<FinanceTrendItem[]>([])

// Chart instance
let chart: ECharts | null = null

// Methods
async function loadTrendData() {
  loading.value = true
  try {
    const res = await getFinanceTrend({ period: period.value })
    trendData.value = res.items || []
    updateChart()
    emit('loaded')
  } catch (error) {
    console.error('Failed to load finance trend:', error)
    // Use mock data on error
    generateMockData()
    updateChart()
    emit('error', error as Error)
  } finally {
    loading.value = false
  }
}

function generateMockData() {
  const days = period.value === 'day' ? 30 : period.value === 'week' ? 12 : 12
  const items: FinanceTrendItem[] = []
  
  for (let i = days - 1; i >= 0; i--) {
    const date = new Date()
    if (period.value === 'day') {
      date.setDate(date.getDate() - i)
    } else if (period.value === 'week') {
      date.setDate(date.getDate() - i * 7)
    } else {
      date.setMonth(date.getMonth() - i)
    }
    
    const income = Math.floor(Math.random() * 10000) + 2000
    const expense = Math.floor(Math.random() * 3000) + 500
    
    items.push({
      date: formatDate(date),
      income,
      expense,
      profit: income - expense,
      orders: Math.floor(Math.random() * 50) + 10
    })
  }
  
  trendData.value = items
}

function formatDate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function initChart() {
  if (!chartRef.value) return
  chart = init(chartRef.value)
  updateChart()
}

function updateChart() {
  if (!chart || trendData.value.length === 0) return

  const labels = trendData.value.map(item => {
    const date = new Date(item.date)
    if (period.value === 'month') {
      return `${date.getMonth() + 1}月`
    }
    return `${date.getMonth() + 1}-${String(date.getDate()).padStart(2, '0')}`
  })

  const incomeData = trendData.value.map(item => item.income)
  const expenseData = trendData.value.map(item => item.expense)
  const profitData = trendData.value.map(item => item.profit)

  let series: any[] = []
  let legend: string[] = []

  if (chartType.value === 'income' || chartType.value === 'all') {
    series.push({
      name: '收入',
      type: 'bar',
      data: incomeData,
      itemStyle: {
        color: new graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: '#67c23a' },
          { offset: 1, color: '#95d475' }
        ]),
        borderRadius: [4, 4, 0, 0]
      },
      barWidth: chartType.value === 'all' ? '25%' : '40%'
    })
    legend.push('收入')
  }

  if (chartType.value === 'expense' || chartType.value === 'all') {
    series.push({
      name: '支出',
      type: 'bar',
      data: expenseData,
      itemStyle: {
        color: new graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: '#f56c6c' },
          { offset: 1, color: '#fab6b6' }
        ]),
        borderRadius: [4, 4, 0, 0]
      },
      barWidth: chartType.value === 'all' ? '25%' : '40%'
    })
    legend.push('支出')
  }

  if (chartType.value === 'profit' || chartType.value === 'all') {
    series.push({
      name: '利润',
      type: 'line',
      data: profitData,
      smooth: true,
      symbol: 'circle',
      symbolSize: 8,
      lineStyle: {
        color: '#409eff',
        width: 3
      },
      itemStyle: {
        color: '#409eff',
        borderColor: '#fff',
        borderWidth: 2
      },
      areaStyle: chartType.value === 'profit' ? {
        color: new graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(64, 158, 255, 0.3)' },
          { offset: 1, color: 'rgba(64, 158, 255, 0.05)' }
        ])
      } : undefined
    })
    legend.push('利润')
  }

  chart.setOption({
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'cross' },
      formatter: (params: any) => {
        let result = `${params[0].name}<br/>`
        params.forEach((item: any) => {
          const value = item.value >= 0 ? `¥${item.value.toLocaleString()}` : `-¥${Math.abs(item.value).toLocaleString()}`
          result += `${item.marker}${item.seriesName}: ${value}<br/>`
        })
        return result
      }
    },
    legend: {
      data: legend,
      top: 0,
      textStyle: { color: '#666' }
    },
    grid: {
      left: 60,
      right: 20,
      bottom: 30,
      top: 40
    },
    xAxis: {
      type: 'category',
      data: labels,
      axisLine: { lineStyle: { color: '#e0e0e0' } },
      axisLabel: { color: '#666' }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      axisTick: { show: false },
      splitLine: { lineStyle: { color: '#f0f0f0' } },
      axisLabel: {
        color: '#666',
        formatter: (value: number) => {
          if (Math.abs(value) >= 10000) return (value / 10000).toFixed(1) + '万'
          return value.toString()
        }
      }
    },
    series
  }, true)
}

function handleResize() {
  chart?.resize()
}

async function refresh() {
  await loadTrendData()
}

// Expose methods
defineExpose({
  refresh,
  updateChart
})

// Lifecycle
onMounted(async () => {
  await nextTick()
  initChart()
  window.addEventListener('resize', handleResize)
  
  if (props.autoLoad !== false) {
    loadTrendData()
  }
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  chart?.dispose()
  chart = null
})
</script>

<style scoped lang="scss">
.finance-chart {
  :deep(.el-card__header) {
    padding: 12px 20px;
    border-bottom: 1px solid #f0f0f0;
  }
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.chart-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  
  .title-bar {
    width: 4px;
    height: 16px;
    background: #409eff;
    border-radius: 2px;
  }
}

.chart-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.chart-container {
  height: 350px;
  width: 100%;
}

@media (max-width: 768px) {
  .chart-controls {
    width: 100%;
    justify-content: flex-start;
    margin-top: 10px;
  }
}
</style>
