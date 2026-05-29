<template>
  <div class="attachment-page">
    <div class="page-header">
      <h2>素材管理</h2>
      <p class="page-desc">集中管理图片、视频等素材文件，支持分类管理</p>
    </div>

    <div class="main-layout">
      <!-- 左侧分类 -->
      <div class="category-panel">
        <div class="category-header">
          <span>分类目录</span>
          <el-button type="primary" link size="small" @click="addCategory">+ 新建</el-button>
        </div>
        <div class="category-list">
          <div
            class="category-item"
            :class="{ active: selectedCategory === '' }"
            @click="selectCategory('')"
          >
            <span>全部文件</span>
          </div>
          <div
            v-for="cat in categories"
            :key="cat.id"
            class="category-item"
            :class="{ active: selectedCategory === cat.id }"
            @click="selectCategory(cat.id)"
          >
            <span>{{ cat.name }}</span>
            <el-button type="danger" link size="small" @click.stop="deleteCategory(cat)">
              删除
            </el-button>
          </div>
        </div>
      </div>

      <!-- 右侧附件 -->
      <div class="attachment-panel">
        <div class="attachment-toolbar">
          <div class="toolbar-filters">
            <el-select v-model="filter.file_type" placeholder="全部类型" clearable style="width: 120px" @change="reloadFirstPage">
              <el-option label="图片" value="image" />
              <el-option label="视频" value="video" />
              <el-option label="文件" value="file" />
            </el-select>
            <el-input v-model="filter.keyword" placeholder="搜索文件名" clearable style="width: 200px" @keyup.enter="reloadFirstPage" />
            <el-button type="primary" @click="reloadFirstPage">搜索</el-button>
          </div>
          <el-upload
            class="material-uploader"
            multiple
            :show-file-list="false"
            :http-request="handleUpload"
            :before-upload="beforeUpload"
            :disabled="uploading"
            accept="image/*,video/*,.pdf,.doc,.docx,.xls,.xlsx,.txt,.zip,.rar"
          >
            <el-button type="primary" :icon="UploadFilled" :loading="uploading">上传素材</el-button>
          </el-upload>
        </div>

        <div v-loading="loading" class="attachment-grid">
          <div v-if="attachments.length === 0" class="empty-state">
            <el-empty description="暂无文件" />
          </div>
          <div
            v-for="att in attachments"
            :key="att.id || att.url"
            class="attachment-card"
          >
            <div class="card-preview">
              <img v-if="att.file_type === 'image'" :src="att.url" :alt="att.name" />
              <video v-else-if="att.file_type === 'video'" :src="att.url" muted preload="metadata" controls />
              <el-icon v-else class="file-icon"><Document /></el-icon>
            </div>
            <div class="card-info">
              <span class="card-name" :title="att.name">{{ att.name }}</span>
              <div class="card-meta">
                <el-tag v-if="att.is_legacy" size="small" type="info">历史图片</el-tag>
                <span v-if="att.file_size">{{ formatFileSize(att.file_size) }}</span>
              </div>
              <div class="card-actions">
                <el-button type="danger" link size="small" :icon="Delete" @click="deleteAttachment(att)">删除</el-button>
              </div>
            </div>
          </div>
        </div>

        <div class="pagination-wrap">
          <el-pagination v-model:current-page="filter.page" v-model:page-size="filter.per_page" :total="total"
            :page-sizes="[30, 60]" layout="total, sizes, prev, pager, next" @current-change="loadAttachments" @size-change="loadAttachments" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Document, UploadFilled } from '@element-plus/icons-vue'
import type { UploadRequestOptions } from 'element-plus'
import {
  createAttachment,
  deleteAttachment as deleteAttachmentRecord,
  getAttachmentCategories,
  getAttachments,
  type Attachment,
  type AttachmentCategory
} from '@/api/attachment'
import request from '@/api/request'
import { formatFileSize } from '@/api/upload'
import {
  getMaterialUploadKind,
  mergeAttachmentMaterials,
  type AttachmentMaterial,
  type AttachmentFileType,
  type LegacyUploadImage
} from './attachmentMaterials'

