<template>
  <div class="rtc-participants">
    <div class="list-header">
      <span class="title">连麦用户</span>
      <span class="count">{{ participants.length }}/{{ maxParticipants }}</span>
    </div>

    <div class="participant-list">
      <el-empty v-if="participants.length === 0" description="暂无连麦用户" :image-size="60" />
      
      <div
        v-for="participant in participants"
        :key="participant.id"
        class="participant-item"
      >
        <div class="user-info">
          <el-avatar :size="40" :src="participant.avatar">
            <el-icon><User /></el-icon>
          </el-avatar>
          <div class="user-detail">
            <span class="nickname">{{ participant.nickname || '用户' }}</span>
            <div class="media-status">
              <el-icon :class="{ active: participant.video_enabled }">
                <VideoCamera v-if="participant.video_enabled" />
                <VideoCameraFilled v-else />
              </el-icon>
              <el-icon :class="{ active: participant.audio_enabled, muted: !participant.audio_enabled }">
                <Microphone v-if="participant.audio_enabled" />
                <Mute v-else />
              </el-icon>
            </div>
          </div>
        </div>
        
        <div class="participant-actions">
          <el-tooltip :content="participant.audio_enabled ? '静音' : '取消静音'" placement="top">
            <el-button
              :type="participant.audio_enabled ? 'warning' : 'success'"
              size="small"
              circle
              :loading="mutingId === participant.user_id"
              @click="handleMute(participant)"
            >
              <el-icon>
                <Mute v-if="participant.audio_enabled" />
                <Microphone v-else />
              </el-icon>
            </el-button>
          </el-tooltip>
          <el-tooltip content="踢出" placement="top">
            <el-button
              type="danger"
              size="small"
              circle
              :loading="kickingId === participant.user_id"
              @click="handleKick(participant)"
            >
              <el-icon><Close /></el-icon>
            </el-button>
          </el-tooltip>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { User, VideoCamera, VideoCameraFilled, Microphone, Mute, Close } from '@element-plus/icons-vue'
import {
  kickRTCUser,
  muteRTCUser,
  type RTCParticipant,
} from '@/api/rtc'

const props = defineProps<{
  roomId: string
  participants: RTCParticipant[]
  maxParticipants: number
}>()

const emit = defineEmits<{
  (e: 'participant-kicked', participant: RTCParticipant): void
  (e: 'participant-muted', participant: RTCParticipant, muted: boolean): void
}>()

// State
const mutingId = ref<string | null>(null)
const kickingId = ref<string | null>(null)

// Methods
async function handleMute(participant: RTCParticipant) {
  mutingId.value = participant.user_id
  const newMuteState = participant.audio_enabled
  
  try {
    await muteRTCUser(props.roomId, {
      user_id: participant.user_id,
      mute: newMuteState,
    })
    ElMessage.success(newMuteState ? '已静音' : '已取消静音')
    emit('participant-muted', participant, newMuteState)
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  } finally {
    mutingId.value = null
  }
}

async function handleKick(participant: RTCParticipant) {
  try {
    await ElMessageBox.confirm(
      `确定要踢出 ${participant.nickname || '用户'} 吗？`,
      '踢出连麦',
      { type: 'warning' }
    )
  } catch {
    return
  }

  kickingId.value = participant.user_id
  
  try {
    await kickRTCUser(props.roomId, { user_id: participant.user_id })
    ElMessage.success(`已踢出 ${participant.nickname || '用户'}`)
    emit('participant-kicked', participant)
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  } finally {
    kickingId.value = null
  }
}
</script>

<style scoped>
.rtc-participants {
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

.list-header .count {
  font-size: 12px;
  color: #8b949e;
}

.participant-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.participant-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px;
  background: #21262d;
  border-radius: 6px;
  margin-bottom: 8px;
}

.participant-item:last-child {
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
  gap: 4px;
}

.nickname {
  font-size: 13px;
  font-weight: 500;
  color: #e6edf3;
}

.media-status {
  display: flex;
  gap: 8px;
}

.media-status .el-icon {
  font-size: 14px;
  color: #8b949e;
}

.media-status .el-icon.active {
  color: #3fb950;
}

.media-status .el-icon.muted {
  color: #f85149;
}

.participant-actions {
  display: flex;
  gap: 8px;
}

/* Empty state */
:deep(.el-empty__description p) {
  color: #8b949e;
}
</style>
