/**
 * HTTP请求封装 - Tenant Web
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
import { getTenantHeaderValue } from './tenantHeader'

// ============ 配置 ============

const REQUEST_CONFIG = {
  baseURL: '/api/v1',
  timeout: 30000,
  maxRetries: 2,
  retryDelay: 1000,
}

const SILENT_ERROR_PATTERNS: RegExp[] = [
  /\/health$/,
  /\/ping$/,
  /\/check$/,
]

const NO_AUTH_PATTERNS: RegExp[] = [
  /\/login$/,
  /\/register$/,
  /\/captcha$/,
  /\/public\//,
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
    const tenantId = getTenantHeaderValue(window.location.search, {
      get(key: string) {
        return localStorage.getItem(key) || ''
      }
    })
    if (tenantId) {
      config.headers['X-Tenant-ID'] = tenantId
    }

    const needsAuth = !NO_AUTH_PATTERNS.some(pattern => 
      pattern.test(config.url || '')
    )
    
    if (needsAuth) {
      // 直接从localStorage读取token，确保获取最新值
      const token = localStorage.getItem('tenant_token')
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
    }
    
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
    return response.data
  },
  async (error: AxiosError) => {
    const config = error.config as AxiosRequestConfig & { 
      _retryCount?: number
      _silent?: boolean 
    }
    const response = error.response
    
    const isSilent = config?._silent || SILENT_ERROR_PATTERNS.some(pattern =>
      pattern.test(config?.url || '')
    )
    
    const apiError = createApiError(error)
    
    logError(apiError, 'error', {
      url: config?.url,
      method: config?.method,
      status: response?.status,
    })
    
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
        
      case ErrorCode.RATE_LIMITED:
        if (!isSilent) {
          showError(apiError, { duration: 5000 })
        }
        break
        
      case ErrorCode.NETWORK_ERROR:
      case ErrorCode.TIMEOUT:
      case ErrorCode.SERVICE_UNAVAILABLE:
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

function generateRequestId(): string {
  return `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
}

function createApiError(error: AxiosError): ApiError {
  const response = error.response
  const data = response?.data as {
    code?: number
    message?: string
    details?: Record<string, string[]>
  } | undefined
  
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
  
  const status = response.status
  const code = data?.code ? mapBackendCode(data.code) : httpStatusToErrorCode(status)
  const message = data?.message || getDefaultMessage(status)
  const details = data?.details
  
  return new ApiError(code, message, status, details, error)
}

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

function getDefaultMessage(status: number): string {
  const messages: Record<number, string> = {
    400: '请求参数错误',
    401: '请先登录',
    403: '没有操作权限',
    404: '请求的资源不存在',
    409: '数据冲突',
    422: '数据验证失败',
    429: '请求过于频繁，请稍后重试',
    500: '服务器错误',
    502: '网关错误',
    503: '服务暂时不可用',
    504: '网关超时',
  }
  return messages[status] || '请求失败'
}

function handleAuthError(error: ApiError): void {
  const userStore = useUserStore()
  userStore.logout()
  ElMessage.error(error.message)

  // 跳转到登录页
  const currentPath = window.location.pathname
  if (currentPath !== '/tenant/login') {
    window.location.href = buildLoginRedirectUrl('/tenant/', currentPath)
  }
}

function shouldRetry(
  config: AxiosRequestConfig & { _retryCount?: number },
  error: ApiError
): boolean {
  if (config.method?.toUpperCase() !== 'GET') {
    return false
  }
  
  const retryCount = config._retryCount || 0
  if (retryCount >= REQUEST_CONFIG.maxRetries) {
    return false
  }
  
  return isRetryableError(error, DEFAULT_RETRYABLE_CODES)
}

async function retryRequest(
  config: AxiosRequestConfig & { _retryCount?: number }
): Promise<unknown> {
  config._retryCount = (config._retryCount || 0) + 1
  
  const delay = REQUEST_CONFIG.retryDelay * Math.pow(2, config._retryCount - 1)
  await new Promise(resolve => setTimeout(resolve, delay))
  
  console.info(`[Request] Retrying (${config._retryCount}/${REQUEST_CONFIG.maxRetries}):`, config.url)
  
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

export function requestWithConfig<T = any, R = T>(
  config: AxiosRequestConfig & { _silent?: boolean }
): Promise<R> {
  return http(config) as unknown as Promise<R>
}

export function silentRequest<T = any, R = T>(
  config: AxiosRequestConfig
): Promise<R> {
  return requestWithConfig<T, R>({ ...config, _silent: true } as AxiosRequestConfig & { _silent?: boolean })
}

export function get<T = any>(
  url: string,
  params?: Record<string, unknown>,
  config?: AxiosRequestConfig
): Promise<T> {
  return requestWithConfig<T>({ ...config, method: 'get', url, params })
}

export function post<T = any>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig
): Promise<T> {
  return requestWithConfig<T>({ ...config, method: 'post', url, data })
}

export function put<T = any>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig
): Promise<T> {
  return requestWithConfig<T>({ ...config, method: 'put', url, data })
}

export function del<T = any>(
  url: string,
  config?: AxiosRequestConfig
): Promise<T> {
  return requestWithConfig<T>({ ...config, method: 'delete', url })
}
