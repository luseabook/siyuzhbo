import request from './request'

export interface LoginRequest {
  username: string // phone number
  password: string
}

export interface OperatorInfo {
  id: string
  name: string
  phone: string
  email: string
  avatar: string
  role: string
}

export interface LoginResponse {
  token: string
  operator: OperatorInfo
  tenant_id?: string
}

export interface ChangePasswordRequest {
  old_password: string
  new_password: string
}

export const authApi = {
  // Operator login
  login(data: LoginRequest) {
    return request.post<any, LoginResponse>('/public/operator/login', data)
  },

  // Get current operator info
  getCurrentOperator() {
    return request.get<any, OperatorInfo>('/operator/me')
  },

  // Change password
  changePassword(data: ChangePasswordRequest) {
    return request.post('/operator/change-password', data)
  }
}
