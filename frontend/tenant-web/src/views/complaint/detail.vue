<template>
  <div class="complaint-detail-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <el-button @click="goBack" :icon="ArrowLeft">返回列表</el-button>
      <h2>投诉详情 #{{ complaint?.complaint_id || '' }}</h2>
      <div class="header-actions">
        <el-button
          v-if="complaint && !complaint.is_read"
          type="info"
          size="small"
          @click="handleMarkAsRead"
        >
          标记已读
        </el-button>
      </div>
    </div>

    <!-- 主要内容区域 - 分栏布局 -->
    <!-- Requirements: 15.1, 15.2 -->
    <div v-loading="loading" class="detail-content">
      <el-row :gutter="20">
        <!-- 左侧：投诉信息和关联订单 -->
        <el-col :span="12">
          <!-- 投诉详情组件 -->
          <ComplaintDetail :complaint="complaint" />

          <!-- 关联订单退款卡片 -->
          <OrderRefundCard
            v-if="complaint?.orders && complaint.orders.length > 0"
            ref="orderRefundCardRef"
            :orders="complaint.orders"
            class="mt-20"
            @refund="handleRefund"
          />

          <!-- 操作日志 -->
          <el-card v-if="complaint?.operation_logs && complaint.operation_logs.length > 0" class="operation-logs-card mt-20">
            <template #header>
              <span>操作日志</span>
            </template>
            <el-timeline>
              <el-timeline-item
                v-for="log in complaint.operation_logs"
                :key="log.id"
                :timestamp="formatTime(log.created_at)"
                :type="log.operation_result === 'success' ? 'success' : 'danger'"
              >
                <div class="log-item">
                  <span class="log-operator">{{ log.operator_name }}</span>
                  <el-tag size="small" type="info">{{ getOperationTypeLabel(log.operation_type) }}</el-tag>
                  <span v-if="log.operation_content" class="log-content">{{ log.operation_content }}</span>
                </div>
              </el-timeline-item>
            </el-timeline>
          </el-card>
        </el-col>

        <!-- 右侧：协商历史和回复表单 -->
        <el-col :span="12">
          <!-- 协商历史组件 -->
          <NegotiationHistory
            :records="negotiationHistory"
            :loading="historyLoading"
            @refresh="loadNegotiationHistory"
          />

          <!-- 回复表单组件 -->
          <ResponseForm
            v-if="complaint && complaint.complaint_state !== 'PROCESSED'"
            ref="responseFormRef"
            class="mt-20"
            :disabled="loading"
            :submitting="submitting"
            :completing="completing"
            @submit="handleResponse"
            @complete="handleComplete"
          />

          <!-- 已处理提示 -->
          <el-card v-else-if="complaint?.complaint_state === 'PROCESSED'" class="processed-card mt-20">
            <div class="processed-content">
              <el-icon class="processed-icon"><CircleCheck /></el-icon>
              <div class="processed-text">
                <h4>投诉已处理完成</h4>
                <p v-if="complaint.completed_at">
                  完成时间: {{ formatTime(complaint.completed_at) }}
                </p>
                <p v-if="complaint.completed_by_name">
                  处理人: {{ complaint.completed_by_name }}
                </p>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * 投诉详情页面
 * 
 * 功能：
 * - 展示投诉详细信息
 * - 展示协商历史
 * - 回复投诉
 * - 标记完成
 * - 发起退款
 * 
 * Requirements: 15.1, 15.2
 */

import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, CircleCheck } from '@element-plus/icons-vue'
import { useComplaintStore } from '@/store/complaint'
import type { ComplaintDetail as ComplaintDetailType, NegotiationRecord, ComplaintOrder, OperationType } from '@/api/complaint'
import { getOperationTypeLabel as getOpTypeLabel } from '@/api/complaint'
import {
  ComplaintDetail,
  NegotiationHistory,
  ResponseForm,
  OrderRefundCard
} from '@/components/complaint'

const route = useRoute()
const router = useRouter()
const complaintStore = useComplaintStore()

// 组件引用
const responseFormRef = ref<InstanceType<typeof ResponseForm> | null>(null)
const orderRefundCardRef = ref<InstanceType<typeof OrderRefundCard> | null>(null)

// 状态
const loading = ref(false)
const historyLoading = ref(false)
const submitting = ref(false)
const completing = ref(false)
const negotiationHistory = ref<NegotiationRecord[]>([])

// 计算属性
const complaint = computed<ComplaintDetailType | null>(() => complaintStore.currentComplaint)

