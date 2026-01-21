<template>
  <div class="aftersale-page">
    <!-- 分类标签 -->
    <div class="status-tabs">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <el-tab-pane :label="`全部(${statusCounts.all})`" name="all" />
        <el-tab-pane :label="`待审核(${statusCounts.pending})`" name="pending" />
        <el-tab-pane :label="`已同意(${statusCounts.approved})`" name="approved" />
        <el-tab-pane :label="`已拒绝(${statusCounts.rejected})`" name="rejected" />
        <el-tab-pane :label="`已完成(${statusCounts.completed})`" name="completed" />
      </el-tabs>
    </div>
    
    <div class="page-header">
      <el-form :inline="true" :model="searchForm">
        <el-form-item label="退款单号">
          <el-input v-model="searchForm.refund_no" placeholder="退款单号" clearable />
        </el-form-item>
        <el-form-item label="订单号">
          <el-input v-model="searchForm.order_no" placeholder="订单号" clearable />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="searchForm.type" placeholder="全部类型" clearable>
            <el-option label="仅退款" value="refund_only" />
            <el-option label="退货退款" value="return_refund" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchList">搜索</el-button>
        </el-form-item>
      </el-form>
    </div>

    <el-table :data="refundList" v-loading="loading" border>
      <el-table-column prop="refund_no" label="退款单号" width="200" />
      <el-table-column prop="order_no" label="订单号" width="200" />
      <el-table-column prop="member_name" label="用户" width="100" />
      <el-table-column prop="type" label="类型" width="100">
        <template #default="{ row }">
          <el-tag :type="row.type === 'refund_only' ? 'warning' : 'danger'">
            {{ row.type === 'refund_only' ? '仅退款' : '退货退款' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="amount" label="退款金额" width="100">
        <template #default="{ row }">¥{{ row.amount?.toFixed(2) }}</template>
      </el-table-column>
      <el-table-column prop="reason" label="退款原因" min-width="150" show-overflow-tooltip />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="申请时间" width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleView(row)">查看</el-button>
          <template v-if="row.status === 'pending'">
            <el-button type="success" link @click="handleApprove(row)">同意</el-button>
            <el-button type="danger" link @click="handleReject(row)">拒绝</el-button>
          </template>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="fetchList" style="margin-top: 16px" />

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailVisible" title="退款详情" width="600px">
      <el-descriptions :column="2" border v-if="currentItem">
        <el-descriptions-item label="退款单号">{{ currentItem.refund_no }}</el-descriptions-item>
        <el-descriptions-item label="订单号">{{ currentItem.order_no }}</el-descriptions-item>
        <el-descriptions-item label="用户">{{ currentItem.member_name }}</el-descriptions-item>
        <el-descriptions-item label="类型">{{ currentItem.type === 'refund_only' ? '仅退款' : '退货退款' }}</el-descriptions-item>
        <el-descriptions-item label="退款金额">¥{{ currentItem.amount?.toFixed(2) }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="statusType(currentItem.status)">{{ statusText(currentItem.status) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="退款原因" :span="2">{{ currentItem.reason }}</el-descriptions-item>
        <el-descriptions-item label="退款说明" :span="2">{{ currentItem.description || '无' }}</el-descriptions-item>
        <el-descriptions-item label="凭证图片" :span="2" v-if="currentItem.images?.length">
          <el-image 
            v-for="img in currentItem.images" 
            :key="img" 
            :src="img" 
            style="width: 80px; height: 80px; margin-right: 8px" 
            fit="cover" 
            preview-teleported 
            :preview-src-list="currentItem.images" 
          />
        </el-descriptions-item>
        <el-descriptions-item label="申请时间">{{ formatTime(currentItem.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="审核时间" v-if="currentItem.reviewed_at">{{ formatTime(currentItem.reviewed_at) }}</el-descriptions-item>
        <el-descriptions-item label="审核人" v-if="currentItem.reviewed_by">{{ currentItem.reviewed_by }}</el-descriptions-item>
        <el-descriptions-item label="拒绝原因" :span="2" v-if="currentItem.reject_reason">{{ currentItem.reject_reason }}</el-descriptions-item>
      </el-descriptions>
      
      <!-- 待审核状态显示操作按钮 -->
      <template #footer v-if="currentItem?.status === 'pending'">
        <el-button @click="detailVisible = false">关闭</el-button>
        <el-button type="danger" @click="handleReject(currentItem)">拒绝</el-button>
        <el-button type="success" @click="handleApprove(currentItem)">同意退款</el-button>
      </template>
    </el-dialog>

    <!-- 拒绝原因弹窗 -->
    <el-dialog v-model="rejectVisible" title="拒绝原因" width="400px">
      <el-input v-model="rejectReason" type="textarea" :rows="3" placeholder="请输入拒绝原因" />
      <template #footer>
        <el-button @click="rejectVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmReject">确定</el-button>
      </template>
    </el-dialog>

    <!-- 同意退款弹窗（可修改金额） -->
    <el-dialog v-model="approveVisible" title="审核退款" width="450px">
      <el-form :model="approveForm" label-width="100px" v-if="currentItem">
        <el-form-item label="申请金额">
          <span style="color: #f56c6c; font-weight: bold;">¥{{ currentItem.amount?.toFixed(2) }}</span>
        </el-form-item>
        <el-form-item label="实际退款">
          <el-input-number
            v-model="approveForm.amount"
            :min="0.01"
            :max="currentItem.amount"
            :precision="2"
            :step="1"
            controls-position="right"
            style="width: 180px"
          />
          <span style="margin-left: 10px; color: #909399; font-size: 12px;">
            最多 ¥{{ currentItem.amount?.toFixed(2) }}
          </span>
        </el-form-item>
        <el-form-item label="备注">
          <el-input 
            v-model="approveForm.remark" 
            type="textarea" 
            :rows="2" 
            placeholder="审核备注（选填）" 
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="approveVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmApprove">确认退款</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const refundList = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const searchForm = ref({ refund_no: '', order_no: '', type: '' })
const detailVisible = ref(false)
const rejectVisible = ref(false)
const approveVisible = ref(false)
const currentItem = ref<any>(null)
const rejectReason = ref('')
const approveForm = ref({ amount: 0, remark: '' })
const activeTab = ref('all')
const statusCounts = ref({ all: 0, pending: 0, approved: 0, rejected: 0, completed: 0 })

const handleTabChange = (tab: string) => {
  activeTab.value = tab
  page.value = 1
  fetchList()
}

const statusType = (status: string) => {
  const map: Record<string, string> = { 
    pending: 'warning', 
    approved: 'primary', 
    rejected: 'danger', 
    completed: 'success', 
    cancelled: 'info' 
  }
  return map[status] || 'info'
}

const statusText = (status: string) => {
  const map: Record<string, string> = { 
    pending: '待审核', 
    approved: '已同意', 
    rejected: '已拒绝', 
    completed: '已完成', 
    cancelled: '已取消' 
  }
  return map[status] || status
}

const formatTime = (time: string) => {
  if (!time) return ''
  return time.replace('T', ' ').substring(0, 19)
}

const fetchList = async () => {
  loading.value = true
  try {
    const status = activeTab.value === 'all' ? '' : activeTab.value
    const params: any = { 
      page: page.value, 
      per_page: pageSize.value
    }
    if (status) params.status = status
    if (searchForm.value.refund_no) params.refund_no = searchForm.value.refund_no
    if (searchForm.value.order_no) params.order_no = searchForm.value.order_no
    if (searchForm.value.type) params.type = searchForm.value.type
    
    const res: any = await request.get('/operator/refunds', { params })
    refundList.value = res?.data || res?.list || []
    total.value = res?.total || 0
  } catch (e) {
    console.error('获取退款列表失败:', e)
  } finally {
    loading.value = false
  }
}

const fetchStatusCounts = async () => {
  try {
    const res: any = await request.get('/operator/refunds/statistics')
    if (res) {
      statusCounts.value = {
        all: (res.pending_count || 0) + (res.approved_count || 0) + (res.rejected_count || 0) + (res.completed_count || 0),
        pending: res.pending_count || 0,
        approved: res.approved_count || 0,
        rejected: res.rejected_count || 0,
        completed: res.completed_count || 0
      }
    }
  } catch (e) {
    console.error('获取统计失败:', e)
  }
}

const handleView = (row: any) => {
  currentItem.value = row
  detailVisible.value = true
}

const handleApprove = async (row: any) => {
  currentItem.value = row
  approveForm.value = {
    amount: row.amount,
    remark: ''
  }
  approveVisible.value = true
}

const confirmApprove = async () => {
  if (approveForm.value.amount <= 0) {
    ElMessage.warning('退款金额必须大于0')
    return
  }
  if (approveForm.value.amount > currentItem.value.amount) {
    ElMessage.warning('退款金额不能超过申请金额')
    return
  }
  
  const isPartial = approveForm.value.amount < currentItem.value.amount
  const confirmMsg = isPartial 
    ? `用户申请退款 ¥${currentItem.value.amount.toFixed(2)}，实际退款 ¥${approveForm.value.amount.toFixed(2)}，确定执行？`
    : '确定同意该退款申请？退款将自动执行。'
  
  try {
    await ElMessageBox.confirm(confirmMsg, '确认退款')
    await request.post(`/operator/refunds/${currentItem.value.id}/review`, { 
      approved: true,
      adjusted_amount: approveForm.value.amount,
      remark: approveForm.value.remark
    })
    ElMessage.success('退款成功')
    approveVisible.value = false
    detailVisible.value = false
    fetchList()
    fetchStatusCounts()
  } catch (e: any) {
    if (e !== 'cancel') {
      ElMessage.error(e.message || '操作失败')
    }
  }
}

const handleReject = (row: any) => {
  currentItem.value = row
  rejectReason.value = ''
  rejectVisible.value = true
}

const confirmReject = async () => {
  if (!rejectReason.value.trim()) {
    ElMessage.warning('请输入拒绝原因')
    return
  }
  try {
    await request.post(`/operator/refunds/${currentItem.value.id}/review`, { 
      approved: false, 
      reject_reason: rejectReason.value 
    })
    ElMessage.success('已拒绝')
    rejectVisible.value = false
    detailVisible.value = false
    fetchList()
    fetchStatusCounts()
  } catch (e: any) {
    ElMessage.error(e.message || '操作失败')
  }
}

onMounted(() => {
  fetchList()
  fetchStatusCounts()
})
</script>

<style scoped>
.aftersale-page { padding: 20px; }
.status-tabs { margin-bottom: 16px; background: #fff; padding: 0 16px; border-radius: 4px; }
.page-header { margin-bottom: 16px; }
</style>
