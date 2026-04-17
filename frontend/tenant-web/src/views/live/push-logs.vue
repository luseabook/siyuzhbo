<template>
  <div class="push-logs">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>推流日志</span>
          <div class="header-actions">
            <el-button @click="exportLogs" :loading="exporting">
              <el-icon><Download /></el-icon>
              导出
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
          <el-form-item label="直播间">
            <el-select 
              v-model="filters.roomId" 
              placeholder="选择直播间" 
              clearable
              filterable
              style="width: 200px"
            >
              <el-option
                v-for="room in roomOptions"
                :key="room.id"
                :label="room.name"
                :value="room.id"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="filters.status" placeholder="选择状态" clearable style="width: 120px">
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
              style="width: 340px"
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
        <el-statistic title="总记录" :value="stats.total" />
        <el-statistic title="已生成" :value="stats.generated" />
        <el-statistic title="使用中" :value="stats.used" />
        <el-statistic title="已过期" :value="stats.expired" />
      </div>

      <!-- 日志表格 -->
      <el-table :data="logs" v-loading="loading" style="width: 100%">
        <el-table-column prop="room_name" label="直播间" width="150">
          <template #default="{ row }">
            {{ row.room_name || row.room_id?.substring(0, 8) + '...' }}
          </template>
        </el-table-column>
        <el-table-column prop="stream_name" label="流名称" width="180">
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
        <!-- 推流流量列 (Requirements 9.1) -->
        <el-table-column prop="push_traffic_bytes" label="推流流量" width="110" align="right">
          <template #default="{ row }">
            <span :class="getTrafficValueClass(row.traffic_sync_status)">
              {{ formatTrafficBytes(row.push_traffic_bytes) }}
            </span>
          </template>
        </el-table-column>
        <!-- 播放流量列 (Requirements 9.1) -->
        <el-table-column prop="play_traffic_bytes" label="播放流量" width="110" align="right">
          <template #default="{ row }">
            <span :class="getTrafficValueClass(row.traffic_sync_status)">
              {{ formatTrafficBytes(row.play_traffic_bytes) }}
            </span>
          </template>
        </el-table-column>
        <!-- 同步状态列 (Requirements 9.3, 9.4) -->
        <el-table-column prop="traffic_sync_status" label="同步状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag 
              :type="getSyncStatusType(row.traffic_sync_status)" 
              size="small"
              :effect="row.traffic_sync_status === 2 ? 'dark' : 'light'"
            >
              {{ getSyncStatusLabel(row.traffic_sync_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="push_url" label="推流URL" min-width="220">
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
        <el-table-column prop="expire_time" label="过期时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.expire_time) }}
          </template>
        </el-table-column>
        <el-table-column prop="used_at" label="使用时间" width="160">
          <template #default="{ row }">
            {{ row.used_at ? formatDate(row.used_at) : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="80" fixed="right">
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
    <el-dialog v-model="detailDialogVisible" title="推流日志详情" width="700px">
      <el-descriptions :column="1" border v-if="currentLog">
        <el-descriptions-item label="日志ID">{{ currentLog.id }}</el-descriptions-item>
        <el-descriptions-item label="直播间">{{ currentLog.room_name || currentLog.room_id }}</el-descriptions-item>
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
      
      <!-- Traffic Detail Card - Requirements: 9.2 -->
      <TrafficDetailCard 
        v-if="currentLog" 
        :traffic-data="currentLog" 
        class="traffic-detail-section"
      />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search, Refresh, Download } from '@element-plus/icons-vue'
import { getLiveRooms, getPushURLLogs, getPushURLLogStats, type LiveRoom, type PushURLLog, type TrafficSyncStatus } from '@/api/live'
import { TrafficDetailCard } from '@/components/live'

const router = useRouter()

// State
const loading = ref(false)
const exporting = ref(false)
const logs = ref<PushURLLog[]>([])
const roomOptions = ref<LiveRoom[]>([])
const detailDialogVisible = ref(false)
const currentLog = ref<PushURLLog | null>(null)

// Filters
const filters = reactive({
  roomId: '',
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
const stats = reactive({
  total: 0,
  generated: 0,
  used: 0,
  expired: 0,
  invalidated: 0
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

// Load room options
async function loadRoomOptions() {
  try {
    const res = await getLiveRooms({ per_page: 1000 })
    roomOptions.value = res.data || []
  } catch (error) {
    console.error('Failed to load rooms:', error)
  }
}

// Load statistics
async function loadStats() {
  try {
    const res = await getPushURLLogStats()
    stats.total = res.total || 0
    stats.generated = res.generated || 0
    stats.used = res.used || 0
    stats.expired = res.expired || 0
    stats.invalidated = res.invalidated || 0
  } catch (error) {
    console.error('Failed to load stats:', error)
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
    
    if (filters.roomId) {
      params.room_id = filters.roomId
    }
    if (filters.status) {
      params.status = filters.status
    }
    if (filters.dateRange && filters.dateRange.length === 2) {
      params.start_time = filters.dateRange[0]
      params.end_time = filters.dateRange[1]
    }

    const res = await getPushURLLogs(params)
    logs.value = res.data || []
    pagination.total = res.total || 0
  } catch (error: any) {
    console.error('Failed to load logs:', error)
    ElMessage.error(error.response?.data?.msg || '加载推流日志失败')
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
  filters.roomId = ''
  filters.status = ''
  filters.dateRange = []
  pagination.page = 1
  loadLogs()
}

// Export logs
async function exportLogs() {
  exporting.value = true
  try {
    const exportData = logs.value.map(log => ({
      ID: log.id,
      直播间: log.room_name || log.room_id,
      流名称: log.stream_name,
      状态: getStatusLabel(log.status),
      推流流量: formatTrafficBytes(log.push_traffic_bytes),
      播放流量: formatTrafficBytes(log.play_traffic_bytes),
      同步状态: getSyncStatusLabel(log.traffic_sync_status),
      推流URL: log.push_url,
      过期时间: formatDate(log.expire_time),
      使用时间: log.used_at ? formatDate(log.used_at) : '',
      创建时间: formatDate(log.created_at)
    }))
    
    const headers = Object.keys(exportData[0] || {})
    const csvContent = [
      headers.join(','),
      ...exportData.map(row => headers.map(h => `"${row[h as keyof typeof row] || ''}"`).join(','))
    ].join('\n')
    
    const blob = new Blob(['\ufeff' + csvContent], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `推流日志_${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(url)
    
    ElMessage.success('导出成功')
  } catch {
    ElMessage.error('导出失败')
  } finally {
    exporting.value = false
  }
}

// Show detail (dialog or navigate to detail page)
function showDetail(log: PushURLLog, useDialog = true) {
  if (useDialog) {
    currentLog.value = log
    detailDialogVisible.value = true
  } else {
    // Navigate to detail page with log data in state
    router.push({
      path: `/live/push-logs/${log.id}`,
      state: { pushLog: log } as unknown as History['state']
    })
  }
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
    generated: 'info',
    used: 'success',
    expired: 'warning',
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

// Traffic sync status helpers (Requirements 9.3, 9.4)
function getSyncStatusType(status?: TrafficSyncStatus): 'success' | 'warning' | 'info' | 'danger' {
  const types: Record<number, 'success' | 'warning' | 'info' | 'danger'> = {
    0: 'info',      // 待同步 - 灰色
    1: 'warning',   // 同步中 - 黄色
    2: 'success',   // 已同步 - 绿色
    3: 'danger'     // 同步失败 - 红色
  }
  return types[status ?? 0] || 'info'
}

function getSyncStatusLabel(status?: TrafficSyncStatus): string {
  const labels: Record<number, string> = {
    0: '待同步',
    1: '同步中',
    2: '已同步',
    3: '同步失败'
  }
  return labels[status ?? 0] || '待同步'
}

// Traffic value class based on sync status (Requirements 9.3, 9.4)
function getTrafficValueClass(status?: TrafficSyncStatus): string {
  if (status === 2) {
    return 'traffic-synced'  // 已同步 - 绿色精准值
  }
  return 'traffic-estimated'  // 待同步/同步中/失败 - 灰色估算值
}

// Format traffic bytes to human readable format
function formatTrafficBytes(bytes?: number): string {
  if (bytes === undefined || bytes === null || bytes === 0) {
    return '-'
  }
  
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let unitIndex = 0
  let value = bytes
  
  while (value >= 1024 && unitIndex < units.length - 1) {
    value /= 1024
    unitIndex++
  }
  
  return `${value.toFixed(2)} ${units[unitIndex]}`
}

function truncateUrl(url: string): string {
  if (!url) return '-'
  if (url.length <= 40) return url
  return url.substring(0, 40) + '...'
}

function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

// Initialize
onMounted(() => {
  loadRoomOptions()
  loadStats()
  loadLogs()
})
</script>

<style scoped>
.push-logs {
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

.stream-name {
  font-family: monospace;
  font-size: 13px;
  max-width: 160px;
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
  max-width: 180px;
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

/* Traffic Detail Section - Requirements: 9.2 */
.traffic-detail-section {
  margin-top: 20px;
}

/* Traffic value styles (Requirements 9.3, 9.4) */
.traffic-synced {
  color: #67c23a;
  font-weight: 500;
}

.traffic-estimated {
  color: #909399;
}

.sync-time {
  margin-left: 8px;
  color: #909399;
  font-size: 12px;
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
