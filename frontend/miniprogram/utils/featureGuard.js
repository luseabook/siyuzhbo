// utils/featureGuard.js - 功能开关页面访问控制
// **Validates: Requirements 28.1, 28.2, 28.3, 28.4, 28.5, 28.6, 28.7, 28.8, 28.9**

const { featureSwitchStore } = require('../store/featureSwitch')

/**
 * 页面与功能的映射关系
 * 定义哪些页面需要哪个功能开关
 */
const PAGE_FEATURE_MAP = {
  // 直播相关页面
  '/packageLive/pages/list/index': 'live',
  '/packageLive/pages/room/index': 'live',
  '/packageLive/pages/playback/index': 'live',
  '/packageLive/pages/playback-list/index': 'live',
  
  // 分销相关页面
  '/packageUser/pages/promoter/index': 'distribution',
  '/packageUser/pages/promoter/team': 'distribution',
  '/packageUser/pages/promoter/commission': 'distribution',
  '/packageUser/pages/promoter/withdraw': 'distribution',
  '/packageUser/pages/promoter/share': 'distribution',
  
  // 优惠券相关页面
  '/packageUser/pages/coupon/index': 'coupon',
  
  // 红包相关页面
  '/packageUser/pages/redpacket/index': 'red_packet',
  
  // 意见反馈相关页面
  '/packageUser/pages/feedback/index': 'feedback'
}

/**
 * 检查页面访问权限
 * @param {string} pagePath - 页面路径
 * @returns {Object} - { allowed: boolean, message: string | null }
 */
function checkPageAccess(pagePath) {
  // 标准化路径（移除查询参数）
  const normalizedPath = pagePath.split('?')[0]
  
  // 获取页面对应的功能
  const feature = PAGE_FEATURE_MAP[normalizedPath]
  
  // 如果页面不在映射中，允许访问
  if (!feature) {
    return { allowed: true, message: null }
  }
  
  // 检查功能是否启用
  const enabled = isFeatureEnabled(feature)
  
  if (!enabled) {
    return { allowed: false, message: '该功能暂未开放' }
  }
  
  return { allowed: true, message: null }
}

/**
 * 检查功能是否启用
 * @param {string} feature - 功能名称
 * @returns {boolean}
 */
function isFeatureEnabled(feature) {
  // 优先使用 store
  if (featureSwitchStore.loaded || featureSwitchStore.config) {
    return featureSwitchStore.isEnabled(feature)
  }
  
  // 降级使用 app.globalData
  const app = getApp()
  if (app && typeof app.isFeatureEnabled === 'function') {
    return app.isFeatureEnabled(feature)
  }
  
  // 配置未加载完成时，store 对审核敏感功能保持 fail closed
  return featureSwitchStore.isEnabled(feature)
}

/**
 * 页面访问守卫
 * 在页面 onLoad 中调用，如果功能被禁用则自动返回
 * @param {string} pagePath - 当前页面路径
 * @param {Object} options - 配置选项
 * @param {boolean} options.showModal - 是否显示弹窗提示，默认 true（审核模式下始终为 false）
 * @param {boolean} options.silentRedirect - 审核模式下是否静默重定向，默认 true
 * @param {Function} options.onBlocked - 被阻止时的回调
 * @returns {boolean} - 是否允许访问
 */
function guardPage(pagePath, options = {}) {
  const { showModal = true, silentRedirect = true, onBlocked } = options
  const result = checkPageAccess(pagePath)
  
  if (!result.allowed) {
    // 审核模式下：静默重定向到首页，不显示任何提示
    // 这样审核员不会看到任何与直播/分销相关的内容
    const shouldSilentRedirect = silentRedirect && (featureSwitchStore.reviewMode || !featureSwitchStore.loaded)
    
    if (shouldSilentRedirect) {
      // 直接重定向到首页，不显示任何弹窗或提示
      wx.reLaunch({ url: '/pages/index/index' })
    } else if (showModal) {
      wx.showModal({
        title: '提示',
        content: result.message || '该功能暂未开放',
        showCancel: false,
        success: () => {
          navigateBack()
        }
      })
    } else {
      wx.showToast({ title: result.message || '该功能暂未开放', icon: 'none' })
      setTimeout(() => navigateBack(), 1500)
    }
    
    if (typeof onBlocked === 'function') {
      onBlocked(result)
    }
    
    return false
  }
  
  return true
}

/**
 * 安全返回上一页
 */
function navigateBack() {
  wx.navigateBack({
    fail: () => {
      // 如果无法返回，跳转到首页
      wx.switchTab({ url: '/pages/index/index' })
    }
  })
}

/**
 * 获取功能对应的页面列表
 * @param {string} feature - 功能名称
 * @returns {string[]} - 页面路径列表
 */
function getFeaturePages(feature) {
  return Object.entries(PAGE_FEATURE_MAP)
    .filter(([_, f]) => f === feature)
    .map(([path]) => path)
}

/**
 * 获取所有受控页面
 * @returns {Object} - { pagePath: feature }
 */
function getAllControlledPages() {
  return { ...PAGE_FEATURE_MAP }
}

/**
 * 检查是否在审核模式
 * @returns {boolean}
 */
function isReviewMode() {
  return featureSwitchStore.reviewMode
}

/**
 * 获取功能开关配置
 * @returns {Object}
 */
function getFeatureSwitchConfig() {
  return featureSwitchStore.config || {}
}

/**
 * 确保功能开关已加载
 * @returns {Promise<void>}
 */
async function ensureLoaded() {
  if (!featureSwitchStore.loaded && !featureSwitchStore.loading) {
    await featureSwitchStore.load()
  }
}

module.exports = {
  PAGE_FEATURE_MAP,
  checkPageAccess,
  isFeatureEnabled,
  guardPage,
  navigateBack,
  getFeaturePages,
  getAllControlledPages,
  isReviewMode,
  getFeatureSwitchConfig,
  ensureLoaded
}
