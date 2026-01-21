<template>
  <div class="red-packet-page">
    <!-- Page Header -->
    <div class="page-header">
      <h2>红包管理</h2>
      <p class="page-desc">创建和管理直播间红包，活跃直播间氛围</p>
    </div>

    <!-- Statistics Cards -->
    <div class="stats-row">
      <div class="stat-card">
        <div class="stat-icon pending">
          <el-icon><Wallet /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-value">{{ statistics.pending_count }}</div>
          <div class="stat-label">待发放</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon active">
          <el-icon><Present /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-value">{{ statistics.sent_count }}</div>
          <div class="stat-label">进行中</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon finished">
          <el-icon><CircleCheck /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-value">{{ statistics.finished_count }}</div>
          <div class="stat-label">已抢完</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon amount">
          <el-icon><Money /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-value">¥{{ statistics.total_claimed_amount.toFixed(2) }}</div>
          <div class="stat-label">已领取金额</div>
        </div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="toolbar">
      <div class="toolbar-left">
        <el-select
          v-model="filterStatus"
          placeholder="红包状态"
          clearable
          style="width: 140px"
          @change="handleSearch"
        >
          <el-option label="待发放" value="pending" />
          <el-option label="进行中" value="sent" />
          <el-option label="已抢完" value="finished" />
          <el-option label="已过期" value="expired" />
        </el-select>
        <el-date-picker
          v-model="filterDateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          style="width: 260px"
          @change="handleSearch"
        />
        <el-button @click="handleReset">重置</el-button>
      </div>
      <div class="toolbar-right">
        <el-button type="primary" @click="handleCreate">
          <el-icon><Plus /></el-icon>
          创建红包
        </el-button>
      </div>
    </div>

    <!-- Red Packet Table -->
    <el-table
      v-loading="loading"
      :data="redPacketList"
      border
      stripe
      style="width: 100%"
    >
      <el-table-column label="红包信息" min-width="220">
        <template #default="{ row }">
          <div class="packet-cell">
            <div class="packet-icon" :class="row.type">
              <el-icon><Present /></el-icon>
            </div>
            <div class="packet-info">
              <div class="packet-name">{{ row.name }}</div>
              <div class="packet-type">
                <el-tag :type="typeTagType(row.type)" size="small">
                  {{ typeText(row.type) }}
                </el-tag>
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

      <el-table-column label="金额/数量" width="160" align="center">
        <template #default="{ row }">
          <div class="amount-info">
            <div class="total-amount">¥{{ row.total_amount.toFixed(2) }}</div>
            <div class="packet-count">{{ row.total_num }} 个红包</div>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="领取进度" width="180">
        <template #default="{ row }">
          <div class="progress-cell">
            <div class="progress-text">
              <span class="claimed">{{ row.total_num - row.remain_num }}</span>
              <span class="separator">/</span>
              <span class="total">{{ row.total_num }}</span>
            </div>
            <el-progress
              :percentage="getClaimPercentage(row)"
              :stroke-width="6"
              :show-text="false"
              :status="getProgressStatus(row)"
            />
          </div>
        </template>
      </el-table-column>

      <el-table-column label="有效期" width="100" align="center">
        <template #default="{ row }">
          {{ row.expire_minutes }} 分钟
        </template>
      </el-table-column>

      <el-table-column label="关联直播间" min-width="150">
        <template #default="{ row }">
          <span v-if="row.room_name">{{ row.room_name }}</span>
          <span v-else class="text-secondary">未发放</span>
        </template>
      </el-table-column>

      <el-table-column label="创建时间" width="160" align="center">
        <template #default="{ row }">
          {{ formatDate(row.created_at) }}
        </template>
      </el-table-column>

      <el-table-column label="操作" width="200" align="center" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleViewRecords(row)">
            <el-icon><Document /></el-icon>
            明细
          </el-button>
          <el-button
            v-if="row.status === 'pending'"
            type="primary"
            link
            @click="handleEdit(row)"
          >
            <el-icon><Edit /></el-icon>
            编辑
          </el-button>
          <el-button
            v-if="row.status === 'pending'"
            type="danger"
            link
            @click="handleDelete(row)"
          >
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
        @size-change="loadRedPackets"
        @current-change="loadRedPackets"
      />
    </div>

    <!-- Create/Edit Dialog -->
    <RedPacketForm
      v-model:visible="showFormDialog"
      :red-packet="currentRedPacket"
      @success="handleFormSuccess"
    />

    <!-- Records Dialog -->
    <RedPacketRecords
      v-model:visible="showRecordsDialog"
      :red-packet="currentRedPacket"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, Edit, Delete, Document, Present, Wallet,
  CircleCheck, Money
} from '@element-plus/icons-vue'
import RedPacketForm from '@/components/live/RedPacketForm.vue'
import RedPacketRecords from '@/components/live/RedPacketRecords.vue'
import {
  getRedPackets,
  deleteRedPacket,
  getRedPacketStatistics,
  type RedPacket,
  type RedPacketStatus,
  type RedPacketType,
  type RedPacketStatistics,
} from '@/api/redPacket'

// State
const loading = ref(false)
const redPacketList = ref<RedPacket[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)

// Statistics
const statistics = reactive<RedPacketStatistics>({
  total_red_packets: 0,
  total_amount: 0,
  total_claimed: 0,
  total_claimed_amount: 0,
  pending_count: 0,
  sent_count: 0,
  finished_count: 0,
  expired_count: 0,
})

