<template>
  <div class="video-upload-wrapper">
    <el-upload
      ref="uploadRef"
      class="video-uploader"
      :class="{ 'has-video': modelValue, 'is-uploading': uploading }"
      :show-file-list="false"
      :http-request="handleUpload"
      :accept="accept"
      :disabled="disabled || uploading"
      :before-upload="beforeUpload"
      :drag="drag"
    >
      <!-- Video Preview -->
      <div v-if="modelValue && !uploading" class="video-preview">
        <video
          ref="videoRef"
          :src="modelValue"
          class="preview-video"
          :controls="showControls"
          @loadedmetadata="handleVideoLoaded"
        />
        <div class="video-actions">
          <el-icon class="action-icon" @click.stop="handlePlay"><VideoPlay /></el-icon>
          <el-icon v-if="!disabled" class="action-icon" @click.stop="handleRemove"><Delete /></el-icon>
        </div>
        <div v-if="videoDuration" class="video-duration">{{ formatDuration(videoDuration) }}</div>
      </div>

      <!-- Upload Progress -->
      <div v-else-if="uploading" class="upload-progress">
        <el-progress
          type="circle"
          :percentage="uploadProgress"
          :width="80"
          :stroke-width="6"
        />
        <div class="progress-info">
          <span class="progress-text">{{ uploadStatusText }}</span>
          <span v-if="uploadSpeed" class="progress-speed">{{ uploadSpeed }}</span>
        </div>
        <el-button
          v-if="uploading"
          type="danger"
          size="small"
          text
          @click.stop="handleCancel"
        >
          取消上传
        </el-button>
      </div>

      <!-- Upload Placeholder -->
      <div v-else class="upload-placeholder" :class="{ 'is-drag': drag }">
        <el-icon class="upload-icon"><VideoCamera /></el-icon>
        <span class="upload-text">{{ placeholder }}</span>
        <span v-if="drag" class="drag-text">或将视频拖拽到此处</span>
      </div>
    </el-upload>

    <!-- Upload Tip -->
    <div v-if="tip" class="upload-tip">{{ tip }}</div>

    <!-- Video Info -->
    <div v-if="modelValue && showInfo" class="video-info">
      <span v-if="videoDuration">时长: {{ formatDuration(videoDuration) }}</span>
      <span v-if="videoSize">大小: {{ formatFileSize(videoSize) }}</span>
    </div>

    <!-- Video Preview Dialog -->
    <el-dialog
      v-model="previewVisible"
      title="视频预览"
      width="800px"
      append-to-body
      destroy-on-close
      @close="handlePreviewClose"
    >
      <video
        ref="previewVideoRef"
        :src="modelValue"
        class="preview-dialog-video"
        controls
        autoplay
      />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoCamera, VideoPlay, Delete } from '@element-plus/icons-vue'
import type { UploadRequestOptions, UploadInstance } from 'element-plus'
import { uploadVideo, isAllowedFileType, formatFileSize, type UploadProgress } from '@/api/upload'

// Props
const props = withDefaults(defineProps<{
  modelValue?: string
  accept?: string
  maxSize?: number // in MB
  maxDuration?: number // in seconds
  disabled?: boolean
  placeholder?: string
  tip?: string
  width?: number | string
  height?: number | string
  drag?: boolean
  showControls?: boolean
  showInfo?: boolean
}>(), {
  accept: 'video/*',
  maxSize: 500,
  maxDuration: 0, // 0 means no limit
  disabled: false,
  placeholder: '上传视频',
  tip: '',
  width: 300,
  height: 200,
  drag: true,
  showControls: false,
  showInfo: true
})

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'success', url: string): void
  (e: 'error', error: Error): void
  (e: 'remove'): void
  (e: 'progress', progress: number): void
}>()

// Refs
const uploadRef = ref<UploadInstance>()
const videoRef = ref<HTMLVideoElement>()
const previewVideoRef = ref<HTMLVideoElement>()
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadedBytes = ref(0)
const totalBytes = ref(0)
const uploadStartTime = ref(0)
const previewVisible = ref(false)
const videoDuration = ref(0)
const videoSize = ref(0)
const retryCount = ref(0)
const maxRetries = 3
const abortController = ref<AbortController | null>(null)

// Computed
const uploadStyle = computed(() => ({
  width: typeof props.width === 'number' ? `${props.width}px` : props.width,
  height: typeof props.height === 'number' ? `${props.height}px` : props.height
}))

const uploadStatusText = computed(() => {
  if (uploadProgress.value < 100) {
    return `上传中 ${uploadProgress.value}%`
  }
  return '处理中...'
})

const uploadSpeed = computed(() => {
  if (!uploading.value || uploadedBytes.value === 0) return ''
  const elapsed = (Date.now() - uploadStartTime.value) / 1000
  if (elapsed === 0) return ''
  const speed = uploadedBytes.value / elapsed
  return `${formatFileSize(speed)}/s`
})

