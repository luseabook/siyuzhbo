<template>
  <div class="rtc-pip-overlay" v-if="enabled">
    <!-- RTC Status Indicator -->
    <div class="rtc-status-indicator" :class="{ active: hasParticipants }">
      <el-icon><VideoCamera /></el-icon>
      <span>{{ statusText }}</span>
    </div>

    <!-- PIP Container -->
    <div class="pip-container" v-if="hasParticipants">
      <div
        v-for="(participant, index) in displayParticipants"
        :key="participant.user_id"
        class="pip-item"
        :class="[`pip-${index}`, { 'video-off': !participant.video_enabled }]"
      >
        <!-- Video placeholder (actual video would be rendered by RTC SDK) -->
        <div class="pip-video" :id="`pip-video-${participant.user_id}`">
          <div v-if="!participant.video_enabled" class="video-placeholder">
            <el-avatar :size="48" :src="participant.avatar">
              <el-icon><User /></el-icon>
            </el-avatar>
          </div>
        </div>
        
        <!-- User Info -->
        <div class="pip-info">
          <span class="pip-name">{{ participant.nickname || '用户' }}</span>
          <div class="pip-status">
            <el-icon v-if="!participant.audio_enabled" class="muted">
              <Mute />
            </el-icon>
          </div>
        </div>
      </div>
    </div>

    <!-- PIP Controls -->
    <div class="pip-controls" v-if="hasParticipants">
      <el-tooltip content="切换布局" placement="left">
        <el-button
          type="primary"
          size="small"
          circle
          @click="toggleLayout"
        >
          <el-icon><Grid /></el-icon>
        </el-button>
      </el-tooltip>
      <el-tooltip content="最小化" placement="left">
        <el-button
          type="info"
          size="small"
          circle
          @click="toggleMinimize"
        >
          <el-icon>
            <Minus v-if="!minimized" />
            <Plus v-else />
          </el-icon>
        </el-button>
      </el-tooltip>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { VideoCamera, User, Mute, Grid, Minus, Plus } from '@element-plus/icons-vue'
import type { RTCParticipant } from '@/api/rtc'

const props = defineProps<{
  enabled: boolean
  participants: RTCParticipant[]
}>()

// State
const layout = ref<'grid' | 'stack'>('stack')
const minimized = ref(false)

// Computed
const hasParticipants = computed(() => {
  return props.participants.filter(p => p.role === 'guest' && p.status === 'connected').length > 0
})

const displayParticipants = computed(() => {
  if (minimized.value) return []
  return props.participants
    .filter(p => p.role === 'guest' && p.status === 'connected')
    .slice(0, 4) // Max 4 PIP windows
})

const statusText = computed(() => {
  const count = props.participants.filter(p => p.role === 'guest' && p.status === 'connected').length
  if (count === 0) return '连麦中'
  return `${count}人连麦中`
})

// Methods
function toggleLayout() {
  layout.value = layout.value === 'grid' ? 'stack' : 'grid'
}

function toggleMinimize() {
  minimized.value = !minimized.value
}
</script>

<style scoped>
.rtc-pip-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  pointer-events: none;
  z-index: 10;
}

/* Status Indicator */
.rtc-status-indicator {
  position: absolute;
  top: 10px;
  left: 10px;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  background: rgba(0, 0, 0, 0.6);
  border-radius: 20px;
  font-size: 12px;
  color: #8b949e;
  pointer-events: auto;
}

.rtc-status-indicator.active {
  color: #3fb950;
}

.rtc-status-indicator.active .el-icon {
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

/* PIP Container */
.pip-container {
  position: absolute;
  right: 10px;
  top: 50px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  pointer-events: auto;
}

.pip-item {
  width: 160px;
  height: 120px;
  background: #0d1117;
  border-radius: 8px;
  overflow: hidden;
  position: relative;
  border: 2px solid #30363d;
  transition: all 0.3s ease;
}

.pip-item:hover {
  border-color: #58a6ff;
}

.pip-item.video-off {
  background: #21262d;
}

.pip-video {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.video-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
}

/* PIP Info */
.pip-info {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 8px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.8));
}

.pip-name {
  font-size: 11px;
  color: #e6edf3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100px;
}

.pip-status {
  display: flex;
  align-items: center;
  gap: 4px;
}

.pip-status .el-icon {
  font-size: 12px;
}

.pip-status .muted {
  color: #f85149;
}

/* PIP Controls */
.pip-controls {
  position: absolute;
  right: 10px;
  bottom: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  pointer-events: auto;
}

.pip-controls .el-button {
  opacity: 0.8;
}

.pip-controls .el-button:hover {
  opacity: 1;
}
</style>
