<template>
  <el-dialog
    v-model="visible"
    title="租户审核"
    width="500px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="tenant-info" v-if="tenant">
      <el-descriptions :column="1" border size="small">
        <el-descriptions-item label="租户名称">{{ tenant.name }}</el-descriptions-item>
        <el-descriptions-item label="联系人">{{ tenant.contact_name }}</el-descriptions-item>
        <el-descriptions-item label="联系电话">{{ tenant.contact_phone }}</el-descriptions-item>
        <el-descriptions-item label="邮箱">{{ tenant.email }}</el-descriptions-item>
        <el-descriptions-item label="申请时间">{{ formatDate(tenant.created_at) }}</el-descriptions-item>
      </el-descriptions>
    </div>

    <el-divider />

    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
    >
      <el-form-item label="审核结果" prop="approved">
        <el-radio-group v-model="form.approved">
          <el-radio :label="true">
            <el-tag type="success" size="small">通过</el-tag>
            审核通过，租户将被启用
          </el-radio>
          <el-radio :label="false">
            <el-tag type="danger" size="small">拒绝</el-tag>
            审核拒绝，租户将被禁用
          </el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item 
        label="审核备注" 
        prop="remark"
        :rules="remarkRules"
      >
        <el-input
          v-model="form.remark"
          type="textarea"
          :rows="4"
          :placeholder="form.approved ? '请输入审核备注（可选）' : '请输入拒绝原因（必填）'"
          maxlength="500"
          show-word-limit
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button 
        :type="form.approved ? 'success' : 'danger'" 
        :loading="loading" 
        @click="handleSubmit"
      >
        {{ form.approved ? '确认通过' : '确认拒绝' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import { tenantApi, type Tenant } from '@/api/tenant'
import { formatDateTime } from '@/utils/date'

const props = defineProps<{
  modelValue: boolean
  tenant: Tenant | null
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

const form = ref({
  approved: true,
  remark: ''
})

const rules: FormRules = {
  approved: [{ required: true, message: '请选择审核结果', trigger: 'change' }]
}

// Dynamic rules for remark - required when rejecting
const remarkRules = computed(() => {
  if (!form.value.approved) {
    return [{ required: true, message: '拒绝时必须填写原因', trigger: 'blur' }]
  }
  return []
})

// Format date
function formatDate(dateStr?: string) {
  return formatDateTime(dateStr)
}

// Reset form when dialog opens
watch(() => props.modelValue, (val) => {
  if (val) {
    form.value = {
      approved: true,
      remark: ''
    }
    formRef.value?.clearValidate()
  }
})

function handleClose() {
  visible.value = false
  formRef.value?.resetFields()
}

async function handleSubmit() {
  if (!formRef.value || !props.tenant) return
  
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await tenantApi.audit(props.tenant.id, {
      approved: form.value.approved,
      remark: form.value.remark || undefined
    })
    
    ElMessage.success(form.value.approved ? '审核通过' : '已拒绝')
    emit('success')
    handleClose()
  } catch (error: any) {
    const msg = error.response?.data?.message || '操作失败'
    ElMessage.error(msg)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.tenant-info {
  margin-bottom: 16px;
}

.el-radio-group {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.el-radio {
  height: auto;
  line-height: 1.5;
}
</style>
