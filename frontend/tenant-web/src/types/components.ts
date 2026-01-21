/**
 * 组件Props类型定义
 * 
 * 包含通用组件的Props类型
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
  stripe?: boolean
  border?: boolean
  size?: 'small' | 'default' | 'large'
}

/**
 * 表格事件
 */
export interface DataTableEmits {
  (e: 'update:selectedKeys', keys: string[]): void
  (e: 'sort-change', sort: SortInfo): void
  (e: 'page-change', page: number): void
  (e: 'page-size-change', size: number): void
  (e: 'row-click', row: Record<string, unknown>): void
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
  | 'daterange'
  | 'time'
  | 'upload'
  | 'editor'
  | 'cascader'
  | 'tree-select'
  | 'color'
  | 'rate'
  | 'slider'
  | 'custom'

/**
 * 表单字段选项
 */
export interface FieldOption {
  label: string
  value: string | number | boolean
  disabled?: boolean
  children?: FieldOption[]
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
  readonly?: boolean
  rules?: FormRule[]
  options?: FieldOption[]
  props?: Record<string, unknown>
  span?: number
  offset?: number
  visible?: boolean | ((model: Record<string, unknown>) => boolean)
  defaultValue?: unknown
  slot?: string
}

/**
 * 表单验证规则
 */
export interface FormRule {
  required?: boolean
  message?: string
  trigger?: 'blur' | 'change' | ['blur', 'change']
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
  labelPosition?: 'left' | 'right' | 'top'
  size?: 'small' | 'default' | 'large'
  disabled?: boolean
  inline?: boolean
  columns?: number
}

/**
 * 动态表单事件
 */
export interface DynamicFormEmits {
  (e: 'update:model', model: Record<string, unknown>): void
  (e: 'submit', model: Record<string, unknown>): void
  (e: 'reset'): void
  (e: 'field-change', key: string, value: unknown): void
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
  size?: number
  type?: string
  raw?: File
  response?: unknown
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
  showPreview?: boolean
  showDelete?: boolean
  listType?: 'text' | 'picture' | 'picture-card'
  action?: string
  headers?: Record<string, string>
  data?: Record<string, unknown>
  beforeUpload?: (file: File) => boolean | Promise<boolean>
}

/**
 * 视频上传Props
 */
export interface VideoUploadProps {
  modelValue: string
  accept?: string
  maxSize?: number
  maxDuration?: number
  disabled?: boolean
  showPreview?: boolean
  action?: string
  headers?: Record<string, string>
  data?: Record<string, unknown>
  beforeUpload?: (file: File) => boolean | Promise<boolean>
}

/**
 * 文件上传Props
 */
export interface FileUploadProps {
  modelValue: string | string[]
  multiple?: boolean
  limit?: number
  accept?: string
  maxSize?: number
  disabled?: boolean
  showFileList?: boolean
  drag?: boolean
  action?: string
  headers?: Record<string, string>
  data?: Record<string, unknown>
  beforeUpload?: (file: File) => boolean | Promise<boolean>
}

// ============ 选择器组件 ============

/**
 * 商品选择器Props
 */
export interface ProductSelectorProps {
  modelValue: string | string[]
  multiple?: boolean
  limit?: number
  disabled?: boolean
  placeholder?: string
  categoryId?: string
  status?: string
}

/**
 * 会员选择器Props
 */
export interface MemberSelectorProps {
  modelValue: string | string[]
  multiple?: boolean
  limit?: number
  disabled?: boolean
  placeholder?: string
}

/**
 * 地区选择器Props
 */
export interface RegionSelectorProps {
  modelValue: string[]
  level?: 1 | 2 | 3
  disabled?: boolean
  placeholder?: string
  separator?: string
}

/**
 * 分类选择器Props
 */
export interface CategorySelectorProps {
  modelValue: string
  disabled?: boolean
  placeholder?: string
  clearable?: boolean
}

// ============ 弹窗组件 ============

/**
 * 确认弹窗Props
 */
export interface ConfirmDialogProps {
  visible: boolean
  title?: string
  content: string
  type?: 'info' | 'success' | 'warning' | 'error'
  confirmText?: string
  cancelText?: string
  showCancel?: boolean
  loading?: boolean
}

/**
 * 详情弹窗Props
 */
export interface DetailDialogProps {
  visible: boolean
  title?: string
  width?: string | number
  data: Record<string, unknown>
  fields: DetailField[]
}

/**
 * 详情字段配置
 */
export interface DetailField {
  key: string
  label: string
  span?: number
  formatter?: (value: unknown) => string
  slot?: string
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
  smooth?: boolean
  area?: boolean
  legend?: boolean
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
  horizontal?: boolean
  legend?: boolean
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
  radius?: number | [number, number]
  legend?: boolean
}

/**
 * 图表数据项
 */
export interface ChartDataItem {
  [key: string]: string | number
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
  icon?: string
}

// ============ 空状态组件 ============

/**
 * 空状态Props
 */
export interface EmptyStateProps {
  image?: string
  description?: string
  showAction?: boolean
  actionText?: string
}

// ============ 加载组件 ============

/**
 * 加载Props
 */
export interface LoadingProps {
  loading: boolean
  text?: string
  fullscreen?: boolean
  background?: string
}

// ============ 骨架屏组件 ============

/**
 * 骨架屏Props
 */
export interface SkeletonProps {
  loading: boolean
  rows?: number
  avatar?: boolean
  title?: boolean
  animated?: boolean
}

// ============ 倒计时组件 ============

/**
 * 倒计时Props
 */
export interface CountdownProps {
  endTime: string | number | Date
  format?: string
  autoStart?: boolean
}

/**
 * 倒计时事件
 */
export interface CountdownEmits {
  (e: 'finish'): void
  (e: 'change', time: CountdownTime): void
}

/**
 * 倒计时时间
 */
export interface CountdownTime {
  days: number
  hours: number
  minutes: number
  seconds: number
  milliseconds: number
}

// ============ 富文本编辑器组件 ============

/**
 * 富文本编辑器Props
 */
export interface RichEditorProps {
  modelValue: string
  placeholder?: string
  height?: number | string
  disabled?: boolean
  readonly?: boolean
  toolbar?: string[]
  uploadImage?: (file: File) => Promise<string>
}

// ============ SKU编辑器组件 ============

/**
 * 规格项
 */
export interface SpecItem {
  id: string
  name: string
  values: SpecValue[]
}

/**
 * 规格值
 */
export interface SpecValue {
  id: string
  value: string
  image?: string
}

/**
 * SKU项
 */
export interface SkuItem {
  id?: string
  spec_values: Record<string, string>
  price: number
  stock: number
  sku_code?: string
  image?: string
}

/**
 * SKU编辑器Props
 */
export interface SkuEditorProps {
  specs: SpecItem[]
  skus: SkuItem[]
  disabled?: boolean
}

/**
 * SKU编辑器事件
 */
export interface SkuEditorEmits {
  (e: 'update:specs', specs: SpecItem[]): void
  (e: 'update:skus', skus: SkuItem[]): void
}

// ============ 地址编辑器组件 ============

/**
 * 地址编辑器Props
 */
export interface AddressEditorProps {
  modelValue: AddressFormData
  disabled?: boolean
}

/**
 * 地址表单数据
 */
export interface AddressFormData {
  name: string
  phone: string
  province: string
  city: string
  district: string
  address: string
  is_default?: boolean
}

// ============ 优惠券选择器组件 ============

/**
 * 优惠券选择器Props
 */
export interface CouponSelectorProps {
  modelValue: string
  orderAmount: number
  productIds?: string[]
  disabled?: boolean
}

/**
 * 可用优惠券
 */
export interface AvailableCoupon {
  id: string
  name: string
  type: string
  value: number
  min_price: number
  use_end_time: string
  is_available: boolean
  unavailable_reason?: string
}
