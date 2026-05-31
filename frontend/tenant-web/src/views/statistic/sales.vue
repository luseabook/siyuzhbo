<template>
  <div class="sales-statistics">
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

    <!-- 销售数据汇总 -->
    <el-row :gutter="20" class="stat-cards">
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">总销售额</div>
              <div class="stat-value">¥{{ formatMoney(stats.totalSales) }}</div>
              <div class="stat-compare" v-if="dateRange !== 'custom'">
                <span :class="stats.salesGrowth >= 0 ? 'up' : 'down'">
                  {{ stats.salesGrowth >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.salesGrowth).toFixed(1) }}%
                </span>
                <span class="compare-text">较上期</span>
              </div>
            </div>
            <div class="stat-icon sales">
              <el-icon><Money /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">总订单数</div>
              <div class="stat-value">{{ stats.totalOrders }}</div>
              <div class="stat-compare" v-if="dateRange !== 'custom'">
                <span :class="stats.ordersGrowth >= 0 ? 'up' : 'down'">
                  {{ stats.ordersGrowth >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.ordersGrowth).toFixed(1) }}%
                </span>
                <span class="compare-text">较上期</span>
              </div>
            </div>
            <div class="stat-icon orders">
              <el-icon><Document /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">客单价</div>
              <div class="stat-value">¥{{ formatMoney(stats.avgOrderAmount) }}</div>
              <div class="stat-compare">
                <span class="neutral">平均每单金额</span>
              </div>
            </div>
            <div class="stat-icon avg">
              <el-icon><TrendCharts /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">退款金额</div>
              <div class="stat-value refund">¥{{ formatMoney(stats.refundAmount) }}</div>
              <div class="stat-compare">
                <span class="neutral">退款 {{ stats.refundCount }} 笔</span>
              </div>
            </div>
            <div class="stat-icon refund">
              <el-icon><RefreshLeft /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 图表区域 -->
    <el-row :gutter="20" class="charts-row">
      <!-- 销售趋势图 -->
      <el-col :span="16">
        <el-card shadow="never" class="chart-card">
          <template #header>
            <div class="chart-header">
              <div class="chart-title">
                <span class="title-bar"></span>
                <span>销售趋势</span>
              </div>
              <el-radio-group v-model="trendType" size="small" @change="updateTrendChart">
                <el-radio-button label="sales">销售额</el-radio-button>
                <el-radio-button label="orders">订单量</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          <div ref="trendChartRef" class="chart-container" v-loading="loading.trend"></div>
        </el-card>
      </el-col>

      <!-- 商品销售排行 -->
      <el-col :span="8">
        <el-card shadow="never" class="rank-card">
          <template #header>
            <div class="chart-header">
              <div class="chart-title">
                <span class="title-bar"></span>
                <span>商品销售排行</span>
              </div>
              <el-radio-group v-model="rankRange" size="small" @change="fetchProductRank">
                <el-radio-button label="today">今日</el-radio-button>
                <el-radio-button label="7">7天</el-radio-button>
                <el-radio-button label="30">30天</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          <div class="rank-list" v-loading="loading.rank">
            <div v-if="productRankList.length === 0" class="empty-state">
              <el-empty description="暂无数据" :image-size="80" />
            </div>
            <div v-else>
              <div v-for="(item, index) in productRankList" :key="item.id" class="rank-item">
                <span :class="['rank-badge', `rank-${index + 1}`]">{{ index + 1 }}</span>
                <el-image :src="item.image" class="product-image" fit="cover">
                  <template #error>
                    <div class="image-placeholder">
                      <el-icon><Picture /></el-icon>
                    </div>
                  </template>
                </el-image>
                <div class="product-info">
                  <div class="product-name" :title="item.name">{{ item.name }}</div>
                  <div class="product-stats">
                    <span class="sales">销量: {{ item.sales }}</span>
                    <span class="amount">¥{{ formatMoney(item.amount) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 销售明细表格 -->
    <el-card shadow="never" class="detail-card">
      <template #header>
        <div class="chart-header">
          <div class="chart-title">
            <span class="title-bar"></span>
            <span>销售明细</span>
          </div>
          <el-button type="primary" :icon="Download" @click="handleExport">导出数据</el-button>
        </div>
      </template>
      <el-table :data="trendData" style="width: 100%" v-loading="loading.detail">
        <el-table-column prop="date" label="日期" width="120" />
        <el-table-column label="销售额" width="150" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.value) }}
          </template>
        </el-table-column>
        <el-table-column prop="count" label="订单数" width="100" align="right" />
        <el-table-column label="客单价" width="120" align="right">
          <template #default="{ row }">
            ¥{{ row.count > 0 ? formatMoney(row.value / row.count) : '0.00' }}
          </template>
        </el-table-column>
        <el-table-column label="环比" width="120" align="right">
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
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Money, Document, TrendCharts, RefreshLeft, Download, Picture } from '@element-plus/icons-vue'
import * as echarts from 'echarts'
import {
  getSalesStatistics,
  getProductSalesRank,
  type ProductRanking,
  type DailyStatistic
} from '@/api/statistic'
import { exportRowsToCsv } from '@/utils/csvExport'


