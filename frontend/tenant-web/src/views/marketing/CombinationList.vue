<template>
  <div class="combination-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>拼团活动管理</span>
          </div>
          <div class="header-actions">
            <el-button type="primary" @click="handleCreate">
              <el-icon><Plus /></el-icon>
              创建拼团
            </el-button>
          </div>
        </div>
      </template>

      <!-- 统计卡片 -->
      <el-row :gutter="20" class="stats-row" v-if="statistics">
        <el-col :span="6">
          <div class="stat-card total">
            <div class="stat-icon">
              <el-icon><Connection /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_combinations }}</div>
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
              <div class="stat-value">{{ statistics.active_combinations }}</div>
              <div class="stat-label">进行中</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card groups">
            <div class="stat-icon">
              <el-icon><UserFilled /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.success_groups }}/{{ statistics.total_groups }}</div>
              <div class="stat-label">成功/总拼团</div>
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

      <!-- 拼团活动列表 -->
      <el-table :data="combinations" v-loading="loading" border stripe>
        <el-table-column label="活动信息" min-width="280">
          <template #default="{ row }">
            <div class="combination-info">
              <img :src="row.cover_image || row.product_image" class="combination-cover" />
              <div class="combination-detail">
                <div class="combination-title">{{ row.title }}</div>
                <div class="product-name">{{ row.product_name }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="价格" width="150">
          <template #default="{ row }">
            <div class="price-info">
              <div class="combination-price">¥{{ formatMoney(row.combination_price) }}</div>
              <div class="original-price">¥{{ formatMoney(row.original_price) }}</div>
              <div class="discount-badge">{{ formatDiscount(row.original_price, row.combination_price) }} OFF</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="拼团规则" width="120">
          <template #default="{ row }">
            <div class="rule-info">
              <div>{{ row.people_count }}人成团</div>
              <div class="rule-detail">有效{{ row.effective_hours }}小时</div>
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
        <el-table-column label="拼团数据" width="120">
          <template #default="{ row }">
            <div class="group-info">
              <div>总团数: {{ row.group_count }}</div>
              <div class="success-count">成功: {{ row.success_group_count }}</div>
            </div>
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
            <el-tag :type="getCombinationStatusType(row.status)" size="small">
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
              @click="handleViewGroups(row)"
            >
              拼团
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
          @size-change="loadCombinations"
          @current-change="loadCombinations"
        />
      </div>
    </el-card>

    <!-- 创建/编辑拼团活动弹窗 -->
    <CombinationForm
      v-model:visible="formVisible"
      :combination="currentCombination"
      @success="handleFormSuccess"
    />

    <!-- 拼团记录弹窗 -->
    <CombinationGroups
      v-model:visible="groupsVisible"
      :combination-id="currentCombinationId"
      :combination-title="currentCombinationTitle"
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
  Connection,
  VideoPlay,
  UserFilled,
  ShoppingCart
} from '@element-plus/icons-vue'
import {
  getCombinationList,
  deleteCombination,
  updateCombinationStatus,
  getCombinationStatusType,
  formatDiscount,
  type Combination,
  type CombinationFilter,
  type CombinationStatistics
} from '@/api/combination'
import CombinationForm from '@/components/marketing/CombinationForm.vue'
import CombinationGroups from '@/components/marketing/CombinationGroups.vue'

// State
const combinations = ref<Combination[]>([])
const loading = ref(false)
const total = ref(0)
const statistics = ref<CombinationStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const formVisible = ref(false)
const currentCombination = ref<Combination | null>(null)

// Groups dialog state
const groupsVisible = ref(false)
const currentCombinationId = ref('')
const currentCombinationTitle = ref('')

