<template>
  <div class="shop-config">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>店铺设置</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存配置</el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab" class="config-tabs">
        <!-- 基本信息 Tab -->
        <el-tab-pane label="基本信息" name="basic">
          <el-form 
            ref="basicFormRef"
            :model="form" 
            :rules="rules"
            label-width="120px" 
            class="config-form"
          >
            <el-form-item label="店铺名称" prop="name">
              <el-input 
                v-model="form.name" 
                placeholder="请输入店铺名称"
                maxlength="50"
                show-word-limit
              />
            </el-form-item>

            <el-form-item label="店铺标语" prop="slogan">
              <el-input 
                v-model="form.slogan" 
                placeholder="请输入店铺标语（显示在登录页）"
                maxlength="50"
                show-word-limit
              />
              <div class="form-tip">例如：精选好物 品质购物</div>
            </el-form-item>

            <el-form-item label="店铺简介" prop="description">
              <el-input 
                v-model="form.description" 
                type="textarea"
                :rows="3"
                placeholder="请输入店铺简介"
                maxlength="200"
                show-word-limit
              />
            </el-form-item>

            <el-form-item label="首页公告">
              <div class="notices-section">
                <div v-for="(notice, index) in form.notices" :key="index" class="notice-item">
                  <el-input 
                    v-model="form.notices[index]" 
                    placeholder="请输入公告内容"
                    maxlength="100"
                  />
                  <el-button 
                    type="danger" 
                    :icon="Delete" 
                    circle 
                    size="small"
                    @click="removeNotice(index)"
                    :disabled="form.notices.length <= 1"
                  />
                </div>
                <el-button 
                  type="primary" 
                  plain 
                  size="small"
                  @click="addNotice" 
                  :disabled="form.notices.length >= 5"
                >
                  <el-icon><Plus /></el-icon>
                  添加公告（{{ form.notices.length }}/5）
                </el-button>
                <div class="form-tip">公告会在小程序首页滚动显示</div>
              </div>
            </el-form-item>

            <el-divider content-position="left">店铺形象</el-divider>

            <el-form-item label="店铺Logo">
              <div class="image-upload-section">
                <div class="image-upload-box logo-box" @click="showLogoPicker = true">
                  <div v-if="form.logo" class="image-preview logo-preview">
                    <img :src="form.logo" alt="店铺Logo" />
                    <div class="image-mask">
                      <el-icon><Edit /></el-icon>
                      <span>更换Logo</span>
                    </div>
                  </div>
                  <div v-else class="image-placeholder">
                    <el-icon><Plus /></el-icon>
                    <span>选择Logo</span>
                  </div>
                </div>
                <div class="upload-tips">
                  <p>建议尺寸：200 x 200 像素</p>
                  <p>支持格式：JPG、PNG</p>
                </div>
              </div>
            </el-form-item>

            <el-form-item label="首页轮播图">
              <div class="banner-section">
                <div class="banner-list">
                  <div 
                    v-for="(banner, index) in form.banners" 
                    :key="index" 
                    class="banner-item"
                  >
                    <div class="banner-preview" @click="editBanner(index)">
                      <img v-if="banner.image" :src="banner.image" alt="Banner" />
                      <div v-else class="banner-empty">
                        <el-icon><Picture /></el-icon>
                        <span>点击选择图片</span>
                      </div>
                      <div class="banner-mask" v-if="banner.image">
                        <el-icon><Edit /></el-icon>
                      </div>
                    </div>
                    <div class="banner-info">
                      <el-input 
                        v-model="banner.link" 
                        placeholder="跳转链接（可选）" 
                        size="small"
                      />
                    </div>
                    <div class="banner-actions">
                      <el-button 
                        type="danger" 
                        size="small" 
                        :icon="Delete" 
                        circle 
                        @click="removeBanner(index)"
                        :disabled="form.banners.length <= 1"
                      />
                    </div>
                  </div>
                </div>
                <el-button 
                  type="primary" 
                  plain 
                  @click="addBanner" 
                  :disabled="form.banners.length >= 5"
                  style="margin-top: 10px"
                >
                  <el-icon><Plus /></el-icon>
                  添加轮播图（{{ form.banners.length }}/5）
                </el-button>
                <div class="upload-tips" style="margin-top: 10px">
                  <p>建议尺寸：750 x 300 像素，支持 1-5 张轮播图</p>
                </div>
              </div>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <!-- 联系信息 Tab -->
        <el-tab-pane label="联系信息" name="contact">
          <el-form 
            :model="form" 
            label-width="120px" 
            class="config-form"
          >
            <el-form-item label="联系人">
              <el-input v-model="form.contact_name" placeholder="请输入联系人姓名" maxlength="20" />
            </el-form-item>

            <el-form-item label="联系电话">
              <el-input v-model="form.contact_phone" placeholder="请输入联系电话" maxlength="20" />
            </el-form-item>

            <el-form-item label="联系邮箱">
              <el-input v-model="form.contact_email" placeholder="请输入联系邮箱" maxlength="50" />
            </el-form-item>

            <el-form-item label="店铺地址">
              <el-input v-model="form.address" placeholder="请输入店铺地址" maxlength="100" />
            </el-form-item>

            <el-divider content-position="left">客服信息</el-divider>

            <el-form-item label="客服电话">
              <el-input v-model="form.service_phone" placeholder="请输入客服电话" maxlength="20" />
              <div class="form-tip">用户在小程序中看到的客服联系电话</div>
            </el-form-item>

            <el-form-item label="营业时间">
              <el-input v-model="form.business_hours" placeholder="例如：周一至周日 9:00-21:00" maxlength="50" />
            </el-form-item>

            <el-form-item label="客服微信二维码">
              <div class="image-upload-section">
                <div class="image-upload-box qrcode-box" @click="showWechatPicker = true">
                  <div v-if="form.wechat_qrcode" class="image-preview qrcode-preview">
                    <img :src="form.wechat_qrcode" alt="客服微信二维码" />
                    <div class="image-mask">
                      <el-icon><Edit /></el-icon>
                    </div>
                  </div>
                  <div v-else class="image-placeholder">
                    <el-icon><Plus /></el-icon>
                    <span>选择二维码</span>
                  </div>
                </div>
                <div class="upload-tips">
                  <p>建议尺寸：200 x 200 像素</p>
                </div>
              </div>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <!-- 小程序/公众号 Tab -->
        <el-tab-pane label="小程序/公众号" name="wechat">
          <el-form 
            ref="wechatFormRef"
            :model="form" 
            :rules="wechatRules"
            label-width="140px" 
            class="config-form"
          >
            <el-divider content-position="left">微信小程序配置</el-divider>
            
            <el-alert 
              type="info" 
              :closable="false" 
              style="margin-bottom: 20px"
            >
              <template #title>
                配置说明：请在 <a href="https://mp.weixin.qq.com" target="_blank">微信公众平台</a> 获取小程序的 AppID 和 AppSecret
              </template>
            </el-alert>

            <el-form-item label="小程序 AppID" prop="mini_app_id">
              <el-input 
                v-model="form.mini_app_id" 
                placeholder="请输入微信小程序 AppID"
                maxlength="50"
              />
              <div class="form-tip">在微信公众平台 - 开发管理 - 开发设置中获取</div>
            </el-form-item>

            <el-form-item label="小程序 AppSecret" prop="mini_app_secret">
              <el-input 
                v-model="form.mini_app_secret" 
                type="password"
                show-password
                :placeholder="miniSecretConfigured ? '已配置，留空则不修改' : '请输入微信小程序 AppSecret'"
                maxlength="100"
              />
              <div class="form-tip">
                <span v-if="miniSecretConfigured" class="configured-tip">✓ 已配置</span>
                <span v-else>AppSecret 需要妥善保管，不要泄露</span>
              </div>
            </el-form-item>

            <el-form-item label="配置验证">
              <el-button 
                type="primary" 
                plain 
                @click="testMiniProgramConfig" 
                :loading="testingMiniProgram"
              >
                测试连接
              </el-button>
              <div class="form-tip">验证小程序 AppID 和 AppSecret 是否正确配置</div>
            </el-form-item>

            <el-divider content-position="left">微信公众号配置（H5登录）</el-divider>

            <el-alert 
              type="info" 
              :closable="false" 
              style="margin-bottom: 20px"
            >
              <template #title>
                如果需要在 H5 页面使用微信授权登录，请配置公众号信息
              </template>
            </el-alert>

            <el-form-item label="公众号 AppID" prop="wechat_app_id">
              <el-input 
                v-model="form.wechat_app_id" 
                placeholder="请输入微信公众号 AppID"
                maxlength="50"
              />
            </el-form-item>

            <el-form-item label="公众号 AppSecret" prop="wechat_app_secret">
              <el-input 
                v-model="form.wechat_app_secret" 
                type="password"
                show-password
                :placeholder="wechatSecretConfigured ? '已配置，留空则不修改' : '请输入微信公众号 AppSecret'"
                maxlength="100"
              />
              <div class="form-tip">
                <span v-if="wechatSecretConfigured" class="configured-tip">✓ 已配置</span>
              </div>
            </el-form-item>

            <el-divider content-position="left">分享配置</el-divider>

            <el-form-item label="默认分享标题">
              <el-input 
                v-model="form.share_title" 
                placeholder="请输入默认分享标题"
                maxlength="50"
                show-word-limit
              />
              <div class="form-tip">用户分享时的默认标题</div>
            </el-form-item>

            <el-form-item label="默认分享描述">
              <el-input 
                v-model="form.share_desc" 
                type="textarea"
                :rows="2"
                placeholder="请输入默认分享描述"
                maxlength="100"
                show-word-limit
              />
            </el-form-item>

            <el-form-item label="默认分享图片">
              <div class="image-upload-section">
                <div class="image-upload-box" @click="showShareImagePicker = true">
                  <div v-if="form.share_image" class="image-preview">
                    <img :src="form.share_image" alt="分享图片" />
                    <div class="image-mask">
                      <el-icon><Edit /></el-icon>
                      <span>更换图片</span>
                    </div>
                  </div>
                  <div v-else class="image-placeholder">
                    <el-icon><Plus /></el-icon>
                    <span>选择图片</span>
                  </div>
                </div>
                <div class="upload-tips">
                  <p>建议尺寸：500 x 400 像素</p>
                  <p>支持格式：JPG、PNG</p>
                </div>
              </div>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <!-- 协议设置 Tab -->
        <el-tab-pane label="协议设置" name="agreement">
          <el-form 
            :model="form" 
            label-width="120px" 
            class="config-form agreement-form"
          >
            <el-alert 
              type="info" 
              :closable="false" 
              style="margin-bottom: 20px"
            >
              <template #title>
                用户协议和隐私政策是小程序上架审核的必要内容，请认真填写
              </template>
            </el-alert>

            <el-form-item label="用户协议">
              <el-input 
                v-model="form.user_agreement" 
                type="textarea"
                :rows="15"
                placeholder="请输入用户协议内容，支持HTML格式"
              />
              <div class="form-tip">
                <el-button type="primary" link @click="fillDefaultAgreement">填充默认模板</el-button>
              </div>
            </el-form-item>

            <el-form-item label="隐私政策">
              <el-input 
                v-model="form.privacy_policy" 
                type="textarea"
                :rows="15"
                placeholder="请输入隐私政策内容，支持HTML格式"
              />
              <div class="form-tip">
                <el-button type="primary" link @click="fillDefaultPrivacy">填充默认模板</el-button>
              </div>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- Image Pickers -->
    <ImagePicker v-model:visible="showLogoPicker" category="logo" @select="handleLogoSelect" />
    <ImagePicker v-model:visible="showBannerPicker" category="banner" @select="handleBannerSelect" />
    <ImagePicker v-model:visible="showWechatPicker" category="qrcode" @select="handleWechatSelect" />
    <ImagePicker v-model:visible="showShareImagePicker" category="share" @select="handleShareImageSelect" />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Edit, Delete, Picture } from '@element-plus/icons-vue'
