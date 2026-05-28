// services/request.js - 请求封装
const apiConfig = require('../config/api')
const { normalizeMediaFields } = require('../utils/media')

// 请求配置
const config = {
  baseURL: apiConfig.baseURL,
  timeout: apiConfig.timeout || 30000,
  maxRetries: 3,
  retryDelay: 1000
}

// Token刷新状态
let isRefreshing = false
let refreshSubscribers = []

/**
 * 添加刷新订阅者
 * @param {Function} callback 
 */
function subscribeTokenRefresh(callback) {
  refreshSubscribers.push(callback)
}

/**
 * 通知所有订阅者Token已刷新
 * @param {string} token 
 */
function onTokenRefreshed(token) {
  refreshSubscribers.forEach(callback => callback(token))
  refreshSubscribers = []
}

/**
 * 通知所有订阅者Token刷新失败
 * @param {Error} error 
 */
function onTokenRefreshFailed(error) {
  refreshSubscribers.forEach(callback => callback(null, error))
  refreshSubscribers = []
}

/**
 * 获取存储的Token
 * @returns {string} token
 */
function getToken() {
  return wx.getStorageSync('token') || ''
}

/**
 * 获取当前租户ID
 * 优先使用运行时存储，其次回退到静态构建配置
 * @returns {string} tenantID
 */
function getTenantId() {
  return wx.getStorageSync('tenant_id') || apiConfig.tenantID || ''
}

function getTenantHeader() {
  const tenantId = getTenantId()
  if (!tenantId) {
    return {}
  }

  return {
    'X-Tenant-ID': tenantId
  }
}

/**
 * 设置Token
 * @param {string} token 
 */
function setToken(token) {
  wx.setStorageSync('token', token)
}

/**
 * 清除Token
 */
function clearToken() {
  wx.removeStorageSync('token')
  wx.removeStorageSync('userInfo')
}

/**
 * 处理401错误 - Token过期
 * @param {Object} originalRequest - 原始请求配置
 * @returns {Promise}
 */
async function handleUnauthorized(originalRequest) {
  // 如果正在刷新Token，将请求加入队列
  if (isRefreshing) {
    return new Promise((resolve, reject) => {
      subscribeTokenRefresh((newToken, error) => {
        if (error) {
          reject(error)
        } else if (newToken) {
          // 使用新Token重试请求
          originalRequest.header = originalRequest.header || {}
          originalRequest.header['Authorization'] = `Bearer ${newToken}`
          resolve(request(originalRequest))
        } else {
          reject(new Error('Token刷新失败'))
        }
      })
    })
  }

  isRefreshing = true

  try {
    // 尝试刷新Token
    const refreshResult = await refreshTokenRequest()
    const newToken = refreshResult.token
    
    if (newToken) {
      setToken(newToken)
      onTokenRefreshed(newToken)
      
      // 使用新Token重试原始请求
      originalRequest.header = originalRequest.header || {}
      originalRequest.header['Authorization'] = `Bearer ${newToken}`
      return request(originalRequest)
    }
  } catch (refreshError) {
    console.error('Token刷新失败:', refreshError)
    onTokenRefreshFailed(refreshError)
  } finally {
    isRefreshing = false
  }

  // 刷新失败，清除登录状态并跳转登录页
  clearToken()
  
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1]
  const currentPath = currentPage ? currentPage.route : ''
  
  // 避免在登录页重复跳转
  if (currentPath !== 'pages/login/index') {
    // 保存当前页面路径
    if (currentPage) {
      const options = currentPage.options || {}
      const query = Object.keys(options)
        .map(key => `${key}=${options[key]}`)
        .join('&')
      const fullPath = query ? `/${currentPath}?${query}` : `/${currentPath}`
      wx.setStorageSync('login_redirect', fullPath)
    }
    
    wx.navigateTo({ 
      url: '/pages/login/index',
      fail: () => {
        wx.switchTab({ url: '/pages/user/index' })
      }
    })
  }
  
  throw new Error('未登录或登录已过期')
}

