<template>
  <el-card class="order-refund-card">
    <template #header>
      <div class="card-header">
        <span>关联订单</span>
        <el-tag v-if="orders.length > 0" size="small" type="info">
          {{ orders.length }} 个订单
        </el-tag>
      </div>
    </template>

    <div v-if="orders.length === 0" class="empty-orders">
      <el-empty description="暂无关联订单" :image-size="60" />
    </div>

    <div v-else class="order-list">
      <div
        v-for="order in orders"
        :key="order.transaction_id || order.out_trade_no"
        class="order-item"
      >
        <div class="order-info">
          <div class="order-row">
            <span class="label">订单号:</span>
            <span class="value order-no">{{ order.out_trade_no || '-' }}</span>
          </div>
          <div class="order-row">
            <span class="label">交易号:</span>
            <span class="value">{{ order.transaction_id || '-' }}</span>
          </div>
          <div v-if="order.order_amount" class="order-row">
            <span class="label">金额:</span>
            <span class="value amount">¥{{ formatAmount(order.order_amount) }}</span>
          </div>
          <div v-if="order.order_status" class="order-row">
            <span class="label">状态:</span>
            <el-tag size="small" :type="getOrderStatusType(order.order_status)">
              {{ getOrderStatusText(order.order_status) }}
            </el-tag>
          </div>
        </div>

        <div class="order-actions">
          <!-- 退款按钮 -->
          <!-- Property 12: Refund Button State -->
          <!-- *For any* order in a complaint detail, if the order's refund_status is 'completed' or 'processing', -->
          <!-- the refund action SHALL be disabled. -->
          <el-button
            v-if="canRefund(order)"
            type="primary"
            size="small"
            :loading="refundingOrderId === order.order_id"
            @click="handleRefund(order)"
          >
            <el-icon><Money /></el-icon>
            发起退款
          </el-button>

          <!-- 退款状态显示 -->
          <div v-else class="refund-status">
            <el-tag :type="getRefundStatusType(order.refund_status)" size="small">
              {{ getRefundStatusText(order.refund_status) }}
            </el-tag>
          </div>
        </div>
      </div>
    </div>
  </el-card>
</template>

<script setup lang="ts">
/**
 * 订单退款卡片组件
 * 
 * 功能：
 * - 展示投诉关联的订单列表
 * - 显示订单基本信息
 * - 提供退款操作按钮
 * - 显示退款状态
 * 
 * Requirements: 12.1, 12.5, 15.5
 */

import { ref } from 'vue'
import { Money } from '@element-plus/icons-vue'
import { ElMessageBox } from 'element-plus'
import type { ComplaintOrder } from '@/api/complaint'
import { canRefund as checkCanRefund, getRefundStatusLabel } from '@/api/complaint'

interface Props {
  orders: ComplaintOrder[]
}

defineProps<Props>()

const emit = defineEmits<{
  (e: 'refund', order: ComplaintOrder): void
}>()

const refundingOrderId = ref<string | null>(null)

// 格式化金额
function formatAmount(amount: number): string {
  return amount.toFixed(2)
}

// 检查是否可以退款
// Property 12: Refund Button State
function canRefund(order: ComplaintOrder): boolean {
  return checkCanRefund(order)
}

// 获取订单状态类型
function getOrderStatusType(status: string): 'success' | 'warning' | 'danger' | 'info' {
  const statusMap: Record<string, 'success' | 'warning' | 'danger' | 'info'> = {
    paid: 'success',
    pending: 'warning',
    cancelled: 'danger',
    completed: 'success',
    shipped: 'info'
  }
  return statusMap[status] || 'info'
}

// 获取订单状态文本
function getOrderStatusText(status: string): string {
  const statusMap: Record<string, string> = {
    pending: '待支付',
    paid: '已支付',
    shipped: '已发货',
    completed: '已完成',
    cancelled: '已取消'
  }
  return statusMap[status] || status
}

// 获取退款状态类型
function getRefundStatusType(status?: string): 'success' | 'warning' | 'danger' | 'info' {
  if (!status) return 'info'
  const statusMap: Record<string, 'success' | 'warning' | 'danger' | 'info'> = {
    pending: 'warning',
    processing: 'warning',
    completed: 'success',
    failed: 'danger',
    cancelled: 'info'
  }
  return statusMap[status] || 'info'
}

// 获取退款状态文本
function getRefundStatusText(status?: string): string {
  return getRefundStatusLabel(status)
}

// 处理退款
async function handleRefund(order: ComplaintOrder) {
  try {
    await ElMessageBox.confirm(
      `确定要为订单 ${order.out_trade_no} 发起退款吗？`,
      '发起退款',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    refundingOrderId.value = order.order_id || null
    emit('refund', order)
  } catch {
    // 用户取消
  }
}

// 重置退款状态
function resetRefundingState() {
  refundingOrderId.value = null
}

// 暴露方法
defineExpose({
  resetRefundingState
})
</script>

<style scoped lang="scss">
.order-refund-card {
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}

.empty-orders {
  padding: 20px;
}

.order-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.order-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  background: #f5f7fa;
  border-radius: 4px;
  border: 1px solid #e4e7ed;

  &:hover {
    border-color: #c0c4cc;
  }
}

.order-info {
  flex: 1;

  .order-row {
    display: flex;
    align-items: center;
    margin-bottom: 4px;

    &:last-child {
      margin-bottom: 0;
    }

    .label {
      color: #909399;
      font-size: 13px;
      width: 60px;
      flex-shrink: 0;
    }

    .value {
      color: #606266;
      font-size: 13px;

      &.order-no {
        font-family: monospace;
        font-weight: 500;
      }

      &.amount {
        color: #f56c6c;
        font-weight: 600;
      }
    }
  }
}

.order-actions {
  margin-left: 16px;
  flex-shrink: 0;
}

.refund-status {
  display: flex;
  align-items: center;
}
</style>
