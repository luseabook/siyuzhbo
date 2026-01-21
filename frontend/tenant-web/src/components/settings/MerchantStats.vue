<template>
  <el-dialog
    v-model="dialogVisible"
    :title="`商户统计 - ${merchant?.name || ''}`"
    width="800px"
    :close-on-click-modal="true"
    @close="handleClose"
  >
    <div v-loading="loading" class="merchant-stats">
      <!-- 健康状态卡片 -->
      <div class="health-card" :class="healthClass">
        <div class="health-icon">
          <el-icon v-if="isHealthy" :size="32"><CircleCheck /></el-icon>
          <el-icon v-else-if="isWarning" :size="32"><Warning /></el-icon>
          <el-icon v-else :size="32"><CircleClose /></el-icon>
        </div>
        <div class="health-info">
          <div class="health-status">{{ healthText }}</div>
          <div class="health-desc">{{ healthDesc }}</div>
        </div>
        <div class="health-rate">
          <div class="rate-value">{{ formatPercent(summary?.avg_success_rate) }}</div>
          <div class="rate-label">平均成功率</div>
        </div>
      </div>

      <!-- 统计概览 -->
      <div class="stats-overview">
        <div class="stat-item">
          <div class="stat-value">{{ summary?.total_count || 0 }}</div>
          <div class="stat-label">总交易笔数</div>
        </div>
        <div class="stat-item success">
          <div class="stat-value">{{ summary?.success_count || 0 }}</div>
          <div class="stat-label">成功笔数</div>
        </div>
        <div class="stat-item danger">
          <div class="stat-value">{{ summary?.failure_count || 0 }}</div>
          <div class="stat-label">失败笔数</div>
        </div>
        <div class="stat-item">
          <div class="stat-value">¥{{ formatAmount(summary?.total_amount) }}</div>
          <div class="stat-label">总交易金额</div>
        </div>
      </div>

      <!-- 今日统计 -->
      <div class="section">
        <div class="section-title">今日统计</div>
        <div class="today-stats" v-if="todayStats">
          <el-descriptions :column="3" border>
            <el-descriptions-item label="交易笔数">{{ todayStats.total_count }}</el-descriptions-item>
            <el-descriptions-item label="成功笔数">
              <span class="success-text">{{ todayStats.success_count }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="失败笔数">
              <span class="danger-text">{{ todayStats.failure_count }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="成功率">
              <el-tag :type="getSuccessRateType(todayStats.success_rate)" size="small">
                {{ formatPercent(todayStats.success_rate) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="交易金额">¥{{ formatAmount(todayStats.total_amount) }}</el-descriptions-item>
            <el-descriptions-item label="成功金额">¥{{ formatAmount(todayStats.success_amount) }}</el-descriptions-item>
            <el-descriptions-item label="限额使用率">
              <el-progress
                :percentage="Math.round(todayStats.daily_limit_usage * 100)"
                :status="getLimitUsageStatus(todayStats.daily_limit_usage)"
                :stroke-width="10"
                style="width: 150px"
              />
            </el-descriptions-item>
            <el-descriptions-item label="风险评分">
              <el-tag :type="getRiskScoreType(todayStats.risk_score)" size="small">
                {{ todayStats.risk_score }}/100
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="最近失败原因" :span="1">
              <span v-if="todayStats.last_fail_reason" class="fail-reason">
                {{ todayStats.last_fail_reason }}
              </span>
              <span v-else class="no-data">无</span>
            </el-descriptions-item>
          </el-descriptions>
        </div>
        <el-empty v-else description="今日暂无交易数据" :image-size="60" />
      </div>

      <!-- 趋势图表 -->
      <div class="section">
        <div class="section-title">
          近期趋势
          <el-radio-group v-model="chartDays" size="small" @change="loadStats">
            <el-radio-button :value="7">7天</el-radio-button>
            <el-radio-button :value="14">14天</el-radio-button>
            <el-radio-button :value="30">30天</el-radio-button>
          </el-radio-group>
        </div>
        <div class="chart-container" ref="chartRef"></div>
      </div>
    </div>

    <template #footer>
      <el-button @click="handleClose">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import { CircleCheck, Warning, CircleClose } from '@element-plus/icons-vue'
import type { MerchantAccount, MerchantPaymentStats, MerchantStatsSummary } from '@/api/merchantAccount'
import { getMerchantStats, getMerchantStatsSummary } from '@/api/merchantAccount'

const props = defineProps<{
  visible: boolean
  merchant: MerchantAccount | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const loading = ref(false)
const chartDays = ref(7)
const chartRef = ref<HTMLElement>()
const todayStats = ref<MerchantPaymentStats | null>(null)
const summary = ref<MerchantStatsSummary | null>(null)

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const isHealthy = computed(() => summary.value?.is_healthy === true)
const isWarning = computed(() => {
  if (!summary.value) return false
  return summary.value.avg_success_rate >= 0.80 && summary.value.avg_success_rate < 0.95
})

const healthClass = computed(() => {
  if (isHealthy.value) return 'healthy'
  if (isWarning.value) return 'warning'
  return 'danger'
})

const healthText = computed(() => {
  if (isHealthy.value) return '健康'
  if (isWarning.value) return '一般'
  return '异常'
})

const healthDesc = computed(() => {
  if (!summary.value) return '暂无数据'
  if (isHealthy.value) return '商户号运行正常，成功率良好'
  if (isWarning.value) return '成功率略低，建议关注'
  return '成功率过低，建议检查配置或暂停使用'
})

function formatPercent(rate?: number): string {
  if (rate === undefined || rate === null) return '0%'
  return `${(rate * 100).toFixed(1)}%`
}

function formatAmount(amount?: number): string {
  if (amount === undefined || amount === null) return '0.00'
  return amount.toFixed(2)
}

function getSuccessRateType(rate: number): 'success' | 'warning' | 'danger' {
  if (rate >= 0.95) return 'success'
  if (rate >= 0.80) return 'warning'
  return 'danger'
}

function getLimitUsageStatus(usage: number): '' | 'success' | 'warning' | 'exception' {
  if (usage >= 0.90) return 'exception'
  if (usage >= 0.70) return 'warning'
  return 'success'
}

function getRiskScoreType(score: number): 'success' | 'warning' | 'danger' {
  if (score <= 30) return 'success'
  if (score <= 60) return 'warning'
  return 'danger'
}

async function loadStats() {
  if (!props.merchant) return
  
  loading.value = true
  try {
    // Load today's stats
    const today = new Date().toISOString().split('T')[0]
    try {
      const todayRes = await getMerchantStats(props.merchant.id, today)
      todayStats.value = todayRes.stats
    } catch {
      todayStats.value = null
    }

    // Load summary
    const summaryRes = await getMerchantStatsSummary(props.merchant.id, chartDays.value)
    summary.value = summaryRes.summary

    // Render chart
    await nextTick()
    renderChart()
  } catch (error) {
    console.error('Failed to load merchant stats:', error)
  } finally {
    loading.value = false
  }
}

function renderChart() {
  // Simple placeholder for chart - in real implementation, use ECharts or similar
  if (!chartRef.value) return
  
  // For now, just show a placeholder message
  chartRef.value.innerHTML = `
    <div style="display: flex; align-items: center; justify-content: center; height: 200px; color: #909399; font-size: 14px;">
      <span>图表功能需要集成 ECharts 库</span>
    </div>
  `
}

function handleClose() {
  emit('update:visible', false)
}

watch(() => props.visible, (visible) => {
  if (visible && props.merchant) {
    loadStats()
  }
})

watch(() => props.merchant, (merchant) => {
  if (merchant && props.visible) {
    loadStats()
  }
})
</script>

<style scoped>
.merchant-stats {
  min-height: 400px;
}

/* Health Card */
.health-card {
  display: flex;
  align-items: center;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 20px;
}

.health-card.healthy {
  background: linear-gradient(135deg, #f0f9eb 0%, #e1f3d8 100%);
  border: 1px solid #c2e7b0;
}

.health-card.warning {
  background: linear-gradient(135deg, #fdf6ec 0%, #faecd8 100%);
  border: 1px solid #f5dab1;
}

.health-card.danger {
  background: linear-gradient(135deg, #fef0f0 0%, #fde2e2 100%);
  border: 1px solid #fab6b6;
}

.health-icon {
  margin-right: 16px;
}

.health-card.healthy .health-icon {
  color: #67c23a;
}

.health-card.warning .health-icon {
  color: #e6a23c;
}

.health-card.danger .health-icon {
  color: #f56c6c;
}

.health-info {
  flex: 1;
}

.health-status {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 4px;
}

.health-card.healthy .health-status {
  color: #67c23a;
}

.health-card.warning .health-status {
  color: #e6a23c;
}

.health-card.danger .health-status {
  color: #f56c6c;
}

.health-desc {
  font-size: 13px;
  color: #606266;
}

.health-rate {
  text-align: center;
  padding-left: 20px;
  border-left: 1px solid rgba(0, 0, 0, 0.1);
}

.rate-value {
  font-size: 28px;
  font-weight: 600;
  color: #303133;
}

.rate-label {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

/* Stats Overview */
.stats-overview {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}

.stat-item {
  background: #f5f7fa;
  border-radius: 8px;
  padding: 16px;
  text-align: center;
}

.stat-item.success {
  background: #f0f9eb;
}

.stat-item.danger {
  background: #fef0f0;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 4px;
}

.stat-item.success .stat-value {
  color: #67c23a;
}

.stat-item.danger .stat-value {
  color: #f56c6c;
}

.stat-label {
  font-size: 12px;
  color: #909399;
}

/* Section */
.section {
  margin-bottom: 24px;
}

.section-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid #ebeef5;
}

/* Today Stats */
.success-text {
  color: #67c23a;
  font-weight: 500;
}

.danger-text {
  color: #f56c6c;
  font-weight: 500;
}

.fail-reason {
  color: #f56c6c;
  font-size: 12px;
}

.no-data {
  color: #909399;
}

/* Chart */
.chart-container {
  height: 200px;
  background: #fafafa;
  border-radius: 4px;
}
</style>
