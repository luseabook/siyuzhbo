<template>
  <div class="confirm-return-form">
    <!-- 退货信息摘要 -->
    <el-descriptions :column="2" border size="small" class="summary">
      <el-descriptions-item label="售后单号">{{ afterSale.after_sale_no }}</el-descriptions-item>
      <el-descriptions-item label="售后类型">
        <el-tag :type="getAfterSaleTypeTagType(afterSale.type)" size="small">
          {{ getAfterSaleTypeLabel(afterSale.type) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="商品名称">{{ afterSale.product_name }}</el-descriptions-item>
      <el-descriptions-item label="退款金额">
        <span class="amount">¥{{ afterSale.refund_amount?.toFixed(2) }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="快递公司">{{ afterSale.return_express_company || '-' }}</el-descriptions-item>
      <el-descriptions-item label="快递单号">{{ afterSale.return_express_no || '-' }}</el-descriptions-item>
    </el-descriptions>

    <!-- 确认表单 -->
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px" class="confirm-form">
      <el-form-item label="收货确认" prop="received">
        <el-radio-group v-model="form.received">
          <el-radio :value="true">确认收到退货</el-radio>
          <el-radio :value="false">未收到退货</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="备注" prop="remark">
        <el-input
          v-model="form.remark"
          type="textarea"
          :rows="3"
          :placeholder="form.received ? '可选，填写收货备注' : '请说明未收到退货的原因'"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>

      <!-- 提示信息 -->
      <el-alert
        v-if="form.received && afterSale.type === 'return'"
        type="info"
        :closable="false"
        show-icon
        class="tip-alert"
      >
        <template #title>
          确认收货后，系统将自动执行退款操作，退款金额：¥{{ afterSale.refund_amount?.toFixed(2) }}
        </template>
      </el-alert>

      <el-alert
        v-if="form.received && afterSale.type === 'exchange'"
        type="info"
        :closable="false"
        show-icon
        class="tip-alert"
      >
        <template #title>
          确认收货后，请及时发出换货商品
        </template>
      </el-alert>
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
  confirmReturnReceived,
  getAfterSaleTypeLabel,
  getAfterSaleTypeTagType,
  type AfterSale,
  type ConfirmReturnReceivedRequest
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

const form = reactive<ConfirmReturnReceivedRequest>({
  received: true,
  remark: ''
})

// Validation rules
const rules = computed<FormRules>(() => ({
  received: [
    { required: true, message: '请选择收货确认', trigger: 'change' }
  ],
  remark: !form.received ? [
    { required: true, message: '请说明未收到退货的原因', trigger: 'blur' }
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
    await confirmReturnReceived(props.afterSale.id, {
      received: form.received,
      remark: form.remark || undefined
    })
    emit('success')
  } catch (error) {
    console.error('Failed to confirm return:', error)
    ElMessage.error('确认收货失败')
  } finally {
    submitting.value = false
  }
}

function handleCancel() {
  emit('cancel')
}
</script>

<style scoped>
.confirm-return-form {
  padding: 10px 0;
}

.summary {
  margin-bottom: 20px;
}

.amount {
  color: #f56c6c;
  font-weight: 500;
}

.confirm-form {
  margin-top: 20px;
}

.tip-alert {
  margin-top: 15px;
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
