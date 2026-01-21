<template>
  <div class="push-data-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>推流数据</span>
          <el-button type="primary" @click="fetchList">
            <el-icon><Refresh /></el-icon>刷新
          </el-button>
        </div>
      </template>
      
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="直播间">
          <el-input v-model="searchForm.room_name" placeholder="直播间名称" clearable />
        </el-form-item>
        <el-form-item label="时间范围">
          <el-date-picker v-model="searchForm.dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchList">搜索</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="pushDataList" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="room_name" label="直播间" min-width="120" show-overflow-tooltip />
        <el-table-column prop="group_id" label="场次ID" width="110" show-overflow-tooltip />
        <el-table-column prop="start_time" label="开始时间" width="160">
          <template #default="{ row }">{{ formatTime(row.start_time) }}</template>
        </el-table-column>
        <el-table-column prop="end_time" label="结束时间" width="160">
          <template #default="{ row }">{{ formatTime(row.end_time) }}</template>
        </el-table-column>
        <el-table-column prop="duration" label="时长" width="90">
          <template #default="{ row }">{{ formatDuration(row.duration) }}</template>
        </el-table-column>
        <el-table-column label="分辨率" width="90">
          <template #default="{ row }">
            {{ row.width && row.height ? `${row.width}x${row.height}` : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="预估流量" width="100">
          <template #default="{ row }">
            <span class="estimated">{{ row.estimated_traffic_bytes ? formatTraffic(row.estimated_traffic_bytes) : '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="实际流量" width="100">
          <template #default="{ row }">
            <span :class="{ 'synced': row.actual_traffic_bytes > 0 }">
              {{ row.actual_traffic_bytes ? formatTraffic(row.actual_traffic_bytes) : '-' }}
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
      </el-table>
      
      <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="fetchList" style="margin-top: 16px" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import request from '@/api/request'

const loading = ref(false)
const pushDataList = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const searchForm = ref({ room_name: '', dateRange: [] as string[] })

const formatTime = (timestamp: number) => {
  if (!timestamp) return '-'
  const date = new Date(timestamp * 1000)
  return date.toLocaleString('zh-CN')
}

const formatDuration = (seconds: number) => {
  if (!seconds) return '-'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  if (h > 0) return `${h}h${m}m`
  if (m > 0) return `${m}m${s}s`
  return `${s}s`
}

const formatTraffic = (bytes: number) => {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let val = bytes
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024
    i++
  }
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
    const params: Record<string, any> = { page: page.value, page_size: pageSize.value, ...searchForm.value }
    if (searchForm.value.dateRange?.length === 2) {
      params.start_date = searchForm.value.dateRange[0]
      params.end_date = searchForm.value.dateRange[1]
    }
    const res = await request.get('/operator/live/push-data', { params })
    pushDataList.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch {
    pushDataList.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

onMounted(fetchList)
</script>

<style scoped>
.push-data-page { padding: 20px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.search-form { margin-bottom: 16px; }
.synced { color: #67c23a; font-weight: 500; }
.estimated { color: #e6a23c; font-weight: 500; }
</style>
