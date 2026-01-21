<template>
  <div class="prepaid-management">
    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stat-cards">
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <el-icon><Wallet /></el-icon>
              <span>租户总数</span>
            </div>
          </template>
          <div class="stat-value">{{ tenantList.length }}</div>
          <div class="stat-label">个租户</div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <el-icon><Money /></el-icon>
              <span>总余额</span>
            </div>
          </template>
          <div class="stat-value balance">¥ {{ formatMoney(totalBalance) }}</div>
          <div class="stat-label">元</div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <el-icon><Warning /></el-icon>
              <span>余额预警</span>
            </div>
          </template>
          <div class="stat-value warning">{{ lowBalanceCount }}</div>
          <div class="stat-label">个租户余额不足</div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 租户预付费列表 -->
    <el-card class="list-card">
      <template #header>
        <div class="card-header">
          <span>租户预付费余额</span>
          <div class="header-actions">
            <el-input
              v-model="searchKeyword"
              placeholder="搜索租户名称"
              style="width: 200px"
              clearable
              @clear="handleSearch"
              @keyup.enter="handleSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-button type="primary" @click="loadData">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
      </template>

      <el-table :data="filteredTenantList" v-loading="loading" style="width: 100%">
        <el-table-column prop="tenant_name" label="租户名称" min-width="150">
          <template #default="{ row }">
            <div class="tenant-info">
              <span class="tenant-name">{{ row.tenant_name }}</span>
              <el-tag v-if="row.status === 'active'" type="success" size="small">正常</el-tag>
              <el-tag v-else type="info" size="small">{{ row.status }}</el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="contact_name" label="联系人" width="120" />
        <el-table-column prop="contact_phone" label="联系电话" width="140" />
        <el-table-column prop="balance" label="预付费余额" width="150">
          <template #default="{ row }">
            <span :class="['balance-value', { low: row.balance < 100 }]">
              ¥ {{ formatMoney(row.balance) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="updated_at" label="最后更新" width="180">
          <template #default="{ row }">
            {{ formatDate(row.updated_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="showRechargeDialog(row)">
              <el-icon><Plus /></el-icon>
              充值
            </el-button>
            <el-button type="warning" link @click="showAdjustDialog(row)">
              <el-icon><Edit /></el-icon>
              调整
            </el-button>
            <el-button type="info" link @click="showLogsDialog(row)">
              <el-icon><Document /></el-icon>
              记录
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && tenantList.length === 0" description="暂无租户数据" />
    </el-card>

    <!-- 充值对话框 -->
    <el-dialog v-model="rechargeDialogVisible" title="预付费充值" width="500px">
      <el-form :model="rechargeForm" :rules="rechargeRules" ref="rechargeFormRef" label-width="100px">
        <el-form-item label="租户">
          <el-input :value="currentTenant?.tenant_name" disabled />
        </el-form-item>
        <el-form-item label="当前余额">
          <el-input :value="'¥ ' + formatMoney(currentTenant?.balance || 0)" disabled />
        </el-form-item>
        <el-form-item label="充值金额" prop="amount">
          <el-input-number
            v-model="rechargeForm.amount"
            :min="1"
            :max="1000000"
            :precision="2"
            :step="100"
            style="width: 200px"
          />
          <span class="unit-label">元</span>
        </el-form-item>
        <el-form-item label="备注" prop="note">
          <el-input
            v-model="rechargeForm.note"
            type="textarea"
            :rows="3"
            placeholder="请输入充值备注（可选）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rechargeDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleRecharge" :loading="recharging">确认充值</el-button>
      </template>
    </el-dialog>

    <!-- 充值记录对话框 -->
    <el-dialog v-model="logsDialogVisible" title="余额变动记录" width="700px">
      <div class="logs-header">
        <span>租户：{{ currentTenant?.tenant_name }}</span>
        <span>当前余额：¥ {{ formatMoney(currentTenant?.balance || 0) }}</span>
      </div>
      <el-table :data="rechargeLogs" v-loading="loadingLogs" style="width: 100%">
        <el-table-column prop="id" label="ID" width="280">
          <template #default="{ row }">
            <el-text truncated>{{ row.id }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="变动金额" width="120">
          <template #default="{ row }">
            <span :class="row.amount >= 0 ? 'amount-positive' : 'amount-negative'">
              {{ row.amount >= 0 ? '+' : '' }}¥ {{ formatMoney(row.amount) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="note" label="备注" min-width="150">
          <template #default="{ row }">
            {{ row.note || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loadingLogs && rechargeLogs.length === 0" description="暂无变动记录" />
    </el-dialog>

    <!-- 余额调整对话框 -->
    <el-dialog v-model="adjustDialogVisible" title="余额调整" width="500px">
      <el-form :model="adjustForm" :rules="adjustRules" ref="adjustFormRef" label-width="100px">
        <el-form-item label="租户">
          <el-input :value="currentTenant?.tenant_name" disabled />
        </el-form-item>
        <el-form-item label="当前余额">
          <el-input :value="'¥ ' + formatMoney(currentTenant?.balance || 0)" disabled />
        </el-form-item>
        <el-form-item label="调整类型" prop="type">
          <el-radio-group v-model="adjustForm.type">
            <el-radio label="add">增加</el-radio>
            <el-radio label="reduce">扣减</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="调整金额" prop="amount">
          <el-input-number
            v-model="adjustForm.amount"
            :min="0.01"
            :max="adjustForm.type === 'reduce' ? Math.max(0.01, currentTenant?.balance || 0) : 1000000"
            :precision="2"
            :step="10"
            style="width: 200px"
          />
          <span class="unit-label">元</span>
          <div v-if="adjustForm.type === 'reduce'" class="max-hint">
            最多可扣减: ¥ {{ formatMoney(currentTenant?.balance || 0) }}
          </div>
        </el-form-item>
        <el-form-item label="调整后余额">
          <span :class="['result-balance', { negative: adjustedBalance < 0 }]">
            ¥ {{ formatMoney(adjustedBalance) }}
          </span>
        </el-form-item>
        <el-form-item label="调整原因" prop="note">
          <el-input
            v-model="adjustForm.note"
            type="textarea"
            :rows="3"
            placeholder="请输入调整原因（必填）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="adjustDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAdjust" :loading="adjusting">确认调整</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Wallet, Money, Warning, Search, Refresh, Plus, Document, Edit } from '@element-plus/icons-vue'
import { tenantApi } from '@/api/tenant'
import { prepaidApi, type PrepaidRechargeLog } from '@/api/prepaid'
import { formatDateTime } from '@/utils/date'

interface TenantPrepaidInfo {
  tenant_id: string
  tenant_name: string
  contact_name: string
  contact_phone: string
  balance: number
  status: string
  updated_at: string
}

// State
const loading = ref(false)
const recharging = ref(false)
const adjusting = ref(false)
const loadingLogs = ref(false)
const searchKeyword = ref('')
const tenantList = ref<TenantPrepaidInfo[]>([])
const rechargeLogs = ref<PrepaidRechargeLog[]>([])
const currentTenant = ref<TenantPrepaidInfo | null>(null)
const rechargeDialogVisible = ref(false)
const adjustDialogVisible = ref(false)
const logsDialogVisible = ref(false)
const rechargeFormRef = ref<FormInstance>()
const adjustFormRef = ref<FormInstance>()

const rechargeForm = reactive({
  amount: 100,
  note: ''
})

const rechargeRules: FormRules = {
  amount: [
    { required: true, message: '请输入充值金额', trigger: 'blur' },
    { type: 'number', min: 1, message: '充值金额必须大于0', trigger: 'blur' }
  ]
}

const adjustForm = reactive({
  type: 'add' as 'add' | 'reduce',
  amount: 10,
  note: ''
})

const adjustRules: FormRules = {
  amount: [
    { required: true, message: '请输入调整金额', trigger: 'blur' },
    { type: 'number', min: 0.01, message: '调整金额必须大于0', trigger: 'blur' }
  ],
  note: [
    { required: true, message: '请输入调整原因', trigger: 'blur' }
  ]
}

// Computed
const filteredTenantList = computed(() => {
  if (!searchKeyword.value) return tenantList.value
  const keyword = searchKeyword.value.toLowerCase()
  return tenantList.value.filter(t =>
    t.tenant_name.toLowerCase().includes(keyword) ||
    t.contact_name.toLowerCase().includes(keyword)
  )
})

const totalBalance = computed(() => {
  return tenantList.value.reduce((sum, t) => sum + (t.balance || 0), 0)
})

const lowBalanceCount = computed(() => {
  return tenantList.value.filter(t => t.balance < 100).length
})

const adjustedBalance = computed(() => {
  const current = currentTenant.value?.balance || 0
  if (adjustForm.type === 'add') {
    return current + adjustForm.amount
  }
  return current - adjustForm.amount
})

// Methods
function formatMoney(value: number): string {
  if (value === undefined || value === null) return '0.00'
  return value.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

async function loadData() {
  loading.value = true
  try {
    // 获取所有租户
    const res = await tenantApi.list({ page: 1, per_page: 1000 })
    const tenants = res.data || []

    // 获取每个租户的预付费余额
    const prepaidList: TenantPrepaidInfo[] = []
    for (const tenant of tenants) {
      try {
        const balance = await prepaidApi.getBalance(tenant.id)
        prepaidList.push({
          tenant_id: tenant.id,
          tenant_name: tenant.name,
          contact_name: tenant.contact_name,
          contact_phone: tenant.contact_phone,
          balance: balance.balance || 0,
          status: tenant.status,
          updated_at: balance.updated_at
        })
      } catch {
        prepaidList.push({
          tenant_id: tenant.id,
          tenant_name: tenant.name,
          contact_name: tenant.contact_name,
          contact_phone: tenant.contact_phone,
          balance: 0,
          status: tenant.status,
          updated_at: tenant.updated_at
        })
      }
    }
    tenantList.value = prepaidList
  } catch (error) {
    console.error('Failed to load data:', error)
    ElMessage.error('加载数据失败')
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  // 搜索由 computed 自动处理
}

function showRechargeDialog(tenant: TenantPrepaidInfo) {
  currentTenant.value = tenant
  rechargeForm.amount = 100
  rechargeForm.note = ''
  rechargeDialogVisible.value = true
}

async function handleRecharge() {
  if (!rechargeFormRef.value || !currentTenant.value) return

  await rechargeFormRef.value.validate(async (valid) => {
    if (!valid) return

    recharging.value = true
    try {
      await prepaidApi.recharge({
        tenant_id: currentTenant.value!.tenant_id,
        amount: rechargeForm.amount,
        note: rechargeForm.note
      })
      ElMessage.success(`成功为 ${currentTenant.value!.tenant_name} 充值 ¥${rechargeForm.amount}`)
      rechargeDialogVisible.value = false
      await loadData()
    } catch (error: any) {
      const msg = error.response?.data?.message || '充值失败'
      ElMessage.error(msg)
    } finally {
      recharging.value = false
    }
  })
}

async function showLogsDialog(tenant: TenantPrepaidInfo) {
  currentTenant.value = tenant
  logsDialogVisible.value = true
  loadingLogs.value = true
  try {
    rechargeLogs.value = await prepaidApi.listRechargeLogs(tenant.tenant_id, { limit: 50 })
  } catch (error) {
    console.error('Failed to load recharge logs:', error)
    rechargeLogs.value = []
  } finally {
    loadingLogs.value = false
  }
}

function showAdjustDialog(tenant: TenantPrepaidInfo) {
  currentTenant.value = tenant
  adjustForm.type = 'add'
  adjustForm.amount = 10
  adjustForm.note = ''
  adjustDialogVisible.value = true
}

async function handleAdjust() {
  if (!adjustFormRef.value || !currentTenant.value) return

  await adjustFormRef.value.validate(async (valid) => {
    if (!valid) return

    // 检查扣减是否超过余额
    if (adjustForm.type === 'reduce' && adjustForm.amount > currentTenant.value!.balance) {
      ElMessage.error('扣减金额不能超过当前余额')
      return
    }

    adjusting.value = true
    try {
      const amount = adjustForm.type === 'add' ? adjustForm.amount : -adjustForm.amount
      await prepaidApi.recharge({
        tenant_id: currentTenant.value!.tenant_id,
        amount: amount,
        note: adjustForm.note
      })
      const action = adjustForm.type === 'add' ? '增加' : '扣减'
      ElMessage.success(`成功为 ${currentTenant.value!.tenant_name} ${action} ¥${adjustForm.amount}`)
      adjustDialogVisible.value = false
      await loadData()
    } catch (error: any) {
      const msg = error.response?.data?.message || '调整失败'
      ElMessage.error(msg)
    } finally {
      adjusting.value = false
    }
  })
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.prepaid-management {
  padding: 20px;
}

.stat-cards {
  margin-bottom: 20px;
}

.stat-cards .el-card {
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

.header-actions {
  display: flex;
  gap: 12px;
}

.stat-value {
  font-size: 32px;
  font-weight: bold;
  color: #303133;
  line-height: 1.2;
}

.stat-value.balance {
  color: #67C23A;
}

.stat-value.warning {
  color: #E6A23C;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.list-card {
  margin-bottom: 20px;
}

.tenant-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tenant-name {
  font-weight: 500;
}

.balance-value {
  font-weight: 600;
  color: #67C23A;
}

.balance-value.low {
  color: #F56C6C;
}

.recharge-amount {
  color: #67C23A;
  font-weight: 500;
}

.unit-label {
  margin-left: 10px;
  color: #909399;
}

.logs-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 16px;
  padding: 12px;
  background: #f5f7fa;
  border-radius: 4px;
  font-size: 14px;
  color: #606266;
}

.amount-positive {
  color: #67C23A;
  font-weight: 500;
}

.amount-negative {
  color: #F56C6C;
  font-weight: 500;
}

.max-hint {
  color: #909399;
  font-size: 12px;
  margin-top: 4px;
}

.result-balance {
  font-weight: 600;
  font-size: 16px;
  color: #67C23A;
}

.result-balance.negative {
  color: #F56C6C;
}
</style>
