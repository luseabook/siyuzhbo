import request from './request'

// Prepaid Types
export interface PrepaidBalance {
  tenant_id: string
  balance: number // CNY
  updated_at: string
}

export interface PrepaidRechargeLog {
  id: string
  tenant_id: string
  amount: number // CNY
  note: string
  created_at: string
}

export interface PrepaidAlert {
  tenant_id: string
  level: string // warning, critical
  balance: number // CNY
  threshold: number // CNY
  message: string
}

export interface RechargeRequest {
  tenant_id: string
  amount: number // CNY
  note?: string
}

export interface TenantPrepaidInfo {
  tenant_id: string
  tenant_name: string
  contact_name: string
  contact_phone: string
  balance: number
  status: string
  updated_at: string
}

// Prepaid API
export const prepaidApi = {
  // Get tenant prepaid balance
  getBalance(tenantId: string) {
    return request.get<any, PrepaidBalance>(`/admin/prepaid/tenant/${tenantId}`)
  },

  // Recharge tenant prepaid balance
  recharge(data: RechargeRequest) {
    return request.post<any, { message: string }>('/admin/prepaid/recharge', data)
  },

  // Check tenant prepaid alert
  checkAlert(tenantId: string) {
    return request.get<any, PrepaidAlert>(`/admin/prepaid/tenant/${tenantId}/alert`)
  },

  // List tenant recharge logs
  async listRechargeLogs(tenantId: string, params?: { limit?: number }): Promise<PrepaidRechargeLog[]> {
    const res = await request.get<any, { data: PrepaidRechargeLog[] }>(`/admin/prepaid/tenant/${tenantId}/logs`, { params })
    return res.data || []
  }
}
