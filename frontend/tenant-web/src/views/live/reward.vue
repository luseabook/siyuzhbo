<template>
  <div class="watch-reward-page">
    <!-- Page Header -->
    <div class="page-header">
      <h2>观看奖励管理</h2>
      <p class="page-desc">配置直播间观看奖励规则，激励用户观看直播</p>
    </div>

    <!-- Toolbar -->
    <div class="toolbar">
      <div class="toolbar-left">
        <el-select
          v-model="filterStatus"
          placeholder="奖励状态"
          clearable
          style="width: 140px"
          @change="handleSearch"
        >
          <el-option label="草稿" value="draft" />
          <el-option label="进行中" value="active" />
          <el-option label="已暂停" value="paused" />
          <el-option label="已结束" value="ended" />
        </el-select>
        <el-select
          v-model="filterType"
          placeholder="奖励类型"
          clearable
          style="width: 140px"
          @change="handleSearch"
        >
          <el-option label="现金红包" value="cash" />
          <el-option label="积分" value="points" />
          <el-option label="优惠券" value="coupon" />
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
        <el-button @click="handleOpenRedPacketConfig">
          <el-icon><Setting /></el-icon>
          红包配置
        </el-button>
        <el-button type="primary" @click="handleCreate">
          <el-icon><Plus /></el-icon>
          创建奖励
        </el-button>
      </div>
    </div>

    <!-- Reward Table -->
    <el-table
      v-loading="loading"
      :data="rewardList"
      border
      stripe
      style="width: 100%"
    >
      <el-table-column label="奖励名称" min-width="180">
        <template #default="{ row }">
          <div class="reward-name">
            <el-tag :type="typeTagType(row.type)" size="small">
              {{ typeText(row.type) }}
            </el-tag>
            <span>{{ row.name }}</span>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="关联直播间" min-width="150">
        <template #default="{ row }">
          {{ getRoomName(row.room_id) }}
        </template>
      </el-table-column>

      <el-table-column label="状态" width="100" align="center">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)" size="small">
            {{ statusText(row.status) }}
          </el-tag>
        </template>
      </el-table-column>

      <el-table-column label="活动时间" min-width="200">
        <template #default="{ row }">
          <div class="time-range">
            <div>{{ formatDate(row.start_time) }}</div>
            <div class="time-separator">至</div>
            <div>{{ formatDate(row.end_time) }}</div>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="观看时长" width="100" align="center">
        <template #default="{ row }">
          {{ formatDuration(row.watch_duration) }}
        </template>
      </el-table-column>

      <el-table-column label="预算/已用" width="140" align="center">
        <template #default="{ row }">
          <div class="budget-info">
            <span class="used">{{ row.used_budget }}</span>
            <span class="separator">/</span>
            <span class="total">{{ row.total_budget }}</span>
          </div>
          <el-progress
            :percentage="getBudgetPercentage(row)"
            :stroke-width="4"
            :show-text="false"
            :status="getBudgetStatus(row)"
          />
        </template>
      </el-table-column>

      <el-table-column label="参与人数" width="100" align="center">
        <template #default="{ row }">
          <span>{{ row.participants }}</span>
          <span v-if="row.max_participants > 0" class="max-count">
            /{{ row.max_participants }}
          </span>
        </template>
      </el-table-column>

      <el-table-column label="创建时间" width="160" align="center">
        <template #default="{ row }">
          {{ formatDate(row.created_at) }}
        </template>
      </el-table-column>

      <el-table-column label="操作" width="220" align="center" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleViewRecords(row)">
            <el-icon><Document /></el-icon>
            记录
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
                <el-dropdown-item
                  v-if="row.status === 'draft' || row.status === 'paused'"
                  command="activate"
                >
                  <el-icon><VideoPlay /></el-icon>
                  启动
                </el-dropdown-item>
                <el-dropdown-item
                  v-if="row.status === 'active'"
                  command="pause"
                >
                  <el-icon><VideoPause /></el-icon>
                  暂停
                </el-dropdown-item>
                <el-dropdown-item
                  v-if="row.status !== 'ended'"
                  command="end"
                >
                  <el-icon><CircleClose /></el-icon>
                  结束
                </el-dropdown-item>
                <el-dropdown-item
                  v-if="row.status !== 'active'"
                  command="delete"
                  divided
                >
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
        @size-change="loadRewards"
        @current-change="loadRewards"
      />
    </div>

    <!-- Create/Edit Dialog -->
    <WatchRewardForm
      v-model:visible="showFormDialog"
      :reward="currentReward"
      @success="handleFormSuccess"
    />

    <!-- Red Packet Config Dialog -->
    <WatchRewardRedPacketConfig
      v-model:visible="showRedPacketConfigDialog"
      :room-id="selectedRoomIdForConfig"
      @success="handleRedPacketConfigSuccess"
    />

    <!-- Records Dialog -->
    <el-dialog
      v-model="showRecordsDialog"
      title="领取记录"
      width="900px"
      :close-on-click-modal="false"
    >
      <div v-if="currentReward" class="records-header">
        <div class="reward-info">
          <span class="reward-title">{{ currentReward.name }}</span>
          <el-tag :type="statusTagType(currentReward.status)" size="small">
            {{ statusText(currentReward.status) }}
          </el-tag>
        </div>
        <div class="stats-cards">
          <div class="stat-card">
            <div class="stat-value">{{ statistics?.participants || 0 }}</div>
            <div class="stat-label">参与人数</div>
          </div>
          <div class="stat-card">
            <div class="stat-value">{{ statistics?.eligible_count || 0 }}</div>
            <div class="stat-label">已达标</div>
          </div>
          <div class="stat-card">
            <div class="stat-value">{{ statistics?.claimed_count || 0 }}</div>
            <div class="stat-label">已领取</div>
          </div>
          <div class="stat-card">
            <div class="stat-value">{{ statistics?.total_claimed || 0 }}</div>
            <div class="stat-label">发放金额</div>
          </div>
        </div>
      </div>

      <!-- Records Filter -->
      <div class="records-filter">
        <el-select
          v-model="recordsFilterStatus"
          placeholder="领取状态"
          clearable
          style="width: 140px"
          @change="loadRecords"
        >
          <el-option label="待达标" value="pending" />
          <el-option label="已达标" value="eligible" />
          <el-option label="已领取" value="claimed" />
          <el-option label="已过期" value="expired" />
        </el-select>
      </div>

      <!-- Records Table -->
      <el-table
        v-loading="recordsLoading"
        :data="recordsList"
        border
        stripe
        max-height="400"
      >
        <el-table-column label="用户" min-width="180">
          <template #default="{ row }">
            <div class="user-cell">
              <el-avatar :src="row.member_avatar" :size="32">
                <el-icon><User /></el-icon>
              </el-avatar>
              <div class="user-info">
                <div class="user-name">{{ row.member_name || '未知用户' }}</div>
                <div class="user-level">{{ row.member_level || '-' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="观看时长" width="120" align="center">
          <template #default="{ row }">
            {{ formatDuration(row.watch_duration) }}
          </template>
        </el-table-column>

        <el-table-column label="奖励金额" width="100" align="center">
          <template #default="{ row }">
            <span class="amount">{{ row.amount }}</span>
          </template>
        </el-table-column>

        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="recordStatusTagType(row.status)" size="small">
              {{ recordStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="参与时间" width="160" align="center">
          <template #default="{ row }">
            {{ formatDate(row.joined_at) }}
          </template>
        </el-table-column>

        <el-table-column label="领取时间" width="160" align="center">
          <template #default="{ row }">
            {{ row.claimed_at ? formatDate(row.claimed_at) : '-' }}
          </template>
        </el-table-column>
      </el-table>

      <!-- Records Pagination -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="recordsPage"
          v-model:page-size="recordsPageSize"
          :total="recordsTotal"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          @size-change="loadRecords"
          @current-change="loadRecords"
        />
      </div>
    </el-dialog>
  </div>
</template>


<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, Edit, Delete, Document, ArrowDown,
  VideoPlay, VideoPause, CircleClose, User, Setting
} from '@element-plus/icons-vue'
import WatchRewardForm from '@/components/live/WatchRewardForm.vue'
import WatchRewardRedPacketConfig from '@/components/live/WatchRewardRedPacketConfig.vue'
import {
  getWatchRewards,
  getLiveRooms,
  activateWatchReward,
  pauseWatchReward,
  endWatchReward,
  deleteWatchReward,
  getWatchRewardStatistics,
  getWatchRewardRecords,
  type WatchReward,
  type WatchRewardStatus,
  type WatchRewardType,
  type WatchRewardStatistics,
  type WatchRewardRecord,
  type LiveRoom,
} from '@/api/live'

// State
const loading = ref(false)
const rewardList = ref<WatchReward[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)

// Filters
const filterStatus = ref<WatchRewardStatus | ''>('')
const filterType = ref<WatchRewardType | ''>('')
const filterRoomId = ref('')
const roomList = ref<LiveRoom[]>([])

// Dialog state
const showFormDialog = ref(false)
const currentReward = ref<WatchReward | null>(null)

// Red Packet Config dialog state
const showRedPacketConfigDialog = ref(false)
const selectedRoomIdForConfig = ref('')

// Records dialog state
const showRecordsDialog = ref(false)
const recordsLoading = ref(false)
const recordsList = ref<WatchRewardRecord[]>([])
const recordsTotal = ref(0)
const recordsPage = ref(1)
const recordsPageSize = ref(10)
const recordsFilterStatus = ref('')
const statistics = ref<WatchRewardStatistics | null>(null)

// Helper functions
function statusText(status: WatchRewardStatus): string {
  const map: Record<WatchRewardStatus, string> = {
    draft: '草稿',
    active: '进行中',
    paused: '已暂停',
    ended: '已结束',
  }
  return map[status] || status
}

function statusTagType(status: WatchRewardStatus): '' | 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<WatchRewardStatus, '' | 'success' | 'warning' | 'info' | 'danger'> = {
    draft: 'info',
    active: 'success',
    paused: 'warning',
    ended: '',
  }
  return map[status] || 'info'
}

function typeText(type: WatchRewardType): string {
  const map: Record<WatchRewardType, string> = {
    cash: '现金',
    points: '积分',
    coupon: '优惠券',
  }
  return map[type] || type
}

function typeTagType(type: WatchRewardType): '' | 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<WatchRewardType, '' | 'success' | 'warning' | 'info' | 'danger'> = {
    cash: 'danger',
    points: 'warning',
    coupon: 'success',
  }
  return map[type] || 'info'
}

function recordStatusText(status: string): string {
  const map: Record<string, string> = {
    pending: '待达标',
    eligible: '已达标',
    claimed: '已领取',
    expired: '已过期',
  }
  return map[status] || status
}

function recordStatusTagType(status: string): '' | 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<string, '' | 'success' | 'warning' | 'info' | 'danger'> = {
    pending: 'info',
    eligible: 'warning',
    claimed: 'success',
    expired: '',
  }
  return map[status] || 'info'
}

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

