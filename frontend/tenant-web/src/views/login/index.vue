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
    
    console.log('Login response:', res)
    console.log('Token:', res.token)
    
    // 保存租户ID（如果有）
    const tenantId = getTenantId()
    if (tenantId) {
      localStorage.setItem('tenant_id', tenantId)
    }
    
    if (res.token) {
      userStore.setToken(res.token)
      console.log('Token saved to store')
    } else {
      console.error('No token in response!')
    }
    
    userStore.setUserInfo({
      id: res.operator.id,
      name: res.operator.name,
      phone: res.operator.phone,
      avatar: res.operator.avatar,
      role: res.operator.role,
      tenantId: tenantId || res.tenant_id
    })
    
    // 验证token是否保存成功
    console.log('Saved token:', localStorage.getItem('tenant_token'))
    
    ElMessage.success('登录成功')
    router.push('/dashboard')
  } catch (error: any) {
    console.error('Login failed:', error)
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
  background: linear-gradient(135deg, #1e3c72 0%, #2a5298 50%, #1e3c72 100%);
}

// 背景动画
.bg-animation {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  overflow: hidden;
  pointer-events: none;

  .shape {
    position: absolute;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.05);
    animation: float 20s infinite ease-in-out;
  }

  .shape-1 {
    width: 500px;
    height: 500px;
    top: -200px;
    left: -100px;
    animation-delay: 0s;
  }

  .shape-2 {
    width: 300px;
    height: 300px;
    bottom: -100px;
    right: 30%;
    animation-delay: -5s;
  }

  .shape-3 {
    width: 200px;
    height: 200px;
    top: 40%;
    left: 40%;
    animation-delay: -10s;
  }

  .shape-4 {
    width: 400px;
    height: 400px;
    bottom: -150px;
    left: 20%;
    animation-delay: -15s;
  }
}

@keyframes float {
  0%, 100% {
    transform: translateY(0) rotate(0deg);
  }
  50% {
    transform: translateY(-30px) rotate(10deg);
  }
}

// 左侧介绍区域
.intro-section {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px;
  position: relative;
  z-index: 1;

  .intro-content {
    max-width: 480px;
    color: #fff;
  }

  .logo-wrapper {
    width: 90px;
    height: 90px;
    background: rgba(255, 255, 255, 0.15);
    border-radius: 24px;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 32px;
    backdrop-filter: blur(10px);
    border: 1px solid rgba(255, 255, 255, 0.2);
  }

  .intro-title {
    font-size: 36px;
    font-weight: 700;
    margin-bottom: 12px;
    letter-spacing: 2px;
  }

  .intro-subtitle {
    font-size: 16px;
    opacity: 0.8;
    margin-bottom: 48px;
  }

  .feature-list {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 24px;
  }

  .feature-item {
    display: flex;
    align-items: flex-start;
    gap: 16px;
    padding: 20px;
    background: rgba(255, 255, 255, 0.1);
    border-radius: 16px;
    backdrop-filter: blur(10px);
    border: 1px solid rgba(255, 255, 255, 0.1);
    transition: all 0.3s;

    &:hover {
      background: rgba(255, 255, 255, 0.15);
      transform: translateY(-4px);
    }

    .feature-icon {
      width: 44px;
      height: 44px;
      background: rgba(255, 255, 255, 0.2);
      border-radius: 12px;
      display: flex;
      align-items: center;
      justify-content: center;
      flex-shrink: 0;

      .el-icon {
        font-size: 22px;
      }
    }

    .feature-text {
      h4 {
        font-size: 15px;
        font-weight: 600;
        margin-bottom: 4px;
      }

      p {
        font-size: 12px;
        opacity: 0.7;
        margin: 0;
      }
    }
  }
}

// 右侧登录区域
.login-section {
  width: 520px;
  background: #fff;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px;
  position: relative;
  z-index: 1;
  box-shadow: -10px 0 40px rgba(0, 0, 0, 0.1);
}

.login-card {
  width: 100%;
  max-width: 380px;
}

.login-header {
  text-align: center;
  margin-bottom: 40px;

  .login-title {
    font-size: 28px;
    font-weight: 600;
    color: #1f2937;
    margin-bottom: 8px;
  }

  .login-desc {
    font-size: 14px;
    color: #6b7280;
  }
}

.login-form {
  :deep(.el-input__wrapper) {
    padding: 8px 16px;
    border-radius: 10px;
    box-shadow: 0 0 0 1px #e5e7eb inset;
    transition: all 0.3s;

    &:hover {
      box-shadow: 0 0 0 1px #c0c4cc inset;
    }

    &.is-focus {
      box-shadow: 0 0 0 1px #2a5298 inset;
    }
  }

  :deep(.el-input__inner) {
    height: 26px;
  }

  .login-options {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 24px;
  }

  .login-btn {
    width: 100%;
    height: 50px;
    font-size: 16px;
    font-weight: 500;
    border-radius: 10px;
    background: linear-gradient(135deg, #1e3c72 0%, #2a5298 100%);
    border: none;
    transition: all 0.3s;

    &:hover {
      transform: translateY(-2px);
      box-shadow: 0 8px 25px rgba(30, 60, 114, 0.4);
    }

    &:active {
      transform: translateY(0);
    }
  }
}

.other-login {
  margin-top: 32px;

  :deep(.el-divider__text) {
    background: #fff;
    padding: 0 16px;
  }

  .divider-text {
    color: #9ca3af;
    font-size: 12px;
  }

  .social-login {
    display: flex;
    justify-content: center;
    gap: 20px;
    margin-top: 20px;

    .social-btn {
      width: 48px;
      height: 48px;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      cursor: pointer;
      transition: all 0.3s;

      &.wechat {
        background: #07c160;
        color: #fff;

        &:hover {
          transform: scale(1.1);
          box-shadow: 0 4px 15px rgba(7, 193, 96, 0.4);
        }
      }

      &.phone {
        background: #409eff;
        color: #fff;

        &:hover {
          transform: scale(1.1);
          box-shadow: 0 4px 15px rgba(64, 158, 255, 0.4);
        }
      }
    }
  }
}

.login-footer {
  text-align: center;
  margin-top: 32px;
  font-size: 14px;
  color: #6b7280;
}

.copyright {
  position: absolute;
  bottom: 24px;
  font-size: 12px;
  color: #9ca3af;
}

// 响应式
@media (max-width: 1024px) {
  .login-container {
    flex-direction: column;
  }

  .intro-section {
    padding: 40px 20px;
    flex: none;

    .feature-list {
      display: none;
    }

    .intro-title {
      font-size: 28px;
    }
  }

  .login-section {
    width: 100%;
    flex: 1;
    border-radius: 32px 32px 0 0;
    margin-top: -32px;
    padding: 40px 24px;
  }
}
</style>
