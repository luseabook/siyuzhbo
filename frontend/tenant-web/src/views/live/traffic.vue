<template>
  <div class="traffic-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>直播流量</span>
          <div class="header-stats">
            <el-tag type="success" size="large">消耗总流量: {{ formatTraffic(totalUsed) }}</el-tag>
          </div>
        </div>
      </template>
      
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="类型">
          <el-select v-model="searchForm.type" placeholder="全部类型" clearable>
            <el-option label="直播推流" value="1" />
            <el-option label="直播观看" value="2" />
            <el-option label="回放观看" value="3" />
            <el-option label="流量充值" value="4" />
            <el-option label="套餐赠送" value="5" />
          </el-select>
        </el-form-item>
        <el-form-item label="时间范围">
          <el-date-picker v-model="searchForm.dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchList">搜索</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="trafficList" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="type" label="类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getTypeTag(row.type)">{{ getTypeText(row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="traffic" label="流量变动" width="150">
          <template #default="{ row }">
            <span :class="row.traffic > 0 ? 'text-success' : 'text-danger'">
              {{ row.traffic > 0 ? '+' : '' }}{{ formatTraffic(row.traffic) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="before" label="变动前" width="120">
          <template #default="{ row }">{{ formatTraffic(row.before) }}</template>
        </el-table-column>
        <el-table-column prop="after" label="变动后" width="120">
          <template #default="{ row }">{{ formatTraffic(row.after) }}</template>
        </el-table-column>
        <el-table-column prop="memo" label="备注" min-width="200" />
        <el-table-column prop="created_at" label="时间" width="180" />
      </el-table>
      
      <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="fetchList" style="margin-top: 16px" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import request from '@/api/request'

const loading = ref(false)
const trafficList = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const totalUsed = ref(0)
const searchForm = ref({ type: '', dateRange: [] as string[] })

const typeMap: Record<string, { text: string; tag: string }> = {
  '1': { text: '直播推流', tag: 'primary' },
  '2': { text: '直播观看', tag: 'warning' },
  '3': { text: '回放观看', tag: 'info' },
  '4': { text: '流量充值', tag: 'success' },
  '5': { text: '套餐赠送', tag: 'success' },
}

const getTypeText = (type: string) => typeMap[type]?.text || type
const getTypeTag = (type: string) => (typeMap[type]?.tag || 'info') as 'primary' | 'success' | 'warning' | 'danger' | 'info'

const formatTraffic = (bytes: number) => {
  if (!bytes) return '0 B'
  const abs = Math.abs(bytes)
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let val = abs
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024
    i++
  }
  return (bytes < 0 ? '-' : '') + val.toFixed(2) + ' ' + units[i]
}

const fetchList = async () => {
  loading.value = true
  try {
    const params: Record<string, any> = { page: page.value, page_size: pageSize.value, ...searchForm.value }
    if (searchForm.value.dateRange?.length === 2) {
      params.start_date = searchForm.value.dateRange[0]
      params.end_date = searchForm.value.dateRange[1]
    }
    const res = await request.get('/operator/live/traffic', { params })
    trafficList.value = res.data?.list || []
    total.value = res.data?.total || 0
    totalUsed.value = res.data?.total_used || 0
  } catch {
    trafficList.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

onMounted(fetchList)
</script>

<style scoped>
.traffic-page { padding: 20px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.header-stats { display: flex; gap: 12px; }
.search-form { margin-bottom: 16px; }
.text-success { color: #67c23a; font-weight: bold; }
.text-danger { color: #f56c6c; font-weight: bold; }
</style>
