import request from './request'

// Operator Types
export interface Operator {
  id: string
  username: string
  name: string
  phone: string
  email: string
  avatar: string
  role: string // admin, operator
  status: string // active, disabled
  last_login_at?: string
  last_login_ip?: string
  created_at: string
  updated_at: string
}

export interface OperatorListResponse {
  total: number
  page: number
  per_page: number
  data: Operator[]
}

export interface CreateOperatorRequest {
  phone: string // 手机号作为用户名和默认密码
  name: string
  email?: string
  role?: string
}

export interface UpdateOperatorRequest {
  name?: string
  phone?: string
  email?: string
  role?: string
  status?: string
}

// Operator API
export const operatorApi = {
  // List operators for a tenant
  list(tenantId: string, params?: { page?: number; per_page?: number }) {
    return request.get<any, OperatorListResponse>(`/admin/tenants/${tenantId}/operators`, { params })
  },

  // Get operator by ID
  getById(tenantId: string, operatorId: string) {
    return request.get<any, Operator>(`/admin/tenants/${tenantId}/operators/${operatorId}`)
  },

  // Create operator
  create(tenantId: string, data: CreateOperatorRequest) {
    return request.post<any, Operator>(`/admin/tenants/${tenantId}/operators`, data)
  },

  // Update operator
  update(tenantId: string, operatorId: string, data: UpdateOperatorRequest) {
    return request.put<any, Operator>(`/admin/tenants/${tenantId}/operators/${operatorId}`, data)
  },

  // Delete operator
  delete(tenantId: string, operatorId: string) {
    return request.delete(`/admin/tenants/${tenantId}/operators/${operatorId}`)
  },

  // Reset password (to phone number)
  resetPassword(tenantId: string, operatorId: string) {
    return request.post(`/admin/tenants/${tenantId}/operators/${operatorId}/reset-password`)
  }
}
