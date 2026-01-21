<template>
  <div class="robot-page">
    <!-- Page Header -->
    <div class="page-header">
      <h2>机器人库管理</h2>
      <p class="page-desc">管理直播间机器人，配置机器人昵称、头像和话术库</p>
    </div>

    <!-- Toolbar -->
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索机器人昵称"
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
          创建机器人
        </el-button>
      </div>
    </div>

    <!-- Robot Table -->
    <el-table
      v-loading="loading"
      :data="robotList"
      border
      stripe
      style="width: 100%"
    >
      <el-table-column label="机器人" min-width="200">
        <template #default="{ row }">
          <div class="robot-cell">
            <el-avatar :src="row.avatar" :size="48">
              <el-icon><User /></el-icon>
            </el-avatar>
            <div class="robot-info">
              <div class="robot-name">{{ row.nickname }}</div>
              <div class="robot-meta">
                <el-tag size="small" :type="genderTagType(row.gender)">
                  {{ genderText(row.gender) }}
                </el-tag>
              </div>
            </div>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="话术数量" width="120" align="center">
        <template #default="{ row }">
          <el-tag type="info">{{ row.content?.length || 0 }} 条</el-tag>
        </template>
      </el-table-column>

      <el-table-column label="话术预览" min-width="300">
        <template #default="{ row }">
          <div class="content-preview" v-if="row.content && row.content.length > 0">
            <el-tag 
              v-for="(item, index) in row.content.slice(0, 3)" 
              :key="index"
              size="small"
              type="info"
              class="content-tag"
            >
              {{ item.length > 20 ? item.slice(0, 20) + '...' : item }}
            </el-tag>
            <span v-if="row.content.length > 3" class="more-count">
              +{{ row.content.length - 3 }}
            </span>
          </div>
          <span v-else class="no-content">暂无话术</span>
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
          <el-button type="primary" link @click="handleEditContent(row)">
            <el-icon><ChatDotRound /></el-icon>
            话术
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
        @size-change="loadRobots"
        @current-change="loadRobots"
      />
    </div>

    <!-- Create/Edit Robot Dialog -->
    <RobotForm
      v-model:visible="showFormDialog"
      :robot="currentRobot"
      @success="handleFormSuccess"
    />

    <!-- Edit Content Dialog -->
    <el-dialog
      v-model="showContentDialog"
      title="编辑话术库"
      width="600px"
      :close-on-click-modal="false"
    >
      <div v-if="currentRobot" class="content-editor">
        <div class="editor-header">
          <el-avatar :src="currentRobot.avatar" :size="40">
            <el-icon><User /></el-icon>
          </el-avatar>
          <span class="editor-name">{{ currentRobot.nickname }}</span>
          <span class="editor-count">{{ contentList.length }} 条话术</span>
        </div>

        <div class="content-list">
          <div 
            v-for="(_item, index) in contentList" 
            :key="index" 
            class="content-item"
          >
            <el-input 
              v-model="contentList[index]" 
              placeholder="输入话术内容"
              maxlength="200"
              show-word-limit
            />
            <el-button 
              type="danger" 
              circle 
              size="small"
              @click="removeContent(index)"
              :disabled="contentList.length <= 1"
            >
              <el-icon><Minus /></el-icon>
            </el-button>
          </div>
        </div>

        <el-button type="primary" link @click="addContent" class="add-btn">
          <el-icon><Plus /></el-icon>
          添加话术
        </el-button>

        <div class="content-tips">
          <el-icon><InfoFilled /></el-icon>
          <span>话术将在机器人自动发送弹幕时随机选择使用</span>
        </div>
      </div>

      <template #footer>
        <el-button @click="showContentDialog = false">取消</el-button>
        <el-button type="primary" :loading="contentSaving" @click="handleSaveContent">
          保存
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>


<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  Search, Plus, User, Edit, Delete, ChatDotRound, 
  Minus, InfoFilled 
} from '@element-plus/icons-vue'
import RobotForm from '@/components/live/RobotForm.vue'
import {
  getRobotList,
  updateRobot,
  deleteRobot,
  type Robot,
} from '@/api/live'

