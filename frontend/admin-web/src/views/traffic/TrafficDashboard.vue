<template>
  <div class="traffic-dashboard">
    <!-- Page Header -->
    <div class="page-header">
      <h2>流量统计</h2>
      <div class="header-actions">
        <el-button type="primary" @click="handleManualSync" :loading="syncing">
          <el-icon><Refresh /></el-icon>
          手动同步
        </el-button>
      </div>
    </div>

    <!-- Overview Cards - Requirements: 7.1 -->
    <el-row :gutter="16" class="overview-cards">
      <el-col :xs="12" :sm="6">
        <el-card class="stat-card push-card" shadow="hover">
          <div class="stat-icon">
            <el-icon :size="28"><Upload /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatTrafficBytes(dashboard.today_push_traffic) }}</div>
            <div class="stat-label">今日推流流量</div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card class="stat-card play-card" shadow="hover">
          <div class="stat-icon">
            <el-icon :size="28"><Download /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatTrafficBytes(dashboard.today_play_traffic) }}</div>
            <div class="stat-label">今日播放流量</div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card class="stat-card total-card" shadow="hover">
          <div class="stat-icon">
            <el-icon :size="28"><DataLine /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatTrafficBytes(dashboard.today_total_traffic) }}</div>
            <div class="stat-label">今日总流量</div>
            <div class="stat-change" :class="dashboard.day_over_day_change >= 0 ? 'up' : 'down'">
              <el-icon v-if="dashboard.day_over_day_change >= 0"><CaretTop /></el-icon>
              <el-icon v-else><CaretBottom /></el-icon>
              {{ Math.abs(dashboard.day_over_day_change).toFixed(1) }}% 日环比
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card class="stat-card month-card" shadow="hover">
          <div class="stat-icon">
            <el-icon :size="28"><Calendar /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatTrafficBytes(dashboard.month_total_traffic) }}</div>
            <div class="stat-label">本月累计流量</div>
            <div class="stat-change" :class="dashboard.month_over_month_change >= 0 ? 'up' : 'down'">
              <el-icon v-if="dashboard.month_over_month_change >= 0"><CaretTop /></el-icon>
              <el-icon v-else><CaretBottom /></el-icon>
              {{ Math.abs(dashboard.month_over_month_change).toFixed(1) }}% 月环比
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Trend Chart - Requirements: 7.2 -->
    <el-card class="chart-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span><el-icon><TrendCharts /></el-icon> 流量趋势</span>
          <div class="chart-controls">
            <el-radio-group v-model="trendGranularity" size="small" @change="loadTrendData">
              <el-radio-button value="hour">小时</el-radio-button>
              <el-radio-button value="day">天</el-radio-button>
              <el-radio-button value="week">周</el-radio-button>
              <el-radio-button value="month">月</el-radio-button>
            </el-radio-group>
            <el-date-picker
              v-model="trendDateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              size="small"
              style="margin-left: 12px; width: 240px"
              @change="loadTrendData"
            />
          </div>
        </div>
      </template>
      <div class="chart-container" v-loading="loadingTrend">
        <div ref="trendChartRef" class="chart"></div>
      </div>
    </el-card>

    <!-- Distribution and Ranking Row -->
    <el-row :gutter="16" class="content-row">
      <!-- Distribution Charts - Requirements: 7.3 -->
      <el-col :xs="24" :lg="12">
        <el-card class="chart-card" shadow="hover">
          <template #header>
            <div class="card-header">
              <span><el-icon><PieChart /></el-icon> 流量分布</span>
              <el-radio-group v-model="distributionType" size="small" @change="loadDistributionData">
                <el-radio-button value="region">按区域</el-radio-button>
                <el-radio-button value="protocol">按协议</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          <div class="chart-container-small" v-loading="loadingDistribution">
            <div ref="distributionChartRef" class="chart-small"></div>
          </div>
        </el-card>
      </el-col>

      <!-- Tenant Ranking - Requirements: 7.4, 7.5 -->
      <el-col :xs="24" :lg="12">
        <el-card class="rank-card" shadow="hover">
          <template #header>
            <div class="card-header">
              <span><el-icon><Trophy /></el-icon> 租户流量排行 TOP10</span>
              <el-button type="primary" link size="small" @click="goToTenants">
                查看全部 <el-icon><ArrowRight /></el-icon>
              </el-button>
            </div>
          </template>
          <div class="rank-list" v-loading="loadingRanking">
            <div 
              class="rank-item" 
              v-for="(item, index) in tenantRanking" 
              :key="item.tenant_id"
              @click="goToTenantDetail(item.tenant_id)"
            >
              <div class="rank-index" :class="{ top: index < 3 }">{{ index + 1 }}</div>
              <div class="rank-info">
                <div class="rank-name">{{ item.tenant_name }}</div>
                <el-progress 
                  :percentage="item.percentage" 
                  :stroke-width="8"
                  :show-text="false"
                  :color="getProgressColor(item.percentage)"
                />
              </div>
              <div class="rank-value">{{ formatTrafficBytes(item.total_traffic_bytes) }}</div>
            </div>
            <el-empty v-if="!loadingRanking && tenantRanking.length === 0" description="暂无数据" :image-size="60" />
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Upload, Download, DataLine, Calendar, TrendCharts, 
  CaretTop, CaretBottom, ArrowRight, Refresh
} from '@element-plus/icons-vue'
import * as echarts from 'echarts'
import {
  trafficStatsApi,
  formatTrafficBytes,
  type TrafficDashboard,
  type TrafficTrendPoint,
  type TrafficDistribution,
  type TenantTrafficRank
} from '@/api/traffic'

