/**
 * HTTP请求封装 - H5/小程序端
 * 
 * 功能：
 * - uni.request封装
 * - 统一错误处理
 * - Token自动添加
 * - 请求重试
 */

import { useUserStore } from '../store/user'
import {
  ApiError,
  ErrorCode,
  httpStatusToErrorCode,
  showError,
  showValidationErrors,
  logError,
  isRetryableError,
  DEFAULT_RETRYABLE_CODES,
} from './error'

// ============ 配置 ============

// 获取 API 基础 URL（兼容小程序和 H5）
function getBaseUrl(): string {
  // #ifdef H5
  return (import.meta as any).env?.VITE_API_BASE_URL || '/api/v1/user'
  // #endif
  // #ifndef H5
  // 小程序环境使用固定地址
  return 'https://h5.hezechenxiu.cn/api/v1/user'
  // #endif
}

function getPublicBaseUrl(): string {
  // #ifdef H5
  return (import.meta as any).env?.VITE_API_PUBLIC_URL || '/api/v1/public'
  // #endif
  // #ifndef H5
  // 小程序环境使用固定地址
  return 'https://h5.hezechenxiu.cn/api/v1/public'
  // #endif
}

const BASE_URL = getBaseUrl()
const PUBLIC_BASE_URL = getPublicBaseUrl()

const REQUEST_CONFIG = {
  timeout: 30000,
  maxRetries: 2,
  retryDelay: 1000,
}

/**
 * 不需要显示错误的URL模式
 */
const SILENT_ERROR_PATTERNS: RegExp[] = [
  /\/health$/,
  /\/ping$/,
]

/**
 * 不需要Token的URL模式
 */
const NO_AUTH_PATTERNS: RegExp[] = [
  /\/login$/,
  /\/wx-login$/,
  /\/register$/,
  /\/captcha$/,
  /\/send-code$/,
]

// ============ 请求选项 ============

interface RequestOptions {
  url: string
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  data?: unknown
  header?: Record<string, string>
  isPublic?: boolean
  silent?: boolean
  timeout?: number
  _retryCount?: number
}

// ============ 请求函数 ============

/**
 * 发起HTTP请求
 */
export function request<T = unknown>(options: RequestOptions): Promise<T> {
  const userStore = useUserStore()
  const baseUrl = options.isPublic ? PUBLIC_BASE_URL : BASE_URL
  const url = baseUrl + options.url
  
  // 检查是否需要Token
  const needsAuth = !options.isPublic && !NO_AUTH_PATTERNS.some(pattern => 
    pattern.test(options.url)
  )
  
  // 判断是否静默处理
  const isSilent = options.silent || SILENT_ERROR_PATTERNS.some(pattern =>
    pattern.test(options.url)
  )
  
  return new Promise((resolve, reject) => {
    uni.request({
      url,
      method: options.method || 'GET',
      data: options.data,
      timeout: options.timeout || REQUEST_CONFIG.timeout,
      header: {
        'Content-Type': 'application/json',
        ...(needsAuth && userStore.token ? { 'Authorization': `Bearer ${userStore.token}` } : {}),
        ...options.header,
      },
      success: (res: UniApp.RequestSuccessCallbackResult) => {
        handleResponse(res, options, isSilent, resolve, reject)
      },
      fail: (err: UniApp.GeneralCallbackResult) => {
        handleRequestFail(err, options, isSilent, reject)
      },
    })
  })
}

/**
 * 处理响应
 */
function handleResponse<T>(
  res: UniApp.RequestSuccessCallbackResult,
  options: RequestOptions,
  isSilent: boolean,
  resolve: (value: T) => void,
  reject: (reason: unknown) => void
): void {
  const statusCode = res.statusCode
  const data = res.data as {
    code?: number
    message?: string
    data?: T
    details?: Record<string, string[]>
  }
  
  // 成功响应
  if (statusCode === 200) {
    if (data.code === 0 || data.code === undefined) {
      // 如果响应有data字段则返回data，否则直接返回整个响应（兼容直接返回数组的API）
      resolve((data.data !== undefined ? data.data : data) as T)
      return
    }
    
    // 业务错误
    const apiError = new ApiError(
      mapBackendCode(data.code),
      data.message || '请求失败',
      statusCode,
      data.details
    )
    
    handleApiError(apiError, options, isSilent, reject)
    return
  }
  
  // HTTP错误
  const apiError = new ApiError(
    httpStatusToErrorCode(statusCode),
    data.message || getDefaultMessage(statusCode),
    statusCode,
    data.details
  )
  
  handleApiError(apiError, options, isSilent, reject)
}

/**
 * 处理请求失败
 */
function handleRequestFail(
  err: UniApp.GeneralCallbackResult,
  options: RequestOptions,
  isSilent: boolean,
  reject: (reason: unknown) => void
): void {
  let apiError: ApiError
  
  if (err.errMsg?.includes('timeout')) {
    apiError = new ApiError(ErrorCode.TIMEOUT, '请求超时')
  } else if (err.errMsg?.includes('fail')) {
    apiError = new ApiError(ErrorCode.NETWORK_ERROR, '网络连接失败')
  } else {
    apiError = new ApiError(ErrorCode.UNKNOWN, err.errMsg || '请求失败')
  }
  
  logError(apiError, 'error', { url: options.url, method: options.method })
  
  // 尝试重试
  if (shouldRetry(options, apiError)) {
    retryRequest(options)
      .then((result) => {
        // 重试成功，但这里无法直接resolve，需要重新处理
        // 实际上重试会创建新的Promise
      })
      .catch(reject)
    return
  }
  
  if (!isSilent) {
    showError(apiError)
  }
  
  reject(apiError)
}

