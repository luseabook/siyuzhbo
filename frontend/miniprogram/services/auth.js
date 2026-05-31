// services/auth.js - 认证服务
const { post, get, setToken, clearToken, getToken } = require('./request')
const apiConfig = require('../config/api')

const USER_INFO_MODAL_SKIP_KEY = 'user_info_modal_skip_time'
const PENDING_USER_INFO_PROMPT_KEY = 'pending_user_info_prompt'

/**
 * 获取微信登录code
 * @returns {Promise<{code: string}>}
 */
function getWxLoginCode() {
  return new Promise((resolve, reject) => {
    wx.login({
      success: (res) => {
        if (res.code) {
          resolve(res)
        } else {
          reject(new Error('获取登录凭证失败'))
        }
      },
      fail: (err) => {
        reject(new Error(err.errMsg || '微信登录失败'))
      }
    })
  })
}

/**
 * 微信授权登录（仅使用code）
 * @returns {Promise<{token: string, user: object}>}
 */
async function wxLogin() {
  const loginRes = await getWxLoginCode()
  
  const res = await post(apiConfig.paths.auth.login, {
    code: loginRes.code,
    source: 'miniprogram'
  })
  
  const data = res.data || res
  return {
    token: data.token,
    user: data.user
  }
}

/**
 * 微信手机号登录
 * @param {object} phoneData - 手机号加密数据
 * @param {string} phoneData.encryptedData - 加密数据
 * @param {string} phoneData.iv - 加密向量
 * @param {string} [phoneData.code] - 手机号获取的code（新版API）
 * @returns {Promise<{token: string, user: object}>}
 */
async function wxPhoneLogin(phoneData) {
  const loginRes = await getWxLoginCode()
  
  const requestData = {
    code: loginRes.code
  }
  
  // 支持新版和旧版手机号获取API
  if (phoneData.code) {
    // 新版API：使用 getPhoneNumber 返回的 code
    requestData.phone_code = phoneData.code
  } else if (phoneData.encryptedData && phoneData.iv) {
    // 旧版API：使用加密数据
    requestData.encrypted_data = phoneData.encryptedData
    requestData.iv = phoneData.iv
  }
  
  const res = await post(apiConfig.paths.auth.login, requestData)
  
  const data = res.data || res
  return {
    token: data.token,
    user: data.user
  }
}

/**
 * 刷新Token
 * @returns {Promise<{token: string}>}
 */
async function refreshToken() {
  const currentToken = getToken()
  if (!currentToken) {
    throw new Error('无有效Token')
  }
  
  const res = await post(apiConfig.paths.auth.refresh, {}, {
    showError: false
  })
  
  const data = res.data || res
  return {
    token: data.token
  }
}

/**
 * 获取用户信息
 * @returns {Promise<object>}
 */
async function getUserInfo() {
  const res = await get(apiConfig.paths.user.info)
  return res.data || res
}

/**
 * 检查Token是否有效
 * @returns {boolean}
 */
function isTokenValid() {
  const token = getToken()
  if (!token) return false
  
  // 尝试解析JWT获取过期时间
  try {
    const parts = token.split('.')
    if (parts.length !== 3) return false
    
    const payload = JSON.parse(atob(parts[1]))
    const exp = payload.exp
    
    if (!exp) return true // 没有过期时间则认为有效
    
    // 提前5分钟认为过期，以便有时间刷新
    const now = Math.floor(Date.now() / 1000)
    return exp > now + 300
  } catch (e) {
    // 解析失败则认为有效，让后端验证
    return true
  }
}

/**
 * 检查Token是否即将过期（5-30分钟内）
 * @returns {boolean}
 */
function isTokenExpiringSoon() {
  const token = getToken()
  if (!token) return false
  
  try {
    const parts = token.split('.')
    if (parts.length !== 3) return false
    
    const payload = JSON.parse(atob(parts[1]))
    const exp = payload.exp
    
    if (!exp) return false
    
    const now = Math.floor(Date.now() / 1000)
    const timeUntilExpiry = exp - now
    
    // 5-30分钟内过期
    return timeUntilExpiry > 300 && timeUntilExpiry < 1800
  } catch (e) {
    return false
  }
}

/**
 * 检查是否已登录
 * @returns {boolean}
 */
function isLoggedIn() {
  const token = getToken()
  const userInfo = wx.getStorageSync('userInfo')
  return !!(token && userInfo)
}

/**
 * 登出
 */
function logout() {
  clearToken()
  wx.removeStorageSync('userInfo')
}

/**
 * 保存登录状态
 * @param {string} token 
 * @param {object} userInfo 
 */
function saveLoginState(token, userInfo) {
  setToken(token)
  wx.setStorageSync('userInfo', userInfo)
  // 保存 openid 用于支付
  if (userInfo && userInfo.openid) {
    wx.setStorageSync('openid', userInfo.openid)
  }
}

