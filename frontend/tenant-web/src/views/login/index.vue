<template>
  <div class="login-container">
    <!-- 背景动画 -->
    <div class="bg-animation">
      <div class="shape shape-1"></div>
      <div class="shape shape-2"></div>
      <div class="shape shape-3"></div>
      <div class="shape shape-4"></div>
    </div>

    <!-- 左侧介绍区域 -->
    <div class="intro-section">
      <div class="intro-content">
        <div class="logo-wrapper">
          <el-icon :size="56"><VideoPlay /></el-icon>
        </div>
        <h1 class="intro-title">直播电商运营平台</h1>
        <p class="intro-subtitle">一站式直播带货解决方案</p>
        
        <div class="feature-list">
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon><ShoppingCart /></el-icon>
            </div>
            <div class="feature-text">
              <h4>商品管理</h4>
              <p>轻松管理商品库存与上架</p>
            </div>
          </div>
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon><VideoCamera /></el-icon>
            </div>
            <div class="feature-text">
              <h4>直播管理</h4>
              <p>一键开播，实时互动</p>
            </div>
          </div>
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon><TrendCharts /></el-icon>
            </div>
            <div class="feature-text">
              <h4>数据分析</h4>
              <p>全方位数据统计与分析</p>
            </div>
          </div>
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon><Wallet /></el-icon>
            </div>
            <div class="feature-text">
              <h4>财务管理</h4>
              <p>订单结算与佣金管理</p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 右侧登录区域 -->
    <div class="login-section">
      <div class="login-card">
        <div class="login-header">
          <h2 class="login-title">欢迎回来</h2>
          <p class="login-desc">请登录您的运营账号</p>
        </div>

        <el-form :model="form" :rules="rules" ref="formRef" class="login-form" size="large">
          <el-form-item prop="username">
            <el-input
              v-model="form.username"
              placeholder="请输入用户名/手机号"
              :prefix-icon="User"
              clearable
            />
          </el-form-item>
          <el-form-item prop="password">
            <el-input
              v-model="form.password"
              type="password"
              placeholder="请输入密码"
              :prefix-icon="Lock"
              show-password
              @keyup.enter="handleLogin"
            />
          </el-form-item>
          
          <div class="login-options">
            <el-checkbox v-model="rememberMe">7天内自动登录</el-checkbox>
            <el-link type="primary" :underline="false">忘记密码？</el-link>
          </div>

          <el-form-item>
            <el-button
              type="primary"
              @click="handleLogin"
              :loading="loading"
              class="login-btn"
            >
              {{ loading ? '登录中...' : '登 录' }}
            </el-button>
          </el-form-item>

          <div class="other-login">
            <el-divider>
              <span class="divider-text">其他登录方式</span>
            </el-divider>
            <div class="social-login">
              <el-tooltip content="微信扫码登录" placement="top">
                <div class="social-btn wechat">
                  <el-icon :size="20"><ChatDotRound /></el-icon>
                </div>
              </el-tooltip>
              <el-tooltip content="手机验证码登录" placement="top">
                <div class="social-btn phone">
                  <el-icon :size="20"><Iphone /></el-icon>
                </div>
              </el-tooltip>
            </div>
          </div>
        </el-form>

        <div class="login-footer">
          <span>还没有账号？</span>
          <el-link type="primary" :underline="false">联系管理员开通</el-link>
        </div>
      </div>

      <div class="copyright">
        © 2024 直播电商运营平台 · 技术支持
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import {
  User,
  Lock,
  VideoPlay,
  VideoCamera,
  ShoppingCart,
  TrendCharts,
  Wallet,
  ChatDotRound,
  Iphone
} from '@element-plus/icons-vue'
import { useUserStore } from '@/store/user'
import { authApi } from '@/api/auth'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const formRef = ref<FormInstance>()
const loading = ref(false)
const rememberMe = ref(true)

const form = reactive({ username: '', password: '' })
const rules: FormRules = {
  username: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度在 6 到 20 个字符', trigger: 'blur' }
  ]
}

// 从URL或localStorage获取租户ID（兼容旧版本，新版本后端会自动处理）
function getTenantId(): string {
  // 优先从URL参数获取
  const urlTenantId = route.query.tenant_id as string
  if (urlTenantId) {
    localStorage.setItem('tenant_id', urlTenantId)
    return urlTenantId
  }
  // 其次从localStorage获取
  return localStorage.getItem('tenant_id') || ''
}

