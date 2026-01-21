<template>
  <div class="refund-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>退款列表</span>
            <el-button type="primary" link @click="goToAfterSale" style="margin-left: 15px">
              售后管理 →
            </el-button>
          </div>
          <div class="header-stats" v-if="statistics">
            <el-tag type="warning" class="stat-tag" @click="filterByStatus('pending')">
              待审核: {{ statistics.pending_count }}
            </el-tag>
            <el-tag type="primary" class="stat-tag" @click="filterByStatus('approved')">
              已通过: {{ statistics.approved_count }}
            </el-tag>
            <el-tag type="success" class="stat-tag" @click="filterByStatus('completed')">
              已完成: {{ statistics.completed_count }}
            </el-tag>
            <el-tag type="danger" class="stat-tag" @click="filterByStatus('rejected')">
              已拒绝: {{ statistics.rejected_count }}
            </el-tag>
            <el-tag class="stat-tag" @click="filterByStatus(undefined)">
              全部: {{ statistics.total_count }}
            </el-tag>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="退款状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option v-for="s in statusOptions" :key="s.value" :label="s.label" :value="s.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="退款类型">
          <el-select v-model="filter.type" clearable placeholder="全部类型" @change="search" style="width: 120px">
            <el-option v-for="t in typeOptions" :key="t.value" :label="t.label" :value="t.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="退款单号">
          <el-input
            v-model="filter.refund_no"
            placeholder="退款单号"
            clearable
            style="width: 180px"
            @keyup.enter="search"
          />
        </el-form-item>

        <el-form-item label="订单号">
          <el-input
            v-model="filter.order_no"
            placeholder="关联订单号"
            clearable
            style="width: 180px"
            @keyup.enter="search"
          />
        </el-form-item>

        <el-form-item label="申请时间">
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

      <!-- 退款列表表格 -->
      <el-table :data="refunds" v-loading="loading" border>
        <el-table-column prop="refund_no" label="退款单号" width="180" />
        <el-table-column prop="order_no" label="订单号" width="180">
          <template #default="{ row }">
            <el-link type="primary" @click="viewOrder(row.order_id)">{{ row.order_no || '-' }}</el-link>
          </template>
        </el-table-column>
        <el-table-column label="用户" width="120">
          <template #default="{ row }">
            {{ row.member_name || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="type" label="退款类型" width="100">
          <template #default="{ row }">
            <el-tag :type="row.type === 'return' ? 'warning' : 'info'" size="small">
              {{ getRefundTypeLabel(row.type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="退款金额" width="100">
          <template #default="{ row }">
            <span class="amount">¥{{ row.amount?.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="退款原因" min-width="150" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getRefundStatusType(row.status)">
              {{ getRefundStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间" width="180" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="viewRefund(row)">详情</el-button>
            <el-button
              v-if="row.status === 'pending'"
              size="small"
              link
              type="success"
              @click="handleAudit(row)"
            >
              审核
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadRefunds"
          @current-change="loadRefunds"
        />
      </div>
    </el-card>

    <!-- 退款详情弹窗 -->
    <el-dialog v-model="showDetailDialog" title="退款详情" width="600px">
      <RefundDetail v-if="currentRefund" :refund="currentRefund" />
    </el-dialog>

    <!-- 审核弹窗 -->
    <el-dialog v-model="showAuditDialog" title="退款审核" width="500px">
      <RefundAuditForm
        v-if="currentRefund"
        :refund="currentRefund"
        @success="handleAuditSuccess"
        @cancel="showAuditDialog = false"
      />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search, Refresh } from '@element-plus/icons-vue'
import {
  getRefundList,
  getRefundStatistics,
  getRefundStatusLabel,
  getRefundStatusType,
  getRefundTypeLabel,
  type Refund,
  type RefundFilter,
  type RefundStatistics,
  type RefundStatus
} from '@/api/refund'
import RefundDetail from '@/components/refund/RefundDetail.vue'
import RefundAuditForm from '@/components/refund/RefundAuditForm.vue'

const router = useRouter()

// State
const refunds = ref<Refund[]>([])
const loading = ref(false)
const total = ref(0)
const statistics = ref<RefundStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const showDetailDialog = ref(false)
const showAuditDialog = ref(false)
const currentRefund = ref<Refund | null>(null)

const filter = reactive<RefundFilter>({
  status: undefined,
  type: undefined,
  refund_no: '',
  order_no: '',
  start_date: '',
  end_date: '',
  page: 1,
  per_page: 10
})

const statusOptions = [
  { value: 'pending', label: '待审核' },
  { value: 'approved', label: '已通过' },
  { value: 'completed', label: '已完成' },
  { value: 'rejected', label: '已拒绝' },
  { value: 'cancelled', label: '已取消' }
]

const typeOptions = [
  { value: 'refund_only', label: '仅退款' },
  { value: 'return', label: '退货退款' }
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
  }
]

// Build filter params
function buildFilterParams(): RefundFilter {
  const params: RefundFilter = {
    page: filter.page,
    per_page: filter.per_page
  }

  if (filter.status) params.status = filter.status
  if (filter.type) params.type = filter.type
  if (filter.refund_no) params.refund_no = filter.refund_no
  if (filter.order_no) params.order_no = filter.order_no
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

// Methods
async function loadRefunds() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getRefundList(params)
    refunds.value = res.data || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load refunds:', error)
    ElMessage.error('加载退款列表失败')
  } finally {
    loading.value = false
  }
}

async function loadStatistics() {
  try {
    statistics.value = await getRefundStatistics()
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

function filterByStatus(status: RefundStatus | undefined) {
  filter.status = status
  search()
}

function search() {
  filter.page = 1
  loadRefunds()
}

function resetFilter() {
  filter.status = undefined
  filter.type = undefined
  filter.refund_no = ''
  filter.order_no = ''
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadRefunds()
}

function viewOrder(orderId: string) {
  router.push(`/order/detail/${orderId}`)
}

function goToAfterSale() {
  router.push('/after-sale/list')
}

function viewRefund(refund: Refund) {
  currentRefund.value = refund
  showDetailDialog.value = true
}

function handleAudit(refund: Refund) {
  currentRefund.value = refund
  showAuditDialog.value = true
}

function handleAuditSuccess() {
  showAuditDialog.value = false
  loadRefunds()
  loadStatistics()
  ElMessage.success('审核完成')
}

// Lifecycle
onMounted(() => {
  loadRefunds()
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
  font-weight: 500;
}

.header-stats {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.stat-tag {
  cursor: pointer;
  transition: transform 0.2s;
}

.stat-tag:hover {
  transform: scale(1.05);
}

.filter-form {
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.amount {
  color: #f56c6c;
  font-weight: 500;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 1200px) {
  .header-stats {
    margin-top: 10px;
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