// 格式化时间
function formatTime(time?: string): string {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

// 获取操作类型标签
function getOperationTypeLabel(type: string): string {
  return getOpTypeLabel(type as OperationType)
}

// 返回列表
function goBack() {
  router.push('/complaint')
}

// 加载投诉详情
async function loadComplaint() {
  const id = route.params.id as string
  if (!id) {
    ElMessage.error('投诉ID不存在')
    router.push('/complaint')
    return
  }

  loading.value = true
  try {
    await complaintStore.fetchComplaintDetail(id)
    // 同时加载协商历史
    await loadNegotiationHistory()
  } catch (error) {
    console.error('加载投诉详情失败:', error)
    ElMessage.error('加载投诉详情失败')
  } finally {
    loading.value = false
  }
}

// 加载协商历史
async function loadNegotiationHistory() {
  const id = route.params.id as string
  if (!id) return

  historyLoading.value = true
  try {
    await complaintStore.fetchNegotiationHistory(id)
    negotiationHistory.value = complaintStore.negotiationHistory || []
  } catch (error) {
    console.error('加载协商历史失败:', error)
  } finally {
    historyLoading.value = false
  }
}

// 标记已读
async function handleMarkAsRead() {
  if (!complaint.value) return
  
  try {
    await complaintStore.markComplaintAsRead(complaint.value.id)
    ElMessage.success('已标记为已读')
  } catch (error) {
    console.error('标记已读失败:', error)
  }
}

// 回复投诉
async function handleResponse(content: string) {
  if (!complaint.value) return

  submitting.value = true
  try {
    await complaintStore.submitResponse(complaint.value.id, content)
    ElMessage.success('回复成功')
    
    // 清空表单
    responseFormRef.value?.clearForm()
    
    // 刷新协商历史
    await loadNegotiationHistory()
  } catch (error) {
    console.error('回复失败:', error)
    ElMessage.error('回复失败')
  } finally {
    submitting.value = false
  }
}

// 标记完成
async function handleComplete() {
  if (!complaint.value) return

  try {
    await ElMessageBox.confirm(
      '确定要标记该投诉为已完成吗？',
      '标记完成',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    completing.value = true
    await complaintStore.markComplete(complaint.value.id)
    ElMessage.success('操作成功')
    
    // 刷新详情
    await loadComplaint()
  } catch (error) {
    // 用户取消或操作失败
    if (error !== 'cancel') {
      console.error('标记完成失败:', error)
      ElMessage.error('操作失败')
    }
  } finally {
    completing.value = false
  }
}

// 发起退款
async function handleRefund(order: ComplaintOrder) {
  if (!complaint.value || !order.order_id) {
    ElMessage.warning('订单信息不完整，无法发起退款')
    return
  }

  try {
    await complaintStore.submitRefund(complaint.value.id, order.order_id)
    ElMessage.success('退款申请已提交')
    
    // 重置退款状态
    orderRefundCardRef.value?.resetRefundingState()
    
    // 刷新详情
    await loadComplaint()
  } catch (error) {
    console.error('发起退款失败:', error)
    ElMessage.error('发起退款失败')
    orderRefundCardRef.value?.resetRefundingState()
  }
}

// 生命周期
onMounted(() => {
  loadComplaint()
})

onUnmounted(() => {
  // 清理当前投诉详情
  complaintStore.clearCurrentComplaint()
})
</script>

<style scoped lang="scss">
.complaint-detail-page {
  padding: 20px;
  min-height: 100%;
  background: #f5f7fa;
}

.page-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 20px;
  padding: 16px;
  background: #fff;
  border-radius: 4px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);

  h2 {
    margin: 0;
    flex: 1;
    font-size: 18px;
    color: #303133;
  }

  .header-actions {
    display: flex;
    gap: 8px;
  }
}

.detail-content {
  min-height: 400px;

  .el-col {
    display: flex;
    flex-direction: column;
  }
}

.mt-20 {
  margin-top: 20px;
}

.operation-logs-card {
  .log-item {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;

    .log-operator {
      font-weight: 500;
      color: #303133;
    }

    .log-content {
      color: #606266;
      font-size: 13px;
    }
  }
}

.processed-card {
  .processed-content {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 20px;

    .processed-icon {
      font-size: 48px;
      color: #67c23a;
    }

    .processed-text {
      h4 {
        margin: 0 0 8px;
        color: #67c23a;
        font-size: 16px;
      }

      p {
        margin: 4px 0;
        color: #909399;
        font-size: 13px;
      }
    }
  }
}
</style>
