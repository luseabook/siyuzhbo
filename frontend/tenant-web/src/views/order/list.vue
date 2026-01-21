<template>
  <div class="order-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>订单列表</span>
            <el-button type="primary" size="small" @click="showBatchShipDialog = true" style="margin-left: 15px">
              批量发货
            </el-button>
            <el-button size="small" @click="showExportDialog = true" style="margin-left: 10px">
              <el-icon><Download /></el-icon>
              导出Excel
            </el-button>
            <el-button size="small" @click="handleBatchPrint" :disabled="selectedOrders.length === 0" style="margin-left: 10px">
              <el-icon><Printer /></el-icon>
              批量打印 {{ selectedOrders.length > 0 ? `(${selectedOrders.length})` : '' }}
            </el-button>
            <el-tooltip placement="bottom" effect="light">
              <template #content>
                <div class="help-content">
                  <p><strong>拆单发货说明：</strong></p>
                  <p>• 待发货订单点击「发货」进行首次发货</p>
                  <p>• 已发货订单点击「添加包裹」可拆单添加多个快递单号</p>
                  <p>• 订单详情页可查看所有包裹的物流信息</p>
                </div>
              </template>
              <el-icon class="help-icon"><QuestionFilled /></el-icon>
            </el-tooltip>
          </div>
          <div class="header-stats" v-if="statistics">
            <el-tag type="warning" class="stat-tag" @click="filterByStatus('pending')">待支付: {{ statistics.pending }}</el-tag>
            <el-tag type="primary" class="stat-tag" @click="filterByStatus('paid')">待发货: {{ statistics.paid }}</el-tag>
            <el-tag type="info" class="stat-tag" @click="filterByStatus('shipped')">已发货: {{ statistics.shipped }}</el-tag>
            <el-tag type="success" class="stat-tag" @click="filterByStatus('completed')">已完成: {{ statistics.completed }}</el-tag>
            <el-tag class="stat-tag" @click="filterByStatus(undefined)">全部: {{ statistics.total }}</el-tag>
          </div>
        </div>
      </template>
      
      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <!-- 第一行：关键词搜索 -->
        <el-form-item label="关键词搜索" class="keyword-search">
          <el-input
            v-model="keyword"
            placeholder="订单号/收货人/手机号/会员名"
            clearable
            style="width: 280px"
            @keyup.enter="handleKeywordSearch"
            @clear="handleKeywordClear"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </el-form-item>
        
        <el-form-item label="订单状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option v-for="s in statusOptions" :key="s.value" :label="s.label" :value="s.value" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="订单来源">
          <el-select v-model="filter.source" clearable placeholder="全部来源" @change="search" style="width: 120px">
            <el-option v-for="s in sourceOptions" :key="s.value" :label="s.label" :value="s.value" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="下单时间">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 240px"
            :shortcuts="dateShortcuts"
            @change="handleDateChange"
          />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="search">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="resetFilter">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
          <el-button link type="primary" @click="showAdvancedFilter = !showAdvancedFilter">
            {{ showAdvancedFilter ? '收起' : '高级筛选' }}
            <el-icon><ArrowDown v-if="!showAdvancedFilter" /><ArrowUp v-else /></el-icon>
          </el-button>
        </el-form-item>
      </el-form>
      
      <!-- 高级筛选 -->
      <el-collapse-transition>
        <el-form v-show="showAdvancedFilter" :inline="true" :model="filter" class="advanced-filter">
          <el-form-item label="订单号">
            <el-input v-model="filter.order_no" placeholder="精确订单号" clearable style="width: 180px" @keyup.enter="search" />
          </el-form-item>
          <el-form-item label="商品名称">
            <el-input v-model="filter.product_name" placeholder="商品名称" clearable style="width: 160px" @keyup.enter="search" />
          </el-form-item>
          <el-form-item label="商品ID">
            <el-input v-model="filter.product_id" placeholder="商品ID" clearable style="width: 200px" @keyup.enter="search" />
          </el-form-item>
          <el-form-item label="收货人">
            <el-input v-model="filter.receiver_name" placeholder="收货人姓名" clearable style="width: 120px" @keyup.enter="search" />
          </el-form-item>
          <el-form-item label="收货电话">
            <el-input v-model="filter.receiver_phone" placeholder="收货人电话" clearable style="width: 140px" @keyup.enter="search" />
          </el-form-item>
          <el-form-item label="会员名">
            <el-input v-model="filter.member_name" placeholder="会员名称" clearable style="width: 120px" @keyup.enter="search" />
          </el-form-item>
          <el-form-item label="金额范围">
            <el-input-number v-model="filter.min_amount" :min="0" :precision="2" placeholder="最小" controls-position="right" style="width: 100px" />
            <span style="margin: 0 5px">-</span>
            <el-input-number v-model="filter.max_amount" :min="0" :precision="2" placeholder="最大" controls-position="right" style="width: 100px" />
          </el-form-item>
        </el-form>
      </el-collapse-transition>
      <el-table :data="orders" v-loading="loading" border @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="55" />
        <el-table-column prop="order_no" label="订单号" width="180" />
        <el-table-column label="商品信息" min-width="200">
          <template #default="{ row }">
            <div v-if="row.items && row.items.length > 0" class="product-info">
              <div v-for="(item, index) in row.items.slice(0, 2)" :key="item.id" class="product-item">
                <el-image 
                  v-if="item.product_img" 
                  :src="item.product_img" 
                  fit="cover" 
                  style="width: 40px; height: 40px; border-radius: 4px; margin-right: 8px; flex-shrink: 0;"
                />
                <div class="product-detail">
                  <div class="product-name" :title="item.product_name">{{ item.product_name }}</div>
                  <div class="text-muted">{{ item.sku_spec || '' }} x{{ item.quantity }}</div>
                </div>
              </div>
              <div v-if="row.items.length > 2" class="text-muted">等{{ row.items.length }}件商品</div>
            </div>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="用户" width="130">
          <template #default="{ row }">
            <div>{{ row.member_name || '-' }}</div>
            <div class="text-muted">{{ row.member_phone || '' }}</div>
          </template>
        </el-table-column>
        <el-table-column label="收货人" width="130">
          <template #default="{ row }">
            <div>{{ row.receiver_name }}</div>
            <div class="text-muted">{{ row.receiver_phone }}</div>
          </template>
        </el-table-column>
        <el-table-column prop="paid_amount" label="实付金额" width="100">
          <template #default="{ row }">¥{{ row.paid_amount?.toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ getStatusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="source" label="来源" width="80">
          <template #default="{ row }">{{ getSourceLabel(row.source) }}</template>
        </el-table-column>
        <el-table-column label="物流信息" width="180">
          <template #default="{ row }">
            <div v-if="row.status === 'shipped' || row.status === 'completed'">
              <div v-if="row.express_company && row.express_no">
                <div class="express-info">{{ row.express_company }}</div>
                <div class="text-muted express-no" :title="row.express_no">{{ row.express_no }}</div>
              </div>
              <span v-else class="text-muted">无物流</span>
            </div>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="下单时间" width="180" />
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="viewOrder(row)">详情</el-button>
            <el-button size="small" link type="primary" v-if="row.status === 'paid'" @click="handleShip(row)">发货</el-button>
            <el-button size="small" link type="primary" v-if="row.status === 'shipped'" @click="handleShip(row)">添加包裹</el-button>
            <el-button size="small" link type="primary" @click="handlePrintSingle(row)">打印</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadOrders"
          @current-change="loadOrders"
        />
      </div>
    </el-card>

    <!-- 发货弹窗 -->
    <ShipmentForm
      v-model="showShipDialog"
      :order-id="currentOrder?.id"
      :order-info="currentOrder"
      @success="handleShipSuccess"
    />

    <!-- 批量发货弹窗 -->
    <BatchShipment
      v-model="showBatchShipDialog"
      @success="handleBatchShipSuccess"
    />

    <!-- 导出弹窗 -->
    <OrderExport
      v-model="showExportDialog"
      :current-filter="filter"
      :selected-orders="selectedOrders"
    />

    <!-- 打印弹窗 -->
    <OrderPrint
      v-model="showPrintDialog"
      :orders="printOrders"
      :current-order-id="currentPrintOrderId"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  getOrderList,
  getOrderStatistics,
  getStatusLabel,
  getStatusType,
  getSourceLabel,
  type Order,
  type OrderFilter,
  type OrderStatistics,
  type OrderStatus
} from '@/api/order'
import { Download, Printer, Search, Refresh, ArrowDown, ArrowUp, QuestionFilled } from '@element-plus/icons-vue'
import { ShipmentForm, BatchShipment, OrderExport, OrderPrint } from '@/components/order'