async function handleLogin() {
  await formRef.value?.validate()

  loading.value = true
  try {
    const res = await authApi.login({
      username: form.username,
      password: form.password
    })

    // 保存租户ID（如果有）
    const tenantId = getTenantId()
    if (tenantId) {
      localStorage.setItem('tenant_id', tenantId)
    }

    if (res.token) {
      userStore.setToken(res.token)
    }

    userStore.setUserInfo({
      id: res.operator.id,
      name: res.operator.name,
      phone: res.operator.phone,
      avatar: res.operator.avatar,
      role: res.operator.role,
      tenantId: tenantId || res.tenant_id
    })

    ElMessage.success('登录成功')
    router.push('/dashboard')
  } catch {
    // Error already handled by request interceptor
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  // 页面加载完成
})
</script>

<style lang="scss" scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  position: relative;
  overflow: hidden;
  background-color: #ffffff;
}

// Background blur decorative elements on the right
.bg-animation {
  position: absolute;
  top: 0;
  left: 50%;
  right: 0;
  bottom: 0;
  overflow: hidden;
  pointer-events: none;

  .shape {
    position: absolute;
    border-radius: 50%;
    filter: blur(120px);
    opacity: 0.15;
    transition: all 1s cubic-bezier(0.16, 1, 0.3, 1);
  }

  .shape-1 {
    width: 400px;
    height: 400px;
    top: -100px;
    right: -100px;
    background: var(--accent-color);
  }

  .shape-2 {
    width: 300px;
    height: 300px;
    bottom: -50px;
    right: 10%;
    background: var(--accent-gold);
  }

  .shape-3, .shape-4 {
    display: none;
  }
}

// Left Intro Section - High Contrast Deep Charcoal
.intro-section {
  flex: 1.2;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 80px;
  background-color: #111111;
  position: relative;
  z-index: 2;
  border-right: 1px solid rgba(255, 255, 255, 0.05);

  &::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-image: radial-gradient(circle at 20% 30%, rgba(255, 255, 255, 0.02) 1px, transparent 1px);
    background-size: 24px 24px;
    opacity: 0.8;
  }

  .intro-content {
    max-width: 440px;
    color: #ffffff;
    position: relative;
    z-index: 3;
    animation: fadeInUp 0.8s cubic-bezier(0.16, 1, 0.3, 1) both;
  }

  .logo-wrapper {
    width: 72px;
    height: 72px;
    background: rgba(255, 255, 255, 0.05);
    border-radius: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 32px;
    border: 1px solid rgba(255, 255, 255, 0.1);
    color: #ffffff;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.3);
    transition: transform 0.5s cubic-bezier(0.16, 1, 0.3, 1);

    &:hover {
      transform: scale(1.05) rotate(5deg);
      background: rgba(255, 255, 255, 0.08);
    }
  }

  .intro-title {
    font-size: 32px;
    font-weight: 700;
    margin-bottom: 12px;
    letter-spacing: 2px;
    color: #ffffff;
  }

  .intro-subtitle {
    font-size: 15px;
    opacity: 0.6;
    margin-bottom: 48px;
    color: #e5e5e5;
  }

  .feature-list {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 20px;
  }

  .feature-item {
    display: flex;
    align-items: flex-start;
    gap: 14px;
    padding: 16px;
    background: rgba(255, 255, 255, 0.02);
    border-radius: 12px;
    border: 1px solid rgba(255, 255, 255, 0.04);
    transition: all 0.4s cubic-bezier(0.16, 1, 0.3, 1);

    &:hover {
      background: rgba(255, 255, 255, 0.05);
      transform: translateY(-2px);
      border-color: rgba(255, 255, 255, 0.08);
    }

    .feature-icon {
      width: 36px;
      height: 36px;
      background: rgba(255, 255, 255, 0.05);
      border-radius: 8px;
      display: flex;
      align-items: center;
      justify-content: center;
      flex-shrink: 0;
      color: var(--accent-gold);

      .el-icon {
        font-size: 18px;
      }
    }

    .feature-text {
      h4 {
        font-size: 14px;
        font-weight: 600;
        margin-bottom: 4px;
        color: #ffffff;
      }

      p {
        font-size: 11px;
        opacity: 0.5;
        margin: 0;
        line-height: 1.4;
      }
    }
  }
}

