/**
 * 投诉通知面板组件
 * 
 * 功能：
 * - 展示新投诉、预警、超时通知列表
 * - 支持标记已读
 * - 支持查看全部
 * 
 * Requirements: 7.1, 7.2, 7.3
 */
<template>
  <div class="notification-panel">
    <!-- 头部 -->
    <div class="panel-header">
      <span class="title">客诉通知</span>
      <el-button
        v-if="unreadCount > 0"
        type="primary"
        link
        size="small"
        @click="$emit('mark-all-read')"
      >
        全部已读
      </el-button>
    </div>
    
    <!-- 通知列表 -->
    <div class="panel-body">
      <el-scrollbar max-height="400px">
        <!-- 加载状态 -->
        <div v-if="loading" class="loading-wrapper">
          <el-icon class="is-loading" :size="24">
            <Loading />
          </el-icon>
          <span>加载中...</span>
        </div>
        
        <!-- 空状态 -->
        <div v-else-if="notifications.length === 0" class="empty-wrapper">
          <el-icon :size="48" color="#c0c4cc">
            <Bell />
          </el-icon>
          <span>暂无通知</span>
        </div>
        
        <!-- 通知列表 -->
        <div v-else class="notification-list">
          <div
            v-for="notification in notifications"
            :key="notification.id"
            class="notification-item"
            :class="{ unread: !notification.is_read }"
            @click="$emit('click-notification', notification)"
          >
            <!-- 类型图标 -->
            <div class="item-icon" :style="{ backgroundColor: getTypeColor(notification.type) }">
              <el-icon :size="16" color="#fff">
                <component :is="getTypeIcon(notification.type)" />
              </el-icon>
            </div>
            
            <!-- 内容 -->
            <div class="item-content">
              <div class="item-header">
                <span class="item-title">{{ notification.title }}</span>
                <span class="item-time">{{ formatTime(notification.created_at) }}</span>
              </div>
              <div class="item-body">
                <span class="item-text">{{ notification.content }}</span>
              </div>
              <div class="item-footer">
                <span class="complaint-no">投诉单号: {{ notification.complaint_no }}</span>
              </div>
            </div>
            
            <!-- 未读标记 -->
            <div v-if="!notification.is_read" class="unread-dot"></div>
            
            <!-- 标记已读按钮 -->
            <el-button
              v-if="!notification.is_read"
              class="mark-read-btn"
              type="primary"
              link
              size="small"
              @click.stop="$emit('mark-read', notification)"
            >
              标记已读
            </el-button>
          </div>
        </div>
      </el-scrollbar>
    </div>
    
    <!-- 底部 -->
    <div class="panel-footer">
      <el-button type="primary" link @click="$emit('view-all')">
        查看全部投诉
        <el-icon class="el-icon--right"><ArrowRight /></el-icon>
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Bell, Warning, CircleClose, Loading, ArrowRight } from '@element-plus/icons-vue'
import type { ComplaintNotification, NotificationType } from '@/api/complaint'

// ============ Props ============
defineProps<{
  notifications: ComplaintNotification[]
  loading: boolean
  unreadCount: number
}>()

// ============ Emits ============
defineEmits<{
  (e: 'click-notification', notification: ComplaintNotification): void
  (e: 'mark-read', notification: ComplaintNotification): void
  (e: 'mark-all-read'): void
  (e: 'view-all'): void
}>()

// ============ 方法 ============

/**
 * 获取通知类型图标
 */
function getTypeIcon(type: NotificationType) {
  const iconMap: Record<NotificationType, typeof Bell> = {
    new_complaint: Bell,
    sla_warning: Warning,
    sla_breach: CircleClose
  }
  return iconMap[type] || Bell
}

/**
 * 获取通知类型颜色
 */
function getTypeColor(type: NotificationType): string {
  const colorMap: Record<NotificationType, string> = {
    new_complaint: '#409eff',
    sla_warning: '#e6a23c',
    sla_breach: '#f56c6c'
  }
  return colorMap[type] || '#909399'
}

/**
 * 格式化时间
 */
function formatTime(dateStr: string): string {
  const date = new Date(dateStr)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  
  // 1分钟内
  if (diff < 60 * 1000) {
    return '刚刚'
  }
  
  // 1小时内
  if (diff < 60 * 60 * 1000) {
    const minutes = Math.floor(diff / (60 * 1000))
    return `${minutes}分钟前`
  }
  
  // 24小时内
  if (diff < 24 * 60 * 60 * 1000) {
    const hours = Math.floor(diff / (60 * 60 * 1000))
    return `${hours}小时前`
  }
  
  // 7天内
  if (diff < 7 * 24 * 60 * 60 * 1000) {
    const days = Math.floor(diff / (24 * 60 * 60 * 1000))
    return `${days}天前`
  }
  
  // 超过7天显示日期
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hour = String(date.getHours()).padStart(2, '0')
  const minute = String(date.getMinutes()).padStart(2, '0')
  return `${month}-${day} ${hour}:${minute}`
}
</script>

<style lang="scss" scoped>
.notification-panel {
  display: flex;
  flex-direction: column;
  
  .panel-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px;
    border-bottom: 1px solid #ebeef5;
    
    .title {
      font-size: 16px;
      font-weight: 500;
      color: #303133;
    }
  }
  
  .panel-body {
    min-height: 200px;
    
    .loading-wrapper,
    .empty-wrapper {
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      padding: 40px 0;
      color: #909399;
      
      span {
        margin-top: 12px;
        font-size: 14px;
      }
    }
    
    .notification-list {
      .notification-item {
        display: flex;
        align-items: flex-start;
        padding: 12px 16px;
        cursor: pointer;
        transition: background-color 0.3s;
        position: relative;
        
        &:hover {
          background-color: #f5f7fa;
          
          .mark-read-btn {
            opacity: 1;
          }
        }
        
        &.unread {
          background-color: #f0f9ff;
          
          &:hover {
            background-color: #e6f4ff;
          }
        }
        
        &:not(:last-child) {
          border-bottom: 1px solid #f0f0f0;
        }
        
        .item-icon {
          flex-shrink: 0;
          width: 32px;
          height: 32px;
          border-radius: 50%;
          display: flex;
          align-items: center;
          justify-content: center;
          margin-right: 12px;
        }
        
        .item-content {
          flex: 1;
          min-width: 0;
          
          .item-header {
            display: flex;
            align-items: center;
            justify-content: space-between;
            margin-bottom: 4px;
            
            .item-title {
              font-size: 14px;
              font-weight: 500;
              color: #303133;
            }
            
            .item-time {
              font-size: 12px;
              color: #909399;
              flex-shrink: 0;
              margin-left: 8px;
            }
          }
          
          .item-body {
            margin-bottom: 4px;
            
            .item-text {
              font-size: 13px;
              color: #606266;
              display: -webkit-box;
              -webkit-line-clamp: 2;
              -webkit-box-orient: vertical;
              overflow: hidden;
              text-overflow: ellipsis;
            }
          }
          
          .item-footer {
            .complaint-no {
              font-size: 12px;
              color: #909399;
            }
          }
        }
        
        .unread-dot {
          position: absolute;
          top: 16px;
          right: 16px;
          width: 8px;
          height: 8px;
          border-radius: 50%;
          background-color: #f56c6c;
        }
        
        .mark-read-btn {
          position: absolute;
          bottom: 12px;
          right: 16px;
          opacity: 0;
          transition: opacity 0.3s;
        }
      }
    }
  }
  
  .panel-footer {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 12px 16px;
    border-top: 1px solid #ebeef5;
  }
}
</style>
