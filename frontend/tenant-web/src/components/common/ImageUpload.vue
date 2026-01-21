<template>
  <div class="image-upload-wrapper">
    <!-- Single Image Mode -->
    <div v-if="!multiple" class="single-upload">
      <el-upload
        ref="uploadRef"
        class="image-uploader"
        :class="{ 'has-image': modelValue }"
        :show-file-list="false"
        :http-request="handleUpload"
        :accept="accept"
        :disabled="disabled || uploading"
        :before-upload="beforeUpload"
      >
        <div v-if="modelValue" class="image-preview">
          <img :src="modelValue" class="preview-image" />
          <div class="image-actions">
            <el-icon class="action-icon" @click.stop="handlePreview"><ZoomIn /></el-icon>
            <el-icon v-if="crop && !disabled" class="action-icon" @click.stop="handleCrop"><Crop /></el-icon>
            <el-icon v-if="!disabled" class="action-icon" @click.stop="handleRemove"><Delete /></el-icon>
          </div>
        </div>
        <div v-else class="upload-placeholder">
          <el-icon v-if="!uploading" class="upload-icon"><Plus /></el-icon>
          <el-progress
            v-else
            type="circle"
            :percentage="uploadProgress"
            :width="50"
          />
          <span v-if="!uploading" class="upload-text">{{ placeholder }}</span>
        </div>
      </el-upload>
      <div v-if="tip" class="upload-tip">{{ tip }}</div>
    </div>

    <!-- Multiple Images Mode -->
    <div v-else class="multiple-upload">
      <el-upload
        ref="uploadRef"
        class="image-list-uploader"
        :file-list="fileList"
        :http-request="handleMultiUpload"
        :on-remove="handleMultiRemove"
        :on-preview="handlePreview"
        :accept="accept"
        :disabled="disabled"
        :before-upload="beforeUpload"
        :limit="limit"
        :on-exceed="handleExceed"
        list-type="picture-card"
        :drag="drag"
      >
        <el-icon><Plus /></el-icon>
      </el-upload>
      <div v-if="tip" class="upload-tip">{{ tip }}</div>
    </div>

    <!-- Image Preview Dialog -->
    <el-dialog v-model="previewVisible" title="图片预览" width="800px" append-to-body>
      <img :src="previewUrl" class="preview-dialog-image" />
    </el-dialog>

    <!-- Image Crop Dialog -->
    <el-dialog
      v-model="cropVisible"
      title="裁剪图片"
      width="700px"
      append-to-body
      destroy-on-close
      :close-on-click-modal="false"
    >
      <div class="crop-container">
        <div class="crop-area">
          <img
            ref="cropImageRef"
            :src="cropImageSrc"
            class="crop-image"
            @load="initCropArea"
          />
          <div
            v-if="cropAreaReady"
            class="crop-selection"
            :style="cropSelectionStyle"
            @mousedown="startDrag"
          >
            <!-- Resize handles -->
            <div class="resize-handle nw" @mousedown.stop="startResize('nw', $event)"></div>
            <div class="resize-handle ne" @mousedown.stop="startResize('ne', $event)"></div>
            <div class="resize-handle sw" @mousedown.stop="startResize('sw', $event)"></div>
            <div class="resize-handle se" @mousedown.stop="startResize('se', $event)"></div>
          </div>
        </div>
        <div class="crop-preview">
          <div class="preview-label">预览</div>
          <div
            class="preview-box"
            :style="{ width: `${previewSize}px`, height: `${previewSize / (cropOptions.aspectRatio || 1)}px` }"
          >
            <img
              v-if="cropImageSrc"
              :src="cropImageSrc"
              :style="cropPreviewStyle"
            />
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="cropVisible = false">取消</el-button>
        <el-button type="primary" :loading="cropLoading" @click="applyCrop">
          确定裁剪
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, ZoomIn, Delete, Crop } from '@element-plus/icons-vue'
import type { UploadFile, UploadRequestOptions, UploadInstance } from 'element-plus'
import { uploadImage, compressImage, isAllowedFileType, formatFileSize, type UploadProgress } from '@/api/upload'

