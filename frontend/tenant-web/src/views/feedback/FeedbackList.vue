<template>
  <div class="feedback-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span>用户反馈管理</span>
          </div>
          <div class="header-stats" v-if="statistics">
            <el-tag type="warning" class="stat-tag" @click="filterByStatus('pending')">
              待处理: {{ statistics.pending_feedbacks }}
            </el-tag>
            <el-tag type="info" class="stat-tag" @click="filterByStatus('processing')">
              处理中: {{ statistics.processing_feedbacks }}
            </el-tag>
            <el-tag type="success" class="stat-tag" @click="filterByStatus('replied')">
              已回复: {{ statistics.replied_feedbacks }}
            </el-tag>
            <el-tag type="danger" class="stat-tag" @click="filterByStatus('closed')">
              已关闭: {{ statistics.closed_feedbacks }}
            </el-tag>
            <el-tag class="stat-tag" @click="filterByStatus(undefined)">
              全部: {{ statistics.total_feedbacks }}
            </el-tag>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <el-form :inline="true" :model="filter" class="filter-form">
        <el-form-item label="反馈状态">
          <el-select
            v-model="filter.status"
            clearable
            placeholder="全部状态"
            @change="search"
            style="width: 120px"
          >
            <el-option
              v-for="s in statusOptions"
              :key="s.value"
              :label="s.label"
              :value="s.value"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="反馈类型">
          <el-select
            v-model="filter.type"
            clearable
            placeholder="全部类型"
            @change="search"
            style="width: 120px"
          >
            <el-option
              v-for="t in typeOptions"
              :key="t.value"
              :label="t.label"
              :value="t.value"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="关键词">
          <el-input
            v-model="filter.keyword"
            placeholder="标题/内容/用户名"
            clearable
            style="width: 180px"
            @keyup.enter="search"
          />
        </el-form-item>

        <el-form-item label="提交时间">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 240px"
            :shortcuts="dateShortcuts"
            @change="handleDateChange"
          />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="search">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="resetFilter">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
        </el-form-item>
      </el-form>

      <!-- 类型统计 -->
      <div class="type-stats" v-if="statistics">
        <el-tag
          v-for="t in typeOptions"
          :key="t.value"
          :color="getFeedbackTypeColor(t.value)"
          effect="dark"
          class="type-tag"
          @click="filterByType(t.value)"
        >
          {{ t.label }}: {{ getTypeCount(t.value) }}
        </el-tag>
        <el-tag class="type-tag today-tag" effect="plain">
          今日新增: {{ statistics.today_feedbacks }}
        </el-tag>
      </div>

      <!-- 反馈列表表格 -->
      <el-table :data="feedbacks" v-loading="loading" border>
        <el-table-column label="用户" width="150">
          <template #default="{ row }">
            <div class="user-cell">
              <el-avatar :src="row.user_avatar" :size="32" v-if="row.user_avatar" />
              <div class="user-info">
                <span class="user-name">{{ row.user_name || '匿名用户' }}</span>
                <span class="user-phone" v-if="row.user_phone">{{ row.user_phone }}</span>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column prop="type" label="类型" width="100">
          <template #default="{ row }">
            <el-tag
              :style="{ backgroundColor: getFeedbackTypeColor(row.type), borderColor: getFeedbackTypeColor(row.type) }"
              effect="dark"
              size="small"
            >
              {{ getFeedbackTypeLabel(row.type) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="title" label="标题" min-width="150" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.title || '-' }}
          </template>
        </el-table-column>

        <el-table-column prop="content" label="内容" min-width="200" show-overflow-tooltip />

        <el-table-column label="图片" width="80">
          <template #default="{ row }">
            <el-badge
              v-if="row.images && row.images.length > 0"
              :value="row.images.length"
              type="info"
            >
              <el-button size="small" link @click="previewImages(row.images)">
                <el-icon><Picture /></el-icon>
              </el-button>
            </el-badge>
            <span v-else>-</span>
          </template>
        </el-table-column>

        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getFeedbackStatusType(row.status)" size="small">
              {{ getFeedbackStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="回复" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.reply_content" type="success" size="small">已回复</el-tag>
            <el-tag v-else type="info" size="small">未回复</el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="created_at" label="提交时间" width="180" />

        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="viewFeedback(row)">
              详情
            </el-button>
            <el-button
              v-if="row.status !== 'closed'"
              size="small"
              link
              type="success"
              @click="handleReply(row)"
            >
              回复
            </el-button>
            <el-button
              v-if="row.status === 'pending'"
              size="small"
              link
              type="warning"
              @click="handleProcess(row)"
            >
              处理中
            </el-button>
            <el-popconfirm
              title="确定要删除此反馈吗？"
              @confirm="handleDelete(row)"
            >
              <template #reference>
                <el-button size="small" link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadFeedbacks"
          @current-change="loadFeedbacks"
        />
      </div>
    </el-card>

    <!-- 反馈详情/回复弹窗 -->
    <el-dialog
      v-model="showReplyDialog"
      :title="dialogTitle"
      width="700px"
      destroy-on-close
    >
      <FeedbackReplyForm
        v-if="currentFeedback"
        :feedback="currentFeedback"
        @success="handleReplySuccess"
        @cancel="showReplyDialog = false"
      />
    </el-dialog>

    <!-- 图片预览 -->
    <el-image-viewer
      v-if="showImageViewer"
      :url-list="previewImageList"
      :initial-index="0"
      @close="showImageViewer = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, Refresh, Picture } from '@element-plus/icons-vue'
import {
  getFeedbackList,
  getFeedbackStatistics,
  updateFeedbackStatus,
  deleteFeedback,
  getFeedbackTypeLabel,
  getFeedbackTypeColor,
  getFeedbackStatusLabel,
  getFeedbackStatusType,
  type UserFeedback,
  type FeedbackFilter,
  type FeedbackStatistics,
  type FeedbackStatus,
  type FeedbackType
} from '@/api/feedback'
import FeedbackReplyForm from '@/components/feedback/FeedbackReplyForm.vue'

// State
const feedbacks = ref<UserFeedback[]>([])
const loading = ref(false)
const total = ref(0)
const statistics = ref<FeedbackStatistics | null>(null)
const dateRange = ref<[string, string] | null>(null)
const showReplyDialog = ref(false)
const currentFeedback = ref<UserFeedback | null>(null)
const showImageViewer = ref(false)
const previewImageList = ref<string[]>([])

const filter = reactive<FeedbackFilter>({
  status: undefined,
  type: undefined,
  keyword: '',
  start_date: '',
  end_date: '',
  page: 1,
  per_page: 10
})

const statusOptions = [
  { value: 'pending', label: '待处理' },
  { value: 'processing', label: '处理中' },
  { value: 'replied', label: '已回复' },
  { value: 'closed', label: '已关闭' }
]

const typeOptions: { value: FeedbackType; label: string }[] = [
  { value: 'suggestion', label: '建议' },
  { value: 'bug', label: 'Bug反馈' },
  { value: 'complaint', label: '投诉' },
  { value: 'other', label: '其他' }
]

// Dialog title
const dialogTitle = computed(() => {
  if (!currentFeedback.value) return '反馈详情'
  return currentFeedback.value.status === 'closed' ? '反馈详情' : '回复反馈'
})

// Date shortcuts
const dateShortcuts = [
  {
    text: '今天',
    value: () => {
      const today = new Date()
      return [today, today]
    }
  },
  {
    text: '最近7天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 6)
      return [start, end]
    }
  },
  {
    text: '最近30天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 29)
      return [start, end]
    }
  },
  {
    text: '本月',
    value: () => {
      const end = new Date()
      const start = new Date(end.getFullYear(), end.getMonth(), 1)
      return [start, end]
    }
  }
]

