import request from './request'

// 操作日志
export interface OperationLog {
  id: number
  operator_id: string
  operator_name: string
  action: string
  module: string
  target_id: string
  target_type: string
  summary: string
  detail: Record<string, any>
  ip: string
  user_agent: string
  created_at: string
}

export interface OperationLogFilter {
  module?: string
  action?: string
  operator_name?: string
  keyword?: string
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface OperationLogListResult {
  data: OperationLog[]
  total: number
  page: number
  per_page: number
}

export interface ModuleOption {
  value: string
  label: string
}

// 获取操作日志列表
export function getOperationLogs(params: OperationLogFilter) {
  return request.get<any, OperationLogListResult>('/operator/operation-logs', { params })
}

// 获取模块列表
export function getOperationLogModules() {
  return request.get<any, ModuleOption[]>('/operator/operation-logs/modules')
}
