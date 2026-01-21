<template>
  <div class="data-table">
    <!-- 批量操作区域 -->
    <div v-if="showBatchActions && selectedRows.length > 0" class="batch-actions">
      <span class="selected-count">已选择 {{ selectedRows.length }} 项</span>
      <slot name="batch-actions" :selected="selectedRows" :selectedKeys="selectedKeys">
        <!-- 默认批量操作按钮 -->
      </slot>
    </div>

    <!-- 表格 -->
    <el-table
      ref="tableRef"
      :data="data"
      v-loading="loading"
      :border="border"
      :stripe="stripe"
      :height="height"
      :max-height="maxHeight"
      :row-key="rowKey"
      :default-sort="defaultSort"
      :empty-text="emptyText"
      @selection-change="handleSelectionChange"
      @sort-change="handleSortChange"
      @row-click="handleRowClick"
      @row-dblclick="handleRowDblClick"
    >
      <!-- 选择列 -->
      <el-table-column
        v-if="selectable"
        type="selection"
        :width="selectionWidth"
        :selectable="selectableRow"
        :reserve-selection="reserveSelection"
      />

      <!-- 序号列 -->
      <el-table-column
        v-if="showIndex"
        type="index"
        :label="indexLabel"
        :width="indexWidth"
        :index="indexMethod"
      />

      <!-- 动态列 -->
      <template v-for="column in visibleColumns" :key="column.prop || column.key">
        <el-table-column
          v-if="!column.slot"
          :prop="column.prop"
          :label="column.label"
          :width="column.width"
          :min-width="column.minWidth"
          :fixed="column.fixed"
          :sortable="column.sortable"
          :sort-orders="column.sortOrders"
          :align="column.align || 'left'"
          :header-align="column.headerAlign"
          :show-overflow-tooltip="column.showOverflowTooltip !== false"
          :formatter="column.formatter"
          :class-name="column.className"
        >
          <template v-if="column.render" #default="scope">
            <component :is="column.render(scope)" />
          </template>
        </el-table-column>

        <!-- 插槽列 -->
        <el-table-column
          v-else
          :prop="column.prop"
          :label="column.label"
          :width="column.width"
          :min-width="column.minWidth"
          :fixed="column.fixed"
          :sortable="column.sortable"
          :sort-orders="column.sortOrders"
          :align="column.align || 'left'"
          :header-align="column.headerAlign"
          :show-overflow-tooltip="column.showOverflowTooltip"
          :class-name="column.className"
        >
          <template #default="scope">
            <slot :name="column.slot" v-bind="scope" />
          </template>
        </el-table-column>
      </template>

      <!-- 操作列 -->
      <el-table-column
        v-if="$slots.actions"
        :label="actionsLabel"
        :width="actionsWidth"
        :min-width="actionsMinWidth"
        :fixed="actionsFixed"
        :align="actionsAlign"
      >
        <template #default="scope">
          <slot name="actions" v-bind="scope" />
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div v-if="showPagination" class="pagination-container">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="currentPageSize"
        :page-sizes="pageSizes"
        :total="total"
        :layout="paginationLayout"
        :background="paginationBackground"
        :small="paginationSmall"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import type { TableInstance } from 'element-plus'

// Types
export interface TableColumn {
  prop?: string
  key?: string
  label: string
  width?: number | string
  minWidth?: number | string
  fixed?: boolean | 'left' | 'right'
  sortable?: boolean | 'custom'
  sortOrders?: ('ascending' | 'descending' | null)[]
  align?: 'left' | 'center' | 'right'
  headerAlign?: 'left' | 'center' | 'right'
  showOverflowTooltip?: boolean
  formatter?: (row: any, column: any, cellValue: any, index: number) => string
  render?: (scope: { row: any; column: any; $index: number }) => any
  slot?: string
  className?: string
  visible?: boolean
}

export interface SortInfo {
  prop: string
  order: 'ascending' | 'descending' | null
}

export interface PaginationInfo {
  page: number
  pageSize: number
}

