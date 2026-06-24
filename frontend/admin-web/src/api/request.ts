/**
 * HTTP请求封装 - Admin Web
 * 
 * 功能：
 * - Axios实例配置
 * - 请求/响应拦截器
 * - 统一错误处理
 * - Token自动刷新
 * - 请求重试
 */

import axios, { AxiosError, AxiosRequestConfig, AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/store/user'
import {
  ApiError,
  ErrorCode,
  httpStatusToErrorCode,
  showError,
  showValidationErrors,
  logError,
  isRetryableError,
  DEFAULT_RETRYABLE_CODES,
} from '@/utils/error'
import { buildLoginRedirectUrl } from '@/utils/authRedirect'
import { getAdminRouterBase } from '@/utils/runtimeBase'

// ============ 配置 ============

/**
 * 请求配置
 */
const REQUEST_CONFIG = {
  baseURL: '/api/v1',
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
  /^\/public\/login$/,
  /^\/public\/register$/,
  /^\/public\/captcha$/,
]

// ============ Axios实例 ============

const http = axios.create({
  baseURL: REQUEST_CONFIG.baseURL,
  timeout: REQUEST_CONFIG.timeout,
  headers: {
    'Content-Type': 'application/json',
  },
})

// ============ 请求拦截器 ============

http.interceptors.request.use(
  (config) => {
    // 检查是否需要Token
    const needsAuth = !NO_AUTH_PATTERNS.some(pattern => 
      pattern.test(config.url || '')
    )
    
    if (needsAuth) {
      // 直接从 localStorage 读取 token，避免 Pinia store 初始化时序问题
      const token = localStorage.getItem('admin_token')
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
    }
    
    // 添加请求ID用于追踪
    config.headers['X-Request-ID'] = generateRequestId()
    
    return config
  },
  (error) => {
    logError(error, 'error', { phase: 'request' })
    return Promise.reject(error)
  }
)

// ============ 响应拦截器 ============

http.interceptors.response.use(
  (response: AxiosResponse) => {
    // 直接返回数据部分
    return response.data
  },
  async (error: AxiosError) => {
    const config = error.config as AxiosRequestConfig & { _retryCount?: number }
    const response = error.response
    
    // 判断是否需要静默处理
    const isSilent = SILENT_ERROR_PATTERNS.some(pattern =>
      pattern.test(config?.url || '')
    )
    
    // 创建API错误对象
    const apiError = createApiError(error)
    
    // 记录错误日志
    logError(apiError, 'error', {
      url: config?.url,
      method: config?.method,
      status: response?.status,
    })
    
    // 处理特定错误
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
        if (shouldRetry(config, apiError)) {
          return retryRequest(config)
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
    
    return Promise.reject(apiError)
  }
)

// ============ 辅助函数 ============

/**
 * 生成请求ID
 */
function generateRequestId(): string {
  return `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
}

/**
 * 创建API错误对象
 */
function createApiError(error: AxiosError): ApiError {
  const response = error.response
  const data = response?.data as {
    code?: number
    message?: string
    details?: Record<string, string[]>
  } | undefined
  
  // 网络错误
  if (!response) {
    if (error.code === 'ECONNABORTED' || error.message.includes('timeout')) {
      return new ApiError(ErrorCode.TIMEOUT, '请求超时', undefined, undefined, error)
    }
    if (error.message === 'Network Error') {
      return new ApiError(ErrorCode.NETWORK_ERROR, '网络连接失败', undefined, undefined, error)
    }
    if (axios.isCancel(error)) {
      return new ApiError(ErrorCode.CANCELED, '请求已取消', undefined, undefined, error)
    }
    return new ApiError(ErrorCode.UNKNOWN, error.message, undefined, undefined, error)
  }
  
  // HTTP错误
  const status = response.status
  const code = data?.code ? mapBackendCode(data.code) : httpStatusToErrorCode(status)
  const message = data?.message || getDefaultMessage(status)
  const details = data?.details
  
  return new ApiError(code, message, status, details, error)
}

/**
 * 映射后端错误码到前端错误码
 */
function mapBackendCode(backendCode: number): ErrorCode {
  // 根据后端错误码映射，这里假设后端使用HTTP状态码风格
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
    500: '服务器错误',
    502: '网关错误',
    503: '服务暂时不可用',
    504: '网关超时',
  }
  return messages[status] || '请求失败'
}

/**
 * 处理认证错误
 */
function handleAuthError(error: ApiError): void {
  const userStore = useUserStore()
  
  // 清除用户状态
  userStore.logout()
  
  // 显示错误消息
  ElMessage.error(error.message)
  
  // 跳转到登录页
  const currentPath = window.location.pathname
  const basePath = getAdminRouterBase(window.location.hostname)
  const loginPath = basePath === '/' ? '/login' : '/admin/login'
  if (currentPath !== loginPath) {
    window.location.href = buildLoginRedirectUrl(basePath, currentPath)
  }
}

/**
 * 判断是否应该重试
 */
function shouldRetry(
  config: AxiosRequestConfig & { _retryCount?: number },
  error: ApiError
): boolean {
  // 只重试GET请求
  if (config.method?.toUpperCase() !== 'GET') {
    return false
  }
  
  // 检查重试次数
  const retryCount = config._retryCount || 0
  if (retryCount >= REQUEST_CONFIG.maxRetries) {
    return false
  }
  
  // 检查是否可重试的错误
  return isRetryableError(error, DEFAULT_RETRYABLE_CODES)
}

/**
 * 重试请求
 */
async function retryRequest(
  config: AxiosRequestConfig & { _retryCount?: number }
): Promise<unknown> {
  config._retryCount = (config._retryCount || 0) + 1
  
  // 指数退避延迟
  const delay = REQUEST_CONFIG.retryDelay * Math.pow(2, config._retryCount - 1)
  await new Promise(resolve => setTimeout(resolve, delay))
  
  console.info(`[Request] Retrying request (${config._retryCount}/${REQUEST_CONFIG.maxRetries}):`, config.url)
  
  return http(config)
}

// ============ 导出 ============

const request = {
  defaults: http.defaults,
  interceptors: http.interceptors,
  request<T = any, R = T>(
    config: AxiosRequestConfig & { _silent?: boolean }
  ): Promise<R> {
    return requestWithConfig<T, R>(config)
  },
  get<T = any, R = T>(
    url: string,
    config?: AxiosRequestConfig & { _silent?: boolean }
  ): Promise<R> {
    return requestWithConfig<T, R>({ ...config, method: 'get', url })
  },
  post<T = any, R = T>(
    url: string,
    data?: unknown,
    config?: AxiosRequestConfig & { _silent?: boolean }
  ): Promise<R> {
    return requestWithConfig<T, R>({ ...config, method: 'post', url, data })
  },
  put<T = any, R = T>(
    url: string,
    data?: unknown,
    config?: AxiosRequestConfig & { _silent?: boolean }
  ): Promise<R> {
    return requestWithConfig<T, R>({ ...config, method: 'put', url, data })
  },
  delete<T = any, R = T>(
    url: string,
    config?: AxiosRequestConfig & { _silent?: boolean }
  ): Promise<R> {
    return requestWithConfig<T, R>({ ...config, method: 'delete', url })
  },
}

export default request

/**
 * 带自定义配置的请求
 */
export function requestWithConfig<T = any, R = T>(
  config: AxiosRequestConfig
): Promise<R> {
  return http(config) as unknown as Promise<R>
}

/**
 * GET请求
 */
export function get<T = any>(
  url: string,
  params?: Record<string, unknown>,
  config?: AxiosRequestConfig
): Promise<T> {
  return requestWithConfig<T>({ ...config, method: 'get', url, params })
}

/**
 * POST请求
 */
export function post<T = any>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig
): Promise<T> {
  return requestWithConfig<T>({ ...config, method: 'post', url, data })
}

/**
 * PUT请求
 */
export function put<T = any>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig
): Promise<T> {
  return requestWithConfig<T>({ ...config, method: 'put', url, data })
}

/**
 * DELETE请求
 */
export function del<T = any>(
  url: string,
  config?: AxiosRequestConfig
): Promise<T> {
  return requestWithConfig<T>({ ...config, method: 'delete', url })
}
