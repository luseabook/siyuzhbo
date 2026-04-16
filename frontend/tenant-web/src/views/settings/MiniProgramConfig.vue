<template>
  <div class="shop-config">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>小程序配置</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存配置</el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab" class="config-tabs">
        <el-tab-pane label="小程序配置" name="miniprogram">
          <el-form
            ref="formRef"
            :model="form"
            :rules="rules"
            label-width="140px"
            class="config-form"
          >
            <el-alert
              type="warning"
              :closable="false"
              style="margin-bottom: 20px"
            >
              <template #title>
                修改此处配置将<strong>立即生效</strong>，无需重启服务。请确保 AppID 与小程序开发者工具中的项目 AppID 一致。
              </template>
            </el-alert>

            <el-form-item label="小程序 AppID" prop="mini_app_id">
              <el-input
                v-model="form.mini_app_id"
                placeholder="请输入微信小程序 AppID，如 wxdf483ef8b08a46d9"
                maxlength="50"
                clearable
              />
              <div class="form-tip">
                在 <a href="https://mp.weixin.qq.com" target="_blank">微信公众平台</a> → 开发管理 → 开发设置 中获取
              </div>
            </el-form-item>

            <el-form-item label="小程序 AppSecret" prop="mini_app_secret">
              <el-input
                v-model="form.mini_app_secret"
                type="password"
                show-password
                :placeholder="miniSecretConfigured ? '已配置（留空则不修改）' : '请输入微信小程序 AppSecret'"
                maxlength="100"
                clearable
              />
              <div class="form-tip">
                <span v-if="miniSecretConfigured" class="configured-tip">✓ 已配置</span>
                <span v-else class="not-configured-tip">AppSecret 需要妥善保管，不要泄露</span>
              </div>
            </el-form-item>

            <el-form-item label="配置验证">
              <el-button
                type="primary"
                plain
                @click="testConfig"
                :loading="testing"
                :disabled="!form.mini_app_id"
              >
                测试连接
              </el-button>
              <el-tag v-if="testResult === 'success'" type="success" style="margin-left: 12px">
                ✓ 连接成功
              </el-tag>
              <el-tag v-else-if="testResult === 'fail'" type="danger" style="margin-left: 12px">
                ✗ 连接失败
              </el-tag>
              <div class="form-tip">验证小程序 AppID 和 AppSecret 是否正确配置</div>
            </el-form-item>

            <el-divider content-position="left">小程序应用信息</el-divider>

            <div class="app-info-grid">
              <div class="app-info-item">
                <span class="app-info-label">应用状态</span>
                <el-tag :type="statusTagType">{{ statusText }}</el-tag>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">小程序名称</span>
                <span class="app-info-value">{{ appInfo.app_name || '-' }}</span>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">主体名称</span>
                <span class="app-info-value">{{ appInfo.principal_name || '-' }}</span>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">原始 ID</span>
                <span class="app-info-value">{{ appInfo.original_id || '-' }}</span>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">当前版本</span>
                <span class="app-info-value">{{ appInfo.current_version || '-' }}</span>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">版本说明</span>
                <span class="app-info-value">{{ appInfo.current_version_desc || '-' }}</span>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">最近审核状态</span>
                <span class="app-info-value">{{ auditStatusText }}</span>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">最近审核单号</span>
                <span class="app-info-value">{{ appInfo.last_audit_id || '-' }}</span>
              </div>
              <div class="app-info-item app-info-item-full">
                <span class="app-info-label">最近审核原因</span>
                <span class="app-info-value">{{ appInfo.last_audit_reason || '-' }}</span>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">最近上传时间</span>
                <span class="app-info-value">{{ formatDateTime(appInfo.last_uploaded_at) }}</span>
              </div>
              <div class="app-info-item">
                <span class="app-info-label">最近发布时间</span>
                <span class="app-info-value">{{ formatDateTime(appInfo.last_released_at) }}</span>
              </div>
            </div>

            <el-divider content-position="left">独立构建参数</el-divider>

            <div class="build-panel">
              <div class="build-action-bar">
                <el-button type="primary" plain @click="refreshBuildConfig" :loading="buildConfigLoading">
                  刷新构建参数
                </el-button>
                <el-button plain @click="copyBuildConfig" :disabled="!buildConfigJson || buildConfigLoading">
                  复制构建参数
                </el-button>
                <el-button plain @click="downloadBuildConfig" :disabled="!buildConfigJson || buildConfigLoading">
                  下载构建参数
                </el-button>
              </div>
              <div class="build-tip">
                可将当前租户的构建参数直接交给独立构建脚本，用于生成对应租户的小程序发布包。
              </div>
              <el-descriptions :column="2" border class="build-summary">
                <el-descriptions-item label="租户标识">{{ buildConfig['tenant-id'] || '-' }}</el-descriptions-item>
                <el-descriptions-item label="租户 Schema">{{ buildConfig['tenant-schema'] || '-' }}</el-descriptions-item>
                <el-descriptions-item label="构建模式">{{ buildConfig.mode || '-' }}</el-descriptions-item>
                <el-descriptions-item label="输出目录">{{ buildConfig['output-dir'] || '-' }}</el-descriptions-item>
                <el-descriptions-item label="后端地址">{{ buildConfig['backend-origin'] || '-' }}</el-descriptions-item>
                <el-descriptions-item label="WebSocket 地址">{{ buildConfig['ws-url'] || '-' }}</el-descriptions-item>
              </el-descriptions>
              <el-input
                v-model="buildConfigJson"
                type="textarea"
                :rows="12"
                readonly
                resize="vertical"
                placeholder="请先配置小程序 AppID，再刷新构建参数"
              />
            </div>

            <el-divider content-position="left">发布管理入口</el-divider>

            <div class="action-bar">
              <el-button type="primary" plain @click="openVersionHistory">
                版本历史
              </el-button>
              <el-button plain @click="openPublishRecords">
                发布记录
              </el-button>
              <span class="action-tip">当前先预留入口，后续将接入上传体验版、提交审核与发布上线流程。</span>
            </div>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="公众号配置（H5登录）" name="wechat">
          <el-form
            :model="form"
            label-width="140px"
            class="config-form"
          >
            <el-alert
              type="info"
              :closable="false"
              style="margin-bottom: 20px"
            >
              <template #title>
                如需在 H5 页面使用微信授权登录，请配置公众号信息（非必填）
              </template>
            </el-alert>

            <el-form-item label="公众号 AppID" prop="wechat_app_id">
              <el-input
                v-model="form.wechat_app_id"
                placeholder="请输入微信公众号 AppID"
                maxlength="50"
                clearable
              />
            </el-form-item>

            <el-form-item label="公众号 AppSecret" prop="wechat_app_secret">
              <el-input
                v-model="form.wechat_app_secret"
                type="password"
                show-password
                :placeholder="wechatSecretConfigured ? '已配置（留空则不修改）' : '请输入微信公众号 AppSecret'"
                maxlength="100"
                clearable
              />
              <div class="form-tip">
                <span v-if="wechatSecretConfigured" class="configured-tip">✓ 已配置</span>
              </div>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="提审配置" name="audit-items">
          <el-alert
            type="info"
            :closable="false"
            style="margin-bottom: 20px"
          >
            <template #title>
              配置每个租户的小程序提审类目参数，发布提审时将优先使用此配置。
            </template>
          </el-alert>

          <div class="audit-action-bar">
            <el-button type="primary" plain @click="addAuditItem">新增条目</el-button>
            <el-button @click="resetAuditItems">重置默认</el-button>
          </div>

          <el-table :data="auditItems" border>
            <el-table-column label="页面地址" min-width="160">
              <template #default="scope">
                <el-input v-model="scope.row.address" placeholder="pages/index/index" />
              </template>
            </el-table-column>
            <el-table-column label="标签" min-width="120">
              <template #default="scope">
                <el-input v-model="scope.row.tag" placeholder="工具" />
              </template>
            </el-table-column>
            <el-table-column label="一级类目" min-width="120">
              <template #default="scope">
                <el-input v-model="scope.row.first_class" placeholder="工具" />
              </template>
            </el-table-column>
            <el-table-column label="二级类目" min-width="120">
              <template #default="scope">
                <el-input v-model="scope.row.second_class" placeholder="信息查询" />
              </template>
            </el-table-column>
            <el-table-column label="标题" min-width="180">
              <template #default="scope">
                <el-input v-model="scope.row.title" placeholder="租户小程序发布" />
              </template>
            </el-table-column>
            <el-table-column label="备注" min-width="180">
              <template #default="scope">
                <el-input v-model="scope.row.remark" placeholder="版本说明" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="90" fixed="right">
              <template #default="scope">
                <el-button link type="danger" @click="removeAuditItem(scope.$index)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="获取指引" name="guide">
          <div class="guide-content">
            <el-steps direction="vertical" :active="4" finish-status="process">
              <el-step>
                <template #title>登录微信公众平台</template>
                <template #description>
                  <div class="step-desc">
                    打开 <el-link type="primary" href="https://mp.weixin.qq.com" target="_blank">mp.weixin.qq.com</el-link>，使用小程序管理员微信扫码登录
                  </div>
                </template>
              </el-step>
              <el-step>
                <template #title>进入开发设置</template>
                <template #description>
                  <div class="step-desc">
                    左侧菜单点击 <strong>「开发管理」</strong> → 选择顶部 <strong>「开发设置」</strong> 标签
                  </div>
                </template>
              </el-step>
              <el-step>
                <template #title>获取 AppID</template>
                <template #description>
                  <div class="step-desc">
                    在 <strong>「开发者ID」</strong> 区域，直接复制 <strong>AppID(小程序ID)</strong> 的值
                  </div>
                </template>
              </el-step>
              <el-step>
                <template #title>获取 AppSecret</template>
                <template #description>
                  <div class="step-desc">
                    在同一区域找到 <strong>AppSecret(小程序密钥)</strong>，点击 <strong>「重置」</strong> 按钮生成密钥（首次需要扫码验证），复制后粘贴到配置中
                    <br/>
                    <el-text type="warning" size="small">
                      ⚠ 注意：AppSecret 只在生成时展示一次，请妥善保存
                    </el-text>
                  </div>
                </template>
              </el-step>
            </el-steps>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import request from '@/api/request'
