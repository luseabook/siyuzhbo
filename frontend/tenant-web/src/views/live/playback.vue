<template>
  <div class="playback-page">
    <!-- Page Header -->
    <div class="page-header">
      <h2>录播管理</h2>
      <p class="page-desc">管理直播间录播视频，设置可见性</p>
    </div>

    <!-- Statistics Cards -->
    <div class="stats-row">
      <div class="stat-card">
        <div class="stat-value">{{ statistics?.total_count || 0 }}</div>
        <div class="stat-label">总录播数</div>
      </div>
      <div class="stat-card">
        <div class="stat-value success">{{ statistics?.ready_count || 0 }}</div>
        <div class="stat-label">可播放</div>
      </div>
      <div class="stat-card">
        <div class="stat-value warning">{{ statistics?.processing_count || 0 }}</div>
        <div class="stat-label">处理中</div>
      </div>
      <div class="stat-card">
        <div class="stat-value danger">{{ statistics?.failed_count || 0 }}</div>
        <div class="stat-label">失败</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">{{ statistics?.total_views || 0 }}</div>
        <div class="stat-label">总观看</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">{{ formatTotalDuration(statistics?.total_duration) }}</div>
        <div class="stat-label">总时长</div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input
          v-model="filterKeyword"
          placeholder="搜索录播标题"
          clearable
          style="width: 200px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-select
          v-model="filterStatus"
          placeholder="录播状态"
          clearable
          style="width: 140px"
          @change="handleSearch"
        >
          <el-option label="处理中" value="processing" />
          <el-option label="就绪" value="ready" />
          <el-option label="失败" value="failed" />
        </el-select>
        <el-select
          v-model="filterVisibility"
          placeholder="可见性"
          clearable
          style="width: 140px"
          @change="handleSearch"
        >
          <el-option label="公开" value="public" />
          <el-option label="隐藏" value="hidden" />
          <el-option label="白名单" value="whitelist" />
        </el-select>
        <el-select
          v-model="filterRoomId"
          placeholder="选择直播间"
          clearable
          filterable
          style="width: 200px"
          @change="handleSearch"
        >
          <el-option
            v-for="room in roomList"
            :key="room.id"
            :label="room.name"
            :value="room.id"
          />
        </el-select>
        <el-button @click="handleReset">重置</el-button>
      </div>
      <div class="toolbar-right">
        <el-button @click="loadStatistics">
          <el-icon><Refresh /></el-icon>
          刷新统计
        </el-button>
      </div>
    </div>

    <!-- Playback Table -->
    <el-table
      v-loading="loading"
      :data="playbackList"
      border
      stripe
      style="width: 100%"
    >
      <el-table-column label="录播信息" min-width="280">
        <template #default="{ row }">
          <div class="playback-cell">
            <el-image
              :src="row.cover || defaultCover"
              fit="cover"
              class="playback-cover"
            >
              <template #error>
                <div class="cover-placeholder">
                  <el-icon><VideoCamera /></el-icon>
                </div>
              </template>
            </el-image>
            <div class="playback-info">
              <div class="playback-title">{{ row.title }}</div>
              <div class="playback-room">
                <el-icon><VideoCamera /></el-icon>
                {{ row.room_name || row.room_id }}
              </div>
              <div class="playback-meta">
                <span>时长: {{ formatDuration(row.duration) }}</span>
                <span v-if="row.file_size">大小: {{ formatFileSize(row.file_size) }}</span>
              </div>
            </div>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="状态" width="100" align="center">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)" size="small">
            {{ statusText(row.status) }}
          </el-tag>
        </template>
      </el-table-column>

      <el-table-column label="可见性" width="100" align="center">
        <template #default="{ row }">
          <el-tag :type="visibilityTagType(row.visibility)" size="small">
            {{ visibilityText(row.visibility) }}
          </el-tag>
        </template>
      </el-table-column>

      <el-table-column label="观看次数" width="100" align="center">
        <template #default="{ row }">
          {{ row.view_count }}
        </template>
      </el-table-column>

      <el-table-column label="直播时间" min-width="180">
        <template #default="{ row }">
          <div v-if="row.live_start_at" class="time-range">
            <div>{{ formatDate(row.live_start_at) }}</div>
            <div v-if="row.live_end_at" class="time-separator">至</div>
            <div v-if="row.live_end_at">{{ formatDate(row.live_end_at) }}</div>
          </div>
          <span v-else class="text-muted">-</span>
        </template>
      </el-table-column>

      <el-table-column label="创建时间" width="160" align="center">
        <template #default="{ row }">
          {{ formatDate(row.created_at) }}
        </template>
      </el-table-column>

      <el-table-column label="操作" width="200" align="center" fixed="right">
        <template #default="{ row }">
          <el-button
            type="primary"
            link
            :disabled="row.status !== 'ready'"
            @click="handlePreview(row)"
          >
            <el-icon><VideoPlay /></el-icon>
            预览
          </el-button>
          <el-button type="primary" link @click="handleEdit(row)">
            <el-icon><Edit /></el-icon>
            编辑
          </el-button>
          <el-dropdown trigger="click" @command="(cmd: string) => handleCommand(cmd, row)">
            <el-button type="primary" link>
              更多
              <el-icon class="el-icon--right"><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="public" :disabled="row.visibility === 'public'">
                  <el-icon><View /></el-icon>
                  设为公开
                </el-dropdown-item>
                <el-dropdown-item command="hidden" :disabled="row.visibility === 'hidden'">
                  <el-icon><Hide /></el-icon>
                  设为隐藏
                </el-dropdown-item>
                <el-dropdown-item command="delete" divided>
                  <el-icon><Delete /></el-icon>
                  删除
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <div class="pagination-wrapper">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="loadPlaybacks"
        @current-change="loadPlaybacks"
      />
    </div>

    <!-- Preview Dialog -->
    <PlaybackPreview
      v-model:visible="showPreviewDialog"
      :playback="currentPlayback"
    />

    <!-- Edit Dialog -->
    <el-dialog
      v-model="showEditDialog"
      title="编辑录播"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form
        ref="editFormRef"
        :model="editForm"
        :rules="editRules"
        label-width="80px"
      >
        <el-form-item label="标题" prop="title">
          <el-input v-model="editForm.title" placeholder="请输入录播标题" />
        </el-form-item>
        <el-form-item label="封面" prop="cover">
          <el-input v-model="editForm.cover" placeholder="请输入封面图片URL" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="editForm.description"
            type="textarea"
            :rows="3"
            placeholder="请输入录播描述"
          />
        </el-form-item>
        <el-form-item label="可见性" prop="visibility">
          <el-radio-group v-model="editForm.visibility">
            <el-radio value="public">公开</el-radio>
            <el-radio value="hidden">隐藏</el-radio>
            <el-radio value="whitelist">白名单</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditDialog = false">取消</el-button>
        <el-button type="primary" :loading="editLoading" @click="handleEditSubmit">
          保存
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  Search, Refresh, VideoCamera, VideoPlay, Edit, Delete,
  ArrowDown, View, Hide
} from '@element-plus/icons-vue'
import PlaybackPreview from '@/components/live/PlaybackPreview.vue'
import {
  getPlaybacks,
  getLiveRooms,
  updatePlayback,
  deletePlayback,
  setPlaybackVisibility,
  getPlaybackStatistics,
  type Playback,
  type PlaybackStatus,
  type PlaybackVisibility,
  type PlaybackStatistics,
  type LiveRoom,
} from '@/api/live'

