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
        <!-- 多商户微信支付 Tab -->
        <el-tab-pane label="微信支付（多商户）" name="wechat-multi">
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

        <!-- Alipay Tab -->
        <el-tab-pane label="支付宝" name="alipay">
          <el-form
            ref="alipayFormRef"
            :model="alipayForm"
            :rules="alipayRules"
            label-width="140px"
            class="config-form"
          >
            <el-form-item label="启用支付宝">
              <el-switch v-model="alipayForm.enabled" />
              <span class="form-tip inline-tip">开启后用户可使用支付宝支付</span>
            </el-form-item>

            <template v-if="alipayForm.enabled">
              <el-divider content-position="left">基本配置</el-divider>

              <el-form-item label="AppID" prop="app_id">
                <el-input v-model="alipayForm.app_id" placeholder="请输入支付宝应用AppID" maxlength="50" />
                <div class="form-tip">支付宝开放平台创建的应用AppID</div>
              </el-form-item>

              <el-form-item label="签名类型" prop="sign_type">
                <el-radio-group v-model="alipayForm.sign_type">
                  <el-radio value="RSA2">RSA2（推荐）</el-radio>
                  <el-radio value="RSA">RSA</el-radio>
                </el-radio-group>
              </el-form-item>

              <el-form-item label="应用私钥" prop="private_key">
                <el-input v-model="alipayForm.private_key" type="textarea" :rows="4" placeholder="请输入应用私钥" />
              </el-form-item>

              <el-form-item label="支付宝公钥" prop="alipay_public_key">
                <el-input v-model="alipayForm.alipay_public_key" type="textarea" :rows="4" placeholder="请输入支付宝公钥" />
              </el-form-item>

              <el-divider content-position="left">回调配置</el-divider>

              <el-form-item label="支付回调地址">
                <el-input v-model="alipayForm.notify_url" placeholder="请输入支付结果回调地址" maxlength="200" />
              </el-form-item>

              <el-form-item label="支付跳转地址">
                <el-input v-model="alipayForm.return_url" placeholder="请输入支付完成跳转地址" maxlength="200" />
              </el-form-item>

              <el-form-item>
                <el-button @click="handleTestAlipay" :loading="testingAlipay">测试连接</el-button>
              </el-form-item>
            </template>
          </el-form>
        </el-tab-pane>

        <!-- Huifu Tab -->
        <el-tab-pane label="汇付天下" name="huifu">
          <el-form
            ref="huifuFormRef"
            :model="huifuForm"
            :rules="huifuRules"
            label-width="140px"
            class="config-form"
          >
            <el-form-item label="启用汇付天下">
              <el-switch v-model="huifuForm.enabled" />
              <span class="form-tip inline-tip">开启后优先使用汇付天下支付</span>
            </el-form-item>

            <template v-if="huifuForm.enabled">
              <el-divider content-position="left">商户配置</el-divider>

              <el-form-item label="系统号" prop="sys_id">
                <el-input v-model="huifuForm.sys_id" placeholder="请输入系统号" maxlength="100" />
              </el-form-item>

              <el-form-item label="产品号" prop="product_id">
                <el-input v-model="huifuForm.product_id" placeholder="请输入产品号" maxlength="100" />
              </el-form-item>

              <el-form-item label="商户号" prop="huifu_id">
                <el-input v-model="huifuForm.huifu_id" placeholder="请输入商户号" maxlength="100" />
              </el-form-item>

              <el-form-item label="小程序AppID" prop="sub_appid">
                <el-input v-model="huifuForm.sub_appid" placeholder="请输入微信小程序AppID" maxlength="100" />
              </el-form-item>

              <el-divider content-position="left">密钥配置</el-divider>

              <el-form-item label="商户私钥" prop="private_key">
                <el-input v-model="huifuForm.private_key" type="textarea" :rows="4" placeholder="请输入商户私钥" />
              </el-form-item>

              <el-form-item label="汇付公钥" prop="public_key">
                <el-input v-model="huifuForm.public_key" type="textarea" :rows="4" placeholder="请输入汇付公钥" />
              </el-form-item>

              <el-divider content-position="left">回调配置</el-divider>

              <el-form-item label="异步通知地址">
                <el-input v-model="huifuForm.notify_url" placeholder="请输入支付结果异步通知地址" maxlength="500" />
              </el-form-item>

              <el-form-item>
                <el-button @click="handleTestHuifu" :loading="testingHuifu">测试连接</el-button>
              </el-form-item>
            </template>
          </el-form>
        </el-tab-pane>

        <!-- 汇付天下（多商户） Tab -->
        <el-tab-pane label="汇付天下（多商户）" name="huifu-multi">
          <HuifuMerchantList
            :merchants="huifuMerchants"
            :loading="huifuMerchantsLoading"
            @add="handleAddHuifuMerchant"
            @edit="handleEditHuifuMerchant"
            @delete="handleDeleteHuifuMerchant"
            @toggle-enabled="handleToggleHuifuMerchantEnabled"
            @test="handleTestHuifuMerchant"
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
  getPaymentConfig,
  updatePaymentConfig,
  testAlipayConnection,
  updateHuifuConfig,
  testHuifuConnection,
  type AlipayConfig,
  type HuifuPayConfig
} from '@/api/paymentConfig'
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
const testingAlipay = ref(false)
const testingHuifu = ref(false)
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

