<template>
  <el-card class="red-packet-send-panel">
    <template #header>
      <div class="panel-header">
        <span class="title">
          <el-icon><Present /></el-icon>
          红包发放
        </span>
        <el-button size="small" type="primary" link @click="handleRefresh">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </template>

    <!-- Available Red Packets List -->
    <div class="packet-list" v-loading="loading">
      <div v-if="availablePackets.length === 0" class="empty-state">
        <el-empty description="暂无可发放的红包" :image-size="60">
          <el-button type="primary" size="small" @click="goToRedPacketPage">
            去创建红包
          </el-button>
        </el-empty>
      </div>

      <div
        v-for="packet in availablePackets"
        :key="packet.id"
        class="packet-item"
        :class="{ selected: selectedPacketId === packet.id }"
        @click="selectPacket(packet)"
      >
        <div class="packet-icon" :class="packet.type">
          <el-icon><Present /></el-icon>
        </div>
        <div class="packet-info">
          <div class="packet-name">{{ packet.name }}</div>
          <div class="packet-meta">
            <span class="amount">¥{{ packet.total_amount.toFixed(2) }}</span>
            <span class="count">{{ packet.total_num }}个</span>
            <el-tag :type="packet.type === 'random' ? 'danger' : 'warning'" size="small">
              {{ packet.type === 'random' ? '随机' : '固定' }}
            </el-tag>
          </div>
        </div>
        <div class="packet-actions">
          <el-button
            type="primary"
            size="small"
            :loading="sendingPacketId === packet.id"
            @click.stop="handleSendNow(packet)"
          >
            立即发放
          </el-button>
        </div>
      </div>
    </div>

    <!-- Send Actions -->
    <div v-if="selectedPacket" class="send-actions">
      <div class="selected-info">
        <span>已选择：</span>
        <strong>{{ selectedPacket.name }}</strong>
        <span class="amount">¥{{ selectedPacket.total_amount.toFixed(2) }}</span>
      </div>
      <div class="action-buttons">
        <el-button type="primary" :loading="sending" @click="handleSendNow(selectedPacket)">
          <el-icon><Position /></el-icon>
          立即发放
        </el-button>
        <el-button @click="showScheduleDialog = true">
          <el-icon><Clock /></el-icon>
          定时发放
        </el-button>
      </div>
    </div>

    <!-- Sent Red Packets History -->
    <div v-if="sentPackets.length > 0" class="sent-history">
      <div class="history-header">
        <span>已发放红包</span>
        <el-tag size="small">{{ sentPackets.length }}</el-tag>
      </div>
      <div class="sent-list">
        <div v-for="packet in sentPackets" :key="packet.id" class="sent-item">
          <div class="sent-info">
            <span class="name">{{ packet.name }}</span>
            <span class="progress">
              {{ packet.total_num - packet.remain_num }}/{{ packet.total_num }}
            </span>
          </div>
          <el-progress
            :percentage="getClaimPercentage(packet)"
            :stroke-width="4"
            :show-text="false"
            :status="packet.remain_num === 0 ? 'success' : ''"
          />
          <div class="sent-meta">
            <span class="time">{{ formatTime(packet.sent_at) }}</span>
            <el-tag :type="getStatusTagType(packet.status)" size="small">
              {{ getStatusText(packet.status) }}
            </el-tag>
          </div>
        </div>
      </div>
    </div>

    <!-- Schedule Dialog -->
    <el-dialog
      v-model="showScheduleDialog"
      title="定时发放红包"
      width="400px"
      :close-on-click-modal="false"
    >
      <el-form label-width="100px">
        <el-form-item label="红包名称">
          <span>{{ selectedPacket?.name }}</span>
        </el-form-item>
        <el-form-item label="红包金额">
          <span class="highlight">¥{{ selectedPacket?.total_amount.toFixed(2) }}</span>
          <span class="text-secondary"> ({{ selectedPacket?.total_num }}个)</span>
        </el-form-item>
        <el-form-item label="发放时间" required>
          <el-date-picker
            v-model="scheduledTime"
            type="datetime"
            placeholder="选择发放时间"
            :disabled-date="disabledDate"
            :disabled-hours="disabledHours"
            :disabled-minutes="disabledMinutes"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DDTHH:mm:ss"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item>
          <div class="schedule-tip">
            <el-icon><InfoFilled /></el-icon>
            <span>红包将在设定时间自动发放到直播间</span>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showScheduleDialog = false">取消</el-button>
        <el-button type="primary" :loading="scheduling" @click="handleScheduleSend">
          确定
        </el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Present, Refresh, Position, Clock, InfoFilled } from '@element-plus/icons-vue'
