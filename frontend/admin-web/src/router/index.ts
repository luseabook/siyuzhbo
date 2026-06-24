import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { getAdminRouterBase } from '@/utils/runtimeBase'

/**
 * 路由元信息类型定义
 */
export interface RouteMeta {
  title: string
  icon?: string
  hidden?: boolean
}

/**
 * 登录页路由
 */
const loginRoute: RouteRecordRaw = {
  path: '/login',
  name: 'Login',
  component: () => import('@/views/login/index.vue'),
  meta: { title: '登录' }
}

/**
 * 工作台模块
 */
const dashboardRoutes: RouteRecordRaw = {
  path: 'dashboard',
  name: 'Dashboard',
  component: () => import('@/views/dashboard/index.vue'),
  meta: { title: '工作台', icon: 'HomeFilled' }
}

/**
 * 租户管理模块
 */
const tenantRoutes: RouteRecordRaw = {
  path: 'tenant',
  name: 'TenantManagement',
  redirect: '/tenant/list',
  meta: { title: '租户管理', icon: 'User' },
  children: [
    {
      path: 'list',
      name: 'TenantList',
      component: () => import('@/views/tenant/list.vue'),
      meta: { title: '租户列表', icon: 'List' }
    },
    {
      path: ':id',
      name: 'TenantDetail',
      component: () => import('@/views/tenant/detail.vue'),
      meta: { title: '租户详情', hidden: true }
    }
  ]
}

/**
 * 资源管理模块
 */
const resourceRoutes: RouteRecordRaw = {
  path: 'resource',
  name: 'ResourceManagement',
  redirect: '/resource/traffic',
  meta: { title: '资源管理', icon: 'DataLine' },
  children: [
    {
      path: 'traffic',
      name: 'TrafficManagement',
      component: () => import('@/views/resource/traffic.vue'),
      meta: { title: '流量管理', icon: 'Connection' }
    },
    {
      path: 'prepaid',
      name: 'PrepaidManagement',
      component: () => import('@/views/resource/prepaid.vue'),
      meta: { title: '预付费管理', icon: 'Wallet' }
    }
  ]
}

/**
 * 直播配置模块
 */
const liveRoutes: RouteRecordRaw = {
  path: 'live',
  name: 'LiveManagement',
  redirect: '/live/permission',
  meta: { title: '直播配置', icon: 'VideoCamera' },
  children: [
    {
      path: 'permission',
      name: 'LivePermission',
      component: () => import('@/views/live/permission.vue'),
      meta: { title: '推流权限', icon: 'Lock' }
    },
    {
      path: 'logs',
      name: 'LiveLogs',
      component: () => import('@/views/live/logs.vue'),
      meta: { title: '推流日志', icon: 'Document' }
    },
    {
      path: 'push-data',
      name: 'LivePushData',
      component: () => import('@/views/live/push-data.vue'),
      meta: { title: '推流数据', icon: 'DataLine' }
    }
  ]
}

/**
 * 系统配置模块
 */
const systemRoutes: RouteRecordRaw = {
  path: 'system',
  name: 'SystemManagement',
  redirect: '/system/config',
  meta: { title: '系统配置', icon: 'Setting' },
  children: [
    {
      path: 'config',
      name: 'SystemConfigIndex',
      component: () => import('@/views/system/config/index.vue'),
      meta: { title: '配置管理', icon: 'Tools' }
    },
    {
      path: 'config/:category',
      name: 'SystemConfigCategory',
      component: () => import('@/views/system/config/category.vue'),
      meta: { title: '分类配置', hidden: true }
    },
    {
      path: 'history',
      name: 'SystemHistory',
      component: () => import('@/views/system/history.vue'),
      meta: { title: '变更历史', icon: 'Clock' }
    }
  ]
}

/**
 * 权限管理模块
 */
