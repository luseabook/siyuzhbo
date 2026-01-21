<template>
  <view class="file-upload">
    <!-- File List -->
    <view class="file-list">
      <view
        v-for="(file, index) in fileList"
        :key="index"
        class="file-item"
      >
        <view class="file-info">
          <text class="file-icon">{{ getFileIcon(file) }}</text>
          <view class="file-details">
            <text class="file-name">{{ file.name }}</text>
            <text v-if="file.size" class="file-size">{{ formatFileSize(file.size) }}</text>
          </view>
        </view>
        <view v-if="!disabled" class="file-actions">
          <text class="action-btn preview" @click="previewFile(file)">预览</text>
          <text class="action-btn delete" @click="removeFile(index)">删除</text>
        </view>
      </view>
    </view>
    
    <!-- Upload Button -->
    <view
      v-if="canUpload && !disabled"
      class="upload-btn"
      :class="{ 'is-uploading': uploading }"
      @click="chooseFile"
    >
      <view v-if="uploading" class="upload-progress">
        <view class="progress-bar">
          <view class="progress-fill" :style="{ width: uploadProgress + '%' }"></view>
        </view>
        <text class="progress-text">上传中 {{ uploadProgress }}%</text>
      </view>
      <view v-else class="upload-placeholder">
        <text class="upload-icon">📎</text>
        <text class="upload-text">{{ placeholder }}</text>
      </view>
    </view>
    
    <!-- Tip -->
    <view v-if="tip" class="upload-tip">{{ tip }}</view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { uploadAnyFile, formatFileSize, type UploadProgress } from '@/utils/upload'

interface FileInfo {
  name: string
  url: string
  size?: number
  type?: string
}

const props = withDefaults(defineProps<{
  modelValue?: FileInfo | FileInfo[]
  multiple?: boolean
  limit?: number
  accept?: string
  maxSize?: number
  disabled?: boolean
  placeholder?: string
  tip?: string
}>(), {
  multiple: false,
  limit: 10,
  accept: '*',
  maxSize: 50,
  disabled: false,
  placeholder: '选择文件',
  tip: ''
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: FileInfo | FileInfo[] | null): void
  (e: 'success', file: FileInfo): void
  (e: 'error', error: Error): void
  (e: 'remove', file: FileInfo): void
  (e: 'progress', progress: number): void
}>()

const uploading = ref(false)
const uploadProgress = ref(0)
const retryCount = ref(0)
const maxRetries = 3

const fileList = computed(() => {
  if (!props.modelValue) return []
  return Array.isArray(props.modelValue) ? props.modelValue : [props.modelValue]
})

const canUpload = computed(() => {
  if (!props.multiple) return fileList.value.length === 0
  return fileList.value.length < props.limit
})

function getFileIcon(file: FileInfo): string {
  const ext = file.name.split('.').pop()?.toLowerCase() || ''
  const iconMap: Record<string, string> = {
    pdf: '📄',
    doc: '📝',
    docx: '📝',
    xls: '📊',
    xlsx: '📊',
    ppt: '📽️',
    pptx: '📽️',
    txt: '📃',
    zip: '📦',
    rar: '📦',
    '7z': '📦',
    mp3: '🎵',
    wav: '🎵',
    mp4: '🎬',
    avi: '🎬',
    mov: '🎬',
    jpg: '🖼️',
    jpeg: '🖼️',
    png: '🖼️',
    gif: '🖼️',
    webp: '🖼️'
  }
  return iconMap[ext] || '📎'
}

async function chooseFile() {
  if (uploading.value || props.disabled) return
  
  // Use uni.chooseMessageFile for more file types support
  uni.chooseMessageFile({
    count: props.multiple ? props.limit - fileList.value.length : 1,
    type: 'file',
    success: async (res: any) => {
      for (const tempFile of res.tempFiles) {
        await uploadFile(tempFile)
      }
    },
    fail: (err: any) => {
      // Fallback to chooseImage if chooseMessageFile is not supported
      if (err.errMsg?.includes('not support')) {
        chooseImageFallback()
      } else {
        console.error('Choose file error:', err)
      }
    }
  })
}

function chooseImageFallback() {
  uni.chooseImage({
    count: props.multiple ? props.limit - fileList.value.length : 1,
    success: async (res: any) => {
      for (let i = 0; i < res.tempFilePaths.length; i++) {
        const tempFile = {
          path: res.tempFilePaths[i],
          name: `image_${Date.now()}_${i}.jpg`,
          size: 0
        }
        await uploadFile(tempFile)
      }
    }
  })
}