import { miniprogramAppApi, type MiniProgramApp, type MiniProgramAuditItem, type MiniProgramBuildConfig } from '@/api/miniprogramApp'

const router = useRouter()
const formRef = ref<FormInstance>()
const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const buildConfigLoading = ref(false)
const testResult = ref<'success' | 'fail' | ''>('')
const activeTab = ref('miniprogram')
const miniSecretConfigured = ref(false)
const wechatSecretConfigured = ref(false)
const appInfo = ref<MiniProgramApp>({
  id: 'default',
  app_id: '',
  app_name: '',
  original_id: '',
  principal_name: '',
  status: 'unconfigured',
  current_version: '',
  current_version_desc: '',
  last_audit_status: '',
  last_audit_reason: '',
  last_audit_id: '',
  last_uploaded_at: null,
  last_released_at: null
})
const buildConfig = ref<MiniProgramBuildConfig>({
  'tenant-id': '',
  'tenant-schema': '',
  'app-id': '',
  'api-base-url': '',
  'api-public-url': '',
  'static-url': '',
  'ws-url': '',
  'ws-base-url': '',
  'backend-origin': '',
  'output-dir': '',
  mode: ''
})
const buildConfigJson = ref('')

const statusTextMap: Record<string, string> = {
  unconfigured: '未配置',
  configured: '已配置',
  uploaded: '已上传',
  auditing: '审核中',
  released: '已发布',
  legacy: '旧配置迁移'
}