import request from '@/api/request'
import ImagePicker from '@/components/common/ImagePicker.vue'

interface BannerItem {
  image: string
  link: string
}

interface ShopConfigForm {
  // 基本信息
  name: string
  slogan: string
  logo: string
  banners: BannerItem[]
  notices: string[]
  description: string
  // 联系信息
  contact_name: string
  contact_phone: string
  contact_email: string
  address: string
  business_hours: string
  service_phone: string
  wechat_qrcode: string
  // 小程序/公众号
  mini_app_id: string
  mini_app_secret: string
  wechat_app_id: string
  wechat_app_secret: string
  share_title: string
  share_desc: string
  share_image: string
  // 协议设置
  user_agreement: string
  privacy_policy: string
}

const activeTab = ref('basic')
const showLogoPicker = ref(false)
const showBannerPicker = ref(false)
const showWechatPicker = ref(false)
const showShareImagePicker = ref(false)
const editingBannerIndex = ref(-1)

const basicFormRef = ref<FormInstance>()
const wechatFormRef = ref<FormInstance>()
const loading = ref(false)
const saving = ref(false)
const miniSecretConfigured = ref(false)
const wechatSecretConfigured = ref(false)
const testingMiniProgram = ref(false)

const form = reactive<ShopConfigForm>({
  name: '',
  slogan: '',
  logo: '',
  banners: [{ image: '', link: '' }],
  notices: [''],
  description: '',
  contact_name: '',
  contact_phone: '',
  contact_email: '',
  address: '',
  business_hours: '',
  service_phone: '',
  wechat_qrcode: '',
  mini_app_id: '',
  mini_app_secret: '',
  wechat_app_id: '',
  wechat_app_secret: '',
  share_title: '',
  share_desc: '',
  share_image: '',
  user_agreement: '',
  privacy_policy: ''
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入店铺名称', trigger: 'blur' },
    { min: 2, max: 50, message: '店铺名称长度为2-50个字符', trigger: 'blur' }
  ]
}

