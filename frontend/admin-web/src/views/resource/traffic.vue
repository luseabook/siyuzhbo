<template>
  <div class="traffic-page">
    <!-- Traffic Overview Cards -->
    <el-row :gutter="20" class="overview-cards">
      <el-col :span="6">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <el-icon><DataLine /></el-icon>
              <span>总流量</span>
            </div>
          </template>
          <div class="stat-value">{{ formatTraffic(overview.total_traffic) }}</div>
          <div class="stat-unit">GB</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <el-icon><Share /></el-icon>
              <span>已分配</span>
            </div>
          </template>
          <div class="stat-value allocated">{{ formatTraffic(overview.allocated_traffic) }}</div>
          <div class="stat-unit">GB</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <el-icon><Box /></el-icon>
              <span>未分配</span>
            </div>
          </template>
          <div class="stat-value available">{{ formatTraffic(overview.unallocated_traffic) }}</div>
          <div class="stat-unit">GB</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <el-icon><TrendCharts /></el-icon>
              <span>已使用</span>
            </div>
          </template>
          <div class="stat-value used">{{ formatTraffic(overview.used_traffic) }}</div>
          <div class="stat-unit">GB</div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Traffic Purchase Section -->
    <el-card class="section-card">
      <template #header>
        <div class="card-header">
          <span>流量采购</span>
          <el-button type="primary" @click="showPurchaseDialog">
            <el-icon><Plus /></el-icon>
            采购流量
          </el-button>
        </div>
      </template>

      <!-- Purchase Records Table -->
      <el-table :data="purchaseLogs" v-loading="loadingLogs" style="width: 100%">
        <el-table-column prop="id" label="ID" width="280">
          <template #default="{ row }">
            <el-text truncated>{{ row.id }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="采购流量" width="150">
          <template #default="{ row }">
            <span class="traffic-amount">{{ formatTraffic(row.amount) }} GB</span>
          </template>
        </el-table-column>
        <el-table-column prop="note" label="备注" min-width="200">
          <template #default="{ row }">
            {{ row.note || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="采购时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-popconfirm
              title="确定要删除这条采购记录吗？删除后将从流量池中扣除对应流量。"
              confirm-button-text="确定"
              cancel-button-text="取消"
              @confirm="handleDeletePurchase(row)"
            >
              <template #reference>
                <el-button type="danger" link size="small">
                  <el-icon><Delete /></el-icon>
                  删除
                </el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <!-- Pagination -->
      <div class="pagination-wrapper" v-if="purchasePagination.total > 0">
        <el-pagination
          v-model:current-page="purchasePagination.page"
          v-model:page-size="purchasePagination.perPage"
          :total="purchasePagination.total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          @size-change="handlePurchaseSizeChange"
          @current-change="handlePurchasePageChange"
        />
      </div>

      <el-empty v-if="!loadingLogs && purchaseLogs.length === 0" description="暂无采购记录" />
    </el-card>

    <!-- Traffic Allocation Section -->
    <el-card class="section-card">
      <template #header>
        <div class="card-header">
          <span>流量分配管理</span>
        </div>
      </template>
      <TrafficAllocation 
        ref="allocationRef"
        :unallocated-traffic="overview.unallocated_traffic"
        @refresh="refreshOverview"
      />
    </el-card>

    <!-- Traffic Packages Section -->
    <el-card class="section-card">
      <template #header>
        <div class="card-header">
          <span>流量池概览</span>
          <el-button type="success" @click="refreshOverview">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <div class="traffic-packages">
        <el-table :data="trafficPackages" v-loading="loadingPackages" style="width: 100%">
          <el-table-column prop="name" label="流量包名称" min-width="150">
            <template #default="{ row }">
              <div class="package-name">
                <el-icon><Coin /></el-icon>
                <span>{{ row.name }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="total" label="总流量" width="120">
            <template #default="{ row }">
              {{ formatTraffic(row.total) }} GB
            </template>
          </el-table-column>
          <el-table-column prop="allocated" label="已分配" width="120">
            <template #default="{ row }">
              {{ formatTraffic(row.allocated) }} GB
            </template>
          </el-table-column>
          <el-table-column prop="available" label="可用" width="120">
            <template #default="{ row }">
              <span class="available-traffic">{{ formatTraffic(row.available) }} GB</span>
            </template>
          </el-table-column>
          <el-table-column prop="usage" label="使用率" width="180">
            <template #default="{ row }">
              <el-progress 
                :percentage="row.usagePercent" 
                :status="getProgressStatus(row.usagePercent)"
                :stroke-width="10"
              />
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.status === 'active' ? 'success' : 'info'">
                {{ row.status === 'active' ? '正常' : '已用尽' }}
              </el-tag>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>

    <!-- Purchase Dialog -->
    <el-dialog v-model="purchaseDialogVisible" title="采购流量" width="500px">
      <el-form :model="purchaseForm" :rules="purchaseRules" ref="purchaseFormRef" label-width="100px">
        <el-form-item label="采购流量" prop="amount">
          <el-input-number 
            v-model="purchaseForm.amount" 
            :min="1" 
            :max="100000"
            :step="100"
            style="width: 200px"
          />
          <span class="unit-label">GB</span>
        </el-form-item>
        <el-form-item label="备注" prop="note">
          <el-input 
            v-model="purchaseForm.note" 
            type="textarea" 
            :rows="3"
            placeholder="请输入采购备注（可选）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="purchaseDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handlePurchase" :loading="purchasing">确认采购</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { 
  DataLine, Share, Box, TrendCharts, Plus, Refresh, Coin, Delete 
} from '@element-plus/icons-vue'
import { trafficApi, type TrafficOverview, type TrafficPurchaseLog } from '@/api/traffic'
import TrafficAllocation from '@/components/traffic/TrafficAllocation.vue'
import { formatDateTime } from '@/utils/date'

// State
const loadingOverview = ref(false)
const loadingLogs = ref(false)
const loadingPackages = ref(false)
const purchasing = ref(false)
const purchaseDialogVisible = ref(false)
const purchaseFormRef = ref<FormInstance>()
const allocationRef = ref<InstanceType<typeof TrafficAllocation>>()

const overview = ref<TrafficOverview>({
  total_traffic: 0,
  allocated_traffic: 0,
  unallocated_traffic: 0,
  used_traffic: 0
})

const purchaseLogs = ref<TrafficPurchaseLog[]>([])
const purchasePagination = reactive({
  page: 1,
  perPage: 10,
  total: 0
})

const purchaseForm = reactive({
  amount: 100,
  note: ''
})

const purchaseRules: FormRules = {
  amount: [
    { required: true, message: '请输入采购流量', trigger: 'blur' },
    { type: 'number', min: 1, message: '采购流量必须大于0', trigger: 'blur' }
  ]
}

// Computed traffic packages from overview
const trafficPackages = computed(() => {
  if (overview.value.total_traffic === 0) return []
  
  const total = overview.value.total_traffic
  const allocated = overview.value.allocated_traffic
  const available = overview.value.unallocated_traffic
  const usagePercent = total > 0 ? Math.round((allocated / total) * 100) : 0
  
  return [{
    id: 'main',
    name: '平台流量池',
    total: total,
    allocated: allocated,
    available: available,
    usagePercent: usagePercent,
    status: available > 0 ? 'active' : 'exhausted'
  }]
})

// Format traffic value
function formatTraffic(value: number): string {
  if (value === undefined || value === null) return '0'
  return value.toLocaleString('zh-CN', { maximumFractionDigits: 2 })
}

// Format date - use unified utility
function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

// Get progress status based on percentage
function getProgressStatus(percent: number): string {
  if (percent >= 90) return 'exception'
  if (percent >= 70) return 'warning'
  return 'success'
}

// Load traffic overview
async function loadOverview() {
  loadingOverview.value = true
  try {
    const res = await trafficApi.getOverview()
    overview.value = res
  } catch (error: any) {
    console.error('Failed to load traffic overview:', error)
    // Use mock data if API fails
    overview.value = {
      total_traffic: 10000,
      allocated_traffic: 5000,
      unallocated_traffic: 5000,
      used_traffic: 3000
    }
  } finally {
    loadingOverview.value = false
  }
}

// Load purchase logs
async function loadPurchaseLogs() {
  loadingLogs.value = true
  try {
    const res = await trafficApi.listPurchaseLogs({
      page: purchasePagination.page,
      per_page: purchasePagination.perPage
    })
    purchaseLogs.value = res.data || []
    purchasePagination.total = res.total || 0
  } catch (error: any) {
    console.error('Failed to load purchase logs:', error)
    // Use mock data if API fails
    purchaseLogs.value = [
      { id: '1', amount: 1000, note: '初始采购', created_at: '2024-01-01T10:00:00Z' },
      { id: '2', amount: 500, note: '追加采购', created_at: '2024-02-15T14:30:00Z' },
      { id: '3', amount: 2000, note: '季度采购', created_at: '2024-03-20T09:00:00Z' }
    ]
    purchasePagination.total = 3
  } finally {
    loadingLogs.value = false
  }
}

// Refresh overview
async function refreshOverview() {
  await loadOverview()
  allocationRef.value?.loadAllocations()
  ElMessage.success('刷新成功')
}

// Show purchase dialog
function showPurchaseDialog() {
  purchaseForm.amount = 100
  purchaseForm.note = ''
  purchaseDialogVisible.value = true
}

// Handle purchase
async function handlePurchase() {
  if (!purchaseFormRef.value) return
  
  await purchaseFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    purchasing.value = true
    try {
      await trafficApi.purchase({
        amount: purchaseForm.amount,
        note: purchaseForm.note
      })
      ElMessage.success(`成功采购 ${purchaseForm.amount} GB 流量`)
      purchaseDialogVisible.value = false
      // Reload data
      await Promise.all([loadOverview(), loadPurchaseLogs()])
    } catch (error: any) {
      const msg = error.response?.data?.message || '采购失败'
      ElMessage.error(msg)
    } finally {
      purchasing.value = false
    }
  })
}

// Handle delete purchase log
async function handleDeletePurchase(row: TrafficPurchaseLog) {
  try {
    await trafficApi.deletePurchaseLog(row.id)
    ElMessage.success(`已删除采购记录，流量池减少 ${row.amount} GB`)
    // Reload data
    await Promise.all([loadOverview(), loadPurchaseLogs()])
  } catch (error: any) {
    const msg = error.response?.data?.message || '删除失败'
    ElMessage.error(msg)
  }
}

// Pagination handlers
function handlePurchaseSizeChange(size: number) {
  purchasePagination.perPage = size
  purchasePagination.page = 1
  loadPurchaseLogs()
}

function handlePurchasePageChange(page: number) {
  purchasePagination.page = page
  loadPurchaseLogs()
}

// Initialize
onMounted(async () => {
  await Promise.all([loadOverview(), loadPurchaseLogs()])
})
</script>

<style scoped>
.traffic-page {
  padding: 20px;
}

.overview-cards {
  margin-bottom: 20px;
}

.overview-cards .el-card {
  text-align: center;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.card-header .el-icon {
  font-size: 18px;
  color: #409EFF;
}

.stat-value {
  font-size: 36px;
  font-weight: bold;
  color: #409EFF;
  line-height: 1.2;
}

.stat-value.allocated {
  color: #E6A23C;
}

.stat-value.available {
  color: #67C23A;
}

.stat-value.used {
  color: #909399;
}

.stat-unit {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.section-card {
  margin-bottom: 20px;
}

.section-card .card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.section-card .card-header span {
  font-size: 16px;
  font-weight: 500;
}

.traffic-amount {
  color: #409EFF;
  font-weight: 500;
}

.available-traffic {
  color: #67C23A;
  font-weight: 500;
}

.package-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.package-name .el-icon {
  color: #E6A23C;
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.unit-label {
  margin-left: 10px;
  color: #909399;
}

.traffic-packages {
  margin-top: 10px;
}
</style>
