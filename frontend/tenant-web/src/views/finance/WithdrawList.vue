<template>
  <div class="withdraw-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>提现管理</span>
            <el-button size="small" @click="handleExport" :loading="exportLoading" style="margin-left: 15px">
              <el-icon><Download /></el-icon>
              导出Excel
            </el-button>
          </div>
          <div class="header-actions">
            <el-button 
              type="primary" 
              :disabled="selectedIds.length === 0"
              @click="handleBatchApprove"
              :loading="batchApproveLoading"
            >
              <el-icon><Check /></el-icon>
              批量通过 ({{ selectedIds.length }})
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
              <div class="stat-value">¥{{ formatMoney(statistics.total_amount) }}</div>
              <div class="stat-label">总提现金额</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card pending">
            <div class="stat-icon">
              <el-icon><Clock /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.pending_amount) }}</div>
              <div class="stat-label">待审核 ({{ statistics.pending_count }})</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card approved">
            <div class="stat-icon">
              <el-icon><CircleCheck /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.approved_amount) }}</div>
              <div class="stat-label">已通过</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card paid">
            <div class="stat-icon">
              <el-icon><Wallet /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.paid_amount) }}</div>
              <div class="stat-label">已打款</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card rejected">
            <div class="stat-icon">
              <el-icon><CircleClose /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.rejected_amount) }}</div>
              <div class="stat-label">已拒绝</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card count">
            <div class="stat-icon">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_count }}</div>
              <div class="stat-label">总申请数</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="提现状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option label="待审核" value="pending" />
            <el-option label="已通过" value="approved" />
            <el-option label="已拒绝" value="rejected" />
            <el-option label="已打款" value="paid" />
          </el-select>
        </el-form-item>

        <el-form-item label="关键词">
          <el-input
            v-model="filter.keyword"
            placeholder="推广员姓名/手机号"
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

      <!-- 提现列表 -->
      <el-table 
        :data="withdraws" 
        v-loading="loading" 
        border 
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="50" :selectable="canSelect" />
        <el-table-column prop="created_at" label="申请时间" width="170">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="promoter_name" label="推广员" width="180">
          <template #default="{ row }">
            <div class="promoter-cell">
              <el-avatar :src="row.promoter_avatar" :size="32" />
              <div class="promoter-info">
                <span class="name">{{ row.promoter_name || '-' }}</span>
                <span class="phone">{{ row.promoter_phone || '' }}</span>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="提现金额" width="120">
          <template #default="{ row }">
            <span class="text-primary">¥{{ formatMoney(row.amount) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getWithdrawStatusType(row.status)" size="small">
              {{ getWithdrawStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="reject_reason" label="拒绝原因" min-width="150">
          <template #default="{ row }">
            <span v-if="row.reject_reason" class="text-danger">{{ row.reject_reason }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="reviewed_at" label="审核时间" width="170">
          <template #default="{ row }">
            <span v-if="row.reviewed_at">{{ formatDateTime(row.reviewed_at) }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="paid_at" label="打款时间" width="170">
          <template #default="{ row }">
            <span v-if="row.paid_at">{{ formatDateTime(row.paid_at) }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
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
              @click="handleAudit(row)"
            >
              审核
            </el-button>
            <el-button 
              v-if="row.status === 'approved'"
              type="warning" 
              size="small" 
              link
              @click="handlePay(row)"
            >
              打款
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
          @size-change="loadWithdraws"
          @current-change="loadWithdraws"
        />
      </div>
    </el-card>

    <!-- 提现详情弹窗 -->
    <WithdrawDetail
      v-model:visible="detailVisible"
      :withdraw="currentWithdraw"
      @audit="handleAuditFromDetail"
      @pay="handlePayFromDetail"
    />

    <!-- 审核/打款表单弹窗 -->
    <WithdrawAuditForm
      v-model:visible="auditFormVisible"
      :withdraw="currentWithdraw"
      :mode="auditMode"
      @success="handleAuditSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Download,
  Search,
  Refresh,
  Money,
  Clock,
  CircleCheck,
  CircleClose,
  Wallet,
  Document,
  Check
} from '@element-plus/icons-vue'
import {
  getWithdrawList,
  batchApproveWithdraws,
  exportWithdraws,
  getWithdrawStatusLabel,
  getWithdrawStatusType,
  type Withdraw,
  type WithdrawFilter,
  type WithdrawStatistics
} from '@/api/withdraw'
import { exportToExcel, type ExportColumn } from '@/utils/export'
import WithdrawDetail from '@/components/finance/WithdrawDetail.vue'
import WithdrawAuditForm from '@/components/finance/WithdrawAuditForm.vue'

// State
const withdraws = ref<Withdraw[]>([])
const loading = ref(false)
const exportLoading = ref(false)
const batchApproveLoading = ref(false)
const total = ref(0)
const statistics = ref<WithdrawStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const selectedIds = ref<string[]>([])
const detailVisible = ref(false)
const auditFormVisible = ref(false)
const auditMode = ref<'audit' | 'pay'>('audit')
const currentWithdraw = ref<Withdraw | null>(null)

const filter = reactive<WithdrawFilter>({
  status: undefined,
  keyword: '',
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
function formatMoney(value: number | string): string {
  const num = typeof value === 'string' ? parseFloat(value) : value
  return (num || 0).toFixed(2)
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

function canSelect(row: Withdraw): boolean {
  return row.status === 'pending'
}

function buildFilterParams(): WithdrawFilter {
  const params: WithdrawFilter = {
    page: filter.page,
    page_size: filter.page_size
  }

  if (filter.status) params.status = filter.status
  if (filter.keyword) params.keyword = filter.keyword
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

async function loadWithdraws() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getWithdrawList(params)
    withdraws.value = res.list || []
    total.value = res.total || 0
    statistics.value = res.stats || null
  } catch (error) {
    console.error('Failed to load withdraws:', error)
    ElMessage.error('加载提现列表失败')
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
  loadWithdraws()
}

function resetFilter() {
  filter.status = undefined
  filter.keyword = ''
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadWithdraws()
}

function handleSelectionChange(selection: Withdraw[]) {
  selectedIds.value = selection.map(item => item.id)
}

function showDetail(withdraw: Withdraw) {
  currentWithdraw.value = withdraw
  detailVisible.value = true
}

function handleAudit(withdraw: Withdraw) {
  currentWithdraw.value = withdraw
  auditMode.value = 'audit'
  auditFormVisible.value = true
}

function handlePay(withdraw: Withdraw) {
  currentWithdraw.value = withdraw
  auditMode.value = 'pay'
  auditFormVisible.value = true
}

function handleAuditFromDetail() {
  detailVisible.value = false
  if (currentWithdraw.value) {
    auditMode.value = 'audit'
    auditFormVisible.value = true
  }
}

function handlePayFromDetail() {
  detailVisible.value = false
  if (currentWithdraw.value) {
    auditMode.value = 'pay'
    auditFormVisible.value = true
  }
}

function handleAuditSuccess() {
  loadWithdraws()
}

async function handleBatchApprove() {
  if (selectedIds.value.length === 0) {
    ElMessage.warning('请选择要审核的提现记录')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要批量通过选中的 ${selectedIds.value.length} 条提现申请吗？`,
      '批量审核',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    batchApproveLoading.value = true
    const res = await batchApproveWithdraws({ ids: selectedIds.value })
    
    if (res.success_count > 0) {
      ElMessage.success(`成功通过 ${res.success_count} 条记录${res.failed_count > 0 ? `，${res.failed_count} 条失败` : ''}`)
    } else {
      ElMessage.warning('审核失败，请检查所选记录状态')
    }
    
    selectedIds.value = []
    loadWithdraws()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to batch approve:', error)
      ElMessage.error('批量审核失败')
    }
  } finally {
    batchApproveLoading.value = false
  }
}

async function handleExport() {
  exportLoading.value = true
  try {
    const res = await exportWithdraws({
      status: filter.status,
      keyword: filter.keyword,
      start_date: filter.start_date,
      end_date: filter.end_date
    })

    const columns: ExportColumn[] = [
      { key: 'created_at', title: '申请时间', width: 20 },
      { key: 'promoter_name', title: '推广员姓名', width: 15 },
      { key: 'promoter_phone', title: '推广员手机', width: 15 },
      { key: 'amount', title: '提现金额', width: 12, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'status_name', title: '状态', width: 10 },
      { key: 'reject_reason', title: '拒绝原因', width: 20 },
      { key: 'reviewed_by', title: '审核人', width: 12 },
      { key: 'reviewed_at', title: '审核时间', width: 20 },
      { key: 'paid_at', title: '打款时间', width: 20 }
    ]

    await exportToExcel(res.data || [], columns, '提现记录')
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
  loadWithdraws()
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

.stat-card.approved {
  background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
}

.stat-card.paid {
  background: linear-gradient(135deg, #f3e5f5 0%, #e1bee7 100%);
}

.stat-card.rejected {
  background: linear-gradient(135deg, #ffebee 0%, #ffcdd2 100%);
}

.stat-card.count {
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
.stat-card.approved .stat-icon { color: #67c23a; }
.stat-card.paid .stat-icon { color: #9c27b0; }
.stat-card.rejected .stat-icon { color: #f56c6c; }
.stat-card.count .stat-icon { color: #00bcd4; }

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

.promoter-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.promoter-info {
  display: flex;
  flex-direction: column;
}

.promoter-info .name {
  font-weight: 500;
  color: #303133;
}

.promoter-info .phone {
  font-size: 12px;
  color: #909399;
}

.text-primary {
  color: #409eff;
  font-weight: 500;
}

.text-danger {
  color: #f56c6c;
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
