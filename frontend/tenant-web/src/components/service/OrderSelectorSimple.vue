<template>
  <div class="order-selector">
    <el-input
      v-model="searchKeyword"
      placeholder="搜索订单号"
      clearable
      @keyup.enter="searchOrders"
      @clear="searchOrders"
    >
      <template #append>
        <el-button @click="searchOrders">
          <el-icon><Search /></el-icon>
        </el-button>
      </template>
    </el-input>

    <div class="order-list" v-loading="loading">
      <div
        v-for="order in orders"
        :key="order.id"
        class="order-item"
        @click="selectOrder(order)"
      >
        <div class="order-header">
          <span class="order-no">{{ order.order_no }}</span>
          <el-tag :type="getOrderStatusType(order.status)" size="small">
            {{ getOrderStatusLabel(order.status) }}
          </el-tag>
        </div>
        <div class="order-content">
          <el-image :src="order.product_image" fit="cover" class="order-image" />
          <div class="order-info">
            <div class="product-name">{{ order.product_name }}</div>
            <div class="order-amount">¥{{ order.amount }}</div>
          </div>
        </div>
      </div>
      <el-empty v-if="orders.length === 0 && !loading" description="暂无订单" />
    </div>

    <div class="pagination-wrapper" v-if="total > 0">
      <el-pagination
        v-model:current-page="page"
        :page-size="10"
        :total="total"
        layout="prev, pager, next"
        small
        @current-change="loadOrders"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { Search } from '@element-plus/icons-vue'
import request from '@/api/request'
import type { OrderCardData } from '@/api/customerService'

interface Order {
  id: string
  order_no: string
  status: string
  amount: number
  product_name: string
  product_image: string
}

const props = defineProps<{
  userId?: string
}>()

const emit = defineEmits<{
  (e: 'select', order: OrderCardData): void
}>()

const searchKeyword = ref('')
const orders = ref<Order[]>([])
const loading = ref(false)
const page = ref(1)
const total = ref(0)

function getOrderStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    pending_payment: '待付款',
    pending_shipment: '待发货',
    shipped: '已发货',
    completed: '已完成',
    cancelled: '已取消',
    refunding: '退款中'
  }
  return labels[status] || status
}

function getOrderStatusType(status: string): 'info' | 'warning' | 'success' | 'danger' {
  const types: Record<string, 'info' | 'warning' | 'success' | 'danger'> = {
    pending_payment: 'warning',
    pending_shipment: 'info',
    shipped: 'info',
    completed: 'success',
    cancelled: 'danger',
    refunding: 'warning'
  }
  return types[status] || 'info'
}

async function loadOrders() {
  loading.value = true
  try {
    const params: Record<string, string | number> = {
      page: page.value,
      per_page: 10
    }
    if (props.userId) {
      params.user_id = props.userId
    }
    if (searchKeyword.value) {
      params.order_no = searchKeyword.value
    }
    const res = await request.get('/operator/orders', { params })
    orders.value = (res.data || []).map((o: Record<string, unknown>) => {
      const items = o.items as Array<Record<string, unknown>> || []
      const firstItem = items[0] || {}
      return {
        id: o.id,
        order_no: o.order_no,
        status: o.status,
        amount: o.total_amount,
        product_name: firstItem.product_name || '商品',
        product_image: firstItem.product_image || ''
      }
    })
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load orders:', error)
    orders.value = []
  } finally {
    loading.value = false
  }
}

function searchOrders() {
  page.value = 1
  loadOrders()
}

function selectOrder(order: Order) {
  emit('select', {
    order_id: order.id,
    order_no: order.order_no,
    order_status: order.status,
    order_amount: order.amount,
    product_name: order.product_name,
    product_image: order.product_image
  })
}

watch(() => props.userId, () => {
  page.value = 1
  loadOrders()
})

onMounted(() => {
  loadOrders()
})
</script>

<style scoped>
.order-selector {
  display: flex;
  flex-direction: column;
  height: 400px;
}

.order-list {
  flex: 1;
  overflow-y: auto;
  margin-top: 12px;
}

.order-item {
  padding: 12px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.order-item:hover {
  border-color: #409eff;
  background: #ecf5ff;
}

.order-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.order-no {
  font-size: 13px;
  color: #606266;
}

.order-content {
  display: flex;
}

.order-image {
  width: 50px;
  height: 50px;
  border-radius: 4px;
  flex-shrink: 0;
}

.order-info {
  flex: 1;
  margin-left: 10px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.product-name {
  font-size: 13px;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.order-amount {
  font-size: 14px;
  color: #f56c6c;
  font-weight: 500;
  margin-top: 4px;
}

.pagination-wrapper {
  display: flex;
  justify-content: center;
  padding-top: 12px;
  border-top: 1px solid #e4e7ed;
}
</style>
