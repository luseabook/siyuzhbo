<template>
  <el-card class="negotiation-history-card">
    <template #header>
      <div class="card-header">
        <span>协商历史</span>
        <el-button
          v-if="records.length > 0"
          type="primary"
          link
          size="small"
          @click="handleRefresh"
        >
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </template>

    <div v-if="loading" class="loading-container">
      <el-icon class="is-loading"><Loading /></el-icon>
      <span>加载中...</span>
    </div>

    <div v-else-if="records.length === 0" class="empty-container">
      <el-empty description="暂无协商记录" :image-size="60" />
    </div>

    <el-timeline v-else class="history-timeline">
      <el-timeline-item
        v-for="record in sortedRecords"
        :key="record.log_id"
        :timestamp="formatTime(record.operate_time)"
        :type="getTimelineType(record.operator)"
        :hollow="false"
        placement="top"
      >
        <div class="history-item">
          <div class="history-header">
            <span class="operator-badge" :class="getOperatorClass(record.operator)">
              {{ getOperatorIcon(record.operator) }} {{ record.operator }}
            </span>
            <el-tag size="small" type="info">{{ record.operate_type }}</el-tag>
          </div>
          <div class="history-content">
            {{ record.operate_details }}
          </div>
          <div v-if="record.image_list && record.image_list.length > 0" class="history-images">
            <el-image
              v-for="(img, idx) in record.image_list"
              :key="idx"
              :src="img"
              :preview-src-list="record.image_list"
              :initial-index="idx"
              fit="cover"
              class="history-image"
              :preview-teleported="true"
            >
              <template #error>
                <div class="image-error">
                  <el-icon><Picture /></el-icon>
                </div>
              </template>
            </el-image>
          </div>
        </div>
      </el-timeline-item>
    </el-timeline>
  </el-card>
</template>

<script setup lang="ts">
/**
 * 协商历史组件
 * 
 * 功能：
 * - 展示投诉协商历史记录
 * - 按时间顺序排列（升序）
 * - 区分不同操作方（用户/商户/平台）
 * - 支持图片展示
 * 
 * Requirements: 3.1, 3.2, 3.3, 15.2
 */

import { computed } from 'vue'
import { Refresh, Loading, Picture } from '@element-plus/icons-vue'
import type { NegotiationRecord } from '@/api/complaint'

interface Props {
  records: NegotiationRecord[]
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  loading: false
})

const emit = defineEmits<{
  (e: 'refresh'): void
}>()

// 按时间升序排列的记录
// Property 13: Negotiation History Chronological Order
// *For any* negotiation history response, the records SHALL be sorted by operate_time in ascending order.
const sortedRecords = computed(() => {
  return [...props.records].sort((a, b) => {
    const timeA = new Date(a.operate_time).getTime()
    const timeB = new Date(b.operate_time).getTime()
    return timeA - timeB
  })
})

// 格式化时间
function formatTime(time: string): string {
  if (!time) return '-'
  const date = new Date(time)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// 获取时间线类型
function getTimelineType(operator: string): 'primary' | 'success' | 'warning' | 'info' {
  if (operator === '用户' || operator.includes('用户')) return 'primary'
  if (operator === '商户' || operator.includes('商户')) return 'success'
  if (operator === '平台客服' || operator.includes('平台')) return 'warning'
  return 'info'
}

// 获取操作方图标
function getOperatorIcon(operator: string): string {
  if (operator === '用户' || operator.includes('用户')) return '👤'
  if (operator === '商户' || operator.includes('商户')) return '🏪'
  if (operator === '平台客服' || operator.includes('平台')) return '📞'
  return '💬'
}

// 获取操作方样式类
function getOperatorClass(operator: string): string {
  if (operator === '用户' || operator.includes('用户')) return 'operator-user'
  if (operator === '商户' || operator.includes('商户')) return 'operator-merchant'
  if (operator === '平台客服' || operator.includes('平台')) return 'operator-platform'
  return 'operator-other'
}

// 刷新
function handleRefresh() {
  emit('refresh')
}
</script>

<style scoped lang="scss">
.negotiation-history-card {
  height: 100%;
  display: flex;
  flex-direction: column;

  :deep(.el-card__body) {
    flex: 1;
    overflow-y: auto;
    max-height: 400px;
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}

.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
  color: #909399;

  .el-icon {
    font-size: 24px;
    margin-bottom: 8px;
  }
}

.empty-container {
  padding: 20px;
}

.history-timeline {
  padding: 10px 0;
}

.history-item {
  .history-header {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;
  }

  .operator-badge {
    font-weight: 600;
    font-size: 13px;
    padding: 2px 8px;
    border-radius: 4px;

    &.operator-user {
      background: #ecf5ff;
      color: #409eff;
    }

    &.operator-merchant {
      background: #f0f9eb;
      color: #67c23a;
    }

    &.operator-platform {
      background: #fdf6ec;
      color: #e6a23c;
    }

    &.operator-other {
      background: #f4f4f5;
      color: #909399;
    }
  }

  .history-content {
    color: #606266;
    line-height: 1.6;
    white-space: pre-wrap;
    word-break: break-word;
    padding: 8px 12px;
    background: #f5f7fa;
    border-radius: 4px;
  }

  .history-images {
    margin-top: 8px;
    display: flex;
    flex-wrap: wrap;
    gap: 4px;

    .history-image {
      width: 60px;
      height: 60px;
      border-radius: 4px;
      cursor: pointer;
      border: 1px solid #e4e7ed;

      &:hover {
        border-color: #409eff;
      }
    }

    .image-error {
      width: 100%;
      height: 100%;
      display: flex;
      align-items: center;
      justify-content: center;
      background: #f5f7fa;
      color: #909399;
    }
  }
}
</style>
