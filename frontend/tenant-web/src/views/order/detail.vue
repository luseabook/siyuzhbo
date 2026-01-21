<template>
  <div class="order-detail" v-loading="loading">
    <el-page-header @back="goBack" :title="'返回订单列表'">
      <template #content>
        <span class="page-title">订单详情</span>
        <el-tag :type="getStatusType(order.status)" style="margin-left: 12px">
          {{ getStatusLabel(order.status) }}
        </el-tag>
      </template>
    </el-page-header>

    <div class="detail-content" v-if="order.id">
      <!-- 订单基本信息 -->
      <el-card class="detail-card">
        <template #header>
          <div class="card-header">
            <span>订单信息</span>
            <div class="header-actions">
              <el-button size="small" @click="handlePrint('receipt')">打印订单</el-button>
              <el-button size="small" @click="handlePrint('shipping_label')">打印发货单</el-button>
              <el-button 
                v-if="canPartialRefund" 
                size="small" 
                type="warning" 
                @click="showPartialRefundDialog = true"
              >
                部分退款
              </el-button>
            </div>
          </div>
        </template>
        <el-descriptions :column="3" border>
          <el-descriptions-item label="订单号">{{ order.order_no }}</el-descriptions-item>
          <el-descriptions-item label="订单状态">
            <el-tag :type="getStatusType(order.status)">{{ getStatusLabel(order.status) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="订单来源">{{ getSourceLabel(order.source) }}</el-descriptions-item>
          <el-descriptions-item label="下单时间">{{ order.created_at }}</el-descriptions-item>
          <el-descriptions-item label="支付时间">{{ order.paid_at || '-' }}</el-descriptions-item>
          <el-descriptions-item label="支付方式">{{ order.pay_method || '-' }}</el-descriptions-item>
          <el-descriptions-item label="商品金额">¥{{ order.total_amount?.toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="运费">¥{{ order.freight_amount?.toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="优惠金额">¥{{ order.discount_amount?.toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="实付金额">
            <span class="paid-amount">¥{{ order.paid_amount?.toFixed(2) }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="用户备注" :span="2">{{ order.remark || '-' }}</el-descriptions-item>
        </el-descriptions>
      </el-card>

      <!-- 用户信息 -->
      <el-card class="detail-card">
        <template #header><span>用户信息</span></template>
        <el-descriptions :column="3" border>
          <el-descriptions-item label="用户ID">{{ order.member_id }}</el-descriptions-item>
          <el-descriptions-item label="用户名">{{ order.member_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="手机号">{{ order.member_phone || '-' }}</el-descriptions-item>
        </el-descriptions>
      </el-card>

      <!-- 收货信息 -->
      <el-card class="detail-card">
        <template #header>
          <div class="card-header">
            <span>收货信息</span>
            <el-button 
              v-if="canEditReceiver" 
              size="small" 
              type="primary" 
              link 
              @click="showEditReceiverDialog = true"
            >
              修改地址
            </el-button>
          </div>
        </template>
        <el-descriptions :column="3" border>
          <el-descriptions-item label="收货人">{{ order.receiver_name }}</el-descriptions-item>
          <el-descriptions-item label="联系电话">{{ order.receiver_phone }}</el-descriptions-item>
          <el-descriptions-item label="收货地址">{{ order.receiver_address }}</el-descriptions-item>
        </el-descriptions>
      </el-card>

      <!-- 商品信息 -->
      <el-card class="detail-card">
        <template #header><span>商品信息</span></template>
        <el-table :data="order.items || []" border>
          <el-table-column label="商品" min-width="300">
            <template #default="{ row }">
              <div class="product-info">
                <el-image 
                  v-if="row.product_img" 
                  :src="row.product_img" 
                  fit="cover" 
                  class="product-img"
                />
                <div class="product-detail">
                  <div class="product-name">{{ row.product_name }}</div>
                  <div class="product-spec" v-if="row.sku_spec">规格：{{ row.sku_spec }}</div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="price" label="单价" width="120">
            <template #default="{ row }">¥{{ row.price?.toFixed(2) }}</template>
          </el-table-column>
          <el-table-column prop="quantity" label="数量" width="100" />
          <el-table-column prop="total_amount" label="小计" width="120">
            <template #default="{ row }">¥{{ row.total_amount?.toFixed(2) }}</template>
          </el-table-column>
        </el-table>
      </el-card>

      <!-- 物流信息 -->
      <el-card class="detail-card" v-if="order.status !== 'pending' && order.status !== 'cancelled'">
        <template #header>
          <div class="card-header">
            <span>物流信息</span>
            <el-button 
              v-if="order.status === 'paid' || order.status === 'shipped'" 
              size="small" 
              type="primary" 
              @click="showShipDialog = true"
            >
              {{ order.status === 'shipped' ? '添加包裹' : '发货' }}
            </el-button>
          </div>
        </template>
        <div v-if="shipments.length > 0">
          <div v-for="(shipment, index) in shipments" :key="shipment.id" class="shipment-item">
            <div class="shipment-header">
              <span class="shipment-title">包裹 {{ index + 1 }}</span>
              <span class="shipment-info">{{ shipment.express_company }} - {{ shipment.express_no }}</span>
              <span class="shipment-time">发货时间：{{ shipment.shipped_at }}</span>
            </div>
            <!-- 物流轨迹查询组件 -->
            <div class="logistics-track-wrapper">
              <LogisticsTrack
                :express-code="getExpressCode(shipment.express_company)"
                :express-name="shipment.express_company"
                :tracking-no="shipment.express_no"
                :phone="order.receiver_phone?.slice(-4)"
                :auto-fetch="true"
              />
            </div>
          </div>
        </div>
        <div v-else-if="order.express_no">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="快递公司">{{ order.express_company }}</el-descriptions-item>
            <el-descriptions-item label="运单号">{{ order.express_no }}</el-descriptions-item>
            <el-descriptions-item label="发货时间">{{ order.shipped_at }}</el-descriptions-item>
          </el-descriptions>
        </div>
        <el-empty v-else description="暂未发货" :image-size="60" />
      </el-card>

      <!-- 订单状态流转记录 -->
      <el-card class="detail-card">
        <template #header><span>状态流转记录</span></template>
        <el-timeline v-if="statusLogs.length > 0">
          <el-timeline-item 
            v-for="log in statusLogs" 
            :key="log.id"
            :timestamp="log.created_at"
            placement="top"
          >
            <div class="status-log-item">
              <el-tag :type="getStatusType(log.from_status)" size="small">
                {{ getStatusLabel(log.from_status) }}
              </el-tag>
              <el-icon class="arrow-icon"><ArrowRight /></el-icon>
              <el-tag :type="getStatusType(log.to_status)" size="small">
                {{ getStatusLabel(log.to_status) }}
              </el-tag>
              <span class="log-operator" v-if="log.operator">操作人：{{ log.operator }}</span>
              <span class="log-remark" v-if="log.remark">备注：{{ log.remark }}</span>
            </div>
          </el-timeline-item>
        </el-timeline>
        <el-empty v-else description="暂无状态变更记录" :image-size="60" />
      </el-card>

      <!-- 卖家备注 -->
      <el-card class="detail-card">
        <template #header>
          <div class="card-header">
            <span>卖家备注</span>
            <el-button size="small" type="primary" link @click="showRemarkDialog = true">
              {{ order.seller_remark ? '修改备注' : '添加备注' }}
            </el-button>
          </div>
        </template>
        <div class="seller-remark">{{ order.seller_remark || '暂无备注' }}</div>
      </el-card>
    </div>

    <!-- 修改收货地址弹窗 -->
    <el-dialog v-model="showEditReceiverDialog" title="修改收货地址" width="500px">
      <el-form :model="receiverForm" label-width="80px">
        <el-form-item label="收货人" required>
          <el-input v-model="receiverForm.receiver_name" placeholder="请输入收货人姓名" />
        </el-form-item>
        <el-form-item label="联系电话" required>
          <el-input v-model="receiverForm.receiver_phone" placeholder="请输入联系电话" />
        </el-form-item>
        <el-form-item label="收货地址" required>
          <el-input 
            v-model="receiverForm.receiver_address" 
            type="textarea" 
            :rows="3" 
            placeholder="请输入详细收货地址" 
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditReceiverDialog = false">取消</el-button>
        <el-button type="primary" @click="handleUpdateReceiver" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- 发货弹窗 -->
    <ShipmentForm
      v-model="showShipDialog"
      :order-id="order.id"
      :order-info="order"
      @success="handleShipSuccess"
    />

    <!-- 卖家备注弹窗 -->
    <el-dialog v-model="showRemarkDialog" title="卖家备注" width="500px">
      <el-input 
        v-model="remarkForm.seller_remark" 
        type="textarea" 
        :rows="4" 
        placeholder="请输入卖家备注" 
      />
      <template #footer>
        <el-button @click="showRemarkDialog = false">取消</el-button>
        <el-button type="primary" @click="handleUpdateRemark" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- 打印弹窗 -->
    <OrderPrint
      v-if="order.id"
      v-model="showPrintDialog"
      :orders="[order]"
      :current-order-id="order.id"
    />

    <!-- 部分退款弹窗 -->
    <PartialRefundForm
      v-model="showPartialRefundDialog"
      :order-info="order"
      @success="handlePartialRefundSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowRight } from '@element-plus/icons-vue'
import {
  getOrder,
  getOrderStatusLogs,
  getOrderShipments,
  updateOrderReceiver,
  updateOrderSellerRemark,
  getStatusLabel,
  getStatusType,
  getSourceLabel,
  type Order,
  type OrderStatusLog,
  type OrderShipment
} from '@/api/order'
import { ShipmentForm, OrderPrint, PartialRefundForm } from '@/components/order'
import LogisticsTrack from '@/components/logistics/LogisticsTrack.vue'

const route = useRoute()
const router = useRouter()

// State
const loading = ref(false)
const submitting = ref(false)
const order = ref<Order>({} as Order)
const statusLogs = ref<OrderStatusLog[]>([])
const shipments = ref<OrderShipment[]>([])

// Dialogs
const showEditReceiverDialog = ref(false)
const showShipDialog = ref(false)
const showRemarkDialog = ref(false)
const showPrintDialog = ref(false)
const showPartialRefundDialog = ref(false)
const printType = ref<'receipt' | 'shipping_label'>('receipt')

// Forms
const receiverForm = reactive({
  receiver_name: '',
  receiver_phone: '',
  receiver_address: ''
})



const remarkForm = reactive({
  seller_remark: ''
})

// Computed
const canEditReceiver = computed(() => {
  return order.value.status === 'pending' || order.value.status === 'paid'
})

// 可以部分退款的状态：已支付、已发货、已完成
const canPartialRefund = computed(() => {
  const status = order.value.status
  return status === 'paid' || status === 'shipped' || status === 'completed'
})

// Express company code mapping (common carriers)
const EXPRESS_CODE_MAP: Record<string, string> = {
  '顺丰速运': 'shunfeng',
  '顺丰': 'shunfeng',
  '圆通速递': 'yuantong',
  '圆通': 'yuantong',
  '中通快递': 'zhongtong',
  '中通': 'zhongtong',
  '申通快递': 'shentong',
  '申通': 'shentong',
  '韵达快递': 'yunda',
  '韵达': 'yunda',
  '邮政快递包裹': 'youzhengguonei',
  '邮政': 'youzhengguonei',
  'EMS': 'ems',
  '极兔速递': 'jtexpress',
  '极兔': 'jtexpress',
  '京东快递': 'jd',
  '京东': 'jd',
  '德邦快递': 'debangkuaidi',
  '德邦': 'debangkuaidi',
  '百世快递': 'htky',
  '百世': 'htky',
  '天天快递': 'tiantian',
  '天天': 'tiantian',
  '宅急送': 'zhaijisong',
}

// Get express code from company name
function getExpressCode(companyName: string): string {
  if (!companyName) return ''
  // Try exact match first
  if (EXPRESS_CODE_MAP[companyName]) {
    return EXPRESS_CODE_MAP[companyName]
  }
  // Try partial match
  for (const [name, code] of Object.entries(EXPRESS_CODE_MAP)) {
    if (companyName.includes(name) || name.includes(companyName)) {
      return code
    }
  }
  // Return lowercase name as fallback
  return companyName.toLowerCase().replace(/[^a-z0-9]/g, '')
}

// Methods
function goBack() {
  router.push('/order/list')
}

async function loadOrder() {
  const orderId = route.params.id as string
  if (!orderId) {
    ElMessage.error('订单ID不存在')
    router.push('/order/list')
    return
  }

  loading.value = true
  try {
    const [orderData, logs, shipmentsData] = await Promise.all([
      getOrder(orderId),
      getOrderStatusLogs(orderId).catch(() => []),
      getOrderShipments(orderId).catch(() => [])
    ])
    
    order.value = orderData
    statusLogs.value = logs
    shipments.value = shipmentsData

    // Initialize forms with current data
    receiverForm.receiver_name = orderData.receiver_name
    receiverForm.receiver_phone = orderData.receiver_phone
    receiverForm.receiver_address = orderData.receiver_address
    remarkForm.seller_remark = orderData.seller_remark || ''
  } catch (error) {
    console.error('Failed to load order:', error)
    ElMessage.error('加载订单详情失败')
  } finally {
    loading.value = false
  }
}

async function handleUpdateReceiver() {
  if (!receiverForm.receiver_name || !receiverForm.receiver_phone || !receiverForm.receiver_address) {
    ElMessage.warning('请填写完整的收货信息')
    return
  }

  submitting.value = true
  try {
    await updateOrderReceiver(order.value.id, receiverForm)
    ElMessage.success('收货地址修改成功')
    showEditReceiverDialog.value = false
    await loadOrder()
  } catch (error) {
    console.error('Failed to update receiver:', error)
  } finally {
    submitting.value = false
  }
}

async function handleShipSuccess() {
  await loadOrder()
}

async function handleUpdateRemark() {
  submitting.value = true
  try {
    await updateOrderSellerRemark(order.value.id, remarkForm)
    ElMessage.success('备注更新成功')
    showRemarkDialog.value = false
    await loadOrder()
  } catch (error) {
    console.error('Failed to update remark:', error)
  } finally {
    submitting.value = false
  }
}

function handlePrint(type: 'receipt' | 'shipping_label') {
  printType.value = type
  showPrintDialog.value = true
}

function handlePartialRefundSuccess() {
  loadOrder()
  ElMessage.success('退款成功')
}

// Lifecycle
onMounted(() => {
  loadOrder()
})
</script>

<style scoped>
.order-detail {
  padding: 20px;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
}

.detail-content {
  margin-top: 20px;
}

.detail-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.paid-amount {
  color: #f56c6c;
  font-weight: bold;
  font-size: 16px;
}

.product-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.product-img {
  width: 60px;
  height: 60px;
  border-radius: 4px;
  flex-shrink: 0;
}

.product-detail {
  flex: 1;
}

.product-name {
  font-weight: 500;
  margin-bottom: 4px;
}

.product-spec {
  color: #909399;
  font-size: 12px;
}

.shipment-item {
  margin-bottom: 20px;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 4px;
}

.shipment-header {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-bottom: 15px;
}

.shipment-title {
  font-weight: 600;
}

.shipment-info {
  color: #409eff;
}

.shipment-time {
  color: #909399;
  font-size: 12px;
}

.logistics-track-wrapper {
  padding-left: 20px;
  margin-top: 10px;
}

.status-log-item {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.arrow-icon {
  color: #909399;
}

.log-operator {
  color: #606266;
  font-size: 12px;
  margin-left: 10px;
}

.log-remark {
  color: #909399;
  font-size: 12px;
}

.seller-remark {
  color: #606266;
  line-height: 1.6;
}
</style>
