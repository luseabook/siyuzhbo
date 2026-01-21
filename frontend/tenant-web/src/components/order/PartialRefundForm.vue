<template>
  <el-dialog
    :model-value="modelValue"
    @update:model-value="$emit('update:modelValue', $event)"
    title="部分退款"
    width="500px"
    destroy-on-close
  >
    <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
      <el-form-item label="订单号">
        <span>{{ orderInfo?.order_no }}</span>
      </el-form-item>
      
      <el-form-item label="订单金额">
        <span class="amount">¥{{ orderInfo?.paid_amount?.toFixed(2) }}</span>
      </el-form-item>
      
      <el-form-item label="退款金额" prop="amount">
        <el-input-number
          v-model="form.amount"
          :min="0.01"
          :max="maxRefundAmount"
          :precision="2"
          :step="1"
          controls-position="right"
          style="width: 200px"
        />
        <span class="amount-tip">最多可退 ¥{{ maxRefundAmount.toFixed(2) }}</span>
      </el-form-item>
      
      <el-form-item label="退款原因" prop="reason">
        <el-select v-model="form.reason" placeholder="请选择退款原因" style="width: 100%">
          <el-option label="协商退款" value="协商退款" />
          <el-option label="商品问题" value="商品问题" />
          <el-option label="发货问题" value="发货问题" />
          <el-option label="价格调整" value="价格调整" />
          <el-option label="其他原因" value="其他原因" />
        </el-select>
      </el-form-item>
      
      <el-form-item label="退款说明" prop="description">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          placeholder="请输入退款说明（选填）"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>
    </el-form>
    
    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" @click="handleSubmit" :loading="submitting">
        确认退款
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { createPartialRefund, type Order } from '@/api/order'

const props = defineProps<{
  modelValue: boolean
  orderInfo: Order | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = reactive({
  amount: 0,
  reason: '',
  description: ''
})

const rules: FormRules = {
  amount: [
    { required: true, message: '请输入退款金额', trigger: 'blur' },
    { type: 'number', min: 0.01, message: '退款金额必须大于0', trigger: 'blur' }
  ],
  reason: [
    { required: true, message: '请选择退款原因', trigger: 'change' }
  ]
}

// 计算最大可退款金额
const maxRefundAmount = computed(() => {
  if (!props.orderInfo) return 0
  // 已付金额减去已退款金额
  const paid = props.orderInfo.paid_amount || 0
  const refunded = props.orderInfo.refunded_amount || 0
  return Math.max(0, paid - refunded)
})

// 监听弹窗打开，重置表单
watch(() => props.modelValue, (val) => {
  if (val) {
    form.amount = maxRefundAmount.value
    form.reason = ''
    form.description = ''
  }
})

async function handleSubmit() {
  if (!formRef.value) return
  
  await formRef.value.validate()
  
  if (form.amount > maxRefundAmount.value) {
    ElMessage.error('退款金额不能超过可退金额')
    return
  }
  
  // 二次确认
  await ElMessageBox.confirm(
    `确认退款 ¥${form.amount.toFixed(2)} 给用户吗？退款后将原路返回。`,
    '确认退款',
    {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'warning'
    }
  )
  
  submitting.value = true
  try {
    await createPartialRefund(props.orderInfo!.id, {
      amount: form.amount,
      reason: form.reason,
      description: form.description
    })
    ElMessage.success('退款成功')
    emit('update:modelValue', false)
    emit('success')
  } catch (error: any) {
    ElMessage.error(error.message || '退款失败')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.amount {
  color: #f56c6c;
  font-weight: bold;
  font-size: 16px;
}

.amount-tip {
  margin-left: 10px;
  color: #909399;
  font-size: 12px;
}
</style>
