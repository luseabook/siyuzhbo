<template>
  <el-dialog
    v-model="dialogVisible"
    :title="dialogTitle"
    width="500px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div v-if="withdraw" class="withdraw-info">
      <!-- 提现信息摘要 -->
      <el-descriptions :column="1" border size="small">
        <el-descriptions-item label="推广员">
          <div class="promoter-info">
            <el-avatar :src="withdraw.promoter_avatar" :size="24" />
            <span class="promoter-name">{{ withdraw.promoter_name || '-' }}</span>
            <span class="promoter-phone">{{ withdraw.promoter_phone || '' }}</span>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="提现金额">
          <span class="amount">¥{{ formatMoney(withdraw.amount) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="申请时间">
          {{ formatDateTime(withdraw.created_at) }}
        </el-descriptions-item>
        <el-descriptions-item label="当前状态">
          <el-tag :type="getWithdrawStatusType(withdraw.status)" size="small">
            {{ getWithdrawStatusLabel(withdraw.status) }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>

      <!-- 审核表单 -->
      <el-form 
        v-if="mode === 'audit'" 
        ref="formRef" 
        :model="form" 
        :rules="rules" 
        label-width="80px"
        class="audit-form"
      >
        <el-form-item label="审核结果" prop="action">
          <el-radio-group v-model="form.action">
            <el-radio value="approve">
              <el-tag type="success" size="small">通过</el-tag>
            </el-radio>
            <el-radio value="reject">
              <el-tag type="danger" size="small">拒绝</el-tag>
            </el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item v-if="form.action === 'approve'" label="备注">
          <el-input
            v-model="form.remark"
            type="textarea"
            :rows="3"
            placeholder="可选，填写审核备注"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>

        <el-form-item v-if="form.action === 'reject'" label="拒绝原因" prop="reject_reason">
          <el-input
            v-model="form.reject_reason"
            type="textarea"
            :rows="3"
            placeholder="请填写拒绝原因"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
      </el-form>

      <!-- 打款表单 -->
      <el-form 
        v-if="mode === 'pay'" 
        ref="payFormRef" 
        :model="payForm" 
        label-width="80px"
        class="pay-form"
      >
        <el-alert
          title="确认打款"
          type="warning"
          description="请确认已完成线下打款操作后再标记为已打款"
          :closable="false"
          show-icon
          style="margin-bottom: 15px"
        />
        <el-form-item label="打款凭证">
          <el-upload
            class="payment-proof-upload"
            :action="uploadAction"
            :headers="uploadHeaders"
            :show-file-list="false"
            :on-success="handleUploadSuccess"
            :on-error="handleUploadError"
            :before-upload="beforeUpload"
            accept="image/*"
          >
            <div v-if="payForm.payment_proof" class="proof-preview">
              <el-image 
                :src="payForm.payment_proof" 
                fit="contain"
                :preview-src-list="[payForm.payment_proof]"
                preview-teleported
              />
              <el-button 
                type="danger" 
                size="small" 
                circle 
                class="remove-btn"
                @click.stop="payForm.payment_proof = ''"
              >
                <el-icon><Close /></el-icon>
              </el-button>
            </div>
            <div v-else class="upload-placeholder">
              <el-icon><Plus /></el-icon>
              <span>上传打款凭证</span>
            </div>
          </el-upload>
          <div class="upload-tip">支持 jpg、png 格式，可选</div>
        </el-form-item>
      </el-form>
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button 
          v-if="mode === 'audit'"
          type="primary" 
          @click="handleSubmitAudit"
          :loading="submitLoading"
        >
          提交审核
        </el-button>
        <el-button 
          v-if="mode === 'pay'"
          type="primary" 
          @click="handleSubmitPay"
          :loading="submitLoading"
        >
          确认打款
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Close } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import {
  approveWithdraw,
  rejectWithdraw,
  payWithdraw,
  getWithdrawStatusLabel,
  getWithdrawStatusType,
  type Withdraw
} from '@/api/withdraw'

const props = defineProps<{
  visible: boolean
  withdraw: Withdraw | null
  mode: 'audit' | 'pay'
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const payFormRef = ref<FormInstance>()
const submitLoading = ref(false)

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const dialogTitle = computed(() => {
  return props.mode === 'audit' ? '审核提现申请' : '确认打款'
})

// Audit form
const form = reactive({
  action: 'approve' as 'approve' | 'reject',
  remark: '',
  reject_reason: ''
})

const rules: FormRules = {
  action: [{ required: true, message: '请选择审核结果', trigger: 'change' }],
  reject_reason: [{ required: true, message: '请填写拒绝原因', trigger: 'blur' }]
}

// Pay form
const payForm = reactive({
  payment_proof: ''
})

// Upload config
const uploadAction = '/api/v1/operator/upload/image'
const uploadHeaders = computed(() => {
  const token = localStorage.getItem('tenant_token')
  return token ? { Authorization: `Bearer ${token}` } : {}
})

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

function handleClose() {
  form.action = 'approve'
  form.remark = ''
  form.reject_reason = ''
  payForm.payment_proof = ''
  emit('update:visible', false)
}

function beforeUpload(file: File) {
  const isImage = file.type.startsWith('image/')
  const isLt5M = file.size / 1024 / 1024 < 5

  if (!isImage) {
    ElMessage.error('只能上传图片文件')
    return false
  }
  if (!isLt5M) {
    ElMessage.error('图片大小不能超过 5MB')
    return false
  }
  return true
}

function handleUploadSuccess(response: any) {
  if (response.code === 0 && response.data?.url) {
    payForm.payment_proof = response.data.url
    ElMessage.success('上传成功')
  } else {
    ElMessage.error(response.message || '上传失败')
  }
}

function handleUploadError() {
  ElMessage.error('上传失败，请重试')
}

async function handleSubmitAudit() {
  if (!props.withdraw) return

  // Validate form
  if (form.action === 'reject' && !form.reject_reason.trim()) {
    ElMessage.warning('请填写拒绝原因')
    return
  }

  submitLoading.value = true
  try {
    if (form.action === 'approve') {
      await approveWithdraw(props.withdraw.id, { remark: form.remark })
      ElMessage.success('审核通过成功')
    } else {
      await rejectWithdraw(props.withdraw.id, { reject_reason: form.reject_reason })
      ElMessage.success('已拒绝该提现申请')
    }
    emit('success')
    handleClose()
  } catch (error: any) {
    console.error('Failed to submit audit:', error)
    ElMessage.error(error.message || '操作失败')
  } finally {
    submitLoading.value = false
  }
}

async function handleSubmitPay() {
  if (!props.withdraw) return

  submitLoading.value = true
  try {
    await payWithdraw(props.withdraw.id, { payment_proof: payForm.payment_proof })
    ElMessage.success('打款成功')
    emit('success')
    handleClose()
  } catch (error: any) {
    console.error('Failed to submit pay:', error)
    ElMessage.error(error.message || '操作失败')
  } finally {
    submitLoading.value = false
  }
}

// Reset form when dialog opens
watch(() => props.visible, (val) => {
  if (val) {
    form.action = 'approve'
    form.remark = ''
    form.reject_reason = ''
    payForm.payment_proof = ''
  }
})
</script>

<style scoped>
.withdraw-info {
  padding: 0 10px;
}

.promoter-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.promoter-name {
  font-weight: 500;
}

.promoter-phone {
  color: #909399;
  font-size: 12px;
}

.amount {
  font-size: 18px;
  font-weight: bold;
  color: #409eff;
}

.audit-form,
.pay-form {
  margin-top: 20px;
  padding-top: 15px;
  border-top: 1px solid #ebeef5;
}

.payment-proof-upload {
  width: 150px;
}

.proof-preview {
  position: relative;
  width: 150px;
  height: 150px;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  overflow: hidden;
}

.proof-preview .el-image {
  width: 100%;
  height: 100%;
}

.proof-preview .remove-btn {
  position: absolute;
  top: 5px;
  right: 5px;
}

.upload-placeholder {
  width: 150px;
  height: 150px;
  border: 1px dashed #dcdfe6;
  border-radius: 6px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #909399;
  cursor: pointer;
  transition: border-color 0.3s;
}

.upload-placeholder:hover {
  border-color: #409eff;
  color: #409eff;
}

.upload-placeholder .el-icon {
  font-size: 28px;
  margin-bottom: 8px;
}

.upload-placeholder span {
  font-size: 12px;
}

.upload-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 8px;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
