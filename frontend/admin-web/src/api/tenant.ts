import request from './request'

// Tenant Types
export interface Tenant {
  id: string
  name: string
  contact_name: string
  contact_phone: string
  email: string
  logo: string
  status: string // pending, active, disabled
  created_at: string
  updated_at: string
}

export interface TenantConfig {
  tenant_id: string
  traffic_quota: number // GB
  used_traffic: number // GB
  prepaid_balance: number // CNY
  max_rooms: number
  max_products: number
  max_members: number
  updated_at: string
}

export interface TenantWithConfig extends Tenant {
  config?: TenantConfig
}

export interface TenantQuota {
  tenant_id: string
  traffic_quota: number // GB
  max_rooms: number
  max_products: number
  max_members: number
  max_concurrent_live: number
  max_storage: number // GB
  max_bandwidth: number // Mbps
}

export interface QuotaUsage {
  tenant_id: string
  traffic_used: number
  traffic_quota: number
  traffic_percent: number
  rooms_used: number
  rooms_quota: number
  rooms_percent: number
  products_used: number
  products_quota: number
  products_percent: number
  members_used: number
  members_quota: number
  members_percent: number
  concurrent_live: number
  concurrent_quota: number
  concurrent_percent: number
  storage_used: number
  storage_quota: number
  storage_percent: number
}

export interface TenantStatistics {
  total_orders: number
  total_sales: number
  today_orders: number
  today_sales: number
  total_live_rooms: number
  active_live_rooms: number
  total_products: number
  online_products: number
  total_members: number
  active_members: number
  total_playbacks: number
}

export interface TenantActivity {
  last_login_at?: string
  last_order_at?: string
  last_live_at?: string
  heartbeat_status: string // online, offline, degraded
  last_heartbeat_at?: string
}

export interface TenantMonitorData {
  tenant_id: string
  tenant_name: string
  status: string
  quota_usage?: QuotaUsage
  statistics?: TenantStatistics
  recent_activity?: TenantActivity
}

export interface TenantListResponse {
  total: number
  page: number
  per_page: number
  data: Tenant[]
}

export interface CreateTenantRequest {
  name: string
  contact_name: string
  contact_phone: string
  email: string
}

export interface UpdateTenantRequest {
  name?: string
  contact_name?: string
  contact_phone?: string
  email?: string
  logo?: string
}

export interface UpdateQuotaRequest {
  traffic_quota?: number
  max_rooms?: number
  max_products?: number
  max_members?: number
  max_concurrent_live?: number
  max_storage?: number
  max_bandwidth?: number
}

export interface AuditTenantRequest {
  approved: boolean
  remark?: string
}

// Tenant API
export const tenantApi = {
  // List tenants
  list(params: { page?: number; per_page?: number; status?: string; name?: string }) {
    return request.get<any, TenantListResponse>('/admin/tenants', { params })
  },

  // Get tenant by ID
  getById(id: string) {
    return request.get<any, TenantWithConfig>(`/admin/tenants/${id}`)
  },

  // Create tenant
  create(data: CreateTenantRequest) {
    return request.post<any, Tenant>('/admin/tenants', data)
  },

  // Update tenant
  update(id: string, data: UpdateTenantRequest) {
    return request.put<any, Tenant>(`/admin/tenants/${id}`, data)
  },

  // Delete tenant
  delete(id: string) {
    return request.delete(`/admin/tenants/${id}`)
  },

  // Approve tenant (审核通过)
  approve(id: string) {
    return request.post(`/admin/tenants/${id}/approve`)
  },

  // Audit tenant - 使用 approve 端点（后端没有单独的 audit 端点）
  audit(id: string, data: AuditTenantRequest) {
    if (data.approved) {
      return request.post(`/admin/tenants/${id}/approve`)
    } else {
      return request.post(`/admin/tenants/${id}/disable`)
    }
  },

  // Disable tenant
  disable(id: string) {
    return request.post(`/admin/tenants/${id}/disable`)
  },

  // Enable tenant
  enable(id: string) {
    return request.post(`/admin/tenants/${id}/enable`)
  },

  // Get secret key
  getSecretKey(id: string) {
    return request.get<any, { secret_key: string }>(`/admin/tenants/${id}/secret-key`)
  },

  // Regenerate secret key
  regenerateSecretKey(id: string) {
    return request.post<any, { secret_key: string }>(`/admin/tenants/${id}/regenerate-secret-key`)
  },

  // Get quota
  getQuota(id: string) {
    return request.get<any, TenantQuota>(`/admin/tenants/${id}/quota`)
  },

  // Update quota
  updateQuota(id: string, data: UpdateQuotaRequest) {
    return request.put<any, TenantQuota>(`/admin/tenants/${id}/quota`, data)
  },

  // Get quota usage
  getQuotaUsage(id: string) {
    return request.get<any, QuotaUsage>(`/admin/tenants/${id}/quota-usage`)
  },

  // Get monitor data
  getMonitorData(id: string) {
    return request.get<any, TenantMonitorData>(`/admin/tenants/${id}/monitor`)
  }
}
