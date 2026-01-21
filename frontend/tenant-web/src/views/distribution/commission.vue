<template>
  <div class="commission-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>佣金记录</span>
        </div>
      </template>

      <!-- 搜索筛选 -->
      <el-form :model="searchForm" inline class="search-form">
        <el-form-item label="用户ID">
          <el-input v-model="searchForm.uid" placeholder="用户ID" clearable style="width: 150px" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="searchForm.type" placeholder="全部类型" clearable style="width: 120px">
            <el-option label="推广佣金" value="spread" />
            <el-option label="订单佣金" value="order" />
            <el-option label="提现" value="extract" />
          </el-select>
        </el-form-item>
        <el-form-item label="收支">
          <el-select v-model="searchForm.pm" placeholder="全部" clearable style="width: 100px">
            <el-option label="收入" :value="1" />
            <el-option label="支出" :value="0" />
          </el-select>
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
      <el-table :data="brokerageList" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column label="用户" min-width="150">
          <template #default="{ row }">
            <div class="user-info">
              <span class="name">{{ row.nickname || row.uid }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getTypeTagType(row.type)" size="small">
              {{ getTypeLabel(row.type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="金额" width="120">
          <template #default="{ row }">
            <span :class="['money', row.pm === 1 ? 'income' : 'expense']">
              {{ row.pm === 1 ? '+' : '-' }}¥{{ formatMoney(row.number) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="变动后余额" width="120">
          <template #default="{ row }">
            <span class="money">¥{{ formatMoney(row.balance) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="mark" label="备注" min-width="200" show-overflow-tooltip />
        <el-table-column prop="created_at" label="时间" width="170" />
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
import { Search } from '@element-plus/icons-vue'
import request from '@/utils/request'

interface BrokerageRecord {
  id: string
  uid: string
  nickname?: string
  type: string
  pm: number
  number: number
  balance: number
  mark: string
  created_at: string
}

// Search form
const searchForm = ref({
  uid: '',
  type: '',
  pm: undefined as number | undefined
})

// Data
const brokerageList = ref<BrokerageRecord[]>([])
const loading = ref(false)

// Pagination
const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0
})

// Format money
function formatMoney(value: number): string {
  return (value || 0).toFixed(2)
}

// Get type label
function getTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    spread: '推广佣金',
    order: '订单佣金',
    extract: '提现',
    recharge: '充值',
    system: '系统调整'
  }
  return labels[type] || type
}

// Get type tag type
function getTypeTagType(type: string): 'primary' | 'success' | 'warning' | 'danger' | 'info' {
  const types: Record<string, 'primary' | 'success' | 'warning' | 'danger' | 'info'> = {
    spread: 'primary',
    order: 'success',
    extract: 'warning',
    recharge: 'info',
    system: 'danger'
  }
  return types[type] || 'info'
}

// Load brokerage list
async function loadBrokerageList() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize
    }
    
    if (searchForm.value.uid) {
      params.uid = searchForm.value.uid
    }
    if (searchForm.value.type) {
      params.type = searchForm.value.type
    }
    if (searchForm.value.pm !== undefined) {
      params.pm = searchForm.value.pm
    }

    const res = await request.get('/distribution/brokerages', { params })
    brokerageList.value = res.list || []
    pagination.value.total = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '加载佣金记录失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  pagination.value.page = 1
  loadBrokerageList()
}

// Reset
function handleReset() {
  searchForm.value = {
    uid: '',
    type: '',
    pm: undefined
  }
  handleSearch()
}

// Page change
function handlePageChange(page: number) {
  pagination.value.page = page
  loadBrokerageList()
}

// Page size change
function handleSizeChange(size: number) {
  pagination.value.pageSize = size
  pagination.value.page = 1
  loadBrokerageList()
}

onMounted(() => {
  loadBrokerageList()
})
</script>

<style scoped>
.commission-page {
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

.user-info {
  display: flex;
  flex-direction: column;
}

.user-info .name {
  font-weight: 500;
  color: #303133;
}

.money {
  font-weight: 500;
}

.money.income {
  color: #67c23a;
}

.money.expense {
  color: #f56c6c;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
