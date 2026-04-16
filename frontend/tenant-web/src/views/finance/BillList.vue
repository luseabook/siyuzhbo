<template>
  <div class="bill-list">
    <!-- 财务概览 -->
    <el-card class="overview-card" shadow="never">
      <template #header>
        <div class="card-header">
          <span>财务概览</span>
          <el-button size="small" @click="refreshOverview">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>
      <FinanceOverview ref="overviewRef" :auto-load="true" />
    </el-card>

    <!-- 财务趋势图表 -->
    <el-card class="chart-card" shadow="never">
      <FinanceChart ref="chartRef" :auto-load="true" />
    </el-card>

    <!-- 账单列表 -->
    <el-card class="bill-card" shadow="never">
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>账单记录</span>
            <el-button size="small" @click="handleExport" :loading="exportLoading" style="margin-left: 15px">
              <el-icon><Download /></el-icon>
              导出报表
            </el-button>
          </div>
          <div class="header-summary" v-if="billSummary">
            <el-tag type="success" class="summary-tag">
              总收入: ¥{{ formatMoney(billSummary.total_income) }}
            </el-tag>
            <el-tag type="danger" class="summary-tag">
              总支出: ¥{{ formatMoney(billSummary.total_expense) }}
            </el-tag>
            <el-tag type="primary" class="summary-tag">
              总利润: ¥{{ formatMoney(billSummary.total_profit) }}
            </el-tag>
          </div>
        </div>
      </template>

      <!-- 筛选表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="统计周期">
          <el-select v-model="filter.period" placeholder="选择周期" @change="search" style="width: 120px">
            <el-option label="按日" value="day" />
            <el-option label="按周" value="week" />
            <el-option label="按月" value="month" />
          </el-select>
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
            查询
          </el-button>
          <el-button @click="resetFilter">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
        </el-form-item>
      </el-form>

      <!-- 账单表格 -->
      <el-table :data="bills" v-loading="loading" border stripe>
        <el-table-column prop="date" label="日期" width="120" fixed>
          <template #default="{ row }">
            {{ formatBillDate(row.date) }}
          </template>
        </el-table-column>
        <el-table-column label="订单" align="center">
          <el-table-column prop="order_count" label="数量" width="80" align="center" />
          <el-table-column prop="order_income" label="收入" width="120" align="right">
            <template #default="{ row }">
              <span class="text-success">+¥{{ formatMoney(row.order_income) }}</span>
            </template>
          </el-table-column>
        </el-table-column>
        <el-table-column label="退款" align="center">
          <el-table-column prop="refund_count" label="数量" width="80" align="center" />
          <el-table-column prop="refund_expense" label="支出" width="120" align="right">
            <template #default="{ row }">
              <span class="text-danger" v-if="row.refund_expense > 0">-¥{{ formatMoney(row.refund_expense) }}</span>
              <span v-else>¥0.00</span>
            </template>
          </el-table-column>
        </el-table-column>
        <el-table-column label="佣金" align="center">
          <el-table-column prop="commission_count" label="数量" width="80" align="center" />
          <el-table-column prop="commission_expense" label="支出" width="120" align="right">
            <template #default="{ row }">
              <span class="text-warning" v-if="row.commission_expense > 0">-¥{{ formatMoney(row.commission_expense) }}</span>
              <span v-else>¥0.00</span>
            </template>
          </el-table-column>
        </el-table-column>
        <el-table-column label="提现" align="center">
          <el-table-column prop="withdraw_count" label="数量" width="80" align="center" />
          <el-table-column prop="withdraw_expense" label="支出" width="120" align="right">
            <template #default="{ row }">
              <span class="text-danger" v-if="row.withdraw_expense > 0">-¥{{ formatMoney(row.withdraw_expense) }}</span>
              <span v-else>¥0.00</span>
            </template>
          </el-table-column>
        </el-table-column>
        <el-table-column label="充值" align="center">
          <el-table-column prop="recharge_count" label="数量" width="80" align="center" />
          <el-table-column prop="recharge_income" label="收入" width="120" align="right">
            <template #default="{ row }">
              <span class="text-success" v-if="row.recharge_income > 0">+¥{{ formatMoney(row.recharge_income) }}</span>
              <span v-else>¥0.00</span>
            </template>
          </el-table-column>
        </el-table-column>
        <el-table-column label="汇总" align="center">
          <el-table-column prop="total_income" label="总收入" width="120" align="right">
            <template #default="{ row }">
              <span class="text-success">¥{{ formatMoney(row.total_income) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="total_expense" label="总支出" width="120" align="right">
            <template #default="{ row }">
              <span class="text-danger">¥{{ formatMoney(row.total_expense) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="profit" label="利润" width="120" align="right" fixed="right">
            <template #default="{ row }">
              <span :class="row.profit >= 0 ? 'text-primary' : 'text-danger'" style="font-weight: 600">
                {{ row.profit >= 0 ? '' : '-' }}¥{{ formatMoney(Math.abs(row.profit)) }}
              </span>
            </template>
          </el-table-column>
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
          @size-change="loadBills"
          @current-change="loadBills"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Download, Search, Refresh } from '@element-plus/icons-vue'
import FinanceOverview from '@/components/finance/FinanceOverview.vue'
import FinanceChart from '@/components/finance/FinanceChart.vue'
import {
  getFinanceBills,
  exportFinanceData,
  type FinanceBill,
  type FinanceBillFilter,
  type FinanceBillSummary
} from '@/api/financeStat'
import { exportToExcel, type ExportColumn } from '@/utils/export'

// Refs
const overviewRef = ref<InstanceType<typeof FinanceOverview>>()
const chartRef = ref<InstanceType<typeof FinanceChart>>()

// State
const bills = ref<FinanceBill[]>([])
const loading = ref(false)
const exportLoading = ref(false)
const total = ref(0)
const billSummary = ref<FinanceBillSummary | null>(null)
const dateRange = ref<[string, string] | null>(null)

const filter = reactive<FinanceBillFilter>({
  period: 'day',
  start_date: '',
  end_date: '',
  page: 1,
  page_size: 20
})

// Date shortcuts
const dateShortcuts = [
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
  },
  {
    text: '本季度',
    value: () => {
      const now = new Date()
      const quarter = Math.floor(now.getMonth() / 3)
      const start = new Date(now.getFullYear(), quarter * 3, 1)
      return [start, now]
    }
  },
  {
    text: '本年',
    value: () => {
      const now = new Date()
      const start = new Date(now.getFullYear(), 0, 1)
      return [start, now]
    }
  }
]

// Methods
function formatMoney(value: number): string {
  return (value || 0).toFixed(2)
}

function formatBillDate(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  if (filter.period === 'month') {
    return `${date.getFullYear()}年${date.getMonth() + 1}月`
  } else if (filter.period === 'week') {
    return `${date.getMonth() + 1}/${date.getDate()}`
  }
  return `${date.getMonth() + 1}/${date.getDate()}`
}

function buildFilterParams(): FinanceBillFilter {
  const params: FinanceBillFilter = {
    period: filter.period,
    page: filter.page,
    page_size: filter.page_size
  }

  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

async function loadBills() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getFinanceBills(params)
    bills.value = res.items || []
    total.value = res.total || 0
    billSummary.value = res.summary || null
  } catch (error) {
    console.error('Failed to load bills:', error)
    ElMessage.error('加载账单记录失败')
  } finally {
    loading.value = false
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
  loadBills()
}

function resetFilter() {
  filter.period = 'day'
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadBills()
}

function refreshOverview() {
  overviewRef.value?.refresh()
  chartRef.value?.refresh()
}

async function handleExport() {
  exportLoading.value = true
  try {
    const res = await exportFinanceData({
      type: 'bills',
      period: filter.period,
      start_date: filter.start_date,
      end_date: filter.end_date
    })

    const columns: ExportColumn[] = [
      { key: 'date', title: '日期', width: 15 },
      { key: 'order_count', title: '订单数', width: 10 },
      { key: 'order_income', title: '订单收入', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'refund_count', title: '退款数', width: 10 },
      { key: 'refund_expense', title: '退款支出', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'commission_count', title: '佣金结算数', width: 12 },
      { key: 'commission_expense', title: '佣金支出', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'withdraw_count', title: '提现数', width: 10 },
      { key: 'withdraw_expense', title: '提现支出', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'recharge_count', title: '充值数', width: 10 },
      { key: 'recharge_income', title: '充值收入', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'total_income', title: '总收入', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'total_expense', title: '总支出', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'profit', title: '利润', width: 15, formatter: (v) => v?.toFixed(2) || '0.00' }
    ]

    await exportToExcel(res.data || [], columns, '财务报表')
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
  loadBills()
})
</script>

<style scoped lang="scss">
.bill-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.overview-card,
.chart-card,
.bill-card {
  :deep(.el-card__header) {
    padding: 12px 20px;
    border-bottom: 1px solid #f0f0f0;
  }
}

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

.header-summary {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.summary-tag {
  font-size: 13px;
}

.filter-form {
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.text-success {
  color: #67c23a;
}

.text-danger {
  color: #f56c6c;
}

.text-warning {
  color: #e6a23c;
}

.text-primary {
  color: #409eff;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* Responsive adjustments */
@media (max-width: 1200px) {
  .header-summary {
    margin-top: 10px;
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
