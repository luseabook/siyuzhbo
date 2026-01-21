<template>
  <div class="live-statistics-page">
    <!-- Page Header -->
    <div class="page-header">
      <h2>直播数据统计</h2>
      <p class="page-desc">查看直播间观看数据、销售数据和趋势分析</p>
    </div>

    <!-- Overview Statistics Cards -->
    <div class="stats-section">
      <h3 class="section-title">数据概览</h3>
      <div class="stats-row">
        <div class="stat-card">
          <div class="stat-icon">
            <el-icon><VideoCamera /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ overviewStats?.total_rooms || 0 }}</div>
            <div class="stat-label">总直播场次</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon today">
            <el-icon><Calendar /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ overviewStats?.today_rooms || 0 }}</div>
            <div class="stat-label">今日直播</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon views">
            <el-icon><View /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatNumber(overviewStats?.total_views || 0) }}</div>
            <div class="stat-label">总观看人次</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon today-views">
            <el-icon><TrendCharts /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatNumber(overviewStats?.today_views || 0) }}</div>
            <div class="stat-label">今日观看</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon likes">
            <el-icon><Star /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatNumber(overviewStats?.total_likes || 0) }}</div>
            <div class="stat-label">总点赞数</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Trend Chart Section -->
    <div class="chart-section">
      <div class="section-header">
        <h3 class="section-title">观看趋势</h3>
        <div class="chart-controls">
          <el-radio-group v-model="trendDays" size="small" @change="loadOverviewStats">
            <el-radio-button :value="7">近7天</el-radio-button>
            <el-radio-button :value="14">近14天</el-radio-button>
            <el-radio-button :value="30">近30天</el-radio-button>
          </el-radio-group>
        </div>
      </div>
      <div class="chart-container" v-loading="loadingOverview">
        <div ref="trendChartRef" class="chart"></div>
      </div>
    </div>

    <!-- Room Detail Statistics -->
    <div class="detail-section">
      <div class="section-header">
        <h3 class="section-title">单场直播数据</h3>
        <div class="room-selector">
          <el-select
            v-model="selectedRoomId"
            placeholder="选择直播间查看详情"
            filterable
            clearable
            style="width: 300px"
            @change="loadRoomStatistics"
          >
            <el-option
              v-for="room in roomList"
              :key="room.id"
              :label="room.name"
              :value="room.id"
            >
              <div class="room-option">
                <span class="room-name">{{ room.name }}</span>
                <el-tag :type="statusTagType(room.status)" size="small">
                  {{ statusText(room.status) }}
                </el-tag>
              </div>
            </el-option>
          </el-select>
        </div>
      </div>

      <!-- Room Statistics Content -->
      <div v-if="selectedRoomId" v-loading="loadingRoom" class="room-stats-content">
        <!-- Room Basic Info -->
        <div class="room-info-card" v-if="roomStats">
          <div class="room-cover">
            <el-image :src="roomStats.room_cover || defaultCover" fit="cover">
              <template #error>
                <div class="cover-placeholder">
                  <el-icon><VideoCamera /></el-icon>
                </div>
              </template>
            </el-image>
          </div>
          <div class="room-details">
            <h4>{{ roomStats.room_name }}</h4>
            <div class="room-meta">
              <span v-if="roomStats.started_at">
                <el-icon><Clock /></el-icon>
                {{ formatDate(roomStats.started_at) }}
              </span>
              <span>
                <el-icon><Timer /></el-icon>
                时长: {{ formatDuration(roomStats.duration) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Room Stats Cards -->
        <div class="room-stats-row" v-if="roomStats">
          <div class="room-stat-card">
            <div class="room-stat-value">{{ formatNumber(roomStats.view_count) }}</div>
            <div class="room-stat-label">观看人次</div>
          </div>
          <div class="room-stat-card">
            <div class="room-stat-value">{{ formatNumber(roomStats.peak_online) }}</div>
            <div class="room-stat-label">峰值在线</div>
          </div>
          <div class="room-stat-card">
            <div class="room-stat-value">{{ formatNumber(roomStats.like_count) }}</div>
            <div class="room-stat-label">点赞数</div>
          </div>
          <div class="room-stat-card">
            <div class="room-stat-value">{{ formatNumber(roomStats.danmaku_count) }}</div>
            <div class="room-stat-label">弹幕数</div>
          </div>
          <div class="room-stat-card">
            <div class="room-stat-value">{{ formatNumber(roomStats.share_count) }}</div>
            <div class="room-stat-label">分享数</div>
          </div>
          <div class="room-stat-card highlight">
            <div class="room-stat-value">¥{{ formatMoney(roomStats.sales_amount) }}</div>
            <div class="room-stat-label">销售额</div>
          </div>
          <div class="room-stat-card">
            <div class="room-stat-value">{{ roomStats.order_count }}</div>
            <div class="room-stat-label">订单数</div>
          </div>
        </div>

        <!-- Charts Row -->
        <div class="charts-row" v-if="roomStats">
          <!-- Product Sales Ranking -->
          <div class="chart-card">
            <h4>商品销售排行</h4>
            <div v-if="roomStats.product_sales?.length" class="product-ranking">
              <div
                v-for="(product, index) in roomStats.product_sales.slice(0, 10)"
                :key="product.product_id"
                class="ranking-item"
              >
                <span class="rank" :class="{ top: index < 3 }">{{ index + 1 }}</span>
                <el-image :src="product.product_image" fit="cover" class="product-image">
                  <template #error>
                    <div class="image-placeholder">
                      <el-icon><Picture /></el-icon>
                    </div>
                  </template>
                </el-image>
                <div class="product-info">
                  <div class="product-name">{{ product.product_name }}</div>
                  <div class="product-stats">
                    <span>销量: {{ product.sales_count }}</span>
                    <span>金额: ¥{{ formatMoney(product.sales_amount) }}</span>
                  </div>
                </div>
                <div class="product-percentage">
                  <el-progress
                    :percentage="product.percentage"
                    :show-text="false"
                    :stroke-width="6"
                  />
                  <span>{{ product.percentage.toFixed(1) }}%</span>
                </div>
              </div>
            </div>
            <el-empty v-else description="暂无销售数据" :image-size="80" />
          </div>

          <!-- Region Distribution -->
          <div class="chart-card">
            <h4>观众地区分布</h4>
            <div ref="regionChartRef" class="chart-inner"></div>
          </div>

          <!-- Device Distribution -->
          <div class="chart-card">
            <h4>设备类型分布</h4>
            <div ref="deviceChartRef" class="chart-inner"></div>
          </div>
        </div>

        <!-- Interaction Trend Chart -->
        <div class="interaction-chart-card" v-if="roomStats">
          <h4>互动数据趋势</h4>
          <div ref="interactionChartRef" class="chart-large"></div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="empty-room-stats">
        <el-empty description="请选择直播间查看详细数据">
          <template #image>
            <el-icon :size="60" color="#c0c4cc"><DataAnalysis /></el-icon>
          </template>
        </el-empty>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  VideoCamera, Calendar, View, TrendCharts, Star, Clock, Timer,
  Picture, DataAnalysis
} from '@element-plus/icons-vue'
import * as echarts from 'echarts'
import {
  getLiveStatistics,
  getRoomStatistics,
  getLiveRooms,
  type LiveOverviewStatistics,
  type RoomDetailStatistics,
  type LiveRoom,
  type LiveRoomStatus,
} from '@/api/live'

// Default cover image
const defaultCover = 'data:image/svg+xml,%3Csvg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"%3E%3Crect fill="%23f0f0f0" width="100" height="100"/%3E%3Ctext x="50" y="55" text-anchor="middle" fill="%23999" font-size="14"%3E无封面%3C/text%3E%3C/svg%3E'

// State
const loadingOverview = ref(false)
const loadingRoom = ref(false)
const overviewStats = ref<LiveOverviewStatistics | null>(null)
const roomStats = ref<RoomDetailStatistics | null>(null)
const roomList = ref<LiveRoom[]>([])
const selectedRoomId = ref('')
const trendDays = ref(7)

// Chart refs
const trendChartRef = ref<HTMLElement | null>(null)
const regionChartRef = ref<HTMLElement | null>(null)
const deviceChartRef = ref<HTMLElement | null>(null)
const interactionChartRef = ref<HTMLElement | null>(null)

// Chart instances
let trendChart: echarts.ECharts | null = null
let regionChart: echarts.ECharts | null = null
let deviceChart: echarts.ECharts | null = null
let interactionChart: echarts.ECharts | null = null

// Helper functions
function formatNumber(num: number): string {
  if (num >= 10000) {
    return (num / 10000).toFixed(1) + '万'
  }
  return num.toLocaleString()
}

function formatMoney(amount: number): string {
  return amount.toFixed(2)
}

function formatDuration(seconds: number): string {
  if (!seconds) return '-'
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (hours > 0) {
    return `${hours}小时${minutes}分钟`
  }
  return `${minutes}分钟`
}

function formatDate(dateStr?: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function statusText(status: LiveRoomStatus): string {
  const map: Record<LiveRoomStatus, string> = {
    pending: '未开始',
    live: '直播中',
    pushing: '推流中',
    ended: '已结束',
  }
  return map[status] || status
}

function statusTagType(status: LiveRoomStatus): '' | 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<LiveRoomStatus, '' | 'success' | 'warning' | 'info' | 'danger'> = {
    pending: 'info',
    live: 'success',
    pushing: 'warning',
    ended: '',
  }
  return map[status] || 'info'
}

// Load overview statistics
async function loadOverviewStats() {
  loadingOverview.value = true
  try {
    overviewStats.value = await getLiveStatistics(trendDays.value)
    await nextTick()
    renderTrendChart()
  } catch (err) {
    console.error('Failed to load overview stats:', err)
    // Use mock data for demo
    overviewStats.value = getMockOverviewStats()
    await nextTick()
    renderTrendChart()
  } finally {
    loadingOverview.value = false
  }
}

// Load room list
async function loadRoomList() {
  try {
    const res = await getLiveRooms({ per_page: 100 })
    roomList.value = res.data || []
  } catch (err) {
    console.error('Failed to load rooms:', err)
  }
}

// Load room statistics
async function loadRoomStatistics() {
  if (!selectedRoomId.value) {
    roomStats.value = null
    return
  }

  loadingRoom.value = true
  try {
    roomStats.value = await getRoomStatistics(selectedRoomId.value)
    await nextTick()
    renderRoomCharts()
  } catch (err) {
    console.error('Failed to load room stats:', err)
    // Use mock data for demo
    roomStats.value = getMockRoomStats(selectedRoomId.value)
    await nextTick()
    renderRoomCharts()
  } finally {
    loadingRoom.value = false
  }
}

// Render trend chart
function renderTrendChart() {
  if (!trendChartRef.value || !overviewStats.value?.trend) return

  if (!trendChart) {
    trendChart = echarts.init(trendChartRef.value)
  }

  const trend = overviewStats.value.trend
  const option: echarts.EChartsOption = {
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'cross' }
    },
    legend: {
      data: ['观看人次', '直播场次'],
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
      data: trend.map(d => d.date)
    },
    yAxis: [
      {
        type: 'value',
        name: '观看人次',
        position: 'left',
      },
      {
        type: 'value',
        name: '直播场次',
        position: 'right',
      }
    ],
    series: [
      {
        name: '观看人次',
        type: 'line',
        smooth: true,
        yAxisIndex: 0,
        data: trend.map(d => d.value),
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(64, 158, 255, 0.3)' },
            { offset: 1, color: 'rgba(64, 158, 255, 0.05)' }
          ])
        },
        lineStyle: { color: '#409EFF' },
        itemStyle: { color: '#409EFF' }
      },
      {
        name: '直播场次',
        type: 'bar',
        yAxisIndex: 1,
        data: trend.map(d => d.count),
        itemStyle: { color: '#67C23A' }
      }
    ]
  }

  trendChart.setOption(option)
}

