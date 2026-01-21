<template>
  <el-dialog
    v-model="dialogVisible"
    title="提现详情"
    width="600px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div v-if="withdraw" class="withdraw-detail">
      <!-- 推广员信息 -->
      <div class="section-title">推广员信息</div>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="推广员" :span="2">
          <div class="promoter-info">
            <el-avatar :src="withdraw.promoter_avatar" :size="40" />
            <div class="promoter-text">
              <span class="name">{{ withdraw.promoter_name || '-' }}</span>
              <span class="phone">{{ withdraw.promoter_phone || '' }}</span>
            </div>
          </div>
        </el-descriptions-item>
      </el-descriptions>

      <!-- 提现信息 -->
      <div class="section-title">提现信息</div>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="提现ID" :span="2">
          {{ withdraw.id }}
        </el-descriptions-item>
        <el-descriptions-item label="提现金额">
          <span class="amount">¥{{ formatMoney(withdraw.amount) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getWithdrawStatusType(withdraw.status)" size="small">
            {{ getWithdrawStatusLabel(withdraw.status) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="申请时间" :span="2">
          {{ formatDateTime(withdraw.created_at) }}
        </el-descriptions-item>
      </el-descriptions>

      <!-- 审核信息 -->
      <div class="section-title">审核信息</div>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="审核人">
          <span v-if="withdraw.reviewed_by">{{ withdraw.reviewed_by }}</span>
          <span v-else class="text-muted">-</span>
        </el-descriptions-item>
        <el-descriptions-item label="审核时间">
          <span v-if="withdraw.reviewed_at">{{ formatDateTime(withdraw.reviewed_at) }}</span>
          <span v-else class="text-muted">-</span>
        </el-descriptions-item>
        <el-descriptions-item v-if="withdraw.remark" label="审核备注" :span="2">
          {{ withdraw.remark }}
        </el-descriptions-item>
        <el-descriptions-item v-if="withdraw.reject_reason" label="拒绝原因" :span="2">
          <span class="text-danger">{{ withdraw.reject_reason }}</span>
        </el-descriptions-item>
      </el-descriptions>

      <!-- 打款信息 -->
      <template v-if="withdraw.status === 'paid' || withdraw.payment_proof">
        <div class="section-title">打款信息</div>
        <el-descriptions :column="2" border>
          <el-descriptions-item label="打款时间" :span="2">
            <span v-if="withdraw.paid_at">{{ formatDateTime(withdraw.paid_at) }}</span>
            <span v-else class="text-muted">-</span>
          </el-descriptions-item>
          <el-descriptions-item v-if="withdraw.payment_proof" label="打款凭证" :span="2">
            <el-image
              :src="withdraw.payment_proof"
              :preview-src-list="[withdraw.payment_proof]"
              preview-teleported
              fit="contain"
              style="width: 150px; height: 150px"
            />
          </el-descriptions-item>
        </el-descriptions>
      </template>

      <!-- 状态说明 -->
      <div class="status-info" v-if="withdraw.status === 'pending'">
        <el-alert
          title="该提现申请待审核"
          type="warning"
          description="请审核该提现申请，通过后可进行打款操作。"
          :closable="false"
          show-icon
        />
      </div>
      <div class="status-info" v-else-if="withdraw.status === 'approved'">
        <el-alert
          title="该提现申请已通过审核"
          type="success"
          description="请完成线下打款后，点击打款按钮标记为已打款。"
          :closable="false"
          show-icon
        />
      </div>
      <div class="status-info" v-else-if="withdraw.status === 'rejected'">
        <el-alert
          title="该提现申请已被拒绝"
          type="error"
          :description="`拒绝原因：${withdraw.reject_reason || '无'}`"
          :closable="false"
          show-icon
        />
      </div>
      <div class="status-info" v-else-if="withdraw.status === 'paid'">
        <el-alert
          title="该提现申请已完成打款"
          type="info"
          description="提现流程已完成。"
          :closable="false"
          show-icon
        />
      </div>
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">关闭</el-button>
        <el-button 
          v-if="withdraw?.status === 'pending'"
          type="primary" 
          @click="handleAudit"
        >
          审核
        </el-button>
        <el-button 
          v-if="withdraw?.status === 'approved'"
          type="warning" 
          @click="handlePay"
        >
          打款
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  getWithdrawStatusLabel,
  getWithdrawStatusType,
  type Withdraw
} from '@/api/withdraw'

const props = defineProps<{
  visible: boolean
  withdraw: Withdraw | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'audit'): void
  (e: 'pay'): void
}>()

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

function formatMoney(value: number): string {
  return (value || 0).toFixed(2)
}

function formatDateTime(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

function handleClose() {
  emit('update:visible', false)
}

function handleAudit() {
  emit('audit')
}

function handlePay() {
  emit('pay')
}
</script>

<style scoped>
.withdraw-detail {
  padding: 0 10px;
}

.section-title {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
  margin: 20px 0 10px;
  padding-left: 10px;
  border-left: 3px solid #409eff;
}

.section-title:first-child {
  margin-top: 0;
}

.promoter-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.promoter-text {
  display: flex;
  flex-direction: column;
}

.promoter-text .name {
  font-weight: 500;
  color: #303133;
}

.promoter-text .phone {
  font-size: 12px;
  color: #909399;
}

.amount {
  font-size: 18px;
  font-weight: bold;
  color: #409eff;
}

.text-muted {
  color: #909399;
}

.text-danger {
  color: #f56c6c;
}

.status-info {
  margin-top: 20px;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
