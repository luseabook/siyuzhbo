<template>
  <div class="complaint-list-page">
    <div class="page-header">
      <h2>微信客诉管理</h2>
      <div class="header-actions">
        <el-button type="primary" @click="handleExport">导出</el-button>
        <el-button @click="handleRefresh">刷新</el-button>
      </div>
    </div>
    
    <!-- 统计卡片 -->
    <div class="statistics-cards">
      <el-card class="stat-card" @click="filterByStatus('')">
        <div class="stat-content">
          <div class="stat-label">全部</div>
          <div class="stat-value">{{ statistics.total_count }}</div>
        </div>
      </el-card>
      <el-card class="stat-card pending" @click="filterByStatus('PENDING')">
        <div class="stat-content">
          <div class="stat-label">待处理</div>
          <div class="stat-value">{{ statistics.pending_count }}</div>
        </div>
      </el-card>
      <el-card class="stat-card processing" @click="filterByStatus('PROCESSING')">
        <div class="stat-content">
          <div class="stat-label">处理中</div>
          <div class="stat-value">{{ statistics.processing_count }}</div>
        </div>
      </el-card>
      <el-card class="stat-card processed" @click="filterByStatus('PROCESSED')">
        <div class="stat-content">
          <div class="stat-label">已处理</div>
          <div class="stat-value">{{ statistics.processed_count }}</div>
        </div>
      </el-card>
    </div>

    <!-- 筛选条件 -->
    <el-card class="filter-card">
      <el-form :inline="true" :model="filter">
        <el-form-item label="日期范围">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            @change="handleDateChange"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filter.status" placeholder="全部" clearable @change="handleSearch">
            <el-option label="待处理" value="PENDING" />
            <el-option label="处理中" value="PROCESSING" />
            <el-option label="已处理" value="PROCESSED" />
          </el-select>
        </el-form-item>
        <el-form-item label="处理人">
          <el-select v-model="filter.assigned_operator_id" placeholder="全部" clearable @change="handleSearch">
            <el-option
              v-for="op in operators"
              :key="op.id"
              :label="op.name"
              :value="op.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-input
            v-model="filter.keyword"
            placeholder="投诉单号/订单号"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 投诉列表 -->
    <el-card class="table-card">
      <el-table
        ref="tableRef"
        v-loading="loading"
        :data="complaints"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="complaint_id" label="投诉单号" width="180" />
        <el-table-column prop="complaint_time" label="投诉时间" width="160">
          <template #default="{ row }">
            {{ formatTime(row.complaint_time) }}
          </template>
        </el-table-column>
        <el-table-column prop="complaint_detail" label="投诉内容" min-width="200" show-overflow-tooltip />
        <el-table-column prop="complaint_state" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.complaint_state)">
              {{ getStatusText(row.complaint_state) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="紧急度" width="120">
          <template #default="{ row }">
            <span :class="getUrgencyClass(row)">
              {{ getUrgencyText(row) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="assigned_operator_name" label="处理人" width="100" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleViewDetail(row)">查看</el-button>
            <el-button
              v-if="row.complaint_state !== 'PROCESSED'"
              type="success"
              link
              @click="handleComplete(row)"
            >
              完成
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 批量操作和分页 -->
      <div class="table-footer">
        <div class="batch-actions">
          <el-button :disabled="!selectedComplaints.length" @click="handleBatchResponse">
            批量回复
          </el-button>
          <el-button :disabled="!selectedComplaints.length" @click="handleBatchComplete">
            批量完成
          </el-button>
        </div>
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.per_page"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSearch"
          @current-change="handleSearch"
        />
      </div>
    </el-card>

    <!-- 批量回复对话框 -->
    <el-dialog v-model="batchResponseVisible" title="批量回复" width="500px">
      <el-form>
        <el-form-item label="回复内容">
          <el-input
            v-model="batchResponseContent"
            type="textarea"
            :rows="4"
            :maxlength="200"
            show-word-limit
            placeholder="请输入回复内容（最多200字）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchResponseVisible = false">取消</el-button>
        <el-button type="primary" @click="submitBatchResponse">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useComplaintStore } from '@/store/complaint'
import type { Complaint, ComplaintFilter, ComplaintState, ComplaintStatistics } from '@/api/complaint'

const router = useRouter()
const complaintStore = useComplaintStore()

const loading = ref(false)
const complaints = ref<Complaint[]>([])
const total = ref(0)
const selectedComplaints = ref<Complaint[]>([])
const dateRange = ref<[string, string] | null>(null)
const batchResponseVisible = ref(false)
const batchResponseContent = ref('')
const operators = ref<{ id: string; name: string }[]>([])

const filter = reactive<ComplaintFilter>({
  page: 1,
  per_page: 20,
  status: undefined,
  keyword: undefined,
  assigned_operator_id: undefined,
  begin_date: undefined,
  end_date: undefined
})

const statistics = computed<ComplaintStatistics>(() => complaintStore.statistics || {
  total_count: 0,
  pending_count: 0,
  processing_count: 0,
  processed_count: 0,
  sla_at_risk_count: 0,
  sla_breached_count: 0,
  avg_response_time_h: 0,
  sla_compliance_rate: 0,
  trend_data: [],
  type_distribution: []
})

const formatTime = (time: string) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const getStatusType = (status: string) => {
  const map: Record<string, string> = {
    PENDING: 'danger',
    PROCESSING: 'warning',
    PROCESSED: 'success'
  }
  return map[status] || 'info'
}

const getStatusText = (status: string) => {
  const map: Record<string, string> = {
    PENDING: '待处理',
    PROCESSING: '处理中',
    PROCESSED: '已处理'
  }
  return map[status] || status
}

const getUrgencyClass = (row: Complaint) => {
  if (row.sla_breached) return 'urgency-breached'
  if (!row.sla_deadline) return 'urgency-normal'
  const deadline = new Date(row.sla_deadline).getTime()
  const now = Date.now()
  const hoursLeft = (deadline - now) / (1000 * 60 * 60)
  if (hoursLeft <= 4) return 'urgency-warning'
  return 'urgency-normal'
}

const getUrgencyText = (row: Complaint) => {
  if (row.sla_breached) return '❌ 已超时'
  if (!row.sla_deadline) return '-'
  const deadline = new Date(row.sla_deadline).getTime()
  const now = Date.now()
  const hoursLeft = (deadline - now) / (1000 * 60 * 60)
  if (hoursLeft <= 0) return '❌ 已超时'
  if (hoursLeft <= 4) return `⚠️ ${hoursLeft.toFixed(1)}h`
  return `${hoursLeft.toFixed(1)}h`
}

const handleDateChange = (val: [string, string] | null) => {
  if (val) {
    filter.begin_date = val[0]
    filter.end_date = val[1]
  } else {
    filter.begin_date = undefined
    filter.end_date = undefined
  }
  handleSearch()
}

const filterByStatus = (status: ComplaintState | '') => {
  filter.status = status || undefined
  handleSearch()
}

const handleSearch = async () => {
  loading.value = true
  try {
    await complaintStore.fetchComplaints(filter)
    complaints.value = complaintStore.complaints
    total.value = complaintStore.total
  } finally {
    loading.value = false
  }
}

const handleRefresh = () => {
  handleSearch()
  complaintStore.fetchStatistics()
}

const handleExport = async () => {
  try {
    await complaintStore.exportData(filter)
    ElMessage.success('导出任务已创建，请稍后下载')
  } catch {
    ElMessage.error('导出失败')
  }
}

const handleSelectionChange = (selection: Complaint[]) => {
  selectedComplaints.value = selection
}

const handleViewDetail = (row: Complaint) => {
  router.push(`/complaint/${row.id}`)
}

const handleComplete = async (row: Complaint) => {
  try {
    await ElMessageBox.confirm('确定要标记该投诉为已完成吗？', '提示', {
      type: 'warning'
    })
    await complaintStore.markComplete(row.id)
    ElMessage.success('操作成功')
    handleSearch()
  } catch {
    // User cancelled or error occurred
  }
}

const handleBatchResponse = () => {
  if (selectedComplaints.value.length > 50) {
    ElMessage.warning('批量操作最多选择50条')
    return
  }
  batchResponseContent.value = ''
  batchResponseVisible.value = true
}

const submitBatchResponse = async () => {
  if (!batchResponseContent.value.trim()) {
    ElMessage.warning('请输入回复内容')
    return
  }
  try {
    // Update selected IDs in store
    complaintStore.selectedIds = selectedComplaints.value.map(c => c.id)
    await complaintStore.submitBatchResponse(batchResponseContent.value)
    ElMessage.success('批量回复成功')
    batchResponseVisible.value = false
    handleSearch()
  } catch {
    ElMessage.error('批量回复失败')
  }
}

const handleBatchComplete = async () => {
  if (selectedComplaints.value.length > 50) {
    ElMessage.warning('批量操作最多选择50条')
    return
  }
  try {
    await ElMessageBox.confirm(`确定要将选中的 ${selectedComplaints.value.length} 条投诉标记为已完成吗？`, '提示', {
      type: 'warning'
    })
    // Update selected IDs in store
    complaintStore.selectedIds = selectedComplaints.value.map(c => c.id)
    await complaintStore.submitBatchComplete()
    ElMessage.success('批量完成成功')
    handleSearch()
  } catch {
    // User cancelled or error occurred
  }
}

onMounted(() => {
  handleSearch()
  complaintStore.fetchStatistics()
})
</script>

<style scoped lang="scss">
.complaint-list-page {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;

  h2 {
    margin: 0;
  }
}

.statistics-cards {
  display: flex;
  gap: 16px;
  margin-bottom: 20px;

  .stat-card {
    flex: 1;
    cursor: pointer;
    transition: all 0.3s;

    &:hover {
      transform: translateY(-2px);
      box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    }

    &.pending .stat-value {
      color: #f56c6c;
    }

    &.processing .stat-value {
      color: #e6a23c;
    }

    &.processed .stat-value {
      color: #67c23a;
    }
  }

  .stat-content {
    text-align: center;
  }

  .stat-label {
    font-size: 14px;
    color: #909399;
    margin-bottom: 8px;
  }

  .stat-value {
    font-size: 28px;
    font-weight: bold;
    color: #303133;
  }
}

.filter-card {
  margin-bottom: 20px;
}

.table-card {
  .table-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 20px;
  }
}

.urgency-normal {
  color: #67c23a;
}

.urgency-warning {
  color: #e6a23c;
}

.urgency-breached {
  color: #f56c6c;
  font-weight: bold;
}
</style>