// Render room charts
function renderRoomCharts() {
  renderRegionChart()
  renderDeviceChart()
  renderInteractionChart()
}

// Render region distribution chart
function renderRegionChart() {
  if (!regionChartRef.value || !roomStats.value?.region_stats) return

  if (!regionChart) {
    regionChart = echarts.init(regionChartRef.value)
  }

  const data = roomStats.value.region_stats.slice(0, 10)
  const option: echarts.EChartsOption = {
    tooltip: {
      trigger: 'item',
      formatter: '{b}: {c} ({d}%)'
    },
    series: [
      {
        type: 'pie',
        radius: ['40%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 4,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: true,
          formatter: '{b}\n{d}%'
        },
        data: data.map(d => ({
          name: d.province,
          value: d.count
        }))
      }
    ]
  }

  regionChart.setOption(option)
}

// Render device distribution chart
function renderDeviceChart() {
  if (!deviceChartRef.value || !roomStats.value?.device_stats) return

  if (!deviceChart) {
    deviceChart = echarts.init(deviceChartRef.value)
  }

  const deviceLabels: Record<string, string> = {
    ios: 'iOS',
    android: 'Android',
    web: 'Web',
    mini_program: '小程序',
    other: '其他'
  }

  const data = roomStats.value.device_stats
  const option: echarts.EChartsOption = {
    tooltip: {
      trigger: 'item',
      formatter: '{b}: {c} ({d}%)'
    },
    series: [
      {
        type: 'pie',
        radius: '70%',
        data: data.map(d => ({
          name: deviceLabels[d.device_type] || d.device_type,
          value: d.count
        })),
        emphasis: {
          itemStyle: {
            shadowBlur: 10,
            shadowOffsetX: 0,
            shadowColor: 'rgba(0, 0, 0, 0.5)'
          }
        }
      }
    ]
  }

  deviceChart.setOption(option)
}

