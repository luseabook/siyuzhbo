<template>
  <el-dialog
    v-model="dialogVisible"
    title="选择图片"
    width="900px"
    append-to-body
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="image-picker">
      <!-- Tabs -->
      <el-tabs v-model="activeTab">
        <el-tab-pane label="图片库" name="library">
          <div class="library-content">
            <div class="filter-bar">
              <el-select v-model="currentCategory" placeholder="选择分类" @change="loadImages">
                <el-option label="全部图片" value="" />
                <el-option
                  v-for="cat in categories"
                  :key="cat.id"
                  :label="cat.name"
                  :value="cat.id"
                />
              </el-select>
              <span class="image-count">共 {{ total }} 张图片</span>
            </div>

            <div v-if="loading" class="loading-container">
              <el-icon class="is-loading"><Loading /></el-icon>
              <span>加载中...</span>
            </div>
            <div v-else-if="images.length === 0" class="empty-container">
              <el-empty description="暂无图片，请上传" />
            </div>
            <div v-else class="image-grid">
              <div
                v-for="img in images"
                :key="img.url"
                class="image-item"
                :class="{ selected: selectedUrl === img.url }"
                @click="selectImage(img.url)"
              >
                <el-image :src="img.url" fit="cover" lazy />
                <div class="image-mask">
                  <el-icon v-if="selectedUrl === img.url" class="check-icon"><Check /></el-icon>
                </div>
                <!-- Delete button -->
                <div class="image-actions" @click.stop>
                  <el-popconfirm
                    title="确定删除这张图片吗？"
                    confirm-button-text="删除"
                    cancel-button-text="取消"
                    @confirm="handleDelete(img)"
                  >
                    <template #reference>
                      <el-button type="danger" :icon="Delete" circle size="small" />
                    </template>
                  </el-popconfirm>
                </div>
              </div>
            </div>
          </div>
        </el-tab-pane>
        <el-tab-pane label="上传新图片" name="upload">
          <div class="upload-content">
            <div class="upload-category">
              <span>保存到素材分类：</span>
              <el-select v-model="uploadCategory" placeholder="选择分类">
                <el-option label="未分类" value="" />
                <el-option
                  v-for="cat in categories"
                  :key="cat.id"
                  :label="cat.name"
                  :value="cat.id"
                />
              </el-select>
            </div>
            <el-upload
              class="image-uploader"
              drag
              :show-file-list="false"
              :before-upload="beforeUpload"
              :http-request="handleUpload"
              accept="image/*"
            >
              <div v-if="uploading" class="uploading">
                <el-icon class="is-loading"><Loading /></el-icon>
                <span>上传中...</span>
              </div>
              <div v-else>
                <el-icon class="upload-icon"><Upload /></el-icon>
                <div class="upload-text">将图片拖到此处，或<em>点击上传</em></div>
                <div class="upload-tip">支持 JPG、PNG、GIF、WebP 格式，最大 5MB</div>
              </div>
            </el-upload>
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :disabled="!selectedUrl" @click="handleConfirm">
        确定选择
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading, Upload, Check, Delete } from '@element-plus/icons-vue'
import request from '@/api/request'
import {
  createAttachment,
  deleteAttachment,
  getAttachmentCategories,
  getAttachments,
  type Attachment,
  type AttachmentCategory
} from '@/api/attachment'

interface ImageItem {
  id?: string
  url: string
  name?: string
  size?: number
  category_id?: string
  updated_at?: string
}

const props = defineProps<{
  visible: boolean
  category?: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'select', url: string): void
}>()

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val),
})

const activeTab = ref('library')
const loading = ref(false)
const uploading = ref(false)
const categories = ref<AttachmentCategory[]>([])
const images = ref<ImageItem[]>([])
const total = ref(0)
const selectedUrl = ref('')
const currentCategory = ref('')
const uploadCategory = ref('')

// Load images when dialog opens
watch(
  () => props.visible,
  (visible) => {
    if (visible) {
      uploadCategory.value = ''
      currentCategory.value = ''
      loadCategories()
      loadImages()
      selectedUrl.value = ''
    }
  }
)

async function loadCategories() {
  try {
    categories.value = await getAttachmentCategories()
  } catch (err) {
    console.error('Failed to load attachment categories:', err)
    categories.value = []
  }
}

