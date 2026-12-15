<template>
  <el-container class="layout-container">
    <el-aside width="220px" class="aside">
      <div class="logo">
        <span class="logo-text">运营后台</span>
      </div>
      <el-scrollbar class="menu-scrollbar">
        <el-menu
          :default-active="activeMenu"
          router
          background-color="#ffffff"
          text-color="#555555"
          active-text-color="#111111"
          class="sidebar-menu"
        >
          <!-- 独立入口 -->
          <el-menu-item v-for="item in standaloneItems" :key="item.path" :index="item.path">
            <el-icon><HomeFilled /></el-icon>
            <template #title>{{ item.title }}</template>
          </el-menu-item>

          <!-- 分组菜单：结构与排序来自 @/router/menu，文案与图标来自路由 meta -->
          <el-sub-menu v-for="group in resolvedMenu" :key="group.key" :index="group.key">
            <template #title>
              <el-icon><component :is="group.icon" /></el-icon>
              <span>{{ group.label }}</span>
              <el-badge
                v-if="group.key === 'complaint' && complaintStore.pendingCount > 0"
                :value="complaintStore.pendingCount"
                :max="99"
                class="menu-badge"
              />
            </template>

            <!-- 二级分组（如「店铺装修 -> 页面装修」） -->
            <el-sub-menu v-for="sub in group.children" :key="sub.key" :index="sub.key">
              <template #title>{{ sub.label }}</template>
              <el-menu-item v-for="item in sub.items" :key="item.path" :index="item.path">
                <el-icon v-if="item.icon"><component :is="item.icon" /></el-icon>
                <span>{{ item.title }}</span>
              </el-menu-item>
            </el-sub-menu>

            <el-menu-item v-for="item in group.items" :key="item.path" :index="item.path">
              <el-icon v-if="item.icon"><component :is="item.icon" /></el-icon>
              <span>{{ item.title }}</span>
              <el-badge
                v-if="item.path === '/complaint' && complaintStore.pendingCount > 0"
                :value="complaintStore.pendingCount"
                :max="99"
                class="submenu-badge"
              />
            </el-menu-item>
          </el-sub-menu>
        </el-menu>
      </el-scrollbar>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div class="header-left">
          <span class="page-title">{{ pageTitle }}</span>
        </div>
        <div class="header-right">
          <!-- 客诉通知图标 -->
          <NotificationIcon ref="notificationIconRef" />
          
          <el-dropdown trigger="click">
            <span class="user-dropdown">
              <el-avatar :size="32" class="user-avatar">
                <el-icon><UserFilled /></el-icon>
              </el-avatar>
              <span class="user-name">{{ userStore.operatorName || '运营人员' }}</span>
              <el-icon class="arrow-icon"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="showChangePassword">
                  <el-icon><Key /></el-icon>
                  修改密码
                </el-dropdown-item>
                <el-dropdown-item divided @click="logout">
                  <el-icon><SwitchButton /></el-icon>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>

    <!-- 修改密码对话框 -->
    <el-dialog v-model="passwordDialogVisible" title="修改密码" width="400px">
      <el-form ref="passwordFormRef" :model="passwordForm" :rules="passwordRules" label-width="80px">
        <el-form-item label="原密码" prop="oldPassword">
          <el-input v-model="passwordForm.oldPassword" type="password" show-password placeholder="请输入原密码" />
        </el-form-item>
        <el-form-item label="新密码" prop="newPassword">
          <el-input v-model="passwordForm.newPassword" type="password" show-password placeholder="请输入新密码（至少6位）" />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input v-model="passwordForm.confirmPassword" type="password" show-password placeholder="请再次输入新密码" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="passwordDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="passwordLoading" @click="handleChangePassword">确定</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { computed, ref, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { RouteMeta } from 'vue-router'
import { useUserStore } from '@/store/user'
import { authApi } from '@/api/auth'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { SwitchButton, UserFilled, Key } from '@element-plus/icons-vue'
import { useComplaintStore } from '@/store/complaint'
import { NotificationIcon } from '@/components/complaint'
import { resolveMenu, resolveStandaloneMenu } from '@/router/menu'
import { onMounted } from 'vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const complaintStore = useComplaintStore()
const notificationIconRef = ref()

// 初始化时获取投诉统计数据（用于菜单角标）
onMounted(async () => {
  try {
    await complaintStore.fetchStatistics()
    await complaintStore.refreshUnreadCount()
  } catch (error) {
    // 静默失败，不影响页面加载
    console.error('获取投诉统计失败:', error)
  }
})

// 修改密码相关
const passwordDialogVisible = ref(false)
const passwordLoading = ref(false)
const passwordFormRef = ref<FormInstance>()
const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const validateConfirmPassword = (_rule: any, value: string, callback: any) => {
  if (value !== passwordForm.newPassword) {
    callback(new Error('两次输入的密码不一致'))
  } else {
    callback()
  }
}

