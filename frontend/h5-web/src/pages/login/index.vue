<template>
  <view class="login-page">
    <!-- Logo区域 -->
    <view class="logo-section">
      <image :src="shopLogo" class="logo" mode="aspectFit" />
      <text class="title">{{ shopName }}</text>
      <text class="subtitle">{{ shopSlogan }}</text>
    </view>

    <!-- 登录表单 -->
    <view class="login-form">
      <!-- 手机号输入 -->
      <view class="form-item">
        <view class="input-wrapper">
          <text class="prefix">+86</text>
          <input 
            class="input" 
            v-model="phone" 
            type="number" 
            placeholder="请输入手机号" 
            maxlength="11"
            @input="onPhoneInput"
          />
          <text v-if="phone" class="clear-btn" @click="phone = ''">×</text>
        </view>
      </view>

      <!-- 验证码输入 -->
      <view class="form-item">
        <view class="input-wrapper">
          <input 
            class="input" 
            v-model="code" 
            type="number" 
            placeholder="请输入验证码" 
            maxlength="6"
          />
          <button 
            class="code-btn" 
            :class="{ disabled: !canSendCode || countdown > 0 }"
            :disabled="!canSendCode || countdown > 0 || sendingCode" 
            @click="handleSendCode"
          >
            <text v-if="sendingCode">发送中...</text>
            <text v-else-if="countdown > 0">{{ countdown }}s后重发</text>
            <text v-else>获取验证码</text>
          </button>
        </view>
      </view>

      <!-- 登录按钮 -->
      <button 
        class="login-btn" 
        :class="{ disabled: !canLogin }"
        :disabled="!canLogin || logging"
        @click="handleLogin"
      >
        {{ logging ? '登录中...' : '登录' }}
      </button>

      <!-- 微信一键登录 (仅微信小程序) -->
      <!-- #ifdef MP-WEIXIN -->
      <button 
        class="wx-btn" 
        open-type="getPhoneNumber"
        @getphonenumber="handleWxPhoneLogin"
        :disabled="!agreed || logging"
      >
        <view class="wx-icon-text">微</view>
        <text>{{ logging ? '登录中...' : '微信一键登录' }}</text>
      </button>
      <!-- #endif -->

      <!-- H5微信授权登录 -->
      <!-- #ifdef H5 -->
      <button 
        class="wx-btn" 
        @click="handleH5WxLogin"
        :disabled="!agreed"
        v-if="isWechatBrowser"
      >
        <view class="wx-icon-text">微</view>
        <text>微信授权登录</text>
      </button>
      <!-- #endif -->
    </view>

    <!-- 协议勾选 -->
    <view class="agreement">
      <view class="checkbox-wrapper" @click="agreed = !agreed">
        <view class="checkbox" :class="{ checked: agreed }">
          <text v-if="agreed" class="check-icon">✓</text>
        </view>
      </view>
      <text class="agreement-text">我已阅读并同意</text>
      <text class="link" @click="goAgreement('user')">《用户协议》</text>
      <text class="agreement-text">和</text>
      <text class="link" @click="goAgreement('privacy')">《隐私政策》</text>
    </view>

    <!-- 其他登录方式 -->
    <view class="other-login">
      <view class="divider">
        <view class="line"></view>
        <text class="text">其他登录方式</text>
        <view class="line"></view>
      </view>
      <view class="login-icons">
        <!-- 可扩展其他登录方式 -->
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useUserStore } from '../../store/user'
import { useShopStore } from '../../store/shop'
import { sendVerificationCode } from '../../api/auth'

const userStore = useUserStore()
const shopStore = useShopStore()

// 店铺信息
const shopName = computed(() => shopStore.shopName)
const shopSlogan = computed(() => shopStore.shopSlogan)
const shopLogo = computed(() => shopStore.shopLogo)

// 表单数据
const phone = ref('')
const code = ref('')
const agreed = ref(false)

// 状态
const countdown = ref(0)
const sendingCode = ref(false)
const logging = ref(false)
let timer: ReturnType<typeof setInterval> | null = null

// 是否在微信浏览器中
const isWechatBrowser = ref(false)

// 计算属性
const canSendCode = computed(() => /^1\d{10}$/.test(phone.value))
const canLogin = computed(() => 
  agreed.value && 
  /^1\d{10}$/.test(phone.value) && 
  /^\d{4,6}$/.test(code.value)
)

// 手机号输入处理
const onPhoneInput = () => {
  // 自动格式化手机号，只保留数字
  phone.value = phone.value.replace(/\D/g, '').slice(0, 11)
}

