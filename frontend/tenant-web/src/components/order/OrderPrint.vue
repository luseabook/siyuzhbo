<template>
  <el-dialog
    v-model="visible"
    title="打印订单"
    width="500px"
    :close-on-click-modal="false"
  >
    <el-form label-width="100px">
      <el-form-item label="打印类型">
        <el-radio-group v-model="printType">
          <el-radio value="receipt">订单小票</el-radio>
          <el-radio value="shipping_label">发货单</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="打印范围" v-if="orders && orders.length > 1">
        <el-radio-group v-model="printRange">
          <el-radio value="all">全部 ({{ orders.length }} 单)</el-radio>
          <el-radio value="single">仅当前订单</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="预览">
        <div class="preview-info">
          <el-icon><Document /></el-icon>
          <span>将打印 {{ printCount }} 张{{ printTypeLabel }}</span>
        </div>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="handlePrint" :loading="printing">
        <el-icon><Printer /></el-icon>
        打印
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Document, Printer } from '@element-plus/icons-vue'
import { openPrintWindow, generateOrderReceiptHtml, generateShippingLabelHtml } from '@/utils/print'
import { getOrder, type Order } from '@/api/order'

interface Props {
  modelValue: boolean
  orders: Order[]
  currentOrderId?: string
}

const props = withDefaults(defineProps<Props>(), {
  orders: () => [],
  currentOrderId: ''
})

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const printType = ref<'receipt' | 'shipping_label'>('receipt')
const printRange = ref<'all' | 'single'>('all')
const printing = ref(false)

const printTypeLabel = computed(() => {
  return printType.value === 'receipt' ? '订单小票' : '发货单'
})

const printCount = computed(() => {
  if (!props.orders || !Array.isArray(props.orders) || props.orders.length <= 1) return 1
  return printRange.value === 'all' ? props.orders.length : 1
})

// Reset form when dialog opens
watch(visible, (val) => {
  if (val) {
    printType.value = 'receipt'
    printRange.value = 'all'
  }
})

async function handlePrint() {
  printing.value = true
  try {
    let ordersToPrint: Order[] = []

    if (!props.orders || !Array.isArray(props.orders) || props.orders.length === 0) {
      ElMessage.warning('没有可打印的订单')
      return
    }

    if (props.orders.length <= 1 || printRange.value === 'single') {
      // Print single order
      const orderId = props.currentOrderId || props.orders[0]?.id
      if (!orderId) {
        ElMessage.warning('没有可打印的订单')
        return
      }
      
      // Fetch full order details if items are not loaded
      let order = props.orders.find(o => o.id === orderId)
      if (!order?.items || order.items.length === 0) {
        order = await getOrder(orderId)
      }
      ordersToPrint = [order]
    } else {
      // Print all orders - fetch full details for each
      const ordersWithDetails = await Promise.all(
        props.orders.map(async (order) => {
          if (!order.items || order.items.length === 0) {
            return await getOrder(order.id)
          }
          return order
        })
      )
      ordersToPrint = ordersWithDetails
    }

    // Generate print content
    const generateHtml = printType.value === 'receipt' 
      ? generateOrderReceiptHtml 
      : generateShippingLabelHtml

    const content = ordersToPrint.map(order => `
      <div class="print-page">
        ${generateHtml(order)}
      </div>
    `).join('<div style="page-break-after: always;"></div>')

    // Open print window
    openPrintWindow(content, {
      title: printTypeLabel.value,
      styles: `
        .print-page {
          margin-bottom: 20px;
        }
        @media print {
          .print-page {
            page-break-inside: avoid;
          }
        }
      `
    })

    ElMessage.success('打印窗口已打开')
    visible.value = false
  } catch (error) {
    console.error('Print failed:', error)
    ElMessage.error('打印失败，请重试')
  } finally {
    printing.value = false
  }
}
</script>

<style scoped>
.preview-info {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #606266;
  background: #f5f7fa;
  padding: 12px 16px;
  border-radius: 4px;
}

.preview-info .el-icon {
  font-size: 18px;
  color: #409eff;
}
</style>