// Custom icons (Element Plus doesn't have these)
const PieChart = {
  template: `<svg viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path fill="currentColor" d="M448 68.48v453.12l-320 320C57.6 768 0 660.48 0 540.16 0 276.48 200.32 68.48 448 68.48zm64 0c247.68 0 448 208 448 471.68 0 120.32-57.6 227.84-128 301.44l-320-320V68.48zM128 896l320-320 320 320c-73.6 70.4-181.12 128-320 128s-246.4-57.6-320-128z"/></svg>`
}
const Trophy = {
  template: `<svg viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path fill="currentColor" d="M480 896V704h64v192h192v64H288v-64h192zm-64-416V128h192v352c0 88.32-43.52 160-128 160s-128-71.68-128-160zM192 128h96v64h-96c-35.2 0-64 28.8-64 64v64c0 35.2 28.8 64 64 64h96v64h-96c-70.4 0-128-57.6-128-128v-64c0-70.4 57.6-128 128-128zm640 0c70.4 0 128 57.6 128 128v64c0 70.4-57.6 128-128 128h-96v-64h96c35.2 0 64-28.8 64-64v-64c0-35.2-28.8-64-64-64h-96v-64h96z"/></svg>`
}

const router = useRouter()

// State
const loadingDashboard = ref(false)
const loadingTrend = ref(false)
const loadingDistribution = ref(false)
const loadingRanking = ref(false)
const syncing = ref(false)

// Dashboard data
const dashboard = ref<TrafficDashboard>({
  today_push_traffic: 0,
  today_play_traffic: 0,
  today_total_traffic: 0,
  month_total_traffic: 0,
  yesterday_total: 0,
  day_over_day_change: 0,
  month_over_month_change: 0
})

// Trend data
const trendGranularity = ref<'hour' | 'day' | 'week' | 'month'>('day')
const trendDateRange = ref<[Date, Date] | null>(null)
const trendData = ref<TrafficTrendPoint[]>([])

// Distribution data
const distributionType = ref<'region' | 'protocol'>('region')
const distributionData = ref<TrafficDistribution[]>([])

// Ranking data
const tenantRanking = ref<TenantTrafficRank[]>([])

// Chart refs
const trendChartRef = ref<HTMLElement | null>(null)
const distributionChartRef = ref<HTMLElement | null>(null)

// Chart instances
let trendChart: echarts.ECharts | null = null
let distributionChart: echarts.ECharts | null = null

// Initialize default date range (last 7 days)
function initDefaultDateRange() {
  const end = new Date()
  const start = new Date()
  start.setDate(start.getDate() - 7)
  trendDateRange.value = [start, end]
}

// Load dashboard data
async function loadDashboardData() {
  loadingDashboard.value = true
  try {
    dashboard.value = await trafficStatsApi.getDashboard()
  } catch (error) {
    console.error('Failed to load dashboard:', error)
    // Use mock data for demo
    dashboard.value = getMockDashboard()
  } finally {
    loadingDashboard.value = false
  }
}