// Right Login Section - Clean Pure White
.login-section {
  flex: 1;
  background: #ffffff;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px;
  position: relative;
  z-index: 2;
  animation: pageFadeIn 0.8s cubic-bezier(0.16, 1, 0.3, 1) both;
}

.login-card {
  width: 100%;
  max-width: 360px;
}

.login-header {
  text-align: left;
  margin-bottom: 36px;

  .login-title {
    font-size: 26px;
    font-weight: 700;
    color: #111111;
    margin-bottom: 8px;
    letter-spacing: 0.5px;
  }

  .login-desc {
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }
}

.login-form {
  :deep(.el-input__wrapper) {
    padding: 10px 16px;
    border-radius: 8px;
    box-shadow: 0 0 0 1px #e5e5e5 inset;
    background-color: #fafafa;
    transition: all 0.35s cubic-bezier(0.16, 1, 0.3, 1);

    &:hover {
      box-shadow: 0 0 0 1px #cccccc inset;
      background-color: #ffffff;
    }

    &.is-focus {
      box-shadow: 0 0 0 1px #111111 inset, 0 0 0 4px rgba(0, 0, 0, 0.05) inset;
      background-color: #ffffff;
    }
  }

  :deep(.el-input__inner) {
    height: 26px;
    font-size: 14px;
    color: #111111;
  }

  .login-options {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 24px;

    :deep(.el-checkbox__label) {
      font-size: 13px;
      color: var(--el-text-color-secondary);
    }
    
    :deep(.el-checkbox__input.is-checked .el-checkbox__inner) {
      background-color: #111111;
      border-color: #111111;
    }

    .el-link {
      font-size: 13px;
      color: var(--el-text-color-secondary);
      
      &:hover {
        color: #111111;
      }
    }
  }

  .login-btn {
    width: 100%;
    height: 46px;
    font-size: 15px;
    font-weight: 600;
    border-radius: 8px;
    background: #111111;
    color: #ffffff;
    border: none;
    transition: all 0.35s cubic-bezier(0.16, 1, 0.3, 1);
    letter-spacing: 2px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);

    &:hover {
      background: #2d2d2d;
      transform: translateY(-2px);
      box-shadow: 0 12px 24px rgba(0, 0, 0, 0.12);
    }

    &:active {
      transform: translateY(0) scale(0.98);
    }
  }
}

.other-login {
  margin-top: 32px;

  :deep(.el-divider__text) {
    background: #ffffff;
    padding: 0 16px;
  }

  .divider-text {
    color: var(--el-text-color-placeholder);
    font-size: 11px;
    letter-spacing: 0.5px;
  }

  .social-login {
    display: flex;
    justify-content: center;
    gap: 16px;
    margin-top: 16px;

    .social-btn {
      width: 42px;
      height: 42px;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      cursor: pointer;
      border: 1px solid #eeeeee;
      background: #ffffff;
      color: #666666;
      transition: all 0.35s cubic-bezier(0.16, 1, 0.3, 1);

      &:hover {
        transform: translateY(-2px) scale(1.05);
        border-color: #111111;
        color: #111111;
        box-shadow: 0 8px 16px rgba(0, 0, 0, 0.05);
      }

      &:active {
        transform: translateY(0) scale(0.95);
      }
    }
  }
}

.login-footer {
  text-align: center;
  margin-top: 32px;
  font-size: 13px;
  color: var(--el-text-color-secondary);

  .el-link {
    font-size: 13px;
    color: var(--accent-color);
    font-weight: 500;
  }
}

.copyright {
  position: absolute;
  bottom: 24px;
  font-size: 11px;
  color: var(--el-text-color-placeholder);
  letter-spacing: 0.5px;
}

@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translateY(16px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

// Responsive layout
@media (max-width: 1024px) {
  .login-container {
    flex-direction: column;
  }

  .intro-section {
    padding: 50px 24px;
    flex: none;
    border-right: none;
    border-bottom: 1px solid rgba(255, 255, 255, 0.05);

    .feature-list {
      display: none;
    }

    .intro-title {
      font-size: 26px;
      text-align: center;
    }
    
    .intro-subtitle {
      text-align: center;
      margin-bottom: 0;
    }
    
    .logo-wrapper {
      margin: 0 auto 20px;
    }
  }

  .login-section {
    width: 100%;
    flex: 1;
    padding: 48px 24px;
  }
}
</style>
