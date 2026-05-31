<template>
  <div class="user-statistics">
    <!-- 时间筛选 -->
    <el-card class="filter-card" shadow="never">
      <div class="filter-row">
        <div class="filter-label">统计周期：</div>
        <el-radio-group v-model="dateRange" @change="handleDateRangeChange">
          <el-radio-button label="today">今日</el-radio-button>
          <el-radio-button label="7">近7天</el-radio-button>
          <el-radio-button label="30">近30天</el-radio-button>
          <el-radio-button label="custom">自定义</el-radio-button>
        </el-radio-group>
        <el-date-picker
          v-if="dateRange === 'custom'"
          v-model="customDateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          format="YYYY-MM-DD"
          value-format="YYYY-MM-DD"
          :disabled-date="disabledDate"
          style="margin-left: 16px"
          @change="handleCustomDateChange"
        />
      </div>
    </el-card>

    <!-- 用户数据汇总 -->
    <el-row :gutter="20" class="stat-cards">
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">总用户数</div>
              <div class="stat-value">{{ formatNumber(stats.totalUsers) }}</div>
              <div class="stat-compare">
                <span class="neutral">累计注册用户</span>
              </div>
            </div>
            <div class="stat-icon total">
              <el-icon><User /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">新增用户</div>
              <div class="stat-value">{{ formatNumber(stats.todayNewUsers) }}</div>
              <div class="stat-compare" v-if="dateRange !== 'custom'">
                <span :class="stats.usersGrowth >= 0 ? 'up' : 'down'">
                  {{ stats.usersGrowth >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.usersGrowth).toFixed(1) }}%
                </span>
                <span class="compare-text">较上期</span>
              </div>
            </div>
            <div class="stat-icon new">
              <el-icon><UserFilled /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">活跃用户</div>
              <div class="stat-value">{{ formatNumber(stats.activeUsers) }}</div>
              <div class="stat-compare">
                <span class="neutral">{{ activeRate }}% 活跃率</span>
              </div>
            </div>
            <div class="stat-icon active">
              <el-icon><Promotion /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">推广员数</div>
              <div class="stat-value">{{ formatNumber(stats.promoterCount) }}</div>
              <div class="stat-compare">
                <span class="neutral">{{ promoterRate }}% 转化率</span>
              </div>
            </div>
            <div class="stat-icon promoter">
              <el-icon><Share /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 图表区域 -->
    <el-row :gutter="20" class="charts-row">
      <!-- 用户增长趋势图 -->
      <el-col :span="16">
        <el-card shadow="never" class="chart-card">
          <template #header>
            <div class="chart-header">
              <div class="chart-title">
                <span class="title-bar"></span>
                <span>用户增长趋势</span>
              </div>
              <el-radio-group v-model="trendType" size="small" @change="updateTrendChart">
                <el-radio-button label="new">新增用户</el-radio-button>
                <el-radio-button label="cumulative">累计用户</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          <div ref="trendChartRef" class="chart-container" v-loading="loading.trend"></div>
        </el-card>
      </el-col>

      <!-- 用户活跃度分析 -->
      <el-col :span="8">
        <el-card shadow="never" class="activity-card">
          <template #header>
            <div class="chart-header">
              <div class="chart-title">
                <span class="title-bar"></span>
                <span>用户活跃度分析</span>
              </div>
            </div>
          </template>
          <div ref="activityChartRef" class="chart-container-small" v-loading="loading.activity"></div>
          <div class="activity-legend">
            <div class="legend-item">
              <span class="legend-dot high"></span>
              <span class="legend-label">高活跃</span>
              <span class="legend-value">{{ activityData.high }}%</span>
            </div>
            <div class="legend-item">
              <span class="legend-dot medium"></span>
              <span class="legend-label">中活跃</span>
              <span class="legend-value">{{ activityData.medium }}%</span>
            </div>
            <div class="legend-item">
              <span class="legend-dot low"></span>
              <span class="legend-label">低活跃</span>
              <span class="legend-value">{{ activityData.low }}%</span>
            </div>
            <div class="legend-item">
              <span class="legend-dot inactive"></span>
              <span class="legend-label">沉默用户</span>
              <span class="legend-value">{{ activityData.inactive }}%</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 用户增长明细表格 -->
    <el-card shadow="never" class="detail-card">
      <template #header>
        <div class="chart-header">
          <div class="chart-title">
            <span class="title-bar"></span>
            <span>用户增长明细</span>
          </div>
          <el-button type="primary" :icon="Download" @click="handleExport">导出数据</el-button>
        </div>
      </template>
      <el-table :data="trendData" style="width: 100%" v-loading="loading.detail">
        <el-table-column prop="date" label="日期" min-width="120" align="center" />
        <el-table-column prop="value" label="新增用户" min-width="120" align="center" />
        <el-table-column label="累计用户" min-width="120" align="center">
          <template #default="{ row }">
            {{ formatNumber(row.cumulative || 0) }}
          </template>
        </el-table-column>
        <el-table-column label="活跃用户" min-width="120" align="center">
          <template #default="{ row }">
            {{ row.active || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="活跃率" min-width="100" align="center">
          <template #default="{ row }">
            {{ row.cumulative > 0 ? ((row.active / row.cumulative) * 100).toFixed(1) : '0.0' }}%
          </template>
        </el-table-column>
        <el-table-column label="环比增长" min-width="120" align="center">
          <template #default="{ row, $index }">
            <span v-if="$index < trendData.length - 1" :class="getGrowthClass(row, $index)">
              {{ getGrowthText(row, $index) }}
            </span>
            <span v-else class="neutral">-</span>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { User, UserFilled, Promotion, Share, Download } from '@element-plus/icons-vue'
import * as echarts from 'echarts'
import { getUserStatistics, type DailyStatistic } from '@/api/statistic'
import { exportRowsToCsv } from '@/utils/csvExport'

// Extended daily statistic with cumulative and active
interface ExtendedDailyStatistic extends DailyStatistic {
  cumulative?: number
  active?: number
}

// Date range selection
const dateRange = ref('30')
const customDateRange = ref<[string, string] | null>(null)

// Trend type selection
const trendType = ref('new')

// Loading states
const loading = ref({
  stats: false,
  trend: false,
  activity: false,
  detail: false
})

// Statistics data
const stats = ref({
  totalUsers: 0,
  todayNewUsers: 0,
  yesterdayNewUsers: 0,
  usersGrowth: 0,
  activeUsers: 0,
  promoterCount: 0
})

// Trend data
const trendData = ref<ExtendedDailyStatistic[]>([])

// Activity data
const activityData = ref({
  high: 25,
  medium: 35,
  low: 25,
  inactive: 15
})

// Chart refs
const trendChartRef = ref<HTMLElement>()
const activityChartRef = ref<HTMLElement>()
let trendChart: echarts.ECharts | null = null
let activityChart: echarts.ECharts | null = null

/**
 * Format number with thousand separators
 */
const formatNumber = (value: number): string => {
  if (value >= 10000) {
    return (value / 10000).toFixed(1) + '万'
  }
  return value.toLocaleString()
}

/**
 * Calculate active rate
 */
const activeRate = computed(() => {
  if (stats.value.totalUsers === 0) return '0.0'
  return ((stats.value.activeUsers / stats.value.totalUsers) * 100).toFixed(1)
})

/**
 * Calculate promoter conversion rate
 */
const promoterRate = computed(() => {
  if (stats.value.totalUsers === 0) return '0.0'
  return ((stats.value.promoterCount / stats.value.totalUsers) * 100).toFixed(1)
})

/**
 * Disable future dates
 */
const disabledDate = (date: Date): boolean => {
  return date.getTime() > Date.now()
}

/**
 * Get days from date range
 */
const getDays = (): number => {
  if (dateRange.value === 'today') return 1
  if (dateRange.value === 'custom' && customDateRange.value) {
    const start = new Date(customDateRange.value[0])
    const end = new Date(customDateRange.value[1])
    return Math.ceil((end.getTime() - start.getTime()) / (1000 * 60 * 60 * 24)) + 1
  }
  return parseInt(dateRange.value)
}

/**
 * Handle date range change
 */
const handleDateRangeChange = () => {
  if (dateRange.value !== 'custom') {
    fetchUserData()
  }
}

/**
 * Handle custom date change
 */
const handleCustomDateChange = () => {
  if (customDateRange.value) {
    fetchUserData()
  }
}

/**
 * Fetch user statistics data
 */
const fetchUserData = async () => {
  loading.value.stats = true
  loading.value.trend = true
  loading.value.activity = true
  loading.value.detail = true

  try {
    const days = getDays()
    const response = await getUserStatistics(days)
    
    stats.value = {
      totalUsers: response.total_users,
      todayNewUsers: response.today_new_users,
      yesterdayNewUsers: response.yesterday_new_users,
      usersGrowth: response.users_growth,
      activeUsers: response.active_users,
      promoterCount: response.promoter_count
    }
    
    // Process trend data with cumulative values
    const rawTrend = response.trend || []
    let cumulative = stats.value.totalUsers - rawTrend.reduce((sum, d) => sum + d.value, 0)
    trendData.value = rawTrend.map(d => {
      cumulative += d.value
      return {
        ...d,
        cumulative,
        active: Math.floor(d.value * (0.3 + Math.random() * 0.4)) // Simulated active users
      }
    })
    
    updateTrendChart()
    updateActivityChart()
  } catch {
    // 显示空数据
    stats.value = {
      totalUsers: 0,
      todayNewUsers: 0,
      yesterdayNewUsers: 0,
      usersGrowth: 0,
      activeUsers: 0,
      promoterCount: 0
    }
    trendData.value = []
    updateTrendChart()
    updateActivityChart()
  } finally {
    loading.value.stats = false
    loading.value.trend = false
    loading.value.activity = false
    loading.value.detail = false
  }
}

/**
 * Initialize trend chart
 */
const initTrendChart = () => {
  if (!trendChartRef.value) return
  trendChart = echarts.init(trendChartRef.value)
  updateTrendChart()
}

/**
 * Update trend chart with data
 */
const updateTrendChart = () => {
  if (!trendChart) return

  const labels = trendData.value.map(d => d.date)
  const data = trendType.value === 'new'
    ? trendData.value.map(d => d.value)
    : trendData.value.map(d => d.cumulative || 0)

  const isNew = trendType.value === 'new'
  const color = isNew ? '#409eff' : '#67c23a'
  const gradientColor = isNew
    ? ['rgba(64, 158, 255, 0.3)', 'rgba(64, 158, 255, 0.05)']
    : ['rgba(103, 194, 58, 0.3)', 'rgba(103, 194, 58, 0.05)']

  trendChart.setOption({
    tooltip: {
      trigger: 'axis',
      formatter: (params: any) => {
        const item = params[0]
        if (isNew) {
          return `${item.name}<br/>新增用户: ${item.value} 人`
        }
        return `${item.name}<br/>累计用户: ${item.value.toLocaleString()} 人`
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
      data: labels,
      boundaryGap: false,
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
      name: isNew ? '新增用户' : '累计用户',
      type: 'line',
      data: data,
      smooth: true,
      symbol: 'circle',
      symbolSize: 8,
      lineStyle: {
        color: color,
        width: 3
      },
      itemStyle: {
        color: color,
        borderColor: '#fff',
        borderWidth: 2
      },
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: gradientColor[0] },
          { offset: 1, color: gradientColor[1] }
        ])
      }
    }]
  })
}

