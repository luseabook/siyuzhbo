<template>
  <el-container class="layout-container">
    <el-aside width="220px" class="aside">
      <div class="logo">
        <span class="logo-text">管理平台</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        :default-openeds="defaultOpeneds"
        router
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#ffffff"
        class="sidebar-menu"
      >
        <template v-for="route in menuRoutes" :key="route.path">
          <!-- 单级菜单项（无子路由或只有一个非隐藏子路由） -->
          <el-menu-item 
            v-if="!hasVisibleChildren(route)"
            :index="getMenuPath(route)"
          >
            <el-icon><component :is="getIcon(route.meta?.icon)" /></el-icon>
            <template #title>{{ route.meta?.title }}</template>
          </el-menu-item>

          <!-- 多级菜单（有多个非隐藏子路由） -->
          <el-sub-menu 
            v-else
            :index="route.path"
          >
            <template #title>
              <el-icon><component :is="getIcon(route.meta?.icon)" /></el-icon>
              <span>{{ route.meta?.title }}</span>
            </template>
            <template v-for="child in getVisibleChildren(route)" :key="child.path">
              <el-menu-item :index="getChildPath(route.path, child.path)">
                <el-icon><component :is="getIcon(child.meta?.icon)" /></el-icon>
                <template #title>{{ child.meta?.title }}</template>
              </el-menu-item>
            </template>
          </el-sub-menu>
        </template>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div class="header-left">
          <span class="page-title">{{ pageTitle }}</span>
        </div>
        <div class="header-right">
          <el-dropdown trigger="click">
            <span class="user-dropdown">
              <el-avatar :size="32" class="user-avatar">
                <el-icon><UserFilled /></el-icon>
              </el-avatar>
              <span class="user-name">管理员</span>
              <el-icon class="arrow-icon"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="logout">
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
  </el-container>
</template>

<script setup lang="ts">
import { computed, markRaw, type Component } from 'vue'
import { useRoute, useRouter, type RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/store/user'
import {
  SwitchButton,
  HomeFilled,
  User,
  List,
  DataLine,
  Connection,
  Wallet,
  VideoCamera,
  Setting,
  Lock,
  Document,
  Tools,
  Clock,
  Key,
  UserFilled,
  Stamp,
  Edit,
  Unlock,
  ArrowDown,
  TrendCharts,
  Bell
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

// 图标映射表
const iconMap: Record<string, Component> = {
  HomeFilled: markRaw(HomeFilled),
  User: markRaw(User),
  List: markRaw(List),
  DataLine: markRaw(DataLine),
  Connection: markRaw(Connection),
  Wallet: markRaw(Wallet),
  VideoCamera: markRaw(VideoCamera),
  Setting: markRaw(Setting),
  Lock: markRaw(Lock),
  Document: markRaw(Document),
  Tools: markRaw(Tools),
  Clock: markRaw(Clock),
  Key: markRaw(Key),
  UserFilled: markRaw(UserFilled),
  Stamp: markRaw(Stamp),
  Edit: markRaw(Edit),
  Unlock: markRaw(Unlock),
  TrendCharts: markRaw(TrendCharts),
  Bell: markRaw(Bell)
}

// 获取图标组件
function getIcon(iconName?: unknown): Component {
  if (!iconName || typeof iconName !== 'string') return markRaw(Document)
  return iconMap[iconName] || markRaw(Document)
}

// 从路由配置中获取菜单路由
const menuRoutes = computed(() => {
  const layoutRoute = router.options.routes.find(r => r.path === '/')
  if (!layoutRoute || !layoutRoute.children) return []
  
  // 过滤掉隐藏的路由
  return layoutRoute.children.filter(route => !route.meta?.hidden)
})

// 判断路由是否有可见的子路由
function hasVisibleChildren(route: RouteRecordRaw): boolean {
  if (!route.children) return false
  const visibleChildren = route.children.filter(child => !child.meta?.hidden)
  return visibleChildren.length > 0
}

// 获取可见的子路由
function getVisibleChildren(route: RouteRecordRaw): RouteRecordRaw[] {
  if (!route.children) return []
  return route.children.filter(child => !child.meta?.hidden)
}

// 获取菜单路径
function getMenuPath(route: RouteRecordRaw): string {
  // 如果有重定向，使用重定向路径
  if (route.redirect && typeof route.redirect === 'string') {
    return route.redirect
  }
  // 否则使用完整路径
  return `/${route.path}`
}

// 获取子路由的完整路径
function getChildPath(parentPath: string, childPath: string): string {
  // 如果子路径以 / 开头，直接返回
  if (childPath.startsWith('/')) return childPath
  // 否则拼接父路径
  return `/${parentPath}/${childPath}`
}

// 默认展开的菜单
const defaultOpeneds = computed(() => {
  const openeds: string[] = []
  menuRoutes.value.forEach(route => {
    if (hasVisibleChildren(route)) {
      openeds.push(route.path)
    }
  })
  return openeds
})

// 当前激活的菜单项
const activeMenu = computed(() => {
  const path = route.path
  // 处理带参数的路由，如 /tenant/:id
  if (path.startsWith('/tenant/') && path !== '/tenant/list') {
    return '/tenant/list'
  }
  if (path.startsWith('/system/config/')) {
    return '/system/config'
  }
  return path
})

// 页面标题 - 从路由 meta 中获取
const pageTitle = computed(() => {
  const matched = route.matched
  if (matched.length > 0) {
    const lastRoute = matched[matched.length - 1]
    return (lastRoute.meta?.title as string) || ''
  }
  return ''
})

function logout() {
  userStore.logout()
  router.push('/login')
}
</script>

<style lang="scss" scoped>
@import './default.scss';
</style>