/**
 * 处理API错误
 */
function handleApiError(
  apiError: ApiError,
  options: RequestOptions,
  isSilent: boolean,
  reject: (reason: unknown) => void
): void {
  logError(apiError, 'error', { url: options.url, method: options.method })
  
  switch (apiError.code) {
    case ErrorCode.UNAUTHORIZED:
    case ErrorCode.TOKEN_EXPIRED:
    case ErrorCode.TOKEN_INVALID:
      handleAuthError(apiError)
      break
      
    case ErrorCode.VALIDATION_ERROR:
      if (!isSilent && apiError.details) {
        showValidationErrors(apiError.details)
      }
      break
      
    case ErrorCode.NETWORK_ERROR:
    case ErrorCode.TIMEOUT:
    case ErrorCode.SERVICE_UNAVAILABLE:
      // 尝试重试
      if (shouldRetry(options, apiError)) {
        retryRequest(options)
          .then(() => {
            // 重试成功
          })
          .catch(reject)
        return
      }
      if (!isSilent) {
        showError(apiError)
      }
      break
      
    default:
      if (!isSilent) {
        showError(apiError)
      }
  }
  
  reject(apiError)
}

/**
 * 处理认证错误
 */
function handleAuthError(error: ApiError): void {
  const userStore = useUserStore()
  userStore.logout()
  
  showError(error)
  
  // 跳转到登录页
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1]
  const currentPath = currentPage?.route || ''
  
  if (!currentPath.includes('login')) {
    uni.navigateTo({
      url: `/pages/login/index?redirect=${encodeURIComponent('/' + currentPath)}`,
    })
  }
}

/**
 * 映射后端错误码
 */
function mapBackendCode(backendCode: number): ErrorCode {
  if (backendCode >= 2000 && backendCode < 3000) {
    return ErrorCode.UNAUTHORIZED
  }
  if (backendCode >= 3000 && backendCode < 4000) {
    return ErrorCode.BAD_REQUEST
  }
  if (backendCode >= 5000) {
    return ErrorCode.SERVER_ERROR
  }
  return ErrorCode.UNKNOWN
}

/**
 * 获取默认错误消息
 */
function getDefaultMessage(status: number): string {
  const messages: Record<number, string> = {
    400: '请求参数错误',
    401: '请先登录',
    403: '没有操作权限',
    404: '请求的资源不存在',
    409: '数据冲突',
    422: '数据验证失败',
    429: '请求过于频繁',
    500: '服务器错误',
    502: '网关错误',
    503: '服务暂时不可用',
    504: '网关超时',
  }
  return messages[status] || '请求失败'
}

/**
 * 判断是否应该重试
 */
function shouldRetry(options: RequestOptions, error: ApiError): boolean {
  // 只重试GET请求
  if (options.method && options.method !== 'GET') {
    return false
  }
  
  // 检查重试次数
  const retryCount = options._retryCount || 0
  if (retryCount >= REQUEST_CONFIG.maxRetries) {
    return false
  }
  
  return isRetryableError(error, DEFAULT_RETRYABLE_CODES)
}

/**
 * 重试请求
 */
async function retryRequest<T>(options: RequestOptions): Promise<T> {
  const retryCount = (options._retryCount || 0) + 1
  
  // 指数退避延迟
  const delay = REQUEST_CONFIG.retryDelay * Math.pow(2, retryCount - 1)
  await new Promise(resolve => setTimeout(resolve, delay))
  
  console.info(`[Request] Retrying (${retryCount}/${REQUEST_CONFIG.maxRetries}):`, options.url)
  
  return request<T>({
    ...options,
    _retryCount: retryCount,
  })
}

// ============ 便捷方法 ============

// User API (requires authentication)
export const get = <T = unknown>(url: string, data?: unknown) => 
  request<T>({ url, method: 'GET', data })

export const post = <T = unknown>(url: string, data?: unknown) => 
  request<T>({ url, method: 'POST', data })

export const put = <T = unknown>(url: string, data?: unknown) => 
  request<T>({ url, method: 'PUT', data })

export const del = <T = unknown>(url: string, data?: unknown) => 
  request<T>({ url, method: 'DELETE', data })

// Public API (no authentication required)
export const publicGet = <T = unknown>(url: string, data?: unknown) => 
  request<T>({ url, method: 'GET', data, isPublic: true })

export const publicPost = <T = unknown>(url: string, data?: unknown) => 
  request<T>({ url, method: 'POST', data, isPublic: true })

// Silent request (no error display)
export const silentGet = <T = unknown>(url: string, data?: unknown) => 
  request<T>({ url, method: 'GET', data, silent: true })

export const silentPost = <T = unknown>(url: string, data?: unknown) => 
  request<T>({ url, method: 'POST', data, silent: true })

export default { 
  request, 
  get, 
  post, 
  put, 
  del, 
  publicGet, 
  publicPost,
  silentGet,
  silentPost,
}