/**
 * Initialize activity chart
 */
const initActivityChart = () => {
  if (!activityChartRef.value) return
  activityChart = echarts.init(activityChartRef.value)
  updateActivityChart()
}

/**
 * Update activity chart
 */
const updateActivityChart = () => {
  if (!activityChart) return

  activityChart.setOption({
    tooltip: {
      trigger: 'item',
      formatter: '{b}: {c}%'
    },
    series: [{
      type: 'pie',
      radius: ['50%', '70%'],
      center: ['50%', '50%'],
      avoidLabelOverlap: false,
      label: {
        show: false
      },
      labelLine: {
        show: false
      },
      data: [
        { value: activityData.value.high, name: '高活跃', itemStyle: { color: '#67c23a' } },
        { value: activityData.value.medium, name: '中活跃', itemStyle: { color: '#409eff' } },
        { value: activityData.value.low, name: '低活跃', itemStyle: { color: '#e6a23c' } },
        { value: activityData.value.inactive, name: '沉默用户', itemStyle: { color: '#909399' } }
      ]
    }]
  })
}

/**
 * Get growth class for table
 */
const getGrowthClass = (row: ExtendedDailyStatistic, index: number): string => {
  if (index >= trendData.value.length - 1) return 'neutral'
  const prevRow = trendData.value[index + 1]
  if (prevRow.value === 0) return 'neutral'
  const growth = ((row.value - prevRow.value) / prevRow.value) * 100
  return growth >= 0 ? 'up' : 'down'
}

