<template>
  <div class="merchant-account-list">
    <div class="list-header">
      <span class="title">商户号列表</span>
      <el-button type="primary" size="small" @click="handleAdd">
        <el-icon><Plus /></el-icon>
        添加商户号
      </el-button>
    </div>

    <el-table
      v-loading="loading"
      :data="merchants"
      stripe
      class="merchant-table"
    >
      <el-table-column label="商户名称" prop="name" min-width="120">
        <template #default="{ row }">
          <div class="merchant-name">
            <span>{{ row.name }}</span>
            <el-tag v-if="isNewMerchant(row)" size="small" type="warning">新号</el-tag>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="商户号" prop="mch_id" min-width="120" />

      <el-table-column label="AppID" prop="app_id" min-width="140">
        <template #default="{ row }">
          <span class="masked-text">{{ maskText(row.app_id) }}</span>
        </template>
      </el-table-column>

      <el-table-column label="权重" prop="weight" width="80" align="center" />

      <el-table-column label="状态" width="100" align="center">
        <template #default="{ row }">
          <el-switch
            v-model="row.enabled"
            :loading="row._switching"
            @change="handleToggleEnabled(row)"
          />
        </template>
      </el-table-column>

      <el-table-column label="健康状态" width="120" align="center">
        <template #default="{ row }">
          <div class="health-status">
            <el-tag
              :type="getHealthTagType(row.stats)"
              size="small"
            >
              {{ getHealthText(row.stats) }}
            </el-tag>
            <span v-if="row.stats" class="success-rate">
              {{ formatSuccessRate(row.stats.success_rate) }}
            </span>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="今日统计" min-width="150">
        <template #default="{ row }">
          <div v-if="row.stats" class="stats-info">
            <span>交易: {{ row.stats.total_count }}笔</span>
            <span class="divider">|</span>
            <span>成功: {{ row.stats.success_count }}笔</span>
          </div>
          <span v-else class="no-stats">暂无数据</span>
        </template>
      </el-table-column>

      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link size="small" @click="handleEdit(row)">
            编辑
          </el-button>
          <el-button type="primary" link size="small" @click="handleViewStats(row)">
            统计
          </el-button>
          <el-button type="primary" link size="small" @click="handleTest(row)" :loading="row._testing">
            测试
          </el-button>
          <el-button type="danger" link size="small" @click="handleDelete(row)">
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <div v-if="merchants.length === 0 && !loading" class="empty-state">
      <el-empty description="暂无商户号，点击上方按钮添加">
        <el-button type="primary" @click="handleAdd">添加商户号</el-button>
      </el-empty>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import type { MerchantAccount, MerchantPaymentStats } from '@/api/merchantAccount'

interface MerchantWithStats extends MerchantAccount {
  stats?: MerchantPaymentStats
  _switching?: boolean
  _testing?: boolean
}

const props = defineProps<{
  merchants: MerchantWithStats[]
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'add'): void
  (e: 'edit', merchant: MerchantAccount): void
  (e: 'delete', merchant: MerchantAccount): void
  (e: 'toggle-enabled', merchant: MerchantAccount, enabled: boolean): void
  (e: 'test', merchant: MerchantAccount): void
  (e: 'view-stats', merchant: MerchantAccount): void
}>()

// Check if merchant is new (created within 7 days)
function isNewMerchant(merchant: MerchantAccount): boolean {
  if (!merchant.created_at) return false
  const createdDate = new Date(merchant.created_at)
  const now = new Date()
  const diffDays = Math.floor((now.getTime() - createdDate.getTime()) / (1000 * 60 * 60 * 24))
  return diffDays <= 7
}

// Mask sensitive text
function maskText(text: string): string {
  if (!text || text.length <= 8) return text
  return text.substring(0, 4) + '****' + text.substring(text.length - 4)
}

// Get health tag type based on stats
function getHealthTagType(stats?: MerchantPaymentStats): 'success' | 'warning' | 'danger' | 'info' {
  if (!stats || stats.total_count === 0) return 'info'
  if (stats.success_rate >= 0.95) return 'success'
  if (stats.success_rate >= 0.80) return 'warning'
  return 'danger'
}

// Get health text
function getHealthText(stats?: MerchantPaymentStats): string {
  if (!stats || stats.total_count === 0) return '无数据'
  if (stats.success_rate >= 0.95) return '健康'
  if (stats.success_rate >= 0.80) return '一般'
  return '异常'
}

// Format success rate
function formatSuccessRate(rate?: number): string {
  if (rate === undefined || rate === null) return ''
  return `${(rate * 100).toFixed(1)}%`
}

function handleAdd() {
  emit('add')
}

function handleEdit(merchant: MerchantAccount) {
  emit('edit', merchant)
}

function handleViewStats(merchant: MerchantAccount) {
  emit('view-stats', merchant)
}

function handleTest(merchant: MerchantWithStats) {
  emit('test', merchant)
}

async function handleToggleEnabled(merchant: MerchantWithStats) {
  emit('toggle-enabled', merchant, merchant.enabled)
}

async function handleDelete(merchant: MerchantAccount) {
  try {
    await ElMessageBox.confirm(
      `确定要删除商户号「${merchant.name}」吗？删除后将无法使用该商户号进行收款，但已有的支付记录不受影响。`,
      '删除确认',
      {
        confirmButtonText: '确定删除',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    emit('delete', merchant)
  } catch {
    // User cancelled
  }
}
</script>

<style scoped>
.merchant-account-list {
  background: #fff;
  border-radius: 4px;
}

.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.list-header .title {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.merchant-table {
  width: 100%;
}

.merchant-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.masked-text {
  font-family: monospace;
  color: #606266;
}

.health-status {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.success-rate {
  font-size: 12px;
  color: #909399;
}

.stats-info {
  font-size: 13px;
  color: #606266;
}

.stats-info .divider {
  margin: 0 8px;
  color: #dcdfe6;
}

.no-stats {
  font-size: 13px;
  color: #909399;
}

.empty-state {
  padding: 40px 0;
}
</style>
