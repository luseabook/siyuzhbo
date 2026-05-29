// app.js
const { checkTokenOnLaunch } = require('./utils/loginInterceptor')
const { featureSwitchStore, isReviewHiddenFeature } = require('./store/featureSwitch')
const { userStore } = require('./store/user')

App({
  globalData: {
    userInfo: null,
    isLoggedIn: false,
    token: '',
    promoterId: '',
    userId: '',
    systemInfo: null,
    statusBarHeight: 0,
    navBarHeight: 44,
    featureSwitch: null
  },

  onLaunch(options) {
    // 初始化系统信息
    this.initSystemInfo()
    
    // 初始化登录状态
    this.initLoginState()
    
    // 初始化 userStore
    userStore.init()
    
    // 检查Token有效性
    checkTokenOnLaunch()
    
    // 处理分享参数
    this.handleShareParams(options.query)
    
    // 获取功能开关配置 - 同时更新 store 和 globalData
    this.fetchFeatureSwitch()
  },

  onShow(options) {
    // 处理场景值和分享参数
    if (options.query && options.query.spread_id) {
      this.handleShareParams(options.query)
    }
  },

  // 初始化系统信息
  initSystemInfo() {
    try {
      const systemInfo = wx.getSystemInfoSync()
      this.globalData.systemInfo = systemInfo
      this.globalData.statusBarHeight = systemInfo.statusBarHeight || 20
      
      // 计算导航栏高度
      const menuButtonInfo = wx.getMenuButtonBoundingClientRect()
      const navBarHeight = (menuButtonInfo.top - systemInfo.statusBarHeight) * 2 + menuButtonInfo.height
      this.globalData.navBarHeight = navBarHeight
    } catch (e) {
      console.error('获取系统信息失败:', e)
    }
  },

  // 初始化登录状态
  initLoginState() {
    const token = wx.getStorageSync('token')
    const userInfo = wx.getStorageSync('userInfo')
    
    if (token && userInfo) {
      this.globalData.token = token
      this.globalData.userInfo = userInfo
      this.globalData.isLoggedIn = true
      this.globalData.userId = userInfo.id || ''
      this.globalData.promoterId = userInfo.promoter_id || ''
      
      // 检查待绑定的推广关系
      this.checkPendingSpread()
    }
  },

  // 处理分享参数
  handleShareParams(query) {
    const spreadId = query.spread_id || query.spreadId
    
    if (spreadId && spreadId !== this.globalData.userId) {
      // 存储到本地，登录后绑定
      wx.setStorageSync('pending_spread_id', spreadId)
      
      // 如果已登录，立即绑定
      if (this.globalData.isLoggedIn) {
        this.bindSpreadRelation(spreadId, 'share')
      }
    }
  },

  // 绑定推广关系
  async bindSpreadRelation(spreadId, source) {
    const { post } = require('./services/request')
    try {
      await post('/user/bind-spread', { spread_id: spreadId, source })
      wx.removeStorageSync('pending_spread_id')
    } catch (e) {
      console.error('绑定推广关系失败:', e)
    }
  },

  // 检查待绑定的推广关系
  checkPendingSpread() {
    const spreadId = wx.getStorageSync('pending_spread_id')
    if (spreadId) {
      this.bindSpreadRelation(spreadId, 'share')
    }
  },

  // 获取功能开关配置
  async fetchFeatureSwitch() {
    // 使用 store 加载功能开关
    await featureSwitchStore.load()
    
    // 同步到 globalData 以保持向后兼容
    this.globalData.featureSwitch = featureSwitchStore.config
  },

  // 检查功能是否可用
  isFeatureEnabled(feature) {
    // 优先使用 store
    if (featureSwitchStore.loaded) {
      return featureSwitchStore.isEnabled(feature)
    }
    
    // 降级使用 globalData
    const config = this.globalData.featureSwitch
    if (!config) return !isReviewHiddenFeature(feature)
    
    // 审核模式下隐藏直播、分销、秒杀、拼团、优惠券、红包
    if (config.review_mode) {
      if (feature === 'live' || feature === 'distribution' || 
          feature === 'seckill' || feature === 'combination' ||
          feature === 'coupon' || feature === 'red_packet') {
        return false
      }
    }
    
    const featureKey = `enable_${feature}`
    return config[featureKey] !== false
  },

  // 设置登录状态
  setLoginState(token, userInfo) {
    this.globalData.token = token
    this.globalData.userInfo = userInfo
    this.globalData.isLoggedIn = true
    this.globalData.userId = userInfo.id || ''
    this.globalData.promoterId = userInfo.promoter_id || ''
    
    wx.setStorageSync('token', token)
    wx.setStorageSync('userInfo', userInfo)
    
    // 同步更新 userStore
    userStore.setToken(token)
    userStore.setUserInfo(userInfo)
    
    // 登录后检查待绑定的推广关系
    this.checkPendingSpread()
  },

  // 清除登录状态
  clearLoginState() {
    this.globalData.token = ''
    this.globalData.userInfo = null
    this.globalData.isLoggedIn = false
    this.globalData.userId = ''
    this.globalData.promoterId = ''
    
    wx.removeStorageSync('token')
    wx.removeStorageSync('userInfo')
    
    // 同步更新 userStore
    userStore.logout()
  }
})