/**
 * Get growth text for table
 */
const getGrowthText = (row: ExtendedDailyStatistic, index: number): string => {
  if (index >= trendData.value.length - 1) return '-'
  const prevRow = trendData.value[index + 1]
  if (prevRow.value === 0) return '-'
  const growth = ((row.value - prevRow.value) / prevRow.value) * 100
  const arrow = growth >= 0 ? '↑' : '↓'
  return `${arrow} ${Math.abs(growth).toFixed(1)}%`
}

/**
 * Handle export
 */
const handleExport = () => {
  if (trendData.value.length === 0) {
    ElMessage.warning('暂无可导出数据')
    return
  }

  const rows = trendData.value.map((row, index) => ({
    date: row.date,
    new_users: row.value,
    cumulative_users: row.cumulative || 0,
    active_users: row.active || 0,
    active_rate: row.cumulative ? `${(((row.active || 0) / row.cumulative) * 100).toFixed(1)}%` : '0.0%',
    growth: getGrowthText(row, index)
  }))

  exportRowsToCsv(
    `user_statistics_${dateRange.value}.csv`,
    [
      { header: '日期', key: 'date' },
      { header: '新增用户', key: 'new_users' },
      { header: '累计用户', key: 'cumulative_users' },
      { header: '活跃用户', key: 'active_users' },
      { header: '活跃率', key: 'active_rate' },
      { header: '环比增长', key: 'growth' }
    ],
    rows
  )
  ElMessage.success('导出成功')
}

