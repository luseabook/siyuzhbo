<template>
  <div class="message-list">
    <!-- Header with controls -->
    <div class="message-header">
      <div class="header-left">
        <span class="title">弹幕管理</span>
        <el-tag type="info" size="small">{{ total }} 条</el-tag>
      </div>
      <div class="header-right">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索弹幕内容..."
          size="small"
          clearable
          style="width: 150px"
          @keyup.enter="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button size="small" @click="handleExport" :loading="exporting">
          <el-icon><Download /></el-icon>
          导出
        </el-button>
        <el-button size="small" @click="handleRefresh" :loading="loading">
          <el-icon><Refresh /></el-icon>
        </el-button>
      </div>
    </div>

    <!-- Slot for extra content (like announcements) -->
    <slot name="extra"></slot>

    <!-- Real-time message list -->
    <div class="message-content" ref="messageListRef">
      <div v-if="loading && messages.length === 0" class="loading-state">
        <el-icon class="is-loading"><Loading /></el-icon>
        <span>加载中...</span>
      </div>
      
      <div v-else-if="messages.length === 0" class="empty-state">
        <el-empty description="暂无弹幕" :image-size="60" />
      </div>
      
      <template v-else>
        <div
          v-for="msg in messages"
          :key="msg.id"
          class="message-item"
          :class="{ 
            'is-official': msg.is_official,
            'is-muted': mutedUsers.has(msg.member_id)
          }"
        >
          <el-avatar :src="msg.avatar || defaultAvatar" :size="28" />
          <div class="message-info">
            <div class="message-meta">
              <span class="nickname" :class="{ 'official': msg.is_official }">
                {{ msg.nickname }}
                <el-tag v-if="msg.is_official" type="warning" size="small">官方</el-tag>
                <el-tag v-if="mutedUsers.has(msg.member_id)" type="danger" size="small">已禁言</el-tag>
              </span>
              <span class="time">{{ formatTime(msg.created_at) }}</span>
            </div>
            <div class="message-content-text">{{ msg.content }}</div>
          </div>
          <div class="message-actions" v-if="!msg.is_official">
            <el-button
              size="small"
              text
              type="danger"
              @click="handleDelete(msg)"
              :loading="deletingId === msg.id"
            >
              删除
            </el-button>
            <el-button
              v-if="!mutedUsers.has(msg.member_id)"
              size="small"
              text
              type="warning"
              @click="handleMute(msg)"
            >
              禁言
            </el-button>
            <el-button
              v-else
              size="small"
              text
              type="success"
              @click="handleUnmute(msg)"
            >
              解禁
            </el-button>
          </div>
        </div>
      </template>
    </div>

    <!-- Mute Dialog -->
    <el-dialog v-model="muteDialogVisible" title="禁言用户" width="400px">
      <el-form :model="muteForm" label-width="80px">
        <el-form-item label="用户">
          <span>{{ muteForm.nickname }}</span>
        </el-form-item>
        <el-form-item label="禁言时长">
          <el-select v-model="muteForm.duration" style="width: 100%">
            <el-option label="5分钟" :value="5" />
            <el-option label="10分钟" :value="10" />
            <el-option label="30分钟" :value="30" />
            <el-option label="1小时" :value="60" />
            <el-option label="24小时" :value="1440" />
            <el-option label="永久" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item label="禁言原因">
          <el-input
            v-model="muteForm.reason"
            type="textarea"
            :rows="2"
            placeholder="请输入禁言原因（可选）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="muteDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmMute" :loading="muting">确认禁言</el-button>
      </template>
    </el-dialog>

    <!-- Export Dialog -->
    <el-dialog v-model="exportDialogVisible" title="导出弹幕" width="400px">
      <el-form :model="exportForm" label-width="80px">
        <el-form-item label="时间范围">
          <el-date-picker
            v-model="exportForm.timeRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="导出格式">
          <el-radio-group v-model="exportForm.format">
            <el-radio label="csv">CSV</el-radio>
            <el-radio label="excel">Excel</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="exportDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmExport" :loading="exporting">导出</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Download, Refresh, Loading } from '@element-plus/icons-vue'
import {
  getDanmakuList,
  deleteDanmaku,
  muteUser,
  unmuteUser,
  exportDanmaku,
  getScreenUsers,
  type DanmakuItem,
} from '@/api/live'

const props = defineProps<{
  roomId: string
  autoRefresh?: boolean
  refreshInterval?: number
}>()

