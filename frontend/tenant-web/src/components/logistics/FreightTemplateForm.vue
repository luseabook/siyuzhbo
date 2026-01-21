<template>
  <el-drawer
    :model-value="modelValue"
    :title="isEdit ? '编辑运费模板' : '添加运费模板'"
    size="800px"
    :close-on-click-modal="false"
    @update:model-value="$emit('update:modelValue', $event)"
    @open="handleOpen"
    @closed="handleClosed"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="120px"
      v-loading="loading"
    >
      <!-- 基本信息 -->
      <el-divider content-position="left">基本信息</el-divider>
      
      <el-form-item label="模板名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入模板名称" maxlength="50" />
      </el-form-item>

      <el-form-item label="计费方式" prop="charge_type">
        <el-radio-group v-model="form.charge_type" @change="handleChargeTypeChange">
          <el-radio value="piece">按件计费</el-radio>
          <el-radio value="weight">按重量计费</el-radio>
        </el-radio-group>
        <div class="form-tip">
          {{ form.charge_type === 'piece' ? '按商品件数计算运费' : '按商品重量(kg)计算运费' }}
        </div>
      </el-form-item>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="排序" prop="sort">
            <el-input-number v-model="form.sort" :min="0" :max="9999" />
            <div class="form-tip">数值越小排序越靠前</div>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="设为默认" prop="is_default">
            <el-switch v-model="form.is_default" />
            <div class="form-tip">新商品将自动使用默认模板</div>
          </el-form-item>
        </el-col>
      </el-row>

      <!-- 配送区域规则 -->
      <el-divider content-position="left">配送区域规则</el-divider>
      
      <el-form-item label="" label-width="0">
        <RegionRuleEditor
          v-model="form.regions"
          :charge-type="form.charge_type"
          title="配送区域运费规则"
        />
      </el-form-item>

      <!-- 包邮规则 -->
      <el-divider content-position="left">包邮规则</el-divider>
      
      <el-form-item label="" label-width="0">
        <FreeRuleEditor
          v-model="form.free_rules"
          title="包邮条件设置"
        />
      </el-form-item>

      <!-- 不配送区域 -->
      <el-divider content-position="left">不配送区域</el-divider>
      
      <el-form-item label="不配送区域" prop="no_delivery">
        <el-cascader
          v-model="form.no_delivery"
          :options="regionOptions"
          :props="cascaderProps"
          placeholder="选择不配送的区域"
          clearable
          filterable
          collapse-tags
          collapse-tags-tooltip
          style="width: 100%"
        />
        <div class="form-tip">选择的区域将无法下单购买</div>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
    </template>
  </el-drawer>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import RegionRuleEditor from './RegionRuleEditor.vue'
import FreeRuleEditor from './FreeRuleEditor.vue'
import {
  type FreightTemplate,
  type CreateFreightTemplateRequest,
  type UpdateFreightTemplateRequest,
  type CreateFreightRegionItem,
  type CreateFreightFreeRuleItem,
  getFreightTemplate,
  createFreightTemplate,
  updateFreightTemplate
} from '@/api/freight'

// China province data for cascader
const regionOptions = [
  { value: '北京市', label: '北京市' },
  { value: '天津市', label: '天津市' },
  { value: '河北省', label: '河北省' },
  { value: '山西省', label: '山西省' },
  { value: '内蒙古自治区', label: '内蒙古自治区' },
  { value: '辽宁省', label: '辽宁省' },
  { value: '吉林省', label: '吉林省' },
  { value: '黑龙江省', label: '黑龙江省' },
  { value: '上海市', label: '上海市' },
  { value: '江苏省', label: '江苏省' },
  { value: '浙江省', label: '浙江省' },
  { value: '安徽省', label: '安徽省' },
  { value: '福建省', label: '福建省' },
  { value: '江西省', label: '江西省' },
  { value: '山东省', label: '山东省' },
  { value: '河南省', label: '河南省' },
  { value: '湖北省', label: '湖北省' },
  { value: '湖南省', label: '湖南省' },
  { value: '广东省', label: '广东省' },
  { value: '广西壮族自治区', label: '广西壮族自治区' },
  { value: '海南省', label: '海南省' },
  { value: '重庆市', label: '重庆市' },
  { value: '四川省', label: '四川省' },
  { value: '贵州省', label: '贵州省' },
  { value: '云南省', label: '云南省' },
  { value: '西藏自治区', label: '西藏自治区' },
  { value: '陕西省', label: '陕西省' },
  { value: '甘肃省', label: '甘肃省' },
  { value: '青海省', label: '青海省' },
  { value: '宁夏回族自治区', label: '宁夏回族自治区' },
  { value: '新疆维吾尔自治区', label: '新疆维吾尔自治区' },
  { value: '台湾省', label: '台湾省' },
  { value: '香港特别行政区', label: '香港特别行政区' },
  { value: '澳门特别行政区', label: '澳门特别行政区' }
]

