// utils/loginInterceptor.js - 登录拦截器
const authService = require('../services/auth')

/**
 * 需要登录的页面路径列表
 */
const REQUIRE_LOGIN_PAGES = [
  'pages/cart/index',
  'packageOrder/pages/confirm/index',
  'packageOrder/pages/list/index',
  'packageOrder/pages/detail/index',
  'packageOrder/pages/refund/index',
  'packageUser/pages/address/index',
  'packageUser/pages/coupon/index',
  'packageUser/pages/collection/index',
  'packageUser/pages/promoter/index',
  'packageUser/pages/profile/index',
  'packageUser/pages/feedback/index'
]

/**
 * 检查页面是否需要登录
 * @param {string} pagePath - 页面路径
 * @returns {boolean}
 */
function isLoginRequired(pagePath) {
  // 移除开头的斜杠
  const normalizedPath = pagePath.replace(/^\//, '')
  return REQUIRE_LOGIN_PAGES.some(path => normalizedPath.startsWith(path))
}

/**
 * 页面登录拦截器
 * 在页面onLoad中调用，如果未登录则跳转登录页
 * @param {Object} pageInstance - 页面实例 (this)
 * @param {Object} options - 页面参数
 * @returns {boolean} - 是否已登录
 */
function checkPageLogin(pageInstance, options = {}) {
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1]
  const pagePath = currentPage ? currentPage.route : ''
  
  // 检查是否需要登录
  if (!isLoginRequired(pagePath)) {
    return true
  }
  
  // 检查登录状态
  if (authService.isLoggedIn() && authService.isTokenValid()) {
    // 检查Token是否即将过期，如果是则后台刷新
    if (authService.isTokenExpiringSoon()) {
      silentRefreshToken()
    }
    return true
  }
  
  // 未登录，跳转登录页
  authService.requireLogin()
  return false
}

/**
 * 静默刷新Token
 */
async function silentRefreshToken() {
  try {
    const { token } = await authService.refreshToken()
    if (token) {
      const { setToken } = require('../services/request')
      setToken(token)
      
      // 更新app全局状态
      const app = getApp()
      if (app && app.globalData) {
        app.globalData.token = token
      }
    }
  } catch (e) {
    console.error('静默刷新Token失败:', e)
    // 静默失败不做处理，等下次请求时再处理
  }
}

/**
 * 创建带登录检查的页面配置
 * @param {Object} pageConfig - 原始页面配置
 * @returns {Object} - 增强后的页面配置
 */
function createProtectedPage(pageConfig) {
  const originalOnLoad = pageConfig.onLoad
  const originalOnShow = pageConfig.onShow
  
  return {
    ...pageConfig,
    
    data: {
      ...pageConfig.data,
      _isLoggedIn: false
    },
    
    onLoad(options) {
      // 检查登录状态
      const isLoggedIn = checkPageLogin(this, options)
      this.setData({ _isLoggedIn: isLoggedIn })
      
      if (!isLoggedIn) {
        return // 未登录，不执行原始onLoad
      }
      
      // 执行原始onLoad
      if (originalOnLoad) {
        originalOnLoad.call(this, options)
      }
    },
    
    onShow() {
      // 每次显示时检查登录状态
      const isLoggedIn = authService.isLoggedIn() && authService.isTokenValid()
      
      if (!isLoggedIn && this.data._isLoggedIn) {
        // 之前已登录但现在未登录，可能是Token过期
        this.setData({ _isLoggedIn: false })
        authService.requireLogin()
        return
      }
      
      if (isLoggedIn && !this.data._isLoggedIn) {
        // 之前未登录但现在已登录（从登录页返回）
        this.setData({ _isLoggedIn: true })
        // 重新加载页面数据
        if (this.loadData && typeof this.loadData === 'function') {
          this.loadData()
        }
      }
      
      // 执行原始onShow
      if (originalOnShow) {
        originalOnShow.call(this)
      }
    }
  }
}

/**
 * 装饰器：为方法添加登录检查
 * @param {Function} fn - 原始方法
 * @param {string} [redirectUrl] - 登录后重定向URL
 * @returns {Function} - 包装后的方法
 */
function requireLoginDecorator(fn, redirectUrl) {
  return function(...args) {
    if (!authService.isLoggedIn() || !authService.isTokenValid()) {
      authService.requireLogin(redirectUrl)
      return
    }
    return fn.apply(this, args)
  }
}

/**
 * 检查登录状态并执行回调
 * @param {Function} callback - 已登录时执行的回调
 * @param {string} [redirectUrl] - 登录后重定向URL
 */
function withLogin(callback, redirectUrl) {
  if (authService.isLoggedIn() && authService.isTokenValid()) {
    callback()
  } else {
    authService.requireLogin(redirectUrl)
  }
}

/**
 * 启动时检查Token有效性
 * 在app.js的onLaunch中调用
 */
async function checkTokenOnLaunch() {
  if (!authService.isLoggedIn()) {
    return
  }
  
  // 检查Token是否有效
  if (!authService.isTokenValid()) {
    // Token已过期，清除登录状态
    authService.logout()
    const app = getApp()
    if (app && app.clearLoginState) {
      app.clearLoginState()
    }
    return
  }
  
  // Token即将过期，尝试刷新
  if (authService.isTokenExpiringSoon()) {
    await silentRefreshToken()
  }
}

module.exports = {
  REQUIRE_LOGIN_PAGES,
  isLoginRequired,
  checkPageLogin,
  silentRefreshToken,
  createProtectedPage,
  requireLoginDecorator,
  withLogin,
  checkTokenOnLaunch
}
