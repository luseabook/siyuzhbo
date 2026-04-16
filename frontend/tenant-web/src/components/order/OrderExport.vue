<template>
  <el-dialog
    v-model="visible"
    title="导出订单"
    width="500px"
    :close-on-click-modal="false"
  >
    <el-form :model="exportForm" label-width="100px">
      <el-form-item label="导出范围">
        <el-radio-group v-model="exportForm.exportType">
          <el-radio value="current">当前筛选结果</el-radio>
          <el-radio value="selected" :disabled="!selectedOrders.length">
            已选订单 ({{ selectedOrders.length }})
          </el-radio>
          <el-radio value="custom">自定义条件</el-radio>
        </el-radio-group>
      </el-form-item>

      <template v-if="exportForm.exportType === 'custom'">
        <el-form-item label="订单状态">
          <el-select v-model="exportForm.status" clearable placeholder="全部状态" style="width: 100%">
            <el-option v-for="s in statusOptions" :key="s.value" :label="s.label" :value="s.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="时间范围">
          <el-date-picker
            v-model="exportForm.dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 100%"
          />
        </el-form-item>
      </template>

      <el-form-item label="导出字段">
        <el-checkbox-group v-model="exportForm.fields">
          <el-checkbox v-for="field in fieldOptions" :key="field.key" :value="field.key">
            {{ field.title }}
          </el-checkbox>
        </el-checkbox-group>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="handleExport" :loading="exporting">
        导出Excel
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { exportToExcel, type ExportColumn } from '@/utils/export'
import {
  getOrderList,
  exportOrdersWithCommission,
  getStatusLabel,
  getSourceLabel,
  type Order,
  type OrderFilter,
  type OrderStatus,
  type OrderExportRow
} from '@/api/order'

interface Props {
  modelValue: boolean
  currentFilter?: OrderFilter
  selectedOrders?: Order[]
}

const props = withDefaults(defineProps<Props>(), {
  currentFilter: () => ({}),
  selectedOrders: () => []
})

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const exporting = ref(false)

const statusOptions = [
  { value: 'pending', label: '待支付' },
  { value: 'paid', label: '待发货' },
  { value: 'shipped', label: '已发货' },
  { value: 'completed', label: '已完成' },
  { value: 'cancelled', label: '已取消' },
  { value: 'refunding', label: '退款中' },
  { value: 'refunded', label: '已退款' }
]

const fieldOptions: ExportColumn[] = [
  { key: 'order_no', title: '订单号', width: 20 },
  { key: 'status', title: '订单状态', width: 12, formatter: (v) => getStatusLabel(v) },
  { key: 'member_name', title: '用户名', width: 15 },
  { key: 'member_phone', title: '用户手机', width: 15 },
  { key: 'receiver_name', title: '收货人', width: 12 },
  { key: 'receiver_phone', title: '收货电话', width: 15 },
  { key: 'receiver_address', title: '收货地址', width: 40 },
  { key: 'product_info', title: '商品信息', width: 50 },
  { key: 'total_amount', title: '商品金额', width: 12, formatter: (v) => `¥${(v || 0).toFixed(2)}` },
  { key: 'freight_amount', title: '运费', width: 10, formatter: (v) => `¥${(v || 0).toFixed(2)}` },
  { key: 'discount_amount', title: '优惠金额', width: 12, formatter: (v) => `¥${(v || 0).toFixed(2)}` },
  { key: 'paid_amount', title: '实付金额', width: 12, formatter: (v) => `¥${(v || 0).toFixed(2)}` },
  { key: 'pay_method', title: '支付方式', width: 12 },
  { key: 'source', title: '订单来源', width: 12, formatter: (v) => getSourceLabel(v) },
  { key: 'express_company', title: '快递公司', width: 15 },
  { key: 'express_no', title: '运单号', width: 20 },
  { key: 'remark', title: '用户备注', width: 30 },
  { key: 'seller_remark', title: '卖家备注', width: 30 },
  { key: 'created_at', title: '下单时间', width: 20 },
  { key: 'paid_at', title: '支付时间', width: 20 },
  { key: 'shipped_at', title: '发货时间', width: 20 },
  // Commission fields - Requirements 5.1, 5.2, 5.3
  { key: 'commission_type', title: '分佣类型', width: 12 },
  { key: 'first_rate', title: '一级分佣比例', width: 14, formatter: (v) => `${(v || 0).toFixed(2)}%` },
  { key: 'second_rate', title: '二级分佣比例', width: 14, formatter: (v) => `${(v || 0).toFixed(2)}%` },
  { key: 'first_commission', title: '一级分佣金额', width: 14, formatter: (v) => `¥${(v || 0).toFixed(2)}` },
  { key: 'second_commission', title: '二级分佣金额', width: 14, formatter: (v) => `¥${(v || 0).toFixed(2)}` }
]

