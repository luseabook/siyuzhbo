/**
 * 统一错误处理工具 - Tenant Web
 * 
 * 功能：
 * - API错误拦截和处理
 * - 表单验证错误展示
 * - WebSocket错误处理
 * - 错误类型定义
 * - 错误消息国际化
 */

import { ElMessage, ElNotification, ElMessageBox } from 'element-plus'

// ============ 错误码定义 ============

/**
 * 业务错误码
 */
export enum ErrorCode {
  // 通用错误 (1xxx)
  UNKNOWN = 1000,
  NETWORK_ERROR = 1001,
  TIMEOUT = 1002,
  CANCELED = 1003,
  
  // 认证错误 (2xxx)
  UNAUTHORIZED = 2001,
  TOKEN_EXPIRED = 2002,
  TOKEN_INVALID = 2003,
  PERMISSION_DENIED = 2004,
  
  // 请求错误 (3xxx)
  BAD_REQUEST = 3001,
  VALIDATION_ERROR = 3002,
  NOT_FOUND = 3003,
  CONFLICT = 3004,
  RATE_LIMITED = 3005,
  
  // 服务器错误 (5xxx)
  SERVER_ERROR = 5001,
  SERVICE_UNAVAILABLE = 5002,
  
  // WebSocket错误 (6xxx)
  WS_CONNECTION_FAILED = 6001,
  WS_MESSAGE_ERROR = 6002,
  WS_RECONNECT_FAILED = 6003,
  WS_AUTH_FAILED = 6004,
  WS_ROOM_NOT_FOUND = 6005,
}

/**
 * 错误码对应的默认消息
 */
export const ErrorMessages: Record<ErrorCode, string> = {
  [ErrorCode.UNKNOWN]: '未知错误',
  [ErrorCode.NETWORK_ERROR]: '网络连接失败，请检查网络设置',
  [ErrorCode.TIMEOUT]: '请求超时，请稍后重试',
  [ErrorCode.CANCELED]: '请求已取消',
  
  [ErrorCode.UNAUTHORIZED]: '请先登录',
  [ErrorCode.TOKEN_EXPIRED]: '登录已过期，请重新登录',
  [ErrorCode.TOKEN_INVALID]: '登录凭证无效，请重新登录',
  [ErrorCode.PERMISSION_DENIED]: '没有操作权限',
  
  [ErrorCode.BAD_REQUEST]: '请求参数错误',
  [ErrorCode.VALIDATION_ERROR]: '数据验证失败',
  [ErrorCode.NOT_FOUND]: '请求的资源不存在',
  [ErrorCode.CONFLICT]: '数据冲突，请刷新后重试',
  [ErrorCode.RATE_LIMITED]: '请求过于频繁，请稍后重试',
  
  [ErrorCode.SERVER_ERROR]: '服务器错误，请稍后重试',
  [ErrorCode.SERVICE_UNAVAILABLE]: '服务暂时不可用，请稍后重试',
  
  [ErrorCode.WS_CONNECTION_FAILED]: 'WebSocket连接失败',
  [ErrorCode.WS_MESSAGE_ERROR]: '消息处理错误',
  [ErrorCode.WS_RECONNECT_FAILED]: '重连失败，请刷新页面',
  [ErrorCode.WS_AUTH_FAILED]: 'WebSocket认证失败',
  [ErrorCode.WS_ROOM_NOT_FOUND]: '直播间不存在',
}

// ============ 错误类型定义 ============

/**
 * 应用错误基类
 */
export class AppError extends Error {
  code: ErrorCode
  details?: Record<string, string[]>
  originalError?: unknown
  
  constructor(
    code: ErrorCode,
    message?: string,
    details?: Record<string, string[]>,
    originalError?: unknown
  ) {
    super(message || ErrorMessages[code])
    this.name = 'AppError'
    this.code = code
    this.details = details
    this.originalError = originalError
  }
}

/**
 * API错误
 */
export class ApiError extends AppError {
  status?: number
  
  constructor(
    code: ErrorCode,
    message?: string,
    status?: number,
    details?: Record<string, string[]>,
    originalError?: unknown
  ) {
    super(code, message, details, originalError)
    this.name = 'ApiError'
    this.status = status
  }
}

/**
 * 验证错误
 */
export class ValidationError extends AppError {
  fields: Record<string, string[]>
  
