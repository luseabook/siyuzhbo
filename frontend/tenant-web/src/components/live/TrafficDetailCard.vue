<template>
  <el-card class="traffic-detail-card" shadow="hover">
    <template #header>
      <div class="card-header">
        <span><el-icon><DataLine /></el-icon> 流量详情</span>
        <el-tag 
          :type="getSyncStatusType(trafficData.traffic_sync_status)" 
          size="small"
          :effect="trafficData.traffic_sync_status === 2 ? 'dark' : 'light'"
        >
          {{ getSyncStatusLabel(trafficData.traffic_sync_status) }}
        </el-tag>
      </div>
    </template>

    <!-- Traffic Overview -->
    <div class="traffic-overview">
      <div class="traffic-item">
        <div class="traffic-icon push">
          <el-icon><Upload /></el-icon>
        </div>
        <div class="traffic-info">
          <div class="traffic-label">推流流量</div>
          <div class="traffic-value" :class="getTrafficValueClass(trafficData.traffic_sync_status)">
            {{ formatTrafficBytes(trafficData.push_traffic_bytes) }}
          </div>
        </div>
      </div>
      <div class="traffic-item">
        <div class="traffic-icon play">
          <el-icon><Download /></el-icon>
        </div>
        <div class="traffic-info">
          <div class="traffic-label">播放流量</div>
          <div class="traffic-value" :class="getTrafficValueClass(trafficData.traffic_sync_status)">
            {{ formatTrafficBytes(trafficData.play_traffic_bytes) }}
          </div>
        </div>
      </div>
      <div class="traffic-item">
        <div class="traffic-icon total">
          <el-icon><DataAnalysis /></el-icon>
        </div>
        <div class="traffic-info">
          <div class="traffic-label">总流量</div>
          <div class="traffic-value" :class="getTrafficValueClass(trafficData.traffic_sync_status)">
            {{ formatTrafficBytes(totalTraffic) }}
          </div>
        </div>
      </div>
    </div>

    <!-- Protocol Distribution Pie Chart - Requirements: 9.2 -->
    <div class="protocol-section" v-if="hasProtocolData">
      <div class="section-title">分协议流量分布</div>
      <div class="chart-container">
        <div ref="chartRef" class="protocol-chart"></div>
      </div>
      <div class="protocol-legend">
        <div class="legend-item" v-for="item in protocolData" :key="item.name">
          <span class="legend-dot" :style="{ background: item.color }"></span>
          <span class="legend-name">{{ item.name }}</span>
          <span class="legend-value">{{ formatTrafficBytes(item.value) }}</span>
          <span class="legend-percent">({{ item.percentage.toFixed(1) }}%)</span>
        </div>
      </div>
    </div>

    <!-- No Protocol Data Message -->
    <div class="no-protocol-data" v-else>
      <el-empty description="暂无分协议流量数据" :image-size="60">
        <template #description>
          <span v-if="trafficData.traffic_sync_status === 0">流量数据待同步</span>
          <span v-else-if="trafficData.traffic_sync_status === 1">流量数据同步中...</span>
          <span v-else-if="trafficData.traffic_sync_status === 3">流量数据同步失败</span>
          <span v-else>暂无分协议流量数据</span>
        </template>
      </el-empty>
    </div>

    <!-- Sync Status Info - Requirements: 9.3, 9.4 -->
    <div class="sync-info" v-if="trafficData.traffic_synced_at">
      <el-icon><Clock /></el-icon>
      <span>同步时间: {{ formatDate(trafficData.traffic_synced_at) }}</span>
    </div>
    <div class="sync-info pending" v-else-if="trafficData.traffic_sync_status === 0">
      <el-icon><Warning /></el-icon>
      <span>流量数据待同步，当前显示为估算值</span>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { Upload, Download, Clock, Warning } from '@element-plus/icons-vue'
