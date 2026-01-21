<template>
  <div class="finance-overview">
    <!-- 时间范围切换 -->
    <div class="period-selector">
      <el-radio-group v-model="activePeriod" size="small" @change="handlePeriodChange">
        <el-radio-button label="today">今日</el-radio-button>
        <el-radio-button label="week">本周</el-radio-button>
        <el-radio-button label="month">本月</el-radio-button>
        <el-radio-button label="total">累计</el-radio-button>
      </el-radio-group>
    </div>

    <!-- 统计卡片 -->
    <el-row :gutter="20" v-loading="loading">
      <!-- 收入卡片 -->
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card income">
          <div class="stat-icon">
            <el-icon><TrendCharts /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(currentStats.income) }}</div>
            <div class="stat-label">{{ periodLabel }}收入</div>
          </div>
          <div class="stat-detail" v-if="activePeriod !== 'total'">
            <span>订单: {{ currentStats.orders }}笔</span>
          </div>
        </div>
      </el-col>

      <!-- 支出卡片 -->
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card expense">
          <div class="stat-icon">
            <el-icon><Minus /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(currentStats.expense) }}</div>
            <div class="stat-label">{{ periodLabel }}支出</div>
          </div>
          <div class="stat-detail" v-if="activePeriod !== 'total'">
            <span>退款: {{ currentStats.refunds }}笔</span>
          </div>
        </div>
      </el-col>

      <!-- 利润卡片 -->
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card profit" :class="{ negative: currentStats.profit < 0 }">
          <div class="stat-icon">
            <el-icon><Coin /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(currentStats.profit) }}</div>
            <div class="stat-label">{{ periodLabel }}利润</div>
          </div>
          <div class="stat-detail" v-if="activePeriod !== 'total'">
            <span>佣金: ¥{{ formatMoney(currentStats.commission) }}</span>
          </div>
        </div>
      </el-col>

      <!-- 余额卡片 -->
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card balance">
          <div class="stat-icon">
            <el-icon><Wallet /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview?.current_balance || 0) }}</div>
            <div class="stat-label">当前余额</div>
          </div>
          <div class="stat-detail" v-if="activePeriod !== 'total'">
            <span>提现: ¥{{ formatMoney(currentStats.withdraw) }}</span>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 详细数据 -->
    <el-row :gutter="20" class="detail-row" v-if="overview">
      <el-col :xs="24" :sm="12" :md="8">
        <div class="detail-card">
          <div class="detail-title">收入明细</div>
          <div class="detail-items">
            <div class="detail-item">
              <span class="item-label">订单收入</span>
              <span class="item-value success">+¥{{ formatMoney(currentStats.income) }}</span>
            </div>
          </div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8">
        <div class="detail-card">
          <div class="detail-title">支出明细</div>
          <div class="detail-items">
            <div class="detail-item">
              <span class="item-label">退款支出</span>
              <span class="item-value danger">-¥{{ formatMoney(getRefundExpense()) }}</span>
            </div>
            <div class="detail-item">
              <span class="item-label">佣金支出</span>
              <span class="item-value danger">-¥{{ formatMoney(currentStats.commission) }}</span>
            </div>
            <div class="detail-item">
              <span class="item-label">提现支出</span>
              <span class="item-value danger">-¥{{ formatMoney(currentStats.withdraw) }}</span>
            </div>
          </div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="24" :md="8">
        <div class="detail-card">
          <div class="detail-title">业务统计</div>
          <div class="detail-items">
            <div class="detail-item">
              <span class="item-label">订单数</span>
              <span class="item-value">{{ currentStats.orders }}笔</span>
            </div>
            <div class="detail-item">
              <span class="item-label">退款数</span>
              <span class="item-value">{{ currentStats.refunds }}笔</span>
            </div>
          </div>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { TrendCharts, Minus, Coin, Wallet } from '@element-plus/icons-vue'
import { getFinanceOverview, type FinanceOverview } from '@/api/financeStat'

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
const overview = ref<FinanceOverview | null>(null)
const activePeriod = ref<'today' | 'week' | 'month' | 'total'>('today')

// Computed
const periodLabel = computed(() => {
  const labels = {
    today: '今日',
    week: '本周',
    month: '本月',
    total: '累计'
  }
  return labels[activePeriod.value]
})

