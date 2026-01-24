<template>
  <div class="payment-config">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>支付配置</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存配置</el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab" class="payment-tabs">
        <!-- 微信支付（多商户） Tab -->
        <el-tab-pane label="微信支付" name="wechat-multi">
          <!-- 商户号列表 -->
          <MerchantAccountList
            :merchants="merchantsWithStats"
            :loading="merchantsLoading"
            @add="handleAddMerchant"
            @edit="handleEditMerchant"
            @delete="handleDeleteMerchant"
            @toggle-enabled="handleToggleMerchantEnabled"
            @test="handleTestMerchant"
            @view-stats="handleViewMerchantStats"
          />

          <el-divider />

          <!-- 路由策略配置 -->
          <PaymentRouterConfig
            :config="routerConfig"
            :merchants="merchants"
            @update="handleRouterConfigUpdate"
            @update-weight="handleMerchantWeightUpdate"
          />

          <el-divider />

          <!-- 随机金额配置 -->
          <RandomAmountConfig
            :config="routerConfig"
            @update="handleRouterConfigUpdate"
          />

          <el-divider />

          <!-- 风控配置 -->
          <RiskControlConfig
            :config="routerConfig"
            @update="handleRouterConfigUpdate"
          />
        </el-tab-pane>

        <!-- 汇付天下（多商户） Tab -->
        <el-tab-pane label="汇付天下" name="huifu-multi">
          <!-- 汇付商户号列表 -->
          <HuifuMerchantList
            :merchants="huifuMerchants"
            :loading="huifuMerchantsLoading"
            @add="handleAddHuifuMerchant"
            @edit="handleEditHuifuMerchant"
            @delete="handleDeleteHuifuMerchant"
            @toggle-enabled="handleToggleHuifuMerchantEnabled"
            @test="handleTestHuifuMerchant"
          />

          <el-divider />

          <!-- 路由策略配置 -->
          <PaymentRouterConfig
            :config="routerConfig"
            :merchants="[]"
            @update="handleRouterConfigUpdate"
          />

          <el-divider />

          <!-- 随机金额配置 -->
          <RandomAmountConfig
            :config="routerConfig"
            @update="handleRouterConfigUpdate"
          />

          <el-divider />

          <!-- 风控配置 -->
          <RiskControlConfig
            :config="routerConfig"
            @update="handleRouterConfigUpdate"
          />
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 商户号表单弹窗 -->
    <MerchantAccountForm
      v-model:visible="merchantFormVisible"
      :merchant="editingMerchant"
      @submit="handleMerchantFormSubmit"
    />

    <!-- 汇付商户号表单弹窗 -->
    <HuifuMerchantForm
      v-model:visible="huifuMerchantFormVisible"
      :merchant="editingHuifuMerchant"
      @submit="handleHuifuMerchantFormSubmit"
    />

    <!-- 商户统计弹窗 -->
    <el-dialog v-model="statsDialogVisible" title="商户统计" width="600px">
      <div v-if="viewingMerchantStats" class="stats-content">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="商户名称">{{ viewingMerchantStats.merchant?.name }}</el-descriptions-item>
          <el-descriptions-item label="商户号">{{ viewingMerchantStats.merchant?.mch_id }}</el-descriptions-item>
          <el-descriptions-item label="今日交易">{{ viewingMerchantStats.stats?.total_count || 0 }} 笔</el-descriptions-item>
          <el-descriptions-item label="成功交易">{{ viewingMerchantStats.stats?.success_count || 0 }} 笔</el-descriptions-item>
          <el-descriptions-item label="成功率">{{ formatSuccessRate(viewingMerchantStats.stats?.success_rate) }}</el-descriptions-item>
          <el-descriptions-item label="今日金额">¥{{ formatAmount(viewingMerchantStats.stats?.total_amount) }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import MerchantAccountList from '@/components/settings/MerchantAccountList.vue'
import MerchantAccountForm from '@/components/settings/MerchantAccountForm.vue'
import HuifuMerchantList from '@/components/settings/HuifuMerchantList.vue'
import HuifuMerchantForm from '@/components/settings/HuifuMerchantForm.vue'
import PaymentRouterConfig from '@/components/settings/PaymentRouterConfig.vue'
import RandomAmountConfig from '@/components/settings/RandomAmountConfig.vue'
import RiskControlConfig from '@/components/settings/RiskControlConfig.vue'

import {
  getMerchantAccounts,
  createMerchantAccount,
  updateMerchantAccount,
  deleteMerchantAccount,
  setMerchantEnabled,
  testMerchantConnection,
  getRouterConfig,
  updateRouterConfig,
  getMerchantStats,
  getHuifuMerchantAccounts,
  createHuifuMerchantAccount,
  updateHuifuMerchantAccount,
  deleteHuifuMerchantAccount,
  setHuifuMerchantEnabled,
  testHuifuMerchantConnection,
  type MerchantAccount,
  type HuifuMerchantAccount,
  type CreateHuifuMerchantRequest,
  type UpdateHuifuMerchantRequest,
  type PaymentRouterConfig as RouterConfigType,
  type MerchantPaymentStats,
  type CreateMerchantAccountRequest,
  type UpdateMerchantAccountRequest
} from '@/api/merchantAccount'

interface MerchantWithStats extends MerchantAccount {
  stats?: MerchantPaymentStats
  _switching?: boolean
  _testing?: boolean
}

const alipayFormRef = ref<FormInstance>()
const huifuFormRef = ref<FormInstance>()
const loading = ref(false)
const saving = ref(false)
const activeTab = ref('wechat-multi')

// 多商户相关状态
const merchants = ref<MerchantAccount[]>([])
const merchantsLoading = ref(false)
const routerConfig = ref<Partial<RouterConfigType>>({})
const merchantFormVisible = ref(false)
const editingMerchant = ref<MerchantAccount | null>(null)
const statsDialogVisible = ref(false)
const viewingMerchantStats = ref<{ merchant: MerchantAccount | null; stats: MerchantPaymentStats | null }>({
  merchant: null,
  stats: null
})

// 汇付多商户状态
const huifuMerchants = ref<HuifuMerchantAccount[]>([])
const huifuMerchantsLoading = ref(false)
const huifuMerchantFormVisible = ref(false)
const editingHuifuMerchant = ref<HuifuMerchantAccount | null>(null)

// 带统计的商户列表
const merchantsWithStats = computed<MerchantWithStats[]>(() => {
  return merchants.value.map(m => ({
    ...m,
    stats: undefined,
    _switching: false,
    _testing: false
  }))
})

// ============ 加载数据 ============
async function loadMerchants() {
  merchantsLoading.value = true
  try {
    const res = await getMerchantAccounts()
    merchants.value = res.data || []
  } catch (error) {
    console.error('Failed to load merchants:', error)
    merchants.value = []
  } finally {
    merchantsLoading.value = false
  }
}

async function loadHuifuMerchants() {
  huifuMerchantsLoading.value = true
  try {
    const res = await getHuifuMerchantAccounts()
    huifuMerchants.value = res.data || []
  } catch (error) {
    console.error('Failed to load huifu merchants:', error)
    huifuMerchants.value = []
  } finally {
    huifuMerchantsLoading.value = false
  }
}

async function loadRouterConfig() {
  try {
    const res = await getRouterConfig()
    routerConfig.value = res.config || {}
  } catch (error) {
    console.error('Failed to load router config:', error)
  }
}

// ============ 商户号操作 ============
function handleAddMerchant() {
  editingMerchant.value = null
  merchantFormVisible.value = true
}

function handleEditMerchant(merchant: MerchantAccount) {
  editingMerchant.value = merchant
  merchantFormVisible.value = true
}

async function handleDeleteMerchant(merchant: MerchantAccount) {
  try {
    await deleteMerchantAccount(merchant.id)
    ElMessage.success('删除成功')
    await loadMerchants()
  } catch (error) {
    console.error('Failed to delete merchant:', error)
    ElMessage.error('删除失败')
  }
}

async function handleToggleMerchantEnabled(merchant: MerchantAccount, enabled: boolean) {
  try {
    await setMerchantEnabled(merchant.id, enabled)
    ElMessage.success(enabled ? '已启用' : '已禁用')
  } catch (error) {
    console.error('Failed to toggle merchant:', error)
    ElMessage.error('操作失败')
    await loadMerchants()
  }
}

async function handleTestMerchant(merchant: MerchantAccount) {
  try {
    const res = await testMerchantConnection(merchant.id)
    if (res.success) {
      ElMessage.success('连接测试成功')
    } else {
      ElMessage.error(res.message || '连接测试失败')
    }
  } catch (error) {
    console.error('Failed to test merchant:', error)
    ElMessage.error('连接测试失败')
  }
}

async function handleViewMerchantStats(merchant: MerchantAccount) {
  viewingMerchantStats.value = { merchant, stats: null }
  statsDialogVisible.value = true
  try {
    const res = await getMerchantStats(merchant.id)
    viewingMerchantStats.value.stats = res.stats
  } catch (error) {
    console.error('Failed to load merchant stats:', error)
  }
}

async function handleMerchantFormSubmit(data: CreateMerchantAccountRequest | UpdateMerchantAccountRequest, isEdit: boolean) {
  try {
    if (isEdit && editingMerchant.value) {
      await updateMerchantAccount(editingMerchant.value.id, data as UpdateMerchantAccountRequest)
      ElMessage.success('更新成功')
    } else {
      await createMerchantAccount(data as CreateMerchantAccountRequest)
      ElMessage.success('添加成功')
    }
    merchantFormVisible.value = false
    await loadMerchants()
  } catch (error) {
    console.error('Failed to save merchant:', error)
    ElMessage.error('保存失败')
  }
}

async function handleMerchantWeightUpdate(merchantId: string, weight: number) {
  try {
    await updateMerchantAccount(merchantId, { weight })
  } catch (error) {
    console.error('Failed to update weight:', error)
  }
}

// ============ 汇付商户号操作 ============
function handleAddHuifuMerchant() {
  editingHuifuMerchant.value = null
  huifuMerchantFormVisible.value = true
}

function handleEditHuifuMerchant(merchant: HuifuMerchantAccount) {
  editingHuifuMerchant.value = merchant
  huifuMerchantFormVisible.value = true
}

async function handleDeleteHuifuMerchant(merchant: HuifuMerchantAccount) {
  try {
    await deleteHuifuMerchantAccount(merchant.id)
    ElMessage.success('删除成功')
    await loadHuifuMerchants()
  } catch (error) {
    console.error('Failed to delete huifu merchant:', error)
    ElMessage.error('删除失败')
  }
}

async function handleToggleHuifuMerchantEnabled(merchant: HuifuMerchantAccount, enabled: boolean) {
  try {
    await setHuifuMerchantEnabled(merchant.id, enabled)
    ElMessage.success(enabled ? '已启用' : '已禁用')
  } catch (error) {
    console.error('Failed to toggle huifu merchant:', error)
    ElMessage.error('操作失败')
    await loadHuifuMerchants() // Reload to reset switch state on error
  }
}

async function handleTestHuifuMerchant(merchant: HuifuMerchantAccount) {
  try {
    const res = await testHuifuMerchantConnection(merchant.id)
    if (res.success) {
      ElMessage.success('连接测试成功')
    } else {
      ElMessage.error(res.message || '连接测试失败')
    }
  } catch (error) {
    console.error('Failed to test huifu merchant:', error)
    ElMessage.error('连接测试失败')
  }
}

async function handleHuifuMerchantFormSubmit(data: CreateHuifuMerchantRequest | UpdateHuifuMerchantRequest, isEdit: boolean) {
  try {
    if (isEdit && editingHuifuMerchant.value) {
      await updateHuifuMerchantAccount(editingHuifuMerchant.value.id, data as UpdateHuifuMerchantRequest)
      ElMessage.success('更新成功')
    } else {
      await createHuifuMerchantAccount(data as CreateHuifuMerchantRequest)
      ElMessage.success('添加成功')
    }
    huifuMerchantFormVisible.value = false
    await loadHuifuMerchants()
  } catch (error) {
    console.error('Failed to save huifu merchant:', error)
    ElMessage.error('保存失败')
  }
}

// ============ 路由配置操作 ============
async function handleRouterConfigUpdate(config: Partial<RouterConfigType>) {
  // 先更新本地状态
  Object.assign(routerConfig.value, config)
  // 立即保存到后端
  try {
    const res = await updateRouterConfig(routerConfig.value)
    // 用后端返回的最新配置更新本地状态，确保数据一致性
    if (res.config) {
      routerConfig.value = res.config
    }
    // 不显示成功提示，避免频繁弹窗
  } catch (error) {
    console.error('Failed to save router config:', error)
    ElMessage.error('保存配置失败')
    // 重新加载配置
    await loadRouterConfig()
  }
}

// ============ 保存配置 ============
async function handleSave() {
  saving.value = true
  try {
    // 保存路由配置
    if (Object.keys(routerConfig.value).length > 0) {
      await updateRouterConfig(routerConfig.value)
    }

    ElMessage.success('配置保存成功')
  } catch (error) {
    console.error('Failed to save config:', error)
    ElMessage.error('保存失败，请稍后重试')
  } finally {
    saving.value = false
  }
}

// ============ 工具函数 ============
function formatSuccessRate(rate?: number): string {
  if (rate === undefined || rate === null) return '0%'
  return `${(rate * 100).toFixed(1)}%`
}

function formatAmount(amount?: number): string {
  if (amount === undefined || amount === null) return '0.00'
  return (amount / 100).toFixed(2)
}

onMounted(() => {
  loadMerchants()
  loadHuifuMerchants()
  loadRouterConfig()
})
</script>

<style scoped>
.payment-config {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.payment-tabs {
  margin-top: 10px;
}

.config-form {
  max-width: 800px;
  padding: 20px 0;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.5;
}

.inline-tip {
  margin-left: 12px;
  margin-top: 0;
}

.stats-content {
  padding: 10px 0;
}

:deep(.el-divider__text) {
  font-weight: 500;
  color: #303133;
}

:deep(.el-tabs__header) {
  margin-bottom: 0;
}

:deep(.el-tabs__content) {
  padding: 20px 0;
}
</style>
