<template>
  <div class="refund-audit-form">
    <!-- 退款信息摘要 -->
    <el-descriptions :column="2" border size="small" class="summary">
      <el-descriptions-item label="退款单号">{{ refund.refund_no }}</el-descriptions-item>
      <el-descriptions-item label="申请退款金额">
        <span class="amount">¥{{ refund.amount?.toFixed(2) }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="退款类型">
        {{ getRefundTypeLabel(refund.type) }}
      </el-descriptions-item>
      <el-descriptions-item label="退款原因">{{ refund.reason }}</el-descriptions-item>
    </el-descriptions>

    <!-- 审核表单 -->
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px" class="audit-form">
      <el-form-item label="审核结果" prop="approved">
        <el-radio-group v-model="form.approved" @change="handleApprovedChange">
          <el-radio :value="true">通过</el-radio>
          <el-radio :value="false">拒绝</el-radio>
        </el-radio-group>
      </el-form-item>

      <!-- 退款金额调整（通过时显示） -->
      <el-form-item v-if="form.approved === true" label="退款金额" prop="adjusted_amount">
        <div class="amount-adjustment">
          <el-input-number
            v-model="form.adjusted_amount"
            :min="0.01"
            :max="refund.amount"
            :precision="2"
            :step="0.01"
            placeholder="退款金额"
            style="width: 200px"
          />
          <span class="amount-hint">
            最大可退: ¥{{ refund.amount?.toFixed(2) }}
          </span>
        </div>
        <div class="amount-tip">
          <el-icon><InfoFilled /></el-icon>
          <span>可调整退款金额，但不能超过申请金额</span>
        </div>
      </el-form-item>

      <!-- 拒绝原因（拒绝时显示） -->
      <el-form-item v-if="form.approved === false" label="拒绝原因" prop="reject_reason">
        <el-input
          v-model="form.reject_reason"
          type="textarea"
          :rows="3"
          placeholder="请输入拒绝原因"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>

      <!-- 退货地址（退货退款类型且通过时显示） -->
      <el-form-item
        v-if="refund.type === 'return' && form.approved === true"
        label="退货地址"
        prop="return_address"
      >
        <el-input
          v-model="form.return_address"
          type="textarea"
          :rows="2"
          placeholder="请输入退货地址，用户将按此地址寄回商品"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>
    </el-form>

    <!-- 操作按钮 -->
    <div class="form-actions">
      <el-button @click="handleCancel">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        确认提交
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import { InfoFilled } from '@element-plus/icons-vue'
import {
  reviewRefund,
  getRefundTypeLabel,
  type Refund,
  type ReviewRefundRequest
} from '@/api/refund'

const props = defineProps<{
  refund: Refund
}>()

const emit = defineEmits<{
  success: []
  cancel: []
}>()

const formRef = ref<FormInstance>()
const submitting = ref(false)

interface FormData extends ReviewRefundRequest {
  adjusted_amount: number
}

const form = reactive<FormData>({
  approved: true,
  reject_reason: '',
  return_address: '',
  adjusted_amount: props.refund.amount || 0
})

// Initialize adjusted_amount when refund changes
watch(() => props.refund, (newRefund) => {
  if (newRefund) {
    form.adjusted_amount = newRefund.amount || 0
  }
}, { immediate: true })

// Reset adjusted_amount when approval status changes
function handleApprovedChange(approved: boolean) {
  if (approved) {
    form.adjusted_amount = props.refund.amount || 0
  }
}


// Validation rules
const rules = computed<FormRules>(() => ({
  approved: [
    { required: true, message: '请选择审核结果', trigger: 'change' }
  ],
  adjusted_amount: form.approved === true ? [
    { required: true, message: '请输入退款金额', trigger: 'blur' },
    {
      validator: (_rule: any, value: number, callback: (error?: Error) => void) => {
        if (value <= 0) {
          callback(new Error('退款金额必须大于0'))
        } else if (value > props.refund.amount) {
          callback(new Error('退款金额不能超过申请金额'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ] : [],
  reject_reason: form.approved === false ? [
    { required: true, message: '请输入拒绝原因', trigger: 'blur' }
  ] : [],
  return_address: props.refund.type === 'return' && form.approved === true ? [
    { required: true, message: '请输入退货地址', trigger: 'blur' }
  ] : []
}))

async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  submitting.value = true
  try {
    const data: ReviewRefundRequest = {
      approved: form.approved
    }

    if (!form.approved && form.reject_reason) {
      data.reject_reason = form.reject_reason
    }

    if (form.approved) {
      // Include adjusted amount if it's different from original
      if (form.adjusted_amount !== props.refund.amount) {
        data.adjusted_amount = form.adjusted_amount
      }
      
      if (props.refund.type === 'return' && form.return_address) {
        data.return_address = form.return_address
      }
    }

    await reviewRefund(props.refund.id, data)
    emit('success')
  } catch (error) {
    console.error('Failed to review refund:', error)
    ElMessage.error('审核提交失败')
  } finally {
    submitting.value = false
  }
}

function handleCancel() {
  emit('cancel')
}
</script>

<style scoped>
.refund-audit-form {
  padding: 10px 0;
}

.summary {
  margin-bottom: 20px;
}

.amount {
  color: #f56c6c;
  font-weight: 500;
}

.audit-form {
  margin-top: 20px;
}

.amount-adjustment {
  display: flex;
  align-items: center;
  gap: 12px;
}

.amount-hint {
  color: #909399;
  font-size: 13px;
}

.amount-tip {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 8px;
  color: #909399;
  font-size: 12px;
}

.amount-tip .el-icon {
  font-size: 14px;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid #ebeef5;
}
</style>
