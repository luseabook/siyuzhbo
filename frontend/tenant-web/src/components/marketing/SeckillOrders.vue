<template>
  <el-dialog
    v-model="dialogVisible"
    :title="`秒杀订单 - ${seckill?.title || ''}`"
    width="900px"
    :close-on-click-modal="false"
    @open="loadOrders"
  >
    <div class="seckill-orders">
      <!-- 活动信息摘要 -->
      <div class="seckill-summary" v-if="seckill">
        <div class="summary-item">
          <span class="label">商品：</span>
          <span class="value">{{ seckill.product_name }}</span>
        </div>
        <div class="summary-item">
          <span class="label">秒杀价：</span>
          <span class="value price">¥{{ formatMoney(seckill.seckill_price) }}</span>
        </div>
        <div class="summary-item">
          <span class="label">已售/总量：</span>
          <span class="value">{{ seckill.sold_count }} / {{ seckill.total_stock }}</span>
        </div>
        <div class="summary-item">
          <span class="label">状态：</span>
          <el-tag :type="getSeckillStatusType(seckill.status)" size="small">
            {{ getSeckillStatusLabel(seckill.status) }}
          </el-tag>
        </div>
      </div>

      <!-- 订单列表 -->
      <el-table :data="orders" v-loading="loading" border stripe>
        <el-table-column prop="id" label="订单ID" width="180">
          <template #default="{ row }">
            <span class="order-id">{{ row.id }}</span>
          </template>
        </el-table-column>
        <el-table-column label="用户信息" min-width="150">
          <template #default="{ row }">
            <div class="member-info">
              <div>{{ row.member_name || '未知用户' }}</div>
              <div class="member-phone">{{ row.member_phone || '-' }}</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="quantity" label="数量" width="80" align="center" />
        <el-table-column label="金额" width="100">
          <template #default="{ row }">
            <span class="price">¥{{ formatMoney(row.price * row.quantity) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getOrderStatusType(row.status)" size="small">
              {{ getOrderStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="关联订单" width="180">
          <template #default="{ row }">
            <span v-if="row.order_id" class="order-link">{{ row.order_id }}</span>
            <span v-else class="no-order">-</span>
          </template>
        </el-table-column>
        <el-table-column label="下单时间" width="160">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper" v-if="total > 0">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50]"
          :total="total"
          layout="total, sizes, prev, pager, next"
          @size-change="loadOrders"
          @current-change="loadOrders"
        />
      </div>

      <!-- 空状态 -->
      <el-empty v-if="!loading && orders.length === 0" description="暂无订单数据" />
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="dialogVisible = false">关闭</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  getSeckillOrders,
  getSeckillStatusLabel,
  getSeckillStatusType,
  type Seckill,
  type SeckillOrder
} from '@/api/seckill'

const props = defineProps<{
  visible: boolean
  seckill: Seckill | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const orders = ref<SeckillOrder[]>([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

// Watch for seckill changes
watch(() => props.seckill, () => {
  if (props.visible && props.seckill) {
    page.value = 1
    loadOrders()
  }
})

function formatMoney(value: number): string {
  return (value || 0).toFixed(2)
}

function formatDateTime(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

function getOrderStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    pending: '待支付',
    paid: '已支付',
    cancelled: '已取消',
    expired: '已过期',
    refunded: '已退款'
  }
  return labels[status] || status
}

function getOrderStatusType(status: string): 'info' | 'success' | 'warning' | 'danger' {
  const types: Record<string, 'info' | 'success' | 'warning' | 'danger'> = {
    pending: 'warning',
    paid: 'success',
    cancelled: 'info',
    expired: 'info',
    refunded: 'danger'
  }
  return types[status] || 'info'
}

async function loadOrders() {
  if (!props.seckill) return

  loading.value = true
  try {
    const res = await getSeckillOrders(props.seckill.id, page.value, pageSize.value)
    orders.value = res.list || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load seckill orders:', error)
    ElMessage.error('加载订单失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.seckill-orders {
  min-height: 300px;
}

.seckill-summary {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  padding: 12px 16px;
  background: #f5f7fa;
  border-radius: 8px;
  margin-bottom: 16px;
}

.summary-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.summary-item .label {
  color: #909399;
  font-size: 13px;
}

.summary-item .value {
  color: #303133;
  font-size: 13px;
}

.summary-item .value.price {
  color: #f56c6c;
  font-weight: 600;
}

.order-id {
  font-family: monospace;
  font-size: 12px;
  color: #606266;
}

.member-info {
  line-height: 1.5;
}

.member-phone {
  font-size: 12px;
  color: #909399;
}

.price {
  color: #f56c6c;
  font-weight: 500;
}

.order-link {
  font-family: monospace;
  font-size: 12px;
  color: #409eff;
  cursor: pointer;
}

.no-order {
  color: #c0c4cc;
}

.pagination-wrapper {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
}
</style>