/**
 * 获取用户 openid
 * @returns {string|null}
 */
function getOpenId() {
  return wx.getStorageSync('openid') || null
}

/**
 * 绑定手机号（已登录用户）
 * @param {object} phoneData - 手机号数据
 * @param {string} [phoneData.code] - 手机号获取的code（新版API）
 * @param {string} [phoneData.encryptedData] - 加密数据（旧版API）
 * @param {string} [phoneData.iv] - 加密向量（旧版API）
 * @returns {Promise<{phone: string}>}
 */
async function bindPhone(phoneData) {
  const requestData = {}
  
  // 新版API返回code
  if (phoneData.code) {
    requestData.phone_code = phoneData.code
  }
  // 旧版API返回加密数据
  if (phoneData.encryptedData && phoneData.iv) {
    requestData.encrypted_data = phoneData.encryptedData
    requestData.iv = phoneData.iv
  }
  
  const res = await post('/user/bind-phone', requestData)
  const data = res.data || res
  return {
    phone: data.phone
  }
}

/**
 * 检查用户信息是否完整
 * @param {object} userInfo - 用户信息
 * @returns {boolean}
 */
function isUserInfoComplete(userInfo) {
  if (!userInfo) return false
  
  // 检查昵称
  const hasNickname = userInfo.nickname && 
    userInfo.nickname !== 'WechatUser' && 
    !userInfo.nickname.startsWith('微信用户')
  
  // 检查头像
  const hasAvatar = !!userInfo.avatar
  
  // 检查手机号
  const hasPhone = !!userInfo.phone
  
  // 三项都有才算完整
  return hasNickname && hasAvatar && hasPhone
}

/**
 * 检查是否应该显示信息补全弹窗
 * @param {object} userInfo - 用户信息
 * @returns {boolean}
 */
function shouldShowUserInfoModal(userInfo) {
  // 信息已完整，不显示
  if (isUserInfoComplete(userInfo)) return false
  
  // 检查是否在24小时内跳过过
  const skipTime = wx.getStorageSync(USER_INFO_MODAL_SKIP_KEY)
  if (skipTime) {
    const hoursPassed = (Date.now() - skipTime) / (1000 * 60 * 60)
    if (hoursPassed < 24) return false
  }
  
  return true
}

/**
 * 标记登录后需要在非交易页面提示完善资料
 * @param {object} userInfo - 用户信息
 */
function markPendingUserInfoPrompt(userInfo) {
  if (shouldShowUserInfoModal(userInfo)) {
    wx.setStorageSync(PENDING_USER_INFO_PROMPT_KEY, true)
    return
  }

  wx.removeStorageSync(PENDING_USER_INFO_PROMPT_KEY)
}

/**
 * 消费待完善资料提示，只允许展示一次
 * @param {object} userInfo - 用户信息
 * @returns {boolean}
 */
function consumePendingUserInfoPrompt(userInfo) {
  const pending = wx.getStorageSync(PENDING_USER_INFO_PROMPT_KEY)
  if (!pending) return false

  wx.removeStorageSync(PENDING_USER_INFO_PROMPT_KEY)
  return shouldShowUserInfoModal(userInfo)
}

/**
 * 需要登录的页面检查
 * @param {string} [redirectUrl] - 登录后跳转的页面
 * @returns {boolean} - 是否已登录
 */
function requireLogin(redirectUrl) {
  if (isLoggedIn() && isTokenValid()) {
    return true
  }
  
  // 保存当前页面路径，登录后返回
  if (redirectUrl) {
    wx.setStorageSync('login_redirect', redirectUrl)
  } else {
    const pages = getCurrentPages()
    if (pages.length > 0) {
      const currentPage = pages[pages.length - 1]
      const url = '/' + currentPage.route
      const options = currentPage.options || {}
      const query = Object.keys(options)
        .map(key => `${key}=${options[key]}`)
        .join('&')
      wx.setStorageSync('login_redirect', query ? `${url}?${query}` : url)
    }
  }
  
  wx.navigateTo({
    url: '/pages/login/index',
    fail: () => {
      wx.switchTab({ url: '/pages/user/index' })
    }
  })
  
  return false
}

/**
 * 获取登录后的重定向URL
 * @returns {string|null}
 */
function getLoginRedirect() {
  const url = wx.getStorageSync('login_redirect')
  wx.removeStorageSync('login_redirect')
  return url || null
}

module.exports = {
  getWxLoginCode,
  wxLogin,
  wxPhoneLogin,
  refreshToken,
  getUserInfo,
  isTokenValid,
  isTokenExpiringSoon,
  isLoggedIn,
  logout,
  saveLoginState,
  requireLogin,
  getLoginRedirect,
  getOpenId,
  bindPhone,
  isUserInfoComplete,
  shouldShowUserInfoModal,
  markPendingUserInfoPrompt,
  consumePendingUserInfoPrompt
}