// 发送验证码
const handleSendCode = async () => {
  if (!canSendCode.value || countdown.value > 0 || sendingCode.value) return
  
  if (!agreed.value) {
    uni.showToast({ title: '请先同意用户协议', icon: 'none' })
    return
  }

  sendingCode.value = true
  try {
    await sendVerificationCode(phone.value)
    uni.showToast({ title: '验证码已发送', icon: 'success' })
    
    // 开始倒计时
    countdown.value = 60
    timer = setInterval(() => {
      countdown.value--
      if (countdown.value <= 0) {
        if (timer) {
          clearInterval(timer)
          timer = null
        }
      }
    }, 1000)
  } catch (error: any) {
    uni.showToast({ 
      title: error?.message || '发送失败，请稍后重试', 
      icon: 'none' 
    })
  } finally {
    sendingCode.value = false
  }
}

// 手机号+验证码登录
const handleLogin = async () => {
  if (!canLogin.value || logging.value) return

  logging.value = true
  try {
    const result = await userStore.login({ phone: phone.value, code: code.value })
    uni.showToast({ title: '登录成功', icon: 'success' })
    
    // 延迟返回上一页或跳转首页
    setTimeout(() => {
      // 检查是否需要完善资料
      const user = result?.user || userStore.userInfo
      const needProfile = !user?.avatar || 
                          !user?.nickname || 
                          user?.nickname?.startsWith('User')
      
      if (needProfile) {
        uni.showModal({
          title: '完善资料',
          content: '设置头像和昵称，让好友更容易认识你',
          confirmText: '去设置',
          cancelText: '稍后再说',
          success: (res) => {
            if (res.confirm) {
              uni.navigateTo({ url: '/pages/users/profile/index' })
            } else {
              navigateAfterLogin()
            }
          }
        })
      } else {
        navigateAfterLogin()
      }
    }, 1500)
  } catch (error: any) {
    uni.showToast({ 
      title: error?.message || '登录失败，请检查验证码', 
      icon: 'none' 
    })
  } finally {
    logging.value = false
  }
}

// 登录后跳转
const navigateAfterLogin = () => {
  const pages = getCurrentPages()
  if (pages.length > 1) {
    uni.navigateBack()
  } else {
    uni.switchTab({ url: '/pages/index/index' })
  }
}

// 微信手机号快捷登录（用户拒绝则降级为普通登录）
const handleWxPhoneLogin = async (e: any) => {
  if (!agreed.value) {
    uni.showToast({ title: '请先同意用户协议', icon: 'none' })
    return
  }
  
  if (logging.value) return
  
  logging.value = true
  
  try {
    // 先获取微信登录code
    const loginRes = await new Promise<UniApp.LoginRes>((resolve, reject) => {
      uni.login({
        provider: 'weixin',
        success: resolve,
        fail: reject
      })
    })
    
    let result: any
    
    // 检查用户是否授权了手机号
    if (e.detail.errMsg === 'getPhoneNumber:ok' && e.detail.code) {
      // 用户授权了手机号，使用手机号快捷登录
      result = await userStore.wxMiniProgramPhoneLogin(loginRes.code, e.detail.code)
    } else {
      // 用户拒绝授权手机号，使用普通微信登录
      console.log('用户拒绝授权手机号，使用普通登录')
      result = await userStore.wxMiniProgramLogin(loginRes.code)
    }
    
    uni.showToast({ title: '登录成功', icon: 'success' })
    
    setTimeout(() => {
      // 检查是否需要完善资料
      const user = result?.user || userStore.userInfo
      const needProfile = !user?.avatar || 
                          !user?.nickname || 
                          user?.nickname === 'WechatUser' ||
                          user?.nickname?.startsWith('User')
      
      if (needProfile) {
        uni.showModal({
          title: '完善资料',
          content: '设置头像和昵称，让好友更容易认识你',
          confirmText: '去设置',
          cancelText: '稍后再说',
          success: (res) => {
            if (res.confirm) {
              uni.navigateTo({ url: '/pages/users/profile/index' })
            } else {
              navigateAfterLogin()
            }
          }
        })
      } else {
        navigateAfterLogin()
      }
    }, 1500)
  } catch (error: any) {
    console.error('微信登录失败:', error)
    uni.showToast({ 
      title: error?.message || '登录失败', 
      icon: 'none' 
    })
  } finally {
    logging.value = false
  }
}

// H5微信授权登录
const handleH5WxLogin = () => {
  if (!agreed.value) {
    uni.showToast({ title: '请先同意用户协议', icon: 'none' })
    return
  }
  
  // 获取微信授权URL并跳转
  // 实际项目中需要配置微信公众号的appid和回调地址
  const appId = '' // 需要配置微信公众号appid
  const redirectUri = encodeURIComponent(window.location.href)
  const scope = 'snsapi_userinfo'
  const state = 'login'
  
  if (!appId) {
    uni.showToast({ title: '微信登录暂未配置', icon: 'none' })
    return
  }
  
  const authUrl = `https://open.weixin.qq.com/connect/oauth2/authorize?appid=${appId}&redirect_uri=${redirectUri}&response_type=code&scope=${scope}&state=${state}#wechat_redirect`
  window.location.href = authUrl
}

// 跳转协议页面
const goAgreement = (type: string) => {
  uni.navigateTo({ 
    url: `/pages/users/help/agreement?type=${type}&title=${type === 'user' ? '用户协议' : '隐私政策'}` 
  })
}