const filter = reactive<CombinationFilter>({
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

function getStockPercentage(combination: Combination): number {
  if (combination.total_stock === 0) return 0
  return Math.round((combination.sold_count / combination.total_stock) * 100)
}

function getStockColor(combination: Combination): string {
  const percentage = getStockPercentage(combination)
  if (percentage >= 90) return '#f56c6c'
  if (percentage >= 70) return '#e6a23c'
  return '#67c23a'
}

function buildFilterParams(): CombinationFilter {
  const params: CombinationFilter = {
    page: filter.page,
    page_size: filter.page_size
  }

  if (filter.title) params.title = filter.title
  if (filter.status) params.status = filter.status
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

async function loadCombinations() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getCombinationList(params)
    combinations.value = res.list || []
    total.value = res.total || 0
    statistics.value = res.stats || null
  } catch (error) {
    console.error('Failed to load combinations:', error)
    ElMessage.error('加载拼团活动列表失败')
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
  loadCombinations()
}

function resetFilter() {
  filter.title = ''
  filter.status = undefined
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadCombinations()
}

function handleCreate() {
  currentCombination.value = null
  formVisible.value = true
}

function handleEdit(combination: Combination) {
  currentCombination.value = combination
  formVisible.value = true
}

function handleFormSuccess() {
  formVisible.value = false
  loadCombinations()
}

async function handleActivate(combination: Combination) {
  try {
    await ElMessageBox.confirm(
      `确定要启用拼团活动"${combination.title}"吗？启用后将进入待开始状态。`,
      '确认启用',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateCombinationStatus(combination.id, 'pending')
    ElMessage.success('启用成功')
    loadCombinations()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to activate combination:', error)
      ElMessage.error('启用失败')
    }
  }
}

async function handleStart(combination: Combination) {
  try {
    await ElMessageBox.confirm(
      `确定要开始拼团活动"${combination.title}"吗？开始后用户可以参与拼团。`,
      '确认开始',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateCombinationStatus(combination.id, 'active')
    ElMessage.success('活动已开始')
    loadCombinations()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to start combination:', error)
      ElMessage.error('操作失败')
    }
  }
}

async function handlePause(combination: Combination) {
  try {
    await ElMessageBox.confirm(
      `确定要暂停拼团活动"${combination.title}"吗？暂停后用户将无法参与拼团。`,
      '确认暂停',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateCombinationStatus(combination.id, 'paused')
    ElMessage.success('暂停成功')
    loadCombinations()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to pause combination:', error)
      ElMessage.error('暂停失败')
    }
  }
}

async function handleResume(combination: Combination) {
  try {
    await ElMessageBox.confirm(
      `确定要恢复拼团活动"${combination.title}"吗？恢复后用户可以继续参与拼团。`,
      '确认恢复',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateCombinationStatus(combination.id, 'active')
    ElMessage.success('恢复成功')
    loadCombinations()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to resume combination:', error)
      ElMessage.error('恢复失败')
    }
  }
}

async function handleEnd(combination: Combination) {
  try {
    await ElMessageBox.confirm(
      `确定要结束拼团活动"${combination.title}"吗？结束后将无法恢复。`,
      '确认结束',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateCombinationStatus(combination.id, 'ended')
    ElMessage.success('已结束')
    loadCombinations()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to end combination:', error)
      ElMessage.error('操作失败')
    }
  }
}

async function handleDelete(combination: Combination) {
  try {
    await ElMessageBox.confirm(
      `确定要删除拼团活动"${combination.title}"吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deleteCombination(combination.id)
    ElMessage.success('删除成功')
    loadCombinations()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to delete combination:', error)
      ElMessage.error('删除失败')
    }
  }
}

function handleViewGroups(combination: Combination) {
  currentCombinationId.value = combination.id
  currentCombinationTitle.value = combination.title
  groupsVisible.value = true
}

// Lifecycle
onMounted(() => {
  loadCombinations()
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

.stat-card.groups {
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
.stat-card.groups .stat-icon { color: #e6a23c; }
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

.combination-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.combination-cover {
  width: 60px;
  height: 60px;
  object-fit: cover;
  border-radius: 4px;
}

.combination-detail {
  flex: 1;
  min-width: 0;
}

.combination-title {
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

.combination-price {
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

.rule-info {
  font-size: 13px;
}

.rule-detail {
  font-size: 12px;
  color: #909399;
}

.stock-info {
  font-size: 13px;
}

.sold-count {
  color: #f56c6c;
  margin-bottom: 4px;
}

.group-info {
  font-size: 13px;
}

.success-count {
  color: #67c23a;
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
