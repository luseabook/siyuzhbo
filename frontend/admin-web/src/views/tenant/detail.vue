<template>
  <div class="tenant-detail">
    <!-- Back Button -->
    <div class="page-header">
      <el-button @click="goBack" :icon="ArrowLeft">返回列表</el-button>
      <span class="page-title">租户详情</span>
    </div>

    <div v-loading="loading" class="content-wrapper">
      <!-- Basic Info Card -->
      <el-card class="info-card">
        <template #header>
          <div class="card-header">
            <span>基本信息</span>
            <div class="header-actions">
              <el-tag :type="getStatusType(tenant?.status)" size="large">
                {{ getStatusText(tenant?.status) }}
              </el-tag>
            </div>
          </div>
        </template>
        
        <el-descriptions :column="2" border>
          <el-descriptions-item label="租户ID">
            <el-text copyable>{{ tenant?.id }}</el-text>
          </el-descriptions-item>
          <el-descriptions-item label="租户名称">{{ tenant?.name }}</el-descriptions-item>
          <el-descriptions-item label="联系人">{{ tenant?.contact_name }}</el-descriptions-item>
          <el-descriptions-item label="联系电话">{{ tenant?.contact_phone }}</el-descriptions-item>
          <el-descriptions-item label="邮箱">{{ tenant?.email }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatDate(tenant?.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ formatDate(tenant?.updated_at) }}</el-descriptions-item>
          <el-descriptions-item label="Logo">
            <el-avatar v-if="tenant?.logo" :src="tenant.logo" :size="40" />
            <span v-else>未设置</span>
          </el-descriptions-item>
        </el-descriptions>

        <!-- Action Buttons -->
        <div class="action-buttons">
          <el-button type="success" @click="openTenantConsole">
            <el-icon><Link /></el-icon>
            进入租户后台
          </el-button>
          <el-button type="primary" @click="copyLoginLink">
            <el-icon><Link /></el-icon>
            复制登录链接
          </el-button>
          <el-button 
            v-if="tenant?.status === 'pending'" 
            type="success" 
            @click="showAuditDialog"
          >
            <el-icon><Check /></el-icon>
            审核
          </el-button>
          <el-button 
            v-if="tenant?.status === 'active'" 
            type="warning" 
            @click="handleDisable"
          >
            <el-icon><CircleClose /></el-icon>
            禁用租户
          </el-button>
          <el-button 
            v-if="tenant?.status === 'disabled'" 
            type="success" 
            @click="handleEnable"
          >
            <el-icon><CircleCheck /></el-icon>
            启用租户
          </el-button>
          <el-button @click="showSecretKey">
            <el-icon><Key /></el-icon>
            查看密钥
          </el-button>
        </div>
      </el-card>

      <!-- Quota Usage Card -->
      <el-card class="quota-card">
        <template #header>
          <div class="card-header">
            <span>配额使用情况</span>
            <div class="header-actions">
              <el-button type="primary" size="small" @click="showQuotaDialog">
                <el-icon><Setting /></el-icon>
                配额管理
              </el-button>
              <el-button size="small" @click="refreshQuotaUsage">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
            </div>
          </div>
        </template>

        <el-row :gutter="20" v-if="quotaUsage">
          <el-col :span="8">
            <div class="quota-item">
              <div class="quota-label">流量使用</div>
              <el-progress 
                :percentage="quotaUsage.traffic_percent" 
                :color="getProgressColor(quotaUsage.traffic_percent)"
                :stroke-width="12"
              />
              <div class="quota-value">
                {{ quotaUsage.traffic_used.toFixed(2) }} / {{ quotaUsage.traffic_quota.toFixed(2) }} GB
              </div>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="quota-item">
              <div class="quota-label">直播间数量</div>
              <el-progress 
                :percentage="quotaUsage.rooms_percent" 
                :color="getProgressColor(quotaUsage.rooms_percent)"
                :stroke-width="12"
              />
              <div class="quota-value">
                {{ quotaUsage.rooms_used }} / {{ quotaUsage.rooms_quota }}
              </div>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="quota-item">
              <div class="quota-label">商品数量</div>
              <el-progress 
                :percentage="quotaUsage.products_percent" 
                :color="getProgressColor(quotaUsage.products_percent)"
                :stroke-width="12"
              />
              <div class="quota-value">
                {{ quotaUsage.products_used }} / {{ quotaUsage.products_quota }}
              </div>
            </div>
          </el-col>
        </el-row>

        <el-row :gutter="20" v-if="quotaUsage" style="margin-top: 20px;">
          <el-col :span="8">
            <div class="quota-item">
              <div class="quota-label">会员数量</div>
              <el-progress 
                :percentage="quotaUsage.members_percent" 
                :color="getProgressColor(quotaUsage.members_percent)"
                :stroke-width="12"
              />
              <div class="quota-value">
                {{ quotaUsage.members_used }} / {{ quotaUsage.members_quota }}
              </div>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="quota-item">
              <div class="quota-label">同时直播数</div>
              <el-progress 
                :percentage="quotaUsage.concurrent_percent" 
                :color="getProgressColor(quotaUsage.concurrent_percent)"
                :stroke-width="12"
              />
              <div class="quota-value">
                {{ quotaUsage.concurrent_live }} / {{ quotaUsage.concurrent_quota }}
              </div>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="quota-item">
              <div class="quota-label">存储空间</div>
              <el-progress 
                :percentage="quotaUsage.storage_percent" 
                :color="getProgressColor(quotaUsage.storage_percent)"
                :stroke-width="12"
              />
              <div class="quota-value">
                {{ quotaUsage.storage_used.toFixed(2) }} / {{ quotaUsage.storage_quota.toFixed(2) }} GB
              </div>
            </div>
          </el-col>
        </el-row>

        <el-empty v-if="!quotaUsage && !loading" description="暂无配额数据" />
      </el-card>

      <!-- Statistics Card -->
      <el-card class="stats-card">
        <template #header>
          <div class="card-header">
            <span>统计数据</span>
          </div>
        </template>

        <el-row :gutter="20" v-if="statistics">
          <!-- Sales Stats -->
          <el-col :span="6">
            <div class="stat-item">
              <div class="stat-icon sales">
                <el-icon><ShoppingCart /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">¥{{ formatNumber(statistics.total_sales) }}</div>
                <div class="stat-label">总销售额</div>
                <div class="stat-sub">今日: ¥{{ formatNumber(statistics.today_sales) }}</div>
              </div>
            </div>
          </el-col>
          <el-col :span="6">
            <div class="stat-item">
              <div class="stat-icon orders">
                <el-icon><Document /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ statistics.total_orders }}</div>
                <div class="stat-label">总订单数</div>
                <div class="stat-sub">今日: {{ statistics.today_orders }}</div>
              </div>
            </div>
          </el-col>
          <el-col :span="6">
            <div class="stat-item">
              <div class="stat-icon live">
                <el-icon><VideoCamera /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ statistics.total_live_rooms }}</div>
                <div class="stat-label">直播间总数</div>
                <div class="stat-sub">直播中: {{ statistics.active_live_rooms }}</div>
              </div>
            </div>
          </el-col>
          <el-col :span="6">
            <div class="stat-item">
              <div class="stat-icon members">
                <el-icon><User /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ statistics.total_members }}</div>
                <div class="stat-label">会员总数</div>
                <div class="stat-sub">活跃: {{ statistics.active_members }}</div>
              </div>
            </div>
          </el-col>
        </el-row>

        <el-row :gutter="20" v-if="statistics" style="margin-top: 20px;">
          <el-col :span="6">
            <div class="stat-item">
              <div class="stat-icon products">
                <el-icon><Goods /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ statistics.total_products }}</div>
                <div class="stat-label">商品总数</div>
                <div class="stat-sub">上架: {{ statistics.online_products }}</div>
              </div>
            </div>
          </el-col>
          <el-col :span="6">
            <div class="stat-item">
              <div class="stat-icon playback">
                <el-icon><Film /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ statistics.total_playbacks }}</div>
                <div class="stat-label">录播总数</div>
              </div>
            </div>
          </el-col>
        </el-row>

        <el-empty v-if="!statistics && !loading" description="暂无统计数据" />
      </el-card>

      <!-- Activity Card -->
      <el-card class="activity-card">
        <template #header>
          <div class="card-header">
            <span>最近活动</span>
            <el-tag :type="getHeartbeatStatusType(activity?.heartbeat_status)" size="small">
              {{ getHeartbeatStatusText(activity?.heartbeat_status) }}
            </el-tag>
          </div>
        </template>

        <el-descriptions :column="2" border v-if="activity">
          <el-descriptions-item label="最后登录时间">
            {{ activity.last_login_at ? formatDate(activity.last_login_at) : '从未登录' }}
          </el-descriptions-item>
          <el-descriptions-item label="最后订单时间">
            {{ activity.last_order_at ? formatDate(activity.last_order_at) : '暂无订单' }}
          </el-descriptions-item>
          <el-descriptions-item label="最后直播时间">
            {{ activity.last_live_at ? formatDate(activity.last_live_at) : '暂无直播' }}
          </el-descriptions-item>
          <el-descriptions-item label="最后心跳时间">
            {{ activity.last_heartbeat_at ? formatDate(activity.last_heartbeat_at) : '未连接' }}
          </el-descriptions-item>
        </el-descriptions>

        <el-empty v-if="!activity && !loading" description="暂无活动数据" />
      </el-card>

      <!-- Operators Card -->
      <el-card class="operators-card">
        <TenantOperators :tenant-id="tenantId" />
      </el-card>
    </div>

    <!-- Secret Key Dialog -->
    <el-dialog v-model="secretKeyVisible" title="租户密钥" width="500px">
      <div class="secret-key-content">
        <el-alert type="warning" :closable="false" show-icon>
          <template #title>
            请妥善保管此密钥，不要泄露给他人
          </template>
        </el-alert>
        <div class="secret-key-box">
          <el-input v-model="secretKey" readonly>
            <template #append>
              <el-button @click="copySecretKey">
                <el-icon><CopyDocument /></el-icon>
              </el-button>
            </template>
          </el-input>
        </div>
        <el-button type="danger" @click="handleRegenerateKey" style="margin-top: 16px;">
          重新生成密钥
        </el-button>
      </div>
    </el-dialog>

    <!-- Audit Dialog -->
    <TenantAuditForm
      v-model="auditDialogVisible"
      :tenant="tenantForAudit"
      @success="handleAuditSuccess"
    />

    <!-- Quota Management Dialog -->
    <TenantQuotaForm
      v-model="quotaDialogVisible"
      :tenant-id="tenantId"
      @success="handleQuotaSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowLeft, Check, CircleClose, CircleCheck, Key, Refresh, Setting,
  ShoppingCart, Document, VideoCamera, User, Goods, Film, CopyDocument, Link
} from '@element-plus/icons-vue'
import { tenantApi, type TenantWithConfig, type QuotaUsage, type TenantStatistics, type TenantActivity, type Tenant } from '@/api/tenant'
import TenantAuditForm from '@/components/tenant/TenantAuditForm.vue'
import TenantQuotaForm from '@/components/tenant/TenantQuotaForm.vue'
import TenantOperators from '@/components/tenant/TenantOperators.vue'
import { formatDateTime } from '@/utils/date'
import { buildTenantConsoleUrl } from '@/utils/tenantConsole'

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const tenant = ref<TenantWithConfig | null>(null)
const quotaUsage = ref<QuotaUsage | null>(null)
const statistics = ref<TenantStatistics | null>(null)
const activity = ref<TenantActivity | null>(null)
const secretKeyVisible = ref(false)
const secretKey = ref('')
const auditDialogVisible = ref(false)
const quotaDialogVisible = ref(false)

