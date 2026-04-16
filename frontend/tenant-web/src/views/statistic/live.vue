<template>
  <div class="live-stat-page">
    <div class="page-header">
      <el-date-picker v-model="dateRange" type="daterange" start-placeholder="开始日期" end-placeholder="结束日期" @change="fetchData" />
    </div>
    <el-row :gutter="16" class="stat-cards">
      <el-col :span="4"><el-card shadow="never"><div class="stat-item"><div class="stat-value">{{ stats.total_rooms }}</div><div class="stat-label">直播场次</div></div></el-card></el-col>
      <el-col :span="4"><el-card shadow="never"><div class="stat-item"><div class="stat-value">{{ stats.total_duration }}</div><div class="stat-label">总时长(小时)</div></div></el-card></el-col>
      <el-col :span="4"><el-card shadow="never"><div class="stat-item"><div class="stat-value">{{ stats.total_views }}</div><div class="stat-label">总观看人次</div></div></el-card></el-col>
      <el-col :span="4"><el-card shadow="never"><div class="stat-item"><div class="stat-value">{{ stats.max_online }}</div><div class="stat-label">最高在线</div></div></el-card></el-col>
      <el-col :span="4"><el-card shadow="never"><div class="stat-item"><div class="stat-value">¥{{ stats.total_sales }}</div><div class="stat-label">直播销售额</div></div></el-card></el-col>
      <el-col :span="4"><el-card shadow="never"><div class="stat-item"><div class="stat-value">{{ stats.total_orders }}</div><div class="stat-label">直播订单数</div></div></el-card></el-col>
    </el-row>
    <el-row :gutter="16">
      <el-col :span="12"><el-card header="直播场次趋势"><div ref="roomChart" style="height: 300px"></div></el-card></el-col>
      <el-col :span="12"><el-card header="观看人次趋势"><div ref="viewChart" style="height: 300px"></div></el-card></el-col>
    </el-row>
    <el-card header="直播间排行" style="margin-top: 16px">
      <el-table :data="roomRank" border>
        <el-table-column type="index" label="排名" width="60" />
        <el-table-column prop="name" label="直播间名称" />
        <el-table-column prop="view_count" label="观看人次" width="100" />
        <el-table-column prop="max_online" label="最高在线" width="100" />
        <el-table-column prop="duration" label="时长(分钟)" width="100" />
        <el-table-column prop="sales" label="销售额" width="120"><template #default="{ row }">¥{{ row.sales }}</template></el-table-column>
        <el-table-column prop="orders" label="订单数" width="80" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { BarChart, LineChart } from 'echarts/charts'
import { TooltipComponent } from 'echarts/components'
import { type ECharts, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import request from '@/api/request'

use([BarChart, LineChart, TooltipComponent, CanvasRenderer])

const dateRange = ref<[Date, Date] | null>(null)
const stats = ref({ total_rooms: 0, total_duration: 0, total_views: 0, max_online: 0, total_sales: '0.00', total_orders: 0 })
const roomRank = ref<any[]>([])
const roomChart = ref<HTMLElement>()
const viewChart = ref<HTMLElement>()
let charts: ECharts[] = []

const fetchData = async () => {
  const params: Record<string, any> = {}
  if (dateRange.value) { params.start_date = dateRange.value[0]; params.end_date = dateRange.value[1] }
  try {
    const res = await request.get('/operator/statistics/live', { params })
    const data = res.data || {}
    stats.value = data.summary || stats.value
    roomRank.value = data.rank || []
    renderCharts(data)
  } catch {
    // ignore
  }
}

const renderCharts = (data: any) => {
  charts.forEach(c => c.dispose())
  charts = []
  if (roomChart.value) {
    const c = init(roomChart.value)
    c.setOption({ xAxis: { type: 'category', data: data.rooms?.dates || [] }, yAxis: { type: 'value' }, series: [{ data: data.rooms?.values || [], type: 'bar' }], tooltip: { trigger: 'axis' } })
    charts.push(c)
  }
  if (viewChart.value) {
    const c = init(viewChart.value)
    c.setOption({ xAxis: { type: 'category', data: data.views?.dates || [] }, yAxis: { type: 'value' }, series: [{ data: data.views?.values || [], type: 'line', smooth: true, areaStyle: {} }], tooltip: { trigger: 'axis' } })
    charts.push(c)
  }
}

onMounted(fetchData)
onUnmounted(() => charts.forEach(c => c.dispose()))
</script>

<style scoped>
.live-stat-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
.stat-cards { margin-bottom: 16px; }
.stat-item { text-align: center; }
.stat-value { font-size: 24px; font-weight: bold; color: #409EFF; }
.stat-label { font-size: 12px; color: #999; margin-top: 4px; }
</style>
