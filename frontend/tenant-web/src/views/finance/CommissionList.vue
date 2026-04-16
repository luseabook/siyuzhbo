<template>
  <div class="commission-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>佣金管理</span>
            <el-button size="small" @click="handleExport" :loading="exportLoading" style="margin-left: 15px">
              <el-icon><Download /></el-icon>
              导出Excel
            </el-button>
          </div>
          <div class="header-actions">
            <el-button 
              type="primary" 
              :disabled="selectedIds.length === 0"
              @click="handleBatchSettle"
              :loading="batchSettleLoading"
            >
              <el-icon><Check /></el-icon>
              批量结算 ({{ selectedIds.length }})
            </el-button>
          </div>
        </div>
      </template>

      <!-- 统计卡片 -->
      <el-row :gutter="20" class="stats-row" v-if="statistics">
        <el-col :span="4">
          <div class="stat-card total">
            <div class="stat-icon">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.total_commission) }}</div>
              <div class="stat-label">总佣金</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card pending">
            <div class="stat-icon">
              <el-icon><Clock /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.pending_commission) }}</div>
              <div class="stat-label">待结算</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card settled">
            <div class="stat-icon">
              <el-icon><CircleCheck /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.settled_commission) }}</div>
              <div class="stat-label">已结算</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card withdrawn">
            <div class="stat-icon">
              <el-icon><Wallet /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.withdrawn_amount) }}</div>
              <div class="stat-label">已提现</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card rollback">
            <div class="stat-icon">
              <el-icon><RefreshLeft /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.rollback_amount) }}</div>
              <div class="stat-label">已回滚</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card orders">
            <div class="stat-icon">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_orders }}</div>
              <div class="stat-label">关联订单</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="佣金状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option label="待结算" value="pending" />
            <el-option label="已结算" value="settled" />
            <el-option label="已提现" value="withdrawn" />
            <el-option label="已回滚" value="rollback" />
          </el-select>
        </el-form-item>

        <el-form-item label="佣金等级">
          <el-select v-model="filter.level" clearable placeholder="全部等级" @change="search" style="width: 120px">
            <el-option label="一级佣金" :value="1" />
            <el-option label="二级佣金" :value="2" />
          </el-select>
        </el-form-item>

        <el-form-item label="订单号">
          <el-input
            v-model="filter.order_no"
            placeholder="输入订单号"
            clearable
            style="width: 180px"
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

      <!-- 佣金列表 -->
      <el-table 
        :data="commissions" 
        v-loading="loading" 
        border 
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="50" :selectable="canSelect" />
        <el-table-column prop="created_at" label="时间" width="170">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="order_no" label="订单号" width="180">
          <template #default="{ row }">
            <el-link type="primary" @click="viewOrder(row.order_id)">
              {{ row.order_no || '-' }}
            </el-link>
          </template>
        </el-table-column>
        <el-table-column prop="promoter_name" label="推广员" width="120">
          <template #default="{ row }">
            <span v-if="row.promoter_name">{{ row.promoter_name }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="level" label="佣金等级" width="100">
          <template #default="{ row }">
            <el-tag :type="getCommissionLevelType(row.level)" size="small">
              {{ getCommissionLevelLabel(row.level) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="order_amount" label="订单金额" width="110">
          <template #default="{ row }">
            ¥{{ formatMoney(row.order_amount) }}
          </template>
        </el-table-column>
        <el-table-column prop="commission_rate" label="佣金比例" width="100">
          <template #default="{ row }">
            {{ row.commission_rate }}%
          </template>
        </el-table-column>
        <el-table-column prop="commission_amount" label="佣金金额" width="110">
          <template #default="{ row }">
            <span class="text-primary">¥{{ formatMoney(row.commission_amount) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getCommissionStatusType(row.status)" size="small">
              {{ getCommissionStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="settled_at" label="结算时间" width="170">
          <template #default="{ row }">
            <span v-if="row.settled_at">{{ formatDateTime(row.settled_at) }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button 
              type="primary" 
              size="small" 
              link
              @click="showDetail(row)"
            >
              详情
            </el-button>
            <el-button 
              v-if="row.status === 'pending'"
              type="success" 
              size="small" 
              link
              @click="handleSettle(row)"
            >
              结算
            </el-button>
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
          @size-change="loadCommissions"
          @current-change="loadCommissions"
        />
      </div>
    </el-card>

    <!-- 佣金详情弹窗 -->
    <CommissionDetail
      v-model:visible="detailVisible"
      :commission="currentCommission"
      @settle="handleSettleFromDetail"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Download,
  Search,
  Refresh,
  Money,
  Clock,
  CircleCheck,
  Wallet,
  RefreshLeft,
  Document,
  Check
} from '@element-plus/icons-vue'
import {
  getCommissionList,
  settleCommission,
  batchSettleCommissions,
  exportCommissions,
  getCommissionStatusLabel,
  getCommissionStatusType,
  getCommissionLevelLabel,
  getCommissionLevelType,
  type Commission,
  type CommissionFilter,
  type CommissionStatistics
} from '@/api/commission'
import { exportToExcel, type ExportColumn } from '@/utils/export'
import CommissionDetail from '@/components/finance/CommissionDetail.vue'

const router = useRouter()

// State
const commissions = ref<Commission[]>([])
const loading = ref(false)
const exportLoading = ref(false)
const batchSettleLoading = ref(false)
const total = ref(0)
const statistics = ref<CommissionStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const selectedIds = ref<string[]>([])
const detailVisible = ref(false)
const currentCommission = ref<Commission | null>(null)

const filter = reactive<CommissionFilter>({
  status: undefined,
  level: undefined,
  order_no: '',
  start_date: '',
  end_date: '',
  page: 1,
  page_size: 20
})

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

function canSelect(row: Commission): boolean {
  return row.status === 'pending'
}

function buildFilterParams(): CommissionFilter {
  const params: CommissionFilter = {
    page: filter.page,
    page_size: filter.page_size
  }

  if (filter.status) params.status = filter.status
  if (filter.level) params.level = filter.level
  if (filter.order_no) params.order_no = filter.order_no
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

async function loadCommissions() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getCommissionList(params)
    commissions.value = res.list || []
    total.value = res.total || 0
    statistics.value = res.stats || null
  } catch (error) {
    console.error('Failed to load commissions:', error)
    ElMessage.error('加载佣金列表失败')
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
  loadCommissions()
}

function resetFilter() {
  filter.status = undefined
  filter.level = undefined
  filter.order_no = ''
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadCommissions()
}

function handleSelectionChange(selection: Commission[]) {
  selectedIds.value = selection.map(item => item.id)
}

function showDetail(commission: Commission) {
  currentCommission.value = commission
  detailVisible.value = true
}

function viewOrder(orderId: string) {
  if (orderId) {
    router.push(`/order/detail/${orderId}`)
  }
}

async function handleSettle(commission: Commission) {
  try {
    await ElMessageBox.confirm(
      `确定要结算该笔佣金吗？\n推广员：${commission.promoter_name}\n佣金金额：¥${formatMoney(commission.commission_amount)}`,
      '确认结算',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await settleCommission(commission.id)
    ElMessage.success('结算成功')
    loadCommissions()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to settle commission:', error)
      ElMessage.error('结算失败')
    }
  }
}

async function handleSettleFromDetail() {
  detailVisible.value = false
  loadCommissions()
}

async function handleBatchSettle() {
  if (selectedIds.value.length === 0) {
    ElMessage.warning('请选择要结算的佣金记录')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要批量结算选中的 ${selectedIds.value.length} 条佣金记录吗？`,
      '批量结算',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    batchSettleLoading.value = true
    const res = await batchSettleCommissions({ ids: selectedIds.value })
    
    if (res.success_count > 0) {
      ElMessage.success(`成功结算 ${res.success_count} 条记录${res.failed_count > 0 ? `，${res.failed_count} 条失败` : ''}`)
    } else {
      ElMessage.warning('结算失败，请检查所选记录状态')
    }
    
    selectedIds.value = []
    loadCommissions()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to batch settle:', error)
      ElMessage.error('批量结算失败')
    }
  } finally {
    batchSettleLoading.value = false
  }
}

async function handleExport() {
  exportLoading.value = true
  try {
    const res = await exportCommissions({
      status: filter.status,
      level: filter.level,
      start_date: filter.start_date,
      end_date: filter.end_date
    })

    const columns: ExportColumn[] = [
      { key: 'created_at', title: '时间', width: 20 },
      { key: 'order_no', title: '订单号', width: 20 },
      { key: 'promoter_name', title: '推广员', width: 15 },
      { key: 'level', title: '佣金等级', width: 12, formatter: (v) => getCommissionLevelLabel(v) },
      { key: 'order_amount', title: '订单金额', width: 12, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'commission_rate', title: '佣金比例(%)', width: 12 },
      { key: 'commission_amount', title: '佣金金额', width: 12, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'status', title: '状态', width: 10, formatter: (v) => getCommissionStatusLabel(v) },
      { key: 'settled_at', title: '结算时间', width: 20 }
    ]

    await exportToExcel(res.data || [], columns, '佣金记录')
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
  loadCommissions()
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

.header-actions {
  display: flex;
  gap: 10px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 16px;
  border-radius: 8px;
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e7ed 100%);
}

.stat-card.total {
  background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
}

.stat-card.pending {
  background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
}

.stat-card.settled {
  background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
}

.stat-card.withdrawn {
  background: linear-gradient(135deg, #f3e5f5 0%, #e1bee7 100%);
}

.stat-card.rollback {
  background: linear-gradient(135deg, #ffebee 0%, #ffcdd2 100%);
}

.stat-card.orders {
  background: linear-gradient(135deg, #e0f7fa 0%, #b2ebf2 100%);
}

.stat-icon {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.8);
  margin-right: 12px;
  font-size: 20px;
}

.stat-card.total .stat-icon { color: #409eff; }
.stat-card.pending .stat-icon { color: #e6a23c; }
.stat-card.settled .stat-icon { color: #67c23a; }
.stat-card.withdrawn .stat-icon { color: #9c27b0; }
.stat-card.rollback .stat-icon { color: #f56c6c; }
.stat-card.orders .stat-icon { color: #00bcd4; }

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}

.filter-form {
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.text-primary {
  color: #409eff;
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
@media (max-width: 1400px) {
  .stats-row .el-col {
    margin-bottom: 10px;
  }
}
</style>
