<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? '编辑推广员等级' : '新增推广员等级'"
    width="600px"
    @update:model-value="$emit('update:modelValue', $event)"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="120px"
      v-loading="loading"
    >
      <el-form-item label="等级名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入等级名称" maxlength="50" />
      </el-form-item>

      <el-form-item label="等级图标" prop="icon">
        <el-input v-model="form.icon" placeholder="请输入图标URL（可选）" />
      </el-form-item>

      <el-form-item label="排序" prop="sort_order">
        <el-input-number v-model="form.sort_order" :min="0" :max="999" />
        <span class="form-tip">数值越小越靠前</span>
      </el-form-item>

      <el-divider content-position="left">佣金比例配置</el-divider>

      <el-form-item label="一级佣金比例" prop="commission_rate_1">
        <el-input-number
          v-model="form.commission_rate_1"
          :min="0"
          :max="100"
          :precision="2"
          :step="0.5"
        />
        <span class="form-tip">%（直接推广订单佣金比例）</span>
      </el-form-item>

      <el-form-item label="二级佣金比例" prop="commission_rate_2">
        <el-input-number
          v-model="form.commission_rate_2"
          :min="0"
          :max="100"
          :precision="2"
          :step="0.5"
        />
        <span class="form-tip">%（间接推广订单佣金比例）</span>
      </el-form-item>

      <el-divider content-position="left">升级条件配置</el-divider>

      <el-form-item label="升级方式" prop="upgrade_type">
        <el-select v-model="form.upgrade_type" placeholder="请选择升级方式" style="width: 200px">
          <el-option label="手动升级" value="manual" />
          <el-option label="按销售额" value="sales" />
          <el-option label="按订单数" value="orders" />
          <el-option label="按下级人数" value="sub_count" />
        </el-select>
      </el-form-item>

      <el-form-item
        v-if="form.upgrade_type === 'sales'"
        label="升级销售额"
        prop="upgrade_sales"
      >
        <el-input-number
          v-model="form.upgrade_sales"
          :min="0"
          :precision="2"
          :step="100"
        />
        <span class="form-tip">元（累计销售额达到此金额自动升级）</span>
      </el-form-item>

      <el-form-item
        v-if="form.upgrade_type === 'orders'"
        label="升级订单数"
        prop="upgrade_orders"
      >
        <el-input-number
          v-model="form.upgrade_orders"
          :min="0"
          :step="1"
        />
        <span class="form-tip">单（累计订单数达到此数量自动升级）</span>
      </el-form-item>

      <el-form-item
        v-if="form.upgrade_type === 'sub_count'"
        label="升级下级人数"
        prop="upgrade_sub_count"
      >
        <el-input-number
          v-model="form.upgrade_sub_count"
          :min="0"
          :step="1"
        />
        <span class="form-tip">人（下级推广员人数达到此数量自动升级）</span>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import {
  createPromoterLevel,
  updatePromoterLevelConfig,
  getPromoterLevelById,
  type CreatePromoterLevelRequest
} from '@/api/distribution'

const props = defineProps<{
  modelValue: boolean
  levelId?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

const isEdit = computed(() => !!props.levelId)

const formRef = ref<FormInstance>()
const loading = ref(false)
const submitting = ref(false)

const defaultForm: CreatePromoterLevelRequest = {
  name: '',
  icon: '',
  sort_order: 0,
  commission_rate_1: 0,
  commission_rate_2: 0,
  upgrade_type: 'manual',
  upgrade_sales: 0,
  upgrade_orders: 0,
  upgrade_sub_count: 0
}

const form = ref<CreatePromoterLevelRequest>({ ...defaultForm })

const rules: FormRules = {
  name: [
    { required: true, message: '请输入等级名称', trigger: 'blur' },
    { max: 50, message: '等级名称不能超过50个字符', trigger: 'blur' }
  ],
  commission_rate_1: [
    { required: true, message: '请输入一级佣金比例', trigger: 'blur' }
  ],
  commission_rate_2: [
    { required: true, message: '请输入二级佣金比例', trigger: 'blur' }
  ],
  upgrade_type: [
    { required: true, message: '请选择升级方式', trigger: 'change' }
  ]
}

// Load level data when editing
watch(() => props.modelValue, async (visible) => {
  if (visible && props.levelId) {
    await loadLevelData()
  } else if (!visible) {
    resetForm()
  }
})

async function loadLevelData() {
  if (!props.levelId) return
  
  loading.value = true
  try {
    const level = await getPromoterLevelById(props.levelId)
    form.value = {
      name: level.name,
      icon: level.icon || '',
      sort_order: level.sort_order,
      commission_rate_1: level.commission_rate_1,
      commission_rate_2: level.commission_rate_2,
      upgrade_type: level.upgrade_type,
      upgrade_sales: level.upgrade_sales,
      upgrade_orders: level.upgrade_orders,
      upgrade_sub_count: level.upgrade_sub_count
    }
  } catch (error: any) {
    ElMessage.error(error.message || '加载等级信息失败')
    handleClose()
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.value = { ...defaultForm }
  formRef.value?.resetFields()
}

function handleClose() {
  emit('update:modelValue', false)
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    if (isEdit.value && props.levelId) {
      await updatePromoterLevelConfig(props.levelId, form.value)
      ElMessage.success('保存成功')
    } else {
      await createPromoterLevel(form.value)
      ElMessage.success('创建成功')
    }
    emit('success')
    handleClose()
  } catch (error: any) {
    ElMessage.error(error.message || (isEdit.value ? '保存失败' : '创建失败'))
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.form-tip {
  margin-left: 10px;
  color: #909399;
  font-size: 12px;
}
</style>
