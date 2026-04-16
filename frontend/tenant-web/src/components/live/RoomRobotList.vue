<template>
  <div class="room-robot-list">
    <!-- Header -->
    <div class="list-header">
      <span class="title">机器人 ({{ robots.length }})</span>
      <el-button type="primary" size="small" @click="showAddDialog = true">
        <el-icon><Plus /></el-icon>
        添加
      </el-button>
    </div>

    <!-- Robot List -->
    <div class="robot-list" v-loading="loading">
      <div 
        v-for="robot in robots" 
        :key="robot.id" 
        class="robot-item"
        :class="{ active: robot.is_active }"
      >
        <!-- Avatar -->
        <el-avatar :src="robot.avatar" :size="40">
          <el-icon><User /></el-icon>
        </el-avatar>

        <!-- Robot Info -->
        <div class="robot-info">
          <div class="robot-name">{{ robot.nickname }}</div>
          <div class="robot-meta">
            <span class="content-count">{{ robot.content_count }} 条话术</span>
            <el-tag v-if="robot.auto_send" type="success" size="small">
              自动 {{ robot.interval }}s
            </el-tag>
            <el-tag v-if="robot.is_active" type="warning" size="small">运行中</el-tag>
          </div>
        </div>

        <!-- Actions -->
        <div class="robot-actions">
          <el-button-group size="small">
            <el-tooltip content="发送一条弹幕" placement="top">
              <el-button 
                type="primary" 
                @click="handleSendMessage(robot)"
                :loading="actionLoading === `send-${robot.id}`"
              >
                <el-icon><ChatDotRound /></el-icon>
              </el-button>
            </el-tooltip>
            <el-tooltip :content="robot.is_active ? '停止自动发送' : '开始自动发送'" placement="top">
              <el-button 
                :type="robot.is_active ? 'warning' : 'success'"
                @click="handleToggleAuto(robot)"
                :loading="actionLoading === `auto-${robot.id}`"
              >
                <el-icon>
                  <VideoPause v-if="robot.is_active" />
                  <VideoPlay v-else />
                </el-icon>
              </el-button>
            </el-tooltip>
          </el-button-group>
          
          <el-dropdown trigger="click" @command="(cmd: string) => handleCommand(cmd, robot)">
            <el-button size="small" circle>
              <el-icon><MoreFilled /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="config">
                  <el-icon><Setting /></el-icon>配置话术
                </el-dropdown-item>
                <el-dropdown-item command="remove" divided>
                  <el-icon><Delete /></el-icon>移除
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>

      <!-- Empty State -->
      <el-empty v-if="!loading && robots.length === 0" description="暂无机器人" :image-size="60">
        <el-button type="primary" size="small" @click="showAddDialog = true">添加机器人</el-button>
      </el-empty>
    </div>

    <!-- Add Robot Dialog -->
    <AsyncRoomRobotForm
      v-model:visible="showAddDialog"
      :room-id="roomId"
      :existing-robot-ids="existingRobotIds"
      @success="handleAddSuccess"
    />

    <!-- Config Dialog -->
    <el-dialog
      v-model="showConfigDialog"
      title="配置话术"
      width="500px"
      :close-on-click-modal="false"
    >
      <div v-if="configRobot" class="config-form">
        <div class="config-header">
          <el-avatar :src="configRobot.avatar" :size="32">
            <el-icon><User /></el-icon>
          </el-avatar>
          <span class="config-name">{{ configRobot.nickname }}</span>
        </div>

        <el-form label-position="top">
          <el-form-item label="自动发送">
            <el-switch v-model="configForm.auto_send" />
            <span class="form-tip">开启后机器人将自动发送弹幕</span>
          </el-form-item>

          <el-form-item label="发送间隔（秒）" v-if="configForm.auto_send">
            <el-input-number 
              v-model="configForm.interval" 
              :min="5" 
              :max="300" 
              :step="5"
            />
          </el-form-item>

          <el-form-item label="话术内容">
            <div class="content-list">
              <div 
                v-for="(_item, index) in configForm.content" 
                :key="index" 
                class="content-item"
              >
                <el-input v-model="configForm.content[index]" placeholder="输入话术内容" />
                <el-button 
                  type="danger" 
                  circle 
                  size="small"
                  @click="removeContent(index)"
                  :disabled="configForm.content.length <= 1"
                >
                  <el-icon><Minus /></el-icon>
                </el-button>
              </div>
              <el-button type="primary" link @click="addContent">
                <el-icon><Plus /></el-icon>
                添加话术
              </el-button>
            </div>
          </el-form-item>
        </el-form>
      </div>

      <template #footer>
        <el-button @click="showConfigDialog = false">取消</el-button>
        <el-button type="primary" :loading="configSaving" @click="handleSaveConfig">
          保存
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, defineAsyncComponent, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  Plus, User, ChatDotRound, VideoPlay, VideoPause, 
  MoreFilled, Setting, Delete, Minus 
} from '@element-plus/icons-vue'
const AsyncRoomRobotForm = defineAsyncComponent(() => import('./RoomRobotForm.vue'))
import {
  getScreenRobots,
  removeScreenRobot,
  controlRobot,
  updateScreenRobot,
  type ScreenRobotItem,
} from '@/api/live'

const props = defineProps<{
  roomId: string
}>()

const emit = defineEmits<{
  (e: 'robot-message', data: { robot: ScreenRobotItem; content: string }): void
}>()

// State
const loading = ref(false)
const actionLoading = ref<string | null>(null)
const robots = ref<ScreenRobotItem[]>([])
const showAddDialog = ref(false)