const router = useRouter()

// State
const orders = ref<Order[]>([])
const loading = ref(false)
const total = ref(0)
const statistics = ref<OrderStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const showShipDialog = ref(false)
const showBatchShipDialog = ref(false)
const showExportDialog = ref(false)
const showPrintDialog = ref(false)
const currentOrder = ref<Order | null>(null)
const selectedOrders = ref<Order[]>([])
const printOrders = ref<Order[]>([])
const currentPrintOrderId = ref('')
const showAdvancedFilter = ref(false)
const keyword = ref('')

const filter = reactive<OrderFilter>({
  status: undefined,
  order_no: '',
  receiver_name: '',
  receiver_phone: '',
  member_name: '',
  product_name: '',
  product_id: '',
  source: undefined,
  start_date: '',
  end_date: '',
  min_amount: undefined,
  max_amount: undefined,
  page: 1,
  per_page: 10
})

const statusOptions = [
  { value: 'pending', label: '待支付' },
  { value: 'paid', label: '待发货' },
  { value: 'shipped', label: '已发货' },
  { value: 'completed', label: '已完成' },
  { value: 'cancelled', label: '已取消' },
  { value: 'refunding', label: '退款中' },
  { value: 'refunded', label: '已退款' }
]

const sourceOptions = [
  { value: 'live', label: '直播间' },
  { value: 'shop', label: '商城' },
  { value: 'share', label: '分享链接' }
]