import {
  getRedPackets,
  sendRedPacket,
  scheduleRedPacket,
  type RedPacket,
  type RedPacketStatus,
} from '@/api/redPacket'
import { WS_MSG_TYPES } from '@/composables/useLiveWebSocket'

const props = defineProps<{
  roomId: string
  sendMessage?: (type: string, data: unknown) => boolean
}>()

const emit = defineEmits<{
  (e: 'red-packet-sent', packet: RedPacket): void
}>()

const router = useRouter()

// State
const loading = ref(false)
const sending = ref(false)
const scheduling = ref(false)
const sendingPacketId = ref<string | null>(null)
const selectedPacketId = ref<string | null>(null)
const showScheduleDialog = ref(false)
const scheduledTime = ref<string>('')

// Red packets data
const allPackets = ref<RedPacket[]>([])

// Computed
const availablePackets = computed(() => {
  return allPackets.value.filter(p => p.status === 'pending')
})

const sentPackets = computed(() => {
  return allPackets.value
    .filter(p => p.status === 'sent' || p.status === 'finished')
    .filter(p => p.room_id === props.roomId)
    .sort((a, b) => {
      const timeA = a.sent_at ? new Date(a.sent_at).getTime() : 0
      const timeB = b.sent_at ? new Date(b.sent_at).getTime() : 0
      return timeB - timeA
    })
    .slice(0, 5)
})

const selectedPacket = computed(() => {
  if (!selectedPacketId.value) return null
  return availablePackets.value.find(p => p.id === selectedPacketId.value) || null
})

// Helper functions
function getClaimPercentage(packet: RedPacket): number {
  if (packet.total_num <= 0) return 0
  const claimed = packet.total_num - packet.remain_num
  return Math.round((claimed / packet.total_num) * 100)
}

function getStatusText(status: RedPacketStatus): string {
  const map: Record<RedPacketStatus, string> = {
    pending: '待发放',
    sent: '进行中',
    finished: '已抢完',
    expired: '已过期',
  }
  return map[status] || status
}

function getStatusTagType(status: RedPacketStatus): '' | 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<RedPacketStatus, '' | 'success' | 'warning' | 'info' | 'danger'> = {
    pending: 'info',
    sent: 'success',
    finished: '',
    expired: 'danger',
  }
  return map[status] || 'info'
}

