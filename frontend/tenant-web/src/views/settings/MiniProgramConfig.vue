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
        <!-- 小程序配置 Tab -->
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
          </el-form>
        </el-tab-pane>

        <!-- 公众号配置 Tab -->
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

        <!-- 获取指引 Tab -->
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
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import request from '@/api/request'

const formRef = ref<FormInstance>()
const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const testResult = ref<'success' | 'fail' | ''>('')
const activeTab = ref('miniprogram')
const miniSecretConfigured = ref(false)
const wechatSecretConfigured = ref(false)

const form = reactive({
  mini_app_id: '',
  mini_app_secret: '',
  wechat_app_id: '',
  wechat_app_secret: ''
})

const rules: FormRules = {
  mini_app_id: [
    { pattern: /^wx[a-z0-9]{16}$/i, message: 'AppID 格式不正确（应以 wx 开头，共18位）', trigger: 'blur' }
  ],
  wechat_app_id: [
    { pattern: /^wx[a-z0-9]{16}$/i, message: 'AppID 格式不正确（应以 wx 开头，共18位）', trigger: 'blur' }
  ]
}

async function loadConfig() {
  loading.value = true
  try {
    const res = await request.get<any>('/operator/shop/config')
    if (res && res.data) {
      const data = res.data
      form.mini_app_id = data.mini_app_id || ''
      form.mini_app_secret = ''
      form.wechat_app_id = data.wechat_app_id || ''
      form.wechat_app_secret = ''
      miniSecretConfigured.value = data.mini_app_secret === '******'
      wechatSecretConfigured.value = data.wechat_app_secret === '******'
    }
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

  saving.value = true
  try {
    const existingRes = await request.get<any>('/operator/shop/config')
    const existingData = existingRes?.data || {}

    const data: any = {
      ...existingData,
      mini_app_id: form.mini_app_id,
      wechat_app_id: form.wechat_app_id
    }

    if (form.mini_app_secret) {
      data.mini_app_secret = form.mini_app_secret
    }
    if (form.wechat_app_secret) {
      data.wechat_app_secret = form.wechat_app_secret
    }

    await request.put('/operator/shop/config', data)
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
    const res = await request.post<any>('/operator/shop/miniprogram/test', {
      mini_app_id: form.mini_app_id,
      mini_app_secret: form.mini_app_secret
    }) as any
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

.guide-content {
  padding: 16px 20px;
  max-width: 680px;
}

.step-desc {
  font-size: 13px;
  line-height: 1.8;
  color: #606266;
  padding-bottom: 8px;
}

:deep(.el-step__description) {
  padding-right: 0 !important;
}
</style>
