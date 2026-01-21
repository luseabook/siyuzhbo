<template>
  <el-form
    ref="formRef"
    :model="formModel"
    :rules="computedRules"
    :label-width="labelWidth"
    :label-position="labelPosition"
    :inline="inline"
    :size="size"
    :disabled="disabled"
    v-loading="loading"
    @validate="handleValidate"
  >
    <template v-for="field in visibleFields" :key="field.prop">
      <!-- 分组标题 -->
      <el-divider
        v-if="field.type === 'divider'"
        :content-position="field.dividerPosition || 'left'"
      >
        {{ field.label }}
      </el-divider>

      <!-- 表单项 -->
      <el-form-item
        v-else
        :prop="field.prop"
        :label="field.label"
        :label-width="field.labelWidth"
        :required="field.required"
        :class="field.className"
      >
        <!-- 自定义插槽 -->
        <template v-if="field.slot">
          <slot :name="field.slot" :field="field" :model="formModel" />
        </template>

        <!-- 输入框 -->
        <el-input
          v-else-if="field.type === 'input'"
          v-model="formModel[field.prop]"
          :type="field.inputType || 'text'"
          :placeholder="field.placeholder || `请输入${field.label}`"
          :maxlength="field.maxlength"
          :minlength="field.minlength"
          :show-word-limit="field.showWordLimit"
          :clearable="field.clearable !== false"
          :disabled="isFieldDisabled(field)"
          :readonly="field.readonly"
          :prefix-icon="field.prefixIcon"
          :suffix-icon="field.suffixIcon"
          :rows="field.rows"
          :autosize="field.autosize"
          :style="{ width: field.width || '100%' }"
          @change="handleFieldChange(field)"
          @input="handleFieldInput(field)"
        >
          <template v-if="field.prepend" #prepend>{{ field.prepend }}</template>
          <template v-if="field.append" #append>{{ field.append }}</template>
        </el-input>

        <!-- 数字输入框 -->
        <el-input-number
          v-else-if="field.type === 'number'"
          v-model="formModel[field.prop]"
          :min="field.min"
          :max="field.max"
          :step="field.step || 1"
          :precision="field.precision"
          :controls="field.controls !== false"
          :controls-position="field.controlsPosition"
          :disabled="isFieldDisabled(field)"
          :placeholder="field.placeholder"
          :style="{ width: field.width || '180px' }"
          @change="handleFieldChange(field)"
        />

        <!-- 下拉选择 -->
        <el-select
          v-else-if="field.type === 'select'"
          v-model="formModel[field.prop]"
          :placeholder="field.placeholder || `请选择${field.label}`"
          :multiple="field.multiple"
          :clearable="field.clearable !== false"
          :filterable="field.filterable"
          :allow-create="field.allowCreate"
          :disabled="isFieldDisabled(field)"
          :loading="field.loading"
          :remote="field.remote"
          :remote-method="field.remoteMethod"
          :collapse-tags="field.collapseTags"
          :collapse-tags-tooltip="field.collapseTagsTooltip"
          :style="{ width: field.width || '100%' }"
          @change="handleFieldChange(field)"
        >
          <el-option
            v-for="option in getFieldOptions(field)"
            :key="option.value"
            :label="option.label"
            :value="option.value"
            :disabled="option.disabled"
          />
        </el-select>

        <!-- 级联选择 -->
        <el-cascader
          v-else-if="field.type === 'cascader'"
          v-model="formModel[field.prop]"
          :options="getFieldOptions(field)"
          :props="field.cascaderProps"
          :placeholder="field.placeholder || `请选择${field.label}`"
          :clearable="field.clearable !== false"
          :filterable="field.filterable"
          :disabled="isFieldDisabled(field)"
          :show-all-levels="field.showAllLevels !== false"
          :collapse-tags="field.collapseTags"
          :style="{ width: field.width || '100%' }"
          @change="handleFieldChange(field)"
        />

        <!-- 单选框组 -->
        <el-radio-group
          v-else-if="field.type === 'radio'"
          v-model="formModel[field.prop]"
          :disabled="isFieldDisabled(field)"
          @change="handleFieldChange(field)"
        >
          <component
            :is="field.radioButton ? 'el-radio-button' : 'el-radio'"
            v-for="option in getFieldOptions(field)"
            :key="option.value"
            :label="option.value"
            :disabled="option.disabled"
          >
            {{ option.label }}
          </component>
        </el-radio-group>

        <!-- 复选框组 -->
        <el-checkbox-group
          v-else-if="field.type === 'checkbox'"
          v-model="formModel[field.prop]"
          :disabled="isFieldDisabled(field)"
          :min="field.min"
          :max="field.max"
          @change="handleFieldChange(field)"
        >
          <component
            :is="field.checkboxButton ? 'el-checkbox-button' : 'el-checkbox'"
            v-for="option in getFieldOptions(field)"
            :key="option.value"
            :label="option.value"
            :disabled="option.disabled"
          >
            {{ option.label }}
          </component>
        </el-checkbox-group>

        <!-- 开关 -->
        <el-switch
          v-else-if="field.type === 'switch'"
          v-model="formModel[field.prop]"
          :active-text="field.activeText"
          :inactive-text="field.inactiveText"
          :active-value="field.activeValue ?? true"
          :inactive-value="field.inactiveValue ?? false"
          :disabled="isFieldDisabled(field)"
          @change="handleFieldChange(field)"
        />

        <!-- 日期选择 -->
        <el-date-picker
          v-else-if="field.type === 'date'"
          v-model="formModel[field.prop]"
          :type="field.dateType || 'date'"
          :placeholder="field.placeholder || `请选择${field.label}`"
          :start-placeholder="field.startPlaceholder || '开始日期'"
          :end-placeholder="field.endPlaceholder || '结束日期'"
          :format="field.format"
          :value-format="field.valueFormat || 'YYYY-MM-DD'"
          :disabled="isFieldDisabled(field)"
          :clearable="field.clearable !== false"
          :disabled-date="field.disabledDate"
          :shortcuts="field.shortcuts"
          :style="{ width: field.width || (field.dateType?.includes('range') ? '360px' : '180px') }"
          @change="handleFieldChange(field)"
        />

        <!-- 时间选择 -->
        <el-time-picker
          v-else-if="field.type === 'time'"
          v-model="formModel[field.prop]"
          :is-range="field.isRange"
          :placeholder="field.placeholder || `请选择${field.label}`"
          :start-placeholder="field.startPlaceholder || '开始时间'"
          :end-placeholder="field.endPlaceholder || '结束时间'"
          :format="field.format || 'HH:mm:ss'"
          :value-format="field.valueFormat || 'HH:mm:ss'"
          :disabled="isFieldDisabled(field)"
          :clearable="field.clearable !== false"
          :style="{ width: field.width || (field.isRange ? '240px' : '180px') }"
          @change="handleFieldChange(field)"
        />

        <!-- 时间选择器 -->
        <el-time-select
          v-else-if="field.type === 'timeSelect'"
          v-model="formModel[field.prop]"
          :placeholder="field.placeholder || `请选择${field.label}`"
          :start="field.start || '00:00'"
          :end="field.end || '23:59'"
          :step="field.step || '00:30'"
          :disabled="isFieldDisabled(field)"
          :clearable="field.clearable !== false"
          :style="{ width: field.width || '180px' }"
          @change="handleFieldChange(field)"
        />

        <!-- 颜色选择 -->
        <el-color-picker
          v-else-if="field.type === 'color'"
          v-model="formModel[field.prop]"
          :show-alpha="field.showAlpha"
          :predefine="field.predefine"
          :disabled="isFieldDisabled(field)"
          @change="handleFieldChange(field)"
        />

        <!-- 评分 -->
        <el-rate
          v-else-if="field.type === 'rate'"
          v-model="formModel[field.prop]"
          :max="field.max || 5"
          :allow-half="field.allowHalf"
          :show-text="field.showText"
          :show-score="field.showScore"
          :texts="field.texts"
          :disabled="isFieldDisabled(field)"
          @change="handleFieldChange(field)"
        />

        <!-- 滑块 -->
        <el-slider
          v-else-if="field.type === 'slider'"
          v-model="formModel[field.prop]"
          :min="field.min || 0"
          :max="field.max || 100"
          :step="field.step || 1"
          :show-input="field.showInput"
          :show-stops="field.showStops"
          :range="field.range"
          :marks="field.marks"
          :disabled="isFieldDisabled(field)"
          :style="{ width: field.width || '100%' }"
          @change="handleFieldChange(field)"
        />

        <!-- 文本域 -->
        <el-input
          v-else-if="field.type === 'textarea'"
          v-model="formModel[field.prop]"
          type="textarea"
          :placeholder="field.placeholder || `请输入${field.label}`"
          :maxlength="field.maxlength"
          :minlength="field.minlength"
          :show-word-limit="field.showWordLimit"
          :rows="field.rows || 3"
          :autosize="field.autosize"
          :disabled="isFieldDisabled(field)"
          :readonly="field.readonly"
          :style="{ width: field.width || '100%' }"
          @change="handleFieldChange(field)"
        />

        <!-- 纯文本展示 -->
        <span v-else-if="field.type === 'text'" class="form-text">
          {{ field.formatter ? field.formatter(formModel[field.prop], formModel) : formModel[field.prop] }}
        </span>

        <!-- 提示信息 -->
        <span v-if="field.tip" class="field-tip">{{ field.tip }}</span>
      </el-form-item>
    </template>

    <!-- 表单操作按钮 -->
    <el-form-item v-if="showActions" :label-width="actionsLabelWidth">
      <slot name="actions">
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          {{ submitText }}
        </el-button>
        <el-button v-if="showReset" @click="handleReset">
          {{ resetText }}
        </el-button>
        <el-button v-if="showCancel" @click="handleCancel">
          {{ cancelText }}
        </el-button>
      </slot>
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import type { FormInstance, FormRules, FormItemRule } from 'element-plus'

