/**
 * 投诉通知图标组件
 * 
 * 功能：
 * - 在导航栏显示通知图标
 * - 显示未读通知数量角标
 * - 点击展开通知面板
 * 
 * Requirements: 7.4
 */
<template>
  <el-popover
    ref="popoverRef"
    placement="bottom-end"
    :width="380"
    trigger="click"
    :show-arrow="false"
    popper-class="notification-popover"
    @show="handlePopoverShow"
  >
    <template #reference>
      <div class="notification-icon-wrapper">
        <el-badge :value="unreadCount" :max="99" :hidden="unreadCount === 0">
          <el-icon class="notification-icon" :size="20">
            <Bell />
          </el-icon>
        </el-badge>
      </div>
    </template>
    
    <NotificationPanel
      :notifications="notifications"
      :loading="loading"
      :unread-count="unreadCount"
      @click-notification="handleClickNotification"
      @mark-read="handleMarkRead"
      @mark-all-read="handleMarkAllRead"
      @view-all="handleViewAll"
    />
  </el-popover>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { Bell } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import NotificationPanel from './NotificationPanel.vue'
import {
  getNotifications,
  markNotificationAsRead,
  markAllNotificationsAsRead,
  type ComplaintNotification
} from '@/api/complaint'

// ============ 状态 ============
const router = useRouter()
const popoverRef = ref()
const notifications = ref<ComplaintNotification[]>([])
const unreadCount = ref(0)
const loading = ref(false)

// 轮询定时器
let pollTimer: ReturnType<typeof setInterval> | null = null

// ============ 方法 ============

/**
 * 获取通知列表
 */
async function fetchNotifications() {
  loading.value = true
  try {
    const response = await getNotifications({ page: 1, per_page: 20 })
    notifications.value = response.data
    unreadCount.value = response.unread_count
  } catch (error) {
    console.error('获取通知失败:', error)
  } finally {
    loading.value = false
  }
}

/**
 * 刷新未读数量（静默刷新）
 */
async function refreshUnreadCount() {
  try {
    const response = await getNotifications({ page: 1, per_page: 1 })
    unreadCount.value = response.unread_count
  } catch (error) {
    // 静默失败
    console.error('刷新未读数量失败:', error)
  }
}

/**
 * 弹出框显示时获取通知
 */
function handlePopoverShow() {
  fetchNotifications()
}

/**
 * 点击通知项
 */
async function handleClickNotification(notification: ComplaintNotification) {
  // 标记为已读
  if (!notification.is_read) {
    try {
      await markNotificationAsRead(notification.id)
      notification.is_read = true
      if (unreadCount.value > 0) {
        unreadCount.value--
      }
    } catch (error) {
      console.error('标记已读失败:', error)
    }
  }
  
  // 关闭弹出框
  popoverRef.value?.hide()
  
  // 跳转到投诉详情页
  router.push(`/complaint/${notification.complaint_id}`)
}

/**
 * 标记单个通知为已读
 */
async function handleMarkRead(notification: ComplaintNotification) {
  if (notification.is_read) return
  
  try {
    await markNotificationAsRead(notification.id)
    notification.is_read = true
    if (unreadCount.value > 0) {
      unreadCount.value--
    }
  } catch (error) {
    ElMessage.error('标记已读失败')
  }
}

/**
 * 标记所有通知为已读
 */
async function handleMarkAllRead() {
  if (unreadCount.value === 0) return
  
  try {
    await markAllNotificationsAsRead()
    notifications.value.forEach(n => n.is_read = true)
    unreadCount.value = 0
    ElMessage.success('已全部标记为已读')
  } catch (error) {
    ElMessage.error('操作失败')
  }
}

/**
 * 查看全部通知
 */
function handleViewAll() {
  popoverRef.value?.hide()
  router.push('/complaint')
}

/**
 * 开始轮询
 */
function startPolling() {
  // 每60秒刷新一次未读数量
  pollTimer = setInterval(refreshUnreadCount, 60000)
}

/**
 * 停止轮询
 */
function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

// ============ 生命周期 ============
onMounted(() => {
  // 初始获取未读数量
  refreshUnreadCount()
  // 开始轮询
  startPolling()
})

onUnmounted(() => {
  stopPolling()
})

// 暴露方法供外部调用
defineExpose({
  refresh: fetchNotifications,
  refreshUnreadCount
})
</script>

<style lang="scss" scoped>
.notification-icon-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 8px 12px;
  cursor: pointer;
  border-radius: 4px;
  transition: background-color 0.3s;
  
  &:hover {
    background-color: #f5f7fa;
  }
  
  .notification-icon {
    color: #606266;
    transition: color 0.3s;
    
    &:hover {
      color: #409eff;
    }
  }
}

:deep(.el-badge__content) {
  font-size: 10px;
  height: 16px;
  line-height: 16px;
  padding: 0 5px;
}
</style>

<style lang="scss">
.notification-popover {
  padding: 0 !important;
  border-radius: 8px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.12);
}
</style>