// Props
const props = withDefaults(defineProps<{
  modelValue?: string | string[]
  multiple?: boolean
  limit?: number
  accept?: string
  maxSize?: number // in MB
  compress?: boolean
  compressOptions?: {
    maxWidth?: number
    maxHeight?: number
    quality?: number
  }
  disabled?: boolean
  placeholder?: string
  tip?: string
  width?: number | string
  height?: number | string
  drag?: boolean
  crop?: boolean
  cropOptions?: {
    aspectRatio?: number
    minWidth?: number
    minHeight?: number
  }
}>(), {
  multiple: false,
  limit: 9,
  accept: 'image/*',
  maxSize: 10,
  compress: true,
  compressOptions: () => ({ maxWidth: 1920, maxHeight: 1920, quality: 0.8 }),
  disabled: false,
  placeholder: '上传图片',
  tip: '',
  width: 148,
  height: 148,
  drag: false,
  crop: false,
  cropOptions: () => ({ aspectRatio: 1, minWidth: 100, minHeight: 100 })
})

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: string | string[]): void
  (e: 'success', url: string): void
  (e: 'error', error: Error): void
  (e: 'remove', url: string): void
}>()

// Refs
const uploadRef = ref<UploadInstance>()
const uploading = ref(false)
const uploadProgress = ref(0)
const previewVisible = ref(false)
const previewUrl = ref('')
const retryCount = ref(0)
const maxRetries = 3

// Crop related refs
const cropVisible = ref(false)
const cropImageRef = ref<HTMLImageElement>()
const cropImageSrc = ref('')
const cropLoading = ref(false)
const cropAreaReady = ref(false)
const previewSize = 120

// Crop selection state
const cropSelection = ref({
  x: 0,
  y: 0,
  width: 100,
  height: 100
})
const imageSize = ref({ width: 0, height: 0 })
const isDragging = ref(false)
const isResizing = ref(false)
const resizeHandle = ref('')
const dragStart = ref({ x: 0, y: 0, selX: 0, selY: 0, selW: 0, selH: 0 })

// Computed
const fileList = computed(() => {
  if (!props.multiple || !Array.isArray(props.modelValue)) return []
  return props.modelValue.map((url, index) => ({
    name: `image-${index}`,
    url,
    uid: index
  })) as UploadFile[]
})

const uploadStyle = computed(() => ({
  width: typeof props.width === 'number' ? `${props.width}px` : props.width,
  height: typeof props.height === 'number' ? `${props.height}px` : props.height
}))

const cropSelectionStyle = computed(() => ({
  left: `${cropSelection.value.x}px`,
  top: `${cropSelection.value.y}px`,
  width: `${cropSelection.value.width}px`,
  height: `${cropSelection.value.height}px`
}))

const cropPreviewStyle = computed(() => {
  if (!imageSize.value.width || !cropSelection.value.width) return {}
  const scale = previewSize / cropSelection.value.width
  return {
    width: `${imageSize.value.width * scale}px`,
    height: `${imageSize.value.height * scale}px`,
    marginLeft: `-${cropSelection.value.x * scale}px`,
    marginTop: `-${cropSelection.value.y * scale}px`
  }
})