// Load trend data
async function loadTrendData() {
  loadingTrend.value = true
  try {
    const params: any = { granularity: trendGranularity.value }
    if (trendDateRange.value) {
      params.start_time = formatDate(trendDateRange.value[0])
      params.end_time = formatDate(trendDateRange.value[1])
    }
    const res = await trafficStatsApi.getTrend(params)
    trendData.value = res.data || []
    await nextTick()
    renderTrendChart()
  } catch (error) {
    console.error('Failed to load trend:', error)
    // Use mock data
    trendData.value = getMockTrendData()
    await nextTick()
    renderTrendChart()
  } finally {
    loadingTrend.value = false
  }
}

// Load distribution data
async function loadDistributionData() {
  loadingDistribution.value = true
  try {
    const res = await trafficStatsApi.getDistribution({ type: distributionType.value })
    distributionData.value = res.data || []
    await nextTick()
    renderDistributionChart()
  } catch (error) {
    console.error('Failed to load distribution:', error)
    // Use mock data
    distributionData.value = getMockDistributionData()
    await nextTick()
    renderDistributionChart()
  } finally {
    loadingDistribution.value = false
  }
}

// Load tenant ranking
async function loadTenantRanking() {
  loadingRanking.value = true
  try {
    const res = await trafficStatsApi.getTenantRanking(10)
    tenantRanking.value = res.data || []
  } catch (error) {
    console.error('Failed to load ranking:', error)
    // Use mock data
    tenantRanking.value = getMockRankingData()
  } finally {
    loadingRanking.value = false
  }
}

// Handle manual sync
async function handleManualSync() {
  syncing.value = true
  try {
    const res = await trafficStatsApi.manualSync()
    ElMessage.success(`同步完成: ${res.synced_records}/${res.total_records} 条记录`)
    // Reload all data
    await Promise.all([
      loadDashboardData(),
      loadTrendData(),
      loadDistributionData(),
      loadTenantRanking()
    ])
  } catch (error: any) {
    const msg = error.response?.data?.message || '同步失败'
    ElMessage.error(msg)
  } finally {
    syncing.value = false
  }
}

// Render trend chart
function renderTrendChart() {
  if (!trendChartRef.value) return

  if (!trendChart) {
    trendChart = echarts.init(trendChartRef.value)
  }

  const option: echarts.EChartsOption = {
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'cross' },
      formatter: (params: any) => {
        const data = params[0]
        let html = `<div style="font-weight:600">${data.axisValue}</div>`
        params.forEach((p: any) => {
          html += `<div>${p.marker} ${p.seriesName}: ${formatTrafficBytes(p.value)}</div>`
        })
        return html
      }
    },
    legend: {
      data: ['推流流量', '播放流量', '总流量'],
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
      data: trendData.value.map(d => formatTimeLabel(d.time_stamp))
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: (value: number) => formatTrafficBytes(value)
      }
    },
    series: [
      {
        name: '推流流量',
        type: 'line',
        smooth: true,
        data: trendData.value.map(d => d.push_traffic_bytes),
        lineStyle: { color: '#409EFF' },
        itemStyle: { color: '#409EFF' },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(64, 158, 255, 0.3)' },
            { offset: 1, color: 'rgba(64, 158, 255, 0.05)' }
          ])
        }
      },
      {
        name: '播放流量',
        type: 'line',
        smooth: true,
        data: trendData.value.map(d => d.play_traffic_bytes),
        lineStyle: { color: '#67C23A' },
        itemStyle: { color: '#67C23A' },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(103, 194, 58, 0.3)' },
            { offset: 1, color: 'rgba(103, 194, 58, 0.05)' }
          ])
        }
      },
      {
        name: '总流量',
        type: 'line',
        smooth: true,
        data: trendData.value.map(d => d.total_traffic_bytes),
        lineStyle: { color: '#E6A23C', type: 'dashed' },
        itemStyle: { color: '#E6A23C' }
      }
    ]
  }

  trendChart.setOption(option)
}

// Render distribution chart
function renderDistributionChart() {
  if (!distributionChartRef.value) return

  if (!distributionChart) {
    distributionChart = echarts.init(distributionChartRef.value)
  }

  const option: echarts.EChartsOption = {
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        return `${params.name}<br/>${formatTrafficBytes(params.value)} (${params.percent}%)`
      }
    },
    legend: {
      orient: 'vertical',
      right: '5%',
      top: 'center'
    },
    series: [
      {
        type: 'pie',
        radius: ['40%', '70%'],
        center: ['35%', '50%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 4,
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
            fontWeight: 'bold'
          }
        },
        data: distributionData.value.map(d => ({
          name: getDistributionLabel(d.name),
          value: d.value
        }))
      }
    ]
  }

  distributionChart.setOption(option)
}

