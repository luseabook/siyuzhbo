<template>
  <div class="spread-customer-page">
    <!-- 搜索筛选区 -->
    <el-card class="search-card" shadow="never">
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="关键词">
          <el-input v-model="searchForm.keyword" placeholder="昵称/手机号" clearable style="width: 180px" />
        </el-form-item>
        <el-form-item label="推广员">
          <el-select v-model="searchForm.promoter_id" placeholder="选择推广员" clearable filterable remote :remote-method="searchPromoters" style="width: 180px">
            <el-option v-for="item in promoterOptions" :key="item.id" :label="item.nickname" :value="item.id">
              <div class="promoter-option">
                <el-avatar :src="item.avatar" :size="24" />
                <span style="margin-left: 8px">{{ item.nickname }}</span>
                <span style="color: #999; margin-left: 8px">{{ item.phone }}</span>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="绑定时间">
          <el-date-picker v-model="searchForm.dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" style="width: 240px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 操作按钮区 -->
    <div class="action-bar">
      <el-button type="primary" :disabled="selectedCustomers.length === 0" @click="showBatchRebindDialog">
        批量换绑 ({{ selectedCustomers.length }})
      </el-button>
      <el-button type="danger" :disabled="selectedCustomers.length === 0" @click="handleBatchClear">
        批量清除绑定 ({{ selectedCustomers.length }})
      </el-button>
    </div>

    <!-- 客户列表 -->
    <el-card shadow="never">
      <el-table :data="customerList" v-loading="loading" @selection-change="handleSelectionChange" row-key="id">
        <el-table-column type="selection" width="55" />
        <el-table-column label="客户信息" min-width="200">
          <template #default="{ row }">
            <div class="user-info">
              <el-avatar :src="row.avatar" :size="40">
                <el-icon><User /></el-icon>
              </el-avatar>
              <div class="user-detail">
                <div class="nickname">{{ row.nickname || '未设置昵称' }}</div>
                <div class="phone">{{ row.phone || '-' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="当前推广员" min-width="150">
          <template #default="{ row }">
            <span v-if="row.spread_name">{{ row.spread_name }}</span>
            <span v-else style="color: #999">无</span>
          </template>
        </el-table-column>
        <el-table-column label="绑定时间" prop="spread_time" min-width="160">
          <template #default="{ row }">
            <span v-if="row.spread_time">{{ formatTime(row.spread_time) }}</span>
            <span v-else style="color: #999">-</span>
          </template>
        </el-table-column>
        <el-table-column label="消费金额" prop="total_consume" min-width="100">
          <template #default="{ row }">
            ¥{{ formatMoney(row.total_consume) }}
          </template>
        </el-table-column>
        <el-table-column label="注册时间" prop="created_at" min-width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="showRebindDialog(row)">换绑</el-button>
            <el-button link type="danger" @click="handleClearSingle(row)" v-if="row.spread_uid">清除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrapper">
        <el-pagination v-model:current-page="pagination.page" v-model:page-size="pagination.pageSize" :total="pagination.total" :page-sizes="[10, 20, 50, 100]" layout="total, sizes, prev, pager, next, jumper" @size-change="fetchCustomerList" @current-change="fetchCustomerList" />
      </div>
    </el-card>

    <!-- 换绑弹窗 -->
    <el-dialog v-model="rebindDialogVisible" :title="isBatchRebind ? '批量换绑推广员' : '换绑推广员'" width="500px">
      <el-form :model="rebindForm" label-width="100px">
        <el-form-item label="选择新推广员" required>
          <el-select v-model="rebindForm.new_promoter_id" placeholder="搜索推广员" clearable filterable remote :remote-method="searchPromoters" style="width: 100%">
            <el-option v-for="item in promoterOptions" :key="item.id" :label="item.nickname" :value="item.id">
              <div class="promoter-option">
                <el-avatar :src="item.avatar" :size="24" />
                <span style="margin-left: 8px">{{ item.nickname }}</span>
                <span style="color: #999; margin-left: 8px">{{ item.phone }}</span>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="rebindForm.remark" type="textarea" :rows="3" placeholder="请输入换绑原因（选填）" />
        </el-form-item>
      </el-form>
      <div class="affected-info" v-if="isBatchRebind">
        将影响 <span class="count">{{ selectedCustomers.length }}</span> 个客户
      </div>
      <template #footer>
        <el-button @click="rebindDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="rebindLoading" @click="handleRebind">确认换绑</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { User } from '@element-plus/icons-vue'
import request from '@/utils/request'

interface SpreadCustomer {
  id: string
  nickname: string
  avatar: string
  phone: string
  spread_uid: string
  spread_name: string
  spread_time: string | null
  total_consume: number | string
  created_at: string
}

interface Promoter {
  id: string
  nickname: string
  avatar: string
  phone: string
}

const loading = ref(false)
const customerList = ref<SpreadCustomer[]>([])
const selectedCustomers = ref<SpreadCustomer[]>([])
const promoterOptions = ref<Promoter[]>([])

const searchForm = reactive({
  keyword: '',
  promoter_id: '',
  dateRange: [] as string[]
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

const rebindDialogVisible = ref(false)
const isBatchRebind = ref(false)
const rebindLoading = ref(false)
const currentCustomer = ref<SpreadCustomer | null>(null)

const rebindForm = reactive({
  new_promoter_id: '',
  remark: ''
})

onMounted(() => {
  fetchCustomerList()
})

async function fetchCustomerList() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      page_size: pagination.pageSize
    }
    if (searchForm.keyword) params.keyword = searchForm.keyword
    if (searchForm.promoter_id) params.promoter_id = searchForm.promoter_id
    if (searchForm.dateRange?.length === 2) {
      params.start_time = searchForm.dateRange[0]
      params.end_time = searchForm.dateRange[1]
    }

    const res = await request.get('/distribution/spread-customers', { params })
    customerList.value = res.list || []
    pagination.total = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '获取客户列表失败')
  } finally {
    loading.value = false
  }
}

