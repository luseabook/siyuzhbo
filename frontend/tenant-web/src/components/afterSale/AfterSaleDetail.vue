<template>
  <div class="after-sale-detail">
    <!-- 状态流转 -->
    <div class="status-flow">
      <el-steps :active="currentStep" finish-status="success" align-center>
        <el-step title="提交申请" :description="afterSale.created_at" />
        <el-step 
          :title="getProcessStepTitle()" 
          :description="afterSale.processed_at || '待处理'"
          :status="getProcessStepStatus()"
        />
        <el-step 
          v-if="needReturnStep"
          title="退货" 
          :description="getReturnStepDescription()"
          :status="getReturnStepStatus()"
        />
        <el-step 
          v-if="afterSale.type === 'exchange'"
          title="换货发货" 
          :description="afterSale.exchange_shipped_at || '待发货'"
          :status="getExchangeStepStatus()"
        />
        <el-step 
          :title="getFinalStepTitle()" 
          :description="getFinalStepDescription()"
          :status="getFinalStepStatus()"
        />
      </el-steps>
    </div>

    <!-- 基本信息 -->
    <el-descriptions :column="2" border class="info-section">
      <el-descriptions-item label="售后单号">{{ afterSale.after_sale_no }}</el-descriptions-item>
      <el-descriptions-item label="关联订单">
        <el-link type="primary" @click="viewOrder">{{ afterSale.order_no || afterSale.order_id }}</el-link>
      </el-descriptions-item>
      <el-descriptions-item label="售后类型">
        <el-tag :type="getAfterSaleTypeTagType(afterSale.type)" size="small">
          {{ getAfterSaleTypeLabel(afterSale.type) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="当前状态">
        <el-tag :type="getAfterSaleStatusType(afterSale.status)">
          {{ getAfterSaleStatusLabel(afterSale.status) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="退款金额">
        <span class="amount">¥{{ afterSale.refund_amount?.toFixed(2) }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="申请用户">{{ afterSale.member_name || '-' }}</el-descriptions-item>
      <el-descriptions-item label="申请时间">{{ afterSale.created_at }}</el-descriptions-item>
      <el-descriptions-item label="更新时间">{{ afterSale.updated_at }}</el-descriptions-item>
    </el-descriptions>

    <!-- 商品信息 -->
    <div class="section">
      <h4>商品信息</h4>
      <div class="product-info">
        <el-image
          v-if="afterSale.product_img"
          :src="afterSale.product_img"
          fit="cover"
          class="product-img"
        />
        <div class="product-detail">
          <div class="product-name">{{ afterSale.product_name }}</div>
          <div class="product-spec" v-if="afterSale.sku_spec">规格：{{ afterSale.sku_spec }}</div>
          <div class="product-price">
            单价：¥{{ afterSale.price?.toFixed(2) }} × {{ afterSale.quantity }}
          </div>
        </div>
      </div>
    </div>

    <!-- 申请原因 -->
    <div class="section">
      <h4>申请原因</h4>
      <p class="reason">{{ afterSale.reason }}</p>
      <p v-if="afterSale.description" class="description">{{ afterSale.description }}</p>
    </div>

    <!-- 凭证图片 -->
    <div v-if="afterSale.images && afterSale.images.length > 0" class="section">
      <h4>凭证图片</h4>
      <div class="image-list">
        <el-image
          v-for="(img, index) in afterSale.images"
          :key="index"
          :src="img"
          :preview-src-list="afterSale.images"
          :initial-index="index"
          preview-teleported
          fit="cover"
          class="evidence-image"
        />
      </div>
    </div>

    <!-- 处理信息 -->
    <div v-if="afterSale.processed_at" class="section">
      <h4>处理信息</h4>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="处理人">{{ afterSale.processed_by || '-' }}</el-descriptions-item>
        <el-descriptions-item label="处理时间">{{ afterSale.processed_at }}</el-descriptions-item>
        <el-descriptions-item v-if="afterSale.process_remark" label="处理备注" :span="2">
          {{ afterSale.process_remark }}
        </el-descriptions-item>
        <el-descriptions-item v-if="afterSale.reject_reason" label="拒绝原因" :span="2">
          <span class="reject-reason">{{ afterSale.reject_reason }}</span>
        </el-descriptions-item>
      </el-descriptions>
    </div>

    <!-- 退货信息 -->
    <div v-if="needReturnStep && afterSale.return_address" class="section">
      <h4>退货信息</h4>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="收货人">{{ afterSale.return_contact || '-' }}</el-descriptions-item>
        <el-descriptions-item label="联系电话">{{ afterSale.return_phone || '-' }}</el-descriptions-item>
        <el-descriptions-item label="退货地址" :span="2">{{ afterSale.return_address }}</el-descriptions-item>
        <el-descriptions-item label="退货快递">{{ afterSale.return_express_company || '-' }}</el-descriptions-item>
        <el-descriptions-item label="退货单号">{{ afterSale.return_express_no || '-' }}</el-descriptions-item>
        <el-descriptions-item label="发货时间">{{ afterSale.return_shipped_at || '-' }}</el-descriptions-item>
        <el-descriptions-item label="收货确认时间">{{ afterSale.return_received_at || '-' }}</el-descriptions-item>
      </el-descriptions>
    </div>

    <!-- 换货发货信息 -->
    <div v-if="afterSale.type === 'exchange' && afterSale.exchange_express_no" class="section">
      <h4>换货发货信息</h4>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="快递公司">{{ afterSale.exchange_express_company || '-' }}</el-descriptions-item>
        <el-descriptions-item label="快递单号">{{ afterSale.exchange_express_no || '-' }}</el-descriptions-item>
        <el-descriptions-item label="发货时间">{{ afterSale.exchange_shipped_at || '-' }}</el-descriptions-item>
      </el-descriptions>
    </div>

    <!-- 退款信息 -->
    <div v-if="afterSale.refunded_at" class="section">
      <h4>退款信息</h4>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="退款单号">{{ afterSale.refund_id || '-' }}</el-descriptions-item>
        <el-descriptions-item label="退款时间">{{ afterSale.refunded_at }}</el-descriptions-item>
      </el-descriptions>
    </div>

    <!-- 处理日志 -->
    <div v-if="logs.length > 0" class="section">
      <h4>处理日志</h4>
      <el-timeline>
        <el-timeline-item
          v-for="log in logs"
          :key="log.id"
          :timestamp="log.created_at"
          placement="top"
        >
          <div class="log-content">
            <span class="log-action">{{ log.action }}</span>
            <span class="log-operator">操作人：{{ log.operator }}</span>
            <span v-if="log.remark" class="log-remark">{{ log.remark }}</span>
          </div>
        </el-timeline-item>
      </el-timeline>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  getAfterSaleLogs,
  getAfterSaleStatusLabel,
  getAfterSaleStatusType,
  getAfterSaleTypeLabel,
  getAfterSaleTypeTagType,
  type AfterSale,
  type AfterSaleLog
} from '@/api/afterSale'

const props = defineProps<{
  afterSale: AfterSale
}>()

const router = useRouter()
const logs = ref<AfterSaleLog[]>([])

// Check if return step is needed
const needReturnStep = computed(() => {
  return props.afterSale.type === 'return' || props.afterSale.type === 'exchange'
})

// Calculate current step
const currentStep = computed(() => {
  const status = props.afterSale.status
  const type = props.afterSale.type
  
  if (status === 'pending') return 0
  if (status === 'rejected' || status === 'cancelled') return 1
  if (status === 'processing') return 1
  if (status === 'wait_return') return 2
  if (status === 'returned') {
    return type === 'exchange' ? 3 : 2
  }
  if (status === 'completed') {
    if (type === 'refund') return 2
    if (type === 'return') return 3
    if (type === 'exchange') return 4
  }
  return 0
})

function getProcessStepTitle(): string {
  if (props.afterSale.status === 'rejected') return '已拒绝'
  if (props.afterSale.status === 'cancelled') return '已取消'
  return '商家处理'
}

function getProcessStepStatus(): string {
  if (props.afterSale.status === 'rejected') return 'error'
  if (props.afterSale.status === 'cancelled') return 'error'
  if (props.afterSale.status === 'pending') return 'wait'
  return 'success'
}

function getReturnStepDescription(): string {
  if (props.afterSale.return_received_at) return props.afterSale.return_received_at
  if (props.afterSale.return_shipped_at) return '已发货，待收货'
  if (props.afterSale.status === 'wait_return') return '待用户寄回'
  return '-'
}

function getReturnStepStatus(): string {
  if (props.afterSale.return_received_at) return 'success'
  if (props.afterSale.status === 'wait_return' || props.afterSale.status === 'returned') return 'process'
  if (['rejected', 'cancelled'].includes(props.afterSale.status)) return 'wait'
  return 'wait'
}

function getExchangeStepStatus(): string {
  if (props.afterSale.exchange_shipped_at) return 'success'
  if (props.afterSale.status === 'returned') return 'process'
  return 'wait'
}

function getFinalStepTitle(): string {
  if (props.afterSale.type === 'exchange') return '完成'
  return '退款完成'
}

function getFinalStepDescription(): string {
  if (props.afterSale.status === 'completed') {
    return props.afterSale.refunded_at || props.afterSale.exchange_shipped_at || '已完成'
  }
  return '待完成'
}

function getFinalStepStatus(): string {
  if (props.afterSale.status === 'completed') return 'success'
  return 'wait'
}

function viewOrder() {
  router.push(`/order/detail/${props.afterSale.order_id}`)
}

async function loadLogs() {
  try {
    logs.value = await getAfterSaleLogs(props.afterSale.id)
  } catch (error) {
    console.error('Failed to load logs:', error)
  }
}

onMounted(() => {
  loadLogs()
})
</script>

<style scoped>
.after-sale-detail {
  padding: 10px 0;
}

.status-flow {
  margin-bottom: 30px;
  padding: 20px;
  background: #f5f7fa;
  border-radius: 8px;
}

.info-section {
  margin-bottom: 20px;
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

.product-info {
  display: flex;
  gap: 15px;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 8px;
}

.product-img {
  width: 80px;
  height: 80px;
  border-radius: 4px;
  flex-shrink: 0;
}

.product-detail {
  flex: 1;
}

.product-name {
  font-weight: 500;
  color: #303133;
  margin-bottom: 5px;
}

.product-spec {
  color: #909399;
  font-size: 13px;
  margin-bottom: 5px;
}

.product-price {
  color: #606266;
  font-size: 13px;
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

.reject-reason {
  color: #f56c6c;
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

.log-content {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.log-action {
  font-weight: 500;
  color: #303133;
}

.log-operator {
  color: #909399;
  font-size: 12px;
}

.log-remark {
  color: #606266;
  font-size: 13px;
}
</style>