// 检测是否在微信浏览器中
const checkWechatBrowser = () => {
  // #ifdef H5
  const ua = navigator.userAgent.toLowerCase()
  isWechatBrowser.value = ua.includes('micromessenger')
  // #endif
}

// 处理H5微信授权回调
const handleWxCallback = async () => {
  // #ifdef H5
  const url = new URL(window.location.href)
  const wxCode = url.searchParams.get('code')
  const state = url.searchParams.get('state')
  
  if (wxCode && state === 'login') {
    // 清除URL中的code参数
    url.searchParams.delete('code')
    url.searchParams.delete('state')
    window.history.replaceState({}, '', url.toString())
    
    logging.value = true
    try {
      // 使用H5微信公众号登录
      await userStore.wxH5Login(wxCode)
      uni.showToast({ title: '登录成功', icon: 'success' })
      
      setTimeout(() => {
        uni.switchTab({ url: '/pages/index/index' })
      }, 1500)
    } catch (error: any) {
      uni.showToast({ 
        title: error?.message || '微信登录失败', 
        icon: 'none' 
      })
    } finally {
      logging.value = false
    }
  }
  // #endif
}

onMounted(() => {
  checkWechatBrowser()
  handleWxCallback()
})

onUnmounted(() => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
})
</script>

<style lang="scss" scoped>
.login-page {
  min-height: 100vh;
  background: linear-gradient(180deg, #fff5f0 0%, #ffffff 30%);
  padding: 0 40rpx;
  box-sizing: border-box;
}

// Logo区域
.logo-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 120rpx 0 60rpx;
}

.logo {
  width: 160rpx;
  height: 160rpx;
  border-radius: 32rpx;
}

.title {
  font-size: 44rpx;
  font-weight: bold;
  color: #333;
  margin-top: 24rpx;
}

.subtitle {
  font-size: 26rpx;
  color: #999;
  margin-top: 12rpx;
}

// 登录表单
.login-form {
  margin-top: 40rpx;
}

.form-item {
  margin-bottom: 32rpx;
}

.input-wrapper {
  display: flex;
  align-items: center;
  background: #f7f7f7;
  border-radius: 48rpx;
  padding: 0 32rpx;
  height: 96rpx;
}

.prefix {
  font-size: 30rpx;
  color: #333;
  margin-right: 16rpx;
  padding-right: 16rpx;
  border-right: 1rpx solid #ddd;
}

.input {
  flex: 1;
  font-size: 30rpx;
  color: #333;
  background: transparent;
}

.clear-btn {
  font-size: 36rpx;
  color: #ccc;
  padding: 0 16rpx;
}

.code-btn {
  font-size: 26rpx;
  color: #FF6B35;
  background: none;
  padding: 0 24rpx;
  white-space: nowrap;
  
  &.disabled {
    color: #999;
  }
  
  &::after {
    border: none;
  }
}

.login-btn {
  margin-top: 48rpx;
  background: linear-gradient(135deg, #FF6B35 0%, #FF8F5E 100%);
  color: #fff;
  height: 96rpx;
  border-radius: 48rpx;
  font-size: 34rpx;
  font-weight: 500;
  display: flex;
  align-items: center;
  justify-content: center;
  
  &.disabled {
    background: #ccc;
  }
  
  &::after {
    border: none;
  }
}

.wx-btn {
  margin-top: 24rpx;
  background: #07c160;
  color: #fff;
  height: 96rpx;
  border-radius: 48rpx;
  font-size: 34rpx;
  font-weight: 500;
  display: flex;
  align-items: center;
  justify-content: center;
  
  &::after {
    border: none;
  }
}

.wx-icon-text {
  width: 40rpx;
  height: 40rpx;
  background: #fff;
  color: #07c160;
  border-radius: 50%;
  font-size: 24rpx;
  font-weight: bold;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 12rpx;
}

// 协议勾选
.agreement {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  margin-top: 48rpx;
  padding: 0 20rpx;
}

.checkbox-wrapper {
  padding: 8rpx;
}

.checkbox {
  width: 32rpx;
  height: 32rpx;
  border: 2rpx solid #ddd;
  border-radius: 6rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 8rpx;
  
  &.checked {
    background: #FF6B35;
    border-color: #FF6B35;
  }
}

.check-icon {
  font-size: 22rpx;
  color: #fff;
}

.agreement-text {
  font-size: 24rpx;
  color: #999;
}

.link {
  font-size: 24rpx;
  color: #FF6B35;
}

// 其他登录方式
.other-login {
  margin-top: 80rpx;
}

.divider {
  display: flex;
  align-items: center;
  justify-content: center;
}

.divider .line {
  width: 80rpx;
  height: 1rpx;
  background: #eee;
}

.divider .text {
  font-size: 24rpx;
  color: #999;
  margin: 0 24rpx;
}

.login-icons {
  display: flex;
  justify-content: center;
  margin-top: 40rpx;
}
</style>