// Default cover image
const defaultCover = 'data:image/svg+xml,%3Csvg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"%3E%3Crect fill="%23f0f0f0" width="100" height="100"/%3E%3Ctext x="50" y="55" text-anchor="middle" fill="%23999" font-size="14"%3E无封面%3C/text%3E%3C/svg%3E'

// State
const loading = ref(false)
const playbackList = ref<Playback[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)
const statistics = ref<PlaybackStatistics | null>(null)

// Filters
const filterKeyword = ref('')
const filterStatus = ref<PlaybackStatus | ''>('')
const filterVisibility = ref<PlaybackVisibility | ''>('')
const filterRoomId = ref('')
const roomList = ref<LiveRoom[]>([])

// Preview dialog
const showPreviewDialog = ref(false)
const currentPlayback = ref<Playback | null>(null)

// Edit dialog
const showEditDialog = ref(false)
const editLoading = ref(false)
const editFormRef = ref<FormInstance>()
const editForm = reactive({
  id: '',
  title: '',
  cover: '',
  description: '',
  visibility: 'public' as PlaybackVisibility,
})
const editRules: FormRules = {
  title: [{ required: true, message: '请输入录播标题', trigger: 'blur' }],
}

// Helper functions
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
    return `${hours}:${String(minutes).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
  }
  return `${minutes}:${String(secs).padStart(2, '0')}`
}

function formatTotalDuration(seconds?: number): string {
  if (!seconds) return '0'
  const hours = Math.floor(seconds / 3600)
  if (hours > 0) return `${hours}小时`
  const minutes = Math.floor(seconds / 60)
  return `${minutes}分钟`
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

// Load rooms
async function loadRooms() {
  try {
    const res = await getLiveRooms({ per_page: 100 })
    roomList.value = res.data || []
  } catch (err) {
    console.error('Failed to load rooms:', err)
  }
}

// Load statistics
async function loadStatistics() {
  try {
    statistics.value = await getPlaybackStatistics()
  } catch (err) {
    console.error('Failed to load statistics:', err)
  }
}

// Load playbacks
async function loadPlaybacks() {
  loading.value = true
  try {
    const res = await getPlaybacks({
      keyword: filterKeyword.value || undefined,
      status: filterStatus.value || undefined,
      visibility: filterVisibility.value || undefined,
      room_id: filterRoomId.value || undefined,
      page: currentPage.value,
      per_page: pageSize.value,
    })
    playbackList.value = res.data || []
    total.value = res.total
  } catch (err) {
    ElMessage.error('加载录播列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  currentPage.value = 1
  loadPlaybacks()
}

// Reset
function handleReset() {
  filterKeyword.value = ''
  filterStatus.value = ''
  filterVisibility.value = ''
  filterRoomId.value = ''
  currentPage.value = 1
  loadPlaybacks()
}

// Preview playback
function handlePreview(playback: Playback) {
  currentPlayback.value = playback
  showPreviewDialog.value = true
}

// Edit playback
function handleEdit(playback: Playback) {
  editForm.id = playback.id
  editForm.title = playback.title
  editForm.cover = playback.cover || ''
  editForm.description = playback.description || ''
  editForm.visibility = playback.visibility
  showEditDialog.value = true
}

// Submit edit
async function handleEditSubmit() {
  if (!editFormRef.value) return
  
  try {
    await editFormRef.value.validate()
    editLoading.value = true
    
    await updatePlayback(editForm.id, {
      title: editForm.title,
      cover: editForm.cover || undefined,
      description: editForm.description || undefined,
      visibility: editForm.visibility,
    })
    
    ElMessage.success('保存成功')
    showEditDialog.value = false
    loadPlaybacks()
    loadStatistics()
  } catch (err: unknown) {
    if (err !== false) {
      ElMessage.error('保存失败')
    }
  } finally {
    editLoading.value = false
  }
}

// Handle dropdown command
async function handleCommand(command: string, playback: Playback) {
  switch (command) {
    case 'public':
      await handleSetVisibility(playback, 'public')
      break
    case 'hidden':
      await handleSetVisibility(playback, 'hidden')
      break
    case 'delete':
      await handleDelete(playback)
      break
  }
}

// Set visibility
async function handleSetVisibility(playback: Playback, visibility: PlaybackVisibility) {
  const visibilityLabel = visibility === 'public' ? '公开' : '隐藏'
  try {
    await ElMessageBox.confirm(
      `确定要将录播"${playback.title}"设为${visibilityLabel}吗？`,
      '设置可见性',
      { type: 'info' }
    )
    await setPlaybackVisibility(playback.id, visibility)
    ElMessage.success('设置成功')
    loadPlaybacks()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('设置失败')
    }
  }
}

// Delete playback
async function handleDelete(playback: Playback) {
  try {
    await ElMessageBox.confirm(
      `确定要删除录播"${playback.title}"吗？删除后不可恢复。`,
      '删除录播',
      { type: 'warning' }
    )
    await deletePlayback(playback.id)
    ElMessage.success('删除成功')
    loadPlaybacks()
    loadStatistics()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// Initialize
onMounted(() => {
  loadRooms()
  loadStatistics()
  loadPlaybacks()
})
</script>

<style scoped>
.playback-page {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0 0 8px 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.page-desc {
  margin: 0;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.stats-row {
  display: flex;
  gap: 16px;
  margin-bottom: 20px;
}

.stat-card {
  flex: 1;
  padding: 16px 20px;
  background: var(--el-bg-color);
  border-radius: 8px;
  text-align: center;
  border: 1px solid var(--el-border-color-lighter);
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.stat-value.success {
  color: var(--el-color-success);
}

.stat-value.warning {
  color: var(--el-color-warning);
}

.stat-value.danger {
  color: var(--el-color-danger);
}

.stat-label {
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding: 16px;
  background: var(--el-bg-color);
  border-radius: 8px;
}

.toolbar-left {
  display: flex;
  gap: 12px;
  align-items: center;
}

.playback-cell {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}

.playback-cover {
  width: 80px;
  height: 60px;
  border-radius: 4px;
  flex-shrink: 0;
}

.cover-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-secondary);
}

.playback-info {
  flex: 1;
  min-width: 0;
}

.playback-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-bottom: 4px;
}

.playback-room {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-bottom: 4px;
}

.playback-meta {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.time-range {
  font-size: 13px;
  line-height: 1.6;
}

.time-separator {
  color: var(--el-text-color-secondary);
}

.text-muted {
  color: var(--el-text-color-secondary);
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