const exportForm = reactive({
  exportType: 'current' as 'current' | 'selected' | 'custom',
  status: undefined as OrderStatus | undefined,
  dateRange: null as [string, string] | null,
  fields: ['order_no', 'receiver_name', 'receiver_phone', 'receiver_address', 'product_info', 'paid_amount', 'created_at', 'express_company', 'express_no']
})

// Reset form when dialog opens
watch(visible, (val) => {
  if (val) {
    exportForm.exportType = props.selectedOrders.length > 0 ? 'selected' : 'current'
    exportForm.status = undefined
    exportForm.dateRange = null
  }
})

// Commission field keys for checking if we need backend export
const commissionFieldKeys = ['commission_type', 'first_rate', 'second_rate', 'first_commission', 'second_commission']
// Fields that require backend export API (not available in regular order list)
const backendOnlyFieldKeys = ['product_info', ...commissionFieldKeys]

async function handleExport() {
  if (exportForm.fields.length === 0) {
    ElMessage.warning('请至少选择一个导出字段')
    return
  }

  exporting.value = true
  try {
    // Check if any backend-only fields are selected (product_info or commission fields)
    const needsBackendExport = exportForm.fields.some(f => backendOnlyFieldKeys.includes(f))
    
    let exportData: (Order | OrderExportRow)[] = []

    if (exportForm.exportType === 'selected' && !needsBackendExport) {
      // Use selected orders directly if no backend-only fields needed
      exportData = props.selectedOrders
    } else if (needsBackendExport) {
      // Use backend export API for product_info and commission data
      const params: { status?: OrderStatus; start_date?: string; end_date?: string; order_ids?: string[] } = {}
      
      if (exportForm.exportType === 'selected') {
        params.order_ids = props.selectedOrders.map(o => o.id)
      } else if (exportForm.exportType === 'current') {
        if (props.currentFilter?.status) params.status = props.currentFilter.status
        if (props.currentFilter?.start_date) params.start_date = props.currentFilter.start_date
        if (props.currentFilter?.end_date) params.end_date = props.currentFilter.end_date
      } else if (exportForm.exportType === 'custom') {
        if (exportForm.status) params.status = exportForm.status
        if (exportForm.dateRange) {
          params.start_date = exportForm.dateRange[0]
          params.end_date = exportForm.dateRange[1]
        }
      }
      
      const res = await exportOrdersWithCommission(params)
      exportData = res.data || []
    } else {
      // Build filter params for regular order list
      const params: OrderFilter = {
        page: 1,
        per_page: 10000 // Get all matching orders
      }

      if (exportForm.exportType === 'current') {
        Object.assign(params, props.currentFilter)
      } else if (exportForm.exportType === 'custom') {
        if (exportForm.status) {
          params.status = exportForm.status
        }
        if (exportForm.dateRange) {
          params.start_date = exportForm.dateRange[0]
          params.end_date = exportForm.dateRange[1]
        }
      }

      const res = await getOrderList(params)
      exportData = res.data || []
    }

    if (exportData.length === 0) {
      ElMessage.warning('没有可导出的订单数据')
      return
    }

    // Get selected columns
    const columns = fieldOptions.filter(f => exportForm.fields.includes(f.key))

    // Export to Excel
    await exportToExcel(exportData, columns, '订单列表')

    ElMessage.success(`成功导出 ${exportData.length} 条订单`)
    visible.value = false
  } catch (error) {
    console.error('Export failed:', error)
    ElMessage.error('导出失败，请重试')
  } finally {
    exporting.value = false
  }
}
</script>

<style scoped>
:deep(.el-checkbox-group) {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

:deep(.el-checkbox) {
  margin-right: 0;
}
</style>