// Props
const props = withDefaults(defineProps<{
  // Data
  data: any[]
  loading?: boolean
  rowKey?: string | ((row: any) => string)
  
  // Columns
  columns: TableColumn[]
  
  // Table appearance
  border?: boolean
  stripe?: boolean
  height?: string | number
  maxHeight?: string | number
  emptyText?: string
  
  // Selection
  selectable?: boolean
  selectionWidth?: number
  selectableRow?: (row: any, index: number) => boolean
  reserveSelection?: boolean
  
  // Index column
  showIndex?: boolean
  indexLabel?: string
  indexWidth?: number
  indexMethod?: (index: number) => number
  
  // Sorting
  defaultSort?: SortInfo
  
  // Actions column
  actionsLabel?: string
  actionsWidth?: number | string
  actionsMinWidth?: number | string
  actionsFixed?: boolean | 'left' | 'right'
  actionsAlign?: 'left' | 'center' | 'right'
  
  // Pagination
  showPagination?: boolean
  total?: number
  page?: number
  pageSize?: number
  pageSizes?: number[]
  paginationLayout?: string
  paginationBackground?: boolean
  paginationSmall?: boolean
  
  // Batch actions
  showBatchActions?: boolean
}>(), {
  loading: false,
  rowKey: 'id',
  border: true,
  stripe: false,
  emptyText: '暂无数据',
  selectable: false,
  selectionWidth: 55,
  reserveSelection: false,
  showIndex: false,
  indexLabel: '序号',
  indexWidth: 60,
  actionsLabel: '操作',
  actionsWidth: undefined,
  actionsMinWidth: 120,
  actionsFixed: 'right',
  actionsAlign: 'center',
  showPagination: true,
  total: 0,
  page: 1,
  pageSize: 10,
  pageSizes: () => [10, 20, 50, 100],
  paginationLayout: 'total, sizes, prev, pager, next, jumper',
  paginationBackground: true,
  paginationSmall: false,
  showBatchActions: true
})

// Emits
const emit = defineEmits<{
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', pageSize: number): void
  (e: 'selection-change', selection: any[]): void
  (e: 'sort-change', sort: SortInfo): void
  (e: 'page-change', pagination: PaginationInfo): void
  (e: 'row-click', row: any, column: any, event: Event): void
  (e: 'row-dblclick', row: any, column: any, event: Event): void
}>()

// Refs
const tableRef = ref<TableInstance>()
const selectedRows = ref<any[]>([])

// Computed
const currentPage = computed({
  get: () => props.page,
  set: (val) => emit('update:page', val)
})

const currentPageSize = computed({
  get: () => props.pageSize,
  set: (val) => emit('update:pageSize', val)
})

const visibleColumns = computed(() => {
  return props.columns.filter(col => col.visible !== false)
})

const selectedKeys = computed(() => {
  const key = typeof props.rowKey === 'function' ? props.rowKey : (row: any) => row[props.rowKey as string]
  return selectedRows.value.map(row => key(row))
})

// Index method with pagination support
const indexMethod = computed(() => {
  if (props.indexMethod) return props.indexMethod
  return (index: number) => (props.page - 1) * props.pageSize + index + 1
})

// Event handlers
function handleSelectionChange(selection: any[]) {
  selectedRows.value = selection
  emit('selection-change', selection)
}

function handleSortChange({ prop, order }: { prop: string; order: 'ascending' | 'descending' | null }) {
  emit('sort-change', { prop, order })
}

function handleSizeChange(size: number) {
  emit('page-change', { page: 1, pageSize: size })
}

function handlePageChange(page: number) {
  emit('page-change', { page, pageSize: props.pageSize })
}

function handleRowClick(row: any, column: any, event: Event) {
  emit('row-click', row, column, event)
}

function handleRowDblClick(row: any, column: any, event: Event) {
  emit('row-dblclick', row, column, event)
}

// Exposed methods
function clearSelection() {
  tableRef.value?.clearSelection()
}

function toggleRowSelection(row: any, selected?: boolean) {
  tableRef.value?.toggleRowSelection(row, selected)
}

function toggleAllSelection() {
  tableRef.value?.toggleAllSelection()
}

function setCurrentRow(row: any) {
  tableRef.value?.setCurrentRow(row)
}

function clearSort() {
  tableRef.value?.clearSort()
}

function sort(prop: string, order: 'ascending' | 'descending') {
  tableRef.value?.sort(prop, order)
}

function doLayout() {
  tableRef.value?.doLayout()
}

// Expose
defineExpose({
  tableRef,
  selectedRows,
  selectedKeys,
  clearSelection,
  toggleRowSelection,
  toggleAllSelection,
  setCurrentRow,
  clearSort,
  sort,
  doLayout
})
</script>

<style scoped>
.data-table {
  width: 100%;
}

.batch-actions {
  margin-bottom: 16px;
  padding: 12px 16px;
  background: #f5f7fa;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.selected-count {
  color: #409eff;
  font-weight: 500;
  margin-right: 8px;
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
