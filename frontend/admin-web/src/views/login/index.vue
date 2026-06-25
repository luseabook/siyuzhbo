<template>
  <div class="login-container">
    <!-- 背景装饰 -->
    <div class="bg-decoration">
      <div class="circle circle-1"></div>
      <div class="circle circle-2"></div>
      <div class="circle circle-3"></div>
    </div>

    <!-- 左侧品牌区域 -->
    <div class="brand-section">
      <div class="brand-content">
        <div class="brand-logo">
          <el-icon :size="48"><VideoCamera /></el-icon>
        </div>
        <h1 class="brand-title">直播电商管理平台</h1>
        <p class="brand-subtitle">Live Commerce Admin Platform</p>
        <div class="brand-features">
          <div class="feature-item">
            <el-icon><Check /></el-icon>
            <span>多租户管理</span>
          </div>
          <div class="feature-item">
            <el-icon><Check /></el-icon>
            <span>实时数据监控</span>
          </div>
          <div class="feature-item">
            <el-icon><Check /></el-icon>
            <span>流量配额管理</span>
          </div>
          <div class="feature-item">
            <el-icon><Check /></el-icon>
            <span>系统安全可靠</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 右侧登录区域 -->
    <div class="login-section">
      <div class="login-card">
        <div class="login-header">
          <h2 class="login-title">欢迎登录</h2>
          <p class="login-desc">请输入您的账号信息</p>
        </div>

        <el-form :model="form" :rules="rules" ref="formRef" class="login-form" size="large">
          <el-form-item prop="username">
            <el-input
              v-model="form.username"
              placeholder="请输入用户名"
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
          <el-form-item class="remember-row">
            <el-checkbox v-model="rememberMe">记住我</el-checkbox>
            <el-link type="primary" :underline="false" disabled>忘记密码？</el-link>
          </el-form-item>
          <el-form-item>
            <el-button
              type="primary"
              @click="handleLogin"
              :loading="loading"
              class="login-btn"
            >
              <span v-if="!loading">登 录</span>
              <span v-else>登录中...</span>
            </el-button>
          </el-form-item>
        </el-form>

        <div class="login-footer"></div>
      </div>

      <div class="copyright">
        © 2024 直播电商管理平台 All Rights Reserved
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { User, Lock, VideoCamera, Check } from '@element-plus/icons-vue'
import { useUserStore } from '@/store/user'
import { post } from '@/api/request'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref<FormInstance>()
const loading = ref(false)
const rememberMe = ref(true)

const form = reactive({ username: '', password: '' })
const rules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名长度在 3 到 20 个字符', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度在 6 到 20 个字符', trigger: 'blur' }
  ]
}

interface LoginResponse {
  token: string
  refresh_token: string
  expires_at: string
  user: {
    id: string
    username: string
    email: string
    real_name: string
    status: string
  }
}

async function handleLogin() {
  await formRef.value?.validate()
  loading.value = true
  try {
    const res = await post<LoginResponse>('/public/login', {
      username: form.username,
      password: form.password
    })
    userStore.setToken(res.token)
    userStore.setUserInfo({
      id: res.user.id,
      username: res.user.username,
      role: res.user.status || 'admin',
      permissions: []
    })
    
    ElMessage.success('登录成功')
    
    // 延迟跳转确保 token 已保存
    await new Promise(resolve => setTimeout(resolve, 100))
    router.push('/dashboard')
  } catch (error) {
    console.error('Login failed:', error)
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  position: relative;
  overflow: hidden;
  background-color: #ffffff;
}

// Background blur decoration on the right
.bg-decoration {
  position: absolute;
  top: 0;
  left: 50%;
  right: 0;
  bottom: 0;
  overflow: hidden;
  pointer-events: none;

  .circle {
    position: absolute;
    border-radius: 50%;
    filter: blur(120px);
    opacity: 0.12;
    transition: all 1s cubic-bezier(0.16, 1, 0.3, 1);
  }

  .circle-1 {
    width: 400px;
    height: 400px;
    top: -100px;
    right: -100px;
    background: var(--accent-color);
  }

  .circle-2 {
    width: 300px;
    height: 300px;
    bottom: -50px;
    right: 15%;
    background: var(--accent-gold);
  }

  .circle-3 {
    display: none;
  }
}

// Left Brand Section - Deep Charcoal
.brand-section {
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
    background-image: radial-gradient(circle at 30% 20%, rgba(255, 255, 255, 0.02) 1px, transparent 1px);
    background-size: 20px 20px;
    opacity: 0.8;
  }

  .brand-content {
    color: #ffffff;
    max-width: 420px;
    text-align: left;
    position: relative;
    z-index: 3;
    animation: fadeInUp 0.8s cubic-bezier(0.16, 1, 0.3, 1) both;
  }

  .brand-logo {
    width: 72px;
    height: 72px;
    background: rgba(255, 255, 255, 0.05);
    border-radius: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 0 32px;
    backdrop-filter: blur(10px);
    border: 1px solid rgba(255, 255, 255, 0.1);
    color: #ffffff;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.3);
    transition: transform 0.5s cubic-bezier(0.16, 1, 0.3, 1);

    &:hover {
      transform: scale(1.05) rotate(-5deg);
      background: rgba(255, 255, 255, 0.08);
    }
  }

  .brand-title {
    font-size: 32px;
    font-weight: 700;
    margin-bottom: 8px;
    letter-spacing: 2px;
    color: #ffffff;
  }

  .brand-subtitle {
    font-size: 14px;
    opacity: 0.5;
    margin-bottom: 48px;
    color: #e5e5e5;
    letter-spacing: 1px;
    text-transform: uppercase;
  }

  .brand-features {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 16px;

    .feature-item {
      display: flex;
      align-items: center;
      gap: 10px;
      padding: 14px 18px;
      background: rgba(255, 255, 255, 0.02);
      border: 1px solid rgba(255, 255, 255, 0.04);
      border-radius: 10px;
      font-size: 13px;
      transition: all 0.4s cubic-bezier(0.16, 1, 0.3, 1);

      &:hover {
        background: rgba(255, 255, 255, 0.05);
        transform: translateY(-2px);
        border-color: rgba(255, 255, 255, 0.08);
      }

      .el-icon {
        color: var(--accent-gold);
        font-weight: bold;
      }
    }
  }
}

// Right Login Section - Pure White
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
  max-width: 340px;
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

  .remember-row {
    margin-bottom: 24px;
    
    :deep(.el-form-item__content) {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }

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
      color: var(--el-text-color-placeholder);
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

.login-footer {
  margin-top: 24px;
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
@media (max-width: 900px) {
  .login-container {
    flex-direction: column;
  }

  .brand-section {
    padding: 50px 24px;
    flex: none;
    border-right: none;
    border-bottom: 1px solid rgba(255, 255, 255, 0.05);

    .brand-features {
      display: none;
    }

    .brand-title {
      font-size: 26px;
      text-align: center;
    }
    
    .brand-subtitle {
      text-align: center;
      margin-bottom: 0;
    }
    
    .brand-logo {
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