const auditStatusTextMap: Record<string, string> = {
  pending: '待审核',
  auditing: '审核中',
  approved: '审核通过',
  rejected: '审核驳回'
}

const statusTagType = computed(() => {
  switch (appInfo.value.status) {
    case 'configured':
      return 'success'
    case 'uploaded':
      return 'warning'
    case 'auditing':
      return 'warning'
    case 'released':
      return 'success'
    case 'legacy':
      return 'info'
    default:
      return 'info'
  }
})

const statusText = computed(() => statusTextMap[appInfo.value.status] || '未知状态')
const auditStatusText = computed(() => {
  return auditStatusTextMap[appInfo.value.last_audit_status] || appInfo.value.last_audit_status || '-'
})

const form = reactive({
  mini_app_id: '',
  mini_app_secret: '',
  wechat_app_id: '',
  wechat_app_secret: ''
})

const defaultAuditItems: MiniProgramAuditItem[] = [
  {
    address: 'pages/index/index',
    tag: '工具',
    first_class: '工具',
    second_class: '信息查询',
    title: '租户小程序发布',
    remark: ''
  }
]

const auditItems = ref<MiniProgramAuditItem[]>([])

function getTextLength(value: string | undefined) {
  return Array.from((value || '').trim()).length
}

function formatBuildConfigJson(config: MiniProgramBuildConfig) {
  const orderedConfig = {
    'tenant-id': config['tenant-id'],
    'tenant-schema': config['tenant-schema'],
    'app-id': config['app-id'],
    'api-base-url': config['api-base-url'],
    'api-public-url': config['api-public-url'],
    'static-url': config['static-url'],
    'ws-url': config['ws-url'],
    'ws-base-url': config['ws-base-url'],
    'backend-origin': config['backend-origin'],
    'output-dir': config['output-dir'],
    mode: config.mode,
    'current-version': config['current-version'] || '',
    'current-version-desc': config['current-version-desc'] || '',
    'app-name': config['app-name'] || '',
    status: config.status || ''
  }
  return `${JSON.stringify(orderedConfig, null, 2)}\n`
}

