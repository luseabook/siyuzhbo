<template>
  <div class="file-upload-wrapper">
    <el-upload
      ref="uploadRef"
      class="file-uploader"
      :class="{ 'is-uploading': uploading }"
      :file-list="fileList"
      :http-request="handleUpload"
      :on-remove="handleRemove"
      :on-preview="handlePreview"
      :accept="accept"
      :disabled="disabled || uploading"
      :before-upload="beforeUpload"
      :limit="limit"
      :on-exceed="handleExceed"
      :multiple="multiple"
      :drag="drag"
      :list-type="listType"
    >
      <!-- Drag Upload Area -->
      <template v-if="drag">
        <el-icon class="upload-icon"><UploadFilled /></el-icon>
        <div class="upload-text">
          将文件拖到此处，或<em>点击上传</em>
        </div>
      </template>
      
      <!-- Button Upload -->
      <template v-else>
        <el-button type="primary" :loading="uploading">
          <el-icon v-if="!uploading"><Upload /></el-icon>
          {{ uploading ? '上传中...' : buttonText }}
        </el-button>
      </template>

      <!-- Upload Tip -->
      <template #tip>
        <div v-if="tip" class="upload-tip">{{ tip }}</div>
        <div v-else class="upload-tip">
          支持 {{ acceptText }} 格式，单个文件不超过 {{ maxSize }}MB
          <template v-if="limit > 1">，最多上传 {{ limit }} 个文件</template>
        </div>
      </template>
    </el-upload>

    <!-- Upload Progress -->
    <div v-if="uploading && showProgress" class="upload-progress-bar">
      <el-progress
        :percentage="uploadProgress"
        :stroke-width="8"
        :show-text="true"
      />
      <div class="progress-info">
        <span>{{ uploadStatusText }}</span>
        <span v-if="uploadSpeed">{{ uploadSpeed }}</span>
      </div>
    </div>

    <!-- File Preview Dialog -->
    <el-dialog
      v-model="previewVisible"
      title="文件预览"
      width="800px"
      append-to-body
      destroy-on-close
    >
      <div class="preview-content">
        <!-- Image Preview -->
        <img v-if="isImageFile(previewFile)" :src="previewFile?.url" class="preview-image" />
        
        <!-- Video Preview -->
        <video v-else-if="isVideoFile(previewFile)" :src="previewFile?.url" controls class="preview-video" />
        
        <!-- Audio Preview -->
        <audio v-else-if="isAudioFile(previewFile)" :src="previewFile?.url" controls class="preview-audio" />
        
        <!-- PDF Preview -->
        <iframe v-else-if="isPdfFile(previewFile)" :src="previewFile?.url" class="preview-pdf" />
        
        <!-- Other Files -->
        <div v-else class="preview-other">
          <el-icon class="file-icon"><Document /></el-icon>
          <div class="file-name">{{ previewFile?.name }}</div>
          <el-button type="primary" @click="downloadFile(previewFile)">
            <el-icon><Download /></el-icon>
            下载文件
          </el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { Upload, UploadFilled, Document, Download } from '@element-plus/icons-vue'
import type { UploadFile, UploadRequestOptions, UploadInstance } from 'element-plus'
import { uploadFile, isAllowedFileType, formatFileSize, type UploadProgress } from '@/api/upload'

// File info interface
interface FileInfo {
  name: string
  url: string
  size?: number
  type?: string
  uid?: number
}

// Props
const props = withDefaults(defineProps<{
  modelValue?: FileInfo | FileInfo[]
  multiple?: boolean
  limit?: number
  accept?: string
  maxSize?: number // in MB
  disabled?: boolean
  buttonText?: string
  tip?: string
  drag?: boolean
  listType?: 'text' | 'picture' | 'picture-card'
  showProgress?: boolean
}>(), {
  multiple: false,
  limit: 10,
  accept: '*',
  maxSize: 50,
  disabled: false,
  buttonText: '选择文件',
  tip: '',
  drag: false,
  listType: 'text',
  showProgress: true
})

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: FileInfo | FileInfo[] | null): void
  (e: 'success', file: FileInfo): void
  (e: 'error', error: Error): void
  (e: 'remove', file: FileInfo): void
  (e: 'progress', progress: number): void
}>()

// Refs
const uploadRef = ref<UploadInstance>()
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadedBytes = ref(0)
const totalBytes = ref(0)
const uploadStartTime = ref(0)
const previewVisible = ref(false)
const previewFile = ref<FileInfo | null>(null)
const retryCount = ref(0)
const maxRetries = 3

// Computed
const fileList = computed(() => {
  if (!props.modelValue) return []
  const files = Array.isArray(props.modelValue) ? props.modelValue : [props.modelValue]
  return files.map((file, index) => ({
    name: file.name,
    url: file.url,
    uid: file.uid || index,
    status: 'success'
  })) as UploadFile[]
})

