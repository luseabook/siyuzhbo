<template>
  <!-- 订单统计页面 -->
  <div class="order-statistics">
    <!-- 时间筛选 -->
    <el-card :bordered="false" shadow="never" class="filter-card">
      <el-form :label-width="labelWidth" :label-position="labelPosition" inline>
        <el-form-item label="选择时间：">
          <el-date-picker
            v-model="timeVal"
            type="datetimerange"
            :editable="false"
            :clearable="false"
            format="YYYY/MM/DD"
            value-format="YYYY/MM/DD"
            range-separator="-"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            :shortcuts="dateShortcuts"
            class="date-picker"
            @change="onTimeChange"
          />
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 指标卡片 -->
    <div class="cards-wrapper" v-loading="loading.basic">
      <el-row :gutter="20">
        <el-col :span="4" v-for="(item, index) in cardList" :key="index">
          <el-card :bordered="false" shadow="hover" class="stat-card-item">
            <div class="card-name">{{ item.name }}</div>
            <div class="card-value">{{ item.count }}</div>
          </el-card>
        </el-col>
      </el-row>
    </div>

    <!-- 营业趋势 -->
    <el-card :bordered="false" shadow="never" class="trend-card">
      <template #header>
        <span class="card-title">营业趋势</span>
      </template>
      <div ref="trendChartRef" class="trend-chart" v-loading="loading.trend"></div>
    </el-card>

    <!-- 订单来源分析 & 订单类型分析 -->
    <div class="analysis-row">
      <!-- 订单来源分析 -->
      <el-card :bordered="false" shadow="never" class="analysis-card">
        <template #header>
          <div class="analysis-header">
            <span class="card-title">订单来源分析</span>
            <div class="switch-btn" @click="channelShowChart = !channelShowChart">切换样式</div>
          </div>
        </template>
        <div class="analysis-content" v-loading="loading.channel">
          <!-- 饼图 -->
          <div v-if="channelShowChart" ref="channelChartRef" class="pie-chart"></div>
          <!-- 表格 -->
          <el-table v-else :data="channelList" highlight-row>
            <el-table-column type="index" label="序号" width="60" align="center" />
            <el-table-column prop="name" label="来源" min-width="80" align="center" />
            <el-table-column prop="value" label="订单量" width="100" align="center" />
            <el-table-column label="占比率" min-width="120" align="center">
              <template #default="{ row }">
                <div class="percent-box">
                  <div class="line">
                    <div class="bg"></div>
                    <div class="percent" :style="{ width: row.percent + '%' }"></div>
                  </div>
                  <div class="num">{{ row.percent }}%</div>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-card>

      <!-- 订单类型分析 -->
      <el-card :bordered="false" shadow="never" class="analysis-card">
        <template #header>
          <div class="analysis-header">
            <span class="card-title">订单类型分析</span>
            <div class="switch-btn" @click="typeShowChart = !typeShowChart">切换样式</div>
          </div>
        </template>
        <div class="analysis-content" v-loading="loading.type" style="max-height: 350px; overflow: auto;">
          <!-- 饼图 -->
          <div v-if="!typeShowChart" ref="typeChartRef" class="pie-chart"></div>
          <!-- 表格 -->
          <el-table v-else :data="typeList" highlight-row>
            <el-table-column type="index" label="序号" width="60" align="center" />
            <el-table-column prop="name" label="类型" min-width="80" align="center" />
            <el-table-column prop="value" label="金额" width="100" align="center" />
            <el-table-column label="占比率" min-width="120" align="center">
              <template #default="{ row }">
                <div class="percent-box">
                  <div class="line">
                    <div class="bg"></div>
                    <div class="percent" :style="{ width: row.percent + '%' }"></div>
                  </div>
                  <div class="num">{{ row.percent }}%</div>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { BarChart, LineChart, PieChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent, ToolboxComponent } from 'echarts/components'