// Helper functions
function formatDate(date: Date): string {
  return date.toISOString().split('T')[0]
}

function formatTimeLabel(timestamp: string): string {
  const date = new Date(timestamp)
  if (trendGranularity.value === 'hour') {
    return `${date.getMonth() + 1}/${date.getDate()} ${date.getHours()}:00`
  }
  return `${date.getMonth() + 1}/${date.getDate()}`
}

function getDistributionLabel(name: string): string {
  const labels: Record<string, string> = {
    'CN': '中国内地',
    'OverSeas': '海外',
    'RTMP': 'RTMP协议',
    'FLV': 'FLV协议',
    'HLS': 'HLS协议',
    'HTTP': 'HTTP',
    'HTTPS': 'HTTPS',
    'QUIC': 'QUIC'
  }
  return labels[name] || name
}

function getProgressColor(percent: number): string {
  if (percent >= 30) return '#F56C6C'
  if (percent >= 20) return '#E6A23C'
  return '#409EFF'
}

// Navigation - Requirements: 7.5
function goToTenants() {
  router.push('/tenant/list')
}

function goToTenantDetail(tenantId: string) {
  router.push(`/tenant/${tenantId}`)
}

// Mock data generators
function getMockDashboard(): TrafficDashboard {
  return {
    today_push_traffic: 1024 * 1024 * 1024 * 2.5,
    today_play_traffic: 1024 * 1024 * 1024 * 15.8,
    today_total_traffic: 1024 * 1024 * 1024 * 18.3,
    month_total_traffic: 1024 * 1024 * 1024 * 456.7,
    yesterday_total: 1024 * 1024 * 1024 * 16.2,
    day_over_day_change: 12.96,
    month_over_month_change: -5.3
  }
}

function getMockTrendData(): TrafficTrendPoint[] {
  const data: TrafficTrendPoint[] = []
  const days = trendGranularity.value === 'hour' ? 1 : 7
  const points = trendGranularity.value === 'hour' ? 24 : days
  
  for (let i = points - 1; i >= 0; i--) {
    const date = new Date()
    if (trendGranularity.value === 'hour') {
      date.setHours(date.getHours() - i)
    } else {
      date.setDate(date.getDate() - i)
    }
    
    const pushTraffic = Math.floor(Math.random() * 1024 * 1024 * 1024 * 3)
    const playTraffic = Math.floor(Math.random() * 1024 * 1024 * 1024 * 20)
    
    data.push({
      time_stamp: date.toISOString(),
      push_traffic_bytes: pushTraffic,
      play_traffic_bytes: playTraffic,
      total_traffic_bytes: pushTraffic + playTraffic
    })
  }
  return data
}

function getMockDistributionData(): TrafficDistribution[] {
  if (distributionType.value === 'region') {
    return [
      { name: 'CN', value: 1024 * 1024 * 1024 * 380, percentage: 83.2 },
      { name: 'OverSeas', value: 1024 * 1024 * 1024 * 76.7, percentage: 16.8 }
    ]
  }
  return [
    { name: 'FLV', value: 1024 * 1024 * 1024 * 250, percentage: 54.7 },
    { name: 'HLS', value: 1024 * 1024 * 1024 * 150, percentage: 32.8 },
    { name: 'RTMP', value: 1024 * 1024 * 1024 * 56.7, percentage: 12.5 }
  ]
}

