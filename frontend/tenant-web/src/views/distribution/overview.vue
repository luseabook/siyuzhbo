<template>
  <div class="distribution-overview-page">
    <!-- Page Header -->
    <div class="page-header">
      <h2>分销统计</h2>
      <p class="page-desc">查看分销推广数据概览、排行榜和趋势分析</p>
    </div>

    <!-- Overview Statistics Cards -->
    <div class="stats-section">
      <h3 class="section-title">数据概览</h3>
      <div class="stats-row" v-loading="loadingOverview">
        <!-- Promoter Stats -->
        <div class="stat-card">
          <div class="stat-icon promoter">
            <el-icon><User /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ overview?.total_promoters || 0 }}</div>
            <div class="stat-label">推广员总数</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon today">
            <el-icon><Plus /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ overview?.today_new_promoters || 0 }}</div>
            <div class="stat-label">今日新增</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon active">
            <el-icon><Check /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ overview?.active_promoters || 0 }}</div>
            <div class="stat-label">活跃推广员</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon pending">
            <el-icon><Clock /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ overview?.pending_promoters || 0 }}</div>
            <div class="stat-label">待审核</div>
          </div>
        </div>
      </div>

      <!-- Commission Stats -->
      <div class="stats-row" v-loading="loadingOverview">
        <div class="stat-card highlight">
          <div class="stat-icon commission">
            <el-icon><Money /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview?.total_commission || 0) }}</div>
            <div class="stat-label">总佣金</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon pending-commission">
            <el-icon><Timer /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview?.pending_commission || 0) }}</div>
            <div class="stat-label">待结算佣金</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon settled">
            <el-icon><CircleCheck /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview?.settled_commission || 0) }}</div>
            <div class="stat-label">已结算佣金</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon withdrawn">
            <el-icon><Wallet /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview?.withdrawn_commission || 0) }}</div>
            <div class="stat-label">已提现佣金</div>
          </div>
        </div>
      </div>

      <!-- Order Stats -->
      <div class="stats-row" v-loading="loadingOverview">
        <div class="stat-card">
          <div class="stat-icon orders">
            <el-icon><Document /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ overview?.total_promotion_orders || 0 }}</div>
            <div class="stat-label">推广订单总数</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon today-orders">
            <el-icon><DocumentAdd /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ overview?.today_promotion_orders || 0 }}</div>
            <div class="stat-label">今日推广订单</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon amount">
            <el-icon><Coin /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview?.total_promotion_amount || 0) }}</div>
            <div class="stat-label">推广订单总额</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon today-amount">
            <el-icon><TrendCharts /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview?.today_promotion_amount || 0) }}</div>
            <div class="stat-label">今日推广金额</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Charts and Rank Section -->
    <div class="content-section">
      <div class="content-row">
        <!-- Trend Chart -->
        <div class="chart-wrapper">
          <DistributionChart
            ref="chartRef"
            title="分销趋势"
            @period-change="handlePeriodChange"
            @date-change="handleDateChange"
          />
        </div>
        
        <!-- Rank -->
        <div class="rank-wrapper">
          <DistributionRank
            ref="rankRef"
            title="分销排行榜"
            :limit="10"
            :start-date="rankStartDate"
            :end-date="rankEndDate"
            @type-change="handleRankTypeChange"
          />
        </div>
      </div>
    </div>

    <!-- Quick Actions -->
    <div class="actions-section">
      <h3 class="section-title">快捷操作</h3>
      <div class="action-cards">
        <div class="action-card" @click="goToPromoters">
          <el-icon><User /></el-icon>
          <span>推广员管理</span>
        </div>
        <div class="action-card" @click="goToLevels">
          <el-icon><Medal /></el-icon>
          <span>等级管理</span>
        </div>
        <div class="action-card" @click="goToOrders">
          <el-icon><Document /></el-icon>
          <span>推广订单</span>
        </div>
        <div class="action-card" @click="goToConfig">
          <el-icon><Setting /></el-icon>
          <span>分销配置</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  User, Plus, Check, Clock, Money, Timer, CircleCheck, Wallet,
  Document, DocumentAdd, Coin, TrendCharts, Medal, Setting
} from '@element-plus/icons-vue'
import {
  getDistributionOverview,
  type DistributionOverview,
  type DistributionTrendPeriod,
  type DistributionRankType
} from '@/api/distribution'
import DistributionChart from '@/components/distribution/DistributionChart.vue'
import DistributionRank from '@/components/distribution/DistributionRank.vue'

const router = useRouter()

// State
const loadingOverview = ref(false)
const overview = ref<DistributionOverview | null>(null)
const chartRef = ref<InstanceType<typeof DistributionChart> | null>(null)
const rankRef = ref<InstanceType<typeof DistributionRank> | null>(null)

// Rank date range (default: last 30 days)
const rankStartDate = ref('')
const rankEndDate = ref('')