const wechatRules: FormRules = {
  mini_app_id: [
    { pattern: /^wx[a-z0-9]{16}$/i, message: 'AppID 格式不正确', trigger: 'blur' }
  ],
  wechat_app_id: [
    { pattern: /^wx[a-z0-9]{16}$/i, message: 'AppID 格式不正确', trigger: 'blur' }
  ]
}

function handleLogoSelect(url: string) {
  form.logo = url
}

function handleBannerSelect(url: string) {
  if (editingBannerIndex.value >= 0 && editingBannerIndex.value < form.banners.length) {
    form.banners[editingBannerIndex.value].image = url
  }
  editingBannerIndex.value = -1
}

function handleWechatSelect(url: string) {
  form.wechat_qrcode = url
}

function handleShareImageSelect(url: string) {
  form.share_image = url
}

function editBanner(index: number) {
  editingBannerIndex.value = index
  showBannerPicker.value = true
}

function addBanner() {
  if (form.banners.length < 5) {
    form.banners.push({ image: '', link: '' })
  }
}

function removeBanner(index: number) {
  if (form.banners.length > 1) {
    form.banners.splice(index, 1)
  }
}

function addNotice() {
  if (form.notices.length < 5) {
    form.notices.push('')
  }
}

function removeNotice(index: number) {
  if (form.notices.length > 1) {
    form.notices.splice(index, 1)
  }
}