function formatTime(dateStr?: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

// Date picker disabled functions
function disabledDate(date: Date): boolean {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return date.getTime() < today.getTime()
}

function disabledHours(): number[] {
  const now = new Date()
  const hours: number[] = []
  for (let i = 0; i < now.getHours(); i++) {
    hours.push(i)
  }
  return hours
}

function disabledMinutes(hour: number): number[] {
  const now = new Date()
  if (hour === now.getHours()) {
    const minutes: number[] = []
    for (let i = 0; i <= now.getMinutes(); i++) {
      minutes.push(i)
    }
    return minutes
  }
  return []
}

// Load red packets
async function loadRedPackets() {
  loading.value = true
  try {
    const res = await getRedPackets({ per_page: 100 })
    allPackets.value = res.data || []
  } catch (err) {
    console.error('Failed to load red packets:', err)
  } finally {
    loading.value = false
  }
}

// Refresh
function handleRefresh() {
  loadRedPackets()
}

// Select packet
function selectPacket(packet: RedPacket) {
  if (selectedPacketId.value === packet.id) {
    selectedPacketId.value = null
  } else {
    selectedPacketId.value = packet.id
  }
}

// Go to red packet management page
function goToRedPacketPage() {
  router.push('/live/red-packet')
}

// Send red packet immediately
async function handleSendNow(packet: RedPacket) {
  try {
    await ElMessageBox.confirm(
      `确定要发放红包"${packet.name}"吗？\n总金额：¥${packet.total_amount.toFixed(2)}，共${packet.total_num}个`,
      '发放红包',
      { type: 'warning' }
    )
  } catch {
    return
  }

  sendingPacketId.value = packet.id
  sending.value = true

  try {
    await sendRedPacket(props.roomId, packet.id)
    
    // Send WebSocket message to notify live room
    if (props.sendMessage) {
      props.sendMessage(WS_MSG_TYPES.RED_PACKET, {
        action: 'send',
        red_packet_id: packet.id,
        red_packet_name: packet.name,
        total_amount: packet.total_amount,
        total_num: packet.total_num,
        type: packet.type,
      })
    }

    ElMessage.success('红包发放成功')
    emit('red-packet-sent', packet)
    
    // Refresh list
    await loadRedPackets()
    selectedPacketId.value = null
  } catch (err) {
    ElMessage.error('红包发放失败')
  } finally {
    sendingPacketId.value = null
    sending.value = false
  }
}

// Schedule red packet sending
async function handleScheduleSend() {
  if (!selectedPacket.value) return
  
  if (!scheduledTime.value) {
    ElMessage.warning('请选择发放时间')
    return
  }

  const scheduledDate = new Date(scheduledTime.value)
  if (scheduledDate <= new Date()) {
    ElMessage.warning('发放时间必须晚于当前时间')
    return
  }

  scheduling.value = true
  try {
    await scheduleRedPacket(props.roomId, selectedPacket.value.id, scheduledTime.value)
    ElMessage.success(`红包已设置为 ${formatScheduledTime(scheduledTime.value)} 自动发放`)
    showScheduleDialog.value = false
    scheduledTime.value = ''
    selectedPacketId.value = null
    await loadRedPackets()
  } catch (err) {
    ElMessage.error('设置定时发放失败')
  } finally {
    scheduling.value = false
  }
}

function formatScheduledTime(dateStr: string): string {
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// Watch for room changes
watch(() => props.roomId, () => {
  loadRedPackets()
})

// Initialize
onMounted(() => {
  loadRedPackets()
})

// Expose refresh method
defineExpose({
  refresh: loadRedPackets,
})
</script>


<style scoped>
.red-packet-send-panel {
  background: transparent;
  border: none;
  box-shadow: none;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.red-packet-send-panel :deep(.el-card__header) {
  padding: 8px 12px;
  border-bottom: 1px solid #30363d;
  background: transparent;
}

.red-packet-send-panel :deep(.el-card__body) {
  padding: 8px;
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.panel-header .title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 500;
  color: #e6edf3;
}

/* Packet List */
.packet-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}

.empty-state {
  padding: 15px 0;
  text-align: center;
}

.packet-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  margin-bottom: 6px;
  background: rgba(255, 255, 255, 0.05);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
  border: 1px solid transparent;
}

.packet-item:hover {
  background: rgba(255, 255, 255, 0.1);
}

.packet-item.selected {
  border-color: #58a6ff;
  background: rgba(88, 166, 255, 0.1);
}

.packet-icon {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  font-size: 16px;
  flex-shrink: 0;
}

.packet-icon.random {
  background: rgba(245, 108, 108, 0.2);
  color: #f56c6c;
}

.packet-icon.fixed {
  background: rgba(230, 162, 60, 0.2);
  color: #e6a23c;
}

.packet-info {
  flex: 1;
  min-width: 0;
}

.packet-name {
  font-size: 12px;
  font-weight: 500;
  color: #e6edf3;
  margin-bottom: 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.packet-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
}

.packet-meta .amount {
  color: #f56c6c;
  font-weight: 500;
}

.packet-meta .count {
  color: #8b949e;
}

.packet-actions {
  flex-shrink: 0;
}

/* Send Actions */
.send-actions {
  padding: 8px;
  margin-top: 8px;
  background: rgba(88, 166, 255, 0.1);
  border-radius: 6px;
  border: 1px solid rgba(88, 166, 255, 0.3);
  flex-shrink: 0;
}

.selected-info {
  font-size: 12px;
  color: #8b949e;
  margin-bottom: 8px;
}

.selected-info strong {
  color: #e6edf3;
  margin: 0 4px;
}

.selected-info .amount {
  color: #f56c6c;
  font-weight: 500;
  margin-left: 6px;
}

.action-buttons {
  display: flex;
  gap: 8px;
}

/* Sent History */
.sent-history {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid #30363d;
  flex-shrink: 0;
}

.history-header {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #8b949e;
  margin-bottom: 8px;
}

.sent-list {
  max-height: 100px;
  overflow-y: auto;
}

.sent-item {
  padding: 6px;
  margin-bottom: 4px;
  background: rgba(255, 255, 255, 0.03);
  border-radius: 4px;
}

.sent-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 4px;
}

.sent-info .name {
  font-size: 11px;
  color: #8b949e;
}

.sent-info .progress {
  font-size: 10px;
  color: #6e7681;
}

.sent-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 4px;
}

.sent-meta .time {
  font-size: 10px;
  color: #484f58;
}

/* Schedule Dialog */
.highlight {
  color: #f56c6c;
  font-weight: 600;
}

.text-secondary {
  color: var(--el-text-color-secondary);
}

.schedule-tip {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.schedule-tip .el-icon {
  color: var(--el-color-info);
}
</style>
