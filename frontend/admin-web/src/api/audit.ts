import request from './request'

/**
 * 操作日志类型
 */
export interface OperationLog {
  id: string
  user_id: string
  username?: string
  action: string
  resource: string
  resource_id: string
  details: Record<string, any>
  ip_address: string
  created_at: string
}

/**
 * 登录日志类型
 */
export interface LoginLog {
  id: string
  user_id: string
  username: string
  ip_address: string
  user_agent: string
  success: boolean
  message?: string
  created_at: string
}

/**
 * 操作日志列表请求参数
 */
export interface OperationLogListParams {
  page?: number
  per_page?: number
  user_id?: string
  action?: string
  resource?: string
  start_time?: string
  end_time?: string
}

/**
 * 登录日志列表请求参数
 */
export interface LoginLogListParams {
  page?: number
  per_page?: number
  user_id?: string
  username?: string
  success?: boolean
  start_time?: string
  end_time?: string
}

/**
 * 操作日志列表响应
 */
export interface OperationLogListResponse {
  total: number
  page: number
  per_page: number
  data: OperationLog[]
}

/**
 * 登录日志列表响应
 */
export interface LoginLogListResponse {
  total: number
  page: number
  per_page: number
  data: LoginLog[]
}

/**
 * 操作类型映射
 */
export const ActionLabels: Record<string, string> = {
  'create': '创建',
  'update': '更新',
  'delete': '删除',
  'login': '登录',
  'logout': '登出',
  'approve': '审批',
  'disable': '禁用',
  'enable': '启用',
  'allocate': '分配',
  'purchase': '购买',
  'recharge': '充值',
  'rollback': '回滚',
  'import': '导入',
  'export': '导出'
}

/**
 * 资源类型映射
 */
export const ResourceLabels: Record<string, string> = {
  'tenant': '租户',
  'admin_user': '管理员',
  'role': '角色',
  'system_config': '系统配置',
  'key': '密钥',
  'traffic': '流量',
  'prepaid': '预付费',
  'operator': '运营人员'
}

/**
 * 审计日志 API
 */
export const auditApi = {
  /**
   * 获取操作日志列表
   */
  listOperationLogs(params: OperationLogListParams) {
    return request.get<any, OperationLogListResponse>('/admin/logs/operation', { params })
  },

  /**
   * 获取登录日志列表
   */
  listLoginLogs(params: LoginLogListParams) {
    return request.get<any, LoginLogListResponse>('/admin/logs/login', { params })
  }
}