const loading = ref(false)
const uploadingCount = ref(0)
const categories = ref<AttachmentCategory[]>([])
const attachments = ref<AttachmentMaterial[]>([])
const total = ref(0)
const selectedCategory = ref('')
const filter = ref({ file_type: '', keyword: '', page: 1, per_page: 30 })
const uploading = computed(() => uploadingCount.value > 0)

async function loadCategories() {
  try {
    categories.value = await getAttachmentCategories()
  } catch { categories.value = [] }
}

function selectCategory(categoryID: string) {
  selectedCategory.value = categoryID
  reloadFirstPage()
}

function reloadFirstPage() {
  filter.value.page = 1
  loadAttachments()
}

async function loadAttachments() {
  loading.value = true
  try {
    const res = await getAttachments({
      category_id: selectedCategory.value,
      file_type: filter.value.file_type as AttachmentFileType | undefined,
      keyword: filter.value.keyword,
      page: filter.value.page,
      per_page: filter.value.per_page
    })
    const legacyImages = await loadLegacyImages()
    const merged = mergeAttachmentMaterials(res.data.map(toMaterial), legacyImages, {
      fileType: filter.value.file_type,
      keyword: filter.value.keyword,
      includeLegacy: selectedCategory.value === '' && filter.value.page === 1
    })
    const legacyCount = merged.items.length - res.data.length

    attachments.value = merged.items
    total.value = res.total + Math.max(legacyCount, 0)
  } catch (error) {
    console.error('Failed to load attachments:', error)
    attachments.value = []
    total.value = 0
  } finally { loading.value = false }
}

function toMaterial(attachment: Attachment): AttachmentMaterial {
  return {
    id: attachment.id,
    category_id: attachment.category_id,
    name: attachment.name,
    url: attachment.url,
    file_type: attachment.file_type,
    file_size: attachment.file_size,
    mime_type: attachment.mime_type,
    width: attachment.width,
    height: attachment.height,
    created_at: attachment.created_at
  }
}

async function loadLegacyImages(): Promise<LegacyUploadImage[]> {
  if (selectedCategory.value || (filter.value.file_type && filter.value.file_type !== 'image')) {
    return []
  }

  try {
    const res = await request.get<{ code: number; data: { images: LegacyUploadImage[] } }>(
      '/operator/upload/images?category=images',
      { _silent: true }
    )
    return res.data?.images || []
  } catch (error) {
    console.error('Failed to load legacy upload images:', error)
    return []
  }
}

async function addCategory() {
  const { value } = await ElMessageBox.prompt('请输入分类名称', '新建分类', { inputPattern: /\S+/, inputErrorMessage: '名称不能为空' })
  try {
    await request.post('/operator/attachment-categories', { name: value })
    ElMessage.success('已创建')
    loadCategories()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '创建失败')
  }
}

async function deleteCategory(cat: AttachmentCategory) {
  try {
    await ElMessageBox.confirm(`删除分类「${cat.name}」后，其下文件将移至"未分类"`, '删除分类', { type: 'warning' })
    await request.delete(`/operator/attachment-categories/${cat.id}`)
    ElMessage.success('已删除')
    if (selectedCategory.value === cat.id) selectedCategory.value = ''
    loadCategories()
    loadAttachments()
  } catch { /* cancel */ }
}

function beforeUpload(file: File): boolean {
  const kind = getMaterialUploadKind(file)
  const maxSizeMB = kind === 'video' ? 100 : kind === 'image' ? 5 : 20
  if (file.size > maxSizeMB * 1024 * 1024) {
    ElMessage.error(`文件大小不能超过 ${maxSizeMB}MB`)
    return false
  }
  return true
}