async function searchPromoters(query: string) {
  if (!query) {
    promoterOptions.value = []
    return
  }
  try {
    const res = await request.get('/distribution/promoters', {
      params: { keyword: query, page: 1, page_size: 20 }
    })
    // 后端返回 items 而不是 list
    promoterOptions.value = (res.items || res.data?.list || []).map((item: any) => ({
      id: item.id,
      nickname: item.nickname || item.name || item.member_name || '未知',
      avatar: item.avatar || item.member_avatar || '',
      phone: item.phone || item.member_phone || ''
    }))
  } catch (error) {
    promoterOptions.value = []
  }
}

function handleSearch() {
  pagination.page = 1
  fetchCustomerList()
}

function handleReset() {
  searchForm.keyword = ''
  searchForm.promoter_id = ''
  searchForm.dateRange = []
  pagination.page = 1
  fetchCustomerList()
}

function handleSelectionChange(selection: SpreadCustomer[]) {
  selectedCustomers.value = selection
}

function showRebindDialog(customer: SpreadCustomer) {
  currentCustomer.value = customer
  isBatchRebind.value = false
  rebindForm.new_promoter_id = ''
  rebindForm.remark = ''
  rebindDialogVisible.value = true
}

function showBatchRebindDialog() {
  if (selectedCustomers.value.length === 0) {
    ElMessage.warning('请选择要换绑的客户')
    return
  }
  currentCustomer.value = null
  isBatchRebind.value = true
  rebindForm.new_promoter_id = ''
  rebindForm.remark = ''
  rebindDialogVisible.value = true
}

async function handleRebind() {
  if (!rebindForm.new_promoter_id) {
    ElMessage.warning('请选择新推广员')
    return
  }

  rebindLoading.value = true
  try {
    if (isBatchRebind.value) {
      await request.post('/distribution/customers/batch-rebind', {
        customer_ids: selectedCustomers.value.map(c => c.id),
        new_promoter_id: rebindForm.new_promoter_id,
        remark: rebindForm.remark
      })
      ElMessage.success('批量换绑成功')
    } else if (currentCustomer.value) {
      await request.post(`/distribution/customers/${currentCustomer.value.id}/rebind`, {
        new_promoter_id: rebindForm.new_promoter_id,
        remark: rebindForm.remark
      })
      ElMessage.success('换绑成功')
    }
    rebindDialogVisible.value = false
    fetchCustomerList()
  } catch (error: any) {
    ElMessage.error(error.message || '换绑失败')
  } finally {
    rebindLoading.value = false
  }
}

async function handleClearSingle(customer: SpreadCustomer) {
  try {
    await ElMessageBox.confirm(`确定要清除客户"${customer.nickname}"的推广关系吗？`, '提示', {
      type: 'warning'
    })
    await request.post(`/distribution/customers/${customer.id}/clear`)
    ElMessage.success('清除成功')
    fetchCustomerList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '清除失败')
    }
  }
}

async function handleBatchClear() {
  if (selectedCustomers.value.length === 0) {
    ElMessage.warning('请选择要清除绑定的客户')
    return
  }

  try {
    await ElMessageBox.confirm(`确定要清除选中的 ${selectedCustomers.value.length} 个客户的推广关系吗？`, '提示', {
      type: 'warning'
    })
    await request.post('/distribution/customers/batch-clear', {
      customer_ids: selectedCustomers.value.map(c => c.id)
    })
    ElMessage.success('批量清除成功')
    fetchCustomerList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '批量清除失败')
    }
  }
}

function formatMoney(value: number | string) {
  const num = Number(value || 0)
  return Number.isFinite(num) ? num.toFixed(2) : '0.00'
}

function formatTime(time: string | null) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}
</script>

<style lang="scss" scoped>
.spread-customer-page {
  .search-card {
    margin-bottom: 16px;
  }

  .action-bar {
    margin-bottom: 16px;
  }

  .user-info {
    display: flex;
    align-items: center;
    gap: 12px;

    .user-detail {
      .nickname {
        font-weight: 500;
      }
      .phone {
        font-size: 12px;
        color: #999;
      }
    }
  }

  .promoter-option {
    display: flex;
    align-items: center;
  }

  .pagination-wrapper {
    margin-top: 16px;
    display: flex;
    justify-content: flex-end;
  }

  .affected-info {
    padding: 12px;
    background: #f5f7fa;
    border-radius: 4px;
    text-align: center;
    color: #606266;

    .count {
      color: #409eff;
      font-weight: bold;
      font-size: 18px;
    }
  }
}
</style>
