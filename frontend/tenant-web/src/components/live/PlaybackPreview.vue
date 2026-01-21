<template>
  <el-dialog
    v-model="dialogVisible"
    :title="playback?.title || '录播预览'"
    width="800px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div v-if="playback" class="preview-container">
      <!-- Video Player -->
      <div class="video-wrapper">
        <video
          v-if="playback.video_url"
          ref="videoRef"
          :src="playback.video_url"
          :poster="playback.cover"
          controls
          class="video-player"
          @error="handleVideoError"
        >
          您的浏览器不支持视频播放
        </video>
        <div v-else class="no-video">
          <el-icon :size="48"><VideoCamera /></el-icon>
          <p>视频地址不可用</p>
        </div>
      </div>

      <!-- Playback Info -->
      <div class="playback-info">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="录播标题">
            {{ playback.title }}
          </el-descriptions-item>
          <el-descriptions-item label="关联直播间">
            {{ playback.room_name || playback.room_id }}
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="statusTagType(playback.status)" size="small">
              {{ statusText(playback.status) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="可见性">
            <el-tag :type="visibilityTagType(playback.visibility)" size="small">
              {{ visibilityText(playback.visibility) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="视频时长">
            {{ formatDuration(playback.duration) }}
          </el-descriptions-item>
          <el-descriptions-item label="文件大小">
            {{ formatFileSize(playback.file_size) }}
          </el-descriptions-item>
          <el-descriptions-item label="观看次数">
            {{ playback.view_count }}
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">
            {{ formatDate(playback.created_at) }}
          </el-descriptions-item>
          <el-descriptions-item v-if="playback.live_start_at" label="直播开始">
            {{ formatDate(playback.live_start_at) }}
          </el-descriptions-item>
          <el-descriptions-item v-if="playback.live_end_at" label="直播结束">
            {{ formatDate(playback.live_end_at) }}
          </el-descriptions-item>
          <el-descriptions-item v-if="playback.description" label="描述" :span="2">
            {{ playback.description }}
          </el-descriptions-item>
        </el-descriptions>
      </div>
    </div>

    <template #footer>
      <el-button @click="dialogVisible = false">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { VideoCamera } from '@element-plus/icons-vue'
import type { Playback, PlaybackStatus, PlaybackVisibility } from '@/api/live'

const props = defineProps<{
  visible: boolean
  playback: Playback | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const videoRef = ref<HTMLVideoElement | null>(null)

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

// Stop video when dialog closes
watch(dialogVisible, (val) => {
  if (!val && videoRef.value) {
    videoRef.value.pause()
    videoRef.value.currentTime = 0
  }
})

function handleClose() {
  if (videoRef.value) {
    videoRef.value.pause()
  }
}

function handleVideoError() {
  console.error('Video playback error')
}

function statusText(status: PlaybackStatus): string {
  const map: Record<PlaybackStatus, string> = {
    processing: '处理中',
    ready: '就绪',
    failed: '失败',
    deleted: '已删除',
  }
  return map[status] || status
}

function statusTagType(status: PlaybackStatus): '' | 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<PlaybackStatus, '' | 'success' | 'warning' | 'info' | 'danger'> = {
    processing: 'warning',
    ready: 'success',
    failed: 'danger',
    deleted: 'info',
  }
  return map[status] || 'info'
}

function visibilityText(visibility: PlaybackVisibility): string {
  const map: Record<PlaybackVisibility, string> = {
    public: '公开',
    hidden: '隐藏',
    whitelist: '白名单',
  }
  return map[visibility] || visibility
}

function visibilityTagType(visibility: PlaybackVisibility): '' | 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<PlaybackVisibility, '' | 'success' | 'warning' | 'info' | 'danger'> = {
    public: 'success',
    hidden: 'info',
    whitelist: 'warning',
  }
  return map[visibility] || 'info'
}

function formatDuration(seconds: number): string {
  if (!seconds) return '-'
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const secs = seconds % 60
  if (hours > 0) {
    return `${hours}小时${minutes}分${secs}秒`
  }
  if (minutes > 0) {
    return `${minutes}分${secs}秒`
  }
  return `${secs}秒`
}

function formatFileSize(bytes?: number): string {
  if (!bytes) return '-'
  const units = ['B', 'KB', 'MB', 'GB']
  let size = bytes
  let unitIndex = 0
  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024
    unitIndex++
  }
  return `${size.toFixed(2)} ${units[unitIndex]}`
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
  })
}
</script>

<style scoped>
.preview-container {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.video-wrapper {
  width: 100%;
  background: #000;
  border-radius: 8px;
  overflow: hidden;
}

.video-player {
  width: 100%;
  max-height: 400px;
  display: block;
}

.no-video {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 300px;
  color: #999;
}

.no-video p {
  margin-top: 12px;
  font-size: 14px;
}

.playback-info {
  padding: 0 4px;
}
</style>
