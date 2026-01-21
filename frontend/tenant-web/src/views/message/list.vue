<template>
  <div class="message-list">
    <!-- Statistics Cards -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.total_messages }}</div>
            <div class="stat-label">消息总数</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Message /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.sent_messages }}</div>
            <div class="stat-label">已发送</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Promotion /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.total_sent_count }}</div>
            <div class="stat-label">发送人次</div>
          </div>
          <el-icon class="stat-icon" :size="40"><User /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ readRate }}%</div>
            <div class="stat-label">阅读率</div>
          </div>
          <el-icon class="stat-icon" :size="40"><View /></el-icon>
        </el-card>
      </el-col>
    </el-row>

    <!-- Message List Card -->
    <el-card class="list-card">
      <template #header>
        <div class="card-header">
          <span>站内信管理</span>
          <el-button type="primary" @click="showCreateDialog">
            <el-icon><Plus /></el-icon>
            创建站内信
          </el-button>
        </div>
      </template>

      <!-- Search Form -->
      <el-form :inline="true" class="search-form">
        <el-form-item>
          <el-input
            v-model="filter.keyword"
            placeholder="搜索标题/内容"
            clearable
            @keyup.enter="search"
            style="width: 200px"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item>
          <el-select v-model="filter.type" placeholder="消息类型" clearable style="width: 120px">
            <el-option
              v-for="(item, key) in MESSAGE_TYPE_MAP"
              :key="key"
              :label="item.label"
              :value="key"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-select v-model="filter.status" placeholder="状态" clearable style="width: 120px">
            <el-option
              v-for="(item, key) in MESSAGE_STATUS_MAP"
              :key="key"
              :label="item.label"
              :value="key"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 240px"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="search">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- Message Table -->
      <el-table :data="messages" v-loading="loading" border>
        <el-table-column prop="title" label="标题" min-width="200">
          <template #default="{ row }">
            <div class="message-title">
              <el-tag :color="getTypeColor(row.type)" effect="dark" size="small">
                {{ getTypeLabel(row.type) }}
              </el-tag>
              <span class="title-text">{{ row.title }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="target_type" label="发送对象" width="120">
          <template #default="{ row }">
            {{ getTargetTypeLabel(row.target_type) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="发送/阅读" width="120" align="center">
          <template #default="{ row }">
            <span>{{ row.sent_count }} / {{ row.read_count }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="sent_at" label="发送时间" width="170">
          <template #default="{ row }">
            <template v-if="row.status === 'scheduled' && row.scheduled_at">
              <el-text type="warning">定时: {{ formatDateTime(row.scheduled_at) }}</el-text>
            </template>
            <template v-else-if="row.sent_at">
              {{ formatDateTime(row.sent_at) }}
            </template>
            <template v-else>
              -
            </template>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="viewRecords(row)">
              发送记录
            </el-button>
            <el-button
              v-if="row.status === 'draft'"
              size="small"
              type="success"
              link
              @click="handleSend(row)"
            >
              发送
            </el-button>
            <el-button
              v-if="row.status !== 'sent'"
              size="small"
              type="primary"
              link
              @click="editMessage(row)"
            >
              编辑
            </el-button>
            <el-popconfirm
              title="确定要删除此站内信吗？"
              @confirm="handleDelete(row)"
            >
              <template #reference>
                <el-button size="small" type="danger" link>删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <!-- Pagination -->
      <div class="pagination-wrapper" v-if="total > 0">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.per_page"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadMessages"
          @current-change="loadMessages"
        />
      </div>
    </el-card>

    <!-- Message Editor Dialog -->
    <MessageEditor
      v-model="showEditorDialog"
      :message="editingMessage"
      @success="handleEditorSuccess"
    />

    <!-- Records Dialog -->
    <el-dialog
      v-model="showRecordsDialog"
      :title="`发送记录 - ${viewingMessage?.title || ''}`"
      width="800px"
    >
      <el-table :data="records" v-loading="recordsLoading" border max-height="400">
        <el-table-column label="用户" min-width="200">
          <template #default="{ row }">
            <div class="member-info">
              <el-avatar :size="32" :src="row.member_avatar || defaultAvatar" />
              <div class="member-detail">
                <div class="member-name">{{ row.member_nickname || '未知用户' }}</div>
                <div class="member-phone">{{ row.member_phone || '-' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="is_read" label="阅读状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.is_read ? 'success' : 'info'" size="small">
              {{ row.is_read ? '已读' : '未读' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="read_at" label="阅读时间" width="170">
          <template #default="{ row }">
            {{ row.read_at ? formatDateTime(row.read_at) : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="发送时间" width="170">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-wrapper" v-if="recordsTotal > 0">
        <el-pagination
          v-model:current-page="recordsPage"
          :page-size="recordsPerPage"
          :total="recordsTotal"
          layout="total, prev, pager, next"
          @current-change="loadRecords"
        />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Search, Message, Promotion, User, View } from '@element-plus/icons-vue'
import {
  getSiteMessageList,
  getSiteMessageStatistics,
  getSiteMessageRecords,
  deleteSiteMessage,
  sendSiteMessage,
  MESSAGE_TYPE_MAP,
  MESSAGE_STATUS_MAP,
  getTypeLabel,
  getTypeColor,
  getStatusLabel,
  getStatusType,
  getTargetTypeLabel,
  type SiteMessage,
  type SiteMessageStatistics,
  type SiteMessageRecord
} from '@/api/siteMessage'
import MessageEditor from '@/components/message/MessageEditor.vue'

const defaultAvatar = 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'

// List state
const messages = ref<SiteMessage[]>([])
const loading = ref(false)
const total = ref(0)
const dateRange = ref<[string, string] | null>(null)

const filter = reactive({
  keyword: '',
  type: '',
  status: '',
  page: 1,
  per_page: 20
})

// Statistics
const statistics = ref<SiteMessageStatistics>({
  total_messages: 0,
  sent_messages: 0,
  draft_messages: 0,
  scheduled_messages: 0,
  total_sent_count: 0,
  total_read_count: 0
})

const readRate = computed(() => {
  if (statistics.value.total_sent_count === 0) return 0
  return Math.round((statistics.value.total_read_count / statistics.value.total_sent_count) * 100)
})

// Editor dialog
const showEditorDialog = ref(false)
const editingMessage = ref<SiteMessage | null>(null)

// Records dialog
const showRecordsDialog = ref(false)
const viewingMessage = ref<SiteMessage | null>(null)
const records = ref<SiteMessageRecord[]>([])
const recordsLoading = ref(false)
const recordsPage = ref(1)
const recordsPerPage = ref(10)
const recordsTotal = ref(0)

// Format date time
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

// Load messages
async function loadMessages() {
  loading.value = true
  try {
    const params: any = {
      ...filter,
      type: filter.type || undefined,
      status: filter.status || undefined,
      keyword: filter.keyword || undefined
    }

    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }

    const result = await getSiteMessageList(params)
    messages.value = result.data || []
    total.value = result.total || 0
  } catch (error) {
    console.error('Failed to load messages:', error)
    messages.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// Load statistics
async function loadStatistics() {
  try {
    statistics.value = await getSiteMessageStatistics()
  } catch (error) {
    console.error('Failed to load statistics:', error)
  }
}

// Search
function search() {
  filter.page = 1
  loadMessages()
}

function resetSearch() {
  filter.keyword = ''
  filter.type = ''
  filter.status = ''
  dateRange.value = null
  filter.page = 1
  loadMessages()
}

// Create message
function showCreateDialog() {
  editingMessage.value = null
  showEditorDialog.value = true
}

// Edit message
function editMessage(message: SiteMessage) {
  editingMessage.value = message
  showEditorDialog.value = true
}

// Handle editor success
function handleEditorSuccess() {
  loadMessages()
  loadStatistics()
}

// Send message
async function handleSend(message: SiteMessage) {
  try {
    await sendSiteMessage(message.id)
    ElMessage.success('站内信发送成功')
    loadMessages()
    loadStatistics()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '发送失败'
    ElMessage.error(msg)
  }
}

// Delete message
async function handleDelete(message: SiteMessage) {
  try {
    await deleteSiteMessage(message.id)
    ElMessage.success('站内信删除成功')
    loadMessages()
    loadStatistics()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '删除失败'
    ElMessage.error(msg)
  }
}

// View records
async function viewRecords(message: SiteMessage) {
  viewingMessage.value = message
  recordsPage.value = 1
  showRecordsDialog.value = true
  await loadRecords()
}

// Load records
async function loadRecords() {
  if (!viewingMessage.value) return

  recordsLoading.value = true
  try {
    const result = await getSiteMessageRecords(viewingMessage.value.id, {
      page: recordsPage.value,
      per_page: recordsPerPage.value
    })
    records.value = result.data || []
    recordsTotal.value = result.total || 0
  } catch (error) {
    console.error('Failed to load records:', error)
    records.value = []
    recordsTotal.value = 0
  } finally {
    recordsLoading.value = false
  }
}

// Initialize
onMounted(() => {
  loadMessages()
  loadStatistics()
})
</script>

<style scoped>
.message-list {
  padding: 20px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  position: relative;
  overflow: hidden;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
}

.stat-content {
  z-index: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: 600;
  color: #303133;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.stat-icon {
  color: #409EFF;
  opacity: 0.3;
}

.list-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-form {
  margin-bottom: 20px;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.message-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.title-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.member-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.member-detail {
  flex: 1;
}

.member-name {
  font-weight: 500;
}

.member-phone {
  color: #909399;
  font-size: 12px;
}
</style>
