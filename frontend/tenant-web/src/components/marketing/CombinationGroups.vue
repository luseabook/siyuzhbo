<template>
  <el-dialog
    v-model="dialogVisible"
    :title="`拼团记录 - ${combinationTitle}`"
    width="900px"
    :close-on-click-modal="false"
  >
    <!-- 状态筛选 -->
    <div class="filter-bar">
      <el-radio-group v-model="statusFilter" @change="loadGroups">
        <el-radio-button label="">全部</el-radio-button>
        <el-radio-button label="pending">拼团中</el-radio-button>
        <el-radio-button label="success">拼团成功</el-radio-button>
        <el-radio-button label="failed">拼团失败</el-radio-button>
        <el-radio-button label="cancelled">已取消</el-radio-button>
      </el-radio-group>
    </div>

    <!-- 拼团列表 -->
    <el-table :data="groups" v-loading="loading" border stripe>
      <el-table-column label="团长信息" width="180">
        <template #default="{ row }">
          <div class="leader-info">
            <el-avatar :src="row.leader_avatar" :size="36">
              <el-icon><User /></el-icon>
            </el-avatar>
            <div class="leader-detail">
              <div class="leader-name">{{ row.leader_name || '未知用户' }}</div>
              <div class="leader-id">ID: {{ row.leader_id }}</div>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="拼团进度" width="150">
        <template #default="{ row }">
          <div class="progress-info">
            <div class="progress-text">
              {{ row.current_count }}/{{ row.people_count }}人
            </div>
            <el-progress
              :percentage="getProgressPercentage(row)"
              :stroke-width="8"
              :show-text="false"
              :color="getProgressColor(row)"
            />
            <div class="remaining-text" v-if="row.status === 'pending'">
              还差{{ row.remaining_count }}人
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="拼团价" width="100" align="right">
        <template #default="{ row }">
          <span class="price">¥{{ formatMoney(row.combination_price) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100" align="center">
        <template #default="{ row }">
          <el-tag :type="getGroupStatusType(row.status)" size="small">
            {{ row.status_name }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="有效期" width="180">
        <template #default="{ row }">
          <div class="time-info">
            <div>截止: {{ formatDateTime(row.expire_time) }}</div>
            <div v-if="row.status === 'pending' && row.time_remaining > 0" class="countdown">
              剩余: {{ formatTimeRemaining(row.time_remaining) }}
            </div>
            <div v-if="row.success_at" class="success-time">
              成团: {{ formatDateTime(row.success_at) }}
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="开团时间" width="160">
        <template #default="{ row }">
          {{ formatDateTime(row.created_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" size="small" link @click="handleViewMembers(row)">
            查看成员
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="pagination-wrapper" v-if="total > 0">
      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="loadGroups"
      />
    </div>

    <!-- 成员详情弹窗 -->
    <el-dialog
      v-model="membersVisible"
      title="拼团成员"
      width="600px"
      append-to-body
    >
      <el-table :data="currentMembers" v-loading="membersLoading" border>
        <el-table-column label="用户信息" width="180">
          <template #default="{ row }">
            <div class="member-info">
              <el-avatar :src="row.member_avatar" :size="32">
                <el-icon><User /></el-icon>
              </el-avatar>
              <div class="member-detail">
                <div class="member-name">
                  {{ row.member_name || '未知用户' }}
                  <el-tag v-if="row.is_leader" type="warning" size="small">团长</el-tag>
                </div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="quantity" label="数量" width="80" align="center" />
        <el-table-column label="金额" width="100" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.price) }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getMemberStatusType(row.status)" size="small">
              {{ row.status_name }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="参团时间" width="160">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { User } from '@element-plus/icons-vue'
import {
  getCombinationGroups,
  getGroupDetail,
  getGroupStatusType,
  type CombinationGroup,
  type CombinationGroupMember
} from '@/api/combination'

const props = defineProps<{
  visible: boolean
  combinationId: string
  combinationTitle: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const loading = ref(false)
const groups = ref<CombinationGroup[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const statusFilter = ref('')

const membersVisible = ref(false)
const membersLoading = ref(false)
const currentMembers = ref<CombinationGroupMember[]>([])

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

// Watch for visibility changes
watch(() => props.visible, (visible) => {
  if (visible && props.combinationId) {
    page.value = 1
    statusFilter.value = ''
    loadGroups()
  }
})

function formatMoney(value: number): string {
  return (value || 0).toFixed(2)
}

function formatDateTime(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

function formatTimeRemaining(seconds: number): string {
  if (seconds <= 0) return '已过期'
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  
  if (hours > 24) {
    const days = Math.floor(hours / 24)
    return `${days}天${hours % 24}小时`
  }
  if (hours > 0) return `${hours}小时${minutes}分钟`
  return `${minutes}分钟`
}

function getProgressPercentage(group: CombinationGroup): number {
  if (group.people_count === 0) return 0
  return Math.round((group.current_count / group.people_count) * 100)
}

function getProgressColor(group: CombinationGroup): string {
  if (group.status === 'success') return '#67c23a'
  if (group.status === 'failed' || group.status === 'cancelled') return '#909399'
  const percentage = getProgressPercentage(group)
  if (percentage >= 80) return '#67c23a'
  if (percentage >= 50) return '#e6a23c'
  return '#409eff'
}

function getMemberStatusType(status: string): 'info' | 'success' | 'warning' | 'danger' {
  const types: Record<string, 'info' | 'success' | 'warning' | 'danger'> = {
    pending: 'warning',
    paid: 'success',
    success: 'success',
    refunded: 'danger',
    cancelled: 'info'
  }
  return types[status] || 'info'
}

async function loadGroups() {
  loading.value = true
  try {
    const res = await getCombinationGroups(
      props.combinationId,
      statusFilter.value || undefined,
      page.value,
      pageSize
    )
    groups.value = res.list || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load groups:', error)
    ElMessage.error('加载拼团记录失败')
  } finally {
    loading.value = false
  }
}

async function handleViewMembers(group: CombinationGroup) {
  membersVisible.value = true
  membersLoading.value = true
  try {
    const detail = await getGroupDetail(props.combinationId, group.id)
    currentMembers.value = detail.members || []
  } catch (error) {
    console.error('Failed to load group members:', error)
    ElMessage.error('加载成员信息失败')
    currentMembers.value = []
  } finally {
    membersLoading.value = false
  }
}
</script>

<style scoped>
.filter-bar {
  margin-bottom: 16px;
}

.leader-info,
.member-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.leader-detail,
.member-detail {
  flex: 1;
  min-width: 0;
}

.leader-name,
.member-name {
  font-size: 14px;
  color: #303133;
  display: flex;
  align-items: center;
  gap: 4px;
}

.leader-id {
  font-size: 12px;
  color: #909399;
}

.progress-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.progress-text {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.remaining-text {
  font-size: 12px;
  color: #e6a23c;
}

.price {
  font-size: 14px;
  font-weight: 500;
  color: #f56c6c;
}

.time-info {
  font-size: 13px;
  line-height: 1.5;
}

.countdown {
  color: #f56c6c;
  font-weight: 500;
}

.success-time {
  color: #67c23a;
}

.pagination-wrapper {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