async function uploadFile(tempFile: { path: string; name: string; size: number }) {
  // Check file size
  if (tempFile.size > props.maxSize * 1024 * 1024) {
    uni.showToast({ title: `文件大小不能超过${props.maxSize}MB`, icon: 'none' })
    return
  }
  
  uploading.value = true
  uploadProgress.value = 0
  retryCount.value = 0
  
  try {
    const result = await uploadWithRetry(tempFile.path)
    
    const fileInfo: FileInfo = {
      name: tempFile.name,
      url: result.url,
      size: tempFile.size
    }
    
    if (props.multiple) {
      const currentFiles = Array.isArray(props.modelValue) ? [...props.modelValue] : []
      currentFiles.push(fileInfo)
      emit('update:modelValue', currentFiles)
    } else {
      emit('update:modelValue', fileInfo)
    }
    
    emit('success', fileInfo)
    uni.showToast({ title: '上传成功', icon: 'success' })
  } catch (error) {
    emit('error', error as Error)
    uni.showToast({ title: '上传失败', icon: 'none' })
  } finally {
    uploading.value = false
    uploadProgress.value = 0
  }
}

async function uploadWithRetry(filePath: string): Promise<{ url: string }> {
  try {
    return await uploadAnyFile({
      filePath,
      onProgress: (progress: UploadProgress) => {
        uploadProgress.value = progress.percent
        emit('progress', progress.percent)
      }
    })
  } catch (error) {
    if (retryCount.value < maxRetries) {
      retryCount.value++
      uni.showToast({ 
        title: `上传失败，正在重试 (${retryCount.value}/${maxRetries})`, 
        icon: 'none' 
      })
      return uploadWithRetry(filePath)
    }
    throw error
  }
}

function removeFile(index: number) {
  const file = fileList.value[index]
  
  if (props.multiple && Array.isArray(props.modelValue)) {
    const newList = [...props.modelValue]
    newList.splice(index, 1)
    emit('update:modelValue', newList.length > 0 ? newList : null)
  } else {
    emit('update:modelValue', null)
  }
  
  emit('remove', file)
}

function previewFile(file: FileInfo) {
  const ext = file.name.split('.').pop()?.toLowerCase() || ''
  const imageExts = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp']
  
  if (imageExts.includes(ext)) {
    uni.previewImage({
      urls: [file.url]
    })
  } else {
    // Open document for other file types
    uni.openDocument({
      filePath: file.url,
      showMenu: true,
      fail: () => {
        // If can't open, copy URL to clipboard
        uni.setClipboardData({
          data: file.url,
          success: () => {
            uni.showToast({ title: '链接已复制', icon: 'success' })
          }
        })
      }
    })
  }
}

// Re-export formatFileSize for template use
export { formatFileSize }
</script>

<style scoped>
.file-upload {
  width: 100%;
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
  margin-bottom: 16rpx;
}

.file-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20rpx;
  background: #f5f7fa;
  border-radius: 8rpx;
}

.file-info {
  display: flex;
  align-items: center;
  gap: 16rpx;
  flex: 1;
  min-width: 0;
}

.file-icon {
  font-size: 40rpx;
}

.file-details {
  display: flex;
  flex-direction: column;
  gap: 4rpx;
  min-width: 0;
  flex: 1;
}

.file-name {
  font-size: 28rpx;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-size {
  font-size: 24rpx;
  color: #909399;
}

.file-actions {
  display: flex;
  gap: 16rpx;
}

.action-btn {
  font-size: 24rpx;
  padding: 8rpx 16rpx;
  border-radius: 4rpx;
}

.action-btn.preview {
  color: #409eff;
  background: rgba(64, 158, 255, 0.1);
}

.action-btn.delete {
  color: #f56c6c;
  background: rgba(245, 108, 108, 0.1);
}

.upload-btn {
  width: 100%;
  padding: 40rpx;
  border: 2rpx dashed #dcdfe6;
  border-radius: 8rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #fafafa;
}

.upload-btn.is-uploading {
  background: #f5f7fa;
}

.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12rpx;
}

.upload-icon {
  font-size: 48rpx;
}

.upload-text {
  font-size: 28rpx;
  color: #909399;
}

.upload-progress {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16rpx;
}

.progress-bar {
  width: 80%;
  height: 8rpx;
  background: #e4e7ed;
  border-radius: 4rpx;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: #409eff;
  border-radius: 4rpx;
  transition: width 0.3s;
}

.progress-text {
  font-size: 24rpx;
  color: #409eff;
}

.upload-tip {
  margin-top: 16rpx;
  font-size: 24rpx;
  color: #909399;
  line-height: 1.5;
}
</style>
