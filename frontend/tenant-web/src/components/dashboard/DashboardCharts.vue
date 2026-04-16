<template>
  <div class="dashboard-charts">
    <!-- 销售额趋势图 -->
    <el-card class="chart-card" shadow="never">
      <template #header>
        <div class="chart-header">
          <div class="chart-title">
            <span class="title-bar"></span>
            <span>销售额趋势</span>
          </div>
          <el-radio-group v-model="salesRange" size="small" @change="updateSalesChart">
            <el-radio-button label="7">近7天</el-radio-button>
            <el-radio-button label="15">近15天</el-radio-button>
            <el-radio-button label="30">近30天</el-radio-button>
          </el-radio-group>
        </div>
      </template>
      <div ref="salesChartRef" class="chart-container"></div>
    </el-card>

    <!-- 订单量趋势图 -->
    <el-card class="chart-card" shadow="never">
      <template #header>
        <div class="chart-header">
          <div class="chart-title">
            <span class="title-bar"></span>
            <span>订单量趋势</span>
          </div>
          <el-radio-group v-model="orderRange" size="small" @change="updateOrderChart">
            <el-radio-button label="7">近7天</el-radio-button>
            <el-radio-button label="15">近15天</el-radio-button>
            <el-radio-button label="30">近30天</el-radio-button>
          </el-radio-group>
        </div>
      </template>
      <div ref="orderChartRef" class="chart-container"></div>
    </el-card>

    <!-- 用户增长图 -->
    <el-card class="chart-card" shadow="never">
      <template #header>
        <div class="chart-header">
          <div class="chart-title">
            <span class="title-bar"></span>
            <span>用户增长趋势</span>
          </div>
          <el-radio-group v-model="userRange" size="small" @change="updateUserChart">
            <el-radio-button label="7">近7天</el-radio-button>
            <el-radio-button label="15">近15天</el-radio-button>
            <el-radio-button label="30">近30天</el-radio-button>
          </el-radio-group>
        </div>
      </template>
      <div ref="userChartRef" class="chart-container"></div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { BarChart, LineChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { type ECharts, graphic, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { getDashboardChartData, type ChartDataResponse } from '@/api/dashboard'

use([BarChart, LineChart, GridComponent, LegendComponent, TooltipComponent, CanvasRenderer])

// Props
const props = defineProps<{
  /** 是否自动加载数据 */
  autoLoad?: boolean
}>()

// Emits
const emit = defineEmits<{
  (e: 'loaded'): void
  (e: 'error', error: Error): void
}>()

// Chart refs
const salesChartRef = ref<HTMLElement>()
const orderChartRef = ref<HTMLElement>()
const userChartRef = ref<HTMLElement>()

// Chart instances
let salesChart: ECharts | null = null
let orderChart: ECharts | null = null
let userChart: ECharts | null = null

// Range selections
const salesRange = ref('7')
const orderRange = ref('7')
const userRange = ref('7')

// Chart data
const salesData = ref<ChartDataResponse | null>(null)
const orderData = ref<ChartDataResponse | null>(null)
const userData = ref<ChartDataResponse | null>(null)

// Loading states
const loading = ref({
  sales: false,
  order: false,
  user: false
})

/**
 * Generate date labels for the chart
 */
const generateDateLabels = (days: number): string[] => {
  const labels: string[] = []
  for (let i = days - 1; i >= 0; i--) {
    const date = new Date()
    date.setDate(date.getDate() - i)
    labels.push(`${date.getMonth() + 1}-${date.getDate().toString().padStart(2, '0')}`)
  }
  return labels
}

/**
 * Fetch sales chart data
 */
const fetchSalesData = async () => {
  loading.value.sales = true
  try {
    const days = parseInt(salesRange.value)
    const response = await getDashboardChartData('sales', days)
    salesData.value = response
    return response
  } catch {
    // Use mock data on error
    const days = parseInt(salesRange.value)
    return {
      labels: generateDateLabels(days),
      datasets: [{
        label: '销售额',
        data: Array.from({ length: days }, () => Math.floor(Math.random() * 8000) + 2000)
      }]
    }
  } finally {
    loading.value.sales = false
  }
}

/**
 * Fetch order chart data
 */
const fetchOrderData = async () => {
  loading.value.order = true
  try {
    const days = parseInt(orderRange.value)
    const response = await getDashboardChartData('orders', days)
    orderData.value = response
    return response
  } catch {
    // Use mock data on error
    const days = parseInt(orderRange.value)
    return {
      labels: generateDateLabels(days),
      datasets: [{
        label: '订单量',
        data: Array.from({ length: days }, () => Math.floor(Math.random() * 80) + 20)
      }]
    }
  } finally {
    loading.value.order = false
  }
}

/**
 * Fetch user chart data
 */
const fetchUserData = async () => {
  loading.value.user = true
  try {
    const days = parseInt(userRange.value)
    const response = await getDashboardChartData('users', days)
    userData.value = response
    return response
  } catch {
    // Use mock data on error
    const days = parseInt(userRange.value)
    const baseUsers = 500
    return {
      labels: generateDateLabels(days),
      datasets: [
        {
          label: '新增用户',
          data: Array.from({ length: days }, () => Math.floor(Math.random() * 30) + 5)
        },
        {
          label: '活跃用户',
          data: Array.from({ length: days }, () => Math.floor(Math.random() * 100) + 50)
        },
        {
          label: '累计用户',
          data: Array.from({ length: days }, (_, i) => baseUsers + i * 10 + Math.floor(Math.random() * 20))
        }
      ]
    }
  } finally {
    loading.value.user = false
  }
}

/**
 * Initialize sales chart
 */
const initSalesChart = () => {
  if (!salesChartRef.value) return
  salesChart = init(salesChartRef.value)
  updateSalesChart()
}

/**
 * Update sales chart with data
 */
const updateSalesChart = async () => {
  if (!salesChart) return
  
  const data = await fetchSalesData()
  
  salesChart.setOption({
    tooltip: {
      trigger: 'axis',
      formatter: (params: any) => {
        const item = params[0]
        return `${item.name}<br/>销售额: ¥${item.value.toLocaleString()}`
      }
    },
    grid: {
      left: 60,
      right: 20,
      bottom: 30,
      top: 20
    },
    xAxis: {
      type: 'category',
      data: data.labels,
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
          if (value >= 10000) return (value / 10000).toFixed(1) + '万'
          return value.toString()
        }
      }
    },
    series: [{
      name: '销售额',
      type: 'bar',
      data: data.datasets[0].data,
      itemStyle: {
        color: new graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: '#67c23a' },
          { offset: 1, color: '#95d475' }
        ]),
        borderRadius: [4, 4, 0, 0]
      },
      barWidth: '60%'
    }]
  })
}