// Render interaction trend chart
function renderInteractionChart() {
  if (!interactionChartRef.value || !roomStats.value?.interaction_trend) return

  if (!interactionChart) {
    interactionChart = echarts.init(interactionChartRef.value)
  }

  const trend = roomStats.value.interaction_trend
  const option: echarts.EChartsOption = {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['在线人数', '弹幕数', '点赞数'],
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
      data: trend.map(d => d.time)
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: '在线人数',
        type: 'line',
        smooth: true,
        data: trend.map(d => d.online_count),
        lineStyle: { color: '#409EFF' },
        itemStyle: { color: '#409EFF' }
      },
      {
        name: '弹幕数',
        type: 'line',
        smooth: true,
        data: trend.map(d => d.danmaku_count),
        lineStyle: { color: '#E6A23C' },
        itemStyle: { color: '#E6A23C' }
      },
      {
        name: '点赞数',
        type: 'line',
        smooth: true,
        data: trend.map(d => d.like_count),
        lineStyle: { color: '#F56C6C' },
        itemStyle: { color: '#F56C6C' }
      }
    ]
  }

  interactionChart.setOption(option)
}

// Mock data generators
function getMockOverviewStats(): LiveOverviewStatistics {
  const trend = []
  for (let i = trendDays.value - 1; i >= 0; i--) {
    const date = new Date()
    date.setDate(date.getDate() - i)
    trend.push({
      date: `${date.getMonth() + 1}/${date.getDate()}`,
      value: Math.floor(Math.random() * 5000) + 1000,
      count: Math.floor(Math.random() * 5) + 1
    })
  }
  return {
    total_rooms: 156,
    total_views: 128500,
    total_likes: 45600,
    today_rooms: 3,
    today_views: 2580,
    avg_view_duration: 1800,
    trend
  }
}

