<template>
  <div class="release-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <div>
            <div class="title">版本历史</div>
            <div class="subtitle">展示租户小程序版本演进记录，并提供上传体验版与提审动作入口。</div>
          </div>
          <el-button @click="goBack">返回小程序配置</el-button>
        </div>
      </template>

      <el-alert type="info" :closable="false" style="margin-bottom: 16px">
        当前应用状态：{{ getAppStatusText(auditStatus.app_status) }}，审核状态：{{ getAuditStatusText(auditStatus.audit_status) }}。
      </el-alert>

      <div class="action-bar">
        <el-button
          v-if="showUploadButton"
          type="primary"
          :loading="actionLoading"
          :disabled="!auditStatus.can_upload"
          @click="handleUploadExperience"
        >
          上传体验版
        </el-button>
        <el-button
          v-if="showSubmitAuditButton"
          :loading="actionLoading"
          :disabled="!auditStatus.can_submit_audit"
          @click="handleSubmitAudit"
        >
          提交审核
        </el-button>
      </div>

      <el-table :data="records" v-loading="loading" border>
        <el-table-column prop="version" label="版本号" min-width="120" />
        <el-table-column prop="version_desc" label="版本说明" min-width="220">
          <template #default="{ row }">
            {{ row.version_desc || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="流程状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ getStatusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="审核状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getAuditStatusType(row.audit_status)">{{ getAuditStatusText(row.audit_status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="audit_id" label="审核单号" min-width="140">
          <template #default="{ row }">
            {{ row.audit_id || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="operator_name" label="操作人" width="120">
          <template #default="{ row }">
            {{ row.operator_name || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="source" label="来源" width="120">
          <template #default="{ row }">
            {{ row.source || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="completed_at" label="完成时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.completed_at) }}
          </template>
        </el-table-column>
      </el-table>

      <div class="empty-tip" v-if="!loading && records.length === 0">
        暂无版本历史，点击“上传体验版”后可生成首条记录。
      </div>

      <div class="pagination-wrapper" v-if="total > 0">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="perPage"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @current-change="refreshData"
          @size-change="handleSizeChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getMiniProgramAuditStatus,
  getMiniProgramVersionHistory,
  submitMiniProgramAudit,
  type MiniProgramAuditStatus,
  type MiniProgramReleaseRecord,
  uploadMiniProgramExperience
} from '@/api/miniprogramRelease'

const router = useRouter()
const loading = ref(false)
const actionLoading = ref(false)
const records = ref<MiniProgramReleaseRecord[]>([])
const total = ref(0)
const page = ref(1)
const perPage = ref(10)
const auditStatus = ref<MiniProgramAuditStatus>({
  app_status: '',
  audit_status: '',
  audit_id: '',
  audit_reason: '',
  current_version: '',
  current_version_desc: '',
  can_upload: true,
  can_submit_audit: false,
  can_release: false
})

const showUploadButton = computed(() => {
  return auditStatus.value.app_status !== 'unconfigured'
})
const showSubmitAuditButton = computed(() => {
  return auditStatus.value.can_submit_audit
})

function formatDateTime(value: string | null | undefined) {
  if (!value) {
    return '-'
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }

  return date.toLocaleString('zh-CN', {
    hour12: false
  })
}

function getAppStatusText(status: string) {
  const map: Record<string, string> = {
    unconfigured: '未配置',
    configured: '已配置',
    uploaded: '已上传体验版',
    auditing: '审核中',
    released: '已发布',
    audit_rejected: '审核驳回'
  }
  return map[status] || status || '-'
}

function getStatusText(status: string) {
  const map: Record<string, string> = {
    pending: '待处理',
    processing: '处理中',
    success: '已完成',
    failed: '失败'
  }
  return map[status] || status || '-'
}

function getStatusType(status: string) {
  switch (status) {
    case 'success':
      return 'success'
    case 'failed':
      return 'danger'
    case 'processing':
      return 'warning'
    default:
      return 'info'
  }
}

function getAuditStatusText(status: string) {
  const map: Record<string, string> = {
    pending: '待审核',
    auditing: '审核中',
    approved: '审核通过',
    rejected: '审核驳回'
  }
  return map[status] || status || '-'
}

function getAuditStatusType(status: string) {
  switch (status) {
    case 'approved':
      return 'success'
    case 'rejected':
      return 'danger'
    case 'auditing':
      return 'warning'
    default:
      return 'info'
  }
}

async function loadData() {
  loading.value = true
  try {
    const res = await getMiniProgramVersionHistory({
      page: page.value,
      per_page: perPage.value
    })
    records.value = res.data || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load mini program version history:', error)
    ElMessage.error('加载版本历史失败')
  } finally {
    loading.value = false
  }
}

async function loadAuditStatus() {
  try {
    const latestAuditID = records.value.find((item) => item.audit_id)?.audit_id
    const res = await getMiniProgramAuditStatus(latestAuditID)
    auditStatus.value = res.data
  } catch (error) {
    console.error('Failed to load mini program audit status:', error)
  }
}

async function refreshData() {
  await loadData()
  await loadAuditStatus()
}

async function handleUploadExperience() {
  actionLoading.value = true
  try {
    const res = await uploadMiniProgramExperience({
      operator_name: '租户管理员'
    })
    ElMessage.success(res.message || '上传体验版成功')
    page.value = 1
    await refreshData()
  } catch (error) {
    console.error('Failed to upload mini program experience:', error)
    ElMessage.error('上传体验版失败')
  } finally {
    actionLoading.value = false
  }
}

async function handleSubmitAudit() {
  try {
    const { value } = await ElMessageBox.prompt('请输入审核说明（可选）', '提交审核', {
      confirmButtonText: '提交',
      cancelButtonText: '取消',
      inputPlaceholder: '例如：功能已自测通过，申请提审'
    })

    actionLoading.value = true
    const res = await submitMiniProgramAudit({
      operator_name: '租户管理员',
      audit_reason: value || ''
    })
    ElMessage.success(res.message || '提交审核成功')
    page.value = 1
    await refreshData()
  } catch (error: any) {
    if (error === 'cancel' || error?.action === 'cancel') {
      return
    }
    console.error('Failed to submit mini program audit:', error)
    ElMessage.error('提交审核失败')
  } finally {
    actionLoading.value = false
  }
}

function handleSizeChange(size: number) {
  perPage.value = size
  page.value = 1
  refreshData()
}

function goBack() {
  router.push('/settings/miniprogram')
}

onMounted(async () => {
  await refreshData()
})
</script>

<style scoped>
.release-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
}

.title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.subtitle {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}

.action-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.empty-tip {
  margin-top: 16px;
  padding: 16px;
  border-radius: 8px;
  background: #f5f7fa;
  color: #909399;
  text-align: center;
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