// Date shortcuts for quick selection
const dateShortcuts = [
  {
    text: '今天',
    value: () => {
      const today = new Date()
      return [today, today]
    }
  },
  {
    text: '昨天',
    value: () => {
      const yesterday = new Date()
      yesterday.setDate(yesterday.getDate() - 1)
      return [yesterday, yesterday]
    }
  },
  {
    text: '最近7天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 6)
      return [start, end]
    }
  },
  {
    text: '最近30天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 29)
      return [start, end]
    }
  },
  {
    text: '本月',
    value: () => {
      const end = new Date()
      const start = new Date(end.getFullYear(), end.getMonth(), 1)
      return [start, end]
    }
  },
  {
    text: '上月',
    value: () => {
      const now = new Date()
      const start = new Date(now.getFullYear(), now.getMonth() - 1, 1)
      const end = new Date(now.getFullYear(), now.getMonth(), 0)
      return [start, end]
    }
  }
]

// Build filter params, excluding empty values
function buildFilterParams(): OrderFilter {
  const params: OrderFilter = {
    page: filter.page,
    per_page: filter.per_page
  }
  
  if (filter.status) params.status = filter.status
  if (filter.order_no) params.order_no = filter.order_no
  if (filter.receiver_name) params.receiver_name = filter.receiver_name
  if (filter.receiver_phone) params.receiver_phone = filter.receiver_phone
  if (filter.member_name) params.member_name = filter.member_name
  if (filter.product_name) params.product_name = filter.product_name
  if (filter.product_id) params.product_id = filter.product_id
  if (filter.source) params.source = filter.source
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date
  if (filter.min_amount !== undefined && filter.min_amount !== null) params.min_amount = filter.min_amount
  if (filter.max_amount !== undefined && filter.max_amount !== null) params.max_amount = filter.max_amount
  
  return params
}

// Methods
async function loadOrders() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getOrderList(params)
    orders.value = res.data || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load orders:', error)
    ElMessage.error('加载订单列表失败')
  } finally {
    loading.value = false
  }
}

async function loadStatistics() {
  try {
    statistics.value = await getOrderStatistics()
  } catch (error) {
    console.error('Failed to load statistics:', error)
  }
}

function handleDateChange(val: [string, string] | null) {
  if (val) {
    filter.start_date = val[0]
    filter.end_date = val[1]
  } else {
    filter.start_date = ''
    filter.end_date = ''
  }
  search()
}