async function handleUpload(options: UploadRequestOptions) {
  const file = options.file as File
  const kind = getMaterialUploadKind(file)
  uploadingCount.value += 1

  try {
    const uploaded = await uploadMaterialFile(file, kind)
    await createAttachment({
      category_id: selectedCategory.value || undefined,
      name: uploaded.filename || file.name,
      url: uploaded.url,
      file_size: uploaded.size || file.size,
      mime_type: file.type
    })
    ElMessage.success('素材上传成功')
    await loadAttachments()
  } catch (error) {
    console.error('Failed to upload attachment:', error)
    ElMessage.error('素材上传失败')
  } finally {
    uploadingCount.value -= 1
  }
}

async function uploadMaterialFile(file: File, kind: AttachmentFileType): Promise<{ url: string; filename?: string; size?: number }> {
  const formData = new FormData()
  formData.append('file', file)
  const endpoint = kind === 'image'
    ? '/operator/upload/image?category=images'
    : kind === 'video'
      ? '/operator/upload/video'
      : '/operator/upload/file'

  const res = await request.post<{ code: number; data: { url: string; filename?: string; size?: number } }>(
    endpoint,
    formData,
    { headers: { 'Content-Type': 'multipart/form-data' } }
  )

  return res.data
}

async function deleteAttachment(att: AttachmentMaterial) {
  try {
    await ElMessageBox.confirm(`确定删除「${att.name}」？`, '删除文件', { type: 'warning' })
    if (att.id) {
      await deleteAttachmentRecord(att.id)
    } else {
      await request.delete('/operator/upload/file', { data: { url: att.url } })
    }
    ElMessage.success('已删除')
    loadAttachments()
  } catch { /* cancel */ }
}

onMounted(() => { loadCategories(); loadAttachments() })
</script>

<style scoped lang="scss">
.attachment-page { padding: 20px; }
.page-header { margin-bottom: 20px;
  h2 { margin: 0 0 4px; } .page-desc { margin: 0; font-size: 13px; color: #909399; } }

.main-layout { display: flex; gap: 16px; height: calc(100vh - 180px); }

.category-panel {
  width: 200px; flex-shrink: 0; background: #fff; border-radius: 8px; border: 1px solid #ebeef5; overflow: auto;
  .category-header { padding: 12px 16px; border-bottom: 1px solid #ebeef5; display: flex; justify-content: space-between; align-items: center; font-weight: 600; font-size: 14px; }
  .category-item { padding: 10px 16px; cursor: pointer; font-size: 13px; display: flex; justify-content: space-between; align-items: center; transition: background 0.2s;
    &:hover { background: #f5f7fa; }
    &.active { background: #ecf5ff; color: #409eff; font-weight: 500; }
  }
}

.attachment-panel { flex: 1; display: flex; flex-direction: column; }
.attachment-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 16px; }
.toolbar-filters { display: flex; gap: 8px; }
.material-uploader { flex-shrink: 0; }

.attachment-grid {
  flex: 1; overflow: auto; display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr)); gap: 12px;
  align-content: start;
}

.attachment-card {
  border: 1px solid #ebeef5; border-radius: 8px; overflow: hidden; background: #fff; transition: box-shadow 0.2s;
  &:hover { box-shadow: 0 2px 12px rgba(0,0,0,0.08); }
  .card-preview { height: 120px; display: flex; align-items: center; justify-content: center; background: #f5f7fa;
    img { width: 100%; height: 100%; object-fit: cover; }
    video { width: 100%; height: 100%; object-fit: cover; }
    .file-icon { font-size: 40px; color: #909399; }
  }
  .card-info { padding: 8px; }
  .card-name { font-size: 12px; color: #303133; display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .card-meta { min-height: 22px; margin-top: 4px; display: flex; align-items: center; gap: 6px; font-size: 12px; color: #909399; }
  .card-actions { margin-top: 4px; display: flex; justify-content: flex-end; }
}

.empty-state { grid-column: 1 / -1; display: flex; align-items: center; justify-content: center; min-height: 300px; }
.pagination-wrap { padding: 16px 0; display: flex; justify-content: flex-end; }
</style>
