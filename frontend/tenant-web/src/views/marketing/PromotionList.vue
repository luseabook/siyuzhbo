<template>
  <div class="promotion-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>促销活动管理</span>
          </div>
          <div class="header-actions">
            <el-button type="primary" @click="handleCreate">
              <el-icon><Plus /></el-icon>
              创建活动
            </el-button>
          </div>
        </div>
      </template>

      <!-- 统计卡片 -->
      <el-row :gutter="20" class="stats-row" v-if="statistics">
        <el-col :span="6">
          <div class="stat-card total">
            <div class="stat-icon">
              <el-icon><Goods /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_promotions }}</div>
              <div class="stat-label">活动总数</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card active">
            <div class="stat-icon">
              <el-icon><CircleCheck /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.active_promotions }}</div>
              <div class="stat-label">进行中</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card used">
            <div class="stat-icon">
              <el-icon><ShoppingCart /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ statistics.total_use_count }}</div>
              <div class="stat-label">使用次数</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card discount">
            <div class="stat-icon">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ formatMoney(statistics.total_discount) }}</div>
              <div class="stat-label">优惠总额</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="活动名称">
          <el-input
            v-model="filter.name"
            placeholder="输入活动名称"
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

        <el-form-item label="活动类型">
          <el-select v-model="filter.type" clearable placeholder="全部类型" @change="search" style="width: 120px">
            <el-option label="满减" value="full_reduce" />
            <el-option label="满折" value="full_discount" />
            <el-option label="满赠" value="full_gift" />
          </el-select>
        </el-form-item>

        <el-form-item label="状态">
          <el-select v-model="filter.status" clearable placeholder="全部状态" @change="search" style="width: 120px">
            <el-option label="草稿" value="draft" />
            <el-option label="进行中" value="active" />
            <el-option label="已暂停" value="paused" />
            <el-option label="已过期" value="expired" />
            <el-option label="已结束" value="finished" />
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

      <!-- 促销活动列表 -->
      <el-table :data="promotions" v-loading="loading" border stripe>
        <el-table-column prop="name" label="活动名称" min-width="200">
          <template #default="{ row }">
            <div class="promotion-name">
              <div class="promotion-badge" :style="{ backgroundColor: getPromotionTypeColor(row.type) }">
                {{ getPromotionTypeLabel(row.type) }}
              </div>
              <span>{{ row.name }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="优惠规则" min-width="220">
          <template #default="{ row }">
            <div class="rules-list">
              <div v-for="(rule, index) in row.rules" :key="index" class="rule-item">
                {{ rule.rule_description }}
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="scope" label="适用范围" width="100">
          <template #default="{ row }">
            {{ getPromotionScopeLabel(row.scope) }}
          </template>
        </el-table-column>
        <el-table-column label="有效期" width="200">
          <template #default="{ row }">
            <div class="date-range">
              <div>{{ formatDate(row.start_time) }}</div>
              <div>至 {{ formatDate(row.end_time) }}</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="使用/优惠" width="120">
          <template #default="{ row }">
            <div class="usage-info">
              <div>{{ row.use_count }}次</div>
              <div class="discount-amount">¥{{ formatMoney(row.total_discount) }}</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getPromotionStatusType(row.status)" size="small">
              {{ getPromotionStatusLabel(row.status) }}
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
            <el-button 
              v-if="row.status === 'active' || row.status === 'paused'"
              type="danger" 
              size="small" 
              link
              @click="handleFinish(row)"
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
          @size-change="loadPromotions"
          @current-change="loadPromotions"
        />
      </div>
    </el-card>

    <!-- 创建/编辑促销活动弹窗 -->
    <PromotionForm
      v-model:visible="formVisible"
      :promotion="currentPromotion"
      @success="handleFormSuccess"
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
  Goods,
  CircleCheck,
  ShoppingCart,
  Money
} from '@element-plus/icons-vue'
import {
  getPromotionList,
  deletePromotion,
  updatePromotionStatus,
  getPromotionTypeLabel,
  getPromotionTypeColor,
  getPromotionStatusLabel,
  getPromotionStatusType,
  getPromotionScopeLabel,
  type Promotion,
  type PromotionFilter,
  type PromotionStatistics
} from '@/api/promotion'
import PromotionForm from '@/components/marketing/PromotionForm.vue'