// Config dialog state
const showConfigDialog = ref(false)
const configRobot = ref<ScreenRobotItem | null>(null)
const configForm = ref({
  auto_send: false,
  interval: 30,
  content: [''] as string[],
})
const configSaving = ref(false)

// Computed
const existingRobotIds = computed(() => robots.value.map(r => r.robot_id))

// Load robots
async function loadRobots() {
  if (!props.roomId) return
  
  loading.value = true
  try {
    const res = await getScreenRobots(props.roomId)
    robots.value = res.data || []
  } catch {
    ElMessage.error('加载机器人列表失败')
  } finally {
    loading.value = false
  }
}

// Send a single message
async function handleSendMessage(robot: ScreenRobotItem) {
  actionLoading.value = `send-${robot.id}`
  try {
    // Pick a random content from robot's content list
    const content = robot.content && robot.content.length > 0
      ? robot.content[Math.floor(Math.random() * robot.content.length)]
      : '这个商品真不错！'
    
    await controlRobot(props.roomId, {
      robot_id: robot.robot_id,
      action: 'send',
      content,
    })
    
    // Emit event for parent to add message to chat
    emit('robot-message', { robot, content })
    ElMessage.success('消息已发送')
  } catch {
    ElMessage.error('发送失败')
  } finally {
    actionLoading.value = null
  }
}

// Toggle auto send
async function handleToggleAuto(robot: ScreenRobotItem) {
  actionLoading.value = `auto-${robot.id}`
  try {
    const action = robot.is_active ? 'stop_auto' : 'start_auto'
    await controlRobot(props.roomId, {
      robot_id: robot.robot_id,
      action,
    })
    
    robot.is_active = !robot.is_active
    ElMessage.success(robot.is_active ? '已开始自动发送' : '已停止自动发送')
  } catch {
    ElMessage.error('操作失败')
  } finally {
    actionLoading.value = null
  }
}

// Handle dropdown commands
function handleCommand(command: string, robot: ScreenRobotItem) {
  switch (command) {
    case 'config':
      openConfigDialog(robot)
      break
    case 'remove':
      handleRemove(robot)
      break
  }
}

// Open config dialog
function openConfigDialog(robot: ScreenRobotItem) {
  configRobot.value = robot
  configForm.value = {
    auto_send: robot.auto_send,
    interval: robot.interval || 30,
    content: robot.content && robot.content.length > 0 ? [...robot.content] : [''],
  }
  showConfigDialog.value = true
}

// Add content item
function addContent() {
  configForm.value.content.push('')
}

// Remove content item
function removeContent(index: number) {
  if (configForm.value.content.length > 1) {
    configForm.value.content.splice(index, 1)
  }
}

// Save config
async function handleSaveConfig() {
  if (!configRobot.value) return
  
  // Filter empty content
  const content = configForm.value.content.filter(c => c.trim())
  if (content.length === 0) {
    ElMessage.warning('请至少添加一条话术')
    return
  }
  
  configSaving.value = true
  try {
    await updateScreenRobot(props.roomId, configRobot.value.id, {
      auto_send: configForm.value.auto_send,
      interval: configForm.value.interval,
      content,
    })
    
    // Update local state
    const robot = robots.value.find(r => r.id === configRobot.value!.id)
    if (robot) {
      robot.auto_send = configForm.value.auto_send
      robot.interval = configForm.value.interval
      robot.content = content
      robot.content_count = content.length
    }
    
    ElMessage.success('配置已保存')
    showConfigDialog.value = false
  } catch {
    ElMessage.error('保存失败')
  } finally {
    configSaving.value = false
  }
}

// Remove robot
async function handleRemove(robot: ScreenRobotItem) {
  try {
    await ElMessageBox.confirm(
      `确定要从直播间移除机器人"${robot.nickname}"吗？`,
      '移除机器人',
      { type: 'warning' }
    )
    
    await removeScreenRobot(props.roomId, robot.id)
    robots.value = robots.value.filter(r => r.id !== robot.id)
    ElMessage.success('机器人已移除')
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error('移除失败')
    }
  }
}

// Handle add success
function handleAddSuccess() {
  loadRobots()
}

// Watch roomId changes
watch(() => props.roomId, () => {
  loadRobots()
}, { immediate: true })

// Expose methods
defineExpose({
  refresh: loadRobots,
})
</script>

<style scoped>
.room-robot-list {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid #30363d;
  flex-shrink: 0;
}

.list-header .title {
  font-size: 13px;
  font-weight: 500;
  color: #e6edf3;
}

.robot-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px 0;
  min-height: 0;
}

.robot-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  margin-bottom: 6px;
  background: rgba(255, 255, 255, 0.05);
  border-radius: 6px;
  transition: all 0.2s;
}

.robot-item:hover {
  background: rgba(255, 255, 255, 0.1);
}

.robot-item.active {
  background: rgba(35, 134, 54, 0.2);
  border: 1px solid rgba(35, 134, 54, 0.5);
}

.robot-info {
  flex: 1;
  min-width: 0;
}

.robot-name {
  font-size: 12px;
  font-weight: 500;
  color: #e6edf3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.robot-meta {
  display: flex;
  gap: 6px;
  align-items: center;
  margin-top: 2px;
  font-size: 11px;
  flex-wrap: wrap;
}

.robot-meta .content-count {
  color: #8b949e;
}

.robot-actions {
  display: flex;
  gap: 6px;
  flex-shrink: 0;
}

/* Config Dialog */
.config-form {
  padding: 0 10px;
}

.config-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.config-name {
  font-size: 16px;
  font-weight: 500;
}

.form-tip {
  margin-left: 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.content-list {
  width: 100%;
}

.content-item {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}

.content-item .el-input {
  flex: 1;
}
</style>