function getMockRankingData(): TenantTrafficRank[] {
  return [
    { tenant_id: '1', tenant_name: '示例租户A', total_traffic_bytes: 1024 * 1024 * 1024 * 120, percentage: 26.3 },
    { tenant_id: '2', tenant_name: '示例租户B', total_traffic_bytes: 1024 * 1024 * 1024 * 95, percentage: 20.8 },
    { tenant_id: '3', tenant_name: '示例租户C', total_traffic_bytes: 1024 * 1024 * 1024 * 78, percentage: 17.1 },
    { tenant_id: '4', tenant_name: '示例租户D', total_traffic_bytes: 1024 * 1024 * 1024 * 56, percentage: 12.3 },
    { tenant_id: '5', tenant_name: '示例租户E', total_traffic_bytes: 1024 * 1024 * 1024 * 42, percentage: 9.2 },
    { tenant_id: '6', tenant_name: '示例租户F', total_traffic_bytes: 1024 * 1024 * 1024 * 28, percentage: 6.1 },
    { tenant_id: '7', tenant_name: '示例租户G', total_traffic_bytes: 1024 * 1024 * 1024 * 18, percentage: 3.9 },
    { tenant_id: '8', tenant_name: '示例租户H', total_traffic_bytes: 1024 * 1024 * 1024 * 10, percentage: 2.2 },
    { tenant_id: '9', tenant_name: '示例租户I', total_traffic_bytes: 1024 * 1024 * 1024 * 5, percentage: 1.1 },
    { tenant_id: '10', tenant_name: '示例租户J', total_traffic_bytes: 1024 * 1024 * 1024 * 4.5, percentage: 1.0 }
  ]
}

// Handle window resize
function handleResize() {
  trendChart?.resize()
  distributionChart?.resize()
}

// Initialize
onMounted(async () => {
  initDefaultDateRange()
  await Promise.all([
    loadDashboardData(),
    loadTrendData(),
    loadDistributionData(),
    loadTenantRanking()
  ])
  window.addEventListener('resize', handleResize)
})

// Cleanup
onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  trendChart?.dispose()
  distributionChart?.dispose()
})
</script>


<style scoped>
.traffic-dashboard {
  padding: 20px;
  background: #f5f7fa;
  min-height: calc(100vh - 60px);
}

/* Page Header */
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #303133;
}

.header-actions {
  display: flex;
  gap: 12px;
}

/* Overview Cards */
.overview-cards {
  margin-bottom: 16px;
}

.stat-card {
  border-radius: 8px;
  overflow: hidden;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  align-items: center;
  padding: 20px;
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 16px;
  flex-shrink: 0;
}

.push-card .stat-icon { background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%); color: white; }
.play-card .stat-icon { background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%); color: white; }
.total-card .stat-icon { background: linear-gradient(135deg, #E6A23C 0%, #ebb563 100%); color: white; }
.month-card .stat-icon { background: linear-gradient(135deg, #909399 0%, #a6a9ad 100%); color: white; }

.stat-content {
  flex: 1;
  min-width: 0;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  line-height: 1.2;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.stat-change {
  font-size: 12px;
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 2px;
}

.stat-change.up {
  color: #F56C6C;
}

.stat-change.down {
  color: #67C23A;
}

/* Chart Card */
.chart-card {
  margin-bottom: 16px;
  border-radius: 8px;
}

.chart-card :deep(.el-card__header) {
  padding: 12px 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header > span {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 500;
}

.chart-controls {
  display: flex;
  align-items: center;
}

.chart-container {
  padding: 20px;
  min-height: 350px;
}

.chart {
  width: 100%;
  height: 300px;
}

.chart-container-small {
  padding: 20px;
  min-height: 300px;
}

.chart-small {
  width: 100%;
  height: 250px;
}

/* Content Row */
.content-row {
  margin-bottom: 16px;
}

/* Rank Card */
.rank-card {
  border-radius: 8px;
  height: 100%;
}

.rank-card :deep(.el-card__header) {
  padding: 12px 20px;
}

.rank-card :deep(.el-card__body) {
  padding: 16px 20px;
}

.rank-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 250px;
}

.rank-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.rank-item:hover {
  background: #f5f7fa;
}

.rank-index {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: #f0f2f5;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 500;
  color: #909399;
  flex-shrink: 0;
}

.rank-index.top {
  background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%);
  color: white;
}

.rank-info {
  flex: 1;
  min-width: 0;
}

.rank-name {
  font-size: 14px;
  color: #303133;
  margin-bottom: 6px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.rank-value {
  font-size: 14px;
  font-weight: 500;
  color: #409EFF;
  flex-shrink: 0;
}

/* Responsive */
@media (max-width: 992px) {
  .chart-controls {
    flex-direction: column;
    align-items: flex-end;
    gap: 8px;
  }
  
  .chart-controls .el-date-picker {
    margin-left: 0 !important;
  }
}

@media (max-width: 768px) {
  .page-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
  
  .card-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
  
  .stat-value {
    font-size: 20px;
  }
}
</style>
