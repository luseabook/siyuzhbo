<template>
  <div class="logistics-track">
    <!-- Header with status -->
    <div class="track-header" v-if="trackData">
      <div class="track-info">
        <span class="express-name">{{ trackData.express_name || expressName }}</span>
        <span class="tracking-no">运单号：{{ trackData.tracking_no }}</span>
      </div>
      <el-tag :type="getStatusType(trackData.status)" size="small">
        {{ trackData.status_text || getStatusLabel(trackData.status) }}
      </el-tag>
    </div>

    <!-- Loading state -->
    <div v-if="loading" class="track-loading">
      <el-icon class="is-loading"><Loading /></el-icon>
      <span>正在查询物流信息...</span>
    </div>

    <!-- Error state -->
    <div v-else-if="error" class="track-error">
      <el-icon><WarningFilled /></el-icon>
      <span>{{ error }}</span>
      <el-button type="primary" link size="small" @click="fetchTrack">重新查询</el-button>
    </div>

    <!-- Track timeline -->
    <div v-else-if="trackData && trackData.traces?.length > 0" class="track-timeline">
      <el-timeline>
        <el-timeline-item
          v-for="(trace, index) in trackData.traces"
          :key="index"
          :type="index === 0 ? 'primary' : ''"
          :hollow="index !== 0"
          :timestamp="trace.time"
          placement="top"
        >
          <div class="trace-content">
            <div class="trace-description">{{ trace.description }}</div>
            <div class="trace-location" v-if="trace.location">
              <el-icon><Location /></el-icon>
              {{ trace.location }}
            </div>
          </div>
        </el-timeline-item>
      </el-timeline>
    </div>

    <!-- Empty state -->
    <el-empty v-else description="暂无物流轨迹信息" :image-size="60">
      <el-button type="primary" size="small" @click="fetchTrack" v-if="expressCode && trackingNo">
        查询物流
      </el-button>
    </el-empty>

    <!-- Refresh button -->
    <div class="track-footer" v-if="trackData && !loading">
      <span class="update-time" v-if="trackData.updated_at">
        更新时间：{{ formatTime(trackData.updated_at) }}
      </span>
      <el-button type="primary" link size="small" @click="fetchTrack">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { Loading, WarningFilled, Location, Refresh } from '@element-plus/icons-vue'
import {
  queryLogisticsTrack,
  getLogisticsStatusLabel,
  getLogisticsStatusType,
  type LogisticsTrackResponse,
  type LogisticsStatus
} from '@/api/logistics'

// Props
const props = defineProps<{
  expressCode: string
  expressName?: string
  trackingNo: string
  phone?: string
  autoFetch?: boolean
}>()

// Emits
const emit = defineEmits(['loaded', 'error'])

// State
const loading = ref(false)
const error = ref<string | null>(null)
const trackData = ref<LogisticsTrackResponse | null>(null)

// Methods
function getStatusLabel(status: LogisticsStatus): string {
  return getLogisticsStatusLabel(status)
}

function getStatusType(status: LogisticsStatus): string {
  return getLogisticsStatusType(status)
}

function formatTime(time: string): string {
  if (!time) return ''
  const date = new Date(time)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

async function fetchTrack() {
  if (!props.expressCode || !props.trackingNo) {
    error.value = '缺少快递公司编码或运单号'
    return
  }

  loading.value = true
  error.value = null

  try {
    const data = await queryLogisticsTrack({
      express_code: props.expressCode,
      express_name: props.expressName,
      tracking_no: props.trackingNo,
      phone: props.phone
    })
    trackData.value = data
    emit('loaded', data)
  } catch (err: any) {
    console.error('Failed to fetch logistics track:', err)
    error.value = err.message || '查询物流信息失败'
    emit('error', error.value)
  } finally {
    loading.value = false
  }
}

// Watch for prop changes
watch(
  () => [props.expressCode, props.trackingNo],
  () => {
    if (props.autoFetch !== false && props.expressCode && props.trackingNo) {
      fetchTrack()
    }
  }
)

// Lifecycle
onMounted(() => {
  if (props.autoFetch !== false && props.expressCode && props.trackingNo) {
    fetchTrack()
  }
})

// Expose methods
defineExpose({
  fetchTrack,
  trackData
})
</script>

<style scoped>
.logistics-track {
  padding: 12px 0;
}

.track-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid #ebeef5;
}

.track-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.express-name {
  font-weight: 600;
  color: #303133;
}

.tracking-no {
  font-size: 12px;
  color: #909399;
}

.track-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 20px;
  color: #909399;
}

.track-error {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 20px;
  color: #f56c6c;
}

.track-timeline {
  max-height: 400px;
  overflow-y: auto;
  padding-right: 8px;
}

.trace-content {
  line-height: 1.6;
}

.trace-description {
  color: #303133;
}

.trace-location {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.track-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid #ebeef5;
}

.update-time {
  font-size: 12px;
  color: #909399;
}

/* Timeline customization */
:deep(.el-timeline-item__timestamp) {
  font-size: 12px;
}

:deep(.el-timeline-item__content) {
  padding-bottom: 12px;
}
</style>
