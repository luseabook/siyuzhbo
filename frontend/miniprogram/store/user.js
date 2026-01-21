// store/user.js - 用户状态管理

// 简化版用户 store，不依赖 mobx
const userStore = {
  // 状态
  userInfo: null,
  isLoggedIn: false,
  token: '',
  promoterId: '',

  // 计算属性
  get nickname() {
    return (this.userInfo && this.userInfo.nickname) || '未登录'
  },

  get avatar() {
    return (this.userInfo && this.userInfo.avatar) || '/assets/images/default-avatar.png'
  },

  get isPromoter() {
    return (this.userInfo && this.userInfo.is_promoter) || false
  },

  get userId() {
    return (this.userInfo && this.userInfo.id) || ''
  },

  // Actions
  setUserInfo(info) {
    this.userInfo = info
    this.isLoggedIn = !!info
    this.promoterId = (info && info.promoter_id) || ''
    if (info) {
      wx.setStorageSync('userInfo', info)
    }
  },

  setToken(token) {
    this.token = token
    wx.setStorageSync('token', token)
  },

  logout() {
    this.userInfo = null
    this.isLoggedIn = false
    this.token = ''
    this.promoterId = ''
    wx.removeStorageSync('token')
    wx.removeStorageSync('userInfo')
  },

  // 初始化 - 从本地存储恢复状态
  init() {
    const token = wx.getStorageSync('token')
    const userInfo = wx.getStorageSync('userInfo')
    if (token && userInfo) {
      this.token = token
      this.userInfo = userInfo
      this.isLoggedIn = true
      this.promoterId = userInfo.promoter_id || ''
    }
  },

  // 检查Token是否有效
  isTokenValid() {
    if (!this.token) return false
    
    try {
      const parts = this.token.split('.')
      if (parts.length !== 3) return false
      
      const payload = JSON.parse(atob(parts[1]))
      const exp = payload.exp
      
      if (!exp) return true
      
      const now = Math.floor(Date.now() / 1000)
      return exp > now + 300 // 提前5分钟认为过期
    } catch (e) {
      return true // 解析失败则认为有效
    }
  },

  // 检查是否需要刷新Token
  needsTokenRefresh() {
    if (!this.token) return false
    
    try {
      const parts = this.token.split('.')
      if (parts.length !== 3) return false
      
      const payload = JSON.parse(atob(parts[1]))
      const exp = payload.exp
      
      if (!exp) return false
      
      const now = Math.floor(Date.now() / 1000)
      const timeUntilExpiry = exp - now
      
      // 5-30分钟内过期需要刷新
      return timeUntilExpiry > 300 && timeUntilExpiry < 1800
    } catch (e) {
      return false
    }
  }
}

module.exports = { userStore }
