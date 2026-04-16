<template>
  <div class="recharge-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>充值记录</span>
            <el-button size="small" @click="handleExport" :loading="exportLoading" style="margin-left: 15px">
              <el-icon><Download /></el-icon>
              导出Excel
            </el-button>
          </div>
          <div class="header-actions">
            <el-button type="primary" @click="showManualRechargeForm">
              <el-icon><Plus /></el-icon>
              手动补单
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
              <div class="stat-label">总充值金额</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card today">
            <div class="stat-icon">
              <el-icon><Calendar /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.today_amount) }}</div>
              <div class="stat-label">今日充值 ({{ statistics.today_count }})</div>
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
              <div class="stat-label">待支付 ({{ statistics.pending_count }})</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card wechat">
            <div class="stat-icon">
              <el-icon><ChatDotRound /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.wechat_amount) }}</div>
              <div class="stat-label">微信支付</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card alipay">
            <div class="stat-icon">
              <el-icon><Wallet /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.alipay_amount) }}</div>
              <div class="stat-label">支付宝</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card manual">
            <div class="stat-icon">
              <el-icon><Edit /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.manual_amount) }}</div>
              <div class="stat-label">手动补单</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="充值状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option label="待支付" value="pending" />
            <el-option label="充值成功" value="success" />
            <el-option label="充值失败" value="failed" />
            <el-option label="已退款" value="refunded" />
          </el-select>
        </el-form-item>

        <el-form-item label="支付方式">
          <el-select v-model="filter.payment_method" clearable placeholder="全部方式" @change="search" style="width: 120px">
            <el-option label="微信支付" value="wechat" />
            <el-option label="支付宝" value="alipay" />
            <el-option label="手动补单" value="manual" />
          </el-select>
        </el-form-item>

        <el-form-item label="关键词">
          <el-input
            v-model="filter.keyword"
            placeholder="订单号/用户名/手机号"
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

      <!-- 充值列表 -->
      <el-table :data="recharges" v-loading="loading" border stripe>
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="order_no" label="订单号" width="200">
          <template #default="{ row }">
            <span class="order-no">{{ row.order_no }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="user_name" label="用户" width="180">
          <template #default="{ row }">
            <div class="user-cell">
              <el-avatar :src="row.user_avatar" :size="32" />
              <div class="user-info">
                <span class="name">{{ row.user_name || '-' }}</span>
                <span class="phone">{{ row.user_phone || '' }}</span>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="充值金额" width="120">
          <template #default="{ row }">
            <span class="text-primary">¥{{ formatMoney(row.amount) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="payment_method" label="支付方式" width="100">
          <template #default="{ row }">
            <el-tag :type="getPaymentMethodType(row.payment_method)" size="small">
              {{ getPaymentMethodLabel(row.payment_method) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getRechargeStatusType(row.status)" size="small">
              {{ getRechargeStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="transaction_id" label="交易号" min-width="150">
          <template #default="{ row }">
            <span v-if="row.transaction_id">{{ row.transaction_id }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="paid_at" label="支付时间" width="170">
          <template #default="{ row }">
            <span v-if="row.paid_at">{{ formatDateTime(row.paid_at) }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="operator" label="操作员" width="100">
          <template #default="{ row }">
            <span v-if="row.operator">{{ row.operator }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button 
              v-if="row.status === 'pending'"
              type="primary" 
              size="small" 
              link
              @click="handleConfirm(row)"
            >
              补单确认
            </el-button>
            <el-button 
              type="info" 
              size="small" 
              link
              @click="showDetail(row)"
            >
              详情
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
          @size-change="loadRecharges"
          @current-change="loadRecharges"
        />
      </div>
    </el-card>

    <!-- 手动补单弹窗 -->
    <el-dialog v-model="manualFormVisible" title="手动补单" width="500px">
      <el-form :model="manualForm" :rules="manualFormRules" ref="manualFormRef" label-width="100px">
        <el-form-item label="用户" prop="user_id">
          <el-select
            v-model="manualForm.user_id"
            filterable
            remote
            reserve-keyword
            placeholder="搜索用户"
            :remote-method="searchUsers"
            :loading="userSearchLoading"
            style="width: 100%"
          >
            <el-option
              v-for="user in userOptions"
              :key="user.id"
              :label="`${user.nickname} (${user.phone})`"
              :value="user.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="充值金额" prop="amount">
          <el-input-number v-model="manualForm.amount" :min="0.01" :precision="2" :step="10" style="width: 100%" />
        </el-form-item>
        <el-form-item label="交易号" prop="transaction_id">
          <el-input v-model="manualForm.transaction_id" placeholder="第三方支付交易号（可选）" />
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input v-model="manualForm.remark" type="textarea" :rows="3" placeholder="补单原因说明" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="manualFormVisible = false">取消</el-button>
        <el-button type="primary" @click="submitManualRecharge" :loading="manualSubmitting">确认补单</el-button>
      </template>
    </el-dialog>

    <!-- 补单确认弹窗 -->
    <el-dialog v-model="confirmFormVisible" title="补单确认" width="500px">
      <el-descriptions :column="1" border v-if="currentRecharge">
        <el-descriptions-item label="订单号">{{ currentRecharge.order_no }}</el-descriptions-item>
        <el-descriptions-item label="用户">{{ currentRecharge.user_name }} ({{ currentRecharge.user_phone }})</el-descriptions-item>
        <el-descriptions-item label="充值金额">¥{{ formatMoney(currentRecharge.amount) }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDateTime(currentRecharge.created_at) }}</el-descriptions-item>
      </el-descriptions>
      <el-form :model="confirmForm" ref="confirmFormRef" label-width="100px" style="margin-top: 20px">
        <el-form-item label="交易号">
          <el-input v-model="confirmForm.transaction_id" placeholder="第三方支付交易号（可选）" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="confirmForm.remark" type="textarea" :rows="3" placeholder="补单原因说明" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="confirmFormVisible = false">取消</el-button>
        <el-button type="primary" @click="submitConfirmRecharge" :loading="confirmSubmitting">确认补单</el-button>
      </template>
    </el-dialog>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailVisible" title="充值详情" width="600px">
      <el-descriptions :column="2" border v-if="currentRecharge">
        <el-descriptions-item label="订单号" :span="2">{{ currentRecharge.order_no }}</el-descriptions-item>
        <el-descriptions-item label="用户">{{ currentRecharge.user_name }}</el-descriptions-item>
        <el-descriptions-item label="手机号">{{ currentRecharge.user_phone }}</el-descriptions-item>
        <el-descriptions-item label="充值金额">
          <span class="text-primary">¥{{ formatMoney(currentRecharge.amount) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="支付方式">
          <el-tag :type="getPaymentMethodType(currentRecharge.payment_method)" size="small">
            {{ getPaymentMethodLabel(currentRecharge.payment_method) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getRechargeStatusType(currentRecharge.status)" size="small">
            {{ getRechargeStatusLabel(currentRecharge.status) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="交易号">{{ currentRecharge.transaction_id || '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDateTime(currentRecharge.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="支付时间">{{ currentRecharge.paid_at ? formatDateTime(currentRecharge.paid_at) : '-' }}</el-descriptions-item>
        <el-descriptions-item label="操作员">{{ currentRecharge.operator || '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="2">{{ currentRecharge.remark || '-' }}</el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import {
  Download,
  Search,
  Refresh,
  Money,
  Calendar,
  Clock,
  ChatDotRound,
  Wallet,
  Edit,
  Plus
} from '@element-plus/icons-vue'
import {
  getRechargeList,
  createManualRecharge,
  confirmRecharge,
  exportRecharges,
  getRechargeStatusLabel,
  getRechargeStatusType,
  getPaymentMethodLabel,
  getPaymentMethodType,
  type RechargeRecord,
  type RechargeFilter,
  type RechargeStatistics
} from '@/api/recharge'
import { exportToExcel, type ExportColumn } from '@/utils/export'

// State
const recharges = ref<RechargeRecord[]>([])
const loading = ref(false)
const exportLoading = ref(false)
const total = ref(0)
const statistics = ref<RechargeStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const detailVisible = ref(false)
const currentRecharge = ref<RechargeRecord | null>(null)

// Manual recharge form
const manualFormVisible = ref(false)
const manualFormRef = ref<FormInstance>()
const manualSubmitting = ref(false)
const userSearchLoading = ref(false)
const userOptions = ref<{ id: string; nickname: string; phone: string }[]>([])
const manualForm = reactive({
  user_id: '',
  amount: 0,
  transaction_id: '',
  remark: ''
})
const manualFormRules: FormRules = {
  user_id: [{ required: true, message: '请选择用户', trigger: 'change' }],
  amount: [{ required: true, message: '请输入充值金额', trigger: 'blur' }]
}

// Confirm recharge form
const confirmFormVisible = ref(false)
const confirmFormRef = ref<FormInstance>()
const confirmSubmitting = ref(false)
const confirmForm = reactive({
  transaction_id: '',
  remark: ''
})

const filter = reactive<RechargeFilter>({
  status: undefined,
  payment_method: undefined,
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

function buildFilterParams(): RechargeFilter {
  const params: RechargeFilter = {
    page: filter.page,
    page_size: filter.page_size
  }

  if (filter.status) params.status = filter.status
  if (filter.payment_method) params.payment_method = filter.payment_method
  if (filter.keyword) params.keyword = filter.keyword
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

async function loadRecharges() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getRechargeList(params)
    recharges.value = res.list || []
    total.value = res.total || 0
    statistics.value = res.stats || null
  } catch (error) {
    console.error('Failed to load recharges:', error)
    ElMessage.error('加载充值记录失败')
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
  loadRecharges()
}

function resetFilter() {
  filter.status = undefined
  filter.payment_method = undefined
  filter.keyword = ''
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadRecharges()
}

function showDetail(recharge: RechargeRecord) {
  currentRecharge.value = recharge
  detailVisible.value = true
}

function showManualRechargeForm() {
  manualForm.user_id = ''
  manualForm.amount = 0
  manualForm.transaction_id = ''
  manualForm.remark = ''
  userOptions.value = []
  manualFormVisible.value = true
}

async function searchUsers(query: string) {
  if (!query) {
    userOptions.value = []
    return
  }
  
  userSearchLoading.value = true
  try {
    // Import member API dynamically to avoid circular dependency
    const { getMemberList } = await import('@/api/member')
    const res = await getMemberList({ keyword: query, page: 1, per_page: 20 })
    userOptions.value = (res.data || []).map((m: any) => ({
      id: m.id,
      nickname: m.nickname || m.name || '未知用户',
      phone: m.phone || ''
    }))
  } catch (error) {
    console.error('Failed to search users:', error)
    userOptions.value = []
  } finally {
    userSearchLoading.value = false
  }
}

async function submitManualRecharge() {
  if (!manualFormRef.value) return
  
  try {
    await manualFormRef.value.validate()
  } catch {
    return
  }

  if (manualForm.amount <= 0) {
    ElMessage.warning('充值金额必须大于0')
    return
  }

  manualSubmitting.value = true
  try {
    await createManualRecharge({
      user_id: manualForm.user_id,
      amount: manualForm.amount,
      transaction_id: manualForm.transaction_id,
      remark: manualForm.remark
    })
    ElMessage.success('手动补单成功')
    manualFormVisible.value = false
    loadRecharges()
  } catch (error: any) {
    console.error('Failed to create manual recharge:', error)
    ElMessage.error(error.message || '手动补单失败')
  } finally {
    manualSubmitting.value = false
  }
}

function handleConfirm(recharge: RechargeRecord) {
  currentRecharge.value = recharge
  confirmForm.transaction_id = ''
  confirmForm.remark = ''
  confirmFormVisible.value = true
}

async function submitConfirmRecharge() {
  if (!currentRecharge.value) return

  confirmSubmitting.value = true
  try {
    await confirmRecharge(currentRecharge.value.id, {
      transaction_id: confirmForm.transaction_id,
      remark: confirmForm.remark
    })
    ElMessage.success('补单确认成功')
    confirmFormVisible.value = false
    loadRecharges()
  } catch (error: any) {
    console.error('Failed to confirm recharge:', error)
    ElMessage.error(error.message || '补单确认失败')
  } finally {
    confirmSubmitting.value = false
  }
}

async function handleExport() {
  exportLoading.value = true
  try {
    const res = await exportRecharges({
      status: filter.status,
      payment_method: filter.payment_method,
      keyword: filter.keyword,
      start_date: filter.start_date,
      end_date: filter.end_date
    })

    const columns: ExportColumn[] = [
      { key: 'created_at', title: '创建时间', width: 20 },
      { key: 'order_no', title: '订单号', width: 25 },
      { key: 'user_name', title: '用户名', width: 15 },
      { key: 'user_phone', title: '手机号', width: 15 },
      { key: 'amount', title: '充值金额', width: 12, formatter: (v) => v?.toFixed(2) || '0.00' },
      { key: 'payment_method', title: '支付方式', width: 12, formatter: (v) => getPaymentMethodLabel(v) },
      { key: 'status', title: '状态', width: 10, formatter: (v) => getRechargeStatusLabel(v) },
      { key: 'transaction_id', title: '交易号', width: 25 },
      { key: 'paid_at', title: '支付时间', width: 20 },
      { key: 'operator', title: '操作员', width: 12 },
      { key: 'remark', title: '备注', width: 25 }
    ]

    await exportToExcel(res.data || [], columns, '充值记录')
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
  loadRecharges()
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

.stat-card.today {
  background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
}

.stat-card.pending {
  background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
}

.stat-card.wechat {
  background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
}

.stat-card.alipay {
  background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
}

.stat-card.manual {
  background: linear-gradient(135deg, #fff8e1 0%, #ffecb3 100%);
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
.stat-card.today .stat-icon { color: #67c23a; }
.stat-card.pending .stat-icon { color: #e6a23c; }
.stat-card.wechat .stat-icon { color: #07c160; }
.stat-card.alipay .stat-icon { color: #1677ff; }
.stat-card.manual .stat-icon { color: #f59e0b; }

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

.order-no {
  font-family: monospace;
  color: #606266;
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-info {
  display: flex;
  flex-direction: column;
}

.user-info .name {
  font-weight: 500;
  color: #303133;
}

.user-info .phone {
  font-size: 12px;
  color: #909399;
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