// Handle keyword search - search across multiple fields
function handleKeywordSearch() {
  if (!keyword.value.trim()) {
    // Clear all keyword-related filters
    filter.order_no = ''
    filter.receiver_name = ''
    filter.receiver_phone = ''
    filter.member_name = ''
    search()
    return
  }
  
  const kw = keyword.value.trim()
  
  // Detect keyword type and set appropriate filter
  // Phone number pattern (11 digits starting with 1)
  if (/^1\d{10}$/.test(kw)) {
    filter.order_no = ''
    filter.receiver_name = ''
    filter.receiver_phone = kw
    filter.member_name = ''
  }
  // Order number pattern (typically starts with specific prefix or is numeric)
  else if (/^\d{10,}$/.test(kw) || /^[A-Z]{2,}\d+/.test(kw.toUpperCase())) {
    filter.order_no = kw
    filter.receiver_name = ''
    filter.receiver_phone = ''
    filter.member_name = ''
  }
  // Default: search by receiver name or member name
  else {
    filter.order_no = kw
    filter.receiver_name = kw
    filter.receiver_phone = ''
    filter.member_name = kw
  }
  
  search()
}

function handleKeywordClear() {
  keyword.value = ''
  filter.order_no = ''
  filter.receiver_name = ''
  filter.receiver_phone = ''
  filter.member_name = ''
  search()
}

// Filter by status from statistics tags
function filterByStatus(status: OrderStatus | undefined) {
  filter.status = status
  search()
}

function search() {
  filter.page = 1
  loadOrders()
}

function resetFilter() {
  filter.status = undefined
  filter.order_no = ''
  filter.receiver_name = ''
  filter.receiver_phone = ''
  filter.member_name = ''
  filter.product_name = ''
  filter.product_id = ''
  filter.source = undefined
  filter.start_date = ''
  filter.end_date = ''
  filter.min_amount = undefined
  filter.max_amount = undefined
  filter.page = 1
  dateRange.value = null
  keyword.value = ''
  loadOrders()
}

function viewOrder(order: Order) {
  router.push(`/order/detail/${order.id}`)
}

function handleShip(order: Order) {
  currentOrder.value = order
  showShipDialog.value = true
}

function handleShipSuccess() {
  loadOrders()
  loadStatistics()
}

function handleBatchShipSuccess() {
  loadOrders()
  loadStatistics()
}

function handleSelectionChange(selection: Order[]) {
  selectedOrders.value = selection
}

function handleBatchPrint() {
  if (selectedOrders.value.length === 0) {
    return
  }
  printOrders.value = selectedOrders.value
  currentPrintOrderId.value = ''
  showPrintDialog.value = true
}

function handlePrintSingle(order: Order) {
  printOrders.value = [order]
  currentPrintOrderId.value = order.id
  showPrintDialog.value = true
}

// Lifecycle
onMounted(() => {
  loadOrders()
  loadStatistics()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.header-left {
  display: flex;
  align-items: center;
}

.header-stats {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.stat-tag {
  cursor: pointer;
  transition: transform 0.2s;
}

.stat-tag:hover {
  transform: scale(1.05);
}

.filter-form {
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.keyword-search {
  margin-right: 20px;
}

.advanced-filter {
  background-color: #f5f7fa;
  padding: 15px;
  border-radius: 4px;
  margin-bottom: 15px;
}

.text-muted {
  color: #909399;
  font-size: 12px;
}

.product-info {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.product-item {
  display: flex;
  align-items: center;
}

.product-detail {
  flex: 1;
  min-width: 0;
}

.product-name {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 140px;
}

.express-info {
  font-size: 13px;
  color: #409eff;
}

.express-no {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 150px;
}

.help-icon {
  margin-left: 10px;
  font-size: 18px;
  color: #909399;
  cursor: pointer;
  transition: color 0.2s;
}

.help-icon:hover {
  color: #409eff;
}

.help-content {
  line-height: 1.8;
  font-size: 13px;
}

.help-content p {
  margin: 4px 0;
}

.help-content strong {
  color: #303133;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* Responsive adjustments */
@media (max-width: 1200px) {
  .header-stats {
    margin-top: 10px;
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
