<template>
  <div class="exchange-shipment-form">
    <!-- 换货信息摘要 -->
    <el-descriptions :column="2" border size="small" class="summary">
      <el-descriptions-item label="售后单号">{{ afterSale.after_sale_no }}</el-descriptions-item>
      <el-descriptions-item label="售后类型">
        <el-tag type="primary" size="small">换货</el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="商品名称">{{ afterSale.product_name }}</el-descriptions-item>
      <el-descriptions-item label="规格">{{ afterSale.sku_spec || '-' }}</el-descriptions-item>
      <el-descriptions-item label="数量">{{ afterSale.quantity }}</el-descriptions-item>
      <el-descriptions-item label="退货状态">
        <el-tag type="success" size="small">已收到退货</el-tag>
      </el-descriptions-item>
    </el-descriptions>

    <!-- 发货表单 -->
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px" class="shipment-form">
      <el-divider content-position="left">换货发货信息</el-divider>

      <el-form-item label="快递公司" prop="express_company">
        <el-select
          v-model="form.express_company"
          placeholder="请选择快递公司"
          filterable
          style="width: 100%"
        >
          <el-option
            v-for="company in expressCompanies"
            :key="company.value"
            :label="company.label"
            :value="company.value"
          />
        </el-select>
      </el-form-item>

      <el-form-item label="快递单号" prop="express_no">
        <el-input
          v-model="form.express_no"
          placeholder="请输入快递单号"
          maxlength="50"
        />
      </el-form-item>

      <!-- 提示信息 -->
      <el-alert
        type="info"
        :closable="false"
        show-icon
        class="tip-alert"
      >
        <template #title>
          请确保换货商品已发出后再填写发货信息
        </template>
      </el-alert>
    </el-form>

    <!-- 操作按钮 -->
    <div class="form-actions">
      <el-button @click="handleCancel">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        确认发货
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import {
  shipExchange,
  type AfterSale,
  type ShipExchangeRequest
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

const form = reactive<ShipExchangeRequest>({
  express_company: '',
  express_no: ''
})

// Common express companies
const expressCompanies = [
  { value: '顺丰速运', label: '顺丰速运' },
  { value: '中通快递', label: '中通快递' },
  { value: '圆通速递', label: '圆通速递' },
  { value: '韵达快递', label: '韵达快递' },
  { value: '申通快递', label: '申通快递' },
  { value: '百世快递', label: '百世快递' },
  { value: '极兔速递', label: '极兔速递' },
  { value: '邮政快递包裹', label: '邮政快递包裹' },
  { value: 'EMS', label: 'EMS' },
  { value: '京东快递', label: '京东快递' },
  { value: '德邦快递', label: '德邦快递' }
]

// Validation rules
const rules: FormRules = {
  express_company: [
    { required: true, message: '请选择快递公司', trigger: 'change' }
  ],
  express_no: [
    { required: true, message: '请输入快递单号', trigger: 'blur' },
    { min: 5, max: 50, message: '快递单号长度应在5-50个字符之间', trigger: 'blur' }
  ]
}

async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  submitting.value = true
  try {
    await shipExchange(props.afterSale.id, {
      express_company: form.express_company,
      express_no: form.express_no
    })
    emit('success')
  } catch (error) {
    console.error('Failed to ship exchange:', error)
    ElMessage.error('发货提交失败')
  } finally {
    submitting.value = false
  }
}

function handleCancel() {
  emit('cancel')
}
</script>

<style scoped>
.exchange-shipment-form {
  padding: 10px 0;
}

.summary {
  margin-bottom: 20px;
}

.shipment-form {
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
