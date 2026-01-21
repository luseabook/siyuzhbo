<template>
  <div class="refund-detail">
    <!-- 基本信息 -->
    <el-descriptions :column="2" border>
      <el-descriptions-item label="退款单号">{{ refund.refund_no }}</el-descriptions-item>
      <el-descriptions-item label="关联订单">
        <el-link type="primary" @click="viewOrder">{{ refund.order_no || refund.order_id }}</el-link>
      </el-descriptions-item>
      <el-descriptions-item label="退款类型">
        <el-tag :type="refund.type === 'return' ? 'warning' : 'info'" size="small">
          {{ getRefundTypeLabel(refund.type) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="退款状态">
        <el-tag :type="getRefundStatusType(refund.status)">
          {{ getRefundStatusLabel(refund.status) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="退款金额">
        <span class="amount">¥{{ refund.amount?.toFixed(2) }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="申请用户">{{ refund.member_name || '-' }}</el-descriptions-item>
      <el-descriptions-item label="申请时间">{{ refund.created_at }}</el-descriptions-item>
      <el-descriptions-item label="更新时间">{{ refund.updated_at }}</el-descriptions-item>
    </el-descriptions>

    <!-- 退款原因 -->
    <div class="section">
      <h4>退款原因</h4>
      <p class="reason">{{ refund.reason }}</p>
      <p v-if="refund.description" class="description">{{ refund.description }}</p>
    </div>

    <!-- 凭证图片 -->
    <div v-if="refund.images && refund.images.length > 0" class="section">
      <h4>凭证图片</h4>
      <div class="image-list">
        <el-image
          v-for="(img, index) in refund.images"
          :key="index"
          :src="img"
          :preview-src-list="refund.images"
          :initial-index="index"
          preview-teleported
          fit="cover"
          class="evidence-image"
        />
      </div>
    </div>

    <!-- 审核信息 -->
    <div v-if="refund.reviewed_at" class="section">
      <h4>审核信息</h4>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="审核人">{{ refund.reviewed_by || '-' }}</el-descriptions-item>
        <el-descriptions-item label="审核时间">{{ refund.reviewed_at }}</el-descriptions-item>
        <el-descriptions-item v-if="refund.reject_reason" label="拒绝原因" :span="2">
          {{ refund.reject_reason }}
        </el-descriptions-item>
      </el-descriptions>
    </div>

    <!-- 退货信息（退货退款类型） -->
    <div v-if="refund.type === 'return'" class="section">
      <h4>退货信息</h4>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="退货地址" :span="2">
          {{ refund.return_address || '待提供' }}
        </el-descriptions-item>
        <el-descriptions-item label="退货快递单号">
          {{ refund.return_express_no || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="收货确认时间">
          {{ refund.return_received_at || '-' }}
        </el-descriptions-item>
      </el-descriptions>
    </div>

    <!-- 退款执行信息 -->
    <div v-if="refund.refunded_at" class="section">
      <h4>退款执行</h4>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="退款交易号">
          {{ refund.refund_transaction_id || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="退款时间">{{ refund.refunded_at }}</el-descriptions-item>
        <el-descriptions-item label="佣金回滚">
          <el-tag :type="refund.commission_rolled_back ? 'success' : 'info'" size="small">
            {{ refund.commission_rolled_back ? '已回滚' : '未回滚' }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>
    </div>

    <!-- 退款商品 -->
    <div v-if="refund.items && refund.items.length > 0" class="section">
      <h4>退款商品</h4>
      <el-table :data="refund.items" border size="small">
        <el-table-column prop="product_name" label="商品名称" min-width="150" />
        <el-table-column prop="sku_spec" label="规格" width="120">
          <template #default="{ row }">{{ row.sku_spec || '-' }}</template>
        </el-table-column>
        <el-table-column prop="price" label="单价" width="100">
          <template #default="{ row }">¥{{ row.price?.toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="quantity" label="数量" width="80" />
        <el-table-column prop="refund_amount" label="退款金额" width="100">
          <template #default="{ row }">
            <span class="amount">¥{{ row.refund_amount?.toFixed(2) }}</span>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import {
  getRefundStatusLabel,
  getRefundStatusType,
  getRefundTypeLabel,
  type Refund
} from '@/api/refund'

const props = defineProps<{
  refund: Refund
}>()

const router = useRouter()

function viewOrder() {
  router.push(`/order/detail/${props.refund.order_id}`)
}
</script>

<style scoped>
.refund-detail {
  padding: 10px 0;
}

.section {
  margin-top: 20px;
}

.section h4 {
  margin-bottom: 10px;
  color: #303133;
  font-size: 14px;
  font-weight: 500;
}

.reason {
  color: #606266;
  margin: 0;
}

.description {
  color: #909399;
  font-size: 13px;
  margin: 5px 0 0;
}

.amount {
  color: #f56c6c;
  font-weight: 500;
}

.image-list {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.evidence-image {
  width: 80px;
  height: 80px;
  border-radius: 4px;
  cursor: pointer;
}
</style>