/**
 * Initialize order chart
 */
const initOrderChart = () => {
  if (!orderChartRef.value) return
  orderChart = init(orderChartRef.value)
  updateOrderChart()
}

/**
 * Update order chart with data
 */
const updateOrderChart = async () => {
  if (!orderChart) return
  
  const data = await fetchOrderData()
  
  orderChart.setOption({
    tooltip: {
      trigger: 'axis',
      formatter: (params: any) => {
        const item = params[0]
        return `${item.name}<br/>订单量: ${item.value} 单`
      }
    },
    grid: {
      left: 50,
      right: 20,
      bottom: 30,
      top: 20
    },
    xAxis: {
      type: 'category',
      data: data.labels,
      boundaryGap: false,
      axisLine: { lineStyle: { color: '#e0e0e0' } },
      axisLabel: { color: '#666' }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      axisTick: { show: false },
      splitLine: { lineStyle: { color: '#f0f0f0' } },
      axisLabel: { color: '#666' }
    },
    series: [{
      name: '订单量',
      type: 'line',
      data: data.datasets[0].data,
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
      areaStyle: {
        color: new graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(64, 158, 255, 0.3)' },
          { offset: 1, color: 'rgba(64, 158, 255, 0.05)' }
        ])
      }
    }]
  })
}

/**
 * Initialize user chart
 */
const initUserChart = () => {
  if (!userChartRef.value) return
  userChart = init(userChartRef.value)
  updateUserChart()
}

/**
 * Update user chart with data
 */
const updateUserChart = async () => {
  if (!userChart) return
  
  const data = await fetchUserData()
  
  const colors = ['#409eff', '#e6a23c', '#67c23a']
  
  userChart.setOption({
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'cross' }
    },
    legend: {
      data: data.datasets.map(d => d.label),
      top: 0,
      textStyle: { color: '#666' }
    },
    grid: {
      left: 50,
      right: 20,
      bottom: 30,
      top: 40
    },
    xAxis: {
      type: 'category',
      data: data.labels,
      boundaryGap: false,
      axisLine: { lineStyle: { color: '#e0e0e0' } },
      axisLabel: { color: '#666' }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      axisTick: { show: false },
      splitLine: { lineStyle: { color: '#f0f0f0' } },
      axisLabel: { color: '#666' }
    },
    series: data.datasets.map((dataset, index) => ({
      name: dataset.label,
      type: 'line',
      data: dataset.data,
      smooth: true,
      symbol: 'circle',
      symbolSize: 6,
      lineStyle: {
        color: colors[index % colors.length],
        width: 2
      },
      itemStyle: {
        color: colors[index % colors.length]
      }
    })),
    color: colors
  })
}

/**
 * Handle window resize
 */
const handleResize = () => {
  salesChart?.resize()
  orderChart?.resize()
  userChart?.resize()
}

/**
 * Refresh all charts
 */
const refresh = async () => {
  await Promise.all([
    updateSalesChart(),
    updateOrderChart(),
    updateUserChart()
  ])
  emit('loaded')
}

/**
 * Dispose chart instances
 */
const disposeCharts = () => {
  salesChart?.dispose()
  orderChart?.dispose()
  userChart?.dispose()
  salesChart = null
  orderChart = null
  userChart = null
}

// Expose methods
defineExpose({
  refresh,
  updateSalesChart,
  updateOrderChart,
  updateUserChart
})

// Lifecycle
onMounted(async () => {
  await nextTick()
  initSalesChart()
  initOrderChart()
  initUserChart()
  window.addEventListener('resize', handleResize)
  
  if (props.autoLoad !== false) {
    emit('loaded')
  }
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  disposeCharts()
})
</script>

<style scoped lang="scss">
.dashboard-charts {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.chart-card {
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
  gap: 8px;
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

.chart-container {
  height: 300px;
  width: 100%;
}
</style>