  constructor(fields: Record<string, string[]>, message?: string) {
    super(ErrorCode.VALIDATION_ERROR, message || '表单验证失败')
    this.name = 'ValidationError'
    this.fields = fields
    this.details = fields
  }
}

/**
 * WebSocket错误
 */
export class WebSocketError extends AppError {
  roomId?: string
  
  constructor(
    code: ErrorCode,
    message?: string,
    roomId?: string,
    originalError?: unknown
  ) {
    super(code, message, undefined, originalError)
    this.name = 'WebSocketError'
    this.roomId = roomId
  }
}

// ============ 错误处理函数 ============

/**
 * 错误显示配置
 */
export interface ErrorDisplayOptions {
  /** 显示方式: message=消息提示, notification=通知, dialog=对话框 */
  type?: 'message' | 'notification' | 'dialog'
  /** 持续时间(ms) */
  duration?: number
  /** 是否显示详情 */
  showDetails?: boolean
  /** 自定义标题 */
  title?: string
  /** 是否可关闭 */
  closable?: boolean
}

/**
 * 显示错误消息
 */
export function showError(
  error: AppError | Error | string,
  options: ErrorDisplayOptions = {}
): void {
  const {
    type = 'message',
    duration = 3000,
    showDetails = false,
    title = '错误',
    closable = true,
  } = options
  
  let message: string
  let details: string | undefined
  
  if (typeof error === 'string') {
    message = error
  } else if (error instanceof AppError) {
    message = error.message
    if (showDetails && error.details) {
      details = Object.entries(error.details)
        .map(([field, msgs]) => `${field}: ${msgs.join(', ')}`)
        .join('\n')
    }
  } else {
    message = error.message || '未知错误'
  }
  
  switch (type) {
    case 'message':
      ElMessage.error({
        message,
        duration,
        showClose: closable,
      })
      break
      
    case 'notification':
      ElNotification.error({
        title,
        message: details ? `${message}\n${details}` : message,
        duration,
      })
      break
      
    case 'dialog':
      ElMessageBox.alert(
        details ? `${message}\n\n详情:\n${details}` : message,
        title,
        { type: 'error' }
      )
      break
  }
}

/**
 * 显示验证错误
 */
export function showValidationErrors(
  errors: Record<string, string[]>,
  options: ErrorDisplayOptions = {}
): void {
  const messages = Object.entries(errors)
    .flatMap(([, msgs]) => msgs)
    .slice(0, 3) // 最多显示3条
  
  if (messages.length === 1) {
    showError(messages[0], options)
  } else {
    showError(new ValidationError(errors, messages.join('；')), {
      ...options,
      type: 'notification',
      showDetails: true,
    })
  }
}

/**
 * 显示WebSocket错误
 */
export function showWebSocketError(
  error: WebSocketError,
  options: ErrorDisplayOptions = {}
): void {
  const defaultOptions: ErrorDisplayOptions = {
    type: 'notification',
    duration: 5000,
    title: '连接错误',
  }
  
  showError(error, { ...defaultOptions, ...options })
}

// ============ HTTP状态码映射 ============

/**
 * HTTP状态码转错误码
 */
export function httpStatusToErrorCode(status: number): ErrorCode {
  switch (status) {
    case 400:
      return ErrorCode.BAD_REQUEST
    case 401:
      return ErrorCode.UNAUTHORIZED
    case 403:
      return ErrorCode.PERMISSION_DENIED
    case 404:
      return ErrorCode.NOT_FOUND
    case 409:
      return ErrorCode.CONFLICT
    case 422:
      return ErrorCode.VALIDATION_ERROR
    case 429:
      return ErrorCode.RATE_LIMITED
    case 500:
      return ErrorCode.SERVER_ERROR
    case 502:
    case 503:
    case 504:
      return ErrorCode.SERVICE_UNAVAILABLE
    default:
      return status >= 500 ? ErrorCode.SERVER_ERROR : ErrorCode.UNKNOWN
  }
}

// ============ 错误日志 ============

/**
 * 错误日志级别
 */
export type LogLevel = 'debug' | 'info' | 'warn' | 'error'

/**
 * 记录错误日志
 */
