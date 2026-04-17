<template>
  <div class="coupon-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>优惠券管理</span>
          </div>
          <div class="header-actions">
            <el-button type="primary" @click="handleCreate">
              <el-icon><Plus /></el-icon>
              创建优惠券
            </el-button>
          </div>
        </div>
      </template>

      <!-- 统计卡片 -->
      <el-row :gutter="20" class="stats-row" v-if="statistics">
        <el-col :span="4">
          <div class="stat-card total">
            <div class="stat-icon">
              <el-icon><Ticket /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_coupons }}</div>
              <div class="stat-label">优惠券总数</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card active">
            <div class="stat-icon">
              <el-icon><CircleCheck /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.active_coupons }}</div>
              <div class="stat-label">进行中</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card issued">
            <div class="stat-icon">
              <el-icon><Promotion /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_issued }}</div>
              <div class="stat-label">已发放</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card used">
            <div class="stat-icon">
              <el-icon><Select /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_used }}</div>
              <div class="stat-label">已使用</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card value">
            <div class="stat-icon">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.total_value) }}</div>
              <div class="stat-label">优惠总额</div>
            </div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card rate">
            <div class="stat-icon">
              <el-icon><DataAnalysis /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ getUseRate() }}%</div>
              <div class="stat-label">使用率</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="优惠券名称">
          <el-input
            v-model="filter.name"
            placeholder="输入优惠券名称"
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

        <el-form-item label="优惠券类型">
          <el-select v-model="filter.type" clearable placeholder="全部类型" @change="search" style="width: 120px">
            <el-option label="满减券" value="full_reduce" />
            <el-option label="折扣券" value="discount" />
            <el-option label="商品券" value="product" />
          </el-select>
        </el-form-item>

        <el-form-item label="状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option label="草稿" value="draft" />
            <el-option label="进行中" value="active" />
            <el-option label="已暂停" value="paused" />
            <el-option label="已过期" value="expired" />
            <el-option label="已领完" value="finished" />
          </el-select>
        </el-form-item>

        <el-form-item label="有效期">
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

      <!-- 优惠券列表 -->
      <el-table :data="coupons" v-loading="loading" border stripe>
        <el-table-column prop="name" label="优惠券名称" min-width="180">
          <template #default="{ row }">
            <div class="coupon-name">
              <div class="coupon-badge" :style="{ backgroundColor: getCouponTypeColor(row.type) }">
                {{ getCouponTypeLabel(row.type) }}
              </div>
              <span>{{ row.name }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="value" label="优惠内容" width="140">
          <template #default="{ row }">
            <div class="coupon-value">
              <span class="value-text">{{ formatCouponValue(row) }}</span>
              <span class="condition-text" v-if="row.min_price > 0">满{{ row.min_price }}可用</span>
              <span class="condition-text" v-else>无门槛</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="scope" label="适用范围" width="100">
          <template #default="{ row }">
            {{ getCouponScopeLabel(row.scope) }}
          </template>
        </el-table-column>
        <el-table-column label="发放/剩余" width="100">
          <template #default="{ row }">
            <span v-if="row.total > 0">{{ row.total - row.remain }}/{{ row.total }}</span>
            <span v-else>不限量</span>
          </template>
        </el-table-column>
        <el-table-column label="领取/使用" width="100">
          <template #default="{ row }">
            {{ row.receive_count }}/{{ row.use_count }}
          </template>
        </el-table-column>
        <el-table-column label="有效期" width="200">
          <template #default="{ row }">
            <div class="date-range">
              <div>{{ formatDate(row.use_start_time) }}</div>
              <div>至 {{ formatDate(row.use_end_time) }}</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getCouponStatusType(row.status)" size="small">
              {{ getCouponStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" link @click="showRecords(row)">
              记录
            </el-button>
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
              v-if="row.status === 'draft'"
              type="danger" 
              size="small" 
              link
              @click="handleDelete(row)"
            >
              删除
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
          @size-change="loadCoupons"
          @current-change="loadCoupons"
        />
      </div>
    </el-card>

    <!-- 创建/编辑优惠券弹窗 -->
    <CouponForm
      v-model:visible="formVisible"
      :coupon="currentCoupon"
      @success="handleFormSuccess"
    />

    <!-- 领取记录弹窗 -->
    <CouponRecords
      v-model:visible="recordsVisible"
      :coupon="currentCoupon"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus,
  Search,
  Refresh,
  Ticket,
  CircleCheck,
  Promotion,
  Select,
  Money,
  DataAnalysis
} from '@element-plus/icons-vue'
import {
  getCouponList,
  deleteCoupon,
  updateCouponStatus,
  getCouponTypeLabel,
  getCouponTypeColor,
  getCouponStatusLabel,
  getCouponStatusType,
  getCouponScopeLabel,
  formatCouponValue,
  type Coupon,
  type CouponFilter,
  type CouponStatistics
} from '@/api/coupon'
import CouponForm from '@/components/marketing/CouponForm.vue'
import CouponRecords from '@/components/marketing/CouponRecords.vue'

// State
const coupons = ref<Coupon[]>([])
const loading = ref(false)
const total = ref(0)
const statistics = ref<CouponStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const formVisible = ref(false)
const recordsVisible = ref(false)
const currentCoupon = ref<Coupon | null>(null)

const filter = reactive<CouponFilter>({
  name: '',
  type: undefined,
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

function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  })
}

function getUseRate(): string {
  if (!statistics.value || statistics.value.total_issued === 0) return '0.0'
  return ((statistics.value.total_used / statistics.value.total_issued) * 100).toFixed(1)
}

function buildFilterParams(): CouponFilter {
  const params: CouponFilter = {
    page: filter.page,
    page_size: filter.page_size
  }

  if (filter.name) params.name = filter.name
  if (filter.type) params.type = filter.type
  if (filter.status) params.status = filter.status
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

async function loadCoupons() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getCouponList(params)
    coupons.value = res.list || []
    total.value = res.total || 0
    statistics.value = res.stats || null
  } catch (error) {
    console.error('Failed to load coupons:', error)
    ElMessage.error('加载优惠券列表失败')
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
  loadCoupons()
}

function resetFilter() {
  filter.name = ''
  filter.type = undefined
  filter.status = undefined
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadCoupons()
}

function handleCreate() {
  currentCoupon.value = null
  formVisible.value = true
}

function handleEdit(coupon: Coupon) {
  currentCoupon.value = coupon
  formVisible.value = true
}

function showRecords(coupon: Coupon) {
  currentCoupon.value = coupon
  recordsVisible.value = true
}

function handleFormSuccess() {
  formVisible.value = false
  loadCoupons()
}

async function handleActivate(coupon: Coupon) {
  try {
    await ElMessageBox.confirm(
      `确定要启用优惠券"${coupon.name}"吗？启用后用户可以领取该优惠券。`,
      '确认启用',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateCouponStatus(coupon.id, 'active')
    ElMessage.success('启用成功')
    loadCoupons()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to activate coupon:', error)
      ElMessage.error('启用失败')
    }
  }
}

async function handlePause(coupon: Coupon) {
  try {
    await ElMessageBox.confirm(
      `确定要暂停优惠券"${coupon.name}"吗？暂停后用户将无法领取该优惠券。`,
      '确认暂停',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateCouponStatus(coupon.id, 'paused')
    ElMessage.success('暂停成功')
    loadCoupons()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to pause coupon:', error)
      ElMessage.error('暂停失败')
    }
  }
}

async function handleResume(coupon: Coupon) {
  try {
    await ElMessageBox.confirm(
      `确定要恢复优惠券"${coupon.name}"吗？恢复后用户可以继续领取该优惠券。`,
      '确认恢复',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateCouponStatus(coupon.id, 'active')
    ElMessage.success('恢复成功')
    loadCoupons()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to resume coupon:', error)
      ElMessage.error('恢复失败')
    }
  }
}

async function handleDelete(coupon: Coupon) {
  try {
    await ElMessageBox.confirm(
      `确定要删除优惠券"${coupon.name}"吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deleteCoupon(coupon.id)
    ElMessage.success('删除成功')
    loadCoupons()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to delete coupon:', error)
      ElMessage.error('删除失败')
    }
  }
}

// Lifecycle
onMounted(() => {
  loadCoupons()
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

.stat-card.issued {
  background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
}

.stat-card.used {
  background: linear-gradient(135deg, #f3e5f5 0%, #e1bee7 100%);
}

.stat-card.value {
  background: linear-gradient(135deg, #ffebee 0%, #ffcdd2 100%);
}

.stat-card.rate {
  background: linear-gradient(135deg, #e0f7fa 0%, #b2ebf2 100%);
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
.stat-card.issued .stat-icon { color: #e6a23c; }
.stat-card.used .stat-icon { color: #9c27b0; }
.stat-card.value .stat-icon { color: #f56c6c; }
.stat-card.rate .stat-icon { color: #00bcd4; }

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

.coupon-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.coupon-badge {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
  color: #fff;
  white-space: nowrap;
}

.coupon-value {
  display: flex;
  flex-direction: column;
}

.value-text {
  font-size: 16px;
  font-weight: 600;
  color: #f56c6c;
}

.condition-text {
  font-size: 12px;
  color: #909399;
}

.date-range {
  font-size: 13px;
  line-height: 1.5;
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
