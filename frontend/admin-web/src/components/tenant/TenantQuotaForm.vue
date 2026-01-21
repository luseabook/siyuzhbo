<template>
  <el-dialog
    v-model="visible"
    title="配额管理"
    width="700px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="quota-form-container" v-loading="loading">
      <!-- Current Usage Summary -->
      <el-card class="usage-summary" shadow="never" v-if="quotaUsage">
        <template #header>
          <span class="card-title">当前使用情况</span>
        </template>
        <el-row :gutter="16">
          <el-col :span="8">
            <div class="usage-item">
              <span class="usage-label">流量</span>
              <el-progress 
                :percentage="quotaUsage.traffic_percent" 
                :color="getProgressColor(quotaUsage.traffic_percent)"
                :stroke-width="8"
              />
              <span class="usage-value">{{ quotaUsage.traffic_used.toFixed(2) }} / {{ quotaUsage.traffic_quota.toFixed(2) }} GB</span>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="usage-item">
              <span class="usage-label">直播间</span>
              <el-progress 
                :percentage="quotaUsage.rooms_percent" 
                :color="getProgressColor(quotaUsage.rooms_percent)"
                :stroke-width="8"
              />
              <span class="usage-value">{{ quotaUsage.rooms_used }} / {{ quotaUsage.rooms_quota }}</span>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="usage-item">
              <span class="usage-label">商品</span>
              <el-progress 
                :percentage="quotaUsage.products_percent" 
                :color="getProgressColor(quotaUsage.products_percent)"
                :stroke-width="8"
              />
              <span class="usage-value">{{ quotaUsage.products_used }} / {{ quotaUsage.products_quota }}</span>
            </div>
          </el-col>
        </el-row>
      </el-card>

      <el-divider />

      <!-- Quota Settings Form -->
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="140px"
        label-position="right"
      >
        <el-row :gutter="24">
          <!-- Traffic Quota -->
          <el-col :span="12">
            <el-form-item label="流量配额 (GB)" prop="traffic_quota">
              <el-input-number
                v-model="form.traffic_quota"
                :min="0"
                :max="100000"
                :precision="2"
                :step="10"
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <!-- Max Rooms -->
          <el-col :span="12">
            <el-form-item label="最大直播间数" prop="max_rooms">
              <el-input-number
                v-model="form.max_rooms"
                :min="0"
                :max="10000"
                :step="10"
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="24">
          <!-- Max Products -->
          <el-col :span="12">
            <el-form-item label="最大商品数" prop="max_products">
              <el-input-number
                v-model="form.max_products"
                :min="0"
                :max="100000"
                :step="100"
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <!-- Max Members -->
          <el-col :span="12">
            <el-form-item label="最大会员数" prop="max_members">
              <el-input-number
                v-model="form.max_members"
                :min="0"
                :max="10000000"
                :step="1000"
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="24">
          <!-- Max Concurrent Live -->
          <el-col :span="12">
            <el-form-item label="最大同时直播数" prop="max_concurrent_live">
              <el-input-number
                v-model="form.max_concurrent_live"
                :min="0"
                :max="100"
                :step="1"
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <!-- Max Storage -->
          <el-col :span="12">
            <el-form-item label="存储空间 (GB)" prop="max_storage">
              <el-input-number
                v-model="form.max_storage"
                :min="0"
                :max="100000"
                :precision="2"
                :step="10"
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="24">
          <!-- Max Bandwidth -->
          <el-col :span="12">
            <el-form-item label="带宽限制 (Mbps)" prop="max_bandwidth">
              <el-input-number
                v-model="form.max_bandwidth"
                :min="0"
                :max="10000"
                :step="10"
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-divider>配额预警设置</el-divider>

        <el-alert 
          type="info" 
          :closable="false" 
          show-icon
          style="margin-bottom: 20px"
        >
          <template #title>
            当配额使用率达到预警阈值时，系统将发送通知提醒
          </template>
        </el-alert>

        <el-row :gutter="24">
          <!-- Warning Threshold -->
          <el-col :span="12">
            <el-form-item label="预警阈值 (%)" prop="warning_threshold">
              <el-slider
                v-model="form.warning_threshold"
                :min="50"
                :max="95"
                :step="5"
                show-stops
                :marks="warningMarks"
              />
            </el-form-item>
          </el-col>
          <!-- Critical Threshold -->
          <el-col :span="12">
            <el-form-item label="严重阈值 (%)" prop="critical_threshold">
              <el-slider
                v-model="form.critical_threshold"
                :min="70"
                :max="100"
                :step="5"
                show-stops
                :marks="criticalMarks"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="24">
          <!-- Enable Notifications -->
          <el-col :span="12">
            <el-form-item label="启用预警通知">
              <el-switch
                v-model="form.enable_warning_notification"
                active-text="开启"
                inactive-text="关闭"
              />
            </el-form-item>
          </el-col>
          <!-- Notification Email -->
          <el-col :span="12">
            <el-form-item label="通知邮箱" prop="notification_email">
              <el-input
                v-model="form.notification_email"
                placeholder="接收预警通知的邮箱"
                :disabled="!form.enable_warning_notification"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="24">
          <!-- Notify Tenant Contact -->
          <el-col :span="12">
            <el-form-item label="通知租户负责人">
              <el-switch
                v-model="form.notify_tenant_contact"
                active-text="开启"
                inactive-text="关闭"
                :disabled="!form.enable_warning_notification"
              />
              <div class="form-item-tip" v-if="tenantContactPhone">
                手机号: {{ tenantContactPhone }}
              </div>
            </el-form-item>
          </el-col>
          <!-- Notify Admin -->
          <el-col :span="12">
            <el-form-item label="通知运营管理员">
              <el-switch
                v-model="form.notify_admin"
                active-text="开启"
                inactive-text="关闭"
                :disabled="!form.enable_warning_notification"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="24" v-if="form.enable_warning_notification && form.notify_admin">
          <!-- Admin Phone -->
          <el-col :span="12">
            <el-form-item label="管理员手机号" prop="admin_phone">
              <el-input
                v-model="form.admin_phone"
                placeholder="接收预警短信的管理员手机号"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
    </div>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        保存配置
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch, reactive } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import { tenantApi, type QuotaUsage } from '@/api/tenant'

