<template>
  <el-dialog
    v-model="visible"
    :title="dialogTitle"
    width="500px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="100px"
      v-loading="loading"
    >
      <!-- 订单信息展示 -->
      <div class="order-info" v-if="orderInfo">
        <el-descriptions :column="1" border size="small">
          <el-descriptions-item label="订单号">{{ orderInfo.order_no }}</el-descriptions-item>
          <el-descriptions-item label="收货人">
            {{ orderInfo.receiver_name }} {{ orderInfo.receiver_phone }}
          </el-descriptions-item>
          <el-descriptions-item label="收货地址">{{ orderInfo.receiver_address }}</el-descriptions-item>
        </el-descriptions>
      </div>

      <!-- 已有包裹信息 -->
      <div v-if="existingShipments.length > 0" class="existing-shipments">
        <el-divider content-position="left">已发货包裹</el-divider>
        <div v-for="(shipment, index) in existingShipments" :key="shipment.id" class="shipment-tag">
          <el-tag type="success">
            包裹{{ index + 1 }}: {{ shipment.express_company }} - {{ shipment.express_no }}
          </el-tag>
        </div>
      </div>

      <el-divider v-if="orderInfo" :content-position="existingShipments.length > 0 ? 'left' : undefined">
        {{ existingShipments.length > 0 ? '添加新包裹' : '' }}
      </el-divider>

      <!-- 无需物流选项 (仅首次发货显示) -->
      <el-form-item label="物流方式" v-if="!isAddMode">
        <el-checkbox v-model="formData.no_logistics" @change="handleNoLogisticsChange">
          无需物流（虚拟商品/自提）
        </el-checkbox>
      </el-form-item>

      <!-- 快递公司选择 -->
      <el-form-item 
        label="快递公司" 
        prop="express_company"
        :required="!formData.no_logistics"
      >
        <el-select 
          v-model="formData.express_company" 
          placeholder="请选择快递公司" 
          style="width: 100%"
          filterable
          :disabled="formData.no_logistics"
        >
          <el-option 
            v-for="company in expressCompanies" 
            :key="company.value" 
            :label="company.label" 
            :value="company.value" 
          />
        </el-select>
      </el-form-item>

      <!-- 运单号输入 -->
      <el-form-item 
        label="运单号" 
        prop="express_no"
        :required="!formData.no_logistics"
      >
        <el-input 
          v-model="formData.express_no" 
          placeholder="请输入运单号"
          :disabled="formData.no_logistics"
          clearable
          @keyup.enter="handleSubmit"
        />
      </el-form-item>

      <!-- 发货时间（可选，仅首次发货显示） -->
      <el-form-item label="发货时间" v-if="!isAddMode">
        <el-date-picker
          v-model="formData.ship_time"
          type="datetime"
          placeholder="默认为当前时间"
          style="width: 100%"
          value-format="YYYY-MM-DD HH:mm:ss"
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="handleSubmit" :loading="submitting">
        {{ isAddMode ? '添加包裹' : '确认发货' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { shipOrder, addOrderShipment, getOrderShipments, type Order, type OrderShipment, type ShipOrderRequest } from '@/api/order'

// Props
const props = defineProps<{
  modelValue: boolean
  orderId?: string
  orderInfo?: Pick<Order, 'order_no' | 'receiver_name' | 'receiver_phone' | 'receiver_address' | 'status'> | null
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

// Computed
const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// 是否为添加包裹模式（订单已发货）
const isAddMode = computed(() => props.orderInfo?.status === 'shipped')

const dialogTitle = computed(() => isAddMode.value ? '添加包裹' : '订单发货')

// Refs
const formRef = ref<FormInstance>()
const loading = ref(false)
const submitting = ref(false)
const existingShipments = ref<OrderShipment[]>([])

// Express companies list
const expressCompanies = [
  { label: '顺丰速运', value: '顺丰速运' },
  { label: '中通快递', value: '中通快递' },
  { label: '圆通速递', value: '圆通速递' },
  { label: '韵达快递', value: '韵达快递' },
  { label: '申通快递', value: '申通快递' },
  { label: '邮政快递包裹', value: '邮政快递包裹' },
  { label: 'EMS', value: 'EMS' },
  { label: '京东物流', value: '京东物流' },
  { label: '极兔速递', value: '极兔速递' },
  { label: '德邦快递', value: '德邦快递' },
  { label: '百世快递', value: '百世快递' },
  { label: '天天快递', value: '天天快递' },
  { label: '宅急送', value: '宅急送' },
  { label: '丰网速运', value: '丰网速运' }
]

// Form data
const defaultFormData = {
  express_company: '',
  express_no: '',
  ship_time: '',
  no_logistics: false
}

const formData = reactive({ ...defaultFormData })

// Validation rules with dynamic validation
const rules = computed<FormRules>(() => ({
  express_company: [
    { 
      required: !formData.no_logistics, 
      message: '请选择快递公司', 
      trigger: 'change' 
    }
  ],
  express_no: [
    { 
      required: !formData.no_logistics, 
      message: '请输入运单号', 
      trigger: 'blur' 
    },
    {
      pattern: /^[A-Za-z0-9]+$/,
      message: '运单号只能包含字母和数字',
      trigger: 'blur'
    }
  ]
}))

// Load existing shipments
async function loadExistingShipments() {
  if (!props.orderId) return
  try {
    existingShipments.value = await getOrderShipments(props.orderId)
  } catch (error) {
    console.error('Failed to load shipments:', error)
    existingShipments.value = []
  }
}

// Handle no logistics checkbox change
function handleNoLogisticsChange(checked: boolean) {
  if (checked) {
    formData.express_company = ''
    formData.express_no = ''
  }
  // Clear validation errors when switching
  formRef.value?.clearValidate()
}

// Form submission
async function handleSubmit() {
  if (!formRef.value) return
  if (!props.orderId) {
    ElMessage.error('订单ID不存在')
    return
  }
  
  // Validate form
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  // Additional validation for non-virtual orders
  if (!formData.no_logistics && (!formData.express_company || !formData.express_no)) {
    ElMessage.warning('请填写快递公司和运单号')
    return
  }

  submitting.value = true
  try {
    if (isAddMode.value) {
      // 添加包裹模式
      await addOrderShipment(props.orderId, {
        express_company: formData.express_company,
        express_no: formData.express_no
      })
      ElMessage.success('包裹添加成功')
    } else {
      // 首次发货模式
      const shipData: ShipOrderRequest = {
        express_company: formData.express_company,
        express_no: formData.express_no,
        no_logistics: formData.no_logistics
      }
      
      // Add ship_time if specified
      if (formData.ship_time) {
        shipData.ship_time = formData.ship_time
      }

      await shipOrder(props.orderId, shipData)
      ElMessage.success('发货成功')
    }
    emit('success')
    handleClose()
  } catch (error: any) {
    const errorMsg = error?.response?.data?.error || error?.response?.data?.message || error?.message || '操作失败'
    ElMessage.error(errorMsg)
    console.error('Failed to ship order:', error)
  } finally {
    submitting.value = false
  }
}

// Close handler
function handleClose() {
  visible.value = false
  resetForm()
}

// Reset form
function resetForm() {
  Object.assign(formData, defaultFormData)
  formRef.value?.resetFields()
  existingShipments.value = []
}

// Watch for dialog open to reset form and load shipments
watch(() => props.modelValue, (val) => {
  if (val) {
    resetForm()
    loadExistingShipments()
  }
})
</script>

<style scoped>
.order-info {
  margin-bottom: 16px;
}

.order-info :deep(.el-descriptions__label) {
  width: 80px;
}

.existing-shipments {
  margin-bottom: 10px;
}

.shipment-tag {
  margin-bottom: 8px;
}
</style>