// State
const promotions = ref<Promotion[]>([])
const loading = ref(false)
const total = ref(0)
const statistics = ref<PromotionStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const formVisible = ref(false)
const currentPromotion = ref<Promotion | null>(null)

const filter = reactive<PromotionFilter>({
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

function buildFilterParams(): PromotionFilter {
  const params: PromotionFilter = {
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

async function loadPromotions() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getPromotionList(params)
    promotions.value = res.list || []
    total.value = res.total || 0
    statistics.value = res.stats || null
  } catch (error) {
    console.error('Failed to load promotions:', error)
    ElMessage.error('加载促销活动列表失败')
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
  loadPromotions()
}

function resetFilter() {
  filter.name = ''
  filter.type = undefined
  filter.status = undefined
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadPromotions()
}

function handleCreate() {
  currentPromotion.value = null
  formVisible.value = true
}

function handleEdit(promotion: Promotion) {
  currentPromotion.value = promotion
  formVisible.value = true
}

function handleFormSuccess() {
  formVisible.value = false
  loadPromotions()
}

async function handleActivate(promotion: Promotion) {
  try {
    await ElMessageBox.confirm(
      `确定要启用促销活动"${promotion.name}"吗？启用后将对用户生效。`,
      '确认启用',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updatePromotionStatus(promotion.id, 'active')
    ElMessage.success('启用成功')
    loadPromotions()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to activate promotion:', error)
      ElMessage.error('启用失败')
    }
  }
}

async function handlePause(promotion: Promotion) {
  try {
    await ElMessageBox.confirm(
      `确定要暂停促销活动"${promotion.name}"吗？暂停后将不再对用户生效。`,
      '确认暂停',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updatePromotionStatus(promotion.id, 'paused')
    ElMessage.success('暂停成功')
    loadPromotions()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to pause promotion:', error)
      ElMessage.error('暂停失败')
    }
  }
}

async function handleResume(promotion: Promotion) {
  try {
    await ElMessageBox.confirm(
      `确定要恢复促销活动"${promotion.name}"吗？恢复后将继续对用户生效。`,
      '确认恢复',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updatePromotionStatus(promotion.id, 'active')
    ElMessage.success('恢复成功')
    loadPromotions()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to resume promotion:', error)
      ElMessage.error('恢复失败')
    }
  }
}

async function handleFinish(promotion: Promotion) {
  try {
    await ElMessageBox.confirm(
      `确定要结束促销活动"${promotion.name}"吗？结束后将无法恢复。`,
      '确认结束',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updatePromotionStatus(promotion.id, 'finished')
    ElMessage.success('已结束')
    loadPromotions()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to finish promotion:', error)
      ElMessage.error('操作失败')
    }
  }
}

async function handleDelete(promotion: Promotion) {
  try {
    await ElMessageBox.confirm(
      `确定要删除促销活动"${promotion.name}"吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deletePromotion(promotion.id)
    ElMessage.success('删除成功')
    loadPromotions()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to delete promotion:', error)
      ElMessage.error('删除失败')
    }
  }
}

// Lifecycle
onMounted(() => {
  loadPromotions()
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

.stat-card.used {
  background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
}

.stat-card.discount {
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
.stat-card.used .stat-icon { color: #e6a23c; }
.stat-card.discount .stat-icon { color: #f56c6c; }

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

.promotion-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.promotion-badge {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
  color: #fff;
  white-space: nowrap;
}

.rules-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.rule-item {
  font-size: 13px;
  color: #606266;
  padding: 2px 0;
}

.rule-item:not(:last-child) {
  border-bottom: 1px dashed #ebeef5;
}

.date-range {
  font-size: 13px;
  line-height: 1.5;
}

.usage-info {
  display: flex;
  flex-direction: column;
}

.discount-amount {
  font-size: 12px;
  color: #f56c6c;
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