const tenantId = route.params.id as string

// Convert TenantWithConfig to Tenant for audit form
const tenantForAudit = computed<Tenant | null>(() => {
  if (!tenant.value) return null
  return {
    id: tenant.value.id,
    name: tenant.value.name,
    contact_name: tenant.value.contact_name,
    contact_phone: tenant.value.contact_phone,
    email: tenant.value.email,
    logo: tenant.value.logo,
    status: tenant.value.status,
    created_at: tenant.value.created_at,
    updated_at: tenant.value.updated_at
  }
})

// Format date
function formatDate(dateStr?: string) {
  return formatDateTime(dateStr)
}

// Format number
function formatNumber(num: number) {
  if (num >= 10000) {
    return (num / 10000).toFixed(2) + '万'
  }
  return num.toFixed(2)
}

// Get status type
function getStatusType(status?: string) {
  const map: Record<string, string> = {
    pending: 'warning',
    active: 'success',
    disabled: 'danger'
  }
  return map[status || ''] || 'info'
}

// Get status text
function getStatusText(status?: string) {
  const map: Record<string, string> = {
    pending: '待审核',
    active: '已启用',
    disabled: '已禁用'
  }
  return map[status || ''] || '未知'
}

// Get heartbeat status type
function getHeartbeatStatusType(status?: string) {
  const map: Record<string, string> = {
    online: 'success',
    offline: 'danger',
    degraded: 'warning'
  }
  return map[status || ''] || 'info'
}