const passwordRules: FormRules = {
  oldPassword: [
    { required: true, message: '请输入原密码', trigger: 'blur' }
  ],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

// 路由 path -> meta，菜单文案与图标全部从这里取，避免再手工维护一份文案
const routeMetaByPath = computed(() => {
  const map = new Map<string, RouteMeta>()
  for (const record of router.getRoutes()) {
    if (record.meta) {
      map.set(record.path, record.meta)
    }
  }
  return map
})

const getRouteMeta = (path: string) => routeMetaByPath.value.get(path)

const standaloneItems = computed(() => resolveStandaloneMenu(getRouteMeta))

const resolvedMenu = computed(() => resolveMenu(getRouteMeta))

// 当前高亮菜单：详情页用 meta.activeMenu 指回列表页，否则用当前路径
const activeMenu = computed(() => route.meta.activeMenu || route.path)

// 页头标题直接取路由 meta.title（详情页也能正确显示）
const pageTitle = computed(() => route.meta.title || '')

function showChangePassword() {
  passwordForm.oldPassword = ''
  passwordForm.newPassword = ''
  passwordForm.confirmPassword = ''
  passwordDialogVisible.value = true
}

async function handleChangePassword() {
  if (!passwordFormRef.value) return
  
  await passwordFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    passwordLoading.value = true
    try {
      await authApi.changePassword({
        old_password: passwordForm.oldPassword,
        new_password: passwordForm.newPassword
      })
      ElMessage.success('密码修改成功，请重新登录')
      passwordDialogVisible.value = false
      // 修改密码后退出登录
      userStore.logout()
      router.push('/login')
    } catch (error: any) {
      ElMessage.error(error.message || '密码修改失败')
    } finally {
      passwordLoading.value = false
    }
  })
}

function logout() {
  userStore.logout()
  router.push('/login')
}
</script>

<style lang="scss" scoped>
.layout-container {
  height: 100vh;
  display: flex;

  .aside {
    background-color: #ffffff;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    border-right: 1px solid var(--el-border-color);
    box-shadow: none;
    z-index: 10;
  }

  .logo {
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: #ffffff;
    border-bottom: 1px solid var(--el-border-color-light);
    flex-shrink: 0;

    .logo-text {
      color: #111111;
      font-size: 16px;
      font-weight: 700;
      letter-spacing: 2px;
      position: relative;
      display: inline-block;

      &::after {
        content: '';
        position: absolute;
        bottom: -4px;
        left: 0;
        width: 100%;
        height: 2px;
        background-color: var(--accent-color);
        transform: scaleX(0.3);
        transform-origin: left;
        transition: transform 0.4s cubic-bezier(0.16, 1, 0.3, 1);
      }

      &:hover::after {
        transform: scaleX(1);
      }
    }
  }

  .menu-scrollbar {
    flex: 1;
    overflow: hidden;

    :deep(.el-scrollbar__wrap) {
      overflow-x: hidden;
    }
  }

  .sidebar-menu {
    border-right: none;
    padding: 12px 0;

    // Capsule Style Menu Item
    .el-menu-item,
    :deep(.el-sub-menu__title) {
      height: 46px;
      line-height: 46px;
      margin: 4px 12px;
      border-radius: 8px;
      color: var(--el-text-color-regular);
      font-weight: 500;
      transition: all 0.35s cubic-bezier(0.16, 1, 0.3, 1) !important;

      .el-icon {
        font-size: 17px;
        margin-right: 10px;
        color: var(--el-text-color-secondary);
        transition: color 0.35s cubic-bezier(0.16, 1, 0.3, 1);
        vertical-align: middle;
      }

      &:hover {
        background-color: var(--el-border-color-lighter) !important;
        color: #111111 !important;
        transform: translateX(2px);

        .el-icon {
          color: #111111;
        }
      }
    }

    .el-menu-item {
      &.is-active {
        background-color: var(--accent-color-light) !important;
        color: var(--accent-color) !important;
        font-weight: 600;

        .el-icon {
          color: var(--accent-color);
        }

        &::before {
          content: '';
          position: absolute;
          left: 0;
          top: 13px;
          height: 20px;
          width: 3px;
          border-radius: 0 4px 4px 0;
          background-color: var(--accent-color);
        }
      }
    }

    :deep(.el-sub-menu) {
      .el-menu {
        background-color: #ffffff !important;
        padding: 2px 0;
      }

      .el-menu-item {
        margin: 2px 12px 2px 24px;
        padding-left: 20px !important;
        height: 40px;
        line-height: 40px;
        font-size: 13px;
        color: var(--el-text-color-secondary);

        &.is-active {
          background-color: var(--accent-color-light) !important;
          color: var(--accent-color) !important;
          font-weight: 600;
        }
      }
    }

    // Badge styling
    .menu-badge {
      margin-left: 8px;
      
      :deep(.el-badge__content) {
        background-color: #111111;
        color: #ffffff;
        border: none;
        font-size: 9px;
        height: 15px;
        line-height: 15px;
        padding: 0 4px;
      }
    }

    .submenu-badge {
      margin-left: auto;
      
      :deep(.el-badge__content) {
        background-color: #f56c6c;
        border: none;
        font-size: 10px;
        height: 16px;
        line-height: 16px;
        padding: 0 5px;
      }
    }
  }

  .header {
    background-color: #fff;
    border-bottom: 1px solid #e6e6e6;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 20px;
    box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);

    .header-left {
      .page-title {
        font-size: 16px;
        font-weight: 500;
        color: #303133;
      }
    }

    .header-right {
      display: flex;
      align-items: center;

      .user-dropdown {
        display: flex;
        align-items: center;
        cursor: pointer;
        padding: 8px 12px;
        border-radius: 4px;
        transition: background-color 0.3s;

        &:hover {
          background-color: #f5f7fa;
        }

        .user-avatar {
          background-color: #409eff;
          margin-right: 8px;
        }

        .user-name {
          color: #606266;
          font-size: 14px;
          margin-right: 4px;
        }

        .arrow-icon {
          color: #909399;
          font-size: 12px;
        }
      }
    }
  }

  .main {
    background-color: #f0f2f5;
    padding: 20px;
    overflow-y: auto;
  }
}
</style>
