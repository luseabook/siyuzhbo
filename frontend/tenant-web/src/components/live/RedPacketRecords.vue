<template>
  <el-dialog
    :model-value="visible"
    title="领取明细"
    width="900px"
    :close-on-click-modal="false"
    @update:model-value="$emit('update:visible', $event)"
  >
    <!-- Red Packet Info Header -->
    <div v-if="redPacket" class="records-header">
      <div class="packet-info">
        <div class="packet-name">
          <el-tag :type="typeTagType(redPacket.type)" size="small">
            {{ typeText(redPacket.type) }}
          </el-tag>
          <span class="name">{{ redPacket.name }}</span>
          <el-tag :type="statusTagType(redPacket.status)" size="small">
            {{ statusText(redPacket.status) }}
          </el-tag>
        </div>
        <div class="packet-meta">
          <span>创建时间：{{ formatDate(redPacket.created_at) }}</span>
          <span v-if="redPacket.sent_at">发放时间：{{ formatDate(redPacket.sent_at) }}</span>
          <span v-if="redPacket.room_name">直播间：{{ redPacket.room_name }}</span>
        </div>
      </div>

      <!-- Statistics Cards -->
      <div class="stats-cards">
        <div class="stat-card">
          <div class="stat-value">¥{{ redPacket.total_amount.toFixed(2) }}</div>
          <div class="stat-label">总金额</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ redPacket.total_num }}</div>
          <div class="stat-label">红包数量</div>
        </div>
        <div class="stat-card">
          <div class="stat-value highlight">{{ redPacket.total_num - redPacket.remain_num }}</div>
          <div class="stat-label">已领取</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">¥{{ (redPacket.total_amount - redPacket.remain_amount).toFixed(2) }}</div>
          <div class="stat-label">已领金额</div>
        </div>
        <div class="stat-card">
          <div class="stat-value secondary">{{ redPacket.remain_num }}</div>
          <div class="stat-label">剩余数量</div>
        </div>
      </div>

      <!-- Progress Bar -->
      <div class="progress-section">
        <div class="progress-label">
          <span>领取进度</span>
          <span>{{ claimPercentage }}%</span>
        </div>
        <el-progress
          :percentage="claimPercentage"
          :stroke-width="8"
          :show-text="false"
          :status="progressStatus"
        />
      </div>
    </div>

    <!-- Records Table -->
    <el-table
      v-loading="loading"
      :data="recordsList"
      border
      stripe
      max-height="400"
      style="margin-top: 20px"
    >
      <el-table-column label="用户" min-width="200">
        <template #default="{ row }">
          <div class="user-cell">
            <el-avatar :src="row.user_avatar" :size="36">
              <el-icon><User /></el-icon>
            </el-avatar>
            <div class="user-info">
              <div class="user-name">{{ row.user_name || '未知用户' }}</div>
              <div class="user-id">ID: {{ row.user_id }}</div>
            </div>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="领取金额" width="120" align="center">
        <template #default="{ row }">
          <span class="amount">¥{{ row.amount.toFixed(2) }}</span>
        </template>
      </el-table-column>

      <el-table-column label="直播间" min-width="150">
        <template #default="{ row }">
          {{ row.room_name || row.room_id }}
        </template>
      </el-table-column>

      <el-table-column label="领取时间" width="180" align="center">
        <template #default="{ row }">
          {{ formatDate(row.claimed_at) }}
        </template>
      </el-table-column>
    </el-table>

    <!-- Empty State -->
    <el-empty
      v-if="!loading && recordsList.length === 0"
      description="暂无领取记录"
    />

    <!-- Pagination -->
    <div v-if="total > 0" class="pagination-wrapper">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @size-change="loadRecords"
        @current-change="loadRecords"
      />
    </div>

    <template #footer>
      <el-button @click="$emit('update:visible', false)">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { User } from '@element-plus/icons-vue'
import {
  getRedPacketRecords,
  type RedPacket,
  type RedPacketRecord,
  type RedPacketType,
  type RedPacketStatus,
} from '@/api/redPacket'

const props = defineProps<{
  visible: boolean
  redPacket?: RedPacket | null
}>()

defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

// State
const loading = ref(false)
const recordsList = ref<RedPacketRecord[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// Computed
const claimPercentage = computed(() => {
  if (!props.redPacket || props.redPacket.total_num <= 0) return 0
  const claimed = props.redPacket.total_num - props.redPacket.remain_num
  return Math.round((claimed / props.redPacket.total_num) * 100)
})

const progressStatus = computed(() => {
  if (claimPercentage.value >= 100) return 'success'
  if (claimPercentage.value >= 80) return 'warning'
  return ''
})

// Helper functions
function typeText(type: RedPacketType): string {
  return type === 'random' ? '随机红包' : '固定红包'
}

function typeTagType(type: RedPacketType): '' | 'success' | 'warning' | 'info' | 'danger' {
  return type === 'random' ? 'danger' : 'warning'
}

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

function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

// Load records
async function loadRecords() {
  if (!props.redPacket?.id) return

  loading.value = true
  try {
    const res = await getRedPacketRecords(props.redPacket.id, {
      page: currentPage.value,
      per_page: pageSize.value,
    })
    recordsList.value = res.data || []
    total.value = res.total
  } catch (err) {
    ElMessage.error('加载领取记录失败')
  } finally {
    loading.value = false
  }
}

// Watch for visibility and redPacket changes
watch(
  () => [props.visible, props.redPacket?.id],
  ([visible, id]) => {
    if (visible && id) {
      currentPage.value = 1
      loadRecords()
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.records-header {
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.packet-info {
  margin-bottom: 16px;
}

.packet-name {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.packet-name .name {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.packet-meta {
  display: flex;
  gap: 20px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.stats-cards {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.stat-card {
  flex: 1;
  padding: 12px;
  background: var(--el-bg-color);
  border-radius: 6px;
  text-align: center;
}

.stat-value {
  font-size: 20px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.stat-value.highlight {
  color: var(--el-color-success);
}

.stat-value.secondary {
  color: var(--el-text-color-secondary);
}

.stat-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

.progress-section {
  margin-top: 8px;
}

.progress-label {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-bottom: 6px;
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

.user-id {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.amount {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-color-danger);
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
