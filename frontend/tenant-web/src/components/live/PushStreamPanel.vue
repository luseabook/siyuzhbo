<template>
  <el-dialog
    v-model="visible"
    title="推流地址"
    width="700px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div v-loading="loading" class="push-stream-panel">
      <!-- 推流状态 -->
      <div class="status-section">
        <div class="status-header">
          <span class="status-title">推流状态</span>
          <el-tag :type="streamStatusType" size="small">
            {{ streamStatusLabel }}
          </el-tag>
        </div>
        <div v-if="streamStatus" class="status-metrics">
          <div v-if="streamStatus.is_streaming && streamStatus.metrics" class="metrics-grid">
            <div class="metric-item">
              <span class="metric-label">码率</span>
              <span class="metric-value">{{ streamStatus.metrics.bitrate }} kbps</span>
            </div>
            <div class="metric-item">
              <span class="metric-label">帧率</span>
              <span class="metric-value">{{ streamStatus.metrics.frame_rate }} fps</span>
            </div>
            <div class="metric-item">
              <span class="metric-label">分辨率</span>
              <span class="metric-value">{{ streamStatus.metrics.resolution || '-' }}</span>
            </div>
            <div class="metric-item">
              <span class="metric-label">延迟</span>
              <span class="metric-value">{{ streamStatus.metrics.latency }} ms</span>
            </div>
          </div>
          <div v-if="streamStatus.duration" class="duration-info">
            <el-icon><Clock /></el-icon>
            <span>已推流 {{ formatDuration(streamStatus.duration) }}</span>
          </div>
        </div>
      </div>

      <!-- 推流地址信息 -->
      <div v-if="pushURLInfo" class="url-section">
        <!-- 服务器地址 -->
        <div class="url-item">
          <div class="url-label">
            <span>服务器地址</span>
            <el-tooltip content="OBS中填写的服务器地址" placement="top">
              <el-icon class="help-icon"><QuestionFilled /></el-icon>
            </el-tooltip>
          </div>
          <div class="url-content">
            <el-input
              :model-value="serverAddress"
              readonly
              class="url-input"
            >
              <template #append>
                <el-button @click="copyToClipboard(serverAddress, '服务器地址')">
                  <el-icon><CopyDocument /></el-icon>
                </el-button>
              </template>
            </el-input>
          </div>
        </div>

        <!-- 串流密钥 -->
        <div class="url-item">
          <div class="url-label">
            <span>串流密钥</span>
            <el-tooltip content="OBS中填写的串流密钥，请勿泄露" placement="top">
              <el-icon class="help-icon"><QuestionFilled /></el-icon>
            </el-tooltip>
          </div>
          <div class="url-content">
            <el-input
              :model-value="showStreamKey ? streamKey : '••••••••••••••••'"
              readonly
              class="url-input"
            >
              <template #append>
                <el-button @click="toggleStreamKeyVisibility">
                  <el-icon>
                    <View v-if="!showStreamKey" />
                    <Hide v-else />
                  </el-icon>
                </el-button>
                <el-button @click="copyToClipboard(streamKey, '串流密钥')">
                  <el-icon><CopyDocument /></el-icon>
                </el-button>
              </template>
            </el-input>
          </div>
        </div>

        <!-- 播放地址 -->
        <div class="url-item">
          <div class="url-label">
            <span>播放地址</span>
          </div>
          <div class="url-content">
            <el-input
              :model-value="pushURLInfo.play_url"
              readonly
              class="url-input"
            >
              <template #append>
                <el-button @click="copyToClipboard(pushURLInfo.play_url, '播放地址')">
                  <el-icon><CopyDocument /></el-icon>
                </el-button>
              </template>
            </el-input>
          </div>
        </div>

        <!-- 过期时间 -->
        <div class="expiry-section">
          <div class="expiry-info" :class="{ warning: isExpiringSoon, expired: isExpired }">
            <el-icon v-if="isExpired"><CircleCloseFilled /></el-icon>
            <el-icon v-else-if="isExpiringSoon"><WarningFilled /></el-icon>
            <el-icon v-else><Clock /></el-icon>
            <span v-if="isExpired">推流地址已过期，请刷新获取新地址</span>
            <span v-else-if="isExpiringSoon">推流地址即将过期（剩余 {{ formatTimeRemaining(pushURLInfo.expire_in) }}），建议刷新</span>
            <span v-else>有效期至 {{ formatExpireTime(pushURLInfo.expire_time) }}（剩余 {{ formatTimeRemaining(pushURLInfo.expire_in) }}）</span>
          </div>
        </div>
      </div>

      <!-- 无推流地址时的提示 -->
      <div v-else-if="!loading" class="no-url-section">
        <el-empty description="暂无推流地址">
          <el-button type="primary" @click="handleRequestURL">
            获取推流地址
          </el-button>
        </el-empty>
      </div>

      <!-- 二维码区域 -->
      <div v-if="pushURLInfo" class="qrcode-section">
        <div class="qrcode-header">
          <span>推流地址二维码</span>
          <el-tooltip content="使用支持扫码的推流软件扫描此二维码" placement="top">
            <el-icon class="help-icon"><QuestionFilled /></el-icon>
          </el-tooltip>
        </div>
        <div class="qrcode-container">
          <canvas ref="qrcodeCanvas" class="qrcode-canvas"></canvas>
          <el-button size="small" @click="downloadQRCode">
            <el-icon><Download /></el-icon>
            下载二维码
          </el-button>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">关闭</el-button>
        <el-button 
          v-if="pushURLInfo" 
          type="warning" 
          @click="handleRefreshURL" 
          :loading="refreshing"
        >
          <el-icon><Refresh /></el-icon>
          刷新地址
        </el-button>
        <el-button 
          v-if="!pushURLInfo" 
          type="primary" 
          @click="handleRequestURL" 
          :loading="requesting"
        >
          获取推流地址
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>


