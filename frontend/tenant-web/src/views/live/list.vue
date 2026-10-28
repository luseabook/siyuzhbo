<template>
  <div class="live-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>直播间列表</span>
          <div class="header-actions">
            <el-button @click="handleAnchorManage">
              <el-icon><User /></el-icon>
              主播管理
            </el-button>
            <el-button type="primary" @click="handleCreate">
              <el-icon><Plus /></el-icon>
              创建直播间
            </el-button>
          </div>
        </div>
      </template>

      <!-- 筛选区域 -->
      <div class="filter-area">
        <el-form :inline="true" :model="filterForm" class="filter-form">
          <el-form-item label="直播间名称">
            <el-input v-model="filterForm.name" placeholder="请输入名称" clearable @keyup.enter="handleSearch" />
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="filterForm.status" placeholder="全部状态" clearable style="width: 140px">
              <el-option label="未开始" value="pending" />
              <el-option label="直播中" value="live" />
              <el-option label="推流中" value="pushing" />
              <el-option label="已结束" value="ended" />
            </el-select>
          </el-form-item>
          <el-form-item label="类型">
            <el-select v-model="filterForm.type" placeholder="全部类型" clearable style="width: 140px">
              <el-option label="实时直播" value="video" />
              <el-option label="伪直播" value="playback" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">搜索</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 表格 -->
      <el-table :data="rooms" v-loading="loading" stripe>
        <el-table-column label="序号" width="70" align="center">
          <template #default="{ $index }">
            {{ (pagination.page - 1) * pagination.per_page + $index + 1 }}
          </template>
        </el-table-column>
        <el-table-column label="封面" width="120">
          <template #default="{ row }">
            <el-image
              v-if="row.cover"
              :src="row.cover"
              :preview-src-list="[row.cover]"
              preview-teleported
              fit="cover"
              class="room-cover"
            />
            <span v-else class="no-cover">暂无封面</span>
          </template>
        </el-table-column>
        <el-table-column prop="name" label="直播间名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="type" label="类型" width="100">
          <template #default="{ row }">
            <el-tag :type="row.type === 'video' ? 'primary' : 'warning'" size="small">
              {{ row.type === 'video' ? '实时直播' : '伪直播' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="140">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="display_mode" label="显示模式" width="100">
          <template #default="{ row }">
            {{ row.display_mode === 'vertical' ? '竖屏' : '横屏' }}
          </template>
        </el-table-column>
        <el-table-column prop="view_mode" label="观看模式" width="100">
          <template #default="{ row }">
            <el-tag :type="getViewModeType(row.view_mode)" size="small">
              {{ getViewModeLabel(row.view_mode) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="is_visible" label="可见性" width="80">
          <template #default="{ row }">
            <el-switch
              v-model="row.is_visible"
              @change="handleVisibilityChange(row)"
              :loading="row.visibilityLoading"
            />
          </template>
        </el-table-column>
        <el-table-column prop="use_rts" label="RTS" width="80">
          <template #default="{ row }">
            <el-tooltip :content="row.use_rts ? 'RTS超低延迟' : 'FLV普通模式'" placement="top">
              <el-switch
                v-model="row.use_rts"
                @change="handleRtsChange(row)"
                :loading="row.rtsLoading"
              />
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="420" fixed="right">
          <template #default="{ row }">
            <div class="action-buttons">
              <el-button size="small" type="primary" @click="goToScreen(row)">中控台</el-button>
              <el-button v-if="row.type === 'video' && row.status === 'pending'" size="small" type="success" @click="handleStartLive(row)">开始直播</el-button>
              <el-button v-if="row.type === 'video' && row.status !== 'ended'" size="small" type="info" @click="handlePushStream(row)">推流地址</el-button>
              <el-button v-if="row.status === 'live' || row.status === 'pushing'" size="small" type="warning" @click="handleEndLive(row)">结束直播</el-button>
              <el-button size="small" @click="handleShare(row)">分享</el-button>
              <el-dropdown trigger="click" @command="(cmd: string) => handleCommand(cmd, row)">
                <el-button size="small">
                  更多<el-icon class="el-icon--right"><ArrowDown /></el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="edit">编辑</el-dropdown-item>
                    <el-dropdown-item command="config">功能配置</el-dropdown-item>
                    <el-dropdown-item command="copy">复制直播间</el-dropdown-item>
                    <el-dropdown-item command="delete" divided>
                      <span style="color: #f56c6c">删除</span>
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-area">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- 创建/编辑弹窗 -->
    <LiveRoomForm
      v-model="formVisible"
      :room-id="currentRoomId"
      @success="handleFormSuccess"
    />

    <!-- 推流地址面板 -->
    <PushStreamPanel
      v-model="pushStreamVisible"
      :room-id="pushStreamRoomId"
    />

    <!-- 功能配置面板 -->
    <LiveRoomConfigPanel
      v-model="configPanelVisible"
      :room-id="configRoomId"
      @success="handleConfigSuccess"
    />

    <!-- 分享面板 -->
    <LiveRoomSharePanel
      v-model="shareVisible"
      :room-id="shareRoomId"
    />

    <!-- 主播管理弹窗 -->
    <AnchorManageDialog v-model="anchorDialogVisible" />

    <!-- 复制弹窗 -->
    <el-dialog v-model="copyDialogVisible" title="复制直播间" width="400px">
      <el-form :model="copyForm" label-width="100px">
        <el-form-item label="新直播间名称" required>
          <el-input v-model="copyForm.name" placeholder="请输入新直播间名称" />
        </el-form-item>
        <el-form-item label="计划开播时间">
          <el-date-picker
            v-model="copyForm.scheduled_at"
            type="datetime"
            placeholder="选择开播时间"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="copyDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCopyConfirm" :loading="copyLoading">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, ArrowDown, User } from '@element-plus/icons-vue'
import LiveRoomForm from '@/components/live/LiveRoomForm.vue'
import PushStreamPanel from '@/components/live/PushStreamPanel.vue'
import LiveRoomConfigPanel from '@/components/live/LiveRoomConfigPanel.vue'
import LiveRoomSharePanel from '@/components/live/LiveRoomSharePanel.vue'
import AnchorManageDialog from '@/components/live/AnchorManageDialog.vue'
import {
  type LiveRoom,
  type LiveRoomStatus,
  type LiveRoomViewMode,
  getLiveRooms,
  deleteLiveRoom,
  copyLiveRoom,
  startLive,
  endLive,
  setRoomVisibility,
  setRoomRts
} from '@/api/live'

const router = useRouter()

// Data
const rooms = ref<(LiveRoom & { visibilityLoading?: boolean; rtsLoading?: boolean })[]>([])
const loading = ref(false)
const formVisible = ref(false)
const currentRoomId = ref<string | undefined>(undefined)
const copyDialogVisible = ref(false)
const copyLoading = ref(false)
const copySourceId = ref('')
const pushStreamVisible = ref(false)
const pushStreamRoomId = ref('')
const configPanelVisible = ref(false)
const configRoomId = ref('')
const shareVisible = ref(false)
const shareRoomId = ref('')
const anchorDialogVisible = ref(false)

// Filter form
const filterForm = reactive({
  name: '',
  status: '' as LiveRoomStatus | '',
  type: '' as 'video' | 'playback' | ''
})

// Copy form
const copyForm = reactive({
  name: '',
  scheduled_at: ''
})

// Pagination
const pagination = reactive({
  page: 1,
  per_page: 20,
  total: 0
})

// Status helpers
function getStatusType(status: LiveRoomStatus): string {
  const map: Record<string, string> = {
    pending: 'info',
    live: 'success',
    pushing: 'warning',
    ended: 'danger'
  }
  return map[status] || 'info'
}

function getStatusLabel(status: LiveRoomStatus): string {
  const map: Record<string, string> = {
    pending: '未开始',
    live: '直播中',
    pushing: '推流中',
    ended: '已结束'
  }
  return map[status] || status
}

function getViewModeType(mode: LiveRoomViewMode): string {
  const map: Record<string, string> = {
    free: 'success',
    password: 'warning',
    whitelist: 'info'
  }
  return map[mode] || 'info'
}

function getViewModeLabel(mode: LiveRoomViewMode): string {
  const map: Record<string, string> = {
    free: '公开',
    password: '密码',
    whitelist: '白名单'
  }
  return map[mode] || mode
}

// Load data
async function loadRooms() {
  loading.value = true
  try {
    const res = await getLiveRooms({
      name: filterForm.name || undefined,
      status: filterForm.status || undefined,
      type: filterForm.type || undefined,
      page: pagination.page,
      per_page: pagination.per_page
    })
    rooms.value = res.data || []
    pagination.total = res.total || 0
  } catch (error) {
    ElMessage.error('加载直播间列表失败')
    console.error('Failed to load rooms:', error)
  } finally {
    loading.value = false
  }
}

// Handlers
function handleCreate() {
  currentRoomId.value = undefined
  formVisible.value = true
}

function handleAnchorManage() {
  anchorDialogVisible.value = true
}

function handleEdit(row: LiveRoom) {
  currentRoomId.value = row.id
  formVisible.value = true
}

function goToScreen(row: LiveRoom) {
  const target = router.resolve({
    name: 'LiveScreen',
    params: { roomId: row.id },
  })

  window.open(target.href, '_blank')
}

function handleFormSuccess() {
  loadRooms()
}

function handleSearch() {
  pagination.page = 1
  loadRooms()
}

function handleReset() {
  filterForm.name = ''
  filterForm.status = ''
  filterForm.type = ''
  pagination.page = 1
  loadRooms()
}

function handleSizeChange() {
  pagination.page = 1
  loadRooms()
}

function handlePageChange() {
  loadRooms()
}


async function handleVisibilityChange(row: LiveRoom & { visibilityLoading?: boolean }) {
  row.visibilityLoading = true
  try {
    await setRoomVisibility(row.id, row.is_visible)
    ElMessage.success(row.is_visible ? '直播间已设为可见' : '直播间已设为不可见')
  } catch (error) {
    row.is_visible = !row.is_visible // Revert on error
    ElMessage.error('更新可见性失败')
    console.error('Failed to update visibility:', error)
  } finally {
    row.visibilityLoading = false
  }
}

async function handleRtsChange(row: LiveRoom & { rtsLoading?: boolean }) {
  row.rtsLoading = true
  try {
    await setRoomRts(row.id, row.use_rts)
    ElMessage.success(row.use_rts ? '已开启RTS超低延迟' : '已切换为FLV普通模式')
  } catch (error) {
    row.use_rts = !row.use_rts // Revert on error
    ElMessage.error('更新RTS设置失败')
    console.error('Failed to update RTS:', error)
  } finally {
    row.rtsLoading = false
  }
}

async function handleCommand(command: string, row: LiveRoom) {
  switch (command) {
    case 'edit':
      handleEdit(row)
      break
    case 'config':
      handleConfig(row)
      break
    case 'copy':
      handleCopy(row)
      break
    case 'delete':
      await handleDelete(row)
      break
  }
}

function handleShare(row: LiveRoom) {
  shareRoomId.value = row.id
  shareVisible.value = true
}

function handlePushStream(row: LiveRoom) {
  pushStreamRoomId.value = row.id
  pushStreamVisible.value = true
}

function handleConfig(row: LiveRoom) {
  configRoomId.value = row.id
  configPanelVisible.value = true
}

function handleConfigSuccess() {
  // Optionally reload rooms to reflect any changes
  loadRooms()
}

async function handleStartLive(row: LiveRoom) {
  try {
    await ElMessageBox.confirm('确定要开始直播吗？开播后用户即可在小程序看到该直播间。', '提示', {
      confirmButtonText: '开始直播',
      cancelButtonText: '取消',
      type: 'info'
    })
    await startLive(row.id)
    ElMessage.success('直播已开始')
    loadRooms()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('开始直播失败')
      console.error('Failed to start live:', error)
    }
  }
}

async function handleEndLive(row: LiveRoom) {
  try {
    await ElMessageBox.confirm('确定要结束直播吗？这将强制断开推流连接，结束后无法恢复。', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await endLive(row.id)
    ElMessage.success('直播已结束，推流已断开')
    loadRooms()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('结束直播失败')
      console.error('Failed to end live:', error)
    }
  }
}

function handleCopy(row: LiveRoom) {
  copySourceId.value = row.id
  copyForm.name = `${row.name} - 副本`
  copyForm.scheduled_at = ''
  copyDialogVisible.value = true
}

async function handleCopyConfirm() {
  if (!copyForm.name.trim()) {
    ElMessage.warning('请输入新直播间名称')
    return
  }
  
  copyLoading.value = true
  try {
    await copyLiveRoom(copySourceId.value, {
      name: copyForm.name,
      scheduled_at: copyForm.scheduled_at || undefined
    })
    ElMessage.success('直播间复制成功')
    copyDialogVisible.value = false
    loadRooms()
  } catch (error) {
    ElMessage.error('复制直播间失败')
    console.error('Failed to copy room:', error)
  } finally {
    copyLoading.value = false
  }
}

async function handleDelete(row: LiveRoom) {
  if (row.status === 'live' || row.status === 'pushing') {
    ElMessage.warning('直播中的直播间无法删除')
    return
  }
  
  try {
    await ElMessageBox.confirm(`确定要删除直播间"${row.name}"吗？删除后无法恢复。`, '删除确认', {
      confirmButtonText: '确定删除',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await deleteLiveRoom(row.id)
    ElMessage.success('直播间已删除')
    loadRooms()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除直播间失败')
      console.error('Failed to delete room:', error)
    }
  }
}

// Initialize
let pollTimer: ReturnType<typeof setInterval> | null = null

onMounted(() => {
  loadRooms()
  // 每10秒自动刷新直播间状态
  pollTimer = setInterval(() => {
    loadRooms()
  }, 10000)
})

onUnmounted(() => {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
})
</script>


<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.filter-area {
  margin-bottom: 20px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.room-cover {
  width: 80px;
  height: 45px;
  border-radius: 4px;
}

.no-cover {
  color: #909399;
  font-size: 12px;
}

.pagination-area {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.action-buttons {
  display: flex;
  flex-wrap: nowrap;
  gap: 4px;
  align-items: center;
}

.action-buttons .el-button {
  margin: 0;
}

:deep(.el-dropdown) {
  margin-left: 0;
}
</style>
