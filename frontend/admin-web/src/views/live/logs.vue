<template>
  <div class="live-logs">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>推流日志</span>
          <div class="header-actions">
            <el-button @click="exportLogs" :loading="exporting">
              <el-icon><Download /></el-icon>
              导出日志
            </el-button>
            <el-button @click="loadLogs" :loading="loading">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
      </template>

      <!-- 筛选条件 -->
      <div class="filter-row">
        <el-form :inline="true" :model="filters" class="filter-form">
          <el-form-item label="租户">
            <el-select 
              v-model="filters.tenantId" 
              placeholder="选择租户" 
              clearable
              filterable
              style="width: 200px"
            >
              <el-option
                v-for="tenant in tenantOptions"
                :key="tenant.id"
                :label="tenant.name"
                :value="tenant.id"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="filters.status" placeholder="选择状态" clearable style="width: 140px">
              <el-option label="已生成" value="generated" />
              <el-option label="使用中" value="used" />
              <el-option label="已过期" value="expired" />
              <el-option label="已失效" value="invalidated" />
            </el-select>
          </el-form-item>
          <el-form-item label="时间范围">
            <el-date-picker
              v-model="filters.dateRange"
              type="datetimerange"
              range-separator="至"
              start-placeholder="开始时间"
              end-placeholder="结束时间"
              :shortcuts="dateShortcuts"
              value-format="YYYY-MM-DD HH:mm:ss"
              style="width: 360px"
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              查询
            </el-button>
            <el-button @click="resetFilters">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 统计卡片 -->
      <div class="stats-row">
        <el-statistic title="总记录数" :value="pagination.total" />
        <el-statistic title="已生成" :value="stats.generated" />
        <el-statistic title="使用中" :value="stats.used" />
        <el-statistic title="已过期" :value="stats.expired" />
      </div>

      <!-- 日志表格 -->
      <el-table :data="logs" v-loading="loading" style="width: 100%">
        <el-table-column prop="tenant_id" label="租户" width="180">
          <template #default="{ row }">
            <div class="tenant-cell">
              <span>{{ getTenantName(row.tenant_id) }}</span>
              <el-tag size="small" type="info">{{ row.tenant_id?.substring(0, 8) }}...</el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="stream_name" label="流名称" width="200">
          <template #default="{ row }">
            <el-tooltip :content="row.stream_name" placement="top">
              <span class="stream-name">{{ row.stream_name || '-' }}</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="push_url" label="推流URL" min-width="250">
          <template #default="{ row }">
            <div class="url-cell">
              <el-tooltip :content="row.push_url" placement="top">
                <span class="url-text">{{ truncateUrl(row.push_url) }}</span>
              </el-tooltip>
              <el-button type="primary" link size="small" @click="copyUrl(row.push_url)">
                复制
              </el-button>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="expire_time" label="过期时间" width="170">
          <template #default="{ row }">
            {{ formatDate(row.expire_time) }}
          </template>
        </el-table-column>
        <el-table-column prop="used_at" label="使用时间" width="170">
          <template #default="{ row }">
            {{ row.used_at ? formatDate(row.used_at) : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="showDetail(row)">
              详情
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
          @size-change="loadLogs"
          @current-change="loadLogs"
        />
      </div>
    </el-card>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="推流日志详情" width="600px">
      <el-descriptions :column="1" border v-if="currentLog">
        <el-descriptions-item label="日志ID">{{ currentLog.id }}</el-descriptions-item>
        <el-descriptions-item label="租户ID">{{ currentLog.tenant_id }}</el-descriptions-item>
        <el-descriptions-item label="租户名称">{{ getTenantName(currentLog.tenant_id) }}</el-descriptions-item>
        <el-descriptions-item label="房间ID">{{ currentLog.room_id }}</el-descriptions-item>
        <el-descriptions-item label="流名称">{{ currentLog.stream_name || '-' }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(currentLog.status)">
            {{ getStatusLabel(currentLog.status) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="推流URL">
          <div class="detail-url">
            <code>{{ currentLog.push_url }}</code>
            <el-button type="primary" link size="small" @click="copyUrl(currentLog.push_url)">
              复制
            </el-button>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="过期时间">{{ formatDate(currentLog.expire_time) }}</el-descriptions-item>
        <el-descriptions-item label="使用时间">{{ currentLog.used_at ? formatDate(currentLog.used_at) : '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDate(currentLog.created_at) }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, Refresh, Download } from '@element-plus/icons-vue'
import { tenantApi, type Tenant } from '@/api/tenant'
import { liveApi, type PushURLLog } from '@/api/live'
import { formatDateTime } from '@/utils/date'

// State
const loading = ref(false)
const exporting = ref(false)
const logs = ref<PushURLLog[]>([])
const tenantOptions = ref<Tenant[]>([])
const detailDialogVisible = ref(false)
const currentLog = ref<PushURLLog | null>(null)

// Filters
const filters = reactive({
  tenantId: '',
  status: '',
  dateRange: [] as string[]
})

// Pagination
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// Statistics
const stats = computed(() => {
  const result = { generated: 0, used: 0, expired: 0, invalidated: 0 }
  logs.value.forEach(log => {
    if (log.status in result) {
      result[log.status as keyof typeof result]++
    }
  })
  return result
})

// Date shortcuts
const dateShortcuts = [
  {
    text: '最近1小时',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000)
      return [start, end]
    }
  },
  {
    text: '今天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setHours(0, 0, 0, 0)
      return [start, end]
    }
  },
  {
    text: '最近7天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 7)
      return [start, end]
    }
  },
  {
    text: '最近30天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 30)
      return [start, end]
    }
  }
]

// Tenant name map
const tenantNameMap = computed(() => {
  const map: Record<string, string> = {}
  tenantOptions.value.forEach(t => {
    map[t.id] = t.name
  })
  return map
})

// Get tenant name by ID
function getTenantName(tenantId: string): string {
  return tenantNameMap.value[tenantId] || tenantId?.substring(0, 8) + '...'
}

// Load tenant options
async function loadTenantOptions() {
  try {
    const res = await tenantApi.list({ per_page: 1000 })
    tenantOptions.value = res.data || []
  } catch (error) {
    console.error('Failed to load tenants:', error)
  }
}

// Load logs
async function loadLogs() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      per_page: pagination.pageSize
    }
    
    if (filters.tenantId) {
      params.tenant_id = filters.tenantId
    }
    if (filters.status) {
      params.status = filters.status
    }
    if (filters.dateRange && filters.dateRange.length === 2) {
      params.start_time = filters.dateRange[0]
      params.end_time = filters.dateRange[1]
    }

    const res = await liveApi.getPushURLLogs(params)
    logs.value = res.data || []
    pagination.total = res.total || 0
  } catch (error: any) {
    console.error('Failed to load logs:', error)
    ElMessage.error(error.response?.data?.message || '加载推流日志失败')
    logs.value = []
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  pagination.page = 1
  loadLogs()
}