const currentStats = computed(() => {
  if (!overview.value) {
    return { income: 0, expense: 0, profit: 0, orders: 0, refunds: 0, commission: 0, withdraw: 0 }
  }

  const o = overview.value
  switch (activePeriod.value) {
    case 'today':
      return {
        income: o.today_income,
        expense: o.today_expense,
        profit: o.today_profit,
        orders: o.today_orders,
        refunds: o.today_refunds,
        commission: o.today_commission,
        withdraw: o.today_withdraw
      }
    case 'week':
      return {
        income: o.week_income,
        expense: o.week_expense,
        profit: o.week_profit,
        orders: o.week_orders,
        refunds: o.week_refunds,
        commission: o.week_commission,
        withdraw: o.week_withdraw
      }
    case 'month':
      return {
        income: o.month_income,
        expense: o.month_expense,
        profit: o.month_profit,
        orders: o.month_orders,
        refunds: o.month_refunds,
        commission: o.month_commission,
        withdraw: o.month_withdraw
      }
    case 'total':
      return {
        income: o.total_income,
        expense: o.total_expense,
        profit: o.total_profit,
        orders: 0,
        refunds: 0,
        commission: 0,
        withdraw: 0
      }
    default:
      return { income: 0, expense: 0, profit: 0, orders: 0, refunds: 0, commission: 0, withdraw: 0 }
  }
})

// Methods
function formatMoney(value: number): string {
  return (value || 0).toFixed(2)
}

function getRefundExpense(): number {
  // Calculate refund expense from total expense minus commission and withdraw
  const stats = currentStats.value
  return Math.max(0, stats.expense - stats.commission - stats.withdraw)
}

function handlePeriodChange() {
  // Period change is handled by computed property
}

async function loadOverview() {
  loading.value = true
  try {
    const res = await getFinanceOverview()
    overview.value = res.overview
    emit('loaded')
  } catch (error) {
    console.error('Failed to load finance overview:', error)
    emit('error', error as Error)
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await loadOverview()
}

// Expose methods
defineExpose({
  refresh
})

// Lifecycle
onMounted(() => {
  if (props.autoLoad !== false) {
    loadOverview()
  }
})
</script>

<style scoped lang="scss">
.finance-overview {
  .period-selector {
    margin-bottom: 20px;
    display: flex;
    justify-content: flex-end;
  }

  .stat-card {
    display: flex;
    flex-direction: column;
    padding: 20px;
    border-radius: 8px;
    background: linear-gradient(135deg, #f5f7fa 0%, #e4e7ed 100%);
    margin-bottom: 20px;
    min-height: 120px;

    &.income {
      background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
      .stat-icon { color: #67c23a; }
    }

    &.expense {
      background: linear-gradient(135deg, #ffebee 0%, #ffcdd2 100%);
      .stat-icon { color: #f56c6c; }
    }

    &.profit {
      background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
      .stat-icon { color: #409eff; }
      
      &.negative {
        background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
        .stat-icon { color: #e6a23c; }
      }
    }

    &.balance {
      background: linear-gradient(135deg, #f3e5f5 0%, #e1bee7 100%);
      .stat-icon { color: #9c27b0; }
    }
  }

  .stat-icon {
    width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.8);
    font-size: 20px;
    margin-bottom: 10px;
  }

  .stat-content {
    flex: 1;
  }

  .stat-value {
    font-size: 24px;
    font-weight: bold;
    color: #303133;
  }

  .stat-label {
    font-size: 14px;
    color: #606266;
    margin-top: 5px;
  }

  .stat-detail {
    font-size: 12px;
    color: #909399;
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px dashed rgba(0, 0, 0, 0.1);
  }

  .detail-row {
    margin-top: 10px;
  }

  .detail-card {
    background: #fff;
    border: 1px solid #ebeef5;
    border-radius: 8px;
    padding: 15px;
    margin-bottom: 20px;
  }

  .detail-title {
    font-size: 14px;
    font-weight: 500;
    color: #303133;
    margin-bottom: 15px;
    padding-bottom: 10px;
    border-bottom: 1px solid #ebeef5;
  }

  .detail-items {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .detail-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .item-label {
    font-size: 13px;
    color: #606266;
  }

  .item-value {
    font-size: 14px;
    font-weight: 500;
    color: #303133;

    &.success {
      color: #67c23a;
    }

    &.danger {
      color: #f56c6c;
    }
  }
}
</style>