/**
 * 刷新Token请求 - 通过微信静默登录刷新
 * @returns {Promise<{token: string}>}
 */
async function refreshTokenRequest() {
  return new Promise((resolve, reject) => {
    // 使用微信静默登录获取新 token
    wx.login({
      success: (loginRes) => {
        if (!loginRes.code) {
          reject(new Error('微信登录失败'))
          return
        }
        
        // 调用后端微信登录接口
        wx.request({
          url: config.baseURL + '/auth/wx-login',
          method: 'POST',
          header: {
            'Content-Type': 'application/json',
            ...getTenantHeader()
          },
          data: { code: loginRes.code, source: 'miniprogram' },
          timeout: config.timeout,
          success: (res) => {
            if (res.statusCode >= 200 && res.statusCode < 300) {
              const data = (res.data && res.data.data) || res.data
              if (data && data.token) {
                resolve({ token: data.token })
              } else {
                reject(new Error('Token刷新失败'))
              }
            } else {
              reject(new Error('Token刷新失败'))
            }
          },
          fail: reject
        })
      },
      fail: reject
    })
  })
}

/**
 * 处理错误响应
 * @param {Object} error 错误对象
 * @param {Object} options 请求选项
 */
function handleError(error, options = {}) {
  const { showError = true } = options
  
  // 网络错误
  if (error.errMsg && error.errMsg.includes('timeout')) {
    if (showError) {
      wx.showToast({ title: '网络超时，请检查网络', icon: 'none' })
    }
    return
  }
  
  if (error.errMsg && error.errMsg.includes('fail')) {
    if (showError) {
      wx.showToast({ title: '网络连接失败', icon: 'none' })
    }
    return
  }
  
  // HTTP状态码错误
  const statusCode = error.statusCode
  
  if (statusCode === 401) {
    // 401 已在 request 函数中处理（带 Token 刷新重试），此处不重复触发
    return
  }
  
  if (statusCode === 403) {
    if (showError) {
      wx.showToast({ title: '权限不足', icon: 'none' })
    }
    return
  }
  
  if (statusCode === 404) {
    if (showError) {
      wx.showToast({ title: '资源不存在', icon: 'none' })
    }
    return
  }
  
  if (statusCode >= 500) {
    if (showError) {
      wx.showToast({ title: '服务器繁忙，请稍后重试', icon: 'none' })
    }
    return
  }
  
  // 其他错误
  if (showError) {
    const message = (error.data && error.data.message) || error.message || '请求失败'
    wx.showToast({ title: message, icon: 'none' })
  }
}

/**
 * 延迟函数
 * @param {number} ms 毫秒
 */
function delay(ms) {
  return new Promise(resolve => setTimeout(resolve, ms))
}

/**
 * 核心请求函数
 * @param {Object} options 请求选项
 * @returns {Promise}
 */
