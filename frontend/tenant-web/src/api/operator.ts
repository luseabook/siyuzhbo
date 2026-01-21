/**
 * 操作员管理 API
 * 
 * 功能：
 * - 操作员 CRUD 操作
 * - 角色管理
 * - 权限分配
 * 
 * Requirements: 3.1, 3.2, 3.6
 */

import request from './request'

// ==================== 类型定义 ====================

// 操作员状态
export type OperatorStatus = 0 | 1 // 0: 禁用, 1: 启用

// 操作员信息
export interface Operator {
  id: string
  tenant_id: string
  username: string
  name: string
  phone: string
  email: string
  role_id: string
  role_name?: string
  status: OperatorStatus
  last_login_at?: string
  created_at: string
  updated_at: string
}

// 操作员列表请求参数
export interface OperatorListRequest {
  page?: number
  page_size?: number
  keyword?: string
  status?: OperatorStatus
}

// 操作员列表响应
export interface OperatorListResponse {
  list: Operator[]
  total: number
}

// 创建操作员请求
export interface CreateOperatorRequest {
  username: string
  password: string
  name: string
  phone?: string
  email?: string
  role_id?: string
}

// 更新操作员请求
export interface UpdateOperatorRequest {
  name?: string
  phone?: string
  email?: string
  role_id?: string
  status?: OperatorStatus
}

// 分配权限请求
export interface AssignPermissionsRequest {
  role_id: string
}

// 重置密码请求
export interface ResetPasswordRequest {
  new_password: string
}

// ==================== 角色类型定义 ====================

// 角色信息
export interface Role {
  id: string
  tenant_id: string
  name: string
  description: string
  permissions: string[]
  is_system: boolean
  operator_count?: number
  created_at: string
  updated_at: string
}

// 创建角色请求
export interface CreateRoleRequest {
  name: string
  description?: string
  permissions: string[]
}

// 更新角色请求
export interface UpdateRoleRequest {
  name?: string
  description?: string
  permissions?: string[]
}

// 权限项
export interface Permission {
  key: string
  name: string
  module: string
  children?: Permission[]
}

// 权限模块
export interface PermissionModule {
  module: string
  module_name: string
  permissions: Permission[]
}

// ==================== 辅助函数 ====================

/**
 * 获取操作员状态标签
 */
export function getOperatorStatusLabel(status: OperatorStatus): string {
  return status === 1 ? '启用' : '禁用'
}

/**
 * 获取操作员状态类型
 */
export function getOperatorStatusType(status: OperatorStatus): 'success' | 'danger' {
  return status === 1 ? 'success' : 'danger'
}

// ==================== 操作员 API ====================

/**
 * 获取操作员列表
 * GET /api/v1/operator/operators
 * Requirements 3.1: 操作员管理
 */
export function getOperators(params?: OperatorListRequest): Promise<OperatorListResponse> {
  return request.get('/operator/operators', { params }).then((res: any) => {
    return {
      list: res.data?.list || [],
      total: res.data?.total || 0
    }
  })
}

/**
 * 获取操作员详情
 * GET /api/v1/operator/operators/:id
 * Requirements 3.1: 操作员管理
 */
export function getOperatorById(id: string): Promise<Operator> {
  return request.get(`/operator/operators/${id}`).then((res: any) => {
    return res.data
  })
}

/**
 * 创建操作员
 * POST /api/v1/operator/operators
 * Requirements 3.1: 创建操作员
 */
export function createOperator(data: CreateOperatorRequest): Promise<{ message: string; data: Operator }> {
  return request.post('/operator/operators', data)
}

/**
 * 更新操作员
 * PUT /api/v1/operator/operators/:id
 * Requirements 3.1: 更新操作员
 */
export function updateOperator(id: string, data: UpdateOperatorRequest): Promise<{ message: string }> {
  return request.put(`/operator/operators/${id}`, data)
}

/**
 * 删除操作员
 * DELETE /api/v1/operator/operators/:id
 * Requirements 3.1: 删除操作员
 */
export function deleteOperator(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/operators/${id}`)
}

/**
 * 禁用操作员
 * POST /api/v1/operator/operators/:id/disable
 * Requirements 3.6: 禁用操作员账号
 */
export function disableOperator(id: string): Promise<{ message: string }> {
  return request.post(`/operator/operators/${id}/disable`)
}

/**
 * 启用操作员
 * POST /api/v1/operator/operators/:id/enable
 * Requirements 3.6: 启用操作员账号
 */
export function enableOperator(id: string): Promise<{ message: string }> {
  return request.post(`/operator/operators/${id}/enable`)
}

/**
 * 重置操作员密码
 * POST /api/v1/operator/operators/:id/reset-password
 * Requirements 3.1: 重置密码
 */
export function resetOperatorPassword(id: string, data: ResetPasswordRequest): Promise<{ message: string }> {
  return request.post(`/operator/operators/${id}/reset-password`, data)
}

/**
 * 分配权限给操作员
 * POST /api/v1/operator/operators/:id/permissions
 * Requirements 3.2: 分配权限
 */
export function assignOperatorPermissions(id: string, data: AssignPermissionsRequest): Promise<{ message: string }> {
  return request.post(`/operator/operators/${id}/permissions`, data)
}

/**
 * 获取操作员权限列表
 * GET /api/v1/operator/operators/:id/permissions
 * Requirements 3.3: 获取操作员权限
 */
export function getOperatorPermissions(id: string): Promise<string[]> {
  return request.get(`/operator/operators/${id}/permissions`).then((res: any) => {
    return res.data || []
  })
}

// ==================== 角色 API ====================

/**
 * 获取角色列表
 * GET /api/v1/operator/roles
 * Requirements 3.2: 角色管理
 */
export function getRoles(): Promise<Role[]> {
  return request.get('/operator/roles').then((res: any) => {
    return res.data || []
  })
}

/**
 * 获取角色详情
 * GET /api/v1/operator/roles/:id
 * Requirements 3.2: 角色管理
 */
export function getRoleById(id: string): Promise<Role> {
  return request.get(`/operator/roles/${id}`).then((res: any) => {
    return res.data
  })
}

/**
 * 创建角色
 * POST /api/v1/operator/roles
 * Requirements 3.2: 创建角色
 */
export function createRole(data: CreateRoleRequest): Promise<{ message: string; data: Role }> {
  return request.post('/operator/roles', data)
}

/**
 * 更新角色
 * PUT /api/v1/operator/roles/:id
 * Requirements 3.2: 更新角色
 */
export function updateRole(id: string, data: UpdateRoleRequest): Promise<{ message: string }> {
  return request.put(`/operator/roles/${id}`, data)
}

/**
 * 删除角色
 * DELETE /api/v1/operator/roles/:id
 * Requirements 3.2: 删除角色
 */
export function deleteRole(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/roles/${id}`)
}

/**
 * 获取所有权限列表
 * GET /api/v1/operator/permissions
 * Requirements 3.2: 获取系统所有权限
 */
export function getAllPermissions(): Promise<PermissionModule[]> {
  return request.get('/operator/permissions').then((res: any) => {
    return res.data || []
  })
}