// Filters
const filterStatus = ref<RedPacketStatus | ''>('')
const filterDateRange = ref<[string, string] | null>(null)

// Dialog state
const showFormDialog = ref(false)
const showRecordsDialog = ref(false)
const currentRedPacket = ref<RedPacket | null>(null)

// Helper functions
function statusText(status: RedPacketStatus): string {
  const map: Record<RedPacketStatus, string> = {
    pending: '待发放',
    sent: '进行中',
    finished: '已抢完',
    expired: '已过期',
  }
  return map[status] || status
}

function statusTagType(status: RedPacketStatus): '' | 'success' | 'warning' | 'info' | 'danger' {
  const map: Record<RedPacketStatus, '' | 'success' | 'warning' | 'info' | 'danger'> = {
    pending: 'info',
    sent: 'success',
    finished: '',
    expired: 'danger',
  }
  return map[status] || 'info'
}

function typeText(type: RedPacketType): string {
  return type === 'random' ? '随机红包' : '固定红包'
}

function typeTagType(type: RedPacketType): '' | 'success' | 'warning' | 'info' | 'danger' {
  return type === 'random' ? 'danger' : 'warning'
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

function getClaimPercentage(packet: RedPacket): number {
  if (packet.total_num <= 0) return 0
  const claimed = packet.total_num - packet.remain_num
  return Math.round((claimed / packet.total_num) * 100)
}

function getProgressStatus(packet: RedPacket): '' | 'success' | 'warning' | 'exception' {
  const percentage = getClaimPercentage(packet)
  if (percentage >= 100) return 'success'
  if (packet.status === 'expired') return 'exception'
  return ''
}

// Load statistics
async function loadStatistics() {
  try {
    const res = await getRedPacketStatistics()
    Object.assign(statistics, res)
  } catch (err) {
    console.error('Failed to load statistics:', err)
  }
}

// Load red packets
async function loadRedPackets() {
  loading.value = true
  try {
    const res = await getRedPackets({
      status: filterStatus.value || undefined,
      start_date: filterDateRange.value?.[0],
      end_date: filterDateRange.value?.[1],
      page: currentPage.value,
      per_page: pageSize.value,
    })
    redPacketList.value = res.data || []
    total.value = res.total
  } catch (err) {
    ElMessage.error('加载红包列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  currentPage.value = 1
  loadRedPackets()
}

// Reset
function handleReset() {
  filterStatus.value = ''
  filterDateRange.value = null
  currentPage.value = 1
  loadRedPackets()
}

// Create red packet
function handleCreate() {
  currentRedPacket.value = null
  showFormDialog.value = true
}

// Edit red packet
function handleEdit(packet: RedPacket) {
  currentRedPacket.value = packet
  showFormDialog.value = true
}

// View records
function handleViewRecords(packet: RedPacket) {
  currentRedPacket.value = packet
  showRecordsDialog.value = true
}

// Form success callback
function handleFormSuccess() {
  loadRedPackets()
  loadStatistics()
}

// Delete red packet
async function handleDelete(packet: RedPacket) {
  try {
    await ElMessageBox.confirm(
      `确定要删除红包"${packet.name}"吗？删除后不可恢复。`,
      '删除红包',
      { type: 'warning' }
    )
    await deleteRedPacket(packet.id)
    ElMessage.success('删除成功')
    loadRedPackets()
    loadStatistics()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// Initialize
onMounted(() => {
  loadStatistics()
  loadRedPackets()
})
</script>

<style scoped>
.red-packet-page {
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

/* Statistics Row */
.stats-row {
  display: flex;
  gap: 16px;
  margin-bottom: 20px;
}

.stat-card {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px;
  background: var(--el-bg-color);
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
}

.stat-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  font-size: 24px;
}

.stat-icon.pending {
  background: var(--el-color-info-light-9);
  color: var(--el-color-info);
}

.stat-icon.active {
  background: var(--el-color-success-light-9);
  color: var(--el-color-success);
}

.stat-icon.finished {
  background: var(--el-color-warning-light-9);
  color: var(--el-color-warning);
}

.stat-icon.amount {
  background: var(--el-color-danger-light-9);
  color: var(--el-color-danger);
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.stat-label {
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

/* Toolbar */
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

/* Table Cells */
.packet-cell {
  display: flex;
  align-items: center;
  gap: 12px;
}

.packet-icon {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  font-size: 20px;
}

.packet-icon.random {
  background: var(--el-color-danger-light-9);
  color: var(--el-color-danger);
}

.packet-icon.fixed {
  background: var(--el-color-warning-light-9);
  color: var(--el-color-warning);
}

.packet-info {
  flex: 1;
}

.packet-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  margin-bottom: 4px;
}

.packet-type {
  display: flex;
  gap: 4px;
}

.amount-info {
  text-align: center;
}

.total-amount {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-color-danger);
}

.packet-count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-top: 2px;
}

.progress-cell {
  padding: 0 8px;
}

.progress-text {
  font-size: 13px;
  margin-bottom: 4px;
}

.progress-text .claimed {
  color: var(--el-color-primary);
  font-weight: 500;
}

.progress-text .separator {
  color: var(--el-text-color-secondary);
  margin: 0 2px;
}

.progress-text .total {
  color: var(--el-text-color-secondary);
}

.text-secondary {
  color: var(--el-text-color-secondary);
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
