<template>
  <div class="live-permission">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>推流权限管理</span>
          <div class="header-actions">
            <el-input
              v-model="searchKeyword"
              placeholder="搜索租户名称"
              style="width: 200px; margin-right: 10px;"
              clearable
              @clear="loadTenants"
              @keyup.enter="loadTenants"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-button @click="loadTenants" :loading="loading">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
      </template>

      <!-- 统计信息 -->
      <div class="stats-row">
        <el-statistic title="总租户数" :value="stats.total" />
        <el-statistic title="已启用推流" :value="stats.enabled">
          <template #suffix>
            <el-tag type="success" size="small">{{ stats.enabledPercent }}%</el-tag>
          </template>
        </el-statistic>
        <el-statistic title="已禁用推流" :value="stats.disabled">
          <template #suffix>
            <el-tag type="info" size="small">{{ stats.disabledPercent }}%</el-tag>
          </template>
        </el-statistic>
        <el-statistic title="待审核" :value="stats.pending">
          <template #suffix>
            <el-tag type="warning" size="small">待处理</el-tag>
          </template>
        </el-statistic>
      </div>

      <!-- 租户列表 -->
      <el-table 
        :data="tenants" 
        v-loading="loading" 
        style="width: 100%"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="name" label="租户名称" min-width="150">
          <template #default="{ row }">
            <div class="tenant-info">
              <el-avatar v-if="row.logo" :src="row.logo" :size="32" />
              <el-avatar v-else :size="32">{{ row.name?.charAt(0) }}</el-avatar>
              <span class="tenant-name">{{ row.name }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="contact_name" label="联系人" width="120" />
        <el-table-column prop="contact_phone" label="联系电话" width="140" />
        <el-table-column prop="status" label="租户状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="推流权限" width="120">
          <template #default="{ row }">
            <div class="permission-cell">
              <el-switch
                v-model="row.live_permission"
                :loading="row.permissionLoading"
                :disabled="row.status !== 'active' || row.permissionLoadFailed"
                @change="(val: boolean) => handlePermissionChange(row, val)"
              />
              <el-tooltip v-if="row.permissionLoadFailed" content="权限状态加载失败，请刷新后重试" placement="top">
                <el-tag type="danger" size="small">加载失败</el-tag>
              </el-tooltip>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="流量配额" width="150">
          <template #default="{ row }">
            <div v-if="row.config">
              <el-progress 
                :percentage="getTrafficPercent(row.config)" 
                :status="getTrafficStatus(row.config)"
                :stroke-width="8"
              />
              <span class="traffic-text">
                {{ formatTraffic(row.config.used_traffic) }} / {{ formatTraffic(row.config.traffic_quota) }}
              </span>
            </div>
            <span v-else class="no-data">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="viewDetail(row)">
              详情
            </el-button>
            <el-button 
              type="primary" 
              link 
              size="small" 
              @click="showQuotaDialog(row)"
              :disabled="row.status !== 'active'"
            >
              配额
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
          @size-change="loadTenants"
          @current-change="loadTenants"
        />
      </div>

      <!-- 批量操作 -->
      <div class="batch-actions" v-if="selectedTenants.length > 0">
        <span class="selected-count">已选择 {{ selectedTenants.length }} 个租户</span>
        <el-button type="success" size="small" @click="batchEnablePermission">
          批量启用推流
        </el-button>
        <el-button type="warning" size="small" @click="batchDisablePermission">
          批量禁用推流
        </el-button>
      </div>
    </el-card>

    <!-- 配额设置对话框 -->
    <el-dialog v-model="quotaDialogVisible" title="流量配额设置" width="500px">
      <el-form :model="quotaForm" label-width="120px" v-if="currentTenant">
        <el-form-item label="租户名称">
          <span>{{ currentTenant.name }}</span>
        </el-form-item>
        <el-form-item label="当前已用流量">
          <span>{{ formatTraffic(currentTenant.config?.used_traffic || 0) }}</span>
        </el-form-item>
        <el-form-item label="流量配额 (GB)">
          <el-input-number 
            v-model="quotaForm.traffic_quota" 
            :min="0" 
            :max="100000"
            :step="10"
          />
          <span class="unit-label">GB</span>
        </el-form-item>
        <el-form-item label="最大直播间数">
          <el-input-number 
            v-model="quotaForm.max_rooms" 
            :min="1" 
            :max="1000"
          />
        </el-form-item>
        <el-form-item label="最大并发直播">
          <el-input-number 
            v-model="quotaForm.max_concurrent_live" 
            :min="1" 
            :max="100"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="quotaDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveQuota" :loading="savingQuota">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Refresh } from '@element-plus/icons-vue'
