<template>
  <el-dialog
    v-model="dialogVisible"
    title="佣金详情"
    width="600px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div v-if="commission" class="commission-detail">
      <!-- 基本信息 -->
      <el-descriptions :column="2" border>
        <el-descriptions-item label="佣金ID" :span="2">
          {{ commission.id }}
        </el-descriptions-item>
        <el-descriptions-item label="订单号">
          <el-link type="primary" @click="viewOrder">
            {{ commission.order_no || '-' }}
          </el-link>
        </el-descriptions-item>
        <el-descriptions-item label="推广员">
          {{ commission.promoter_name || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="佣金等级">
          <el-tag :type="getCommissionLevelType(commission.level)" size="small">
            {{ getCommissionLevelLabel(commission.level) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getCommissionStatusType(commission.status)" size="small">
            {{ getCommissionStatusLabel(commission.status) }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>

      <!-- 金额信息 -->
      <div class="section-title">金额信息</div>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="订单金额">
          <span class="money">¥{{ formatMoney(commission.order_amount) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="佣金比例">
          <span class="rate">{{ commission.commission_rate }}%</span>
        </el-descriptions-item>
        <el-descriptions-item label="佣金金额" :span="2">
          <span class="money highlight">¥{{ formatMoney(commission.commission_amount) }}</span>
        </el-descriptions-item>
      </el-descriptions>

      <!-- 时间信息 -->
      <div class="section-title">时间信息</div>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="创建时间">
          {{ formatDateTime(commission.created_at) }}
        </el-descriptions-item>
        <el-descriptions-item label="结算时间">
          <span v-if="commission.settled_at">{{ formatDateTime(commission.settled_at) }}</span>
          <span v-else class="text-muted">未结算</span>
        </el-descriptions-item>
      </el-descriptions>

      <!-- 状态说明 -->
      <div class="status-info" v-if="commission.status === 'pending'">
        <el-alert
          title="该佣金待结算"
          type="warning"
          description="订单完成后，可以对该佣金进行结算操作。结算后佣金将计入推广员可提现余额。"
          :closable="false"
          show-icon
        />
      </div>
      <div class="status-info" v-else-if="commission.status === 'rollback'">
        <el-alert
          title="该佣金已回滚"
          type="error"
          description="由于订单退款，该佣金已被回滚，不再计入推广员收益。"
          :closable="false"
          show-icon
        />
      </div>
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">关闭</el-button>
        <el-button 
          v-if="commission?.status === 'pending'"
          type="primary" 
          @click="handleSettle"
          :loading="settleLoading"
        >
          结算
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  settleCommission,
  getCommissionStatusLabel,
  getCommissionStatusType,
  getCommissionLevelLabel,
  getCommissionLevelType,
  type Commission
} from '@/api/commission'

const props = defineProps<{
  visible: boolean
  commission: Commission | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'settle'): void
}>()

const router = useRouter()
const settleLoading = ref(false)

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

function viewOrder() {
  if (props.commission?.order_id) {
    router.push(`/order/detail/${props.commission.order_id}`)
    handleClose()
  }
}

async function handleSettle() {
  if (!props.commission) return

  try {
    await ElMessageBox.confirm(
      `确定要结算该笔佣金吗？\n推广员：${props.commission.promoter_name}\n佣金金额：¥${formatMoney(props.commission.commission_amount)}`,
      '确认结算',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    settleLoading.value = true
    await settleCommission(props.commission.id)
    ElMessage.success('结算成功')
    emit('settle')
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to settle commission:', error)
      ElMessage.error('结算失败')
    }
  } finally {
    settleLoading.value = false
  }
}
</script>

<style scoped>
.commission-detail {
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

.money {
  font-weight: 500;
  color: #303133;
}

.money.highlight {
  font-size: 18px;
  color: #409eff;
}

.rate {
  font-weight: 500;
  color: #67c23a;
}

.text-muted {
  color: #909399;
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