interface QuotaFormData {
  traffic_quota: number
  max_rooms: number
  max_products: number
  max_members: number
  max_concurrent_live: number
  max_storage: number
  max_bandwidth: number
  warning_threshold: number
  critical_threshold: number
  enable_warning_notification: boolean
  notification_email: string
  notify_tenant_contact: boolean
  notify_admin: boolean
  admin_phone: string
}

const props = defineProps<{
  modelValue: boolean
  tenantId: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const formRef = ref<FormInstance>()
const loading = ref(false)
const submitting = ref(false)
const quotaUsage = ref<QuotaUsage | null>(null)
const tenantContactPhone = ref('')

const form = reactive<QuotaFormData>({
  traffic_quota: 100,
  max_rooms: 100,
  max_products: 1000,
  max_members: 100000,
  max_concurrent_live: 5,
  max_storage: 100,
  max_bandwidth: 100,
  warning_threshold: 80,
  critical_threshold: 95,
  enable_warning_notification: true,
  notification_email: '',
  notify_tenant_contact: true,
  notify_admin: false,
  admin_phone: ''
})

const rules: FormRules = {
  traffic_quota: [
    { required: true, message: '请输入流量配额', trigger: 'blur' },
    { type: 'number', min: 0, message: '流量配额不能为负数', trigger: 'blur' }
  ],
  max_rooms: [
    { required: true, message: '请输入最大直播间数', trigger: 'blur' },
    { type: 'number', min: 0, message: '数量不能为负数', trigger: 'blur' }
  ],
  max_products: [
    { required: true, message: '请输入最大商品数', trigger: 'blur' },
    { type: 'number', min: 0, message: '数量不能为负数', trigger: 'blur' }
  ],
  max_members: [
    { required: true, message: '请输入最大会员数', trigger: 'blur' },
    { type: 'number', min: 0, message: '数量不能为负数', trigger: 'blur' }
  ],
  max_concurrent_live: [
    { required: true, message: '请输入最大同时直播数', trigger: 'blur' },
    { type: 'number', min: 0, message: '数量不能为负数', trigger: 'blur' }
  ],
  max_storage: [
    { required: true, message: '请输入存储空间', trigger: 'blur' },
    { type: 'number', min: 0, message: '存储空间不能为负数', trigger: 'blur' }
  ],
  max_bandwidth: [
    { required: true, message: '请输入带宽限制', trigger: 'blur' },
    { type: 'number', min: 0, message: '带宽不能为负数', trigger: 'blur' }
  ],
  notification_email: [
    { type: 'email', message: '请输入有效的邮箱地址', trigger: 'blur' }
  ],
  admin_phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入有效的手机号码', trigger: 'blur' }
  ]
}