// Types
export interface FieldOption {
  label: string
  value: any
  disabled?: boolean
  children?: FieldOption[]
}

export interface FormField {
  // Basic properties
  prop: string
  label: string
  type: 'input' | 'number' | 'select' | 'cascader' | 'radio' | 'checkbox' | 
        'switch' | 'date' | 'time' | 'timeSelect' | 'color' | 'rate' | 
        'slider' | 'textarea' | 'text' | 'divider'
  
  // Common properties
  required?: boolean
  disabled?: boolean | ((model: Record<string, any>) => boolean)
  visible?: boolean | ((model: Record<string, any>) => boolean)
  defaultValue?: any
  placeholder?: string
  width?: string
  labelWidth?: string
  className?: string
  tip?: string
  slot?: string
  
  // Validation
  rules?: FormItemRule[]
  
  // Input specific
  inputType?: 'text' | 'password' | 'email' | 'url' | 'tel'
  maxlength?: number
  minlength?: number
  showWordLimit?: boolean
  clearable?: boolean
  readonly?: boolean
  prefixIcon?: string
  suffixIcon?: string
  prepend?: string
  append?: string
  rows?: number
  autosize?: boolean | { minRows?: number; maxRows?: number }
  
  // Number specific
  min?: number
  max?: number
  step?: number
  precision?: number
  controls?: boolean
  controlsPosition?: 'right'
  
