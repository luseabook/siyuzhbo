// store/user.js - 用户状态管理

// base64 解码（小程序兼容，替代 atob）
function base64Decode(str) {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/='
  let output = ''
  let i = 0
  str = str.replace(/[^A-Za-z0-9+/=]/g, '')
  while (i < str.length) {
    const a = chars.indexOf(str.charAt(i++))
    const b = chars.indexOf(str.charAt(i++))
    const c = chars.indexOf(str.charAt(i++))
    const d = chars.indexOf(str.charAt(i++))
    const n1 = (a << 2) | (b >> 4)
    const n2 = ((b & 15) << 4) | (c >> 2)
    const n3 = ((c & 3) << 6) | d
    output += String.fromCharCode(n1)
    if (c !== 64) output += String.fromCharCode(n2)
    if (d !== 64) output += String.fromCharCode(n3)
  }
  // 处理 UTF-8 多字节字符
  try {
    return decodeURIComponent(escape(output))
  } catch (e) {
    return output
  }
}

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
      
      const payload = JSON.parse(base64Decode(parts[1]))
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
      
      const payload = JSON.parse(base64Decode(parts[1]))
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