const acceptText = computed(() => {
  if (props.accept === '*') return '所有'
  return props.accept
    .split(',')
    .map(t => t.trim().replace('.', '').toUpperCase())
    .join('、')
})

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
function beforeUpload(file: File): boolean {
  // Check file type
  if (props.accept !== '*' && !isAllowedFileType(file, props.accept)) {
    ElMessage.error('文件格式不支持')
    return false
  }
  
  // Check file size
  const maxSizeBytes = props.maxSize * 1024 * 1024
  if (file.size > maxSizeBytes) {
    ElMessage.error(`文件大小不能超过 ${props.maxSize}MB`)
    return false
  }
  
  return true
}

// Handle upload
async function handleUpload(options: UploadRequestOptions) {
  uploading.value = true
  uploadProgress.value = 0
  uploadedBytes.value = 0
  totalBytes.value = 0
  uploadStartTime.value = Date.now()
  retryCount.value = 0
  
  try {
    const file = options.file as File
    const result = await uploadWithRetry(file)
    
    const fileInfo: FileInfo = {
      name: file.name,
      url: result.url,
      size: file.size,
      type: file.type,
      uid: Date.now()
    }
    
    // Update model value
    if (props.multiple) {
      const currentFiles = Array.isArray(props.modelValue) ? [...props.modelValue] : []
      currentFiles.push(fileInfo)
      emit('update:modelValue', currentFiles)
    } else {
      emit('update:modelValue', fileInfo)
    }
    
    emit('success', fileInfo)
    ElMessage.success('文件上传成功')
  } catch (error) {
    emit('error', error as Error)
    ElMessage.error('文件上传失败，请重试')
  } finally {
    uploading.value = false
    uploadProgress.value = 0
  }
}

// Upload with retry logic
async function uploadWithRetry(file: File): Promise<{ url: string }> {
  try {
    return await uploadFile(file, (progress: UploadProgress) => {
      uploadProgress.value = progress.percent
      uploadedBytes.value = progress.loaded
      totalBytes.value = progress.total
      emit('progress', progress.percent)
    })
  } catch (error) {
    if (retryCount.value < maxRetries) {
      retryCount.value++
      ElMessage.warning(`上传失败，正在重试 (${retryCount.value}/${maxRetries})`)
      return uploadWithRetry(file)
    }
    throw error
  }
}

// Handle remove
function handleRemove(file: UploadFile) {
  const fileInfo: FileInfo = {
    name: file.name,
    url: file.url || ''
  }
  
  if (props.multiple && Array.isArray(props.modelValue)) {
    const newFiles = props.modelValue.filter(f => f.url !== file.url)
    emit('update:modelValue', newFiles.length > 0 ? newFiles : null)
  } else {
    emit('update:modelValue', null)
  }
  
  emit('remove', fileInfo)
}

// Handle preview
function handlePreview(file: UploadFile) {
  previewFile.value = {
    name: file.name,
    url: file.url || ''
  }
  previewVisible.value = true
}

// Handle exceed limit
function handleExceed() {
  ElMessage.warning(`最多只能上传 ${props.limit} 个文件`)
}

// File type checks
function isImageFile(file: FileInfo | null): boolean {
  if (!file?.url) return false
  const ext = file.url.split('.').pop()?.toLowerCase()
  return ['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp', 'svg'].includes(ext || '')
}

function isVideoFile(file: FileInfo | null): boolean {
  if (!file?.url) return false
  const ext = file.url.split('.').pop()?.toLowerCase()
  return ['mp4', 'webm', 'ogg', 'mov', 'avi'].includes(ext || '')
}

function isAudioFile(file: FileInfo | null): boolean {
  if (!file?.url) return false
  const ext = file.url.split('.').pop()?.toLowerCase()
  return ['mp3', 'wav', 'ogg', 'aac', 'flac'].includes(ext || '')
}

function isPdfFile(file: FileInfo | null): boolean {
  if (!file?.url) return false
  return file.url.toLowerCase().endsWith('.pdf')
}

// Download file
function downloadFile(file: FileInfo | null) {
  if (!file?.url) return
  const link = document.createElement('a')
  link.href = file.url
  link.download = file.name
  link.target = '_blank'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

// Expose methods
defineExpose({
  clearFiles: () => uploadRef.value?.clearFiles(),
  abort: (file: UploadFile) => uploadRef.value?.abort(file)
})
</script>

<style scoped>
.file-upload-wrapper {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.file-uploader :deep(.el-upload-dragger) {
  padding: 40px 20px;
}

.upload-icon {
  font-size: 48px;
  color: #c0c4cc;
  margin-bottom: 8px;
}

.upload-text {
  font-size: 14px;
  color: #606266;
}

.upload-text em {
  color: #409eff;
  font-style: normal;
}

.upload-tip {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
  margin-top: 8px;
}

.upload-progress-bar {
  margin-top: 12px;
}

.progress-info {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.preview-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 200px;
}

.preview-image {
  max-width: 100%;
  max-height: 60vh;
  object-fit: contain;
}

.preview-video {
  max-width: 100%;
  max-height: 60vh;
}

.preview-audio {
  width: 100%;
}

.preview-pdf {
  width: 100%;
  height: 60vh;
  border: none;
}

.preview-other {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  padding: 40px;
}

.file-icon {
  font-size: 64px;
  color: #909399;
}

.file-name {
  font-size: 16px;
  color: #303133;
  word-break: break-all;
  text-align: center;
}
</style>