  // Select specific
  options?: FieldOption[] | ((model: Record<string, any>) => FieldOption[])
  optionsKey?: string
  multiple?: boolean
  filterable?: boolean
  allowCreate?: boolean
  loading?: boolean
  remote?: boolean
  remoteMethod?: (query: string) => void
  collapseTags?: boolean
  collapseTagsTooltip?: boolean
  
  // Cascader specific
  cascaderProps?: Record<string, any>
  showAllLevels?: boolean
  
  // Radio/Checkbox specific
  radioButton?: boolean
  checkboxButton?: boolean
  
  // Switch specific
  activeText?: string
  inactiveText?: string
  activeValue?: any
  inactiveValue?: any
  
  // Date specific
  dateType?: 'year' | 'month' | 'date' | 'dates' | 'datetime' | 'week' | 
             'datetimerange' | 'daterange' | 'monthrange'
  format?: string
  valueFormat?: string
  startPlaceholder?: string
  endPlaceholder?: string
  disabledDate?: (date: Date) => boolean
  shortcuts?: Array<{ text: string; value: Date | (() => Date) }>
  
  // Time specific
  isRange?: boolean
  start?: string
  end?: string
  
  // Color specific
  showAlpha?: boolean
  predefine?: string[]
  
  // Rate specific
  allowHalf?: boolean
  showText?: boolean
  showScore?: boolean
  texts?: string[]
  