import { liveApi } from '@/api/live'
import { tenantApi, type TenantWithConfig } from '@/api/tenant'
import { formatDateTime } from '@/utils/date'

interface TenantWithPermission extends TenantWithConfig {
  live_permission: boolean
  permissionLoading?: boolean
  permissionLoadFailed?: boolean
}

// Router
const router = useRouter()

// State
const loading = ref(false)
const searchKeyword = ref('')
const tenants = ref<TenantWithPermission[]>([])
const selectedTenants = ref<TenantWithPermission[]>([])
const quotaDialogVisible = ref(false)
const currentTenant = ref<TenantWithPermission | null>(null)
const savingQuota = ref(false)

// Pagination
const pagination = reactive({
  page: 1,
  pageSize: 10,
  total: 0
})

// Quota form
const quotaForm = reactive({
  traffic_quota: 100,
  max_rooms: 10,
  max_concurrent_live: 3
})

// Statistics
const stats = computed(() => {
  const total = pagination.total
  const enabled = tenants.value.filter(t => t.live_permission && t.status === 'active').length
  const disabled = tenants.value.filter(t => !t.live_permission && t.status === 'active').length
  const pending = tenants.value.filter(t => t.status === 'pending').length

  return {
    total,
    enabled,
    disabled,
    pending,
    enabledPercent: total > 0 ? Math.round((enabled / total) * 100) : 0,
    disabledPercent: total > 0 ? Math.round((disabled / total) * 100) : 0
  }
})

async function loadPermissions(list: TenantWithPermission[]) {
  const results = await Promise.allSettled(
    list.map(async tenant => {
      if (tenant.status !== 'active') {
        return { tenantId: tenant.id, isEnabled: false, failed: false }
      }

      const permission = await liveApi.getTenantPushPermission(tenant.id)
      return {
        tenantId: tenant.id,
        isEnabled: permission.is_enabled,
        failed: false
      }
    })
  )

  const permissionMap = new Map<string, { isEnabled: boolean; failed: boolean }>()
  for (const result of results) {
    if (result.status === 'fulfilled') {
      permissionMap.set(result.value.tenantId, {
        isEnabled: result.value.isEnabled,
        failed: result.value.failed
      })
    }
  }

  return list.map(tenant => {
    const permissionState = permissionMap.get(tenant.id)
    return {
      ...tenant,
      live_permission: permissionState?.isEnabled ?? false,
      permissionLoading: false,
      permissionLoadFailed: tenant.status === 'active' && !permissionState
    }
  })
}

// Load tenants
async function loadTenants() {
  loading.value = true
  try {
    const res = await tenantApi.list({
      page: pagination.page,
      per_page: pagination.pageSize,
      name: searchKeyword.value || undefined
    })

    const tenantList = (res.data || []).map(tenant => ({
      ...tenant,
      live_permission: false,
      permissionLoading: false
    }))

    tenants.value = await loadPermissions(tenantList)
    pagination.total = res.total
  } catch (error: any) {
    console.error('Failed to load tenants:', error)
    ElMessage.error('加载租户列表失败')
    tenants.value = []
  } finally {
    loading.value = false
  }
}

// Handle selection change
function handleSelectionChange(selection: TenantWithPermission[]) {
  selectedTenants.value = selection
}

function getErrorMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'message' in error && typeof error.message === 'string') {
    return error.message
  }
  return fallback
}

// Handle permission change
async function handlePermissionChange(tenant: TenantWithPermission, enabled: boolean) {
  tenant.permissionLoading = true
  try {
    if (enabled) {
      await liveApi.enableTenantPush(tenant.id)
      ElMessage.success(`已启用 ${tenant.name} 的推流权限`)
    } else {
      await liveApi.disableTenantPush(tenant.id, '')
      ElMessage.success(`已禁用 ${tenant.name} 的推流权限`)
    }
    tenant.live_permission = enabled
    tenant.permissionLoadFailed = false
  } catch (error: unknown) {
    ElMessage.error(getErrorMessage(error, '操作失败'))
    tenant.live_permission = !enabled
  } finally {
    tenant.permissionLoading = false
  }
}

