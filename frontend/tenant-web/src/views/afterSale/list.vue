<template>
  <div class="after-sale-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>售后管理</span>
          </div>
          <div class="header-stats" v-if="statistics">
            <el-tag type="warning" class="stat-tag" @click="filterByStatus('pending')">
              待处理: {{ statistics.pending_count }}
            </el-tag>
            <el-tag type="primary" class="stat-tag" @click="filterByStatus('processing')">
              处理中: {{ statistics.processing_count }}
            </el-tag>
            <el-tag type="success" class="stat-tag" @click="filterByStatus('completed')">
              已完成: {{ statistics.completed_count }}
            </el-tag>
            <el-tag type="danger" class="stat-tag" @click="filterByStatus('rejected')">
              已拒绝: {{ statistics.rejected_count }}
            </el-tag>
            <el-tag class="stat-tag" @click="filterByStatus(undefined)">
              全部: {{ statistics.total_count }}
            </el-tag>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="售后状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option v-for="s in statusOptions" :key="s.value" :label="s.label" :value="s.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="售后类型">
          <el-select v-model="filter.type" clearable placeholder="全部类型" @change="search" style="width: 120px">
            <el-option v-for="t in typeOptions" :key="t.value" :label="t.label" :value="t.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="售后单号">
          <el-input
            v-model="filter.after_sale_no"
            placeholder="售后单号"
            clearable
            style="width: 180px"
            @keyup.enter="search"
          />
        </el-form-item>

        <el-form-item label="订单号">
          <el-input
            v-model="filter.order_no"
            placeholder="关联订单号"
            clearable
            style="width: 180px"
            @keyup.enter="search"
          />
        </el-form-item>

        <el-form-item label="申请时间">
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
        </el-form-item>
      </el-form>

      <!-- 售后列表表格 -->
      <el-table :data="afterSales" v-loading="loading" border>
        <el-table-column prop="after_sale_no" label="售后单号" width="180" />
        <el-table-column prop="order_no" label="订单号" width="180">
          <template #default="{ row }">
            <el-link type="primary" @click="viewOrder(row.order_id)">{{ row.order_no || '-' }}</el-link>
          </template>
        </el-table-column>
        <el-table-column label="商品" min-width="200">
          <template #default="{ row }">
            <div class="product-cell">
              <el-image
                v-if="row.product_img"
                :src="row.product_img"
                fit="cover"
                class="product-img"
              />
              <div class="product-info">
                <div class="product-name">{{ row.product_name }}</div>
                <div class="product-spec" v-if="row.sku_spec">{{ row.sku_spec }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="type" label="售后类型" width="100">
          <template #default="{ row }">
            <el-tag :type="getAfterSaleTypeTagType(row.type)" size="small">
              {{ getAfterSaleTypeLabel(row.type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="refund_amount" label="退款金额" width="100">
          <template #default="{ row }">
            <span class="amount">¥{{ row.refund_amount?.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="申请原因" width="150" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tooltip :content="getAfterSaleStatusDescription(row.status)" placement="top">
              <el-tag :type="getAfterSaleStatusType(row.status)">
                {{ getAfterSaleStatusLabel(row.status) }}
              </el-tag>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间" width="180" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="viewDetail(row)">详情</el-button>
            <el-button
              v-if="row.status === 'pending'"
              size="small"
              link
              type="success"
              @click="handleProcess(row)"
            >
              处理
            </el-button>
            <el-button
              v-if="row.status === 'returned'"
              size="small"
              link
              type="warning"
              @click="handleConfirmReturn(row)"
            >
              确认收货
            </el-button>
            <el-button
              v-if="row.status === 'returned' && row.type === 'exchange'"
              size="small"
              link
              type="primary"
              @click="handleShipExchange(row)"
            >
              换货发货
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadAfterSales"
          @current-change="loadAfterSales"
        />
      </div>
    </el-card>

    <!-- 售后详情弹窗 -->
    <el-dialog v-model="showDetailDialog" title="售后详情" width="800px" destroy-on-close>
      <AfterSaleDetail v-if="currentAfterSale" :after-sale="currentAfterSale" />
    </el-dialog>

    <!-- 处理弹窗 -->
    <el-dialog v-model="showProcessDialog" title="售后处理" width="600px" destroy-on-close>
      <AfterSaleProcessForm
        v-if="currentAfterSale"
        :after-sale="currentAfterSale"
        @success="handleProcessSuccess"
        @cancel="showProcessDialog = false"
      />
    </el-dialog>

    <!-- 确认收货弹窗 -->
    <el-dialog v-model="showConfirmReturnDialog" title="确认收货" width="600px" destroy-on-close>
      <ConfirmReturnForm
        v-if="currentAfterSale"
        :after-sale="currentAfterSale"
        @success="handleConfirmReturnSuccess"
        @cancel="showConfirmReturnDialog = false"
      />
    </el-dialog>

    <!-- 换货发货弹窗 -->
    <el-dialog v-model="showShipExchangeDialog" title="换货发货" width="600px" destroy-on-close>
      <ExchangeShipmentForm
        v-if="currentAfterSale"
        :after-sale="currentAfterSale"
        @success="handleShipExchangeSuccess"
        @cancel="showShipExchangeDialog = false"
      />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search, Refresh } from '@element-plus/icons-vue'
import {
  getAfterSaleList,
  getAfterSaleStatistics,
  getAfterSaleStatusLabel,
  getAfterSaleStatusType,
  getAfterSaleStatusDescription,
  getAfterSaleTypeLabel,
  getAfterSaleTypeTagType,
  type AfterSale,
  type AfterSaleFilter,
  type AfterSaleStatistics,
  type AfterSaleStatus
} from '@/api/afterSale'
import AfterSaleDetail from '@/components/afterSale/AfterSaleDetail.vue'
import AfterSaleProcessForm from '@/components/afterSale/AfterSaleProcessForm.vue'
import ConfirmReturnForm from '@/components/afterSale/ConfirmReturnForm.vue'
import ExchangeShipmentForm from '@/components/afterSale/ExchangeShipmentForm.vue'

const router = useRouter()

// State
const afterSales = ref<AfterSale[]>([])
const loading = ref(false)
const total = ref(0)
const statistics = ref<AfterSaleStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const showDetailDialog = ref(false)
const showProcessDialog = ref(false)
const showConfirmReturnDialog = ref(false)
const showShipExchangeDialog = ref(false)
const currentAfterSale = ref<AfterSale | null>(null)

const filter = reactive<AfterSaleFilter>({
  status: undefined,
  type: undefined,
  after_sale_no: '',
  order_no: '',
  start_date: '',
  end_date: '',
  page: 1,
  per_page: 10
})

const statusOptions = [
  { value: 'pending', label: '待处理' },
  { value: 'processing', label: '处理中' },
  { value: 'wait_return', label: '待退货' },
  { value: 'returned', label: '已退货' },
  { value: 'completed', label: '已完成' },
  { value: 'rejected', label: '已拒绝' },
  { value: 'cancelled', label: '已取消' }
]

const typeOptions = [
  { value: 'refund', label: '仅退款' },
  { value: 'return', label: '退货退款' },
  { value: 'exchange', label: '换货' }
]

// Date shortcuts
const dateShortcuts = [
  {
    text: '今天',
    value: () => {
      const today = new Date()
      return [today, today]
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
  }
]

// Build filter params
function buildFilterParams(): AfterSaleFilter {
  const params: AfterSaleFilter = {
    page: filter.page,
    per_page: filter.per_page
  }

  if (filter.status) params.status = filter.status
  if (filter.type) params.type = filter.type
  if (filter.after_sale_no) params.after_sale_no = filter.after_sale_no
  if (filter.order_no) params.order_no = filter.order_no
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

// Methods
async function loadAfterSales() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getAfterSaleList(params)
    afterSales.value = res.data || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load after-sales:', error)
    ElMessage.error('加载售后列表失败')
  } finally {
    loading.value = false
  }
}

async function loadStatistics() {
  try {
    statistics.value = await getAfterSaleStatistics()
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

function filterByStatus(status: AfterSaleStatus | undefined) {
  filter.status = status
  search()
}

function search() {
  filter.page = 1
  loadAfterSales()
}

function resetFilter() {
  filter.status = undefined
  filter.type = undefined
  filter.after_sale_no = ''
  filter.order_no = ''
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadAfterSales()
}

function viewOrder(orderId: string) {
  router.push(`/order/detail/${orderId}`)
}

function viewDetail(afterSale: AfterSale) {
  currentAfterSale.value = afterSale
  showDetailDialog.value = true
}

function handleProcess(afterSale: AfterSale) {
  currentAfterSale.value = afterSale
  showProcessDialog.value = true
}

function handleConfirmReturn(afterSale: AfterSale) {
  currentAfterSale.value = afterSale
  showConfirmReturnDialog.value = true
}

function handleShipExchange(afterSale: AfterSale) {
  currentAfterSale.value = afterSale
  showShipExchangeDialog.value = true
}

function handleProcessSuccess() {
  showProcessDialog.value = false
  loadAfterSales()
  loadStatistics()
  ElMessage.success('处理成功')
}

function handleConfirmReturnSuccess() {
  showConfirmReturnDialog.value = false
  loadAfterSales()
  loadStatistics()
  ElMessage.success('确认收货成功')
}

function handleShipExchangeSuccess() {
  showShipExchangeDialog.value = false
  loadAfterSales()
  loadStatistics()
  ElMessage.success('换货发货成功')
}

// Lifecycle
onMounted(() => {
  loadAfterSales()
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
  font-weight: 500;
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

.product-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.product-img {
  width: 50px;
  height: 50px;
  border-radius: 4px;
  flex-shrink: 0;
}

.product-info {
  flex: 1;
  min-width: 0;
}

.product-name {
  font-size: 13px;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-spec {
  font-size: 12px;
  color: #909399;
  margin-top: 2px;
}

.amount {
  color: #f56c6c;
  font-weight: 500;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 1200px) {
  .header-stats {
    margin-top: 10px;
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
