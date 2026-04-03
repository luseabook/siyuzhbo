<template>
  <div class="withdraw-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>分销提现</span>
        </div>
      </template>

      <!-- 统计卡片 -->
      <div class="stat-cards" v-loading="statsLoading">
        <div class="stat-card">
          <div class="stat-value">¥{{ formatMoney(Number(stats.approved_amount || 0) + Number(stats.pending_amount || 0)) }}</div>
          <div class="stat-label">累计提现申请</div>
        </div>
        <div class="stat-card">
          <div class="stat-value pending">{{ stats.pending_count || 0 }}</div>
          <div class="stat-label">待审核</div>
        </div>
        <div class="stat-card">
          <div class="stat-value success">¥{{ formatMoney(stats.approved_amount) }}</div>
          <div class="stat-label">已通过金额</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ stats.rejected_count || 0 }}</div>
          <div class="stat-label">已拒绝</div>
        </div>
      </div>

      <!-- 搜索筛选 -->
      <el-form :model="searchForm" inline class="search-form">
        <el-form-item label="关键词">
          <el-input v-model="searchForm.keyword" placeholder="用户昵称/手机号" clearable style="width: 180px" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="全部状态" clearable style="width: 120px">
            <el-option label="待审核" :value="0" />
            <el-option label="已通过" :value="1" />
            <el-option label="已拒绝" :value="-1" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 数据表格 -->
      <el-table :data="extractList" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column label="用户信息" min-width="150">
          <template #default="{ row }">
            <div class="user-info">
              <span class="name">{{ row.user_nickname || row.nickname || row.real_name || row.uid || '-' }}</span>
              <span class="phone">{{ row.user_phone || row.phone || '-' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="提现金额" width="120">
          <template #default="{ row }">
            <span class="money">¥{{ formatMoney(row.extract_price) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="提现方式" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="getExtractTypeTag(row.extract_type)">
              {{ getExtractTypeLabel(row.extract_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="账户信息" min-width="180">
          <template #default="{ row }">
            <div v-if="row.extract_type === 'bank'">
              <div>{{ row.bank_name }}</div>
              <div class="text-muted">{{ row.bank_code }}</div>
            </div>
            <div v-else-if="row.extract_type === 'weixin'">
              <div>微信: {{ row.wechat || '-' }}</div>
            </div>
            <div v-else-if="row.extract_type === 'alipay'">
              <div>支付宝: {{ row.alipay_code || '-' }}</div>
            </div>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="fail_msg" label="备注" min-width="150" show-overflow-tooltip />
        <el-table-column prop="created_at" label="申请时间" width="170" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleView(row)">详情</el-button>
            <template v-if="row.status === 0">
              <el-button type="success" link size="small" @click="handleApprove(row)">通过</el-button>
              <el-button type="danger" link size="small" @click="handleReject(row)">拒绝</el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @current-change="handlePageChange"
          @size-change="handleSizeChange"
        />
      </div>
    </el-card>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailVisible" title="提现详情" width="500px">
      <el-descriptions :column="1" border v-if="currentItem">
        <el-descriptions-item label="用户">{{ currentItem.user_nickname || currentItem.nickname || currentItem.real_name || currentItem.uid }}</el-descriptions-item>
        <el-descriptions-item label="手机号">{{ currentItem.user_phone || currentItem.phone || '-' }}</el-descriptions-item>
        <el-descriptions-item label="提现金额">¥{{ formatMoney(currentItem.extract_price) }}</el-descriptions-item>
        <el-descriptions-item label="提现方式">{{ getExtractTypeLabel(currentItem.extract_type) }}</el-descriptions-item>
        <el-descriptions-item v-if="currentItem.extract_type === 'bank'" label="银行名称">{{ currentItem.bank_name }}</el-descriptions-item>
        <el-descriptions-item v-if="currentItem.extract_type === 'bank'" label="银行卡号">{{ currentItem.bank_code }}</el-descriptions-item>
        <el-descriptions-item v-if="currentItem.extract_type === 'weixin'" label="微信号">{{ currentItem.wechat }}</el-descriptions-item>
        <el-descriptions-item v-if="currentItem.extract_type === 'alipay'" label="支付宝">{{ currentItem.alipay_code }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ getStatusLabel(currentItem.status) }}</el-descriptions-item>
        <el-descriptions-item label="申请时间">{{ currentItem.created_at }}</el-descriptions-item>
        <el-descriptions-item v-if="currentItem.fail_msg" label="备注">{{ currentItem.fail_msg }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>

    <!-- 拒绝原因弹窗 -->
    <el-dialog v-model="rejectVisible" title="拒绝原因" width="400px">
      <el-input v-model="rejectReason" type="textarea" :rows="3" placeholder="请输入拒绝原因" />
      <template #footer>
        <el-button @click="rejectVisible = false">取消</el-button>
        <el-button type="primary" :loading="rejectLoading" @click="confirmReject">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import request from '@/utils/request'

interface ExtractRecord {
  id: string
  uid: string
  user_nickname?: string
  user_phone?: string
  nickname?: string
  real_name?: string
  phone?: string
  extract_type: string
  extract_price: number | string
  bank_name?: string
  bank_code?: string
  wechat?: string
  alipay_code?: string
  status: number
  fail_msg?: string
  created_at: string
}

interface ExtractStats {
  pending_count: number
  pending_amount: number
  approved_count: number
  approved_amount: number
  rejected_count: number
}

// Search form
const searchForm = ref({
  keyword: '',
  status: undefined as number | undefined
})

// Data
const extractList = ref<ExtractRecord[]>([])
const stats = ref<ExtractStats>({
  pending_count: 0,
  pending_amount: 0,
  approved_count: 0,
  approved_amount: 0,
  rejected_count: 0
})
const loading = ref(false)
const statsLoading = ref(false)

// Pagination
const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0
})

// Detail dialog
const detailVisible = ref(false)
const currentItem = ref<ExtractRecord | null>(null)

// Reject dialog
const rejectVisible = ref(false)
const rejectReason = ref('')
const rejectLoading = ref(false)
const rejectingId = ref('')

// Format money
function formatMoney(value: number | string): string {
  const num = Number(value || 0)
  return Number.isFinite(num) ? num.toFixed(2) : '0.00'
}

// Get extract type label
function getExtractTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    bank: '银行卡',
    weixin: '微信',
    alipay: '支付宝'
  }
  return labels[type] || type
}

// Get extract type tag
function getExtractTypeTag(type: string): 'primary' | 'success' | 'warning' {
  const tags: Record<string, 'primary' | 'success' | 'warning'> = {
    bank: 'primary',
    weixin: 'success',
    alipay: 'warning'
  }
  return tags[type] || 'primary'
}

// Get status label
function getStatusLabel(status: number): string {
  const labels: Record<number, string> = {
    0: '待审核',
    1: '已通过',
    [-1]: '已拒绝'
  }
  return labels[status] || '未知'
}

// Get status type
function getStatusType(status: number): 'warning' | 'success' | 'danger' | 'info' {
  const types: Record<number, 'warning' | 'success' | 'danger' | 'info'> = {
    0: 'warning',
    1: 'success',
    [-1]: 'danger'
  }
  return types[status] || 'info'
}

// Load extract list
async function loadExtractList() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize
    }
    
    if (searchForm.value.keyword) {
      params.keyword = searchForm.value.keyword
    }
    if (searchForm.value.status !== undefined) {
      params.status = searchForm.value.status
    }

    const res = await request.get('/distribution/extracts', { params })
    extractList.value = res.list || []
    pagination.value.total = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '加载提现列表失败')
  } finally {
    loading.value = false
  }
}