async function refreshBuildConfig() {
  buildConfigLoading.value = true
  try {
    const res = await miniprogramAppApi.getBuildConfig()
    buildConfig.value = res.data
    buildConfigJson.value = formatBuildConfigJson(res.data)
  } catch (error: any) {
    console.error('Failed to load build config:', error)
    ElMessage.error(error.message || '加载构建参数失败')
  } finally {
    buildConfigLoading.value = false
  }
}

async function copyBuildConfig() {
  if (!buildConfigJson.value) {
    ElMessage.warning('暂无可复制的构建参数')
    return
  }
  try {
    await navigator.clipboard.writeText(buildConfigJson.value)
    ElMessage.success('构建参数已复制')
  } catch {
    ElMessage.error('复制失败，请手动复制')
  }
}

function downloadBuildConfig() {
  if (!buildConfigJson.value) {
    ElMessage.warning('暂无可下载的构建参数')
    return
  }

  const tenantId = buildConfig.value['tenant-id'] || 'tenant'
  const blob = new Blob([buildConfigJson.value], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.download = `${tenantId}-mini-program-build-config.json`
  link.href = url
  link.click()
  URL.revokeObjectURL(url)
  ElMessage.success('构建参数已下载')
}

function validateAuditItems() {
  if (auditItems.value.length > 20) {
    return '提审配置最多支持20条'
  }

  for (let i = 0; i < auditItems.value.length; i += 1) {
    const item = auditItems.value[i]
    const index = i + 1
    const address = item.address.trim()
    const tag = item.tag.trim()
    const firstClass = item.first_class.trim()
    const secondClass = item.second_class.trim()
    const title = item.title.trim()
    const remark = (item.remark || '').trim()

    if (!address || !address.includes('/')) {
      return `第${index}条页面地址不合法`
    }
    if (getTextLength(address) > 255) {
      return `第${index}条页面地址长度不能超过255`
    }
    if (!tag || getTextLength(tag) > 30) {
      return `第${index}条标签不能为空且长度不能超过30`
    }
    if (!firstClass || getTextLength(firstClass) > 30) {
      return `第${index}条一级类目不能为空且长度不能超过30`
    }
    if (!secondClass || getTextLength(secondClass) > 30) {
      return `第${index}条二级类目不能为空且长度不能超过30`
    }
    if (!title || getTextLength(title) > 30) {
      return `第${index}条标题不能为空且长度不能超过30`
    }
    if (getTextLength(remark) > 100) {
      return `第${index}条备注长度不能超过100`
    }
  }

  return ''
}

const rules: FormRules = {
  mini_app_id: [
    { pattern: /^wx[a-z0-9]{16}$/i, message: 'AppID 格式不正确（应以 wx 开头，共18位）', trigger: 'blur' }
  ],
  wechat_app_id: [
    { pattern: /^wx[a-z0-9]{16}$/i, message: 'AppID 格式不正确（应以 wx 开头，共18位）', trigger: 'blur' }
  ]
}

function formatDateTime(value: string | null | undefined) {
  if (!value) {
    return '-'
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }

  return date.toLocaleString('zh-CN', {
    hour12: false
  })
}

function openVersionHistory() {
  router.push('/settings/miniprogram/version-history')
}

function openPublishRecords() {
  router.push('/settings/miniprogram/publish-records')
}

function addAuditItem() {
  auditItems.value.push({
    address: 'pages/index/index',
    tag: '工具',
    first_class: '工具',
    second_class: '信息查询',
    title: '租户小程序发布',
    remark: ''
  })
}

function removeAuditItem(index: number) {
  auditItems.value.splice(index, 1)
}

function resetAuditItems() {
  auditItems.value = defaultAuditItems.map(item => ({ ...item }))
}

async function loadConfig() {
  loading.value = true
  try {
    const [miniProgramRes, shopConfigRes] = await Promise.all([
      miniprogramAppApi.getApp(),
      request.get<any>('/operator/shop/config')
    ])

    const miniProgramData = miniProgramRes?.data
    const shopData = shopConfigRes?.data

    appInfo.value = {
      id: miniProgramData?.id || 'default',
      app_id: miniProgramData?.app_id || '',
      app_name: miniProgramData?.app_name || '',
      original_id: miniProgramData?.original_id || '',
      principal_name: miniProgramData?.principal_name || '',
      status: miniProgramData?.status || 'unconfigured',
      current_version: miniProgramData?.current_version || '',
      current_version_desc: miniProgramData?.current_version_desc || '',
      last_audit_status: miniProgramData?.last_audit_status || '',
      last_audit_reason: miniProgramData?.last_audit_reason || '',
      last_audit_id: miniProgramData?.last_audit_id || '',
      last_uploaded_at: miniProgramData?.last_uploaded_at || null,
      last_released_at: miniProgramData?.last_released_at || null
    }

    form.mini_app_id = miniProgramData?.app_id || ''
    form.mini_app_secret = ''
    form.wechat_app_id = shopData?.wechat_app_id || ''
    form.wechat_app_secret = ''
    miniSecretConfigured.value = miniProgramData?.app_secret === '******'
    wechatSecretConfigured.value = shopData?.wechat_app_secret === '******'

    const auditItemsRes = await miniprogramAppApi.getAuditItems()
    const data = auditItemsRes?.data || []
    auditItems.value = data.length > 0 ? data : defaultAuditItems.map(item => ({ ...item }))

    await refreshBuildConfig()
  } catch (error) {
    console.error('Failed to load config:', error)
    ElMessage.error('加载配置失败')
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  if (formRef.value) {
    try {
      await formRef.value.validate()
    } catch {
      activeTab.value = 'miniprogram'
      ElMessage.warning('请检查配置项填写是否正确')
      return
    }
  }

  const auditItemsError = validateAuditItems()
  if (auditItemsError) {
    activeTab.value = 'audit-items'
    ElMessage.warning(auditItemsError)
    return
  }

  saving.value = true
  try {
    const [existingMiniProgramRes, existingShopRes] = await Promise.all([
      miniprogramAppApi.getApp(),
      request.get<any>('/operator/shop/config')
    ])

    const miniProgramData = existingMiniProgramRes?.data || {}
    const shopData = existingShopRes?.data || {}

    await miniprogramAppApi.updateApp({
      id: miniProgramData.id || 'default',
      app_id: form.mini_app_id,
      app_secret: form.mini_app_secret || undefined,
      app_name: miniProgramData.app_name || '',
      original_id: miniProgramData.original_id || '',
      principal_name: miniProgramData.principal_name || '',
      status: miniProgramData.status || undefined,
      current_version: miniProgramData.current_version || '',
      current_version_desc: miniProgramData.current_version_desc || '',
      last_audit_status: miniProgramData.last_audit_status || '',
      last_audit_reason: miniProgramData.last_audit_reason || '',
      last_audit_id: miniProgramData.last_audit_id || '',
      last_uploaded_at: miniProgramData.last_uploaded_at || null,
      last_released_at: miniProgramData.last_released_at || null
    })

    const shopPayload: any = {
      ...shopData,
      wechat_app_id: form.wechat_app_id
    }

    if (form.wechat_app_secret) {
      shopPayload.wechat_app_secret = form.wechat_app_secret
    }

    await request.put('/operator/shop/config', shopPayload)
    await miniprogramAppApi.updateAuditItems(auditItems.value)
    ElMessage.success('配置保存成功，已立即生效')
    testResult.value = ''
    await loadConfig()
  } catch (error: any) {
    console.error('Failed to save config:', error)
    ElMessage.error(error.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function testConfig() {
  testing.value = true
  testResult.value = ''
  try {
    const res = await miniprogramAppApi.testConnection()
    if (res.success) {
      testResult.value = 'success'
      ElMessage.success(res.message || '小程序配置验证成功')
    } else {
      testResult.value = 'fail'
      ElMessage.error(res.message || '验证失败')
    }
  } catch (error: any) {
    testResult.value = 'fail'
    ElMessage.error(error.message || '测试失败，请检查 AppID 和 AppSecret 是否正确')
  } finally {
    testing.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>

<style scoped>
.shop-config {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 16px;
  font-weight: 600;
}

.config-tabs {
  margin-top: -10px;
}

.config-form {
  max-width: 680px;
  padding-top: 10px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.6;
}

.form-tip a {
  color: #409eff;
  text-decoration: none;
}

.form-tip a:hover {
  text-decoration: underline;
}

.configured-tip {
  color: #67c23a;
}

.not-configured-tip {
  color: #e6a23c;
}

.app-info-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.app-info-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 12px 14px;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  background: #fafafa;
}

.app-info-item-full {
  grid-column: 1 / -1;
}

.app-info-label {
  font-size: 12px;
  color: #909399;
}

.app-info-value {
  font-size: 14px;
  line-height: 1.6;
  word-break: break-all;
}

.build-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 8px;
}

.build-action-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.build-tip {
  font-size: 13px;
  color: #606266;
  line-height: 1.6;
}

.build-summary {
  width: 100%;
}

.action-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.action-tip {
  font-size: 12px;
  color: #909399;
}

.audit-action-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.guide-content {
  max-width: 760px;
  padding-top: 10px;
}

.step-desc {
  line-height: 1.8;
  color: #606266;
}

@media (max-width: 768px) {
  .app-info-grid {
    grid-template-columns: 1fr;
  }

  .build-action-bar,
  .action-bar {
    align-items: stretch;
  }
}
</style>
