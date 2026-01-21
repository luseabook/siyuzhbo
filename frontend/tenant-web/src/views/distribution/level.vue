<template>
  <div class="promoter-level-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>推广员等级管理</span>
          <el-button type="primary" @click="handleCreate">
            <el-icon><Plus /></el-icon>
            新增等级
          </el-button>
        </div>
      </template>

      <el-alert
        type="info"
        :closable="false"
        show-icon
        style="margin-bottom: 20px"
      >
        <template #title>
          推广员等级用于配置不同等级的佣金比例和升级条件。等级越高，佣金比例通常越高。
        </template>
      </el-alert>

      <!-- 数据表格 -->
      <el-table :data="levels" v-loading="loading" border>
        <el-table-column prop="sort_order" label="排序" width="80" align="center" />
        <el-table-column label="等级信息" min-width="180">
          <template #default="{ row }">
            <div class="level-info">
              <el-avatar v-if="row.icon" :size="40" :src="row.icon" />
              <el-avatar v-else :size="40" style="background-color: #409eff">
                {{ row.name[0] }}
              </el-avatar>
              <div class="info-text">
                <div class="name">{{ row.name }}</div>
                <div class="id">ID: {{ row.id }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="一级佣金" width="120" align="center">
          <template #default="{ row }">
            <span class="commission-rate">{{ row.commission_rate_1 }}%</span>
          </template>
        </el-table-column>
        <el-table-column label="二级佣金" width="120" align="center">
          <template #default="{ row }">
            <span class="commission-rate">{{ row.commission_rate_2 }}%</span>
          </template>
        </el-table-column>
        <el-table-column label="升级方式" width="140">
          <template #default="{ row }">
            <el-tag :type="getUpgradeTypeTagType(row.upgrade_type)" size="small">
              {{ getUpgradeTypeLabel(row.upgrade_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="升级条件" width="150">
          <template #default="{ row }">
            <span v-if="row.upgrade_type === 'sales'">
              销售额 ≥ ¥{{ row.upgrade_sales?.toFixed(2) || '0.00' }}
            </span>
            <span v-else-if="row.upgrade_type === 'orders'">
              订单数 ≥ {{ row.upgrade_orders || 0 }}单
            </span>
            <span v-else-if="row.upgrade_type === 'sub_count'">
              下级人数 ≥ {{ row.upgrade_sub_count || 0 }}人
            </span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="推广员数" width="100" align="center">
          <template #default="{ row }">
            <el-tag type="info" size="small">{{ row.promoter_count || 0 }}人</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleEdit(row)">
              编辑
            </el-button>
            <el-button
              type="danger"
              link
              size="small"
              :disabled="row.promoter_count > 0"
              @click="handleDelete(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 空状态 -->
      <el-empty v-if="!loading && levels.length === 0" description="暂无推广员等级">
        <el-button type="primary" @click="handleCreate">新增等级</el-button>
      </el-empty>
    </el-card>

    <!-- 新增/编辑弹窗 -->
    <PromoterLevelForm
      v-model="formVisible"
      :level-id="currentLevelId"
      @success="onFormSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import PromoterLevelForm from '@/components/distribution/PromoterLevelForm.vue'
import {
  getPromoterLevels,
  deletePromoterLevel,
  getUpgradeTypeLabel,
  type PromoterLevel
} from '@/api/distribution'

// Data
const levels = ref<PromoterLevel[]>([])
const loading = ref(false)

// Form dialog
const formVisible = ref(false)
const currentLevelId = ref<string | undefined>()

// Load levels
async function loadLevels() {
  loading.value = true
  try {
    const res = await getPromoterLevels()
    levels.value = res.items || []
  } catch (error: any) {
    ElMessage.error(error.message || '加载等级列表失败')
  } finally {
    loading.value = false
  }
}

// Get upgrade type tag type
function getUpgradeTypeTagType(type: string): 'primary' | 'success' | 'warning' | 'info' {
  const types: Record<string, 'primary' | 'success' | 'warning' | 'info'> = {
    sales: 'success',
    orders: 'primary',
    sub_count: 'warning',
    manual: 'info'
  }
  return types[type] || 'info'
}

// Create
function handleCreate() {
  currentLevelId.value = undefined
  formVisible.value = true
}

// Edit
function handleEdit(row: PromoterLevel) {
  currentLevelId.value = row.id
  formVisible.value = true
}

// Delete
async function handleDelete(row: PromoterLevel) {
  if (row.promoter_count > 0) {
    ElMessage.warning('该等级下有推广员，无法删除')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要删除等级"${row.name}"吗？此操作不可恢复。`,
      '删除确认',
      {
        confirmButtonText: '确定删除',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deletePromoterLevel(row.id)
    ElMessage.success('删除成功')
    loadLevels()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '删除失败')
    }
  }
}

// Form success callback
function onFormSuccess() {
  loadLevels()
}

onMounted(() => {
  loadLevels()
})
</script>

<style scoped>
.promoter-level-list {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.level-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.info-text {
  flex: 1;
  min-width: 0;
}

.info-text .name {
  font-weight: 500;
  color: #303133;
}

.info-text .id {
  font-size: 12px;
  color: #909399;
}

.commission-rate {
  font-weight: 600;
  color: #e6a23c;
}

.text-muted {
  color: #909399;
}
</style>
