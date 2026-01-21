<template>
  <div class="push-data-page">
    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stats-cards">
      <el-col :span="6">
        <el-card shadow="hover">
          <template #header><div class="card-header"><el-icon><VideoCamera /></el-icon><span>直播场次</span></div></template>
          <div class="stat-value">{{ stats.total_sessions }}</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <template #header><div class="card-header"><el-icon><Timer /></el-icon><span>总时长</span></div></template>
          <div class="stat-value">{{ formatDuration(stats.total_duration) }}</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <template #header><div class="card-header"><el-icon><DataLine /></el-icon><span>预估流量</span></div></template>
          <div class="stat-value estimated">{{ formatTraffic(stats.total_estimated_traffic) }}</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <template #header><div class="card-header"><el-icon><CircleCheck /></el-icon><span>实际流量</span></div></template>
          <div class="stat-value synced">{{ formatTraffic(stats.total_actual_traffic) }}</div>
        </el-card>
      </el-col>
    </el-row>

    <el-card>
      <template #header>
        <div class="card-header">
          <span>推流数据</span>
          <el-button type="primary" @click="fetchList"><el-icon><Refresh /></el-icon>刷新</el-button>
        </div>
      </template>
      
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="租户">
          <el-select v-model="searchForm.tenant_id" placeholder="选择租户" clearable filterable style="width: 200px">
            <el-option v-for="t in tenantOptions" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="直播间">
          <el-input v-model="searchForm.room_name" placeholder="直播间名称" clearable style="width: 150px" />
        </el-form-item>
        <el-form-item label="时间范围">
          <el-date-picker v-model="searchForm.dateRange" type="daterange" range-separator="至" start-placeholder="开始" end-placeholder="结束" value-format="YYYY-MM-DD" style="width: 240px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchList">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="pushDataList" v-loading="loading" border>
        <el-table-column prop="tenant_name" label="租户" width="100" />
        <el-table-column prop="room_name" label="直播间" min-width="100" show-overflow-tooltip />
        <el-table-column prop="start_time" label="开始时间" width="160">
          <template #default="{ row }">{{ formatTime(row.start_time) }}</template>
        </el-table-column>
        <el-table-column prop="end_time" label="结束时间" width="160">
          <template #default="{ row }">{{ formatTime(row.end_time) }}</template>
        </el-table-column>
        <el-table-column prop="duration" label="时长" width="80">
          <template #default="{ row }">{{ formatDurationShort(row.duration) }}</template>
        </el-table-column>
        <el-table-column label="分辨率" width="90">
          <template #default="{ row }">
            {{ row.width && row.height ? `${row.width}x${row.height}` : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="预估流量" width="100">
          <template #default="{ row }">
            <span class="estimated">{{ row.estimated_traffic_bytes ? formatTrafficBytes(row.estimated_traffic_bytes) : '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="实际流量" width="100">
          <template #default="{ row }">
            <span :class="{ 'synced': row.actual_traffic_bytes > 0 }">
              {{ row.actual_traffic_bytes ? formatTrafficBytes(row.actual_traffic_bytes) : '-' }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="sync_status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getSyncStatusType(row.sync_status)" size="small">
              {{ getSyncStatusText(row.sync_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="70" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="showDetail(row)">详情</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" :page-sizes="[20, 50, 100]" layout="total, sizes, prev, pager, next" @size-change="fetchList" @current-change="fetchList" style="margin-top: 16px; justify-content: flex-end" />
    </el-card>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailVisible" title="推流数据详情" width="800px">
      <el-descriptions :column="2" border v-if="currentItem">
        <el-descriptions-item label="租户" :span="1">{{ currentItem.tenant_name }}</el-descriptions-item>
        <el-descriptions-item label="直播间" :span="1">{{ currentItem.room_name }}</el-descriptions-item>
        <el-descriptions-item label="场次ID" :span="2">{{ currentItem.group_id }}</el-descriptions-item>
        <el-descriptions-item label="房间ID" :span="2">{{ currentItem.room_id }}</el-descriptions-item>
        <el-descriptions-item label="开始时间" :span="1">{{ formatTime(currentItem.start_time) }}</el-descriptions-item>
        <el-descriptions-item label="结束时间" :span="1">{{ formatTime(currentItem.end_time) }}</el-descriptions-item>
        <el-descriptions-item label="直播时长" :span="1">{{ formatDurationShort(currentItem.duration) }}</el-descriptions-item>
        <el-descriptions-item label="分辨率" :span="1">{{ currentItem.width && currentItem.height ? `${currentItem.width}x${currentItem.height}` : '-' }}</el-descriptions-item>
        <el-descriptions-item label="平均码率" :span="1">{{ currentItem.avg_bitrate_kbps ? `${currentItem.avg_bitrate_kbps} Kbps` : '-' }}</el-descriptions-item>
        <el-descriptions-item label="同步状态" :span="1">
          <el-tag :type="getSyncStatusType(currentItem.sync_status)">{{ getSyncStatusText(currentItem.sync_status) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="预估流量" :span="1">
          <span class="estimated">{{ currentItem.estimated_traffic_bytes ? formatTrafficBytes(currentItem.estimated_traffic_bytes) : '-' }}</span>
          <el-tooltip content="基于分辨率估算码率 × 时长计算" placement="top">
            <el-icon style="margin-left: 4px; color: #909399;"><QuestionFilled /></el-icon>
          </el-tooltip>
        </el-descriptions-item>
        <el-descriptions-item label="实际流量" :span="1">
          <span :class="{ 'synced': currentItem.actual_traffic_bytes > 0 }">
            {{ currentItem.actual_traffic_bytes ? formatTrafficBytes(currentItem.actual_traffic_bytes) : '待同步' }}
          </span>
          <el-tooltip content="从阿里云日志/账单获取的精确流量" placement="top">
            <el-icon style="margin-left: 4px; color: #909399;"><QuestionFilled /></el-icon>
          </el-tooltip>
        </el-descriptions-item>
        <el-descriptions-item label="峰值观看" :span="1">{{ currentItem.peak_viewers || 0 }}</el-descriptions-item>
        <el-descriptions-item label="累计观看" :span="1">{{ currentItem.total_viewers || 0 }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Refresh, VideoCamera, Timer, DataLine, CircleCheck, QuestionFilled } from '@element-plus/icons-vue'
import request from '@/api/request'
import { tenantApi } from '@/api/tenant'

const loading = ref(false)
const pushDataList = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const tenantOptions = ref<any[]>([])
const detailVisible = ref(false)
const currentItem = ref<any>(null)

const searchForm = reactive({ tenant_id: '', room_name: '', dateRange: [] as string[] })
const stats = reactive({ total_sessions: 0, total_duration: 0, total_estimated_traffic: 0, total_actual_traffic: 0 })

const formatTime = (timestamp: number) => {
  if (!timestamp) return '-'
  return new Date(timestamp * 1000).toLocaleString('zh-CN')
}

const formatDuration = (seconds: number) => {
  if (!seconds) return '0'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (h > 0) return `${h}小时${m}分`
  return `${m}分钟`
}

const formatDurationShort = (seconds: number) => {
  if (!seconds) return '-'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  if (h > 0) return `${h}h${m}m`
  if (m > 0) return `${m}m${s}s`
  return `${s}s`
}

const formatTraffic = (bytes: number) => {
  if (!bytes) return '0 GB'
  const gb = bytes / (1024 * 1024 * 1024)
  return gb.toFixed(2) + ' GB'
}

const formatTrafficBytes = (bytes: number) => {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0, val = bytes
  while (val >= 1024 && i < units.length - 1) { val /= 1024; i++ }
  return val.toFixed(2) + ' ' + units[i]
}

const getSyncStatusType = (status: number) => {
  const types: Record<number, string> = { 0: 'info', 1: 'warning', 2: 'success', 3: 'danger' }
  return types[status] || 'info'
}

const getSyncStatusText = (status: number) => {
  const texts: Record<number, string> = { 0: '未计算', 1: '已预估', 2: '已同步', 3: '同步失败' }
  return texts[status] || '未知'
}

const fetchList = async () => {
  loading.value = true
  try {
    const params: Record<string, any> = { page: page.value, page_size: pageSize.value, ...searchForm }
    if (searchForm.dateRange?.length === 2) {
      params.start_date = searchForm.dateRange[0]
      params.end_date = searchForm.dateRange[1]
    }
    delete params.dateRange
    const res = await request.get('/admin/push-data', { params })
    pushDataList.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch { pushDataList.value = []; total.value = 0 }
  finally { loading.value = false }
}

const fetchStats = async () => {
  try {
    const res = await request.get('/admin/push-data/stats', { params: { tenant_id: searchForm.tenant_id } })
    Object.assign(stats, res.data || {})
  } catch { /* ignore */ }
}

const loadTenants = async () => {
  try {
    const res = await tenantApi.list({ per_page: 1000 })
    tenantOptions.value = res.data || []
  } catch { /* ignore */ }
}

const resetSearch = () => {
  searchForm.tenant_id = ''
  searchForm.room_name = ''
  searchForm.dateRange = []
  page.value = 1
  fetchList()
  fetchStats()
}

const showDetail = (row: any) => {
  currentItem.value = row
  detailVisible.value = true
}

onMounted(() => {
  loadTenants()
  fetchList()
  fetchStats()
})
</script>

<style scoped>
.push-data-page { padding: 20px; }
.stats-cards { margin-bottom: 20px; }
.stats-cards .el-card { text-align: center; }
.card-header { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.card-header .el-icon { font-size: 18px; color: #409EFF; }
.stat-value { font-size: 28px; font-weight: bold; color: #303133; }
.stat-value.synced { color: #67c23a; }
.stat-value.estimated { color: #e6a23c; }
.search-form { margin-bottom: 16px; }
.synced { color: #67c23a; font-weight: 500; }
.estimated { color: #e6a23c; font-weight: 500; }
.error-text { color: #f56c6c; }
:deep(.el-descriptions__label) {
  width: 70px !important;
  min-width: 70px !important;
  white-space: nowrap !important;
}
:deep(.el-descriptions__content) {
  word-break: break-all;
}
</style>