function formatDuration(seconds: number): string {
  if (seconds < 60) return `${seconds}秒`
  const minutes = Math.floor(seconds / 60)
  const remainingSeconds = seconds % 60
  if (remainingSeconds === 0) return `${minutes}分钟`
  return `${minutes}分${remainingSeconds}秒`
}

function getBudgetPercentage(reward: WatchReward): number {
  if (reward.total_budget <= 0) return 0
  return Math.min(100, (reward.used_budget / reward.total_budget) * 100)
}

function getBudgetStatus(reward: WatchReward): '' | 'success' | 'warning' | 'exception' {
  const percentage = getBudgetPercentage(reward)
  if (percentage >= 100) return 'exception'
  if (percentage >= 80) return 'warning'
  return 'success'
}

function getRoomName(roomId: string): string {
  const room = roomList.value.find(r => r.id === roomId)
  return room?.name || roomId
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

// Load rewards
async function loadRewards() {
  loading.value = true
  try {
    const res = await getWatchRewards({
      status: filterStatus.value || undefined,
      type: filterType.value || undefined,
      room_id: filterRoomId.value || undefined,
      page: currentPage.value,
      per_page: pageSize.value,
    })
    rewardList.value = res.data || []
    total.value = res.total
  } catch (err) {
    ElMessage.error('加载奖励列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  currentPage.value = 1
  loadRewards()
}

// Reset
function handleReset() {
  filterStatus.value = ''
  filterType.value = ''
  filterRoomId.value = ''
  currentPage.value = 1
  loadRewards()
}

// Create reward
function handleCreate() {
  currentReward.value = null
  showFormDialog.value = true
}

// Edit reward
function handleEdit(reward: WatchReward) {
  currentReward.value = reward
  showFormDialog.value = true
}

// Form success callback
function handleFormSuccess() {
  loadRewards()
}

// Open red packet config dialog
function handleOpenRedPacketConfig() {
  if (!filterRoomId.value) {
    // If no room is selected, show a dialog to select one
    ElMessageBox.confirm(
      '请先选择一个直播间来配置观看奖励红包',
      '提示',
      {
        confirmButtonText: '确定',
        showCancelButton: false,
        type: 'info',
      }
    )
    return
  }
  selectedRoomIdForConfig.value = filterRoomId.value
  showRedPacketConfigDialog.value = true
}

// Red packet config success callback
function handleRedPacketConfigSuccess() {
  ElMessage.success('红包配置已更新')
}

// View records
async function handleViewRecords(reward: WatchReward) {
  currentReward.value = reward
  recordsPage.value = 1
  recordsFilterStatus.value = ''
  showRecordsDialog.value = true
  
  // Load statistics and records
  await Promise.all([loadStatistics(reward.id), loadRecords()])
}

// Load statistics
async function loadStatistics(rewardId: string) {
  try {
    statistics.value = await getWatchRewardStatistics(rewardId)
  } catch (err) {
    console.error('Failed to load statistics:', err)
  }
}

// Load records
async function loadRecords() {
  if (!currentReward.value) return
  
  recordsLoading.value = true
  try {
    const res = await getWatchRewardRecords(currentReward.value.id, {
      status: recordsFilterStatus.value || undefined,
      page: recordsPage.value,
      per_page: recordsPageSize.value,
    })
    recordsList.value = res.data || []
    recordsTotal.value = res.total
  } catch (err) {
    ElMessage.error('加载记录失败')
  } finally {
    recordsLoading.value = false
  }
}

// Handle dropdown command
async function handleCommand(command: string, reward: WatchReward) {
  switch (command) {
    case 'activate':
      await handleActivate(reward)
      break
    case 'pause':
      await handlePause(reward)
      break
    case 'end':
      await handleEnd(reward)
      break
    case 'delete':
      await handleDelete(reward)
      break
  }
}

// Activate reward
async function handleActivate(reward: WatchReward) {
  try {
    await ElMessageBox.confirm(
      `确定要启动奖励"${reward.name}"吗？`,
      '启动奖励',
      { type: 'info' }
    )
    await activateWatchReward(reward.id)
    ElMessage.success('启动成功')
    loadRewards()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('启动失败')
    }
  }
}

// Pause reward
async function handlePause(reward: WatchReward) {
  try {
    await ElMessageBox.confirm(
      `确定要暂停奖励"${reward.name}"吗？`,
      '暂停奖励',
      { type: 'warning' }
    )
    await pauseWatchReward(reward.id)
    ElMessage.success('暂停成功')
    loadRewards()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('暂停失败')
    }
  }
}

// End reward
async function handleEnd(reward: WatchReward) {
  try {
    await ElMessageBox.confirm(
      `确定要结束奖励"${reward.name}"吗？结束后不可恢复。`,
      '结束奖励',
      { type: 'warning' }
    )
    await endWatchReward(reward.id)
    ElMessage.success('已结束')
    loadRewards()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('操作失败')
    }
  }
}