// Get heartbeat status text
function getHeartbeatStatusText(status?: string) {
  const map: Record<string, string> = {
    online: '在线',
    offline: '离线',
    degraded: '降级'
  }
  return map[status || ''] || '未知'
}

// Get progress color based on percentage
function getProgressColor(percent: number) {
  if (percent >= 90) return '#F56C6C'
  if (percent >= 70) return '#E6A23C'
  return '#67C23A'
}

// Go back to list
function goBack() {
  router.push('/tenants')
}

// Load tenant data
async function loadTenant() {
  loading.value = true
  try {
    tenant.value = await tenantApi.getById(tenantId)
  } catch (error) {
    ElMessage.error('加载租户信息失败')
  } finally {
    loading.value = false
  }
}

// Load quota usage
async function loadQuotaUsage() {
  try {
    quotaUsage.value = await tenantApi.getQuotaUsage(tenantId)
  } catch (error) {
    console.error('Failed to load quota usage:', error)
  }
}

// Load monitor data (includes statistics and activity)
async function loadMonitorData() {
  try {
    const data = await tenantApi.getMonitorData(tenantId)
    statistics.value = data.statistics || null
    activity.value = data.recent_activity || null
  } catch (error) {
    console.error('Failed to load monitor data:', error)
  }
}

// Refresh quota usage
async function refreshQuotaUsage() {
  await loadQuotaUsage()
  ElMessage.success('配额数据已刷新')
}