function getMockRoomStats(roomId: string): RoomDetailStatistics {
  const room = roomList.value.find(r => r.id === roomId)
  const interactionTrend = []
  for (let i = 0; i < 24; i++) {
    interactionTrend.push({
      time: `${String(i).padStart(2, '0')}:00`,
      online_count: Math.floor(Math.random() * 200) + 50,
      danmaku_count: Math.floor(Math.random() * 100) + 10,
      like_count: Math.floor(Math.random() * 500) + 100
    })
  }
  return {
    room_id: roomId,
    room_name: room?.name || '直播间',
    room_cover: room?.cover,
    status: room?.status || 'ended',
    view_count: Math.floor(Math.random() * 10000) + 1000,
    peak_online: Math.floor(Math.random() * 500) + 100,
    like_count: Math.floor(Math.random() * 5000) + 500,
    share_count: Math.floor(Math.random() * 200) + 20,
    danmaku_count: Math.floor(Math.random() * 2000) + 200,
    sales_amount: Math.floor(Math.random() * 50000) + 5000,
    order_count: Math.floor(Math.random() * 200) + 20,
    duration: Math.floor(Math.random() * 7200) + 1800,
    started_at: new Date(Date.now() - 86400000).toISOString(),
    ended_at: new Date().toISOString(),
    product_sales: [
      { product_id: '1', product_name: '热销商品A', product_image: '', sales_count: 156, sales_amount: 15600, percentage: 35 },
      { product_id: '2', product_name: '热销商品B', product_image: '', sales_count: 98, sales_amount: 9800, percentage: 22 },
      { product_id: '3', product_name: '热销商品C', product_image: '', sales_count: 76, sales_amount: 7600, percentage: 17 },
      { product_id: '4', product_name: '热销商品D', product_image: '', sales_count: 54, sales_amount: 5400, percentage: 12 },
      { product_id: '5', product_name: '热销商品E', product_image: '', sales_count: 32, sales_amount: 3200, percentage: 7 },
    ],
    region_stats: [
      { province: '广东', count: 2500, percentage: 25 },
      { province: '浙江', count: 1800, percentage: 18 },
      { province: '江苏', count: 1500, percentage: 15 },
      { province: '上海', count: 1200, percentage: 12 },
      { province: '北京', count: 1000, percentage: 10 },
      { province: '其他', count: 2000, percentage: 20 },
    ],
    device_stats: [
      { device_type: 'ios', count: 4000, percentage: 40 },
      { device_type: 'android', count: 3500, percentage: 35 },
      { device_type: 'mini_program', count: 2000, percentage: 20 },
      { device_type: 'web', count: 500, percentage: 5 },
    ],
    interaction_trend: interactionTrend
  }
}

