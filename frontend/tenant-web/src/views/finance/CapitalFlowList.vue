<template>
  <div class="capital-flow-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>资金流水</span>
            <el-button size="small" @click="handleExport" :loading="exportLoading" style="margin-left: 15px">
              <el-icon><Download /></el-icon>
              导出Excel
            </el-button>
          </div>
          <div class="header-stats" v-if="statistics">
            <el-tag type="success" class="stat-tag">
              总收入: ¥{{ formatMoney(statistics.total_income) }}
            </el-tag>
            <el-tag type="danger" class="stat-tag">
              总支出: ¥{{ formatMoney(statistics.total_expense) }}
            </el-tag>
            <el-tag type="info" class="stat-tag">
              当前余额: ¥{{ formatMoney(statistics.current_balance) }}
            </el-tag>
          </div>
        </div>
      </template>

      <!-- 统计卡片 -->
      <el-row :gutter="20" class="stats-row" v-if="statistics">
        <el-col :span="6">
          <div class="stat-card income">
            <div class="stat-icon">
              <el-icon><TrendCharts /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.today_income) }}</div>
              <div class="stat-label">今日收入</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card expense">
            <div class="stat-icon">
              <el-icon><Minus /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.today_expense) }}</div>
              <div class="stat-label">今日支出</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card order">
            <div class="stat-icon">
              <el-icon><ShoppingCart /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.order_income) }}</div>
              <div class="stat-label">订单收入</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card commission">
            <div class="stat-icon">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.commission_expense) }}</div>
              <div class="stat-label">佣金支出</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="流水类型">
          <el-select v-model="filter.type" clearable placeholder="全部类型" @change="search" style="width: 120px">
            <el-option label="收入" value="income" />
            <el-option label="支出" value="expense" />
          </el-select>
        </el-form-item>

        <el-form-item label="交易类型">
          <el-select v-model="filter.trading_type" clearable placeholder="全部交易" @change="search" style="width: 140px">
            <el-option v-for="t in tradingTypeOptions" :key="t.value" :label="t.label" :value="t.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="关键词">
          <el-input
            v-model="filter.keyword"
            placeholder="订单号/用户名/备注"
            clearable
            style="width: 200px"
            @keyup.enter="search"
            @clear="search"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </el-form-item>

        <el-form-item label="时间范围">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 240px"
            :shortcuts="dateShortcuts"
            @change="handleDateChange"
          />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="search">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="resetFilter">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
        </el-form-item>
      </el-form>

      <!-- 流水列表 -->
      <el-table :data="flows" v-loading="loading" border stripe>
        <el-table-column prop="created_at" label="时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="type" label="类型" width="80">
          <template #default="{ row }">
            <el-tag :type="getFlowTypeTagType(row.type)" size="small">
              {{ getFlowTypeLabel(row.type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="trading_type" label="交易类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getTradingTypeTagType(row.trading_type)" size="small">
              {{ getTradingTypeLabel(row.trading_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额" width="120">
          <template #default="{ row }">
            <span :class="row.type === 'income' ? 'text-success' : 'text-danger'">
              {{ row.type === 'income' ? '+' : '-' }}¥{{ formatMoney(row.amount) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="before_balance" label="变动前余额" width="120">
          <template #default="{ row }">
            ¥{{ formatMoney(row.before_balance) }}
          </template>
        </el-table-column>
        <el-table-column prop="after_balance" label="变动后余额" width="120">
          <template #default="{ row }">
            ¥{{ formatMoney(row.after_balance) }}
          </template>
        </el-table-column>
        <el-table-column prop="order_no" label="关联订单" width="180">
          <template #default="{ row }">
            <span v-if="row.order_no">{{ row.order_no }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="user_name" label="关联用户" width="120">
          <template #default="{ row }">
            <span v-if="row.user_name">{{ row.user_name }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="mark" label="备注" min-width="150">
          <template #default="{ row }">
            <span v-if="row.mark">{{ row.mark }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.page_size"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadFlows"
          @current-change="loadFlows"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  Download,
  Search,
  Refresh,
  TrendCharts,
  Minus,
  ShoppingCart,
  Money
} from '@element-plus/icons-vue'
import {
  getCapitalFlowList,
  getCapitalFlowStatistics,
  exportCapitalFlows,
  getFlowTypeLabel,
  getFlowTypeTagType,
  getTradingTypeLabel,
  getTradingTypeTagType,
  type CapitalFlow,
  type CapitalFlowFilter,
  type CapitalFlowStatistics
} from '@/api/capitalFlow'
import { exportToExcel, type ExportColumn } from '@/utils/export'

// State
const flows = ref<CapitalFlow[]>([])
const loading = ref(false)
const exportLoading = ref(false)
const total = ref(0)
const statistics = ref<CapitalFlowStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)

const filter = reactive<CapitalFlowFilter>({
  type: undefined,
  trading_type: undefined,
  keyword: '',
  start_date: '',
  end_date: '',
  page: 1,
  page_size: 20
})

const tradingTypeOptions = [
  { value: 'order_income', label: '订单收入' },
  { value: 'refund_expense', label: '退款支出' },
  { value: 'commission_expense', label: '佣金支出' },
  { value: 'withdraw_expense', label: '提现支出' },
  { value: 'recharge_income', label: '充值收入' }
]

// Date shortcuts
const dateShortcuts = [
  {
    text: '今天',
    value: () => {
      const today = new Date()
      return [today, today]
    }
  },
  {
    text: '昨天',
    value: () => {
      const yesterday = new Date()
      yesterday.setDate(yesterday.getDate() - 1)
      return [yesterday, yesterday]
    }
  },
  {
    text: '最近7天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 6)
      return [start, end]
    }
  },
  {
    text: '最近30天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 29)
      return [start, end]
    }
  },
  {
    text: '本月',
    value: () => {
      const end = new Date()
      const start = new Date(end.getFullYear(), end.getMonth(), 1)
      return [start, end]
    }
  },
  {
    text: '上月',
    value: () => {
      const now = new Date()
      const start = new Date(now.getFullYear(), now.getMonth() - 1, 1)
      const end = new Date(now.getFullYear(), now.getMonth(), 0)
      return [start, end]
    }
  }
]

// Methods
function formatMoney(value: number): string {
  return (value || 0).toFixed(2)
}

function formatDateTime(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

function buildFilterParams(): CapitalFlowFilter {
  const params: CapitalFlowFilter = {
    page: filter.page,
    page_size: filter.page_size
  }

  if (filter.type) params.type = filter.type
  if (filter.trading_type) params.trading_type = filter.trading_type
  if (filter.keyword) params.keyword = filter.keyword
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

async function loadFlows() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getCapitalFlowList(params)
    flows.value = res.items || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load capital flows:', error)
    ElMessage.error('加载资金流水失败')
  } finally {
    loading.value = false
  }
}

async function loadStatistics() {
  try {
    statistics.value = await getCapitalFlowStatistics()
  } catch (error) {
    console.error('Failed to load statistics:', error)
  }
}

function handleDateChange(val: [string, string] | null) {
  if (val) {
    filter.start_date = val[0]
    filter.end_date = val[1]
  } else {
    filter.start_date = ''
    filter.end_date = ''
  }
  search()
}

function search() {
  filter.page = 1
  loadFlows()
}

function resetFilter() {
  filter.type = undefined
  filter.trading_type = undefined
  filter.keyword = ''
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadFlows()
}

async function handleExport() {
  exportLoading.value = true
  try {
    const res = await exportCapitalFlows({
      type: filter.type,
      trading_type: filter.trading_type,
      start_date: filter.start_date,
      end_date: filter.end_date
    })

    const columns: ExportColumn[] = [
      { key: 'created_at', title: '时间', width: 20 },
      { key: 'type', title: '类型', width: 10 },
      { key: 'trading_type', title: '交易类型', width: 15 },
      { key: 'amount', title: '金额', width: 12, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'before_balance', title: '变动前余额', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'after_balance', title: '变动后余额', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'order_no', title: '关联订单', width: 20 },
      { key: 'user_name', title: '关联用户', width: 15 },
      { key: 'mark', title: '备注', width: 25 }
    ]

    await exportToExcel(res.data || [], columns, '资金流水')
    ElMessage.success('导出成功')
  } catch (error) {
    console.error('Failed to export:', error)
    ElMessage.error('导出失败')
  } finally {
    exportLoading.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadFlows()
  loadStatistics()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.header-left {
  display: flex;
  align-items: center;
}

.header-stats {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.stat-tag {
  font-size: 13px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 20px;
  border-radius: 8px;
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e7ed 100%);
}

.stat-card.income {
  background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
}

.stat-card.expense {
  background: linear-gradient(135deg, #ffebee 0%, #ffcdd2 100%);
}

.stat-card.order {
  background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
}

.stat-card.commission {
  background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
}

.stat-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.8);
  margin-right: 15px;
  font-size: 24px;
}

.stat-card.income .stat-icon {
  color: #67c23a;
}

.stat-card.expense .stat-icon {
  color: #f56c6c;
}

.stat-card.order .stat-icon {
  color: #409eff;
}

.stat-card.commission .stat-icon {
  color: #e6a23c;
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
  color: #909399;
  margin-top: 5px;
}

.filter-form {
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.text-success {
  color: #67c23a;
  font-weight: 500;
}

.text-danger {
  color: #f56c6c;
  font-weight: 500;
}

.text-muted {
  color: #909399;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* Responsive adjustments */
@media (max-width: 1200px) {
  .header-stats {
    margin-top: 10px;
    width: 100%;
    justify-content: flex-start;
  }

  .stats-row .el-col {
    margin-bottom: 15px;
  }
}
</style>