function request(options) {
  const {
    url,
    method = 'GET',
    data,
    header = {},
    showError = true,
    showLoading = false,
    loadingText = '加载中...',
    retry = true,
    retryCount = 0,
    skipAuth = false // 是否跳过认证检查
  } = options

  return new Promise((resolve, reject) => {
    // 显示加载提示
    if (showLoading) {
      wx.showLoading({ title: loadingText, mask: true })
    }

    // 获取Token
    const token = getToken()
    
    // 构建请求头
    const requestHeader = {
      'Content-Type': 'application/json',
      ...header
    }

    Object.assign(requestHeader, getTenantHeader())
    
    // 添加Authorization头
    if (token && !skipAuth) {
      requestHeader['Authorization'] = `Bearer ${token}`
    }

    // 构建完整URL
    const fullUrl = url.startsWith('http') ? url : config.baseURL + url

    wx.request({
      url: fullUrl,
      method,
      data,
      header: requestHeader,
      timeout: config.timeout,
      success: async (res) => {
        if (showLoading) {
          wx.hideLoading()
        }

        // 成功响应
        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(normalizeMediaFields(res.data))
          return
        }

        // 401 未授权 - 尝试刷新Token
        if (res.statusCode === 401 && !skipAuth) {
          try {
            const result = await handleUnauthorized({
              ...options,
              retryCount: 0 // 重置重试计数
            })
            resolve(result)
          } catch (authError) {
            reject({ statusCode: 401, message: '未登录或登录已过期' })
          }
          return
        }

        // 其他错误
        const error = {
          statusCode: res.statusCode,
          data: res.data,
          message: (res.data && res.data.message) || '请求失败'
        }
        handleError(error, { showError })
        reject(error)
      },
      fail: async (err) => {
        if (showLoading) {
          wx.hideLoading()
        }

        // 重试逻辑
        if (retry && retryCount < config.maxRetries) {
          console.log(`请求失败，第 ${retryCount + 1} 次重试...`)
          await delay(config.retryDelay * (retryCount + 1))
          
          try {
            const result = await request({
              ...options,
              retryCount: retryCount + 1
            })
            resolve(result)
          } catch (retryError) {
            reject(retryError)
          }
          return
        }

        handleError(err, { showError })
        reject(err)
      }
    })
  })
}

/**
 * GET请求
 * @param {string} url 请求地址
 * @param {Object} data 请求参数
 * @param {Object} options 其他选项
 */
function get(url, data, options = {}) {
  return request({ url, method: 'GET', data, ...options })
}

/**
 * POST请求
 * @param {string} url 请求地址
 * @param {Object} data 请求数据
 * @param {Object} options 其他选项
 */
function post(url, data, options = {}) {
  return request({ url, method: 'POST', data, ...options })
}

/**
 * PUT请求
 * @param {string} url 请求地址
 * @param {Object} data 请求数据
 * @param {Object} options 其他选项
 */
function put(url, data, options = {}) {
  return request({ url, method: 'PUT', data, ...options })
}

/**
 * DELETE请求
 * @param {string} url 请求地址
 * @param {Object} data 请求数据
 * @param {Object} options 其他选项
 */
function del(url, data, options = {}) {
  return request({ url, method: 'DELETE', data, ...options })
}

/**
 * 上传文件
 * @param {string} url 上传地址
 * @param {string} filePath 文件路径
 * @param {string} name 文件字段名
 * @param {Object} formData 额外表单数据
 * @param {Object} options 其他选项
 */
function upload(url, filePath, name = 'file', formData = {}, options = {}) {
  const { showLoading = true, loadingText = '上传中...' } = options

  return new Promise((resolve, reject) => {
    if (showLoading) {
      wx.showLoading({ title: loadingText, mask: true })
    }

    const token = getToken()
    const fullUrl = url.startsWith('http') ? url : config.baseURL + url

    wx.uploadFile({
      url: fullUrl,
      filePath,
      name,
      formData,
      header: {
        ...getTenantHeader(),
        'Authorization': token ? `Bearer ${token}` : ''
      },
      success: (res) => {
        if (showLoading) {
          wx.hideLoading()
        }

        if (res.statusCode >= 200 && res.statusCode < 300) {
          try {
            const data = JSON.parse(res.data)
            resolve(normalizeMediaFields(data))
          } catch (e) {
            resolve(normalizeMediaFields(res.data))
          }
        } else {
          const error = { statusCode: res.statusCode, message: '上传失败' }
          handleError(error, options)
          reject(error)
        }
      },
      fail: (err) => {
        if (showLoading) {
          wx.hideLoading()
        }
        handleError(err, options)
        reject(err)
      }
    })
  })
}

module.exports = {
  request,
  get,
  post,
  put,
  del,
  upload,
  getToken,
  getTenantId,
  setToken,
  clearToken,
  config
}