// Before upload validation
async function beforeUpload(file: File): Promise<boolean> {
  // Check file type
  if (!isAllowedFileType(file, props.accept)) {
    ElMessage.error('文件格式不支持，请上传视频文件')
    return false
  }
  
  // Check file size
  const maxSizeBytes = props.maxSize * 1024 * 1024
  if (file.size > maxSizeBytes) {
    ElMessage.error(`视频大小不能超过 ${props.maxSize}MB`)
    return false
  }
  
  // Check video duration if limit is set
  if (props.maxDuration > 0) {
    const duration = await getVideoDuration(file)
    if (duration > props.maxDuration) {
      ElMessage.error(`视频时长不能超过 ${formatDuration(props.maxDuration)}`)
      return false
    }
  }
  
  videoSize.value = file.size
  return true
}

// Get video duration from file
function getVideoDuration(file: File): Promise<number> {
  return new Promise((resolve) => {
    const video = document.createElement('video')
    video.preload = 'metadata'
    video.onloadedmetadata = () => {
      URL.revokeObjectURL(video.src)
      resolve(video.duration)
    }
    video.onerror = () => resolve(0)
    video.src = URL.createObjectURL(file)
  })
}

// Handle upload
async function handleUpload(options: UploadRequestOptions) {
  uploading.value = true
  uploadProgress.value = 0
  uploadedBytes.value = 0
  totalBytes.value = 0
  uploadStartTime.value = Date.now()
  retryCount.value = 0
  abortController.value = new AbortController()
  
  try {
    const file = options.file as File
    const result = await uploadWithRetry(file)
    emit('update:modelValue', result.url)
    emit('success', result.url)
    ElMessage.success('视频上传成功')
  } catch (error) {
    if ((error as Error).name === 'AbortError') {
      ElMessage.info('上传已取消')
    } else {
      emit('error', error as Error)
      ElMessage.error('视频上传失败，请重试')
    }
  } finally {
    uploading.value = false
    uploadProgress.value = 0
    abortController.value = null
  }
}

// Upload with retry logic
async function uploadWithRetry(file: File): Promise<{ url: string }> {
  try {
    return await uploadVideo(file, (progress: UploadProgress) => {
      uploadProgress.value = progress.percent
      uploadedBytes.value = progress.loaded
      totalBytes.value = progress.total
      emit('progress', progress.percent)
    })
  } catch (error) {
    if ((error as Error).name === 'AbortError') {
      throw error
    }
    if (retryCount.value < maxRetries) {
      retryCount.value++
      ElMessage.warning(`上传失败，正在重试 (${retryCount.value}/${maxRetries})`)
      return uploadWithRetry(file)
    }
    throw error
  }
}

// Handle cancel upload
function handleCancel() {
  if (abortController.value) {
    abortController.value.abort()
  }
}

// Handle remove
function handleRemove() {
  emit('update:modelValue', '')
  emit('remove')
  videoDuration.value = 0
  videoSize.value = 0
}

// Handle play (open preview dialog)
function handlePlay() {
  previewVisible.value = true
}

// Handle preview close
function handlePreviewClose() {
  if (previewVideoRef.value) {
    previewVideoRef.value.pause()
  }
}

// Handle video loaded
function handleVideoLoaded() {
  if (videoRef.value) {
    videoDuration.value = videoRef.value.duration
  }
}

// Format duration (seconds to mm:ss or hh:mm:ss)
function formatDuration(seconds: number): string {
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  
  if (h > 0) {
    return `${h.toString().padStart(2, '0')}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
  }
  return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
}

// Expose methods
defineExpose({
  clearFiles: () => uploadRef.value?.clearFiles(),
  abort: handleCancel
})
</script>

<style scoped>
.video-upload-wrapper {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.video-uploader {
  width: v-bind('uploadStyle.width');
  height: v-bind('uploadStyle.height');
}

.video-uploader :deep(.el-upload) {
  width: 100%;
  height: 100%;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: border-color 0.3s;
}

.video-uploader :deep(.el-upload:hover) {
  border-color: #409eff;
}

.video-uploader.has-video :deep(.el-upload) {
  border-style: solid;
}

.video-uploader.is-uploading :deep(.el-upload) {
  cursor: default;
}

.video-uploader :deep(.el-upload-dragger) {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
}

.video-preview {
  width: 100%;
  height: 100%;
  position: relative;
  background: #000;
}

.preview-video {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.video-actions {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 20px;
  opacity: 0;
  transition: opacity 0.3s;
}

.video-preview:hover .video-actions {
  opacity: 1;
}

.action-icon {
  font-size: 32px;
  color: #fff;
  cursor: pointer;
  transition: transform 0.2s;
}

.action-icon:hover {
  transform: scale(1.2);
}

.video-duration {
  position: absolute;
  bottom: 8px;
  right: 8px;
  padding: 2px 6px;
  background: rgba(0, 0, 0, 0.7);
  color: #fff;
  font-size: 12px;
  border-radius: 4px;
}

.upload-progress {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  background: #f5f7fa;
}

.progress-info {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.progress-text {
  font-size: 14px;
  color: #606266;
}

.progress-speed {
  font-size: 12px;
  color: #909399;
}

.upload-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.upload-placeholder.is-drag {
  background: #fafafa;
}

.upload-icon {
  font-size: 40px;
  color: #8c939d;
}

.upload-text {
  font-size: 14px;
  color: #606266;
}

.drag-text {
  font-size: 12px;
  color: #909399;
}

.upload-tip {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
}

.video-info {
  display: flex;
  gap: 16px;
  font-size: 12px;
  color: #909399;
}

.preview-dialog-video {
  width: 100%;
  max-height: 70vh;
}
</style>
