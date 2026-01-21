<template>
  <el-dialog
    v-model="visible"
    title="主播管理"
    width="900px"
    :close-on-click-modal="false"
    destroy-on-close
  >
    <!-- Toolbar -->
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索主播名称/电话"
          clearable
          style="width: 200px"
          size="default"
          @keyup.enter="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button @click="handleSearch">搜索</el-button>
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
      max-height="400"
    >
      <el-table-column label="主播信息" min-width="180">
        <template #default="{ row }">
          <div class="anchor-cell">
            <el-avatar :src="row.avatar" :size="36">
              <el-icon><User /></el-icon>
            </el-avatar>
            <div class="anchor-info">
              <div class="anchor-name">{{ row.name }}</div>
              <div class="anchor-phone" v-if="row.phone">{{ row.phone }}</div>
            </div>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="直播场次" width="90" align="center">
        <template #default="{ row }">
          <el-tag type="info" size="small">{{ row.live_count || 0 }} 场</el-tag>
        </template>
      </el-table-column>

      <el-table-column label="状态" width="80" align="center">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'danger'" size="small">
            {{ row.status === 'active' ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>

      <el-table-column label="操作" width="180" align="center">
        <template #default="{ row }">
          <el-button type="primary" link size="small" @click="handleEdit(row)">编辑</el-button>
          <el-button type="primary" link size="small" @click="handleViewRooms(row)">直播记录</el-button>
          <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <div class="pagination-wrapper">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        small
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
      width="600px"
      append-to-body
    >
      <div v-if="currentAnchor" class="rooms-dialog">
        <div class="dialog-header">
          <el-avatar :src="currentAnchor.avatar" :size="32">
            <el-icon><User /></el-icon>
          </el-avatar>
          <span class="dialog-name">{{ currentAnchor.name }}</span>
          <span class="dialog-count">共 {{ liveRooms.length }} 场</span>
        </div>

        <el-table
          v-loading="roomsLoading"
          :data="liveRooms"
          border
          stripe
          max-height="300"
        >
          <el-table-column label="直播间名称" prop="name" min-width="150" />
          <el-table-column label="状态" width="80" align="center">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)" size="small">
                {{ getStatusText(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="150" align="center">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
        </el-table>

        <el-empty v-if="liveRooms.length === 0 && !roomsLoading" description="暂无直播记录" :image-size="60" />
      </div>
    </el-dialog>

    <template #footer>
      <el-button @click="visible = false">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, User } from '@element-plus/icons-vue'
import AnchorForm from '@/components/live/AnchorForm.vue'
import {
  getAnchorList,
  getAnchorLiveRooms,
  deleteAnchor,
  type Anchor,
  type AnchorLiveRoom,
} from '@/api/live'

const visible = defineModel<boolean>({ default: false })

// State
const loading = ref(false)
const anchorList = ref<Anchor[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const searchKeyword = ref('')

// Dialog state
const showFormDialog = ref(false)
const currentAnchor = ref<Anchor | null>(null)

// Live rooms dialog state
const showRoomsDialog = ref(false)
const roomsLoading = ref(false)
const liveRooms = ref<AnchorLiveRoom[]>([])

// Format date
function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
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
      `确定要删除主播"${anchor.name}"吗？`,
      '删除主播',
      { type: 'warning' }
    )

    await deleteAnchor(anchor.id)
    ElMessage.success('删除成功')
    loadAnchors()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// Watch visible to load data
watch(visible, (val) => {
  if (val) {
    searchKeyword.value = ''
    currentPage.value = 1
    loadAnchors()
  }
})
</script>

<style scoped>
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.toolbar-left {
  display: flex;
  gap: 8px;
  align-items: center;
}

.anchor-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.anchor-info {
  flex: 1;
  min-width: 0;
}

.anchor-name {
  font-size: 13px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.anchor-phone {
  margin-top: 2px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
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
  gap: 10px;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.dialog-name {
  font-size: 14px;
  font-weight: 500;
}

.dialog-count {
  margin-left: auto;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}
</style>