const emit = defineEmits<{
  (e: 'message-deleted', id: string): void
  (e: 'user-muted', user: { id: string; nickname: string; avatar: string }): void
  (e: 'user-unmuted', memberId: string): void
}>()

// State
const loading = ref(false)
const messages = ref<DanmakuItem[]>([])
const total = ref(0)
const searchKeyword = ref('')
const deletingId = ref<string | null>(null)
const messageListRef = ref<HTMLElement | null>(null)
const mutedUsers = ref<Set<string>>(new Set())

// Default avatar
const defaultAvatar = 'data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSI0MCIgaGVpZ2h0PSI0MCIgdmlld0JveD0iMCAwIDQwIDQwIj48cmVjdCB3aWR0aD0iNDAiIGhlaWdodD0iNDAiIGZpbGw9IiM0MDllZmYiLz48dGV4dCB4PSI1MCUiIHk9IjUwJSIgZG9taW5hbnQtYmFzZWxpbmU9Im1pZGRsZSIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZmlsbD0id2hpdGUiIGZvbnQtc2l6ZT0iMTYiPuWuojwvdGV4dD48L3N2Zz4='

// Mute dialog
const muteDialogVisible = ref(false)
const muting = ref(false)
const muteForm = reactive({
  memberId: '',
  nickname: '',
  avatar: '',
  duration: 10,
  reason: '',
})

// Export dialog
const exportDialogVisible = ref(false)
const exporting = ref(false)
const exportForm = reactive({
  timeRange: null as [Date, Date] | null,
  format: 'csv' as 'csv' | 'excel',
})

// Auto refresh
let refreshTimer: ReturnType<typeof setInterval> | null = null

// Load messages
async function loadMessages() {
  loading.value = true
  try {
    const response = await getDanmakuList(props.roomId, {
      keyword: searchKeyword.value || undefined,
      page: 1,
      per_page: 100,
    })
    messages.value = response.data || []
    total.value = response.total
  } catch (err) {
    console.error('Failed to load messages:', err)
  } finally {
    loading.value = false
  }
}

// Format time
function formatTime(timestamp: string): string {
  const date = new Date(timestamp)
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

// Handle search
function handleSearch() {
  loadMessages()
}

// Handle refresh
function handleRefresh() {
  loadMessages()
}

// Handle delete
async function handleDelete(msg: DanmakuItem) {
  try {
    await ElMessageBox.confirm(
      `确定要删除这条弹幕吗？\n"${msg.content}"`,
      '删除确认',
      { type: 'warning' }
    )
    
    deletingId.value = msg.id
    await deleteDanmaku(props.roomId, msg.id)
    
    // Remove from local list
    messages.value = messages.value.filter(m => m.id !== msg.id)
    total.value--
    
    ElMessage.success('弹幕已删除')
    emit('message-deleted', msg.id)
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error('删除失败')
    }
  } finally {
    deletingId.value = null
  }
}

// Handle mute
function handleMute(msg: DanmakuItem) {
  muteForm.memberId = msg.member_id
  muteForm.nickname = msg.nickname
  muteForm.avatar = msg.avatar || ''
  muteForm.duration = 10
  muteForm.reason = ''
  muteDialogVisible.value = true
}

// Confirm mute
async function confirmMute() {
  muting.value = true
  try {
    await muteUser(props.roomId, muteForm.memberId, {
      duration: muteForm.duration,
      reason: muteForm.reason,
    })
    
    mutedUsers.value.add(muteForm.memberId)
    muteDialogVisible.value = false
    
    const durationText = muteForm.duration === 0 ? '永久' : `${muteForm.duration}分钟`
    ElMessage.success(`已禁言 ${muteForm.nickname} ${durationText}`)
    emit('user-muted', {
      id: muteForm.memberId,
      nickname: muteForm.nickname,
      avatar: muteForm.avatar,
    })
  } catch (err) {
    ElMessage.error('禁言失败')
  } finally {
    muting.value = false
  }
}

// Handle unmute
async function handleUnmute(msg: DanmakuItem) {
  try {
    await ElMessageBox.confirm(
      `确定要解除 ${msg.nickname} 的禁言吗？`,
      '解禁确认',
      { type: 'info' }
    )
    
    await unmuteUser(props.roomId, msg.member_id)
    
    mutedUsers.value.delete(msg.member_id)
    ElMessage.success(`已解除 ${msg.nickname} 的禁言`)
    emit('user-unmuted', msg.member_id)
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error('解禁失败')
    }
  }
}