async function loadImages() {
  loading.value = true
  try {
    const res = await getAttachments({
      category_id: currentCategory.value,
      file_type: 'image',
      page: 1,
      per_page: 60
    })
    images.value = res.data.map(toImageItem)
    total.value = res.total

    if (currentCategory.value === '') {
      await loadLegacyUploadedImages()
    }
  } catch (err) {
    console.error('Failed to load images:', err)
    images.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

async function loadLegacyUploadedImages() {
  try {
    const res = await request.get<{ code: number; data: { images: ImageItem[]; total: number } }>(
      '/operator/upload/images?category=images'
    )
    const legacyImages = res.data?.images || []
    const seenUrls = new Set(images.value.map((image) => image.url))
    const uniqueLegacyImages = legacyImages.filter((image) => !seenUrls.has(image.url))

    images.value = [...images.value, ...uniqueLegacyImages]
    total.value += uniqueLegacyImages.length
  } catch (err) {
    console.error('Failed to load legacy uploaded images:', err)
  }
}

function toImageItem(attachment: Attachment): ImageItem {
  return {
    id: attachment.id,
    url: attachment.url,
    name: attachment.name,
    size: attachment.file_size,
    category_id: attachment.category_id,
    updated_at: attachment.created_at
  }
}

function selectImage(url: string) {
  selectedUrl.value = url
}

function beforeUpload(file: File): boolean {
  const isImage = file.type.startsWith('image/')
  const isLt5M = file.size / 1024 / 1024 < 5

  if (!isImage) {
    ElMessage.error('只能上传图片文件')
    return false
  }
  if (!isLt5M) {
    ElMessage.error('图片大小不能超过 5MB')
    return false
  }
  return true
}

async function handleUpload(options: { file: File }) {
  uploading.value = true
  try {
    const formData = new FormData()
    formData.append('file', options.file)
    const res = await request.post<{ code: number; data: { url: string } }>(
      `/operator/upload/image?category=${encodeURIComponent(props.category || 'common')}`,
      formData,
      { headers: { 'Content-Type': 'multipart/form-data' } }
    )
    const url = res.data?.url
    if (url) {
      await createAttachment({
        category_id: uploadCategory.value || undefined,
        name: options.file.name,
        url,
        file_size: options.file.size,
        mime_type: options.file.type
      })
      ElMessage.success('上传成功')
      selectedUrl.value = url
      currentCategory.value = uploadCategory.value
      await loadImages()
      activeTab.value = 'library'
    }
  } catch {
    ElMessage.error('上传失败')
  } finally {
    uploading.value = false
  }
}

async function handleDelete(image: ImageItem) {
  try {
    if (image.id) {
      await deleteAttachment(image.id)
    } else {
      await request.delete('/operator/upload/file', { data: { url: image.url } })
    }
    ElMessage.success('删除成功')
    if (selectedUrl.value === image.url) {
      selectedUrl.value = ''
    }
    await loadImages()
  } catch {
    ElMessage.error('删除失败')
  }
}

function handleConfirm() {
  if (selectedUrl.value) {
    emit('select', selectedUrl.value)
    handleClose()
  }
}

function handleClose() {
  dialogVisible.value = false
}
</script>

<style scoped>
.image-picker {
  min-height: 450px;
}

.library-content {
  min-height: 400px;
}

.filter-bar {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.filter-bar .el-select {
  width: 150px;
}

.image-count {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.loading-container,
.empty-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 300px;
  color: var(--el-text-color-secondary);
  gap: 8px;
}

.image-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 12px;
  max-height: 380px;
  overflow-y: auto;
  padding: 4px;
}

.image-item {
  position: relative;
  aspect-ratio: 1;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  border: 2px solid transparent;
  transition: all 0.2s;
}

.image-item:hover {
  border-color: var(--el-color-primary-light-3);
}

.image-item.selected {
  border-color: var(--el-color-primary);
}

.image-item :deep(.el-image) {
  width: 100%;
  height: 100%;
}

.image-mask {
  position: absolute;
  inset: 0;
  background: transparent;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.2s;
  pointer-events: none;
}

.image-item.selected .image-mask {
  background: rgba(64, 158, 255, 0.5);
}

.check-icon {
  font-size: 32px;
  color: white;
}

.image-actions {
  position: absolute;
  top: 4px;
  right: 4px;
  opacity: 0;
  transition: opacity 0.2s;
}

.image-item:hover .image-actions {
  opacity: 1;
}

.upload-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px 0;
  gap: 20px;
}

.upload-category {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.upload-category .el-select {
  width: 150px;
}

.image-uploader {
  width: 100%;
}

.image-uploader :deep(.el-upload-dragger) {
  width: 100%;
  height: 200px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.upload-icon {
  font-size: 48px;
  color: var(--el-text-color-placeholder);
  margin-bottom: 16px;
}

.upload-text {
  color: var(--el-text-color-regular);
  margin-bottom: 8px;
}

.upload-text em {
  color: var(--el-color-primary);
  font-style: normal;
}

.upload-tip {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.uploading {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: var(--el-color-primary);
}

.uploading .el-icon {
  font-size: 32px;
}
</style>