// Before upload validation
function beforeUpload(file: File): boolean {
  // Check file type
  if (!isAllowedFileType(file, props.accept)) {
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

// Handle single image upload
async function handleUpload(options: UploadRequestOptions) {
  uploading.value = true
  uploadProgress.value = 0
  retryCount.value = 0
  
  try {
    let file = options.file as File
    
    // Compress image if enabled
    if (props.compress && file.type.startsWith('image/')) {
      file = await compressImage(file, props.compressOptions)
    }
    
    const result = await uploadWithRetry(file)
    emit('update:modelValue', result.url)
    emit('success', result.url)
    ElMessage.success('上传成功')
  } catch (error) {
    emit('error', error as Error)
    ElMessage.error('上传失败，请重试')
  } finally {
    uploading.value = false
    uploadProgress.value = 0
  }
}

// Handle multiple images upload
async function handleMultiUpload(options: UploadRequestOptions) {
  try {
    let file = options.file as File
    
    // Compress image if enabled
    if (props.compress && file.type.startsWith('image/')) {
      file = await compressImage(file, props.compressOptions)
    }
    
    const result = await uploadWithRetry(file)
    const currentValue = Array.isArray(props.modelValue) ? [...props.modelValue] : []
    currentValue.push(result.url)
    emit('update:modelValue', currentValue)
    emit('success', result.url)
    ElMessage.success('上传成功')
  } catch (error) {
    emit('error', error as Error)
    ElMessage.error('上传失败，请重试')
  }
}

// Upload with retry logic
async function uploadWithRetry(file: File): Promise<{ url: string }> {
  try {
    return await uploadImage(file, (progress: UploadProgress) => {
      uploadProgress.value = progress.percent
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

// Handle remove for single image
function handleRemove() {
  emit('update:modelValue', '')
  emit('remove', props.modelValue as string)
}

// Handle remove for multiple images
function handleMultiRemove(file: UploadFile) {
  if (!Array.isArray(props.modelValue)) return
  const newValue = props.modelValue.filter(url => url !== file.url)
  emit('update:modelValue', newValue)
  emit('remove', file.url || '')
}

// Handle preview
function handlePreview(file?: UploadFile) {
  if (file?.url) {
    previewUrl.value = file.url
  } else if (typeof props.modelValue === 'string') {
    previewUrl.value = props.modelValue
  }
  previewVisible.value = true
}

// Handle exceed limit
function handleExceed() {
  ElMessage.warning(`最多只能上传 ${props.limit} 张图片`)
}

// Handle crop button click
function handleCrop() {
  if (typeof props.modelValue === 'string' && props.modelValue) {
    cropImageSrc.value = props.modelValue
    cropAreaReady.value = false
    cropVisible.value = true
  }
}

// Initialize crop area when image loads
function initCropArea() {
  if (!cropImageRef.value) return
  
  const img = cropImageRef.value
  imageSize.value = { width: img.width, height: img.height }
  
  // Calculate initial crop selection
  const aspectRatio = props.cropOptions?.aspectRatio || 1
  let width = Math.min(img.width, img.height * aspectRatio)
  let height = width / aspectRatio
  
  if (height > img.height) {
    height = img.height
    width = height * aspectRatio
  }
  
  cropSelection.value = {
    x: (img.width - width) / 2,
    y: (img.height - height) / 2,
    width,
    height
  }
  
  cropAreaReady.value = true
}

// Start dragging crop selection
function startDrag(e: MouseEvent) {
  if (isResizing.value) return
  isDragging.value = true
  dragStart.value = {
    x: e.clientX,
    y: e.clientY,
    selX: cropSelection.value.x,
    selY: cropSelection.value.y,
    selW: cropSelection.value.width,
    selH: cropSelection.value.height
  }
  document.addEventListener('mousemove', onDrag)
  document.addEventListener('mouseup', stopDrag)
}

function onDrag(e: MouseEvent) {
  if (!isDragging.value) return
  
  const dx = e.clientX - dragStart.value.x
  const dy = e.clientY - dragStart.value.y
  
  let newX = dragStart.value.selX + dx
  let newY = dragStart.value.selY + dy
  
  // Constrain to image bounds
  newX = Math.max(0, Math.min(newX, imageSize.value.width - cropSelection.value.width))
  newY = Math.max(0, Math.min(newY, imageSize.value.height - cropSelection.value.height))
  
  cropSelection.value.x = newX
  cropSelection.value.y = newY
}

function stopDrag() {
  isDragging.value = false
  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', stopDrag)
}

// Start resizing crop selection
function startResize(handle: string, e: MouseEvent) {
  isResizing.value = true
  resizeHandle.value = handle
  dragStart.value = {
    x: e.clientX,
    y: e.clientY,
    selX: cropSelection.value.x,
    selY: cropSelection.value.y,
    selW: cropSelection.value.width,
    selH: cropSelection.value.height
  }
  document.addEventListener('mousemove', onResize)
  document.addEventListener('mouseup', stopResize)
}

function onResize(e: MouseEvent) {
  if (!isResizing.value) return
  
  const dx = e.clientX - dragStart.value.x
  const dy = e.clientY - dragStart.value.y
  const aspectRatio = props.cropOptions?.aspectRatio || 1
  const minWidth = props.cropOptions?.minWidth || 50
  const minHeight = props.cropOptions?.minHeight || 50
  
  let { x, y, width, height } = { ...dragStart.value, x: dragStart.value.selX, y: dragStart.value.selY, width: dragStart.value.selW, height: dragStart.value.selH }
  
  switch (resizeHandle.value) {
    case 'se':
      width = Math.max(minWidth, dragStart.value.selW + dx)
      height = width / aspectRatio
      break
    case 'sw':
      width = Math.max(minWidth, dragStart.value.selW - dx)
      height = width / aspectRatio
      x = dragStart.value.selX + dragStart.value.selW - width
      break
    case 'ne':
      width = Math.max(minWidth, dragStart.value.selW + dx)
      height = width / aspectRatio
      y = dragStart.value.selY + dragStart.value.selH - height
      break
    case 'nw':
      width = Math.max(minWidth, dragStart.value.selW - dx)
      height = width / aspectRatio
      x = dragStart.value.selX + dragStart.value.selW - width
      y = dragStart.value.selY + dragStart.value.selH - height
      break
  }
  
  // Constrain to image bounds
  if (x < 0) {
    width += x
    height = width / aspectRatio
    x = 0
  }
  if (y < 0) {
    height += y
    width = height * aspectRatio
    y = 0
  }
  if (x + width > imageSize.value.width) {
    width = imageSize.value.width - x
    height = width / aspectRatio
  }
  if (y + height > imageSize.value.height) {
    height = imageSize.value.height - y
    width = height * aspectRatio
  }
  
  cropSelection.value = { x, y, width, height }
}

function stopResize() {
  isResizing.value = false
  document.removeEventListener('mousemove', onResize)
  document.removeEventListener('mouseup', stopResize)
}

// Apply crop and upload
async function applyCrop() {
  if (!cropImageRef.value) return
  
  cropLoading.value = true
  
  try {
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d')
    if (!ctx) throw new Error('Canvas not supported')
    
    // Get the actual image dimensions (not display dimensions)
    const img = new Image()
    img.crossOrigin = 'anonymous'
    
    await new Promise<void>((resolve, reject) => {
      img.onload = () => resolve()
      img.onerror = () => reject(new Error('Failed to load image'))
      img.src = cropImageSrc.value
    })
    
    // Calculate scale between display and actual image
    const scaleX = img.naturalWidth / imageSize.value.width
    const scaleY = img.naturalHeight / imageSize.value.height
    
    // Set canvas size to cropped area
    canvas.width = cropSelection.value.width * scaleX
    canvas.height = cropSelection.value.height * scaleY
    
    // Draw cropped image
    ctx.drawImage(
      img,
      cropSelection.value.x * scaleX,
      cropSelection.value.y * scaleY,
      cropSelection.value.width * scaleX,
      cropSelection.value.height * scaleY,
      0,
      0,
      canvas.width,
      canvas.height
    )
    
    // Convert to blob and upload
    const blob = await new Promise<Blob>((resolve, reject) => {
      canvas.toBlob(
        (b) => b ? resolve(b) : reject(new Error('Failed to create blob')),
        'image/jpeg',
        0.9
      )
    })
    
    const file = new File([blob], 'cropped-image.jpg', { type: 'image/jpeg' })
    
    // Compress if enabled
    let finalFile = file
    if (props.compress) {
      finalFile = await compressImage(file, props.compressOptions)
    }
    
    const result = await uploadImage(finalFile, (progress: UploadProgress) => {
      // Progress tracking for crop upload
    })
    
    emit('update:modelValue', result.url)
    emit('success', result.url)
    ElMessage.success('裁剪成功')
    cropVisible.value = false
  } catch (error) {
    ElMessage.error('裁剪失败，请重试')
  } finally {
    cropLoading.value = false
  }
}

// Cleanup on unmount
onUnmounted(() => {
  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', stopDrag)
  document.removeEventListener('mousemove', onResize)
  document.removeEventListener('mouseup', stopResize)
})

// Expose methods
defineExpose({
  clearFiles: () => uploadRef.value?.clearFiles(),
  abort: () => uploadRef.value?.abort()
})
</script>

<style scoped>
.image-upload-wrapper {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.single-upload {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.image-uploader {
  width: v-bind('uploadStyle.width');
  height: v-bind('uploadStyle.height');
}

.image-uploader :deep(.el-upload) {
  width: 100%;
  height: 100%;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: border-color 0.3s;
}

.image-uploader :deep(.el-upload:hover) {
  border-color: #409eff;
}

.image-uploader.has-image :deep(.el-upload) {
  border-style: solid;
}

.image-preview {
  width: 100%;
  height: 100%;
  position: relative;
}

.preview-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.image-actions {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  opacity: 0;
  transition: opacity 0.3s;
}

.image-preview:hover .image-actions {
  opacity: 1;
}

.action-icon {
  font-size: 20px;
  color: #fff;
  cursor: pointer;
  transition: transform 0.2s;
}

.action-icon:hover {
  transform: scale(1.2);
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

.upload-icon {
  font-size: 28px;
  color: #8c939d;
}

.upload-text {
  font-size: 12px;
  color: #8c939d;
}

.upload-tip {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
}

.multiple-upload {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.image-list-uploader :deep(.el-upload-list--picture-card .el-upload-list__item),
.image-list-uploader :deep(.el-upload--picture-card) {
  width: v-bind('uploadStyle.width');
  height: v-bind('uploadStyle.height');
}

.preview-dialog-image {
  width: 100%;
  max-height: 70vh;
  object-fit: contain;
}

/* Crop Dialog Styles */
.crop-container {
  display: flex;
  gap: 24px;
  align-items: flex-start;
}

.crop-area {
  flex: 1;
  position: relative;
  background: #f5f5f5;
  border-radius: 4px;
  overflow: hidden;
  max-height: 400px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.crop-image {
  max-width: 100%;
  max-height: 400px;
  display: block;
}

.crop-selection {
  position: absolute;
  border: 2px dashed #409eff;
  background: rgba(64, 158, 255, 0.1);
  cursor: move;
  box-sizing: border-box;
}

.resize-handle {
  position: absolute;
  width: 12px;
  height: 12px;
  background: #409eff;
  border: 2px solid #fff;
  border-radius: 50%;
  box-sizing: border-box;
}

.resize-handle.nw {
  top: -6px;
  left: -6px;
  cursor: nw-resize;
}

.resize-handle.ne {
  top: -6px;
  right: -6px;
  cursor: ne-resize;
}

.resize-handle.sw {
  bottom: -6px;
  left: -6px;
  cursor: sw-resize;
}

.resize-handle.se {
  bottom: -6px;
  right: -6px;
  cursor: se-resize;
}

.crop-preview {
  width: 140px;
  flex-shrink: 0;
}

.preview-label {
  font-size: 14px;
  color: #606266;
  margin-bottom: 8px;
}

.preview-box {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: hidden;
  background: #f5f5f5;
}

.preview-box img {
  display: block;
}
</style>