  // Slider specific
  showInput?: boolean
  showStops?: boolean
  range?: boolean
  marks?: Record<number, string>
  
  // Text specific
  formatter?: (value: any, model: Record<string, any>) => string
  
  // Divider specific
  dividerPosition?: 'left' | 'center' | 'right'
  
  // Linkage (联动)
  linkage?: {
    // Fields to watch
    watch: string | string[]
    // Handler when watched fields change
    handler: (watchedValues: Record<string, any>, model: Record<string, any>, field: FormField) => void
  }
  
  // Change handler
  onChange?: (value: any, model: Record<string, any>) => void
}

export interface DynamicFormProps {
  fields: FormField[]
  modelValue?: Record<string, any>
  labelWidth?: string
  labelPosition?: 'left' | 'right' | 'top'
  inline?: boolean
  size?: 'large' | 'default' | 'small'
  disabled?: boolean
  loading?: boolean
  showActions?: boolean
  actionsLabelWidth?: string
  submitText?: string
  resetText?: string
  cancelText?: string
  showReset?: boolean
  showCancel?: boolean
  submitting?: boolean
}

// Props
const props = withDefaults(defineProps<DynamicFormProps>(), {
  modelValue: () => ({}),
  labelWidth: '100px',
  labelPosition: 'right',
  inline: false,
  size: 'default',
  disabled: false,
  loading: false,
  showActions: false,
  actionsLabelWidth: '100px',
  submitText: '提交',
  resetText: '重置',
  cancelText: '取消',
  showReset: true,
  showCancel: false,
  submitting: false
})

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: Record<string, any>): void
  (e: 'submit', value: Record<string, any>): void
  (e: 'reset'): void
  (e: 'cancel'): void
  (e: 'validate', prop: string, isValid: boolean, message: string): void
  (e: 'field-change', prop: string, value: any, model: Record<string, any>): void
}>()

// Refs
const formRef = ref<FormInstance>()

// Reactive form model
const formModel = reactive<Record<string, any>>({})

// Dynamic options storage
const dynamicOptions = reactive<Record<string, FieldOption[]>>({})

// Initialize form model with default values
function initFormModel() {
  // First, set default values from fields
  props.fields.forEach(field => {
    if (field.type !== 'divider' && field.prop) {
      if (field.defaultValue !== undefined) {
        formModel[field.prop] = field.defaultValue
      } else if (field.type === 'checkbox') {
        formModel[field.prop] = []
      } else if (field.type === 'switch') {
        formModel[field.prop] = field.inactiveValue ?? false
      } else {
        formModel[field.prop] = undefined
      }
    }
  })
  
  // Then, override with modelValue
  Object.keys(props.modelValue).forEach(key => {
    formModel[key] = props.modelValue[key]
  })
}

// Watch modelValue changes
watch(() => props.modelValue, (newVal) => {
  Object.keys(newVal).forEach(key => {
    if (formModel[key] !== newVal[key]) {
      formModel[key] = newVal[key]
    }
  })
}, { deep: true })

// Watch formModel changes and emit
watch(formModel, (newVal) => {
  emit('update:modelValue', { ...newVal })
}, { deep: true })

// Computed visible fields
const visibleFields = computed(() => {
  return props.fields.filter(field => {
    if (field.visible === undefined) return true
    if (typeof field.visible === 'function') {
      return field.visible(formModel)
    }
    return field.visible
  })
})

// Computed rules
const computedRules = computed<FormRules>(() => {
  const rules: FormRules = {}
  
  props.fields.forEach(field => {
    if (field.type === 'divider') return
    
    const fieldRules: FormItemRule[] = []
    
    // Required rule
    if (field.required) {
      const isSelectType = ['select', 'cascader', 'radio', 'checkbox', 'date', 'time', 'timeSelect'].includes(field.type)
      fieldRules.push({
        required: true,
        message: `请${isSelectType ? '选择' : '输入'}${field.label}`,
        trigger: isSelectType ? 'change' : 'blur'
      })
    }
    
    // Custom rules
    if (field.rules && field.rules.length > 0) {
      fieldRules.push(...field.rules)
    }
    
    if (fieldRules.length > 0) {
      rules[field.prop] = fieldRules
    }
  })
  
  return rules
})

