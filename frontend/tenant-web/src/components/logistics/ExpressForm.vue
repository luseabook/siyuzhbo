<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? '编辑快递公司' : '添加快递公司'"
    width="500px"
    :close-on-click-modal="false"
    @update:model-value="$emit('update:modelValue', $event)"
    @open="handleOpen"
    @closed="handleClosed"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      v-loading="loading"
    >
      <el-form-item label="公司名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入快递公司名称" maxlength="50" />
      </el-form-item>

      <el-form-item label="公司编码" prop="code">
        <el-input v-model="form.code" placeholder="请输入快递公司编码（用于物流查询）" maxlength="50" />
        <div class="form-tip">编码用于对接物流查询API，如：SF、YTO、ZTO等</div>
      </el-form-item>

      <el-form-item label="公司Logo" prop="logo">
        <el-input v-model="form.logo" placeholder="请输入Logo图片URL（可选）" />
      </el-form-item>

      <el-form-item label="排序" prop="sort">
        <el-input-number v-model="form.sort" :min="0" :max="9999" />
        <div class="form-tip">数值越小排序越靠前</div>
      </el-form-item>

      <el-form-item label="启用状态" prop="is_enabled">
        <el-switch v-model="form.is_enabled" />
      </el-form-item>

      <el-form-item label="设为默认" prop="is_default">
        <el-switch v-model="form.is_default" />
        <div class="form-tip">设为默认后，发货时将自动选择此快递公司</div>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import {
  type ExpressCompany,
  type CreateExpressCompanyRequest,
  type UpdateExpressCompanyRequest,
  getExpressCompany,
  createExpressCompany,
  updateExpressCompany
} from '@/api/express'

const props = defineProps<{
  modelValue: boolean
  expressId?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'success': []
}>()

const isEdit = computed(() => !!props.expressId)

const formRef = ref<FormInstance>()
const loading = ref(false)
const submitting = ref(false)

const form = reactive({
  name: '',
  code: '',
  logo: '',
  sort: 0,
  is_enabled: true,
  is_default: false
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入快递公司名称', trigger: 'blur' },
    { max: 50, message: '名称不能超过50个字符', trigger: 'blur' }
  ],
  code: [
    { required: true, message: '请输入快递公司编码', trigger: 'blur' },
    { max: 50, message: '编码不能超过50个字符', trigger: 'blur' },
    { pattern: /^[A-Za-z0-9_-]+$/, message: '编码只能包含字母、数字、下划线和横线', trigger: 'blur' }
  ]
}

// Reset form to initial state
function resetForm() {
  form.name = ''
  form.code = ''
  form.logo = ''
  form.sort = 0
  form.is_enabled = true
  form.is_default = false
  formRef.value?.clearValidate()
}

// Load express company data for editing
async function loadExpressCompany() {
  if (!props.expressId) return

  loading.value = true
  try {
    const data = await getExpressCompany(props.expressId)
    form.name = data.name
    form.code = data.code
    form.logo = data.logo || ''
    form.sort = data.sort
    form.is_enabled = data.is_enabled
    form.is_default = data.is_default
  } catch (error: any) {
    console.error('Failed to load express company:', error)
    ElMessage.error('加载快递公司信息失败')
  } finally {
    loading.value = false
  }
}

// Handle dialog open
function handleOpen() {
  if (isEdit.value) {
    loadExpressCompany()
  } else {
    resetForm()
  }
}

// Handle dialog closed
function handleClosed() {
  resetForm()
}

// Handle form submit
async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    if (isEdit.value && props.expressId) {
      const updateData: UpdateExpressCompanyRequest = {
        name: form.name,
        code: form.code,
        logo: form.logo || undefined,
        sort: form.sort,
        is_enabled: form.is_enabled,
        is_default: form.is_default
      }
      await updateExpressCompany(props.expressId, updateData)
      ElMessage.success('更新成功')
    } else {
      const createData: CreateExpressCompanyRequest = {
        name: form.name,
        code: form.code,
        logo: form.logo || undefined,
        sort: form.sort,
        is_enabled: form.is_enabled,
        is_default: form.is_default
      }
      await createExpressCompany(createData)
      ElMessage.success('创建成功')
    }
    emit('update:modelValue', false)
    emit('success')
  } catch (error: any) {
    console.error('Failed to save express company:', error)
    // Error message is handled by request interceptor
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.form-tip {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
  margin-top: 4px;
}
</style>
