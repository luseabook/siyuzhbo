<template>
  <el-card class="complaint-detail-card">
    <template #header>
      <div class="card-header">
        <span>投诉信息</span>
        <el-tag :type="statusType" size="small">{{ statusText }}</el-tag>
      </div>
    </template>

    <el-descriptions :column="1" border size="small">
      <el-descriptions-item label="投诉单号">
        <span class="complaint-id">{{ complaint?.complaint_id || '-' }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="投诉时间">
        {{ formatTime(complaint?.complaint_time) }}
      </el-descriptions-item>
      <el-descriptions-item label="投诉类型">
        {{ complaint?.problem_description || '-' }}
      </el-descriptions-item>
      <el-descriptions-item label="用户电话">
        {{ complaint?.payer_phone || '-' }}
      </el-descriptions-item>
      <el-descriptions-item label="被诉商户号">
        {{ complaint?.complainted_mchid || '-' }}
      </el-descriptions-item>
      <el-descriptions-item label="处理人">
        {{ complaint?.assigned_operator_name || '未分配' }}
      </el-descriptions-item>
    </el-descriptions>

    <!-- SLA倒计时 -->
    <div v-if="complaint && complaint.complaint_state !== 'PROCESSED'" class="sla-section">
      <div class="sla-header">
        <span class="sla-label">SLA剩余时间</span>
        <span :class="['sla-value', slaStatusClass]">
          {{ slaIcon }} {{ slaText }}
        </span>
      </div>
      <el-progress
        :percentage="slaPercentage"
        :color="slaProgressColor"
        :stroke-width="8"
        :show-text="false"
      />
    </div>

    <!-- 投诉内容 -->
    <div class="complaint-content-section">
      <h4>投诉内容</h4>
      <div class="content-box">
        {{ complaint?.complaint_detail || '暂无投诉内容' }}
      </div>
    </div>

    <!-- 投诉图片 -->
    <div v-if="hasMedia" class="complaint-media-section">
      <h4>投诉图片</h4>
      <ImageViewer :media-list="complaint?.media_list || []" />
    </div>
  </el-card>
</template>

<script setup lang="ts">
/**
 * 投诉详情信息展示组件
 * 
 * 功能：
 * - 展示投诉基本信息
 * - 展示用户信息（掩码处理）
 * - 展示SLA倒计时
 * - 展示投诉内容
 * - 展示投诉图片
 * 
 * Requirements: 2.1, 2.5, 15.1
 */

import { computed } from 'vue'
import type { ComplaintDetail } from '@/api/complaint'
import {
  getComplaintStatusLabel,
  getComplaintStatusType,
  calculateSLARemaining,
  formatSLARemaining,
  getSLAStatus
} from '@/api/complaint'
import ImageViewer from './ImageViewer.vue'

interface Props {
  complaint: ComplaintDetail | null
}

const props = defineProps<Props>()

// 状态相关计算属性
const statusType = computed(() => {
  if (!props.complaint?.complaint_state) return 'info'
  return getComplaintStatusType(props.complaint.complaint_state)
})

const statusText = computed(() => {
  if (!props.complaint?.complaint_state) return '-'
  return getComplaintStatusLabel(props.complaint.complaint_state)
})

// SLA相关计算属性
const slaRemainingMs = computed(() => {
  if (!props.complaint?.sla_deadline) return 0
  return calculateSLARemaining(props.complaint.sla_deadline)
})

const slaStatus = computed(() => {
  if (!props.complaint) return 'normal'
  return getSLAStatus(props.complaint.sla_deadline, props.complaint.sla_breached)
})

const slaStatusClass = computed(() => {
  return `sla-${slaStatus.value}`
})

const slaIcon = computed(() => {
  switch (slaStatus.value) {
    case 'breached':
      return '❌'
    case 'warning':
      return '⚠️'
    default:
      return '✅'
  }
})

const slaText = computed(() => {
  if (props.complaint?.sla_breached || slaRemainingMs.value <= 0) {
    return '已超时'
  }
  return formatSLARemaining(slaRemainingMs.value)
})

const slaPercentage = computed(() => {
  if (!props.complaint?.sla_deadline) return 0
  if (props.complaint.sla_breached || slaRemainingMs.value <= 0) return 0
  
  // 假设SLA总时间为24小时
  const totalMs = 24 * 60 * 60 * 1000
  const percentage = (slaRemainingMs.value / totalMs) * 100
  return Math.min(100, Math.max(0, percentage))
})

const slaProgressColor = computed(() => {
  switch (slaStatus.value) {
    case 'breached':
      return '#f56c6c'
    case 'warning':
      return '#e6a23c'
    default:
      return '#67c23a'
  }
})

// 是否有媒体文件
const hasMedia = computed(() => {
  return props.complaint?.media_list && props.complaint.media_list.length > 0
})

// 格式化时间
function formatTime(time?: string): string {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}
</script>

<style scoped lang="scss">
.complaint-detail-card {
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .complaint-id {
    font-family: monospace;
    font-weight: 500;
  }
}

.sla-section {
  margin-top: 16px;
  padding: 12px;
  background: #f5f7fa;
  border-radius: 4px;

  .sla-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 8px;
  }

  .sla-label {
    font-size: 13px;
    color: #606266;
  }

  .sla-value {
    font-weight: 600;
    font-size: 14px;

    &.sla-normal {
      color: #67c23a;
    }

    &.sla-warning {
      color: #e6a23c;
    }

    &.sla-breached {
      color: #f56c6c;
    }
  }
}

.complaint-content-section {
  margin-top: 20px;

  h4 {
    margin: 0 0 10px;
    font-size: 14px;
    color: #303133;
  }

  .content-box {
    padding: 12px;
    background: #f5f7fa;
    border-radius: 4px;
    line-height: 1.6;
    color: #606266;
    white-space: pre-wrap;
    word-break: break-word;
  }
}

.complaint-media-section {
  margin-top: 20px;

  h4 {
    margin: 0 0 10px;
    font-size: 14px;
    color: #303133;
  }
}
</style>