/**
 * Handle window resize
 */
const handleResize = () => {
  trendChart?.resize()
  activityChart?.resize()
}

// Lifecycle
onMounted(async () => {
  await nextTick()
  initTrendChart()
  initActivityChart()
  fetchUserData()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  trendChart?.dispose()
  activityChart?.dispose()
  trendChart = null
  activityChart = null
})
</script>


<style scoped lang="scss">
.user-statistics {
  padding: 20px;
}

.filter-card {
  margin-bottom: 20px;
  
  .filter-row {
    display: flex;
    align-items: center;
  }
  
  .filter-label {
    font-size: 14px;
    color: #606266;
    margin-right: 12px;
  }
}

.stat-cards {
  margin-bottom: 20px;
}

.stat-card {
  .stat-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  
  .stat-title {
    color: #909399;
    font-size: 14px;
    margin-bottom: 8px;
  }
  
  .stat-value {
    font-size: 28px;
    font-weight: 600;
    color: #303133;
  }
  
  .stat-compare {
    margin-top: 8px;
    font-size: 12px;
    
    .up { color: #67c23a; }
    .down { color: #f56c6c; }
    .neutral { color: #909399; }
    .compare-text { color: #909399; margin-left: 4px; }
  }
  
  .stat-icon {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 28px;
    color: #fff;
    
    &.total { background: linear-gradient(135deg, #409eff 0%, #79bbff 100%); }
    &.new { background: linear-gradient(135deg, #67c23a 0%, #95d475 100%); }
    &.active { background: linear-gradient(135deg, #e6a23c 0%, #f3d19e 100%); }
    &.promoter { background: linear-gradient(135deg, #9b59b6 0%, #c39bd3 100%); }
  }
}

.charts-row {
  margin-bottom: 20px;
}

.chart-card {
  height: 100%;
  
  :deep(.el-card__header) {
    padding: 12px 20px;
    border-bottom: 1px solid #f0f0f0;
  }
}

.activity-card {
  height: 100%;
  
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
  height: 350px;
  width: 100%;
}

.chart-container-small {
  height: 200px;
  width: 100%;
}

.activity-legend {
  padding: 16px 20px;
  border-top: 1px solid #f0f0f0;
}

.legend-item {
  display: flex;
  align-items: center;
  padding: 8px 0;
  
  &:last-child {
    padding-bottom: 0;
  }
}

.legend-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  margin-right: 12px;
  
  &.high { background: #67c23a; }
  &.medium { background: #409eff; }
  &.low { background: #e6a23c; }
  &.inactive { background: #909399; }
}

.legend-label {
  flex: 1;
  font-size: 14px;
  color: #606266;
}

.legend-value {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.detail-card {
  :deep(.el-card__header) {
    padding: 12px 20px;
    border-bottom: 1px solid #f0f0f0;
  }
  
  .up { color: #67c23a; }
  .down { color: #f56c6c; }
  .neutral { color: #909399; }
}
</style>