// Alipay form
const alipayForm = reactive<Partial<AlipayConfig>>({
  enabled: false,
  app_id: '',
  private_key: '',
  alipay_public_key: '',
  notify_url: '',
  return_url: '',
  sign_type: 'RSA2'
})

// Huifu form
const huifuForm = reactive<Partial<HuifuPayConfig>>({
  enabled: false,
  sys_id: '',
  product_id: '',
  huifu_id: '',
  private_key: '',
  public_key: '',
  notify_url: '',
  sub_appid: ''
})

// Validation rules
const alipayRules: FormRules = {
  app_id: [{ required: true, message: '请输入AppID', trigger: 'blur' }],
  private_key: [{ required: true, message: '请输入应用私钥', trigger: 'blur' }],
  alipay_public_key: [{ required: true, message: '请输入支付宝公钥', trigger: 'blur' }],
  sign_type: [{ required: true, message: '请选择签名类型', trigger: 'change' }]
}

const huifuRules: FormRules = {
  sys_id: [{ required: true, message: '请输入系统号', trigger: 'blur' }],
  product_id: [{ required: true, message: '请输入产品号', trigger: 'blur' }],
  huifu_id: [{ required: true, message: '请输入商户号', trigger: 'blur' }],
  private_key: [{ required: true, message: '请输入商户私钥', trigger: 'blur' }],
  sub_appid: [{ required: true, message: '请输入小程序AppID', trigger: 'blur' }]
}

// ============ 加载数据 ============
async function loadConfig() {
  loading.value = true
  try {
    const res = await getPaymentConfig()
    if (res.config) {
      if (res.config.alipay) Object.assign(alipayForm, res.config.alipay)
      if (res.config.huifu) Object.assign(huifuForm, res.config.huifu)
    }
  } catch (error) {
    console.error('Failed to load payment config:', error)
  } finally {
    loading.value = false
  }
}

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
  Object.assign(routerConfig.value, config)
}

// ============ 保存配置 ============
async function handleSave() {
  // 验证支付宝表单
  if (alipayForm.enabled && alipayFormRef.value) {
    try {
      await alipayFormRef.value.validate()
    } catch {
      activeTab.value = 'alipay'
      ElMessage.warning('请检查支付宝配置')
      return
    }
  }

  // 验证汇付表单
  if (huifuForm.enabled && huifuFormRef.value) {
    try {
      await huifuFormRef.value.validate()
    } catch {
      activeTab.value = 'huifu'
      ElMessage.warning('请检查汇付天下配置')
      return
    }
  }

  saving.value = true
  try {
    // 保存支付宝配置
    await updatePaymentConfig({
      alipay: {
        enabled: alipayForm.enabled,
        app_id: alipayForm.app_id,
        private_key: alipayForm.private_key,
        alipay_public_key: alipayForm.alipay_public_key,
        notify_url: alipayForm.notify_url,
        return_url: alipayForm.return_url,
        sign_type: alipayForm.sign_type
      }
    })

    // 保存汇付配置
    if (huifuForm.enabled || huifuForm.sys_id) {
      await updateHuifuConfig({
        enabled: huifuForm.enabled,
        sys_id: huifuForm.sys_id,
        product_id: huifuForm.product_id,
        huifu_id: huifuForm.huifu_id,
        private_key: huifuForm.private_key,
        public_key: huifuForm.public_key,
        notify_url: huifuForm.notify_url,
        sub_appid: huifuForm.sub_appid
      })
    }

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

// ============ 测试连接 ============
async function handleTestAlipay() {
  if (!alipayForm.app_id || !alipayForm.private_key || !alipayForm.alipay_public_key) {
    ElMessage.warning('请先填写支付宝基本配置')
    return
  }
  testingAlipay.value = true
  try {
    const res = await testAlipayConnection()
    if (res.success) {
      ElMessage.success('支付宝连接测试成功')
    } else {
      ElMessage.error(res.message || '连接测试失败')
    }
  } catch (error) {
    ElMessage.error('连接测试失败')
  } finally {
    testingAlipay.value = false
  }
}

async function handleTestHuifu() {
  if (!huifuForm.sys_id || !huifuForm.huifu_id || !huifuForm.private_key) {
    ElMessage.warning('请先填写汇付天下基本配置')
    return
  }
  testingHuifu.value = true
  try {
    const res = await testHuifuConnection()
    if (res.success) {
      ElMessage.success('汇付天下连接测试成功')
    } else {
      ElMessage.error(res.message || '连接测试失败')
    }
  } catch (error) {
    ElMessage.error('连接测试失败')
  } finally {
    testingHuifu.value = false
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
  loadConfig()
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