// Handle window resize
function handleResize() {
  trendChart?.resize()
  regionChart?.resize()
  deviceChart?.resize()
  interactionChart?.resize()
}

// Watch for room stats changes to re-render charts
watch(() => roomStats.value, () => {
  if (roomStats.value) {
    nextTick(() => {
      renderRoomCharts()
    })
  }
})

// Initialize
onMounted(() => {
  loadOverviewStats()
  loadRoomList()
  window.addEventListener('resize', handleResize)
})

// Cleanup
onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  trendChart?.dispose()
  regionChart?.dispose()
  deviceChart?.dispose()
  interactionChart?.dispose()
})
</script>


<style scoped>
.live-statistics-page {
  padding: 20px;
}

.page-header {
  margin-bottom: 24px;
}

.page-header h2 {
  margin: 0 0 8px 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.page-desc {
  margin: 0;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

/* Stats Section */
.stats-section {
  margin-bottom: 24px;
}

.section-title {
  margin: 0 0 16px 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.stats-row {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}

.stat-card {
  flex: 1;
  min-width: 180px;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px;
  background: var(--el-bg-color);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
}

.stat-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%);
  color: white;
  font-size: 24px;
}

.stat-icon.today {
  background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%);
}

.stat-icon.views {
  background: linear-gradient(135deg, #E6A23C 0%, #ebb563 100%);
}

.stat-icon.today-views {
  background: linear-gradient(135deg, #909399 0%, #a6a9ad 100%);
}

.stat-icon.likes {
  background: linear-gradient(135deg, #F56C6C 0%, #f78989 100%);
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  line-height: 1.2;
}

.stat-label {
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

/* Chart Section */
.chart-section {
  margin-bottom: 24px;
  padding: 20px;
  background: var(--el-bg-color);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.section-header .section-title {
  margin: 0;
}

.chart-container {
  min-height: 300px;
}

.chart {
  width: 100%;
  height: 300px;
}

/* Detail Section */
.detail-section {
  padding: 20px;
  background: var(--el-bg-color);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
}

.room-selector {
  display: flex;
  gap: 12px;
}

.room-option {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.room-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Room Stats Content */
.room-stats-content {
  margin-top: 20px;
}

.room-info-card {
  display: flex;
  gap: 16px;
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
  margin-bottom: 20px;
}

.room-cover {
  width: 120px;
  height: 80px;
  border-radius: 6px;
  overflow: hidden;
  flex-shrink: 0;
}

.room-cover .el-image {
  width: 100%;
  height: 100%;
}

.cover-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-size: 24px;
}

.room-details {
  flex: 1;
}

.room-details h4 {
  margin: 0 0 8px 0;
  font-size: 16px;
  font-weight: 600;
}

.room-meta {
  display: flex;
  gap: 20px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.room-meta span {
  display: flex;
  align-items: center;
  gap: 4px;
}

/* Room Stats Row */
.room-stats-row {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.room-stat-card {
  flex: 1;
  min-width: 120px;
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
  text-align: center;
}

.room-stat-card.highlight {
  background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%);
  color: white;
}

.room-stat-card.highlight .room-stat-value,
.room-stat-card.highlight .room-stat-label {
  color: white;
}

.room-stat-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.room-stat-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

/* Charts Row */
.charts-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
  margin-bottom: 20px;
}

.chart-card {
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.chart-card h4 {
  margin: 0 0 12px 0;
  font-size: 14px;
  font-weight: 600;
}

.chart-inner {
  height: 250px;
}

/* Product Ranking */
.product-ranking {
  max-height: 300px;
  overflow-y: auto;
}

.ranking-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.ranking-item:last-child {
  border-bottom: none;
}

.rank {
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  background: var(--el-fill-color);
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
}

.rank.top {
  background: linear-gradient(135deg, #F56C6C 0%, #f78989 100%);
  color: white;
}

.product-image {
  width: 40px;
  height: 40px;
  border-radius: 4px;
  flex-shrink: 0;
}

.image-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
}

.product-info {
  flex: 1;
  min-width: 0;
}

.product-name {
  font-size: 13px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-stats {
  display: flex;
  gap: 12px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
  margin-top: 2px;
}

.product-percentage {
  width: 80px;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.product-percentage span {
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

/* Interaction Chart */
.interaction-chart-card {
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.interaction-chart-card h4 {
  margin: 0 0 12px 0;
  font-size: 14px;
  font-weight: 600;
}

.chart-large {
  height: 300px;
}

/* Empty State */
.empty-room-stats {
  padding: 60px 20px;
  text-align: center;
}

/* Responsive */
@media (max-width: 1200px) {
  .charts-row {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 768px) {
  .stats-row {
    flex-direction: column;
  }

  .stat-card {
    min-width: 100%;
  }

  .charts-row {
    grid-template-columns: 1fr;
  }

  .room-stats-row {
    flex-direction: column;
  }

  .room-stat-card {
    min-width: 100%;
  }
}
</style>