// Batch enable permission
async function batchEnablePermission() {
  const activeTenants = selectedTenants.value.filter(t => t.status === 'active')
  if (activeTenants.length === 0) {
    ElMessage.warning('请选择活跃状态的租户')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要为 ${activeTenants.length} 个租户启用推流权限吗？`,
      '批量启用确认',
      { type: 'warning' }
    )
  } catch {
    return
  }

  try {
    await Promise.all(activeTenants.map(tenant => liveApi.enableTenantPush(tenant.id)))
    ElMessage.success(`已为 ${activeTenants.length} 个租户启用推流权限`)
    await loadTenants()
  } catch (error: unknown) {
    ElMessage.error(getErrorMessage(error, '批量启用失败'))
  }
}

// Batch disable permission
async function batchDisablePermission() {
  const activeTenants = selectedTenants.value.filter(t => t.status === 'active')
  if (activeTenants.length === 0) {
    ElMessage.warning('请选择活跃状态的租户')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要为 ${activeTenants.length} 个租户禁用推流权限吗？`,
      '批量禁用确认',
      { type: 'warning' }
    )
  } catch {
    return
  }

  try {
    await Promise.all(activeTenants.map(tenant => liveApi.disableTenantPush(tenant.id, '')))
    ElMessage.success(`已为 ${activeTenants.length} 个租户禁用推流权限`)
    await loadTenants()
  } catch (error: unknown) {
    ElMessage.error(getErrorMessage(error, '批量禁用失败'))
  }
}

// View tenant detail
function viewDetail(tenant: TenantWithPermission) {
  router.push(`/tenant/${tenant.id}`)
}

// Show quota dialog
async function showQuotaDialog(tenant: TenantWithPermission) {
  currentTenant.value = tenant

  try {
    const quota = await tenantApi.getQuota(tenant.id)
    quotaForm.traffic_quota = quota.traffic_quota ?? 100
    quotaForm.max_rooms = quota.max_rooms ?? 10
    quotaForm.max_concurrent_live = quota.max_concurrent_live ?? 3
  } catch (error: unknown) {
    ElMessage.error(getErrorMessage(error, '加载配额失败'))
    return
  }

  quotaDialogVisible.value = true
}

// Save quota
async function saveQuota() {
  if (!currentTenant.value) return

  savingQuota.value = true
  try {
    await tenantApi.updateQuota(currentTenant.value.id, {
      traffic_quota: quotaForm.traffic_quota,
      max_rooms: quotaForm.max_rooms,
      max_concurrent_live: quotaForm.max_concurrent_live
    })
    ElMessage.success('配额设置保存成功')
    quotaDialogVisible.value = false
    await loadTenants()
  } catch (error: unknown) {
    ElMessage.error(getErrorMessage(error, '保存失败'))
  } finally {
    savingQuota.value = false
  }
}

// Helper functions
function getStatusType(status: string): 'success' | 'warning' | 'info' | 'danger' {
  const types: Record<string, 'success' | 'warning' | 'info' | 'danger'> = {
    active: 'success',
    pending: 'warning',
    disabled: 'info'
  }
  return types[status] || 'info'
}

function getStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    active: '正常',
    pending: '待审核',
    disabled: '已禁用'
  }
  return labels[status] || status
}

function getTrafficPercent(config: any): number {
  if (!config || !config.traffic_quota) return 0
  return Math.min(100, Math.round((config.used_traffic / config.traffic_quota) * 100))
}

function getTrafficStatus(config: any): 'success' | 'warning' | 'exception' | '' {
  const percent = getTrafficPercent(config)
  if (percent >= 90) return 'exception'
  if (percent >= 70) return 'warning'
  return 'success'
}

function formatTraffic(gb: number): string {
  if (gb === undefined || gb === null) return '0 GB'
  if (gb >= 1000) return `${(gb / 1000).toFixed(1)} TB`
  return `${gb.toFixed(1)} GB`
}

function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

// Initialize
onMounted(() => {
  loadTenants()
})
</script>

<style scoped>
.live-permission {
  padding: 20px;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-header span {
  font-size: 16px;
  font-weight: 500;
}

.header-actions {
  display: flex;
  align-items: center;
}

.stats-row {
  display: flex;
  gap: 40px;
  margin-bottom: 20px;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
}

.tenant-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.tenant-name {
  font-weight: 500;
}

.traffic-text {
  font-size: 12px;
  color: #909399;
  display: block;
  margin-top: 4px;
}

.no-data {
  color: #c0c4cc;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.batch-actions {
  margin-top: 16px;
  padding: 12px 16px;
  background: #ecf5ff;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 12px;
}

.selected-count {
  color: #409eff;
  font-weight: 500;
}

.unit-label {
  margin-left: 10px;
  color: #909399;
}

:deep(.el-card__header) {
  padding: 12px 20px;
  background: #f5f7fa;
}

:deep(.el-statistic__head) {
  font-size: 13px;
  color: #909399;
}

:deep(.el-statistic__content) {
  font-size: 24px;
}
</style>
