<template>
  <div class="rtc-request-list">
    <div class="list-header">
      <span class="title">连麦申请</span>
      <el-button type="primary" link size="small" @click="handleRefresh" :loading="loading">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <div class="request-list" v-loading="loading">
      <el-empty v-if="requests.length === 0" description="暂无连麦申请" :image-size="60" />
      
      <div
        v-for="request in requests"
        :key="request.id"
        class="request-item"
      >
        <div class="user-info">
          <el-avatar :size="36" :src="request.avatar">
            <el-icon><User /></el-icon>
          </el-avatar>
          <div class="user-detail">
            <span class="nickname">{{ request.nickname || '用户' }}</span>
            <span class="time">{{ formatTime(request.created_at) }}</span>
          </div>
        </div>
        
        <div class="request-actions">
          <el-button
            type="success"
            size="small"
            :loading="processingId === request.id && processingAction === 'approve'"
            @click="handleApprove(request)"
          >
            <el-icon><Check /></el-icon>
            同意
          </el-button>
          <el-button
            type="danger"
            size="small"
            :loading="processingId === request.id && processingAction === 'reject'"
            @click="handleReject(request)"
          >
            <el-icon><Close /></el-icon>
            拒绝
          </el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, User, Check, Close } from '@element-plus/icons-vue'
import {
  getRTCRequests,
  processRTCRequest,
  type RTCRequest,
} from '@/api/rtc'

const props = defineProps<{
  roomId: string
}>()

const emit = defineEmits<{
  (e: 'request-processed', request: RTCRequest, action: 'approve' | 'reject'): void
  (e: 'count-change', count: number): void
}>()

// State
const loading = ref(false)
const requests = ref<RTCRequest[]>([])
const processingId = ref<string | null>(null)
const processingAction = ref<'approve' | 'reject' | null>(null)

let refreshTimer: ReturnType<typeof setInterval> | null = null

// Methods
async function loadRequests() {
  loading.value = true
  try {
    const res = await getRTCRequests(props.roomId)
    requests.value = res.data || []
    emit('count-change', requests.value.length)
  } catch (err) {
    console.error('Failed to load RTC requests:', err)
  } finally {
    loading.value = false
  }
}

function handleRefresh() {
  loadRequests()
}

function formatTime(dateStr: string): string {
  const date = new Date(dateStr)
  const now = new Date()
  const diff = Math.floor((now.getTime() - date.getTime()) / 1000)
  
  if (diff < 60) return '刚刚'
  if (diff < 3600) return `${Math.floor(diff / 60)}分钟前`
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

async function handleApprove(request: RTCRequest) {
  processingId.value = request.id
  processingAction.value = 'approve'
  
  try {
    await processRTCRequest(props.roomId, request.id, { action: 'approve' })
    ElMessage.success(`已同意 ${request.nickname || '用户'} 的连麦申请`)
    emit('request-processed', request, 'approve')
    // Remove from list
    requests.value = requests.value.filter(r => r.id !== request.id)
    emit('count-change', requests.value.length)
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  } finally {
    processingId.value = null
    processingAction.value = null
  }
}

async function handleReject(request: RTCRequest) {
  processingId.value = request.id
  processingAction.value = 'reject'
  
  try {
    await processRTCRequest(props.roomId, request.id, { action: 'reject' })
    ElMessage.success(`已拒绝 ${request.nickname || '用户'} 的连麦申请`)
    emit('request-processed', request, 'reject')
    // Remove from list
    requests.value = requests.value.filter(r => r.id !== request.id)
    emit('count-change', requests.value.length)
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  } finally {
    processingId.value = null
    processingAction.value = null
  }
}

// Lifecycle
onMounted(() => {
  loadRequests()
  // Poll every 3 seconds for new requests
  refreshTimer = setInterval(loadRequests, 3000)
})

onUnmounted(() => {
  if (refreshTimer) clearInterval(refreshTimer)
})

// Expose refresh method
defineExpose({
  refresh: loadRequests,
})
</script>

<style scoped>
.rtc-request-list {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  border-bottom: 1px solid #30363d;
  flex-shrink: 0;
}

.list-header .title {
  font-size: 13px;
  font-weight: 600;
  color: #e6edf3;
}

.request-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.request-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px;
  background: #21262d;
  border-radius: 6px;
  margin-bottom: 8px;
}

.request-item:last-child {
  margin-bottom: 0;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-detail {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.nickname {
  font-size: 13px;
  font-weight: 500;
  color: #e6edf3;
}

.time {
  font-size: 11px;
  color: #8b949e;
}

.request-actions {
  display: flex;
  gap: 8px;
}

/* Empty state */
:deep(.el-empty__description p) {
  color: #8b949e;
}
</style>
