/**
 * H5/小程序端 - API请求/响应通用类型定义
 */

// ============ 通用分页类型 ============

/**
 * 分页请求参数
 */
export interface PaginationParams {
  page?: number
  page_size?: number
}

/**
 * 分页响应基础结构
 */
export interface PaginatedResponse<T> {
  list: T[]
  total: number
  page: number
  page_size: number
  has_more: boolean
}

// ============ 通用API响应类型 ============

/**
 * 基础API响应
 */
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

/**
 * 成功消息响应
 */
export interface MessageResponse {
  message: string
}

// ============ 登录相关类型 ============

/**
 * 手机号登录请求
 */
export interface PhoneLoginRequest {
  phone: string
  code: string
  promoter_id?: string
}

/**
 * 微信登录请求
 */
export interface WechatLoginRequest {
  code: string
  encrypted_data?: string
  iv?: string
  promoter_id?: string
}

/**
 * 登录响应
 */
export interface LoginResponse {
  token: string
  user: UserInfo
  is_new_user: boolean
}

/**
 * 用户信息
 */
export interface UserInfo {
  id: string
  nickname: string
  avatar: string
  phone?: string
  level: string
  level_name: string
  points_balance: number
  is_promoter: boolean
  promoter_status?: string
}

// ============ 验证码相关类型 ============

/**
 * 发送验证码请求
 */
export interface SendCodeRequest {
  phone: string
  type: 'login' | 'bind' | 'reset'
}

/**
 * 发送验证码响应
 */
export interface SendCodeResponse {
  message: string
  expire_in: number
}

// ============ 上传相关类型 ============

/**
 * 上传响应
 */
export interface UploadResponse {
  url: string
  file_name?: string
}

// ============ 错误类型 ============

/**
 * API错误响应
 */
export interface ApiError {
  code: number
  message: string
}