import { PieChart } from 'echarts/charts'
import { TooltipComponent } from 'echarts/components'
import { type ECharts, type EChartsOption, init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import type { TrafficSyncStatus } from '@/api/live'

use([PieChart, TooltipComponent, CanvasRenderer])

// Custom icons
const DataLine = {
  template: `<svg viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path fill="currentColor" d="M359.168 768H160a32 32 0 0 1-32-32V192H64a32 32 0 0 1 0-64h896a32 32 0 1 1 0 64h-64v544a32 32 0 0 1-32 32H665.216l110.848 192h-73.536L591.36 768H432.64L321.472 960H248l110.848-192zM192 192v512h640V192H192zm128 256a32 32 0 0 1 32-32h256a32 32 0 0 1 0 64H352a32 32 0 0 1-32-32zm0 128a32 32 0 0 1 32-32h256a32 32 0 0 1 0 64H352a32 32 0 0 1-32-32z"/></svg>`
}
const DataAnalysis = {
  template: `<svg viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path fill="currentColor" d="M896 128H128c-35.2 0-64 28.8-64 64v640c0 35.2 28.8 64 64 64h768c35.2 0 64-28.8 64-64V192c0-35.2-28.8-64-64-64zM384 768H192V576h192v192zm0-256H192V320h192v192zm256 256H448V448h192v320zm256 0H704V320h192v448z"/></svg>`
}

// Props
interface TrafficData {
  push_traffic_bytes?: number
  play_traffic_bytes?: number
  rtmp_traffic_bytes?: number
  flv_traffic_bytes?: number
  hls_traffic_bytes?: number
  traffic_sync_status?: TrafficSyncStatus
  traffic_synced_at?: string
}

const props = defineProps<{
  trafficData: TrafficData
}>()

// Chart ref
const chartRef = ref<HTMLElement | null>(null)
let chart: ECharts | null = null

// Computed
const totalTraffic = computed(() => {
  return (props.trafficData.push_traffic_bytes || 0) + (props.trafficData.play_traffic_bytes || 0)
})

const hasProtocolData = computed(() => {
  const { rtmp_traffic_bytes, flv_traffic_bytes, hls_traffic_bytes } = props.trafficData
  return (rtmp_traffic_bytes || 0) + (flv_traffic_bytes || 0) + (hls_traffic_bytes || 0) > 0
})

const protocolData = computed(() => {
  const rtmp = props.trafficData.rtmp_traffic_bytes || 0
  const flv = props.trafficData.flv_traffic_bytes || 0
  const hls = props.trafficData.hls_traffic_bytes || 0
  const total = rtmp + flv + hls

  if (total === 0) return []

  return [
    { name: 'RTMP', value: rtmp, percentage: (rtmp / total) * 100, color: '#409EFF' },
    { name: 'FLV', value: flv, percentage: (flv / total) * 100, color: '#67C23A' },
    { name: 'HLS', value: hls, percentage: (hls / total) * 100, color: '#E6A23C' }
  ].filter(item => item.value > 0)
})

// Methods
function getSyncStatusType(status?: TrafficSyncStatus): 'success' | 'warning' | 'info' | 'danger' {
  const types: Record<number, 'success' | 'warning' | 'info' | 'danger'> = {
    0: 'info',
    1: 'warning',
    2: 'success',
    3: 'danger'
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

function getTrafficValueClass(status?: TrafficSyncStatus): string {
  return status === 2 ? 'synced' : 'estimated'
}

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

function formatDate(dateStr?: string): string {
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

function renderChart() {
  if (!chartRef.value || !hasProtocolData.value) return

  if (!chart) {
    chart = init(chartRef.value)
  }

  const option: EChartsOption = {
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        return `${params.name}<br/>${formatTrafficBytes(params.value)} (${params.percent}%)`
      }
    },
    series: [
      {
        type: 'pie',
        radius: ['45%', '75%'],
        center: ['50%', '50%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 4,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: false
        },
        emphasis: {
          label: {
            show: true,
            fontSize: 14,
            fontWeight: 'bold'
          }
        },
        data: protocolData.value.map(d => ({
          name: d.name,
          value: d.value,
          itemStyle: { color: d.color }
        }))
      }
    ]
  }

  chart.setOption(option)
}

function handleResize() {
  chart?.resize()
}

// Watch for data changes
watch(() => props.trafficData, async () => {
  await nextTick()
  renderChart()
}, { deep: true })

// Lifecycle
onMounted(async () => {
  await nextTick()
  renderChart()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  chart?.dispose()
})
</script>

<style scoped>
.traffic-detail-card {
  border-radius: 8px;
}

.traffic-detail-card :deep(.el-card__header) {
  padding: 12px 16px;
  background: #f5f7fa;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header > span {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 500;
  color: #303133;
}

/* Traffic Overview */
.traffic-overview {
  display: flex;
  gap: 16px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.traffic-item {
  flex: 1;
  min-width: 120px;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: #f9fafc;
  border-radius: 8px;
}

.traffic-icon {
  width: 40px;
  height: 40px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.traffic-icon.push {
  background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%);
  color: white;
}

.traffic-icon.play {
  background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%);
  color: white;
}

.traffic-icon.total {
  background: linear-gradient(135deg, #E6A23C 0%, #ebb563 100%);
  color: white;
}

.traffic-info {
  flex: 1;
  min-width: 0;
}

.traffic-label {
  font-size: 12px;
  color: #909399;
  margin-bottom: 4px;
}

.traffic-value {
  font-size: 16px;
  font-weight: 600;
}

.traffic-value.synced {
  color: #67c23a;
}

.traffic-value.estimated {
  color: #909399;
}

/* Protocol Section */
.protocol-section {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #ebeef5;
}

.section-title {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 12px;
}

.chart-container {
  display: flex;
  justify-content: center;
}

.protocol-chart {
  width: 200px;
  height: 200px;
}

.protocol-legend {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 12px;
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}

.legend-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}

.legend-name {
  color: #606266;
  min-width: 40px;
}

.legend-value {
  color: #303133;
  font-weight: 500;
  flex: 1;
}

.legend-percent {
  color: #909399;
  font-size: 12px;
}

/* No Protocol Data */
.no-protocol-data {
  margin-top: 16px;
  padding: 20px 0;
}

/* Sync Info */
.sync-info {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid #ebeef5;
  font-size: 12px;
  color: #909399;
}

.sync-info.pending {
  color: #e6a23c;
}

/* Responsive */
@media (max-width: 480px) {
  .traffic-overview {
    flex-direction: column;
  }
  
  .traffic-item {
    min-width: 100%;
  }
}
</style>
