<template>
  <div class="rtc-control-panel">
    <!-- RTC 开关 -->
    <div class="control-section">
      <div class="section-header">
        <span class="section-title">连麦功能</span>
        <el-switch
          v-model="rtcEnabled"
          :loading="enableLoading"
          :disabled="!canEnableRTC"
          @change="handleRTCToggle"
        />
      </div>
      <div v-if="!canEnableRTC" class="warning-tip">
        <el-icon><Warning /></el-icon>
        <span>直播间未开播，无法开启连麦</span>
      </div>
    </div>

    <!-- 连麦模式选择 -->
    <div v-if="rtcEnabled" class="control-section">
      <div class="section-title">连麦模式</div>
      <el-radio-group v-model="sessionType" :disabled="hasActiveSession" @change="handleSessionTypeChange">
        <el-radio value="one_to_one">1v1 连麦</el-radio>
        <el-radio value="multi">多人连麦</el-radio>
      </el-radio-group>
      
      <div v-if="sessionType === 'multi'" class="max-participants">
        <span class="label">最大人数：</span>
        <el-input-number
          v-model="maxParticipants"
          :min="2"
          :max="6"
          :disabled="hasActiveSession"
          size="small"
        />
      </div>
    </div>

    <!-- 邀请码管理 -->
    <div v-if="rtcEnabled" class="control-section">
      <div class="section-header">
        <span class="section-title">邀请码</span>
        <el-button
          type="primary"
          size="small"
          :loading="codeLoading"
          @click="handleGenerateCode"
        >
          <el-icon><Refresh /></el-icon>
          {{ inviteCode ? '重新生成' : '生成邀请码' }}
        </el-button>
      </div>
      
      <div v-if="inviteCode" class="invite-code-display">
        <div class="code-box">
          <span class="code">{{ inviteCode }}</span>
          <el-button type="primary" link size="small" @click="copyCode">
            <el-icon><CopyDocument /></el-icon>
            复制
          </el-button>
        </div>
        <div class="code-expires">
          <el-icon><Clock /></el-icon>
          <span>{{ expiresText }}</span>
        </div>
      </div>
      <div v-else class="no-code-tip">
        点击生成邀请码，观众可通过邀请码直接加入连麦
      </div>
    </div>

    <!-- 连麦状态 -->
    <div v-if="rtcEnabled" class="control-section">
      <div class="section-header">
        <span class="section-title">连麦状态</span>
        <el-tag :type="statusTagType" size="small">{{ statusText }}</el-tag>
      </div>
      <div class="status-info">
        <div class="info-item">
          <span class="label">当前连麦：</span>
          <span class="value">{{ participantCount }}/{{ maxParticipants }}</span>
        </div>
        <div class="info-item">
          <span class="label">待处理申请：</span>
          <el-badge :value="pendingCount" :hidden="pendingCount === 0" class="pending-badge">
            <span class="value">{{ pendingCount }} 个</span>
          </el-badge>
        </div>
      </div>
    </div>

    <!-- 操作按钮 -->
    <div v-if="rtcEnabled && participantCount > 0" class="control-actions">
      <el-button type="danger" size="small" @click="handleEndAll">
        <el-icon><CircleClose /></el-icon>
        结束所有连麦
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Warning, Refresh, CopyDocument, Clock, CircleClose } from '@element-plus/icons-vue'
import {
  enableRTC,
  disableRTC,
  generateInviteCode,
  getRTCStatus,
  endRTC,
  type RTCSessionType,
  type RTCStatusResponse,
} from '@/api/rtc'
import { useRTCWebSocket, type RTCNewRequestData, type RTCUserJoinedData, type RTCUserLeftData } from '@/composables/useRTCWebSocket'

const props = defineProps<{
  roomId: string
  roomStatus: string
}>()

const emit = defineEmits<{
  (e: 'status-change', status: RTCStatusResponse): void
  (e: 'pending-count-change', count: number): void
  (e: 'new-request', data: RTCNewRequestData): void
  (e: 'user-joined', data: RTCUserJoinedData): void
  (e: 'user-left', data: RTCUserLeftData): void
}>()