const cascaderProps = {
  multiple: true,
  emitPath: false
}

const props = defineProps<{
  modelValue: boolean
  templateId?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'success': []
}>()

const isEdit = computed(() => !!props.templateId)

const formRef = ref<FormInstance>()
const loading = ref(false)
const submitting = ref(false)

interface FormData {
  name: string
  charge_type: 'piece' | 'weight'
  sort: number
  is_default: boolean
  regions: CreateFreightRegionItem[]
  free_rules: CreateFreightFreeRuleItem[]
  no_delivery: string[]
}

const form = reactive<FormData>({
  name: '',
  charge_type: 'piece',
  sort: 0,
  is_default: false,
  regions: [],
  free_rules: [],
  no_delivery: []
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入模板名称', trigger: 'blur' },
    { max: 50, message: '名称不能超过50个字符', trigger: 'blur' }
  ],
  charge_type: [
    { required: true, message: '请选择计费方式', trigger: 'change' }
  ]
}

// Reset form to initial state
function resetForm() {
  form.name = ''
  form.charge_type = 'piece'
  form.sort = 0
  form.is_default = false
  form.regions = []
  form.free_rules = []
  form.no_delivery = []
  formRef.value?.clearValidate()
}

// Load freight template data for editing
async function loadFreightTemplate() {
  if (!props.templateId) return

  loading.value = true
  try {
    const data = await getFreightTemplate(props.templateId)
    form.name = data.name
    form.charge_type = data.charge_type
    form.sort = data.sort
    form.is_default = data.is_default
    form.no_delivery = data.no_delivery || []
    
    // Convert regions
    form.regions = (data.regions || []).map(r => ({
      regions: r.regions || [],
      first_unit: r.first_unit,
      first_price: r.first_price,
      continue_unit: r.continue_unit,
      continue_price: r.continue_price
    }))
    
    // Convert free rules
    form.free_rules = (data.free_rules || []).map(r => ({
      regions: r.regions || [],
      free_type: r.free_type,
      free_value: r.free_value
    }))
  } catch (error: any) {
    console.error('Failed to load freight template:', error)
    ElMessage.error('加载运费模板信息失败')
  } finally {
    loading.value = false
  }
}

// Handle dialog open
function handleOpen() {
  if (isEdit.value) {
    loadFreightTemplate()
  } else {
    resetForm()
  }
}

// Handle dialog closed
function handleClosed() {
  resetForm()
}

// Handle charge type change
function handleChargeTypeChange() {
  // Reset region rules when charge type changes
  form.regions = form.regions.map(r => ({
    ...r,
    first_unit: form.charge_type === 'piece' ? 1 : 1,
    continue_unit: form.charge_type === 'piece' ? 1 : 1
  }))
}

// Handle form submit
async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  // Validate regions
  if (form.regions.length === 0) {
    ElMessage.warning('请至少添加一条配送区域规则')
    return
  }

  for (const region of form.regions) {
    if (!region.regions || region.regions.length === 0) {
      ElMessage.warning('请选择配送区域')
      return
    }
  }

  submitting.value = true
  try {
    if (isEdit.value && props.templateId) {
      const updateData: UpdateFreightTemplateRequest = {
        name: form.name,
        charge_type: form.charge_type,
        sort: form.sort,
        is_default: form.is_default,
        regions: form.regions,
        free_rules: form.free_rules.length > 0 ? form.free_rules : undefined,
        no_delivery: form.no_delivery.length > 0 ? form.no_delivery : undefined
      }
      await updateFreightTemplate(props.templateId, updateData)
      ElMessage.success('更新成功')
    } else {
      const createData: CreateFreightTemplateRequest = {
        name: form.name,
        charge_type: form.charge_type,
        sort: form.sort,
        is_default: form.is_default,
        regions: form.regions,
        free_rules: form.free_rules.length > 0 ? form.free_rules : undefined,
        no_delivery: form.no_delivery.length > 0 ? form.no_delivery : undefined
      }
      await createFreightTemplate(createData)
      ElMessage.success('创建成功')
    }
    emit('update:modelValue', false)
    emit('success')
  } catch (error: any) {
    console.error('Failed to save freight template:', error)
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

:deep(.el-divider__text) {
  font-weight: 500;
  color: #303133;
}
</style>
