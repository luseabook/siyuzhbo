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
            <el-link type="primary" :underline="false">忘记密码？</el-link>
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

        <div class="login-footer">
          <el-divider>
            <span class="divider-text">测试账号</span>
          </el-divider>
          <div class="test-account">
            <el-tag type="info" effect="plain">admin / admin123</el-tag>
          </div>
        </div>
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

const form = reactive({ username: 'admin', password: 'admin123' })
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
    console.log('Login response:', res)
    console.log('Token received:', res.token)
    
    userStore.setToken(res.token)
    userStore.setUserInfo({
      id: res.user.id,
      username: res.user.username,
      role: 'admin',
      permissions: []
    })
    
    // 确认 token 已保存
    console.log('Token saved to localStorage:', localStorage.getItem('admin_token'))
    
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
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

// 背景装饰
.bg-decoration {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  overflow: hidden;
  pointer-events: none;

  .circle {
    position: absolute;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.1);
  }

  .circle-1 {
    width: 400px;
    height: 400px;
    top: -100px;
    left: -100px;
  }

  .circle-2 {
    width: 300px;
    height: 300px;
    bottom: -50px;
    left: 30%;
  }

  .circle-3 {
    width: 200px;
    height: 200px;
    top: 20%;
    right: 40%;
  }
}

// 左侧品牌区域
.brand-section {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
  position: relative;
  z-index: 1;

  .brand-content {
    color: #fff;
    text-align: center;
    max-width: 400px;
  }

  .brand-logo {
    width: 80px;
    height: 80px;
    background: rgba(255, 255, 255, 0.2);
    border-radius: 20px;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 auto 24px;
    backdrop-filter: blur(10px);
  }

  .brand-title {
    font-size: 32px;
    font-weight: 600;
    margin-bottom: 8px;
    letter-spacing: 2px;
  }

  .brand-subtitle {
    font-size: 14px;
    opacity: 0.8;
    margin-bottom: 40px;
  }

  .brand-features {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 16px;
    text-align: left;

    .feature-item {
      display: flex;
      align-items: center;
      gap: 8px;
      padding: 12px 16px;
      background: rgba(255, 255, 255, 0.1);
      border-radius: 8px;
      backdrop-filter: blur(10px);
      font-size: 14px;

      .el-icon {
        color: #4ade80;
      }
    }
  }
}

// 右侧登录区域
.login-section {
  width: 480px;
  background: #fff;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
  position: relative;
  z-index: 1;
}

.login-card {
  width: 100%;
  max-width: 360px;
}

.login-header {
  text-align: center;
  margin-bottom: 32px;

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
    border-radius: 8px;
    box-shadow: 0 0 0 1px #e5e7eb inset;

    &:hover {
      box-shadow: 0 0 0 1px #c0c4cc inset;
    }

    &.is-focus {
      box-shadow: 0 0 0 1px #409eff inset;
    }
  }

  :deep(.el-input__inner) {
    height: 24px;
  }

  .remember-row {
    :deep(.el-form-item__content) {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
  }

  .login-btn {
    width: 100%;
    height: 48px;
    font-size: 16px;
    border-radius: 8px;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    border: none;
    transition: all 0.3s;

    &:hover {
      transform: translateY(-2px);
      box-shadow: 0 8px 20px rgba(102, 126, 234, 0.4);
    }

    &:active {
      transform: translateY(0);
    }
  }
}

.login-footer {
  margin-top: 24px;

  :deep(.el-divider__text) {
    background: #fff;
    padding: 0 16px;
  }

  .divider-text {
    color: #9ca3af;
    font-size: 12px;
  }

  .test-account {
    text-align: center;
    margin-top: 16px;

    :deep(.el-tag) {
      font-family: 'Monaco', 'Menlo', monospace;
      padding: 8px 16px;
    }
  }
}

.copyright {
  position: absolute;
  bottom: 24px;
  font-size: 12px;
  color: #9ca3af;
}

// 响应式
@media (max-width: 900px) {
  .login-container {
    flex-direction: column;
  }

  .brand-section {
    padding: 40px 20px;
    flex: none;

    .brand-features {
      display: none;
    }
  }

  .login-section {
    width: 100%;
    flex: 1;
    border-radius: 24px 24px 0 0;
    margin-top: -24px;
  }
}
</style>