// State
const enableLoading = ref(false)
const codeLoading = ref(false)
const rtcEnabled = ref(false)
const sessionType = ref<RTCSessionType>('one_to_one')
const maxParticipants = ref(2)
const inviteCode = ref('')
const expiresAt = ref<Date | null>(null)
const sessionStatus = ref<string>('waiting')
const participantCount = ref(0)
const pendingCount = ref(0)
const hasActiveSession = ref(false)

let statusTimer: ReturnType<typeof setInterval> | null = null
let expiresTimer: ReturnType<typeof setInterval> | null = null

// Initialize RTC WebSocket for real-time updates (Requirements 3.1, 4.4)
const rtcWs = useRTCWebSocket({
  roomId: props.roomId,
  autoConnect: true,
  onNewRequest: (data) => {
    // Update pending count
    pendingCount.value++
    emit('pending-count-change', pendingCount.value)
    emit('new-request', data)
    // Show notification
    ElMessage.info(`${data.nickname || '用户'} 申请连麦`)
  },
  onUserJoined: (data) => {
    // Update participant count
    participantCount.value++
    sessionStatus.value = 'active'
    hasActiveSession.value = true
    emit('user-joined', data)
    // Show notification
    ElMessage.success(`${data.nickname || '用户'} 加入连麦`)
  },
  onUserLeft: (data) => {
    // Update participant count
    if (participantCount.value > 0) {
      participantCount.value--
    }
    if (participantCount.value === 0) {
      sessionStatus.value = 'waiting'
      hasActiveSession.value = false
    }
    emit('user-left', data)
  },
  onStatusChange: (data) => {
    // Update RTC enabled state
    if (data.enabled !== undefined) {
      rtcEnabled.value = data.enabled
    }
    if (data.status) {
      sessionStatus.value = data.status
    }
  },
  onRequestExpired: (data) => {
    // Update pending count
    if (pendingCount.value > 0) {
      pendingCount.value--
    }
    emit('pending-count-change', pendingCount.value)
  },
})

// Computed
const canEnableRTC = computed(() => {
  return props.roomStatus === 'live' || props.roomStatus === 'pushing'
})

const statusTagType = computed(() => {
  switch (sessionStatus.value) {
    case 'active': return 'success'
    case 'waiting': return 'warning'
    case 'ended': return 'info'
    default: return 'info'
  }
})

const statusText = computed(() => {
  switch (sessionStatus.value) {
    case 'active': return '连麦中'
    case 'waiting': return '等待中'
    case 'ended': return '已结束'
    default: return '未知'
  }
})

const expiresText = computed(() => {
  if (!expiresAt.value) return ''
  const now = new Date()
  const diff = Math.max(0, Math.floor((expiresAt.value.getTime() - now.getTime()) / 1000))
  if (diff <= 0) return '已过期'
  const minutes = Math.floor(diff / 60)
  const seconds = diff % 60
  return `${minutes}分${seconds}秒后过期`
})

// Methods
async function loadRTCStatus() {
  try {
    const status = await getRTCStatus(props.roomId)
    rtcEnabled.value = status.enabled
    if (status.enabled) {
      sessionStatus.value = status.status || 'waiting'
      participantCount.value = status.participants?.length || 0
      pendingCount.value = status.pending_count || 0
      hasActiveSession.value = status.status === 'active'
      if (status.invite_code) {
        inviteCode.value = status.invite_code
        if (status.expires_at) {
          expiresAt.value = new Date(status.expires_at)
        }
      }
      if (status.session_type) {
        sessionType.value = status.session_type
      }
    }
    emit('status-change', status)
    emit('pending-count-change', pendingCount.value)
  } catch (err) {
    console.error('Failed to load RTC status:', err)
  }
}