// Show audit dialog
function showAuditDialog() {
  auditDialogVisible.value = true
}

// Handle audit success
function handleAuditSuccess() {
  loadTenant()
}

// Show quota management dialog
function showQuotaDialog() {
  quotaDialogVisible.value = true
}

// Handle quota update success
function handleQuotaSuccess() {
  loadQuotaUsage()
}

// Disable tenant
async function handleDisable() {
  try {
    await ElMessageBox.confirm('确定要禁用该租户吗？禁用后租户将无法使用系统。', '确认禁用', {
      type: 'warning'
    })
    await tenantApi.disable(tenantId)
    ElMessage.success('已禁用')
    loadTenant()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '操作失败')
    }
  }
}

// Enable tenant
async function handleEnable() {
  try {
    await ElMessageBox.confirm('确定要启用该租户吗？', '确认启用', {
      type: 'warning'
    })
    await tenantApi.enable(tenantId)
    ElMessage.success('已启用')
    loadTenant()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '操作失败')
    }
  }
}

// Show secret key
async function showSecretKey() {
  try {
    const res = await tenantApi.getSecretKey(tenantId)
    secretKey.value = res.secret_key
    secretKeyVisible.value = true
  } catch (error) {
    ElMessage.error('获取密钥失败')
  }
}

// Copy secret key
function copySecretKey() {
  navigator.clipboard.writeText(secretKey.value)
  ElMessage.success('已复制到剪贴板')
}

function getTenantConsoleUrl() {
  return buildTenantConsoleUrl(window.location.origin, tenantId)
}

function openTenantConsole() {
  window.open(getTenantConsoleUrl(), '_blank', 'noopener,noreferrer')
}

// Copy login link
function copyLoginLink() {
  navigator.clipboard.writeText(getTenantConsoleUrl())
  ElMessage.success('登录链接已复制，可发送给租户运营人员')
}

// Regenerate secret key
async function handleRegenerateKey() {
  try {
    await ElMessageBox.confirm('重新生成密钥后，原密钥将失效，租户需要更新配置。确定要继续吗？', '确认重新生成', {
      type: 'warning'
    })
    const res = await tenantApi.regenerateSecretKey(tenantId)
    secretKey.value = res.secret_key
    ElMessage.success('密钥已重新生成')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('重新生成密钥失败')
    }
  }
}

onMounted(() => {
  loadTenant()
  loadQuotaUsage()
  loadMonitorData()
})
</script>

<style scoped>
.tenant-detail {
  padding: 20px;
}

.page-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 20px;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
}

.content-wrapper {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 8px;
}

.action-buttons {
  margin-top: 20px;
  display: flex;
  gap: 12px;
}

/* Quota styles */
.quota-item {
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
}

.quota-label {
  font-size: 14px;
  color: #606266;
  margin-bottom: 12px;
}

.quota-value {
  font-size: 12px;
  color: #909399;
  margin-top: 8px;
  text-align: right;
}

/* Statistics styles */
.stat-item {
  display: flex;
  align-items: center;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 16px;
  font-size: 24px;
  color: #fff;
}

.stat-icon.sales {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.stat-icon.orders {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.stat-icon.live {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
}

.stat-icon.members {
  background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
}

.stat-icon.products {
  background: linear-gradient(135deg, #fa709a 0%, #fee140 100%);
}

.stat-icon.playback {
  background: linear-gradient(135deg, #a8edea 0%, #fed6e3 100%);
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

.stat-label {
  font-size: 14px;
  color: #606266;
  margin-top: 4px;
}

.stat-sub {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

/* Secret key dialog */
.secret-key-content {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.secret-key-box {
  margin-top: 16px;
}
</style>
