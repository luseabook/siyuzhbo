/**
 * 平台管理端 - 组件Props类型定义
 */

// ============ 表格组件 ============

/**
 * 表格列配置
 */
export interface TableColumn {
  key: string
  title: string
  width?: number | string
  minWidth?: number
  align?: 'left' | 'center' | 'right'
  sortable?: boolean
  fixed?: 'left' | 'right'
  slot?: string
  formatter?: (row: Record<string, unknown>, column: TableColumn) => string
}

/**
 * 排序信息
 */
export interface SortInfo {
  key: string
  order: 'asc' | 'desc' | null
}

/**
 * 分页信息
 */
export interface PaginationInfo {
  page: number
  pageSize: number
  total: number
  pageSizes?: number[]
}

/**
 * 表格Props
 */
export interface DataTableProps {
  columns: TableColumn[]
  data: Record<string, unknown>[]
  loading?: boolean
  pagination?: PaginationInfo
  sortable?: boolean
  selectable?: boolean
  selectedKeys?: string[]
  rowKey?: string
  emptyText?: string
}

// ============ 表单组件 ============

/**
 * 表单字段类型
 */
export type FormFieldType = 
  | 'input'
  | 'textarea'
  | 'number'
  | 'select'
  | 'radio'
  | 'checkbox'
  | 'switch'
  | 'date'
  | 'datetime'
  | 'upload'
  | 'custom'

/**
 * 表单字段选项
 */
export interface FieldOption {
  label: string
  value: string | number | boolean
  disabled?: boolean
}

/**
 * 表单字段配置
 */
export interface FormField {
  key: string
  label: string
  type: FormFieldType
  placeholder?: string
  required?: boolean
  disabled?: boolean
  rules?: FormRule[]
  options?: FieldOption[]
  props?: Record<string, unknown>
  span?: number
}

/**
 * 表单验证规则
 */
export interface FormRule {
  required?: boolean
  message?: string
  trigger?: 'blur' | 'change'
  min?: number
  max?: number
  pattern?: RegExp
  validator?: (rule: FormRule, value: unknown, callback: (error?: Error) => void) => void
}

/**
 * 动态表单Props
 */
export interface DynamicFormProps {
  fields: FormField[]
  model: Record<string, unknown>
  labelWidth?: string | number
  disabled?: boolean
}

// ============ 上传组件 ============

/**
 * 上传文件信息
 */
export interface UploadFile {
  uid: string
  name: string
  url?: string
  status: 'uploading' | 'success' | 'error'
  percent?: number
}

/**
 * 图片上传Props
 */
export interface ImageUploadProps {
  modelValue: string | string[]
  multiple?: boolean
  limit?: number
  accept?: string
  maxSize?: number
  disabled?: boolean
}

// ============ 租户选择器组件 ============

/**
 * 租户选择器Props
 */
export interface TenantSelectorProps {
  modelValue: string
  disabled?: boolean
  placeholder?: string
  status?: string
}

/**
 * 租户选项
 */
export interface TenantOption {
  id: string
  name: string
  status: string
}

// ============ 配额编辑器组件 ============

/**
 * 配额编辑器Props
 */
export interface QuotaEditorProps {
  modelValue: QuotaFormData
  disabled?: boolean
}

/**
 * 配额表单数据
 */
export interface QuotaFormData {
  traffic_quota: number
  max_rooms: number
  max_products: number
  max_members: number
  max_concurrent_live: number
  max_storage: number
  max_bandwidth: number
}

// ============ 密钥配置表单组件 ============

/**
 * 密钥配置表单Props
 */
export interface KeyConfigFormProps {
  type: string
  modelValue: Record<string, string>
  disabled?: boolean
}

/**
 * 密钥字段配置
 */
export interface KeyFieldConfig {
  key: string
  label: string
  type: 'input' | 'password' | 'textarea'
  required?: boolean
  placeholder?: string
  help?: string
}

// ============ 流量分配表单组件 ============

/**
 * 流量分配表单Props
 */
export interface TrafficAllocationFormProps {
  visible: boolean
  tenantId?: string
}

/**
 * 流量分配表单数据
 */
export interface TrafficAllocationFormData {
  tenant_id: string
  traffic_amount: number
  remark?: string
}

// ============ 审核表单组件 ============

/**
 * 审核表单Props
 */
export interface AuditFormProps {
  visible: boolean
  title?: string
  loading?: boolean
}

/**
 * 审核表单数据
 */
export interface AuditFormData {
  approved: boolean
  remark?: string
}

// ============ 状态标签组件 ============

/**
 * 状态标签Props
 */
export interface StatusTagProps {
  status: string
  statusMap: Record<string, StatusConfig>
}

/**
 * 状态配置
 */
export interface StatusConfig {
  label: string
  type: 'success' | 'warning' | 'danger' | 'info' | 'primary'
}

// ============ 统计卡片组件 ============

/**
 * 统计卡片Props
 */
export interface StatCardProps {
  title: string
  value: number | string
  prefix?: string
  suffix?: string
  icon?: string
  color?: string
  trend?: number
  trendLabel?: string
}

// ============ 图表组件 ============

/**
 * 折线图Props
 */
export interface LineChartProps {
  data: ChartDataItem[]
  xField: string
  yField: string | string[]
  title?: string
  height?: number
}

/**
 * 柱状图Props
 */
export interface BarChartProps {
  data: ChartDataItem[]
  xField: string
  yField: string
  title?: string
  height?: number
}

/**
 * 饼图Props
 */
export interface PieChartProps {
  data: ChartDataItem[]
  nameField: string
  valueField: string
  title?: string
  height?: number
}

/**
 * 图表数据项
 */
export interface ChartDataItem {
  [key: string]: string | number
}

// ============ 进度条组件 ============

/**
 * 配额进度条Props
 */
export interface QuotaProgressProps {
  used: number
  total: number
  label?: string
  unit?: string
  showPercent?: boolean
  warningThreshold?: number
  dangerThreshold?: number
}

// ============ 日志查看器组件 ============

/**
 * 日志查看器Props
 */
export interface LogViewerProps {
  logs: LogItem[]
  loading?: boolean
  showPagination?: boolean
  total?: number
  page?: number
  pageSize?: number
}

/**
 * 日志项
 */
export interface LogItem {
  id: string
  time: string
  level?: 'info' | 'warning' | 'error'
  module?: string
  action?: string
  content: string
  operator?: string
  ip?: string
}