async function handleRTCToggle(enabled: boolean) {
  enableLoading.value = true
  try {
    if (enabled) {
      const res = await enableRTC(props.roomId, {
        session_type: sessionType.value,
        max_participants: sessionType.value === 'multi' ? maxParticipants.value : 2,
      })
      ElMessage.success('连麦功能已开启')
      hasActiveSession.value = false
      sessionStatus.value = 'waiting'
    } else {
      await disableRTC(props.roomId)
      ElMessage.success('连麦功能已关闭')
      inviteCode.value = ''
      expiresAt.value = null
      participantCount.value = 0
      pendingCount.value = 0
      hasActiveSession.value = false
    }
    await loadRTCStatus()
  } catch (err: any) {
    rtcEnabled.value = !enabled
    ElMessage.error(err.message || '操作失败')
  } finally {
    enableLoading.value = false
  }
}

function handleSessionTypeChange(type: RTCSessionType) {
  if (type === 'one_to_one') {
    maxParticipants.value = 2
  }
}

async function handleGenerateCode() {
  codeLoading.value = true
  try {
    const res = await generateInviteCode(props.roomId)
    inviteCode.value = res.invite_code
    expiresAt.value = new Date(res.expires_at)
    ElMessage.success('邀请码已生成')
  } catch (err: any) {
    ElMessage.error(err.message || '生成邀请码失败')
  } finally {
    codeLoading.value = false
  }
}

function copyCode() {
  if (!inviteCode.value) return
  navigator.clipboard.writeText(inviteCode.value).then(() => {
    ElMessage.success('邀请码已复制')
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}

async function handleEndAll() {
  try {
    await ElMessageBox.confirm(
      '确定要结束所有连麦吗？所有连麦用户将被断开连接。',
      '结束连麦',
      { type: 'warning' }
    )
  } catch {
    return
  }

  try {
    await endRTC(props.roomId)
    ElMessage.success('已结束所有连麦')
    await loadRTCStatus()
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  }
}

// Watch room status
watch(() => props.roomStatus, (newStatus) => {
  if (newStatus !== 'live' && newStatus !== 'pushing') {
    if (rtcEnabled.value) {
      rtcEnabled.value = false
      inviteCode.value = ''
      expiresAt.value = null
    }
  }
})

// Lifecycle
onMounted(() => {
  loadRTCStatus()
  // Poll status every 5 seconds
  statusTimer = setInterval(loadRTCStatus, 5000)
  // Update expires text every second
  expiresTimer = setInterval(() => {
    if (expiresAt.value && expiresAt.value.getTime() < Date.now()) {
      inviteCode.value = ''
      expiresAt.value = null
    }
  }, 1000)
})

onUnmounted(() => {
  if (statusTimer) clearInterval(statusTimer)
  if (expiresTimer) clearInterval(expiresTimer)
})

// Expose refresh method
defineExpose({
  refresh: loadRTCStatus,
})
</script>

<style scoped>
.rtc-control-panel {
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.control-section {
  background: #21262d;
  border-radius: 6px;
  padding: 12px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.section-title {
  font-size: 13px;
  font-weight: 600;
  color: #e6edf3;
}

.warning-tip {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #f0883e;
  margin-top: 8px;
}

.max-participants {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
}

.max-participants .label {
  font-size: 12px;
  color: #8b949e;
}

/* Invite Code */
.invite-code-display {
  margin-top: 12px;
}

.code-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 6px;
  padding: 10px 12px;
}

.code-box .code {
  font-size: 20px;
  font-weight: 700;
  font-family: 'Monaco', 'Menlo', monospace;
  color: #58a6ff;
  letter-spacing: 4px;
}

.code-expires {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: #8b949e;
  margin-top: 8px;
}

.no-code-tip {
  font-size: 12px;
  color: #8b949e;
  margin-top: 8px;
}

/* Status Info */
.status-info {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 8px;
}

.info-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.info-item .label {
  color: #8b949e;
}

.info-item .value {
  color: #e6edf3;
}

.pending-badge :deep(.el-badge__content) {
  background-color: #f56c6c;
}

/* Actions */
.control-actions {
  display: flex;
  justify-content: flex-end;
}

/* Radio Group */
:deep(.el-radio-group) {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 8px;
}

:deep(.el-radio) {
  color: #e6edf3;
}

:deep(.el-radio__label) {
  font-size: 13px;
}
</style>
