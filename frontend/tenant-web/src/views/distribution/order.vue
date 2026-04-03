<template>
  <div class="promotion-order-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>推广订单</span>
          <el-button type="primary" @click="handleExport" :loading="exportLoading">
            <el-icon><Download /></el-icon>
            导出
          </el-button>
        </div>
      </template>

      <!-- 搜索筛选 -->
      <el-form :model="searchForm" inline class="search-form">
        <el-form-item label="订单号">
          <el-input
            v-model="searchForm.order_no"
            placeholder="请输入订单号"
            clearable
            style="width: 180px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="推广员">
          <el-input
            v-model="searchForm.promoter_keyword"
            placeholder="姓名/手机号"
            clearable
            style="width: 150px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="佣金状态">
          <el-select v-model="searchForm.commission_status" placeholder="全部状态" clearable style="width: 120px">
            <el-option label="待结算" value="pending" />
            <el-option label="已结算" value="settled" />
            <el-option label="已提现" value="withdrawn" />
            <el-option label="已回滚" value="rolled_back" />
          </el-select>
        </el-form-item>
        <el-form-item label="佣金等级">
          <el-select v-model="searchForm.commission_level" placeholder="全部等级" clearable style="width: 120px">
            <el-option label="一级佣金" :value="1" />
            <el-option label="二级佣金" :value="2" />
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
      <el-table :data="orders" v-loading="loading" border>
        <el-table-column prop="order_no" label="订单号" min-width="180">
          <template #default="{ row }">
            <span class="order-no">{{ row.order_no }}</span>
          </template>
        </el-table-column>
        <el-table-column label="订单金额" width="120">
          <template #default="{ row }">
            <span class="money">¥{{ formatMoney(getOrderAmount(row)) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="买家" width="120">
          <template #default="{ row }">
            <span>{{ row.buyer_name || row.member_nickname || row.member_phone || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="推广员" min-width="150">
          <template #default="{ row }">
            <div class="promoter-info">
              <span class="name">{{ getPromoterName(row) }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="佣金等级" width="100">
          <template #default="{ row }">
            <el-tag :type="getOrderCommissionLevel(row) === 1 ? 'primary' : 'success'" size="small">
              {{ getCommissionLevelLabel(getOrderCommissionLevel(row)) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="佣金金额" width="120">
          <template #default="{ row }">
            <span class="money commission">¥{{ formatMoney(getCommissionAmount(row)) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="佣金状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getCommissionStatusType(row.commission_status || row.status)" size="small">
              {{ getCommissionStatusLabel(row.commission_status || row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="下单时间" width="170" />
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
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, Download } from '@element-plus/icons-vue'
import {
  getPromotionOrderList,
  exportPromotionOrders,
  getCommissionStatusLabel,
  getCommissionStatusType,
  getCommissionLevelLabel,
  type PromotionOrder
} from '@/api/distribution'

interface PromotionOrderCompat extends PromotionOrder {
  member_nickname?: string
  member_phone?: string
  spread_uid?: string
  spread_name?: string
  spread_two_uid?: string
  spread_two_name?: string
  total_amount?: number | string
  pay_amount?: number | string
  one_brokerage?: number | string
  two_brokerage?: number | string
  status?: string
}

// Search form
const searchForm = ref({
  order_no: '',
  promoter_keyword: '',
  commission_status: '',
  commission_level: undefined as number | undefined
})
const dateRange = ref<[string, string] | null>(null)

// Data
const orders = ref<PromotionOrderCompat[]>([])
const loading = ref(false)
const exportLoading = ref(false)

// Pagination
const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0
})

function toNumber(value: number | string | undefined): number {
  const num = Number(value ?? 0)
  return Number.isFinite(num) ? num : 0
}

function formatMoney(value: number | string | undefined): string {
  return toNumber(value).toFixed(2)
}

function getOrderCommissionLevel(row: PromotionOrderCompat): number {
  if (row.commission_level) {
    return row.commission_level
  }
  if (toNumber(row.one_brokerage) > 0) {
    return 1
  }
  if (toNumber(row.two_brokerage) > 0) {
    return 2
  }
  return 1
}

function getCommissionAmount(row: PromotionOrderCompat): number {
  if (row.commission_amount !== undefined) {
    return toNumber(row.commission_amount)
  }
  return getOrderCommissionLevel(row) === 2 ? toNumber(row.two_brokerage) : toNumber(row.one_brokerage)
}

function getOrderAmount(row: PromotionOrderCompat): number {
  return row.order_amount !== undefined ? toNumber(row.order_amount) : toNumber(row.pay_amount ?? row.total_amount)
}

function getPromoterName(row: PromotionOrderCompat): string {
  return row.promoter_name || row.spread_name || row.spread_two_name || '-'
}

// Load orders
async function loadOrders() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize
    }
    
    if (searchForm.value.order_no) {
      params.order_no = searchForm.value.order_no
    }
    if (searchForm.value.promoter_keyword) {
      params.promoter_keyword = searchForm.value.promoter_keyword
    }
    if (searchForm.value.commission_status) {
      params.commission_status = searchForm.value.commission_status
    }
    if (searchForm.value.commission_level) {
      params.commission_level = searchForm.value.commission_level
    }
    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }

    const res = await getPromotionOrderList(params)
    orders.value = res.list || res.items || []
    pagination.value.total = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '加载推广订单列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  pagination.value.page = 1
  loadOrders()
}

// Reset
function handleReset() {
  searchForm.value = {
    order_no: '',
    promoter_keyword: '',
    commission_status: '',
    commission_level: undefined
  }
  dateRange.value = null
  handleSearch()
}

// Page change
function handlePageChange(page: number) {
  pagination.value.page = page
  loadOrders()
}

// Page size change
function handleSizeChange(size: number) {
  pagination.value.pageSize = size
  pagination.value.page = 1
  loadOrders()
}

// Export
async function handleExport() {
  exportLoading.value = true
  try {
    const params: any = {}
    if (searchForm.value.order_no) params.order_no = searchForm.value.order_no
    if (searchForm.value.promoter_keyword) params.promoter_keyword = searchForm.value.promoter_keyword
    if (searchForm.value.commission_status) params.commission_status = searchForm.value.commission_status
    if (searchForm.value.commission_level) params.commission_level = searchForm.value.commission_level
    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }

    const blob = await exportPromotionOrders(params)
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `推广订单_${new Date().toISOString().slice(0, 10)}.csv`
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

onMounted(() => {
  loadOrders()
})
</script>

<style scoped>
.promotion-order-list {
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

.order-no {
  font-family: monospace;
  color: #409eff;
  cursor: pointer;
}

.order-no:hover {
  text-decoration: underline;
}

.promoter-info {
  display: flex;
  flex-direction: column;
}

.promoter-info .name {
  font-weight: 500;
  color: #303133;
}

.money {
  font-weight: 500;
  color: #303133;
}

.money.commission {
  color: #f56c6c;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
