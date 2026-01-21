import request from './request'

// Admin User Types
export interface AdminUser {
  id: string
  username: string
  email: string
  phone: string
  real_name: string
  avatar: string
  status: string
  last_login_at: string | null
  last_login_ip: string
  created_at: string
  updated_at: string
}

export interface AdminUserWithRoles extends AdminUser {
  roles: Role[]
}

export interface Role {
  id: string
  name: string
  description: string
  permissions: string[]
  created_at: string
  updated_at: string
}

export interface CreateAdminUserRequest {
  username: string
  password: string
  email?: string
  phone?: string
  real_name?: string
  role_ids?: string[]
}

export interface UpdateAdminUserRequest {
  email?: string
  phone?: string
  real_name?: string
  avatar?: string
  status?: string
  role_ids?: string[]
}

export interface AdminUserListResponse {
  total: number
  page: number
  per_page: number
  data: AdminUser[]
}

export interface RoleListResponse {
  total: number
  page: number
  per_page: number
  data: Role[]
}

// Admin User API
export const adminUserApi = {
  // List admin users
  list(params: { page?: number; per_page?: number; status?: string }) {
    return request.get<any, AdminUserListResponse>('/admin/users', { params })
  },

  // Get admin user by ID
  getById(id: string) {
    return request.get<any, AdminUserWithRoles>(`/admin/users/${id}`)
  },

  // Create admin user
  create(data: CreateAdminUserRequest) {
    return request.post<any, AdminUser>('/admin/users', data)
  },

  // Update admin user
  update(id: string, data: UpdateAdminUserRequest) {
    return request.put<any, AdminUser>(`/admin/users/${id}`, data)
  },

  // Delete admin user
  delete(id: string) {
    return request.delete(`/admin/users/${id}`)
  },

  // Assign roles to user
  assignRoles(id: string, roleIds: string[]) {
    return request.post(`/admin/users/${id}/roles`, { role_ids: roleIds })
  }
}

// Permission Types
export interface Permission {
  id: string
  name: string
  code: string
  description: string
  module: string
}

export interface PermissionGroup {
  module: string
  moduleName: string
  permissions: Permission[]
}

export interface CreateRoleRequest {
  name: string
  description?: string
  permissions?: string[]
}

export interface UpdateRoleRequest {
  name?: string
  description?: string
  permissions?: string[]
}

// Role API
export const roleApi = {
  // List roles
  list(params?: { page?: number; per_page?: number }) {
    return request.get<any, RoleListResponse>('/admin/roles', { params })
  },

  // Get all roles (for select options)
  getAll() {
    return request.get<any, RoleListResponse>('/admin/roles', { params: { per_page: 100 } })
  },

  // Get role by ID
  getById(id: string) {
    return request.get<any, Role>(`/admin/roles/${id}`)
  },

  // Create role
  create(data: CreateRoleRequest) {
    return request.post<any, Role>('/admin/roles', data)
  },

  // Update role
  update(id: string, data: UpdateRoleRequest) {
    return request.put<any, Role>(`/admin/roles/${id}`, data)
  },

  // Delete role
  delete(id: string) {
    return request.delete(`/admin/roles/${id}`)
  },

  // Get all permissions
  getPermissions() {
    return request.get<any, Permission[]>('/admin/permissions')
  }
}