// Date range selection
const dateRange = ref('30')
const customDateRange = ref<[string, string] | null>(null)

// Trend type selection
const trendType = ref('sales')

// Rank range selection
const rankRange = ref('30')

// Loading states
const loading = ref({
  stats: false,
  trend: false,
  rank: false,
  detail: false
})

// Statistics data
const stats = ref({
  totalSales: 0,
  totalOrders: 0,
  avgOrderAmount: 0,
  refundAmount: 0,
  refundCount: 0,
  salesGrowth: 0,
  ordersGrowth: 0
})

// Trend data
const trendData = ref<DailyStatistic[]>([])

// Product rank data
const productRankList = ref<ProductRanking[]>([])

// Chart refs
const trendChartRef = ref<HTMLElement>()
let trendChart: echarts.ECharts | null = null

/**
 * Format money value
 */
const formatMoney = (value: number | string | undefined | null): string => {
  if (value === undefined || value === null) return '0.00'
  // Convert string to number if needed
  const numValue = typeof value === 'string' ? parseFloat(value) : value
  if (isNaN(numValue)) return '0.00'
  if (numValue >= 10000) {
    return (numValue / 10000).toFixed(2) + '万'
  }
  return numValue.toFixed(2)
}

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
    fetchSalesData()
  }
}

/**
 * Handle custom date change
 */
const handleCustomDateChange = () => {
  if (customDateRange.value) {
    fetchSalesData()
  }
}

/**
 * Fetch sales statistics data
 */
const fetchSalesData = async () => {
  loading.value.stats = true
  loading.value.trend = true
  loading.value.detail = true

  try {
    const days = getDays()
    const response = await getSalesStatistics(days)
    
    // Convert string values to numbers if needed
    const toNumber = (val: any) => typeof val === 'string' ? parseFloat(val) || 0 : (val || 0)
    
    stats.value = {
      totalSales: toNumber(response.total_sales),
      totalOrders: toNumber(response.total_orders),
      avgOrderAmount: toNumber(response.avg_order_amount),
      refundAmount: toNumber(response.refund_amount),
      refundCount: toNumber(response.refund_count),
      salesGrowth: toNumber(response.sales_growth),
      ordersGrowth: toNumber(response.orders_growth)
    }
    
    trendData.value = response.trend || []
    updateTrendChart()
  } catch {
    // 显示空数据
    stats.value = {
      totalSales: 0,
      totalOrders: 0,
      avgOrderAmount: 0,
      refundAmount: 0,
      refundCount: 0,
      salesGrowth: 0,
      ordersGrowth: 0
    }
    trendData.value = []
    updateTrendChart()
  } finally {
    loading.value.stats = false
    loading.value.trend = false
    loading.value.detail = false
  }
}

/**
 * Fetch product sales rank
 */
