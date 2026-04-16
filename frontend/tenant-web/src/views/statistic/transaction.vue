<template>
  <!-- 交易统计页面 -->
  <div class="transaction-statistics">
    <!-- 今日交易概览 -->
    <el-card :bordered="false" shadow="never" class="stat-card today-card">
      <el-row>
        <!-- 左侧：今日订单金额 -->
        <el-col :xl="12" :lg="12" :md="12" :sm="24" :xs="24" class="left-section">
          <div class="today-amount">
            <div class="title">今日订单金额</div>
            <div class="price">
              ￥<span class="amount">{{ todayData?.left?.series?.[0]?.money || 0 }}</span>
            </div>
          </div>
          <div ref="todayChartRef" class="today-chart"></div>
        </el-col>
        
        <!-- 右侧：四个指标 -->
        <el-col :xl="12" :lg="12" :md="12" :sm="24" :xs="24" class="right-section">
          <div class="indicators-wrapper">
            <!-- 今日订单数 -->
            <div class="indicator-block">
              <div class="indicator-title">今日订单数</div>
              <div class="indicator-value">{{ todayData?.right?.today?.series?.[0]?.now_money || 0 }}</div>
              <div class="indicator-compare">
                <span>昨日：{{ todayData?.right?.today?.series?.[0]?.last_money || 0 }}</span>
                <span class="rate-text">
                  日环比：
                  <span :class="getRateClass(todayData?.right?.today?.series?.[0]?.rate)">
                    {{ formatRate(todayData?.right?.today?.series?.[0]?.rate) }}%
                  </span>
                  <el-icon :class="getRateClass(todayData?.right?.today?.series?.[0]?.rate)">
                    <CaretTop v-if="(todayData?.right?.today?.series?.[0]?.rate || 0) >= 0" />
                    <CaretBottom v-else />
                  </el-icon>
                </span>
              </div>
              <div ref="orderChartRef" class="mini-chart"></div>
              
              <div class="indicator-title">本月订单数</div>
              <div class="indicator-value">{{ todayData?.right?.month?.[0]?.now_money || 0 }}</div>
              <div class="indicator-compare">
                <span>上月：{{ todayData?.right?.month?.[0]?.last_money || 0 }}</span>
                <span class="rate-text">
                  月环比：
                  <span :class="getRateClass(todayData?.right?.month?.[0]?.rate)">
                    {{ formatRate(todayData?.right?.month?.[0]?.rate) }}%
                  </span>
                  <el-icon :class="getRateClass(todayData?.right?.month?.[0]?.rate)">
                    <CaretTop v-if="(todayData?.right?.month?.[0]?.rate || 0) >= 0" />
                    <CaretBottom v-else />
                  </el-icon>
                </span>
              </div>
            </div>
            
            <!-- 今日支付人数 -->
            <div class="indicator-block no-border">
              <div class="indicator-title">今日支付人数</div>
              <div class="indicator-value">{{ todayData?.right?.today?.series?.[1]?.now_money || 0 }}</div>
              <div class="indicator-compare">
                <span>昨日：{{ todayData?.right?.today?.series?.[1]?.last_money || 0 }}</span>
                <span class="rate-text">
                  日环比：
                  <span :class="getRateClass(todayData?.right?.today?.series?.[1]?.rate)">
                    {{ formatRate(todayData?.right?.today?.series?.[1]?.rate) }}%
                  </span>
                  <el-icon :class="getRateClass(todayData?.right?.today?.series?.[1]?.rate)">
                    <CaretTop v-if="(todayData?.right?.today?.series?.[1]?.rate || 0) >= 0" />
                    <CaretBottom v-else />
                  </el-icon>
                </span>
              </div>
              <div ref="payUserChartRef" class="mini-chart"></div>
              
              <div class="indicator-title">本月支付人数</div>
              <div class="indicator-value">{{ todayData?.right?.month?.[1]?.now_money || 0 }}</div>
              <div class="indicator-compare">
                <span>上月：{{ todayData?.right?.month?.[1]?.last_money || 0 }}</span>
                <span class="rate-text">
                  月环比：
                  <span :class="getRateClass(todayData?.right?.month?.[1]?.rate)">
                    {{ formatRate(todayData?.right?.month?.[1]?.rate) }}%
                  </span>
                  <el-icon :class="getRateClass(todayData?.right?.month?.[1]?.rate)">
                    <CaretTop v-if="(todayData?.right?.month?.[1]?.rate || 0) >= 0" />
                    <CaretBottom v-else />
                  </el-icon>
                </span>
              </div>
            </div>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 交易概况 -->
    <el-card :bordered="false" shadow="never" class="stat-card">
      <div class="card-header">
        <div class="header-title">交易概况</div>
        <div class="header-actions">
          <span class="filter-label">时间筛选：</span>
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
          <el-button type="primary" @click="onSearch">查询</el-button>
          <el-button type="primary" @click="onExport">导出</el-button>
        </div>
      </div>

      <!-- 交易指标卡片 -->
      <div class="stat-items">
        <div
          v-for="(item, index) in tradeList"
          :key="index"
          class="stat-item-wrapper"
        >
          <StatCard
            :name="item.name"
            :value="item.money"
            :percent="item.rate"
            :icon="item.icon"
            :color-index="index"
            :tooltip="item.desc"
          />
        </div>
      </div>

      <!-- 交易趋势图表 -->
      <div ref="trendChartRef" class="trend-chart" v-loading="loading.trend"></div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { CaretTop, CaretBottom } from '@element-plus/icons-vue'
import { LineChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent, ToolboxComponent } from 'echarts/components'
import { type ECharts, graphic, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import StatCard from './components/StatCard.vue'
import {
  getTradeTopData,
  getTradeBottomData,
  type TradeTopData,
  type TradeStatItem
} from '@/api/statistic'

use([LineChart, GridComponent, LegendComponent, TooltipComponent, ToolboxComponent, CanvasRenderer])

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

// 图标映射
const iconMap = [
  'iconyingyee', 'iconjiaoyijine', 'iconshangpinzhifujine', 'icongoumaihuiyuanjine',
  'iconchongzhijianshu', 'iconxianxiashouyinjine', 'iconzhichujine', 'iconyuezhifujine',
  'iconzhifuyongjinjine', 'iconshangpintuikuanjine'
]

const timeVal = ref<[string, string]>(['', ''])
const dataTime = ref('')
const todayData = ref<TradeTopData | null>(null)
const tradeList = ref<TradeStatItem[]>([])
const exportUrl = ref('')

const loading = reactive({ trend: false })

// 图表引用
const todayChartRef = ref<HTMLElement>()
const orderChartRef = ref<HTMLElement>()
const payUserChartRef = ref<HTMLElement>()
const trendChartRef = ref<HTMLElement>()
let charts: ECharts[] = []

function getRateClass(rate: number | undefined) {
  return (rate || 0) >= 0 ? 'up' : 'down'
}

function formatRate(rate: number | undefined) {
  return Math.floor(rate || 0)
}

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
  }
}

function onSearch() {
  fetchBottomData()
}

function onExport() {
  if (exportUrl.value) {
    window.location.href = exportUrl.value
  } else {
    ElMessage.warning('暂无导出数据')
  }
}

async function fetchTopData() {
  try {
    const res = await getTradeTopData('today')
    todayData.value = res
    renderTodayCharts(res)
  } catch {
    // API调用失败时显示空数据
    todayData.value = null
  }
}

async function fetchBottomData() {
  loading.trend = true
  try {
    const res = await getTradeBottomData(dataTime.value)
    res.series.forEach((item, i) => { item.icon = iconMap[i] || iconMap[0] })
    tradeList.value = res.series
    exportUrl.value = res.export
    renderTrendChart(res.x, res.series)
  } catch {
    // API调用失败时显示空数据
    tradeList.value = []
    exportUrl.value = ''
  } finally {
    loading.trend = false
  }
}

function renderTodayCharts(data: TradeTopData) {
  // 今日订单金额图表
  if (todayChartRef.value) {
    const chart = init(todayChartRef.value)
    charts.push(chart)
    
    const leftX = data.left?.x || []
    const todayValues = Object.values(data.left?.series?.[0]?.value || {}).map(Number)
    const yesterdayValues = Object.values(data.left?.series?.[1]?.value || {}).map(Number)
    
    chart.setOption({
      tooltip: { trigger: 'axis', formatter: (p: any) => `${p[0].axisValue}<br/>${p.map((i: any) => `${i.seriesName}: ￥${i.value}`).join('<br/>')}` },
      legend: { x: '1px', y: '10px', data: ['今天', '昨天'] },
      grid: { left: '0%', right: '4%', bottom: '3%', containLabel: true },
      xAxis: [{ boundaryGap: false, data: leftX, axisLine: { show: false }, show: false }],
      yAxis: { show: false },
      series: [
        { name: '今天', type: 'line', data: todayValues, symbol: 'none', smooth: true, areaStyle: { color: new graphic.LinearGradient(0,0,0,1,[{offset:0,color:'#5B8FF9'},{offset:0.5,color:'#fff'},{offset:1,color:'#fff'}]) }, itemStyle: { color: '#5B8FF9' } },
        { name: '昨天', type: 'line', data: yesterdayValues, symbol: 'none', smooth: true, areaStyle: { color: new graphic.LinearGradient(0,0,0,1,[{offset:0,color:'#BFBFBF'},{offset:0.5,color:'#fff'},{offset:1,color:'#fff'}]) }, itemStyle: { color: '#D9D9D9' } }
      ]
    })
  }
  
  // 今日订单数迷你图
  if (orderChartRef.value) {
    const chart = init(orderChartRef.value)
    charts.push(chart)
    const values = Object.values(data.right?.today?.series?.[0]?.value || {}).map(Number)
    renderMiniChart(chart, data.right?.today?.x || [], values)
  }
  
  // 今日支付人数迷你图
  if (payUserChartRef.value) {
    const chart = init(payUserChartRef.value)
    charts.push(chart)
    const values = Object.values(data.right?.today?.series?.[1]?.value || {}).map(Number)
    renderMiniChart(chart, data.right?.today?.x || [], values)
  }
}