<script setup lang="ts">
import { ref, computed, watch, onUnmounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import {
  Clock,
  QuestionFilled,
  CopyDocument,
  View,
  Hide,
  Refresh,
  Download,
  WarningFilled,
  CircleCloseFilled
} from '@element-plus/icons-vue'
import {
  type PushURLInfo,
  type StreamStatus,
  getPushURL,
  requestPushURL,
  refreshPushURL
} from '@/api/live'

// Props
const props = defineProps<{
  modelValue: boolean
  roomId: string
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

async function getQRCode() {
  return import('qrcode')
}

// Computed
const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// Refs
const qrcodeCanvas = ref<HTMLCanvasElement | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const requesting = ref(false)
const showStreamKey = ref(false)
const pushURLInfo = ref<PushURLInfo | null>(null)
const streamStatus = ref<StreamStatus | null>(null)
let statusPollingTimer: ReturnType<typeof setInterval> | null = null
let expiryCheckTimer: ReturnType<typeof setInterval> | null = null

// Computed properties
const serverAddress = computed(() => {
  if (!pushURLInfo.value?.push_url) return ''
  // Extract server address from push URL (everything before the stream key)
  const url = pushURLInfo.value.push_url
  const lastSlashIndex = url.lastIndexOf('/')
  return lastSlashIndex > 0 ? url.substring(0, lastSlashIndex + 1) : url
})

const streamKey = computed(() => {
  if (!pushURLInfo.value?.push_url) return ''
  // Extract stream key from push URL (everything after the last slash)
  const url = pushURLInfo.value.push_url
  const lastSlashIndex = url.lastIndexOf('/')
  return lastSlashIndex > 0 ? url.substring(lastSlashIndex + 1) : ''
})

const isExpired = computed(() => {
  if (!pushURLInfo.value) return false
  return pushURLInfo.value.expire_in <= 0
})

const isExpiringSoon = computed(() => {
  if (!pushURLInfo.value) return false
  // Warning when less than 5 minutes remaining
  return pushURLInfo.value.expire_in > 0 && pushURLInfo.value.expire_in <= 300
})

const streamStatusType = computed(() => {
  if (!streamStatus.value) return 'info'
  if (streamStatus.value.error) return 'danger'
  return streamStatus.value.is_streaming ? 'success' : 'info'
})

const streamStatusLabel = computed(() => {
  if (!streamStatus.value) return '未知'
  if (streamStatus.value.error) return '异常'
  return streamStatus.value.is_streaming ? '推流中' : '未推流'
})

// Methods
async function loadPushURL() {
  if (!props.roomId) return
  
  loading.value = true
  try {
    pushURLInfo.value = await getPushURL(props.roomId)
    // Wait for DOM to update before generating QR code
    await nextTick()
    await generateQRCode()
  } catch (error: any) {
    // 3003 or 404 means no push URL exists yet, which is normal
    const isNotFound = error?.code === 3003 || error?.response?.status === 404
    if (!isNotFound) {
      console.error('Failed to load push URL:', error)
    }
    pushURLInfo.value = null
  } finally {
    loading.value = false
  }
}

async function loadStreamStatus() {
  if (!props.roomId) return
  
  try {
    // 直接从直播间详情获取状态，而不是调用单独的推流状态接口
    const { getLiveRoom } = await import('@/api/live')
    const room = await getLiveRoom(props.roomId)
    // 根据直播间状态判断是否在推流
    const isStreaming = room.status === 'live' || room.status === 'pushing'
    streamStatus.value = {
      room_id: props.roomId,
      is_streaming: isStreaming,
      last_check: new Date().toISOString()
    }
  } catch (error: any) {
    console.error('Failed to load room status:', error)
    streamStatus.value = {
      room_id: props.roomId,
      is_streaming: false,
      last_check: new Date().toISOString()
    }
  }
}

async function handleRequestURL() {
  if (!props.roomId) return
  
  requesting.value = true
  try {
    pushURLInfo.value = await requestPushURL(props.roomId)
    ElMessage.success('推流地址获取成功')
    // Wait for DOM to update before generating QR code
    await nextTick()
    await generateQRCode()
    startPolling()
  } catch (error) {
    ElMessage.error('获取推流地址失败')
    console.error('Failed to request push URL:', error)
  } finally {
    requesting.value = false
  }
}

async function handleRefreshURL() {
  if (!props.roomId) return
  
  refreshing.value = true
  try {
    pushURLInfo.value = await refreshPushURL(props.roomId)
    ElMessage.success('推流地址已刷新')
    await nextTick()
    await generateQRCode()
  } catch (error) {
    ElMessage.error('刷新推流地址失败')
    console.error('Failed to refresh push URL:', error)
  } finally {
    refreshing.value = false
  }
}

function toggleStreamKeyVisibility() {
  showStreamKey.value = !showStreamKey.value
}

async function copyToClipboard(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success(`${label}已复制到剪贴板`)
  } catch {
    // Fallback for older browsers
    const textarea = document.createElement('textarea')
    textarea.value = text
    textarea.style.position = 'fixed'
    textarea.style.opacity = '0'
    document.body.appendChild(textarea)
    textarea.select()
    document.execCommand('copy')
    document.body.removeChild(textarea)
    ElMessage.success(`${label}已复制到剪贴板`)
  }
}

async function generateQRCode() {
  if (!pushURLInfo.value?.push_url || !qrcodeCanvas.value) return
  
  try {
    const QRCode = await getQRCode()
    await QRCode.toCanvas(qrcodeCanvas.value, pushURLInfo.value.push_url, {
      width: 150,
      margin: 2,
      color: {
        dark: '#000000',
        light: '#ffffff'
      }
    })
  } catch (error) {
    console.error('Failed to generate QR code:', error)
  }
}

function downloadQRCode() {
  if (!qrcodeCanvas.value) return
  
  const link = document.createElement('a')
  link.download = `push-stream-qrcode-${props.roomId}.png`
  link.href = qrcodeCanvas.value.toDataURL('image/png')
  link.click()
  ElMessage.success('二维码已下载')
}

function formatExpireTime(time: string): string {
  if (!time) return '-'
  const date = new Date(time)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

function formatTimeRemaining(seconds: number): string {
  if (seconds <= 0) return '已过期'
  
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const secs = seconds % 60
  
  if (hours > 0) {
    return `${hours}小时${minutes}分钟`
  } else if (minutes > 0) {
    return `${minutes}分钟${secs}秒`
  } else {
    return `${secs}秒`
  }
}

function formatDuration(seconds: number): string {
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const secs = seconds % 60
  
  const parts = []
  if (hours > 0) parts.push(`${hours}小时`)
  if (minutes > 0) parts.push(`${minutes}分钟`)
  if (secs > 0 || parts.length === 0) parts.push(`${secs}秒`)
  
  return parts.join('')
}

function startPolling() {
  // Poll stream status every 30 seconds
  if (statusPollingTimer) clearInterval(statusPollingTimer)
  statusPollingTimer = setInterval(loadStreamStatus, 30000)
  
  // Check expiry every minute
  if (expiryCheckTimer) clearInterval(expiryCheckTimer)
  expiryCheckTimer = setInterval(() => {
    if (pushURLInfo.value && pushURLInfo.value.expire_in > 0) {
      pushURLInfo.value.expire_in -= 60
    }
  }, 60000)
}

function stopPolling() {
  if (statusPollingTimer) {
    clearInterval(statusPollingTimer)
    statusPollingTimer = null
  }
  if (expiryCheckTimer) {
    clearInterval(expiryCheckTimer)
    expiryCheckTimer = null
  }
}

function handleClose() {
  visible.value = false
  stopPolling()
  showStreamKey.value = false
}

// Watch for dialog open
watch(() => props.modelValue, async (val) => {
  if (val && props.roomId) {
    await loadPushURL()
    await loadStreamStatus()
    if (pushURLInfo.value) {
      startPolling()
    }
  } else {
    stopPolling()
  }
})

// Cleanup on unmount
onUnmounted(() => {
  stopPolling()
})
</script>


<style scoped>
.push-stream-panel {
  min-height: 300px;
}

.status-section {
  background: #f5f7fa;
  border-radius: 8px;
  padding: 16px;
  margin-bottom: 20px;
}

.status-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.status-title {
  font-weight: 500;
  font-size: 14px;
}

.status-metrics {
  margin-top: 12px;
}

.metrics-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
}

.metric-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.metric-label {
  font-size: 12px;
  color: #909399;
}

.metric-value {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.duration-info {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 12px;
  font-size: 13px;
  color: #606266;
}

.url-section {
  margin-bottom: 20px;
}

.url-item {
  margin-bottom: 16px;
}

.url-label {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.help-icon {
  color: #909399;
  cursor: help;
}

.url-content {
  display: flex;
  gap: 8px;
}

.url-input {
  flex: 1;
}

.url-input :deep(.el-input__inner) {
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 13px;
}

.url-input :deep(.el-input-group__append) {
  padding: 0;
}

.url-input :deep(.el-input-group__append .el-button) {
  border: none;
  margin: 0;
  padding: 0 12px;
}

.expiry-section {
  margin-top: 16px;
}

.expiry-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: #f0f9eb;
  border-radius: 6px;
  font-size: 13px;
  color: #67c23a;
}

.expiry-info.warning {
  background: #fdf6ec;
  color: #e6a23c;
}

.expiry-info.expired {
  background: #fef0f0;
  color: #f56c6c;
}

.no-url-section {
  padding: 40px 0;
}

.qrcode-section {
  border-top: 1px solid #ebeef5;
  padding-top: 20px;
}

.qrcode-header {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 16px;
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.qrcode-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.qrcode-canvas {
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 8px;
  background: #fff;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