const permissionRoutes: RouteRecordRaw = {
  path: 'permission',
  name: 'PermissionManagement',
  redirect: '/permission/admin',
  meta: { title: '权限管理', icon: 'Lock' },
  children: [
    {
      path: 'admin',
      name: 'AdminUsers',
      component: () => import('@/views/permission/admin.vue'),
      meta: { title: '管理员管理', icon: 'UserFilled' }
    },
    {
      path: 'role',
      name: 'RoleManagement',
      component: () => import('@/views/permission/role.vue'),
      meta: { title: '角色管理', icon: 'Stamp' }
    }
  ]
}

/**
 * 审计日志模块
 */
const auditRoutes: RouteRecordRaw = {
  path: 'audit',
  name: 'AuditManagement',
  redirect: '/audit/operation',
  meta: { title: '审计日志', icon: 'Document' },
  children: [
    {
      path: 'operation',
      name: 'OperationLog',
      component: () => import('@/views/audit/operation.vue'),
      meta: { title: '操作日志', icon: 'Edit' }
    },
    {
      path: 'login',
      name: 'LoginLog',
      component: () => import('@/views/audit/login.vue'),
      meta: { title: '登录日志', icon: 'Unlock' }
    }
  ]
}

/**
 * 流量统计模块
 * Requirements: 7.1, 8.1
 */
const trafficStatsRoutes: RouteRecordRaw = {
  path: 'traffic-stats',
  name: 'TrafficStats',
  redirect: '/traffic-stats/dashboard',
  meta: { title: '流量统计', icon: 'TrendCharts' },
  children: [
    {
      path: 'dashboard',
      name: 'TrafficDashboard',
      component: () => import('@/views/traffic/TrafficDashboard.vue'),
      meta: { title: '流量仪表盘', icon: 'DataLine' }
    },
    {
      path: 'alert-config',
      name: 'TrafficAlertConfig',
      component: () => import('@/views/traffic/TrafficAlertConfig.vue'),
      meta: { title: '告警配置', icon: 'Bell' }
    }
  ]
}

/**
 * 主布局路由
 */
const layoutRoutes: RouteRecordRaw = {
  path: '/',
  component: () => import('@/layouts/default.vue'),
  redirect: '/dashboard',
  children: [
    dashboardRoutes,
    tenantRoutes,
    resourceRoutes,
    liveRoutes,
    trafficStatsRoutes,
    systemRoutes,
    permissionRoutes,
    auditRoutes
  ]
}

/**
 * 旧路由重定向（保持向后兼容）
 */
const redirectRoutes: RouteRecordRaw[] = [
  {
    path: '/admin/:pathMatch(.*)*',
    redirect: to => {
      const rawPath = Array.isArray(to.params.pathMatch)
        ? to.params.pathMatch.join('/')
        : (to.params.pathMatch as string | undefined) || ''

      return rawPath ? `/${rawPath}` : '/'
    }
  },
  {
    path: '/tenants',
    redirect: '/tenant/list'
  },
  {
    path: '/tenants/:id',
    redirect: to => `/tenant/${to.params.id}`
  },
  {
    path: '/admin-users',
    redirect: '/permission/admin'
  },
  {
    path: '/roles',
    redirect: '/permission/role'
  },
  {
    path: '/traffic',
    redirect: '/resource/traffic'
  },
  {
    path: '/traffic/management',
    redirect: '/resource/traffic'
  },
  {
    path: '/traffic/prepaid',
    redirect: '/resource/prepaid'
  },
  {
    path: '/traffic/dashboard',
    redirect: '/traffic-stats/dashboard'
  },
  {
    path: '/traffic/alerts',
    redirect: '/traffic-stats/alert-config'
  },
  {
    path: '/config',
    redirect: '/system/config'
  }
]

const routes: RouteRecordRaw[] = [
  loginRoute,
  layoutRoutes,
  ...redirectRoutes
]

const router = createRouter({
  history: createWebHistory(getAdminRouterBase(window.location.hostname)),
  routes
})

// Authentication guard
router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('admin_token')

  if (to.path === '/login') {
    // Already logged in, redirect to dashboard
    if (token) {
      next('/dashboard')
    } else {
      next()
    }
  } else {
    // Requires auth
    if (token) {
      next()
    } else {
      next('/login')
    }
  }
})

export default router