// Handle export
function handleExport() {
  exportForm.timeRange = null
  exportForm.format = 'csv'
  exportDialogVisible.value = true
}

// Confirm export
async function confirmExport() {
  exporting.value = true
  try {
    const response = await exportDanmaku(props.roomId, {
      start_time: exportForm.timeRange?.[0]?.toISOString(),
      end_time: exportForm.timeRange?.[1]?.toISOString(),
      format: exportForm.format,
    })
    
    exportDialogVisible.value = false
    ElMessage.success(`导出成功，共 ${response.total} 条弹幕`)
    
    // If file URL is provided, trigger download
    if (response.file_url) {
      window.open(response.file_url, '_blank')
    }
  } catch (err) {
    ElMessage.error('导出失败')
  } finally {
    exporting.value = false
  }
}

// Add new message (called from parent via WebSocket)
function addMessage(msg: DanmakuItem) {
  messages.value.push(msg)
  total.value++
  scrollToBottom()
}

// Scroll to bottom
function scrollToBottom() {
  nextTick(() => {
    if (messageListRef.value) {
      messageListRef.value.scrollTop = messageListRef.value.scrollHeight
    }
  })
}

// Start auto refresh
function startAutoRefresh() {
  if (props.autoRefresh && props.refreshInterval) {
    refreshTimer = setInterval(loadMessages, props.refreshInterval)
  }
}

// Stop auto refresh
function stopAutoRefresh() {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
}

// Expose methods for parent component
defineExpose({
  addMessage,
  loadMessages,
  scrollToBottom,
})

// Watch for room changes
watch(() => props.roomId, () => {
  loadMessages()
})

onMounted(() => {
  loadMessages()
  loadMutedUsers()
  startAutoRefresh()
})

// Load muted users
async function loadMutedUsers() {
  try {
    const res = await getScreenUsers(props.roomId, { status: 'muted', per_page: 100 })
    const users = res.data || []
    mutedUsers.value = new Set(users.map(u => u.id))
  } catch (err) {
    console.error('加载禁言用户列表失败:', err)
  }
}

onUnmounted(() => {
  stopAutoRefresh()
})
</script>


<style scoped>
.message-list {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: #16213e;
  border-radius: 8px;
  overflow: hidden;
}

.message-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  border-bottom: 1px solid #333;
  background: rgba(0, 0, 0, 0.2);
  flex-shrink: 0;
  flex-wrap: wrap;
  gap: 8px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.header-left .title {
  font-size: 13px;
  font-weight: 500;
  color: #fff;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.header-right :deep(.el-input) {
  width: 120px !important;
}

.header-right :deep(.el-button) {
  padding: 4px 8px;
}

.message-content {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
  min-height: 0;
}

.loading-state,
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #999;
  gap: 10px;
}

.loading-state .is-loading {
  font-size: 24px;
  animation: rotate 1s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.message-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 8px 10px;
  margin-bottom: 8px;
  background: rgba(255, 255, 255, 0.05);
  border-radius: 6px;
  transition: background 0.2s;
}

.message-item:hover {
  background: rgba(255, 255, 255, 0.1);
}

.message-item.is-official {
  background: rgba(230, 162, 60, 0.1);
  border-left: 3px solid #e6a23c;
}

.message-item.is-muted {
  opacity: 0.6;
}

.message-info {
  flex: 1;
  min-width: 0;
}

.message-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}

.nickname {
  font-size: 13px;
  color: #409eff;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 4px;
}

.nickname.official {
  color: #e6a23c;
}

.time {
  font-size: 11px;
  color: #999;
}

.message-content-text {
  font-size: 13px;
  color: #ddd;
  word-break: break-all;
  line-height: 1.4;
}

.message-actions {
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.2s;
}

.message-item:hover .message-actions {
  opacity: 1;
}

/* Scrollbar styling */
.message-content::-webkit-scrollbar {
  width: 6px;
}

.message-content::-webkit-scrollbar-track {
  background: rgba(255, 255, 255, 0.05);
  border-radius: 3px;
}

.message-content::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.2);
  border-radius: 3px;
}

.message-content::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.3);
}

/* Dialog styling */
:deep(.el-dialog) {
  background: #1a1a2e;
}

:deep(.el-dialog__header) {
  border-bottom: 1px solid #333;
}

:deep(.el-dialog__title) {
  color: #fff;
}

:deep(.el-form-item__label) {
  color: #ccc;
}
</style>
