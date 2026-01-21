<template>
  <div class="anchor-page">
    <!-- Page Header -->
    <div class="page-header">
      <h2>主播管理</h2>
      <p class="page-desc">管理直播主播信息，查看主播直播记录</p>
    </div>

    <!-- Toolbar -->
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索主播名称/电话"
          clearable
          style="width: 240px"
          @keyup.enter="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button type="primary" @click="handleSearch">搜索</el-button>
        <el-button @click="handleReset">重置</el-button>
      </div>
      <div class="toolbar-right">
        <el-button type="primary" @click="handleCreate">
          <el-icon><Plus /></el-icon>
          添加主播
        </el-button>
      </div>
    </div>

    <!-- Anchor Table -->
    <el-table
      v-loading="loading"
      :data="anchorList"
      border
      stripe
      style="width: 100%"
    >
      <el-table-column label="主播信息" min-width="220">
        <template #default="{ row }">
          <div class="anchor-cell">
            <el-avatar :src="row.avatar" :size="48">
              <el-icon><User /></el-icon>
            </el-avatar>
            <div class="anchor-info">
              <div class="anchor-name">{{ row.name }}</div>
              <div class="anchor-phone" v-if="row.phone">{{ row.phone }}</div>
            </div>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="简介" min-width="200">
        <template #default="{ row }">
          <span v-if="row.description" class="description-text">
            {{ row.description.length > 50 ? row.description.slice(0, 50) + '...' : row.description }}
          </span>
          <span v-else class="no-content">暂无简介</span>
        </template>
      </el-table-column>

      <el-table-column label="直播场次" width="100" align="center">
        <template #default="{ row }">
          <el-tag type="info">{{ row.live_count || 0 }} 场</el-tag>
        </template>
      </el-table-column>

      <el-table-column label="累计观看" width="120" align="center">
        <template #default="{ row }">
          <span>{{ formatNumber(row.total_views || 0) }}</span>
        </template>
      </el-table-column>

      <el-table-column label="状态" width="100" align="center">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'danger'">
            {{ row.status === 'active' ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>

      <el-table-column label="创建时间" width="180" align="center">
        <template #default="{ row }">
          {{ formatDate(row.created_at) }}
        </template>
      </el-table-column>

      <el-table-column label="操作" width="200" align="center" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleEdit(row)">
            <el-icon><Edit /></el-icon>
            编辑
          </el-button>
          <el-button type="primary" link @click="handleViewRooms(row)">
            <el-icon><VideoCamera /></el-icon>
            直播记录
          </el-button>
          <el-button type="danger" link @click="handleDelete(row)">
            <el-icon><Delete /></el-icon>
            删除
          </el-button>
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
        @size-change="loadAnchors"
        @current-change="loadAnchors"
      />
    </div>

    <!-- Create/Edit Anchor Dialog -->
    <AnchorForm
      v-model:visible="showFormDialog"
      :anchor="currentAnchor"
      @success="handleFormSuccess"
    />

    <!-- Live Rooms Dialog -->
    <el-dialog
      v-model="showRoomsDialog"
      title="直播记录"
      width="700px"
      :close-on-click-modal="true"
    >
      <div v-if="currentAnchor" class="rooms-dialog">
        <div class="dialog-header">
          <el-avatar :src="currentAnchor.avatar" :size="40">
            <el-icon><User /></el-icon>
          </el-avatar>
          <span class="dialog-name">{{ currentAnchor.name }}</span>
          <span class="dialog-count">共 {{ liveRooms.length }} 场直播</span>
        </div>

        <el-table
          v-loading="roomsLoading"
          :data="liveRooms"
          border
          stripe
          max-height="400"
        >
          <el-table-column label="直播间名称" prop="name" min-width="180" />
          <el-table-column label="状态" width="100" align="center">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)">
                {{ getStatusText(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="观看人数" width="100" align="center">
            <template #default="{ row }">
              {{ formatNumber(row.view_count || 0) }}
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="180" align="center">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
        </el-table>

        <div v-if="liveRooms.length === 0 && !roomsLoading" class="empty-rooms">
          <el-empty description="暂无直播记录" />
        </div>
      </div>

      <template #footer>
        <el-button @click="showRoomsDialog = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>


<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, User, Edit, Delete, VideoCamera } from '@element-plus/icons-vue'
import AnchorForm from '@/components/live/AnchorForm.vue'
import {
  getAnchorList,
  getAnchorLiveRooms,
  deleteAnchor,
  type Anchor,
  type AnchorLiveRoom,
} from '@/api/live'


// State
const loading = ref(false)
const anchorList = ref<Anchor[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)
const searchKeyword = ref('')

// Dialog state
const showFormDialog = ref(false)
const currentAnchor = ref<Anchor | null>(null)

// Live rooms dialog state
const showRoomsDialog = ref(false)
const roomsLoading = ref(false)
const liveRooms = ref<AnchorLiveRoom[]>([])

// Format number
function formatNumber(num: number): string {
  if (num >= 10000) {
    return (num / 10000).toFixed(1) + '万'
  }
  return num.toString()
}

// Format date
function formatDate(dateStr: string): string {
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

// Status helpers
function getStatusType(status: string): '' | 'success' | 'warning' | 'info' | 'danger' {
  switch (status) {
    case 'live':
    case 'pushing':
      return 'success'
    case 'pending':
      return 'warning'
    case 'ended':
      return 'info'
    default:
      return ''
  }
}

function getStatusText(status: string): string {
  switch (status) {
    case 'live':
    case 'pushing':
      return '直播中'
    case 'pending':
      return '未开始'
    case 'ended':
      return '已结束'
    default:
      return status
  }
}

// Load anchors
async function loadAnchors() {
  loading.value = true
  try {
    const res = await getAnchorList({
      keyword: searchKeyword.value || undefined,
      page: currentPage.value,
      page_size: pageSize.value,
    })
    anchorList.value = res.list || []
    total.value = res.total
  } catch (err) {
    ElMessage.error('加载主播列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  currentPage.value = 1
  loadAnchors()
}

// Reset
function handleReset() {
  searchKeyword.value = ''
  currentPage.value = 1
  loadAnchors()
}

// Create anchor
function handleCreate() {
  currentAnchor.value = null
  showFormDialog.value = true
}

// Edit anchor
function handleEdit(anchor: Anchor) {
  currentAnchor.value = anchor
  showFormDialog.value = true
}

// Form success callback
function handleFormSuccess() {
  loadAnchors()
}


// View live rooms
async function handleViewRooms(anchor: Anchor) {
  currentAnchor.value = anchor
  showRoomsDialog.value = true
  roomsLoading.value = true
  liveRooms.value = []

  try {
    const rooms = await getAnchorLiveRooms(anchor.id)
    liveRooms.value = rooms || []
  } catch (err) {
    ElMessage.error('加载直播记录失败')
  } finally {
    roomsLoading.value = false
  }
}

// Delete anchor
async function handleDelete(anchor: Anchor) {
  try {
    await ElMessageBox.confirm(
      `确定要删除主播"${anchor.name}"吗？删除后不可恢复。`,
      '删除主播',
      { type: 'warning' }
    )

    await deleteAnchor(anchor.id)
    ElMessage.success('删除成功')
    loadAnchors()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      const errorMessage = err instanceof Error ? err.message : '删除失败'
      ElMessage.error(errorMessage)
    }
  }
}

// Initialize
onMounted(() => {
  loadAnchors()
})
</script>


<style scoped>
.anchor-page {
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

.anchor-cell {
  display: flex;
  align-items: center;
  gap: 12px;
}

.anchor-info {
  flex: 1;
  min-width: 0;
}

.anchor-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.anchor-phone {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.description-text {
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.no-content {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

/* Live Rooms Dialog */
.rooms-dialog {
  padding: 0 10px;
}

.dialog-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.dialog-name {
  font-size: 16px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.dialog-count {
  margin-left: auto;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.empty-rooms {
  padding: 40px 0;
}
</style>