// Check if field is disabled
function isFieldDisabled(field: FormField): boolean {
  if (props.disabled) return true
  if (field.disabled === undefined) return false
  if (typeof field.disabled === 'function') {
    return field.disabled(formModel)
  }
  return field.disabled
}

// Get field options
function getFieldOptions(field: FormField): FieldOption[] {
  // Check dynamic options first
  if (dynamicOptions[field.prop]) {
    return dynamicOptions[field.prop]
  }
  
  if (!field.options) return []
  
  if (typeof field.options === 'function') {
    return field.options(formModel)
  }
  
  return field.options
}

// Set dynamic options for a field
function setFieldOptions(prop: string, options: FieldOption[]) {
  dynamicOptions[prop] = options
}

// Handle field change
function handleFieldChange(field: FormField) {
  const value = formModel[field.prop]
  
  // Call field's onChange handler
  if (field.onChange) {
    field.onChange(value, formModel)
  }
  
  // Emit field-change event
  emit('field-change', field.prop, value, formModel)
  
  // Trigger linkage for dependent fields
  triggerLinkage(field.prop)
}

// Handle field input (for real-time updates)
function handleFieldInput(field: FormField) {
  // Trigger linkage for dependent fields
  triggerLinkage(field.prop)
}

// Trigger linkage for fields that watch the changed field
function triggerLinkage(changedProp: string) {
  props.fields.forEach(field => {
    if (!field.linkage) return
    
    const watchFields = Array.isArray(field.linkage.watch) 
      ? field.linkage.watch 
      : [field.linkage.watch]
    
    if (watchFields.includes(changedProp)) {
      // Collect watched values
      const watchedValues: Record<string, any> = {}
      watchFields.forEach(prop => {
        watchedValues[prop] = formModel[prop]
      })
      
      // Call linkage handler
      field.linkage.handler(watchedValues, formModel, field)
    }
  })
}

// Handle validate event
function handleValidate(prop: string, isValid: boolean, message: string) {
  emit('validate', prop, isValid, message)
}

// Handle submit
async function handleSubmit() {
  if (!formRef.value) return
  
  const valid = await formRef.value.validate().catch(() => false)
  if (valid) {
    emit('submit', { ...formModel })
  }
}

// Handle reset
function handleReset() {
  formRef.value?.resetFields()
  initFormModel()
  emit('reset')
}

// Handle cancel
function handleCancel() {
  emit('cancel')
}

// Validate form
async function validate(): Promise<boolean> {
  if (!formRef.value) return false
  return formRef.value.validate().catch(() => false)
}

// Validate specific fields
async function validateField(props: string | string[]): Promise<boolean> {
  if (!formRef.value) return false
  return formRef.value.validateField(props).catch(() => false)
}

// Reset specific fields
function resetFields(props?: string | string[]) {
  formRef.value?.resetFields(props)
}

// Clear validation
function clearValidate(props?: string | string[]) {
  formRef.value?.clearValidate(props)
}

// Scroll to field
function scrollToField(prop: string) {
  formRef.value?.scrollToField(prop)
}

// Get form data
function getFormData(): Record<string, any> {
  return { ...formModel }
}

// Set form data
function setFormData(data: Record<string, any>) {
  Object.keys(data).forEach(key => {
    formModel[key] = data[key]
  })
}

// Set field value
function setFieldValue(prop: string, value: any) {
  formModel[prop] = value
}

// Get field value
function getFieldValue(prop: string): any {
  return formModel[prop]
}

// Initialize on mount
onMounted(() => {
  initFormModel()
})

// Expose methods
defineExpose({
  formRef,
  formModel,
  validate,
  validateField,
  resetFields,
  clearValidate,
  scrollToField,
  getFormData,
  setFormData,
  setFieldValue,
  getFieldValue,
  setFieldOptions
})
</script>

<style scoped>
.field-tip {
  margin-left: 12px;
  color: #909399;
  font-size: 12px;
}

.form-text {
  color: #606266;
  line-height: 32px;
}

:deep(.el-divider__text) {
  font-weight: 500;
  color: #303133;
}
</style>