// Delete reward
async function handleDelete(reward: WatchReward) {
  try {
    await ElMessageBox.confirm(
      `确定要删除奖励"${reward.name}"吗？删除后不可恢复。`,
      '删除奖励',
      { type: 'warning' }
    )
    await deleteWatchReward(reward.id)
    ElMessage.success('删除成功')
    loadRewards()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// Initialize
onMounted(() => {
  loadRooms()
  loadRewards()
})
</script>

<style scoped>
.watch-reward-page {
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

.reward-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.time-range {
  font-size: 13px;
  line-height: 1.6;
}

.time-separator {
  color: var(--el-text-color-secondary);
}

.budget-info {
  font-size: 13px;
  margin-bottom: 4px;
}

.budget-info .used {
  color: var(--el-color-primary);
  font-weight: 500;
}

.budget-info .separator {
  color: var(--el-text-color-secondary);
  margin: 0 2px;
}

.budget-info .total {
  color: var(--el-text-color-secondary);
}

.max-count {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

/* Records Dialog */
.records-header {
  margin-bottom: 20px;
}

.reward-info {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.reward-title {
  font-size: 16px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.stats-cards {
  display: flex;
  gap: 16px;
}

.stat-card {
  flex: 1;
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
  text-align: center;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-color-primary);
}

.stat-label {
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

.records-filter {
  margin-bottom: 16px;
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-info {
  flex: 1;
  min-width: 0;
}

.user-name {
  font-size: 14px;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.user-level {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.amount {
  font-weight: 500;
  color: var(--el-color-danger);
}
</style>
