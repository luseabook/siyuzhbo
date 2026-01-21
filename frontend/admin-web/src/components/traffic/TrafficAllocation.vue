<template>
  <div class="traffic-allocation">
    <!-- Allocation Header -->
    <div class="allocation-header">
      <el-button type="primary" @click="showAllocateDialog">
        <el-icon><Plus /></el-icon>
        分配流量
      </el-button>
      <el-button @click="loadAllocations">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <!-- Allocations Table -->
    <el-table :data="allocations" v-loading="loading" style="width: 100%">
      <el-table-column prop="tenant_name" label="租户名称" min-width="150">
        <template #default="{ row }">
          <div class="tenant-info">
            <el-icon><OfficeBuilding /></el-icon>
            <span>{{ row.tenant_name || row.tenant_id }}</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="amount" label="分配流量" width="120">
        <template #default="{ row }">
          <span class="traffic-value">{{ formatTraffic(row.amount) }} GB</span>
        </template>
      </el-table-column>
      <el-table-column prop="used" label="已使用" width="120">
        <template #default="{ row }">
          <span class="used-value">{{ formatTraffic(row.used) }} GB</span>
        </template>
      </el-table-column>
      <el-table-column label="剩余流量" width="120">
        <template #default="{ row }">
          <span :class="['remaining-value', { warning: (row.amount - row.used) < 100 }]">
            {{ formatTraffic(row.amount - row.used) }} GB
          </span>
        </template>
      </el-table-column>
      <el-table-column label="使用率" width="180">
        <template #default="{ row }">
          <el-progress 
            :percentage="getUsagePercent(row)" 
            :status="getProgressStatus(getUsagePercent(row))"
            :stroke-width="10"
          />
        </template>
      </el-table-column>
      <el-table-column prop="allocated_at" label="分配时间" width="160">
        <template #default="{ row }">
          {{ formatDate(row.allocated_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link size="small" @click="showAdjustDialog(row)">
            <el-icon><Edit /></el-icon>
            调整
          </el-button>
          <el-button type="success" link size="small" @click="showConsumptionDialog(row)">
            <el-icon><DataLine /></el-icon>
            消费记录
          </el-button>
          <el-button type="warning" link size="small" @click="checkAlert(row)">
            <el-icon><Bell /></el-icon>
            预警
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-empty v-if="!loading && allocations.length === 0" description="暂无流量分配记录" />

    <!-- Allocate Dialog -->
    <el-dialog v-model="allocateDialogVisible" title="分配流量" width="500px">
      <el-form :model="allocateForm" :rules="allocateRules" ref="allocateFormRef" label-width="100px">
        <el-form-item label="选择租户" prop="tenant_id">
          <el-select
            v-model="allocateForm.tenant_id" 
            filterable 
            placeholder="请选择租户"
            style="width: 100%"
            @change="onTenantChange"
          >
            <el-option 
              v-for="tenant in tenantList" 
              :key="tenant.id" 
              :label="tenant.name" 
              :value="tenant.id"
            >
              <span>{{ tenant.name }}</span>
              <span class="tenant-status">
                <el-tag :type="getStatusType(tenant.status)" size="small">
                  {{ getStatusText(tenant.status) }}
                </el-tag>
              </span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="预付费余额" v-if="selectedTenantBalance !== null">
          <span :class="['balance-value', { low: selectedTenantBalance < 100 }]">
            ¥ {{ selectedTenantBalance.toFixed(2) }}
          </span>
        </el-form-item>
        <el-form-item label="当前流量" v-if="selectedTenantTraffic">
          <span class="current-traffic">{{ formatTraffic(selectedTenantTraffic.amount) }} GB</span>
          <span class="traffic-detail">（已使用 {{ formatTraffic(selectedTenantTraffic.used) }} GB）</span>
        </el-form-item>
        <el-form-item label="分配流量" prop="amount">
          <el-input-number 
            v-model="allocateForm.amount" 
            :min="1" 
            :max="Math.max(1, maxAllocatable)"
            :step="10"
            style="width: 200px"
          />
          <span class="unit-label">GB</span>
          <div class="max-hint">可分配: {{ formatTraffic(maxAllocatable) }} GB</div>
        </el-form-item>
        <el-form-item label="流量单价">
          <span class="price-value">¥ {{ trafficPrice.toFixed(2) }} / GB</span>
        </el-form-item>
        <el-form-item label="预计费用">
          <span :class="['cost-value', { exceed: allocateCost > (selectedTenantBalance || 0) }]">
            ¥ {{ allocateCost.toFixed(2) }}
          </span>
          <span v-if="allocateCost > (selectedTenantBalance || 0)" class="cost-warning">
            （余额不足）
          </span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="allocateDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAllocate" :loading="allocating" :disabled="allocateCost > (selectedTenantBalance || 0)">确认分配</el-button>
      </template>
    </el-dialog>

    <!-- Adjust Dialog -->
    <el-dialog v-model="adjustDialogVisible" title="调整流量" width="500px">
      <el-form :model="adjustForm" :rules="adjustRules" ref="adjustFormRef" label-width="100px">
        <el-form-item label="租户">
          <span class="tenant-name">{{ adjustForm.tenant_name }}</span>
        </el-form-item>
        <el-form-item label="当前流量">
          <span class="current-traffic">{{ formatTraffic(adjustForm.current_amount) }} GB</span>
          <span class="traffic-detail">（已使用 {{ formatTraffic(adjustForm.used) }} GB）</span>
        </el-form-item>
        <el-form-item label="调整类型" prop="adjust_type">
          <el-radio-group v-model="adjustForm.adjust_type">
            <el-radio label="add">增加</el-radio>
            <el-radio label="reduce">减少</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="调整数量" prop="delta">
          <el-input-number 
            v-model="adjustForm.delta" 
            :min="1" 
            :max="Math.max(1, adjustForm.adjust_type === 'add' ? maxAllocatable : (adjustForm.current_amount - adjustForm.used))"
            :step="10"
            style="width: 200px"
          />
          <span class="unit-label">GB</span>
        </el-form-item>
        <el-form-item label="调整后">
          <span class="result-traffic">{{ formatTraffic(getAdjustedAmount()) }} GB</span>
        </el-form-item>
        <el-form-item label="调整原因" prop="reason">
          <el-input 
            v-model="adjustForm.reason" 
            type="textarea" 
            :rows="2"
            placeholder="请输入调整原因"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="adjustDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAdjust" :loading="adjusting">确认调整</el-button>
      </template>
    </el-dialog>

    <!-- Consumption Dialog -->
    <el-dialog v-model="consumptionDialogVisible" title="流量消费记录" width="700px">
      <div class="consumption-header">
        <span class="tenant-name">{{ consumptionTenant?.tenant_name }}</span>
      </div>
      <el-table :data="consumptions" v-loading="loadingConsumptions" max-height="400">
        <el-table-column prop="room_id" label="直播间ID" width="200">
          <template #default="{ row }">
            <el-text truncated>{{ row.room_id }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="消费流量" width="120">
          <template #default="{ row }">
            {{ formatTraffic(row.amount) }} GB
          </template>
        </el-table-column>
        <el-table-column prop="duration" label="时长" width="100">
          <template #default="{ row }">
            {{ formatDuration(row.duration) }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="消费时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loadingConsumptions && consumptions.length === 0" description="暂无消费记录" />
    </el-dialog>

    <!-- Alert Dialog -->
    <el-dialog v-model="alertDialogVisible" title="流量预警" width="500px">
      <div v-if="currentAlert" class="alert-content">
        <el-alert 
          :title="currentAlert.message" 
          :type="currentAlert.level === 'critical' ? 'error' : 'warning'"
          show-icon
          :closable="false"
        />
        <div class="alert-details">
          <p><strong>剩余流量:</strong> {{ formatTraffic(currentAlert.remaining) }} GB</p>
          <p><strong>预警阈值:</strong> {{ formatTraffic(currentAlert.threshold) }} GB</p>
        </div>
      </div>
      <div v-else class="no-alert">
        <el-result icon="success" title="流量正常" sub-title="当前租户流量充足，无需预警" />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { 
  Plus, Refresh, Edit, DataLine, Bell, OfficeBuilding 
} from '@element-plus/icons-vue'
import { 
  trafficApi, 
  type TrafficAllocation as TrafficAllocationData, 
  type TrafficConsumption,
  type TrafficAlert
} from '@/api/traffic'
import { tenantApi, type Tenant } from '@/api/tenant'
import { prepaidApi } from '@/api/prepaid'
import { systemConfigApi } from '@/api/systemConfig'
import { formatDateTime } from '@/utils/date'

// Props
const props = defineProps<{
  unallocatedTraffic: number
}>()

// Emits
const emit = defineEmits<{
  (e: 'refresh'): void
}>()

// State
const loading = ref(false)
const allocating = ref(false)
const adjusting = ref(false)
const loadingConsumptions = ref(false)

const allocations = ref<TrafficAllocationData[]>([])
const tenantList = ref<Tenant[]>([])
const selectedTenantTraffic = ref<TrafficAllocationData | null>(null)
const selectedTenantBalance = ref<number | null>(null)
const trafficPrice = ref(0.5) // Default price per GB
const consumptions = ref<TrafficConsumption[]>([])
const consumptionTenant = ref<TrafficAllocationData | null>(null)
const currentAlert = ref<TrafficAlert | null>(null)

const allocateDialogVisible = ref(false)
const adjustDialogVisible = ref(false)
const consumptionDialogVisible = ref(false)
const alertDialogVisible = ref(false)

const allocateFormRef = ref<FormInstance>()
const adjustFormRef = ref<FormInstance>()

const allocateForm = reactive({
  tenant_id: '',
  amount: 100
})

const adjustForm = reactive({
  tenant_id: '',
  tenant_name: '',
  current_amount: 0,
  used: 0,
  adjust_type: 'add' as 'add' | 'reduce',
  delta: 10,
  reason: ''
})

const allocateRules: FormRules = {
  tenant_id: [{ required: true, message: '请选择租户', trigger: 'change' }],
  amount: [
    { required: true, message: '请输入分配流量', trigger: 'blur' },
    { type: 'number', min: 1, message: '分配流量必须大于0', trigger: 'blur' }
  ]
}

const adjustRules: FormRules = {
  delta: [
    { required: true, message: '请输入调整数量', trigger: 'blur' },
    { type: 'number', min: 1, message: '调整数量必须大于0', trigger: 'blur' }
  ],
  reason: [{ required: true, message: '请输入调整原因', trigger: 'blur' }]
}

// Computed
const maxAllocatable = computed(() => props.unallocatedTraffic || 0)
const allocateCost = computed(() => allocateForm.amount * trafficPrice.value)

// Format functions
function formatTraffic(value: number): string {
  if (value === undefined || value === null) return '0'
  return value.toLocaleString('zh-CN', { maximumFractionDigits: 2 })
}

function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

function formatDuration(seconds: number): string {
  if (!seconds) return '-'
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (hours > 0) return `${hours}h ${minutes}m`
  return `${minutes}m`
}

function getUsagePercent(row: TrafficAllocationData): number {
  if (!row.amount || row.amount === 0) return 0
  return Math.round((row.used / row.amount) * 100)
}

function getProgressStatus(percent: number): string {
  if (percent >= 90) return 'exception'
  if (percent >= 70) return 'warning'
  return 'success'
}

function getStatusType(status: string): string {
  switch (status) {
    case 'active': return 'success'
    case 'pending': return 'warning'
    case 'disabled': return 'danger'
    default: return 'info'
  }
}

function getStatusText(status: string): string {
  switch (status) {
    case 'active': return '正常'
    case 'pending': return '待审核'
    case 'disabled': return '已禁用'
    default: return status
  }
}

function getAdjustedAmount(): number {
  if (adjustForm.adjust_type === 'add') {
    return adjustForm.current_amount + adjustForm.delta
  }
  return adjustForm.current_amount - adjustForm.delta
}

// Load allocations
async function loadAllocations() {
  loading.value = true
  try {
    // Load all tenants and their traffic allocations
    const tenantsRes = await tenantApi.list({ per_page: 100, status: 'active' })
    const tenants = tenantsRes.data || []
    
    const allocationPromises = tenants.map(async (tenant) => {
      try {
        const traffic = await trafficApi.getTenantTraffic(tenant.id)
        return {
          ...traffic,
          tenant_name: tenant.name
        }
      } catch {
        return null
      }
    })
    
    const results = await Promise.all(allocationPromises)
    allocations.value = results.filter((r): r is TrafficAllocationData & { tenant_name: string } => r !== null && r.amount > 0) as TrafficAllocationData[]
  } catch (error: any) {
    console.error('Failed to load allocations:', error)
    // Mock data for development
    allocations.value = [
      { id: '1', tenant_id: 't1', tenant_name: '测试租户A', amount: 1000, used: 350, allocated_at: '2024-01-15T10:00:00Z' },
      { id: '2', tenant_id: 't2', tenant_name: '测试租户B', amount: 500, used: 480, allocated_at: '2024-02-01T14:30:00Z' },
      { id: '3', tenant_id: 't3', tenant_name: '测试租户C', amount: 2000, used: 800, allocated_at: '2024-03-10T09:00:00Z' }
    ]
  } finally {
    loading.value = false
  }
}

// Load tenant list
async function loadTenantList() {
  try {
    const res = await tenantApi.list({ per_page: 100, status: 'active' })
    tenantList.value = res.data || []
  } catch (error: any) {
    console.error('Failed to load tenants:', error)
    tenantList.value = [
      { id: 't1', name: '测试租户A', contact_name: '张三', contact_phone: '13800138001', email: 'a@test.com', logo: '', status: 'active', created_at: '', updated_at: '' },
      { id: 't2', name: '测试租户B', contact_name: '李四', contact_phone: '13800138002', email: 'b@test.com', logo: '', status: 'active', created_at: '', updated_at: '' }
    ]
  }
}

// Show allocate dialog
async function showAllocateDialog() {
  allocateForm.tenant_id = ''
  allocateForm.amount = 100
  selectedTenantTraffic.value = null
  selectedTenantBalance.value = null
  await loadTenantList()
  allocateDialogVisible.value = true
}

// On tenant change
async function onTenantChange(tenantId: string) {
  if (!tenantId) {
    selectedTenantTraffic.value = null
    selectedTenantBalance.value = null
    return
  }
  try {
    const traffic = await trafficApi.getTenantTraffic(tenantId)
    selectedTenantTraffic.value = traffic
  } catch {
    selectedTenantTraffic.value = null
  }
  // Get tenant prepaid balance
  try {
    const balance = await prepaidApi.getBalance(tenantId)
    selectedTenantBalance.value = balance.balance || 0
  } catch {
    selectedTenantBalance.value = 0
  }
}

// Handle allocate
async function handleAllocate() {
  if (!allocateFormRef.value) return
  
  await allocateFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    allocating.value = true
    try {
      await trafficApi.allocate({
        tenant_id: allocateForm.tenant_id,
        amount: allocateForm.amount
      })
      ElMessage.success(`成功分配 ${allocateForm.amount} GB 流量`)
      allocateDialogVisible.value = false
      await loadAllocations()
      emit('refresh')
    } catch (error: any) {
      const msg = error.response?.data?.message || '分配失败'
      ElMessage.error(msg)
    } finally {
      allocating.value = false
    }
  })
}

// Show adjust dialog
function showAdjustDialog(row: TrafficAllocationData) {
  adjustForm.tenant_id = row.tenant_id
  adjustForm.tenant_name = row.tenant_name || row.tenant_id
  adjustForm.current_amount = row.amount
  adjustForm.used = row.used
  adjustForm.adjust_type = 'add'
  adjustForm.delta = 10
  adjustForm.reason = ''
  adjustDialogVisible.value = true
}

// Handle adjust
async function handleAdjust() {
  if (!adjustFormRef.value) return
  
  await adjustFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    adjusting.value = true
    try {
      const delta = adjustForm.adjust_type === 'add' ? adjustForm.delta : -adjustForm.delta
      await trafficApi.adjust({
        tenant_id: adjustForm.tenant_id,
        delta: delta,
        reason: adjustForm.reason
      })
      ElMessage.success('流量调整成功')
      adjustDialogVisible.value = false
      await loadAllocations()
      emit('refresh')
    } catch (error: any) {
      const msg = error.response?.data?.message || '调整失败'
      ElMessage.error(msg)
    } finally {
      adjusting.value = false
    }
  })
}

// Show consumption dialog
async function showConsumptionDialog(row: TrafficAllocationData) {
  consumptionTenant.value = row
  consumptionDialogVisible.value = true
  loadingConsumptions.value = true
  
  try {
    const res = await trafficApi.listConsumptions(row.tenant_id, { limit: 50 })
    consumptions.value = res || []
  } catch (error: any) {
    console.error('Failed to load consumptions:', error)
    consumptions.value = []
  } finally {
    loadingConsumptions.value = false
  }
}

// Check alert
async function checkAlert(row: TrafficAllocationData) {
  try {
    const alert = await trafficApi.checkAlert(row.tenant_id)
    currentAlert.value = alert
  } catch {
    currentAlert.value = null
  }
  alertDialogVisible.value = true
}

// Load traffic price from system config
async function loadTrafficPrice() {
  try {
    const res = await systemConfigApi.getByCategory('PRICING')
    const priceConfig = res.data?.find((c: any) => c.key === 'traffic_price_per_gb')
    if (priceConfig) {
      trafficPrice.value = parseFloat(priceConfig.value) || 0.5
    }
  } catch {
    // Use default price
    trafficPrice.value = 0.5
  }
}

// Initialize
onMounted(() => {
  loadAllocations()
  loadTrafficPrice()
})

// Expose methods
defineExpose({
  loadAllocations
})
</script>

<style scoped>
.traffic-allocation {
  padding: 10px 0;
}

.allocation-header {
  display: flex;
  gap: 10px;
  margin-bottom: 16px;
}

.tenant-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tenant-info .el-icon {
  color: #409EFF;
}

.traffic-value {
  color: #409EFF;
  font-weight: 500;
}

.used-value {
  color: #909399;
}

.remaining-value {
  color: #67C23A;
  font-weight: 500;
}

.remaining-value.warning {
  color: #E6A23C;
}

.tenant-status {
  float: right;
}

.current-traffic {
  color: #409EFF;
  font-weight: 500;
  font-size: 16px;
}

.traffic-detail {
  color: #909399;
  margin-left: 8px;
}

.result-traffic {
  color: #67C23A;
  font-weight: bold;
  font-size: 18px;
}

.unit-label {
  margin-left: 10px;
  color: #909399;
}

.max-hint {
  color: #909399;
  font-size: 12px;
  margin-top: 4px;
}

.tenant-name {
  font-weight: 500;
  color: #303133;
}

.consumption-header {
  margin-bottom: 16px;
}

.alert-content {
  padding: 10px 0;
}

.alert-details {
  margin-top: 16px;
  padding: 12px;
  background: #f5f7fa;
  border-radius: 4px;
}

.alert-details p {
  margin: 8px 0;
}

.no-alert {
  padding: 20px 0;
}

.balance-value {
  font-weight: 600;
  color: #67C23A;
}

.balance-value.low {
  color: #F56C6C;
}

.price-value {
  color: #909399;
}

.cost-value {
  font-weight: 600;
  color: #409EFF;
  font-size: 16px;
}

.cost-value.exceed {
  color: #F56C6C;
}

.cost-warning {
  color: #F56C6C;
  margin-left: 8px;
}
</style>
