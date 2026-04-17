<template>
  <div class="seckill-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>秒杀活动管理</span>
          </div>
          <div class="header-actions">
            <el-button type="primary" @click="handleCreate">
              <el-icon><Plus /></el-icon>
              创建秒杀
            </el-button>
          </div>
        </div>
      </template>

      <!-- 统计卡片 -->
      <el-row :gutter="20" class="stats-row" v-if="statistics">
        <el-col :span="6">
          <div class="stat-card total">
            <div class="stat-icon">
              <el-icon><Timer /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_seckills }}</div>
              <div class="stat-label">活动总数</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card active">
            <div class="stat-icon">
              <el-icon><VideoPlay /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.active_seckills }}</div>
              <div class="stat-label">进行中</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card pending">
            <div class="stat-icon">
              <el-icon><Clock /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.pending_seckills }}</div>
              <div class="stat-label">待开始</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card sold">
            <div class="stat-icon">
              <el-icon><ShoppingCart /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_sold }}</div>
              <div class="stat-label">已售数量</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="活动标题">
          <el-input
            v-model="filter.title"
            placeholder="输入活动标题"
            clearable
            style="width: 180px"
            @keyup.enter="search"
            @clear="search"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </el-form-item>

        <el-form-item label="状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option label="草稿" value="draft" />
            <el-option label="待开始" value="pending" />
            <el-option label="进行中" value="active" />
            <el-option label="已暂停" value="paused" />
            <el-option label="已结束" value="ended" />
            <el-option label="已售罄" value="sold_out" />
          </el-select>
        </el-form-item>

        <el-form-item label="活动时间">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 240px"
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

      <!-- 秒杀活动列表 -->
      <el-table :data="seckills" v-loading="loading" border stripe>
        <el-table-column label="活动信息" min-width="280">
          <template #default="{ row }">
            <div class="seckill-info">
              <img :src="row.cover_image || row.product_image" class="seckill-cover" />
              <div class="seckill-detail">
                <div class="seckill-title">{{ row.title }}</div>
                <div class="product-name">{{ row.product_name }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="价格" width="150">
          <template #default="{ row }">
            <div class="price-info">
              <div class="seckill-price">¥{{ formatMoney(row.seckill_price) }}</div>
              <div class="original-price">¥{{ formatMoney(row.original_price) }}</div>
              <div class="discount-badge">{{ formatDiscount(row.original_price, row.seckill_price) }} OFF</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="库存/销量" width="120">
          <template #default="{ row }">
            <div class="stock-info">
              <div>剩余: {{ row.remaining_stock }}</div>
              <div class="sold-count">已售: {{ row.sold_count }}</div>
              <el-progress
                :percentage="getStockPercentage(row)"
                :stroke-width="6"
                :show-text="false"
                :color="getStockColor(row)"
              />
            </div>
          </template>
        </el-table-column>
        <el-table-column label="限购" width="80" align="center">
          <template #default="{ row }">
            {{ row.limit_per_user }}件/人
          </template>
        </el-table-column>
        <el-table-column label="活动时间" width="180">
          <template #default="{ row }">
            <div class="time-info">
              <div>{{ formatDateTime(row.start_time) }}</div>
              <div>至 {{ formatDateTime(row.end_time) }}</div>
              <div v-if="row.is_active" class="countdown">
                剩余: {{ formatTimeRemaining(row.time_remaining) }}
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="getSeckillStatusType(row.status)" size="small">
              {{ row.status_name }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button 
              v-if="row.status === 'draft'"
              type="success" 
              size="small" 
              link
              @click="handleActivate(row)"
            >
              启用
            </el-button>
            <el-button 
              v-if="row.status === 'pending'"
              type="success" 
              size="small" 
              link
              @click="handleStart(row)"
            >
              开始
            </el-button>
            <el-button 
              v-if="row.status === 'active'"
              type="warning" 
              size="small" 
              link
              @click="handlePause(row)"
            >
              暂停
            </el-button>
            <el-button 
              v-if="row.status === 'paused'"
              type="success" 
              size="small" 
              link
              @click="handleResume(row)"
            >
              恢复
            </el-button>
            <el-button 
              v-if="row.status === 'draft' || row.status === 'paused'"
              type="primary" 
              size="small" 
              link
              @click="handleEdit(row)"
            >
              编辑
            </el-button>
            <el-button 
              type="info" 
              size="small" 
              link
              @click="handleViewOrders(row)"
            >
              订单
            </el-button>
            <el-button 
              v-if="row.status === 'draft'"
              type="danger" 
              size="small" 
              link
              @click="handleDelete(row)"
            >
              删除
            </el-button>
            <el-button 
              v-if="row.status === 'active' || row.status === 'paused'"
              type="danger" 
              size="small" 
              link
              @click="handleEnd(row)"
            >
              结束
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.page_size"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadSeckills"
          @current-change="loadSeckills"
        />
      </div>
    </el-card>

    <!-- 创建/编辑秒杀活动弹窗 -->
    <SeckillForm
      v-model:visible="formVisible"
      :seckill="currentSeckill"
      @success="handleFormSuccess"
    />

    <!-- 秒杀订单弹窗 -->
    <el-dialog
      v-model="ordersVisible"
      title="秒杀订单"
      width="800px"
    >
      <el-table :data="seckillOrders" v-loading="ordersLoading" border>
        <el-table-column prop="id" label="订单ID" width="180" />
        <el-table-column prop="member_id" label="用户ID" width="180" />
        <el-table-column prop="quantity" label="数量" width="80" align="center" />
        <el-table-column label="金额" width="100">
          <template #default="{ row }">
            ¥{{ formatMoney(row.price) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getOrderStatusType(row.status)" size="small">
              {{ getOrderStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-wrapper" v-if="ordersTotal > 0">
        <el-pagination
          v-model:current-page="ordersPage"
          :page-size="20"
          :total="ordersTotal"
          layout="total, prev, pager, next"
          @current-change="loadSeckillOrders"
        />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus,
  Search,
  Refresh,
  Timer,
  VideoPlay,
  Clock,
  ShoppingCart
} from '@element-plus/icons-vue'
import {
  getSeckillList,
  deleteSeckill,
  updateSeckillStatus,
  getSeckillOrders,
  getSeckillStatusType,
  formatDiscount,
  type Seckill,
  type SeckillFilter,
  type SeckillStatistics,
  type SeckillOrder
} from '@/api/seckill'
import SeckillForm from '@/components/marketing/SeckillForm.vue'

// State
const seckills = ref<Seckill[]>([])
const loading = ref(false)
const total = ref(0)
const statistics = ref<SeckillStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const formVisible = ref(false)
const currentSeckill = ref<Seckill | null>(null)

// Orders dialog state
const ordersVisible = ref(false)
const ordersLoading = ref(false)
const seckillOrders = ref<SeckillOrder[]>([])
const ordersTotal = ref(0)
const ordersPage = ref(1)
const currentSeckillId = ref('')

const filter = reactive<SeckillFilter>({
  title: '',
  status: undefined,
  start_date: '',
  end_date: '',
  page: 1,
  page_size: 20
})

// Methods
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

function formatTimeRemaining(seconds: number): string {
  if (seconds <= 0) return '已结束'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  
  if (days > 0) return `${days}天${hours}小时`
  if (hours > 0) return `${hours}小时${minutes}分钟`
  return `${minutes}分钟`
}

function getStockPercentage(seckill: Seckill): number {
  if (seckill.total_stock === 0) return 0
  return Math.round((seckill.sold_count / seckill.total_stock) * 100)
}

function getStockColor(seckill: Seckill): string {
  const percentage = getStockPercentage(seckill)
  if (percentage >= 90) return '#f56c6c'
  if (percentage >= 70) return '#e6a23c'
  return '#67c23a'
}

function getOrderStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    pending: '待支付',
    paid: '已支付',
    cancelled: '已取消',
    refunded: '已退款'
  }
  return labels[status] || status
}

function getOrderStatusType(status: string): 'info' | 'success' | 'warning' | 'danger' {
  const types: Record<string, 'info' | 'success' | 'warning' | 'danger'> = {
    pending: 'warning',
    paid: 'success',
    cancelled: 'info',
    refunded: 'danger'
  }
  return types[status] || 'info'
}

function buildFilterParams(): SeckillFilter {
  const params: SeckillFilter = {
    page: filter.page,
    page_size: filter.page_size
  }

  if (filter.title) params.title = filter.title
  if (filter.status) params.status = filter.status
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

async function loadSeckills() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getSeckillList(params)
    seckills.value = res.list || []
    total.value = res.total || 0
    statistics.value = res.stats || null
  } catch (error) {
    console.error('Failed to load seckills:', error)
    ElMessage.error('加载秒杀活动列表失败')
  } finally {
    loading.value = false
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

function search() {
  filter.page = 1
  loadSeckills()
}

function resetFilter() {
  filter.title = ''
  filter.status = undefined
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadSeckills()
}

function handleCreate() {
  currentSeckill.value = null
  formVisible.value = true
}

function handleEdit(seckill: Seckill) {
  currentSeckill.value = seckill
  formVisible.value = true
}

function handleFormSuccess() {
  formVisible.value = false
  loadSeckills()
}

async function handleActivate(seckill: Seckill) {
  try {
    await ElMessageBox.confirm(
      `确定要启用秒杀活动"${seckill.title}"吗？启用后将进入待开始状态。`,
      '确认启用',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateSeckillStatus(seckill.id, 'pending')
    ElMessage.success('启用成功')
    loadSeckills()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to activate seckill:', error)
      ElMessage.error('启用失败')
    }
  }
}

async function handleStart(seckill: Seckill) {
  try {
    await ElMessageBox.confirm(
      `确定要开始秒杀活动"${seckill.title}"吗？开始后用户可以参与抢购。`,
      '确认开始',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateSeckillStatus(seckill.id, 'active')
    ElMessage.success('活动已开始')
    loadSeckills()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to start seckill:', error)
      ElMessage.error('操作失败')
    }
  }
}

async function handlePause(seckill: Seckill) {
  try {
    await ElMessageBox.confirm(
      `确定要暂停秒杀活动"${seckill.title}"吗？暂停后用户将无法参与抢购。`,
      '确认暂停',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateSeckillStatus(seckill.id, 'paused')
    ElMessage.success('暂停成功')
    loadSeckills()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to pause seckill:', error)
      ElMessage.error('暂停失败')
    }
  }
}

async function handleResume(seckill: Seckill) {
  try {
    await ElMessageBox.confirm(
      `确定要恢复秒杀活动"${seckill.title}"吗？恢复后用户可以继续参与抢购。`,
      '确认恢复',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateSeckillStatus(seckill.id, 'active')
    ElMessage.success('恢复成功')
    loadSeckills()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to resume seckill:', error)
      ElMessage.error('恢复失败')
    }
  }
}

async function handleEnd(seckill: Seckill) {
  try {
    await ElMessageBox.confirm(
      `确定要结束秒杀活动"${seckill.title}"吗？结束后将无法恢复。`,
      '确认结束',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateSeckillStatus(seckill.id, 'ended')
    ElMessage.success('已结束')
    loadSeckills()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to end seckill:', error)
      ElMessage.error('操作失败')
    }
  }
}

async function handleDelete(seckill: Seckill) {
  try {
    await ElMessageBox.confirm(
      `确定要删除秒杀活动"${seckill.title}"吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deleteSeckill(seckill.id)
    ElMessage.success('删除成功')
    loadSeckills()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to delete seckill:', error)
      ElMessage.error('删除失败')
    }
  }
}

async function handleViewOrders(seckill: Seckill) {
  currentSeckillId.value = seckill.id
  ordersPage.value = 1
  ordersVisible.value = true
  await loadSeckillOrders()
}

async function loadSeckillOrders() {
  ordersLoading.value = true
  try {
    const res = await getSeckillOrders(currentSeckillId.value, ordersPage.value, 20)
    seckillOrders.value = res.list || []
    ordersTotal.value = res.total || 0
  } catch (error) {
    console.error('Failed to load seckill orders:', error)
    ElMessage.error('加载订单失败')
  } finally {
    ordersLoading.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadSeckills()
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
  font-weight: 600;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 16px;
  border-radius: 8px;
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e7ed 100%);
}

.stat-card.total {
  background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
}

.stat-card.active {
  background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
}

.stat-card.pending {
  background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
}

.stat-card.sold {
  background: linear-gradient(135deg, #ffebee 0%, #ffcdd2 100%);
}

.stat-icon {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.8);
  margin-right: 12px;
  font-size: 20px;
}

.stat-card.total .stat-icon { color: #409eff; }
.stat-card.active .stat-icon { color: #67c23a; }
.stat-card.pending .stat-icon { color: #e6a23c; }
.stat-card.sold .stat-icon { color: #f56c6c; }

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}

.filter-form {
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.seckill-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.seckill-cover {
  width: 60px;
  height: 60px;
  object-fit: cover;
  border-radius: 4px;
}

.seckill-detail {
  flex: 1;
  min-width: 0;
}

.seckill-title {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-name {
  font-size: 12px;
  color: #909399;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.price-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.seckill-price {
  font-size: 16px;
  font-weight: bold;
  color: #f56c6c;
}

.original-price {
  font-size: 12px;
  color: #909399;
  text-decoration: line-through;
}

.discount-badge {
  display: inline-block;
  padding: 2px 6px;
  background: #fef0f0;
  color: #f56c6c;
  font-size: 11px;
  border-radius: 4px;
}

.stock-info {
  font-size: 13px;
}

.sold-count {
  color: #f56c6c;
  margin-bottom: 4px;
}

.time-info {
  font-size: 13px;
  line-height: 1.5;
}

.countdown {
  color: #f56c6c;
  font-weight: 500;
  margin-top: 4px;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* Responsive adjustments */
@media (max-width: 1400px) {
  .stats-row .el-col {
    margin-bottom: 10px;
  }
}
</style>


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
  font-weight: 600;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 16px;
  border-radius: 8px;
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e7ed 100%);
}

.stat-card.total {
  background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 100%);
}

.stat-card.active {
  background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
}

.stat-card.sold {
  background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
}

.stat-card.revenue {
  background: linear-gradient(135deg, #ffebee 0%, #ffcdd2 100%);
}

.stat-icon {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.8);
  margin-right: 12px;
  font-size: 20px;
}

.stat-card.total .stat-icon { color: #409eff; }
.stat-card.active .stat-icon { color: #e6a23c; }
.stat-card.sold .stat-icon { color: #67c23a; }
.stat-card.revenue .stat-icon { color: #f56c6c; }

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}

.filter-form {
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.product-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.product-image {
  width: 60px;
  height: 60px;
  border-radius: 4px;
  flex-shrink: 0;
}

.image-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f7fa;
  color: #c0c4cc;
  font-size: 24px;
}

.product-detail {
  flex: 1;
  min-width: 0;
}

.product-title {
  font-weight: 600;
  color: #303133;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-name {
  font-size: 12px;
  color: #909399;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.price-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.seckill-price {
  font-size: 16px;
  font-weight: bold;
  color: #f56c6c;
}

.original-price {
  font-size: 12px;
  color: #909399;
  text-decoration: line-through;
}

.discount-tag {
  width: fit-content;
}

.stock-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.sold-count {
  font-size: 12px;
  color: #909399;
}

.time-info {
  font-size: 13px;
  line-height: 1.5;
}

.countdown {
  color: #f56c6c;
  font-weight: 500;
  margin-top: 4px;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* Responsive adjustments */
@media (max-width: 1400px) {
  .stats-row .el-col {
    margin-bottom: 10px;
  }
}
</style>