// Initialize rank date range
function initRankDateRange() {
  const end = new Date()
  const start = new Date()
  start.setDate(start.getDate() - 30)
  rankStartDate.value = start.toISOString().slice(0, 10)
  rankEndDate.value = end.toISOString().slice(0, 10)
}

// Format money
function formatMoney(amount: number | string | undefined | null): string {
  const num = typeof amount === 'string' ? parseFloat(amount) : (amount || 0)
  if (isNaN(num)) return '0.00'
  if (num >= 10000) {
    return (num / 10000).toFixed(2) + '万'
  }
  return num.toFixed(2)
}

// Load overview data
async function loadOverview() {
  loadingOverview.value = true
  try {
    const res = await getDistributionOverview()
    overview.value = res.overview
  } catch (error) {
    console.error('Failed to load distribution overview:', error)
  } finally {
    loadingOverview.value = false
  }
}

// Handle period change from chart
function handlePeriodChange(period: DistributionTrendPeriod) {
  console.log('Period changed:', period)
}

// Handle date change from chart
function handleDateChange(dates: [string, string] | null) {
  if (dates) {
    rankStartDate.value = dates[0]
    rankEndDate.value = dates[1]
    rankRef.value?.refresh()
  }
}

// Handle rank type change
function handleRankTypeChange(type: DistributionRankType) {
  console.log('Rank type changed:', type)
}

// Navigation functions
function goToPromoters() {
  router.push('/distribution/promoter')
}

function goToLevels() {
  router.push('/distribution/level')
}

function goToOrders() {
  router.push('/distribution/order')
}

function goToConfig() {
  router.push('/distribution/config')
}

// Refresh all data
function refreshAll() {
  loadOverview()
  chartRef.value?.refresh()
  rankRef.value?.refresh()
}

// Expose refresh method
defineExpose({
  refresh: refreshAll
})

onMounted(() => {
  initRankDateRange()
  loadOverview()
})
</script>

<style scoped>
.distribution-overview-page {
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
  margin-bottom: 16px;
}

.stats-row:last-child {
  margin-bottom: 0;
}

.stat-card {
  flex: 1;
  min-width: 200px;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px;
  background: var(--el-bg-color);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
  transition: box-shadow 0.3s;
}

.stat-card:hover {
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
}

.stat-card.highlight {
  background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%);
  border: none;
}

.stat-card.highlight .stat-value,
.stat-card.highlight .stat-label {
  color: white;
}

.stat-card.highlight .stat-icon {
  background: rgba(255, 255, 255, 0.2);
}

.stat-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  color: white;
  font-size: 24px;
}

.stat-icon.promoter {
  background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%);
}

.stat-icon.today {
  background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%);
}

.stat-icon.active {
  background: linear-gradient(135deg, #E6A23C 0%, #ebb563 100%);
}

.stat-icon.pending {
  background: linear-gradient(135deg, #909399 0%, #a6a9ad 100%);
}

.stat-icon.commission {
  background: rgba(255, 255, 255, 0.3);
}

.stat-icon.pending-commission {
  background: linear-gradient(135deg, #F56C6C 0%, #f78989 100%);
}

.stat-icon.settled {
  background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%);
}

.stat-icon.withdrawn {
  background: linear-gradient(135deg, #909399 0%, #a6a9ad 100%);
}

.stat-icon.orders {
  background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%);
}

.stat-icon.today-orders {
  background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%);
}

.stat-icon.amount {
  background: linear-gradient(135deg, #E6A23C 0%, #ebb563 100%);
}

.stat-icon.today-amount {
  background: linear-gradient(135deg, #F56C6C 0%, #f78989 100%);
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  line-height: 1.2;
}

.stat-label {
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

/* Content Section */
.content-section {
  margin-bottom: 24px;
}

.content-row {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 16px;
}

.chart-wrapper {
  min-width: 0;
}

.rank-wrapper {
  min-width: 0;
}

/* Actions Section */
.actions-section {
  margin-bottom: 24px;
}

.action-cards {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}

.action-card {
  flex: 1;
  min-width: 150px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 24px;
  background: var(--el-bg-color);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
  cursor: pointer;
  transition: all 0.3s;
}

.action-card:hover {
  border-color: var(--el-color-primary);
  box-shadow: 0 2px 12px rgba(64, 158, 255, 0.15);
}

.action-card .el-icon {
  font-size: 32px;
  color: var(--el-color-primary);
}

.action-card span {
  font-size: 14px;
  color: var(--el-text-color-primary);
}

/* Responsive */
@media (max-width: 1200px) {
  .content-row {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .stats-row {
    flex-direction: column;
  }

  .stat-card {
    min-width: 100%;
  }

  .action-cards {
    flex-direction: column;
  }

  .action-card {
    min-width: 100%;
  }
}
</style>