// State
const loading = ref(false)
const robotList = ref<Robot[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)
const searchKeyword = ref('')

// Dialog state
const showFormDialog = ref(false)
const currentRobot = ref<Robot | null>(null)

// Content editor state
const showContentDialog = ref(false)
const contentList = ref<string[]>([''])
const contentSaving = ref(false)

// Gender helpers
function genderText(gender: number | string): string {
  if (gender === 1 || gender === 'male') return '男'
  if (gender === 2 || gender === 'female') return '女'
  return '未知'
}

function genderTagType(gender: number | string): 'primary' | 'success' | 'warning' | 'info' | 'danger' {
  if (gender === 1 || gender === 'male') return 'primary'
  if (gender === 2 || gender === 'female') return 'danger'
  return 'info'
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

// Load robots
async function loadRobots() {
  loading.value = true
  try {
    const res = await getRobotList({
      keyword: searchKeyword.value || undefined,
      page: currentPage.value,
      per_page: pageSize.value,
    })
    robotList.value = res.data || []
    total.value = res.total
  } catch (err) {
    ElMessage.error('加载机器人列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  currentPage.value = 1
  loadRobots()
}

// Reset
function handleReset() {
  searchKeyword.value = ''
  currentPage.value = 1
  loadRobots()
}

// Create robot
function handleCreate() {
  currentRobot.value = null
  showFormDialog.value = true
}

// Edit robot
function handleEdit(robot: Robot) {
  currentRobot.value = robot
  showFormDialog.value = true
}

// Form success callback
function handleFormSuccess() {
  loadRobots()
}

// Edit content
function handleEditContent(robot: Robot) {
  currentRobot.value = robot
  contentList.value = robot.content && robot.content.length > 0 
    ? [...robot.content] 
    : ['']
  showContentDialog.value = true
}

// Add content item
function addContent() {
  contentList.value.push('')
}

// Remove content item
function removeContent(index: number) {
  if (contentList.value.length > 1) {
    contentList.value.splice(index, 1)
  }
}

// Save content
async function handleSaveContent() {
  if (!currentRobot.value) return

  // Filter empty content
  const content = contentList.value.filter(c => c.trim())
  if (content.length === 0) {
    ElMessage.warning('请至少添加一条话术')
    return
  }

  contentSaving.value = true
  try {
    await updateRobot(currentRobot.value.id, { content })
    
    // Update local state
    const robot = robotList.value.find(r => r.id === currentRobot.value!.id)
    if (robot) {
      robot.content = content
    }
    
    ElMessage.success('话术已保存')
    showContentDialog.value = false
  } catch (err) {
    ElMessage.error('保存失败')
  } finally {
    contentSaving.value = false
  }
}

// Delete robot
async function handleDelete(robot: Robot) {
  try {
    await ElMessageBox.confirm(
      `确定要删除机器人"${robot.nickname}"吗？删除后不可恢复。`,
      '删除机器人',
      { type: 'warning' }
    )

    await deleteRobot(robot.id)
    ElMessage.success('删除成功')
    loadRobots()
  } catch (err: unknown) {
    if (err !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// Initialize
onMounted(() => {
  loadRobots()
})
</script>


<style scoped>
.robot-page {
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

.robot-cell {
  display: flex;
  align-items: center;
  gap: 12px;
}

.robot-info {
  flex: 1;
  min-width: 0;
}

.robot-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.robot-meta {
  margin-top: 4px;
}

.content-preview {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
}

.content-tag {
  max-width: 150px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.more-count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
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

/* Content Editor Dialog */
.content-editor {
  padding: 0 10px;
}

.editor-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.editor-name {
  font-size: 16px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.editor-count {
  margin-left: auto;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.content-list {
  max-height: 300px;
  overflow-y: auto;
  margin-bottom: 12px;
}

.content-item {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}

.content-item .el-input {
  flex: 1;
}

.add-btn {
  margin-bottom: 16px;
}

.content-tips {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px;
  background: var(--el-fill-color-lighter);
  border-radius: 6px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}
</style>