// Get type count from statistics
function getTypeCount(type: FeedbackType): number {
  if (!statistics.value) return 0
  const countMap: Record<FeedbackType, number> = {
    suggestion: statistics.value.suggestion_count,
    bug: statistics.value.bug_count,
    complaint: statistics.value.complaint_count,
    other: statistics.value.other_count
  }
  return countMap[type] || 0
}

// Build filter params
function buildFilterParams(): FeedbackFilter {
  const params: FeedbackFilter = {
    page: filter.page,
    per_page: filter.per_page
  }

  if (filter.status) params.status = filter.status
  if (filter.type) params.type = filter.type
  if (filter.keyword) params.keyword = filter.keyword
  if (filter.start_date) params.start_date = filter.start_date
  if (filter.end_date) params.end_date = filter.end_date

  return params
}

// Methods
async function loadFeedbacks() {
  loading.value = true
  try {
    const params = buildFilterParams()
    const res = await getFeedbackList(params)
    feedbacks.value = res.data || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load feedbacks:', error)
    ElMessage.error('加载反馈列表失败')
  } finally {
    loading.value = false
  }
}

async function loadStatistics() {
  try {
    statistics.value = await getFeedbackStatistics()
  } catch (error) {
    console.error('Failed to load statistics:', error)
  }
}