// Reset filters
function resetFilters() {
  filters.tenantId = ''
  filters.status = ''
  filters.dateRange = []
  pagination.page = 1
  loadLogs()
}

// Export logs
async function exportLogs() {
  exporting.value = true
  try {
    // 构建导出数据
    const exportData = logs.value.map(log => ({
      ID: log.id,
      租户ID: log.tenant_id,
      租户名称: getTenantName(log.tenant_id),
      房间ID: log.room_id,
      流名称: log.stream_name,
      状态: getStatusLabel(log.status),
      推流URL: log.push_url,
      过期时间: formatDate(log.expire_time),
      使用时间: log.used_at ? formatDate(log.used_at) : '',
      创建时间: formatDate(log.created_at)
    }))
    
    // 转换为CSV
    const headers = Object.keys(exportData[0] || {})
    const csvContent = [
      headers.join(','),
      ...exportData.map(row => headers.map(h => `"${row[h as keyof typeof row] || ''}"`).join(','))
    ].join('\n')
    
    // 下载文件
    const blob = new Blob(['\ufeff' + csvContent], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `推流日志_${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(url)
    
    ElMessage.success('日志导出成功')
  } catch (error) {
    ElMessage.error('导出失败')
  } finally {
    exporting.value = false
  }
}

// Show detail
function showDetail(log: PushURLLog) {
  currentLog.value = log
  detailDialogVisible.value = true
}

// Copy URL
function copyUrl(url: string) {
  navigator.clipboard.writeText(url).then(() => {
    ElMessage.success('URL已复制到剪贴板')
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}

// Helper functions
function getStatusType(status: string): 'success' | 'warning' | 'info' | 'danger' {
  const types: Record<string, 'success' | 'warning' | 'info' | 'danger'> = {
    generated: 'primary' as 'info',
    used: 'success',
    expired: 'info',
    invalidated: 'danger'
  }
  return types[status] || 'info'
}

function getStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    generated: '已生成',
    used: '使用中',
    expired: '已过期',
    invalidated: '已失效'
  }
  return labels[status] || status
}

function truncateUrl(url: string): string {
  if (!url) return '-'
  if (url.length <= 50) return url
  return url.substring(0, 50) + '...'
}

function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  return formatDateTime(dateStr)
}

// Initialize
onMounted(() => {
  loadTenantOptions()
  loadLogs()
})
</script>

<style scoped>
.live-logs {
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
  gap: 10px;
}

.filter-row {
  margin-bottom: 20px;
  padding: 16px;
  background: #fafafa;
  border-radius: 8px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.stats-row {
  display: flex;
  gap: 40px;
  margin-bottom: 20px;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
}

.tenant-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.stream-name {
  font-family: monospace;
  font-size: 13px;
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.url-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.url-text {
  font-family: monospace;
  font-size: 12px;
  color: #606266;
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.detail-url {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.detail-url code {
  word-break: break-all;
  background: #f5f7fa;
  padding: 8px;
  border-radius: 4px;
  font-size: 12px;
  flex: 1;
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

:deep(.el-form-item) {
  margin-bottom: 0;
}
</style>