export function logError(
  error: AppError | Error,
  level: LogLevel = 'error',
  context?: Record<string, unknown>
): void {
  const logData = {
    timestamp: new Date().toISOString(),
    name: error.name,
    message: error.message,
    ...(error instanceof AppError && {
      code: error.code,
      details: error.details,
    }),
    ...(error instanceof WebSocketError && {
      roomId: error.roomId,
    }),
    context,
    stack: error.stack,
  }
  
  switch (level) {
    case 'debug':
      console.debug('[Error]', logData)
      break
    case 'info':
      console.info('[Error]', logData)
      break
    case 'warn':
      console.warn('[Error]', logData)
      break
    case 'error':
    default:
      console.error('[Error]', logData)
  }
}

// ============ 错误恢复 ============

/**
 * 重试配置
 */
export interface RetryOptions {
  /** 最大重试次数 */
  maxRetries?: number
  /** 重试间隔(ms) */
  retryDelay?: number
  /** 是否使用指数退避 */
  exponentialBackoff?: boolean
  /** 最大延迟(ms) */
  maxDelay?: number
  /** 可重试的错误码 */
  retryableCodes?: ErrorCode[]
  /** 重试回调 */
  onRetry?: (attempt: number, error: Error) => void
}

/**
 * 默认可重试的错误码
 */
export const DEFAULT_RETRYABLE_CODES: ErrorCode[] = [
  ErrorCode.NETWORK_ERROR,
  ErrorCode.TIMEOUT,
  ErrorCode.SERVICE_UNAVAILABLE,
]

/**
 * WebSocket可重试的错误码
 */
export const WS_RETRYABLE_CODES: ErrorCode[] = [
  ErrorCode.WS_CONNECTION_FAILED,
  ErrorCode.NETWORK_ERROR,
  ErrorCode.SERVICE_UNAVAILABLE,
]

/**
 * 判断错误是否可重试
 */
export function isRetryableError(
  error: AppError | Error,
  retryableCodes: ErrorCode[] = DEFAULT_RETRYABLE_CODES
): boolean {
  if (error instanceof AppError) {
    return retryableCodes.includes(error.code)
  }
  // 网络错误通常可重试
  return error.message.includes('Network') || error.message.includes('timeout')
}

/**
 * 带重试的异步操作
 */
export async function withRetry<T>(
  operation: () => Promise<T>,
  options: RetryOptions = {}
): Promise<T> {
  const {
    maxRetries = 3,
    retryDelay = 1000,
    exponentialBackoff = true,
    maxDelay = 30000,
    retryableCodes = DEFAULT_RETRYABLE_CODES,
    onRetry,
  } = options
  
  let lastError: Error | undefined
  
  for (let attempt = 0; attempt <= maxRetries; attempt++) {
    try {
      return await operation()
    } catch (error) {
      lastError = error as Error
      
      if (attempt === maxRetries || !isRetryableError(lastError, retryableCodes)) {
        throw lastError
      }
      
      const delay = exponentialBackoff
        ? Math.min(retryDelay * Math.pow(2, attempt), maxDelay)
        : retryDelay
      
      onRetry?.(attempt + 1, lastError)
      
      await new Promise(resolve => setTimeout(resolve, delay))
    }
  }
  
  throw lastError
}

// ============ 表单错误处理 ============

/**
 * 表单字段错误
 */
export interface FormFieldError {
  field: string
  message: string
}

/**
 * 将API验证错误转换为表单字段错误
 */
export function toFormFieldErrors(
  apiErrors: Record<string, string[]>
): FormFieldError[] {
  return Object.entries(apiErrors).flatMap(([field, messages]) =>
    messages.map(message => ({ field, message }))
  )
}

/**
 * 设置表单错误（Element Plus表单）
 */
export function setFormErrors(
  formRef: { setFields?: (fields: Array<{ name: string; errors: string[] }>) => void },
  errors: Record<string, string[]>
): void {
  if (formRef.setFields) {
    const fields = Object.entries(errors).map(([name, messages]) => ({
      name,
      errors: messages,
    }))
    formRef.setFields(fields)
  }
}

export default {
  ErrorCode,
  ErrorMessages,
  AppError,
  ApiError,
  ValidationError,
  WebSocketError,
  showError,
  showValidationErrors,
  showWebSocketError,
  httpStatusToErrorCode,
  logError,
  isRetryableError,
  withRetry,
  toFormFieldErrors,
  setFormErrors,
  DEFAULT_RETRYABLE_CODES,
  WS_RETRYABLE_CODES,
}