function handleDateChange(val: [string, string] | null) {
  if (val) {
    filter.start_date = val[0]
    filter.end_date = val[1]
  } else {
    filter.start_date = ''
    filter.end_date = ''
  }
  search()
}

function filterByStatus(status: FeedbackStatus | undefined) {
  filter.status = status
  search()
}

function filterByType(type: FeedbackType) {
  filter.type = type
  search()
}

function search() {
  filter.page = 1
  loadFeedbacks()
}

function resetFilter() {
  filter.status = undefined
  filter.type = undefined
  filter.keyword = ''
  filter.start_date = ''
  filter.end_date = ''
  filter.page = 1
  dateRange.value = null
  loadFeedbacks()
}

function viewFeedback(feedback: UserFeedback) {
  currentFeedback.value = feedback
  showReplyDialog.value = true
}

function handleReply(feedback: UserFeedback) {
  currentFeedback.value = feedback
  showReplyDialog.value = true
}

async function handleProcess(feedback: UserFeedback) {
  try {
    await updateFeedbackStatus(feedback.id, { status: 'processing' })
    ElMessage.success('状态已更新为处理中')
    loadFeedbacks()
    loadStatistics()
  } catch (error) {
    console.error('Failed to update status:', error)
    ElMessage.error('更新状态失败')
  }
}

async function handleDelete(feedback: UserFeedback) {
  try {
    await deleteFeedback(feedback.id)
    ElMessage.success('删除成功')
    loadFeedbacks()
    loadStatistics()
  } catch (error) {
    console.error('Failed to delete feedback:', error)
    ElMessage.error('删除失败')
  }
}

function handleReplySuccess() {
  showReplyDialog.value = false
  loadFeedbacks()
  loadStatistics()
  ElMessage.success('操作成功')
}

function previewImages(images: string[]) {
  previewImageList.value = images
  showImageViewer.value = true
}

// Lifecycle
onMounted(() => {
  loadFeedbacks()
  loadStatistics()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.header-left {
  display: flex;
  align-items: center;
  font-weight: 500;
}

.header-stats {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.stat-tag {
  cursor: pointer;
  transition: transform 0.2s;
}

.stat-tag:hover {
  transform: scale(1.05);
}

.filter-form {
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.type-stats {
  display: flex;
  gap: 10px;
  margin-bottom: 15px;
  flex-wrap: wrap;
}

.type-tag {
  cursor: pointer;
  transition: transform 0.2s;
}

.type-tag:hover {
  transform: scale(1.05);
}

.today-tag {
  background-color: #ecf5ff;
  border-color: #d9ecff;
  color: #409eff;
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.user-info {
  display: flex;
  flex-direction: column;
}

.user-name {
  font-size: 13px;
  color: #303133;
}

.user-phone {
  font-size: 12px;
  color: #909399;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 1200px) {
  .header-stats {
    margin-top: 10px;
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