import { type ECharts, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import {
  getOrderBasicStats,
  getOrderTrendData,
  getOrderChannelData,
  getOrderTypeData,
  type AnalysisItem
} from '@/api/statistic'

use([BarChart, LineChart, PieChart, GridComponent, LegendComponent, TooltipComponent, ToolboxComponent, CanvasRenderer])

// 日期快捷选项
const dateShortcuts = [
  { text: '今天', value: () => { const e = new Date(); const s = new Date(); s.setHours(0,0,0,0); return [s, e] } },
  { text: '昨天', value: () => { const e = new Date(); const s = new Date(); s.setDate(s.getDate()-1); s.setHours(0,0,0,0); e.setDate(e.getDate()-1); e.setHours(23,59,59,999); return [s, e] } },
  { text: '最近7天', value: () => { const e = new Date(); const s = new Date(); s.setDate(s.getDate()-6); return [s, e] } },
  { text: '最近30天', value: () => { const e = new Date(); const s = new Date(); s.setDate(s.getDate()-29); return [s, e] } },
  { text: '上月', value: () => { const e = new Date(); const s = new Date(); const d = new Date(s.getFullYear(), s.getMonth(), 0).getDate(); s.setMonth(s.getMonth()-1, 1); e.setMonth(e.getMonth()-1, d); return [s, e] } },
  { text: '本月', value: () => { const e = new Date(); const s = new Date(); s.setDate(1); return [s, e] } },
  { text: '本年', value: () => { const e = new Date(); const s = new Date(e.getFullYear(), 0, 1); return [s, e] } }
]

// 响应式布局
const isMobile = ref(window.innerWidth < 768)
const labelWidth = computed(() => isMobile.value ? undefined : 96)
const labelPosition = computed(() => isMobile.value ? 'top' : 'right')

const timeVal = ref<[string, string]>(['', ''])
const dataTime = ref('')

const loading = reactive({
  basic: false,
  trend: false,
  channel: false,
  type: false
})

// 指标卡片数据
const cardList = ref([
  { name: '支付订单数', count: 0 },
  { name: '实付金额', count: 0 },
  { name: '退款订单量', count: 0 },
  { name: '退款金额', count: 0 },
  { name: '用券金额', count: 0 },
  { name: '用券数量', count: 0 }
])

// 来源/类型分析
const channelShowChart = ref(true)
const typeShowChart = ref(false)
const channelList = ref<AnalysisItem[]>([])
const typeList = ref<AnalysisItem[]>([])

// 图表引用
const trendChartRef = ref<HTMLElement>()
const channelChartRef = ref<HTMLElement>()
const typeChartRef = ref<HTMLElement>()
let charts: ECharts[] = []

function initDefaultTime() {
  const end = new Date()
  const start = new Date()
  start.setDate(start.getDate() - 29)
  const fmt = (d: Date) => `${d.getFullYear()}/${String(d.getMonth()+1).padStart(2,'0')}/${String(d.getDate()).padStart(2,'0')}`
  timeVal.value = [fmt(start), fmt(end)]
  dataTime.value = timeVal.value.join('-')
}

function onTimeChange() {
  if (timeVal.value?.[0] && timeVal.value?.[1]) {
    dataTime.value = timeVal.value.join('-')
    fetchAllData()
  }
}

function fetchAllData() {
  fetchBasicStats()
  fetchTrendData()
  fetchChannelData()
  fetchTypeData()
}

async function fetchBasicStats() {
  loading.basic = true
  try {
    const res = await getOrderBasicStats(dataTime.value)
    cardList.value = [
      { name: '支付订单数', count: res.pay_count },
      { name: '实付金额', count: res.pay_price },
      { name: '退款订单量', count: res.refund_count },
      { name: '退款金额', count: res.refund_price },
      { name: '用券金额', count: res.coupon_price },
      { name: '用券数量', count: res.coupon_count }
    ]
  } catch {
    // API调用失败时显示空数据
    cardList.value = [
      { name: '支付订单数', count: 0 },
      { name: '实付金额', count: 0 },
      { name: '退款订单量', count: 0 },
      { name: '退款金额', count: 0 },
      { name: '用券金额', count: 0 },
      { name: '用券数量', count: 0 }
    ]
  } finally {
    loading.basic = false
  }
}

async function fetchTrendData() {
  loading.trend = true
  try {
    const res = await getOrderTrendData(dataTime.value)
    renderTrendChart(res.xAxis, res.series)
  } catch {
    // API调用失败时不渲染图表
  } finally {
    loading.trend = false
  }
}

async function fetchChannelData() {
  loading.channel = true
  try {
    const res = await getOrderChannelData(dataTime.value)
    channelList.value = res.list
    await nextTick()
    if (channelShowChart.value) renderPieChart('channel')
  } catch {
    // API调用失败时显示空数据
    channelList.value = []
  } finally {
    loading.channel = false
  }
}

async function fetchTypeData() {
  loading.type = true
  try {
    const res = await getOrderTypeData(dataTime.value)
    typeList.value = res.list
    await nextTick()
    if (!typeShowChart.value) renderPieChart('type')
  } catch {
    // API调用失败时显示空数据
    typeList.value = []
  } finally {
    loading.type = false
  }
}

function renderTrendChart(xAxis: string[], series: any[]) {
  if (!trendChartRef.value) return
  
  const chart = init(trendChartRef.value)
  charts.push(chart)
  
  const colors = ['#5B8FF9', '#5AD8A6', '#FFAB2B', '#5D7092']
  const legend = series.map(s => s.name)
  
  series.forEach((item, index) => {
    item.itemStyle = { color: colors[index % colors.length] }
    item.smooth = 0
  })
  
  chart.setOption({
    tooltip: { trigger: 'axis', axisPointer: { type: 'cross', label: { backgroundColor: '#6a7985' } } },
    legend: { x: 'center', data: legend },
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    toolbox: { feature: { saveAsImage: {} }, right: '5%' },
    xAxis: { type: 'category', boundaryGap: true, axisLabel: { interval: 0, rotate: 40, color: '#000000' }, data: xAxis },
    yAxis: { type: 'value', axisLine: { show: false }, axisTick: { show: false }, axisLabel: { color: '#7F8B9C' }, splitLine: { show: true, lineStyle: { color: '#F5F7F9' } } },
    series: series
  })
}

function renderPieChart(type: 'channel' | 'type') {
  const chartRef = type === 'channel' ? channelChartRef.value : typeChartRef.value
  const data = type === 'channel' ? channelList.value : typeList.value
  
  if (!chartRef) return
  
  const chart = init(chartRef)
  charts.push(chart)
  
  chart.setOption({
    tooltip: { trigger: 'item', formatter: '{b}: {c} ({d}%)' },
    legend: { orient: 'vertical', left: 'left' },
    series: [{
      type: 'pie',
      radius: '60%',
      data: data.map(item => ({ name: item.name, value: item.value })),
      emphasis: { itemStyle: { shadowBlur: 10, shadowOffsetX: 0, shadowColor: 'rgba(0, 0, 0, 0.5)' } }
    }]
  })
}

// 监听切换样式
watch(channelShowChart, async (val) => {
  await nextTick()
  if (val && channelChartRef.value) {
    renderPieChart('channel')
  }
})

watch(typeShowChart, async (val) => {
  await nextTick()
  if (!val && typeChartRef.value) {
    renderPieChart('type')
  }
})

function handleResize() {
  isMobile.value = window.innerWidth < 768
  charts.forEach(c => c.resize())
}

onMounted(async () => {
  initDefaultTime()
  await nextTick()
  fetchAllData()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  charts.forEach(c => c.dispose())
  charts = []
})
</script>


<style scoped lang="scss">
.order-statistics {
  padding: 20px;
}

.filter-card {
  margin-bottom: 20px;
  
  :deep(.el-card__body) {
    padding: 15px 20px;
  }
  
  .date-picker {
    width: 240px;
  }
}

.cards-wrapper {
  margin-bottom: 20px;
  
  .stat-card-item {
    text-align: center;
    
    :deep(.el-card__body) {
      padding: 20px 15px;
    }
    
    .card-name {
      font-size: 14px;
      color: #666;
      margin-bottom: 10px;
    }
    
    .card-value {
      font-size: 24px;
      font-weight: 600;
      color: #303133;
    }
  }
}

.trend-card {
  margin-bottom: 20px;
  
  :deep(.el-card__header) {
    padding: 15px 20px;
    border-bottom: 1px solid #f0f0f0;
  }
  
  .card-title {
    font-size: 16px;
    font-weight: 500;
    color: rgba(0, 0, 0, 0.85);
  }
  
  .trend-chart {
    height: 400px;
    width: 100%;
  }
}

.analysis-row {
  display: flex;
  flex-wrap: nowrap;
  gap: 10px;
}

.analysis-card {
  flex: 1;
  
  :deep(.el-card__header) {
    padding: 15px 20px;
    border-bottom: 1px solid #f0f0f0;
  }
  
  .analysis-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  
  .card-title {
    font-size: 16px;
    font-weight: 500;
    color: rgba(0, 0, 0, 0.85);
  }
  
  .switch-btn {
    border: 1px solid #ccc;
    border-radius: 15px;
    padding: 2px 10px;
    cursor: pointer;
    font-size: 12px;
    color: #666;
    
    &:hover {
      border-color: #409eff;
      color: #409eff;
    }
  }
  
  .analysis-content {
    margin-top: 10px;
  }
  
  .pie-chart {
    height: 300px;
    width: 100%;
  }
}

.percent-box {
  display: flex;
  align-items: center;
  padding-right: 10px;
}

.line {
  flex: 1;
  position: relative;
  height: 8px;
}

.bg {
  position: absolute;
  width: 100%;
  height: 8px;
  border-radius: 8px;
  background-color: #f2f2f2;
}

.percent {
  position: absolute;
  border-radius: 5px;
  height: 8px;
  background-color: cornflowerblue;
  z-index: 9999;
}

.num {
  white-space: nowrap;
  margin: 0 0 0 10px;
  width: 50px;
  font-size: 12px;
}
</style>