async function loadConfig() {
  loading.value = true
  try {
    const res = await request.get<any>('/operator/shop/config')
    if (res && res.data) {
      const data = res.data
      // 基本信息
      form.name = data.shop_name || ''
      form.slogan = data.shop_slogan || ''
      form.logo = data.shop_logo || ''
      form.description = data.shop_description || ''
      form.notices = data.shop_notices?.length ? data.shop_notices : ['']
      
      // 联系信息
      form.contact_phone = data.contact_phone || ''
      form.contact_email = data.contact_email || ''
      form.address = data.contact_address || ''
      form.business_hours = data.business_hours || ''
      
      // 小程序/公众号
      form.mini_app_id = data.mini_app_id || ''
      form.mini_app_secret = ''
      form.wechat_app_id = data.wechat_app_id || ''
      form.wechat_app_secret = ''
      form.share_title = data.share_title || ''
      form.share_desc = data.share_desc || ''
      form.share_image = data.share_image || ''
      
      // 检查密钥是否已配置
      miniSecretConfigured.value = data.mini_app_secret === '******'
      wechatSecretConfigured.value = data.wechat_app_secret === '******'
      
      // 从 settings 中读取扩展字段
      const settings = data.settings || {}
      // 如果有保存的 banners，使用它们；否则显示一个空的占位符
      if (settings.banners && settings.banners.length > 0) {
        form.banners = settings.banners
      } else {
        form.banners = [{ image: '', link: '' }]
      }
      form.contact_name = settings.contact_name || ''
      form.service_phone = settings.service_phone || ''
      form.wechat_qrcode = settings.wechat_qrcode || data.service_qr_code || ''
      // 协议设置
      form.user_agreement = settings.user_agreement || ''
      form.privacy_policy = settings.privacy_policy || ''
    }
  } catch (error) {
    console.error('Failed to load shop config:', error)
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  // 验证基本信息表单
  if (basicFormRef.value) {
    try {
      await basicFormRef.value.validate()
    } catch {
      activeTab.value = 'basic'
      ElMessage.warning('请检查基本信息填写是否正确')
      return
    }
  }

  // 验证小程序配置表单
  if (wechatFormRef.value) {
    try {
      await wechatFormRef.value.validate()
    } catch {
      activeTab.value = 'wechat'
      ElMessage.warning('请检查小程序配置填写是否正确')
      return
    }
  }

  saving.value = true
  try {
    // 过滤掉没有图片的 banner
    const validBanners = form.banners.filter(b => b.image)
    // 过滤掉空的公告
    const validNotices = form.notices.filter(n => n.trim())
    
    // 构建请求数据
    const data: any = {
      shop_name: form.name,
      shop_slogan: form.slogan,
      shop_logo: form.logo,
      shop_description: form.description,
      shop_notices: validNotices.length ? validNotices : ['欢迎光临本店'],
      contact_phone: form.contact_phone,
      contact_email: form.contact_email,
      contact_address: form.address,
      business_hours: form.business_hours,
      // 小程序/公众号
      mini_app_id: form.mini_app_id,
      wechat_app_id: form.wechat_app_id,
      share_title: form.share_title,
      share_desc: form.share_desc,
      share_image: form.share_image,
      service_qr_code: form.wechat_qrcode,
      settings: {
        banners: validBanners,
        contact_name: form.contact_name,
        service_phone: form.service_phone,
        wechat_qrcode: form.wechat_qrcode,
        user_agreement: form.user_agreement,
        privacy_policy: form.privacy_policy
      }
    }
    
    // 只有填写了密钥才发送
    if (form.mini_app_secret) {
      data.mini_app_secret = form.mini_app_secret
    }
    if (form.wechat_app_secret) {
      data.wechat_app_secret = form.wechat_app_secret
    }
    
    await request.put('/operator/shop/config', data)
    ElMessage.success('配置保存成功')
    
    // 保存成功后，更新本地的 banners 为有效的 banners
    // 如果没有有效的 banners，保留一个空的占位符
    if (validBanners.length > 0) {
      form.banners = validBanners
    } else {
      form.banners = [{ image: '', link: '' }]
    }
    
    // 更新公告
    if (validNotices.length > 0) {
      form.notices = validNotices
    } else {
      form.notices = ['']
    }
    
  } catch (error: any) {
    console.error('Failed to save shop config:', error)
    ElMessage.error(error.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function testMiniProgramConfig() {
  testingMiniProgram.value = true
  try {
    const res = await request.post<any>('/operator/shop/miniprogram/test')
    if (res.success) {
      ElMessage.success(res.message || '小程序配置验证成功')
    } else {
      ElMessage.error(res.message || '验证失败')
    }
  } catch (error: any) {
    console.error('Test mini program config failed:', error)
    ElMessage.error(error.message || '测试失败')
  } finally {
    testingMiniProgram.value = false
  }
}

// 默认用户协议模板
const defaultAgreement = `<h3>用户服务协议</h3>
<p>欢迎您使用本小程序服务！请您仔细阅读以下条款，如果您对本协议的任何条款表示异议，您可以选择不使用本服务。</p>

<h4>一、服务内容</h4>
<p>1. 本小程序为用户提供商品浏览、购买、订单管理等电子商务服务。</p>
<p>2. 本小程序有权随时对服务内容进行调整，并以公告形式通知用户。</p>

<h4>二、用户注册</h4>
<p>1. 用户在使用本服务前需要注册账号，注册时应提供真实、准确的个人信息。</p>
<p>2. 用户应妥善保管账号和密码，因用户原因导致的账号安全问题由用户自行承担。</p>

<h4>三、用户行为规范</h4>
<p>1. 用户不得利用本服务从事违法违规活动。</p>
<p>2. 用户不得干扰本服务的正常运行。</p>
<p>3. 用户不得侵犯他人合法权益。</p>

<h4>四、知识产权</h4>
<p>本小程序的所有内容，包括但不限于文字、图片、音频、视频、软件等，均受知识产权法律保护。</p>

<h4>五、免责声明</h4>
<p>1. 因不可抗力导致的服务中断，本小程序不承担责任。</p>
<p>2. 用户因使用本服务产生的任何直接或间接损失，本小程序不承担责任。</p>

<h4>六、协议修改</h4>
<p>本小程序有权随时修改本协议，修改后的协议将在小程序内公布，用户继续使用本服务即视为同意修改后的协议。</p>

<h4>七、法律适用</h4>
<p>本协议的订立、执行和解释及争议的解决均应适用中华人民共和国法律。</p>`

// 默认隐私政策模板
const defaultPrivacy = `<h3>隐私政策</h3>
<p>我们深知个人信息对您的重要性，我们将按照法律法规要求，采取相应安全保护措施，尽力保护您的个人信息安全可控。</p>

<h4>一、我们收集的信息</h4>
<p>1. <strong>账号信息</strong>：当您注册账号时，我们会收集您的手机号码、微信昵称、头像等信息。</p>
<p>2. <strong>订单信息</strong>：当您下单购买商品时，我们会收集您的收货地址、联系方式等信息。</p>
<p>3. <strong>设备信息</strong>：我们可能会收集您的设备型号、操作系统版本等信息，用于优化服务体验。</p>

<h4>二、我们如何使用信息</h4>
<p>1. 为您提供商品购买、订单管理等核心服务。</p>
<p>2. 为您提供客户服务和售后支持。</p>
<p>3. 改进和优化我们的服务。</p>
<p>4. 保障交易安全，防范欺诈风险。</p>

<h4>三、信息的共享</h4>
<p>1. 我们不会将您的个人信息出售给第三方。</p>
<p>2. 为完成订单配送，我们可能会将您的收货信息共享给物流服务商。</p>
<p>3. 根据法律法规要求，我们可能会向有关部门提供您的信息。</p>

<h4>四、信息的保护</h4>
<p>1. 我们采用业界标准的安全技术保护您的个人信息。</p>
<p>2. 我们会定期审查信息收集、存储和处理实践。</p>
<p>3. 我们限制员工和承包商访问个人信息的权限。</p>

<h4>五、您的权利</h4>
<p>1. 您可以查询、更正您的个人信息。</p>
<p>2. 您可以删除您的账号和相关信息。</p>
<p>3. 您可以撤回您的授权同意。</p>

<h4>六、未成年人保护</h4>
<p>我们非常重视对未成年人个人信息的保护。如果您是未成年人，请在监护人指导下使用我们的服务。</p>

<h4>七、隐私政策的更新</h4>
<p>我们可能会适时修订本隐私政策，修订后的政策将在小程序内公布。</p>

<h4>八、联系我们</h4>
<p>如果您对本隐私政策有任何疑问，请通过小程序内的客服功能联系我们。</p>`

function fillDefaultAgreement() {
  form.user_agreement = defaultAgreement
  ElMessage.success('已填充默认用户协议模板')
}

function fillDefaultPrivacy() {
  form.privacy_policy = defaultPrivacy
  ElMessage.success('已填充默认隐私政策模板')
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
}

.config-tabs {
  margin-top: -10px;
}

.config-form {
  max-width: 800px;
  padding-top: 20px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.configured-tip {
  color: #67c23a;
  font-weight: 500;
}

.image-upload-section {
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.image-upload-box {
  width: 150px;
  height: 120px;
  border: 1px dashed #d9d9d9;
  border-radius: 8px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: border-color 0.3s;
}

.image-upload-box:hover {
  border-color: #409eff;
}

.logo-box, .qrcode-box {
  width: 120px;
  height: 120px;
}

.image-preview {
  width: 100%;
  height: 100%;
  position: relative;
}

.image-preview img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  background: #f5f7fa;
}

.image-mask {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: #fff;
  opacity: 0;
  transition: opacity 0.3s;
}

.image-preview:hover .image-mask {
  opacity: 1;
}

.image-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: #8c939d;
  background: #fafafa;
}

.image-placeholder .el-icon {
  font-size: 28px;
  margin-bottom: 8px;
}

.upload-tips {
  font-size: 12px;
  color: #909399;
  line-height: 1.8;
}

.upload-tips p {
  margin: 0;
}

/* Banner Section */
.banner-section {
  width: 100%;
}

.banner-list {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
}

.banner-item {
  width: 220px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  overflow: hidden;
  background: #fff;
}

.banner-preview {
  width: 100%;
  height: 90px;
  cursor: pointer;
  position: relative;
  background: #f5f7fa;
}

.banner-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.banner-empty {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: #909399;
  font-size: 12px;
}

.banner-empty .el-icon {
  font-size: 24px;
  margin-bottom: 5px;
}

.banner-mask {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  justify-content: center;
  align-items: center;
  color: #fff;
  opacity: 0;
  transition: opacity 0.3s;
}

.banner-preview:hover .banner-mask {
  opacity: 1;
}

.banner-info {
  padding: 8px;
}

.banner-actions {
  padding: 0 8px 8px;
  display: flex;
  justify-content: flex-end;
}

:deep(.el-divider__text) {
  font-weight: 500;
  color: #303133;
}

/* Notices Section */
.notices-section {
  width: 100%;
}

.notice-item {
  display: flex;
  gap: 10px;
  margin-bottom: 10px;
  align-items: center;
}

.notice-item .el-input {
  flex: 1;
}

:deep(.el-alert) {
  margin-bottom: 20px;
}

:deep(.el-alert a) {
  color: #409eff;
}

/* Agreement Form */
.agreement-form {
  max-width: 100%;
}

.agreement-form :deep(.el-textarea__inner) {
  font-family: monospace;
  font-size: 13px;
  line-height: 1.6;
}
</style>