function renderMiniChart(chart: ECharts, xData: string[], data: number[]) {
  chart.setOption({
    tooltip: { trigger: 'axis' },
    grid: { left: '0%', right: '4%', bottom: '3%', containLabel: true },
    xAxis: [{ type: 'category', boundaryGap: false, data: xData, axisLine: { show: false }, show: false }],
    yAxis: { show: false },
    series: [{
      name: '今天', type: 'line', data, symbol: 'none', smooth: true,
      areaStyle: { color: new graphic.LinearGradient(0,0,0,1,[{offset:0,color:'#5B8FF9'},{offset:0.5,color:'#fff'},{offset:1,color:'#fff'}]) },
      itemStyle: { color: '#5B8FF9' }
    }]
  })
}

function renderTrendChart(xAxis: string[], series: TradeStatItem[]) {
  if (!trendChartRef.value) return
  
  const chart = init(trendChartRef.value)
  charts.push(chart)
  
  const colors = ['#5B8FF9', '#5AD8A6', '#5D7092', '#F5222D', '#FFAB2B', '#B37FEB']
  const dataList = series.filter(item => item.type === 1)
  const legend = dataList.map(item => item.name)
  
  const seriesData = dataList.map((item, index) => ({
    name: item.name,
    type: 'line',
    data: Object.values(item.value).map(Number),
    itemStyle: { color: colors[index % colors.length] },
    smooth: true
  }))
  
  chart.setOption({
    tooltip: { trigger: 'axis', formatter: (p: any) => `${p[0].axisValue}<br/>${p.map((i: any) => `${i.seriesName}: ¥${i.value}`).join('<br/>')}` },
    legend: { x: 'center', data: legend },
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    toolbox: { show: true, right: '2%', feature: { saveAsImage: { name: '交易统计_' + Date.now() } } },
    xAxis: { type: 'category', boundaryGap: true, axisLabel: { interval: 0, rotate: 40, color: '#000000' }, data: xAxis },
    yAxis: { type: 'value', axisLine: { show: false }, axisTick: { show: false }, axisLabel: { color: '#7F8B9C' }, splitLine: { show: true, lineStyle: { color: '#F5F7F9' } } },
    series: seriesData
  })
}

function handleResize() {
  charts.forEach(c => c.resize())
}

onMounted(async () => {
  initDefaultTime()
  await nextTick()
  fetchTopData()
  fetchBottomData()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  charts.forEach(c => c.dispose())
  charts = []
})
</script>


<style scoped lang="scss">
.transaction-statistics {
  padding: 20px;
}

.stat-card {
  margin-bottom: 20px;
  
  :deep(.el-card__body) {
    padding: 20px;
  }
}

.today-card {
  .left-section {
    border-right: 1px solid rgba(0, 0, 0, 0.1);
    padding-right: 20px;
  }
  
  .today-amount {
    .title {
      font-size: 16px;
      color: #000;
      font-weight: 500;
      margin-bottom: 15px;
    }
    
    .price {
      font-size: 14px;
      
      .amount {
        font-style: normal;
        font-size: 21px;
        color: #000;
        font-weight: 600;
      }
    }
  }
  
  .today-chart {
    height: 200px;
    margin-top: 10px;
  }
  
  .right-section {
    padding-left: 20px;
  }
  
  .indicators-wrapper {
    display: flex;
  }
  
  .indicator-block {
    width: 50%;
    display: inline-block;
    border-right: 1px solid rgba(0, 0, 0, 0.1);
    padding-right: 15px;
    
    &.no-border {
      border-right: none;
      padding-left: 15px;
    }
  }
  
  .indicator-title {
    font-size: 14px;
    color: #666;
    margin-bottom: 10px;
  }
  
  .indicator-value {
    font-size: 20px;
    font-weight: 500;
    margin-bottom: 10px;
    margin-left: 5px;
  }
  
  .indicator-compare {
    font-size: 12px;
    color: #8c8c8c;
    margin-bottom: 5px;
    
    span {
      margin-right: 10px;
    }
    
    .rate-text {
      display: inline-flex;
      align-items: center;
    }
  }
  
  .mini-chart {
    height: 130px;
    margin-bottom: 15px;
  }
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 20px;
}

.header-title {
  font-size: 16px;
  color: rgba(0, 0, 0, 0.85);
  font-weight: 500;
}

.header-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.filter-label {
  font-size: 12px;
  color: #606266;
}

.date-picker {
  width: 240px;
}

.stat-items {
  display: flex;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.stat-item-wrapper {
  width: 20%;
  
  @media screen and (max-width: 1500px) {
    width: 25%;
  }
  
  @media screen and (max-width: 1200px) {
    width: 33.33%;
  }
  
  @media screen and (max-width: 900px) {
    width: 50%;
  }
}

.trend-chart {
  height: 400px;
  width: 100%;
}

.up {
  color: #F5222D;
}

.down {
  color: #39C15B;
}
</style>
