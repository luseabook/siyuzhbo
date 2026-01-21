<template>
  <div class="promoter-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>推广员列表</span>
          <el-button type="primary" @click="handleExport" :loading="exportLoading">
            <el-icon><Download /></el-icon>
            导出
          </el-button>
        </div>
      </template>

      <!-- 搜索筛选 -->
      <el-form :model="searchForm" inline class="search-form">
        <el-form-item label="关键词">
          <el-input
            v-model="searchForm.keyword"
            placeholder="姓名/手机号"
            clearable
            style="width: 180px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="全部状态" clearable style="width: 120px">
            <el-option label="待审核" value="pending" />
            <el-option label="已激活" value="active" />
            <el-option label="已清退" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item label="等级">
          <el-select v-model="searchForm.level" placeholder="全部等级" clearable style="width: 120px">
            <el-option
              v-for="level in levels"
              :key="level.id"
              :label="level.name"
              :value="level.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="加入时间">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 240px"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 数据表格 -->
      <el-table :data="promoters" v-loading="loading" border>
        <el-table-column label="ID" width="100">
          <template #default="{ row }">
            <el-tooltip :content="row.id" placement="top">
              <span class="id-truncate">{{ row.id?.substring(0, 8) }}...</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column label="推广员信息" min-width="180">
          <template #default="{ row }">
            <div class="promoter-info">
              <el-avatar :size="40" :src="row.member_avatar">
                {{ (row.name || row.member_name || '?')[0] }}
              </el-avatar>
              <div class="info-text">
                <div class="name">{{ row.name || row.member_name || '-' }}</div>
                <div class="phone">{{ row.phone || row.member_phone || '-' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="等级" width="100">
          <template #default="{ row }">
            <el-tag type="primary" size="small">{{ row.level_name || row.level || '-' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getPromoterStatusType(row.status)" size="small">
              {{ getPromoterStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="累计佣金" width="110">
          <template #default="{ row }">
            <span class="money">¥{{ formatMoney(row.total_commission) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="可提现" width="110">
          <template #default="{ row }">
            <span class="money success">¥{{ formatMoney(row.available_commission || row.brokerage_price) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="customer_count" label="客户数" width="80" />
        <el-table-column prop="sub_promoter_count" label="团队人数" width="90" />
        <el-table-column prop="order_count" label="订单数" width="80" />
        <el-table-column prop="created_at" label="加入时间" width="160" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleViewDetail(row)">
              详情
            </el-button>
            <el-button
              v-if="row.status === 'pending'"
              type="warning" link size="small"
              @click="handleAudit(row)"
            >
              审核
            </el-button>
            <el-button
              v-if="row.status === 'active'"
              type="primary" link size="small"
              @click="handleChangeLevel(row)"
            >
              调整等级
            </el-button>
            <el-button
              v-if="row.status === 'active'"
              type="danger" link size="small"
              @click="handleDisable(row)"
            >
              清退
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @current-change="handlePageChange"
          @size-change="handleSizeChange"
        />
      </div>
    </el-card>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailVisible" title="推广员详情" width="700px">
      <PromoterDetail
        v-if="currentPromoter"
        :promoter="currentPromoter"
        :commission-stats="currentCommissionStats"
        :team-stats="currentTeamStats"
      />
    </el-dialog>

    <!-- 审核/调整等级/清退弹窗 -->
    <PromoterAuditForm
      v-model="auditFormVisible"
      :mode="auditFormMode"
      :promoter-id="currentPromoterId"
      :levels="levels"
      @success="onAuditSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Download } from '@element-plus/icons-vue'
import PromoterDetail from '@/components/distribution/PromoterDetail.vue'
import PromoterAuditForm from '@/components/distribution/PromoterAuditForm.vue'
import {
  getPromoterList,
  getPromoterDetail,
  getPromoterLevels,
  exportPromoters,
  getPromoterStatusLabel,
  getPromoterStatusType,
  type Promoter,
  type PromoterLevel,
  type PromoterStatus,
  type CommissionStats,
  type TeamStats
} from '@/api/distribution'

const router = useRouter()

// Search form
const searchForm = ref({
  keyword: '',
  status: '' as PromoterStatus | '',
  level: ''
})
const dateRange = ref<[string, string] | null>(null)

// Data
const promoters = ref<Promoter[]>([])
const levels = ref<PromoterLevel[]>([])
const loading = ref(false)
const exportLoading = ref(false)

// Pagination
const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0
})

// Detail dialog
const detailVisible = ref(false)
const currentPromoter = ref<Promoter | null>(null)
const currentCommissionStats = ref<CommissionStats | undefined>()
const currentTeamStats = ref<TeamStats | undefined>()

// Audit form
const auditFormVisible = ref(false)
const auditFormMode = ref<'audit' | 'level' | 'disable'>('audit')
const currentPromoterId = ref('')

// Format money - handle Decimal string from backend
function formatMoney(value: any): string {
  if (value === null || value === undefined) return '0.00'
  const num = typeof value === 'string' ? parseFloat(value) : Number(value)
  return isNaN(num) ? '0.00' : num.toFixed(2)
}

// Load promoter levels
async function loadLevels() {
  try {
    const res = await getPromoterLevels()
    levels.value = res.items || []
  } catch (error) {
    console.error('Failed to load levels:', error)
  }
}

// Load promoters
async function loadPromoters() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize
    }
    
    if (searchForm.value.keyword) {
      params.keyword = searchForm.value.keyword
    }
    if (searchForm.value.status) {
      params.status = searchForm.value.status
    }
    if (searchForm.value.level) {
      params.level = searchForm.value.level
    }
    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }

    const res = await getPromoterList(params)
    promoters.value = res.items || []
    pagination.value.total = res.total
  } catch (error: any) {
    ElMessage.error(error.message || '加载推广员列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  pagination.value.page = 1
  loadPromoters()
}

// Reset
function handleReset() {
  searchForm.value = {
    keyword: '',
    status: '',
    level: ''
  }
  dateRange.value = null
  handleSearch()
}

// Page change
function handlePageChange(page: number) {
  pagination.value.page = page
  loadPromoters()
}

// Page size change
function handleSizeChange(size: number) {
  pagination.value.pageSize = size
  pagination.value.page = 1
  loadPromoters()
}

// View detail - navigate to detail page
function handleViewDetail(row: Promoter) {
  router.push(`/distribution/promoter/${row.id}`)
}

// Audit
function handleAudit(row: Promoter) {
  currentPromoterId.value = row.id
  auditFormMode.value = 'audit'
  auditFormVisible.value = true
}

// Change level
function handleChangeLevel(row: Promoter) {
  currentPromoterId.value = row.id
  auditFormMode.value = 'level'
  auditFormVisible.value = true
}

// Disable
function handleDisable(row: Promoter) {
  currentPromoterId.value = row.id
  auditFormMode.value = 'disable'
  auditFormVisible.value = true
}

// Export
async function handleExport() {
  exportLoading.value = true
  try {
    const params: any = {}
    if (searchForm.value.keyword) params.keyword = searchForm.value.keyword
    if (searchForm.value.status) params.status = searchForm.value.status
    if (searchForm.value.level) params.level = searchForm.value.level
    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }

    const blob = await exportPromoters(params)
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `推广员列表_${new Date().toISOString().slice(0, 10)}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
    ElMessage.success('导出成功')
  } catch (error: any) {
    ElMessage.error(error.message || '导出失败')
  } finally {
    exportLoading.value = false
  }
}

// On audit success
function onAuditSuccess() {
  loadPromoters()
}

onMounted(() => {
  loadLevels()
  loadPromoters()
})
</script>


<style scoped>
.promoter-list {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-form {
  margin-bottom: 20px;
}

.promoter-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.info-text {
  flex: 1;
  min-width: 0;
}

.info-text .name {
  font-weight: 500;
  color: #303133;
}

.info-text .phone {
  font-size: 12px;
  color: #909399;
}

.money {
  font-weight: 500;
  color: #f56c6c;
}

.money.success {
  color: #67c23a;
}

.id-truncate {
  font-family: monospace;
  font-size: 12px;
  color: #606266;
  cursor: pointer;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