// Load statistics
async function loadStats() {
  statsLoading.value = true
  try {
    const res = await request.get('/distribution/extracts/statistics')
    stats.value = res
  } catch (error) {
    console.error('Failed to load extract statistics:', error)
  } finally {
    statsLoading.value = false
  }
}

// Search
function handleSearch() {
  pagination.value.page = 1
  loadExtractList()
}

// Reset
function handleReset() {
  searchForm.value = {
    keyword: '',
    status: undefined
  }
  handleSearch()
}

// Page change
function handlePageChange(page: number) {
  pagination.value.page = page
  loadExtractList()
}

// Page size change
function handleSizeChange(size: number) {
  pagination.value.pageSize = size
  pagination.value.page = 1
  loadExtractList()
}

// View detail
function handleView(row: ExtractRecord) {
  currentItem.value = row
  detailVisible.value = true
}

// Approve
async function handleApprove(row: ExtractRecord) {
  try {
    await ElMessageBox.confirm('确定通过该提现申请？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await request.post(`/distribution/extracts/${row.id}/review`, {
      approved: true
    })
    ElMessage.success('审核通过')
    loadExtractList()
    loadStats()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '操作失败')
    }
  }
}

// Reject
function handleReject(row: ExtractRecord) {
  rejectingId.value = row.id
  rejectReason.value = ''
  rejectVisible.value = true
}

// Confirm reject
async function confirmReject() {
  if (!rejectReason.value.trim()) {
    ElMessage.warning('请输入拒绝原因')
    return
  }
  
  rejectLoading.value = true
  try {
    await request.post(`/distribution/extracts/${rejectingId.value}/review`, {
      approved: false,
      fail_msg: rejectReason.value
    })
    ElMessage.success('已拒绝')
    rejectVisible.value = false
    loadExtractList()
    loadStats()
  } catch (error: any) {
    ElMessage.error(error.message || '操作失败')
  } finally {
    rejectLoading.value = false
  }
}

onMounted(() => {
  loadExtractList()
  loadStats()
})
</script>

<style scoped>
.withdraw-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.stat-cards {
  display: flex;
  gap: 16px;
  margin-bottom: 20px;
}

.stat-card {
  flex: 1;
  background: #f5f7fa;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

.stat-value.pending {
  color: #e6a23c;
}

.stat-value.success {
  color: #67c23a;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 8px;
}

.search-form {
  margin-bottom: 20px;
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

.money {
  font-weight: 600;
  color: #f56c6c;
}

.text-muted {
  font-size: 12px;
  color: #909399;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