// Slider marks
const warningMarks = {
  50: '50%',
  70: '70%',
  80: '80%',
  90: '90%'
}

const criticalMarks = {
  70: '70%',
  85: '85%',
  95: '95%',
  100: '100%'
}

// Get progress color based on percentage
function getProgressColor(percent: number) {
  if (percent >= 90) return '#F56C6C'
  if (percent >= 70) return '#E6A23C'
  return '#67C23A'
}

// Load current quota and usage
async function loadQuotaData() {
  if (!props.tenantId) return
  
  loading.value = true
  try {
    // Load tenant info to get contact phone
    const tenant = await tenantApi.getById(props.tenantId)
    tenantContactPhone.value = tenant.contact_phone || ''

    // Load quota settings
    const quota = await tenantApi.getQuota(props.tenantId)
    form.traffic_quota = quota.traffic_quota || 100
    form.max_rooms = quota.max_rooms || 100
    form.max_products = quota.max_products || 1000
    form.max_members = quota.max_members || 100000
    form.max_concurrent_live = quota.max_concurrent_live || 5
    form.max_storage = quota.max_storage || 100
    form.max_bandwidth = quota.max_bandwidth || 100

    // Load quota usage
    quotaUsage.value = await tenantApi.getQuotaUsage(props.tenantId)
  } catch (error) {
    console.error('Failed to load quota data:', error)
    ElMessage.error('加载配额数据失败')
  } finally {
    loading.value = false
  }
}

// Watch for dialog open
watch(() => props.modelValue, (val) => {
  if (val && props.tenantId) {
    loadQuotaData()
  }
})

function handleClose() {
  visible.value = false
  formRef.value?.resetFields()
}

async function handleSubmit() {
  if (!formRef.value) return
  
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  // Validate threshold logic
  if (form.warning_threshold >= form.critical_threshold) {
    ElMessage.warning('预警阈值必须小于严重阈值')
    return
  }

  submitting.value = true
  try {
    await tenantApi.updateQuota(props.tenantId, {
      traffic_quota: form.traffic_quota,
      max_rooms: form.max_rooms,
      max_products: form.max_products,
      max_members: form.max_members,
      max_concurrent_live: form.max_concurrent_live,
      max_storage: form.max_storage,
      max_bandwidth: form.max_bandwidth
    })
    
    ElMessage.success('配额设置已保存')
    emit('success')
    handleClose()
  } catch (error: any) {
    const msg = error.response?.data?.message || '保存失败'
    ElMessage.error(msg)
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.quota-form-container {
  max-height: 70vh;
  overflow-y: auto;
}

.usage-summary {
  margin-bottom: 16px;
}

.card-title {
  font-weight: 600;
  font-size: 14px;
}

.usage-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.usage-label {
  font-size: 13px;
  color: #606266;
}

.usage-value {
  font-size: 12px;
  color: #909399;
  text-align: right;
}

.form-item-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

:deep(.el-slider__marks-text) {
  font-size: 11px;
}

:deep(.el-divider__text) {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}
</style>
