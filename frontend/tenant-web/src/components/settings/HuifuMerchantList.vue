<template>
  <div class="merchant-account-list">
    <div class="list-header">
      <span class="title">汇付商户号列表</span>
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

      <el-table-column label="商户号" prop="huifu_id" min-width="120" />
      <el-table-column label="系统号" prop="sys_id" min-width="120" />
      <el-table-column label="产品号" prop="product_id" min-width="100" />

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

      <el-table-column label="APP ID" prop="sub_appid" min-width="140">
        <template #default="{ row }">
          <span class="masked-text">{{ maskText(row.sub_appid) }}</span>
        </template>
      </el-table-column>

      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link size="small" @click="handleEdit(row)">
            编辑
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
import { ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import type { HuifuMerchantAccount } from '@/api/merchantAccount'

interface MerchantWithState extends HuifuMerchantAccount {
  _switching?: boolean
  _testing?: boolean
}

const props = defineProps<{
  merchants: MerchantWithState[]
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'add'): void
  (e: 'edit', merchant: HuifuMerchantAccount): void
  (e: 'delete', merchant: HuifuMerchantAccount): void
  (e: 'toggle-enabled', merchant: HuifuMerchantAccount, enabled: boolean): void
  (e: 'test', merchant: HuifuMerchantAccount): void
}>()

// Check if merchant is new (created within 7 days)
function isNewMerchant(merchant: HuifuMerchantAccount): boolean {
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

function handleAdd() {
  emit('add')
}

function handleEdit(merchant: HuifuMerchantAccount) {
  emit('edit', merchant)
}

function handleTest(merchant: MerchantWithState) {
  emit('test', merchant)
}

async function handleToggleEnabled(merchant: MerchantWithState) {
  emit('toggle-enabled', merchant, merchant.enabled)
}

async function handleDelete(merchant: HuifuMerchantAccount) {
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

.empty-state {
  padding: 40px 0;
}
</style>
