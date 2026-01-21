<template>
  <div class="after-sale-process-form">
    <!-- 售后信息摘要 -->
    <el-descriptions :column="2" border size="small" class="summary">
      <el-descriptions-item label="售后单号">{{ afterSale.after_sale_no }}</el-descriptions-item>
      <el-descriptions-item label="售后类型">
        <el-tag :type="getAfterSaleTypeTagType(afterSale.type)" size="small">
          {{ getAfterSaleTypeLabel(afterSale.type) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="商品名称">{{ afterSale.product_name }}</el-descriptions-item>
      <el-descriptions-item label="申请退款金额">
        <span class="amount">¥{{ afterSale.refund_amount?.toFixed(2) }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="申请原因" :span="2">{{ afterSale.reason }}</el-descriptions-item>
    </el-descriptions>

    <!-- 处理表单 -->
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px" class="process-form">
      <el-form-item label="处理结果" prop="action">
        <el-radio-group v-model="form.action" @change="handleActionChange">
          <el-radio value="approve">同意</el-radio>
          <el-radio value="reject">拒绝</el-radio>
        </el-radio-group>
      </el-form-item>

      <!-- 拒绝原因（拒绝时显示） -->
      <el-form-item v-if="form.action === 'reject'" label="拒绝原因" prop="reject_reason">
        <el-input
          v-model="form.reject_reason"
          type="textarea"
          :rows="3"
          placeholder="请输入拒绝原因"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>

      <!-- 退货地址（退货/换货类型且同意时显示） -->
      <template v-if="needReturnAddress && form.action === 'approve'">
        <el-divider content-position="left">退货地址信息</el-divider>
        
        <el-form-item label="收货人" prop="return_contact">
          <el-input
            v-model="form.return_contact"
            placeholder="请输入收货人姓名"
            maxlength="50"
          />
        </el-form-item>

        <el-form-item label="联系电话" prop="return_phone">
          <el-input
            v-model="form.return_phone"
            placeholder="请输入联系电话"
            maxlength="20"
          />
        </el-form-item>

        <el-form-item label="退货地址" prop="return_address">
          <el-input
            v-model="form.return_address"
            type="textarea"
            :rows="2"
            placeholder="请输入详细退货地址"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
      </template>

      <!-- 处理备注 -->
      <el-form-item label="处理备注" prop="remark">
        <el-input
          v-model="form.remark"
          type="textarea"
          :rows="2"
          placeholder="可选，填写处理备注"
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
import { ref, reactive, computed } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import {
  processAfterSale,
  getAfterSaleTypeLabel,
  getAfterSaleTypeTagType,
  type AfterSale,
  type ProcessAfterSaleRequest
} from '@/api/afterSale'

const props = defineProps<{
  afterSale: AfterSale
}>()

const emit = defineEmits<{
  success: []
  cancel: []
}>()

const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = reactive<ProcessAfterSaleRequest>({
  action: 'approve',
  reject_reason: '',
  return_address: '',
  return_contact: '',
  return_phone: '',
  remark: ''
})

// Check if return address is needed
const needReturnAddress = computed(() => {
  return props.afterSale.type === 'return' || props.afterSale.type === 'exchange'
})

// Reset form when action changes
function handleActionChange() {
  if (form.action === 'approve') {
    form.reject_reason = ''
  } else {
    form.return_address = ''
    form.return_contact = ''
    form.return_phone = ''
  }
}

// Validation rules
const rules = computed<FormRules>(() => ({
  action: [
    { required: true, message: '请选择处理结果', trigger: 'change' }
  ],
  reject_reason: form.action === 'reject' ? [
    { required: true, message: '请输入拒绝原因', trigger: 'blur' }
  ] : [],
  return_contact: needReturnAddress.value && form.action === 'approve' ? [
    { required: true, message: '请输入收货人姓名', trigger: 'blur' }
  ] : [],
  return_phone: needReturnAddress.value && form.action === 'approve' ? [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ] : [],
  return_address: needReturnAddress.value && form.action === 'approve' ? [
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
    const data: ProcessAfterSaleRequest = {
      action: form.action as 'approve' | 'reject'
    }

    if (form.action === 'reject' && form.reject_reason) {
      data.reject_reason = form.reject_reason
    }

    if (form.action === 'approve' && needReturnAddress.value) {
      data.return_address = form.return_address
      data.return_contact = form.return_contact
      data.return_phone = form.return_phone
    }

    if (form.remark) {
      data.remark = form.remark
    }

    await processAfterSale(props.afterSale.id, data)
    emit('success')
  } catch (error) {
    console.error('Failed to process after-sale:', error)
    ElMessage.error('处理提交失败')
  } finally {
    submitting.value = false
  }
}

function handleCancel() {
  emit('cancel')
}
</script>

<style scoped>
.after-sale-process-form {
  padding: 10px 0;
}

.summary {
  margin-bottom: 20px;
}

.amount {
  color: #f56c6c;
  font-weight: 500;
}

.process-form {
  margin-top: 20px;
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