const fetchProductRank = async () => {
  loading.value.rank = true
  try {
    const response = await getProductSalesRank(rankRange.value, 10)
    // Ensure response is an array
    productRankList.value = Array.isArray(response) ? response : []
  } catch {
    // 显示空数据
    productRankList.value = []
  } finally {
    loading.value.rank = false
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
  const data = trendType.value === 'sales'
    ? trendData.value.map(d => d.value)
    : trendData.value.map(d => d.count)

  const isSales = trendType.value === 'sales'
  const color = isSales ? '#67c23a' : '#409eff'
  const gradientColor = isSales
    ? ['rgba(103, 194, 58, 0.3)', 'rgba(103, 194, 58, 0.05)']
    : ['rgba(64, 158, 255, 0.3)', 'rgba(64, 158, 255, 0.05)']

  trendChart.setOption({
    tooltip: {
      trigger: 'axis',
      formatter: (params: any) => {
        const item = params[0]
        if (isSales) {
          return `${item.name}<br/>销售额: ¥${item.value.toLocaleString()}`
        }
        return `${item.name}<br/>订单量: ${item.value} 单`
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
          if (isSales && value >= 10000) return (value / 10000).toFixed(1) + '万'
          return value.toString()
        }
      }
    },
    series: [{
      name: isSales ? '销售额' : '订单量',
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
 * Get growth class for table
 */
const getGrowthClass = (row: DailyStatistic, index: number): string => {
  if (index >= trendData.value.length - 1) return 'neutral'
  const prevRow = trendData.value[index + 1]
  if (prevRow.value === 0) return 'neutral'
  const growth = ((row.value - prevRow.value) / prevRow.value) * 100
  return growth >= 0 ? 'up' : 'down'
}

/**
 * Get growth text for table
 */
const getGrowthText = (row: DailyStatistic, index: number): string => {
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
    sales: Number(row.value || 0).toFixed(2),
    orders: row.count,
    avg_order_amount: row.count > 0 ? (Number(row.value || 0) / row.count).toFixed(2) : '0.00',
    growth: getGrowthText(row, index)
  }))

  exportRowsToCsv(
    `sales_statistics_${dateRange.value}.csv`,
    [
      { header: '日期', key: 'date' },
      { header: '销售额', key: 'sales' },
      { header: '订单数', key: 'orders' },
      { header: '客单价', key: 'avg_order_amount' },
      { header: '环比', key: 'growth' }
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
}

// Lifecycle
onMounted(async () => {
  await nextTick()
  initTrendChart()
  fetchSalesData()
  fetchProductRank()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  trendChart?.dispose()
  trendChart = null
})
</script>


<style scoped lang="scss">
.sales-statistics {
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
    
    &.refund {
      color: #f56c6c;
    }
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
    
    &.sales { background: linear-gradient(135deg, #67c23a 0%, #95d475 100%); }
    &.orders { background: linear-gradient(135deg, #409eff 0%, #79bbff 100%); }
    &.avg { background: linear-gradient(135deg, #e6a23c 0%, #f3d19e 100%); }
    &.refund { background: linear-gradient(135deg, #f56c6c 0%, #fab6b6 100%); }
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

.rank-card {
  height: 100%;
  
  :deep(.el-card__header) {
    padding: 12px 20px;
    border-bottom: 1px solid #f0f0f0;
  }
  
  :deep(.el-card__body) {
    padding: 0;
  }
}

.rank-list {
  max-height: 400px;
  overflow-y: auto;
  
  .empty-state {
    padding: 40px 0;
  }
}

.rank-item {
  display: flex;
  align-items: center;
  padding: 12px 20px;
  border-bottom: 1px solid #f5f5f5;
  transition: background 0.3s;
  
  &:hover {
    background: #fafafa;
  }
  
  &:last-child {
    border-bottom: none;
  }
}

.rank-badge {
  width: 24px;
  height: 24px;
  line-height: 24px;
  text-align: center;
  border-radius: 50%;
  font-size: 12px;
  font-weight: bold;
  margin-right: 12px;
  flex-shrink: 0;
  
  &.rank-1 {
    background: linear-gradient(135deg, #ff6b6b, #ee5a5a);
    color: #fff;
  }
  &.rank-2 {
    background: linear-gradient(135deg, #ffa94d, #ff922b);
    color: #fff;
  }
  &.rank-3 {
    background: linear-gradient(135deg, #ffd43b, #fab005);
    color: #fff;
  }
  &.rank-4, &.rank-5, &.rank-6, &.rank-7, &.rank-8, &.rank-9, &.rank-10 {
    background: #e9ecef;
    color: #666;
  }
}

.product-image {
  width: 48px;
  height: 48px;
  border-radius: 4px;
  margin-right: 12px;
  flex-shrink: 0;
  background: #f5f7fa;
}

.image-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #c0c4cc;
  font-size: 20px;
}

.product-info {
  flex: 1;
  min-width: 0;
}

.product-name {
  font-size: 14px;
  color: #303133;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-stats {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  
  .sales {
    color: #909399;
  }
  
  .amount {
    color: #f56c6c;
    font-weight: 500;
  }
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
