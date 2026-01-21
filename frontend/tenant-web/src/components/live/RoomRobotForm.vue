<template>
  <el-dialog
    v-model="dialogVisible"
    title="添加机器人"
    width="600px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <!-- Search -->
    <div class="search-bar">
      <el-input
        v-model="searchKeyword"
        placeholder="搜索机器人昵称"
        clearable
        @keyup.enter="handleSearch"
        style="width: 240px"
      >
        <template #prefix>
          <el-icon><Search /></el-icon>
        </template>
      </el-input>
      <el-button type="primary" @click="handleSearch">搜索</el-button>
    </div>

    <!-- Robot Selection Table -->
    <el-table
      ref="tableRef"
      v-loading="loading"
      :data="robotList"
      @selection-change="handleSelectionChange"
      max-height="350px"
      row-key="id"
    >
      <el-table-column type="selection" width="50" :selectable="isSelectable" />
      <el-table-column label="机器人" min-width="200">
        <template #default="{ row }">
          <div class="robot-cell">
            <el-avatar :src="row.avatar" :size="40">
              <el-icon><User /></el-icon>
            </el-avatar>
            <div class="robot-info">
              <div class="robot-name">{{ row.nickname }}</div>
              <div class="robot-meta">
                <span>{{ row.content?.length || 0 }} 条话术</span>
              </div>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="性别" width="80" align="center">
        <template #default="{ row }">
          <span>{{ genderText(row.gender) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100" align="center">
        <template #default="{ row }">
          <el-tag v-if="isAlreadyAdded(row.id)" type="info" size="small">已添加</el-tag>
          <el-tag v-else type="success" size="small">可用</el-tag>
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
        @size-change="loadRobots"
        @current-change="loadRobots"
      />
    </div>

    <!-- Selected Robots Preview -->
    <div v-if="selectedRobots.length > 0" class="selected-preview">
      <div class="preview-header">
        <span>已选择 {{ selectedRobots.length }} 个机器人</span>
        <el-button type="primary" link @click="clearSelection">清空</el-button>
      </div>
      <div class="selected-tags">
        <el-tag
          v-for="robot in selectedRobots"
          :key="robot.id"
          closable
          @close="removeFromSelection(robot)"
        >
          {{ robot.nickname }}
        </el-tag>
      </div>
    </div>

    <!-- Config Options -->
    <div v-if="selectedRobots.length > 0" class="config-options">
      <el-divider content-position="left">添加配置</el-divider>
      <el-form :model="configForm" label-width="100px" size="small">
        <el-form-item label="自动发送">
          <el-switch v-model="configForm.auto_send" />
          <span class="form-tip">开启后机器人将自动发送弹幕</span>
        </el-form-item>
        <el-form-item label="发送间隔" v-if="configForm.auto_send">
          <el-input-number 
            v-model="configForm.interval" 
            :min="5" 
            :max="300" 
            :step="5"
          />
          <span class="form-tip">秒</span>
        </el-form-item>
      </el-form>
    </div>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button
        type="primary"
        :loading="submitting"
        :disabled="selectedRobots.length === 0"
        @click="handleSubmit"
      >
        添加 ({{ selectedRobots.length }})
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, User } from '@element-plus/icons-vue'
import { getRobotList, addScreenRobot, type Robot } from '@/api/live'

const props = defineProps<{
  visible: boolean
  roomId: string
  existingRobotIds: string[]
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

// Dialog visibility
const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val),
})

// State
const loading = ref(false)
const submitting = ref(false)
const robotList = ref<Robot[]>([])
const selectedRobots = ref<Robot[]>([])
const tableRef = ref()

// Filters
const searchKeyword = ref('')
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)

// Config form
const configForm = ref({
  auto_send: false,
  interval: 30,
})

// Gender text
function genderText(gender: string): string {
  switch (gender) {
    case 'male': return '男'
    case 'female': return '女'
    default: return '未知'
  }
}

// Check if robot is already added to room
function isAlreadyAdded(robotId: string): boolean {
  return props.existingRobotIds.includes(robotId)
}

// Check if row is selectable
function isSelectable(row: Robot): boolean {
  return !isAlreadyAdded(row.id)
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

// Handle search
function handleSearch() {
  currentPage.value = 1
  loadRobots()
}

// Handle selection change
function handleSelectionChange(selection: Robot[]) {
  selectedRobots.value = selection
}

// Clear selection
function clearSelection() {
  selectedRobots.value = []
  tableRef.value?.clearSelection()
}

// Remove from selection
function removeFromSelection(robot: Robot) {
  selectedRobots.value = selectedRobots.value.filter(r => r.id !== robot.id)
  tableRef.value?.toggleRowSelection(robot, false)
}

// Handle submit
async function handleSubmit() {
  if (selectedRobots.value.length === 0) return

  submitting.value = true
  let successCount = 0
  let failCount = 0

  try {
    // Add robots one by one
    for (const robot of selectedRobots.value) {
      try {
        await addScreenRobot(props.roomId, {
          robot_id: robot.id,
          auto_send: configForm.value.auto_send,
          interval: configForm.value.interval,
        })
        successCount++
      } catch (err) {
        failCount++
      }
    }

    if (successCount > 0) {
      ElMessage.success(`成功添加 ${successCount} 个机器人${failCount > 0 ? `，${failCount} 个失败` : ''}`)
      emit('success')
      handleClose()
    } else {
      ElMessage.error('添加失败')
    }
  } finally {
    submitting.value = false
  }
}

// Handle close
function handleClose() {
  dialogVisible.value = false
  clearSelection()
  searchKeyword.value = ''
  currentPage.value = 1
  configForm.value = {
    auto_send: false,
    interval: 30,
  }
}

// Watch dialog visibility
watch(dialogVisible, (val) => {
  if (val) {
    loadRobots()
  }
})
</script>

<style scoped>
.search-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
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
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.robot-meta {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.selected-preview {
  margin-top: 16px;
  padding: 12px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.preview-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.selected-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.config-options {
  margin-top: 16px;
}

.form-tip {
  margin-left: 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
</style>
