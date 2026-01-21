import request from './request'

// Shop Configuration Types
export interface ShopConfig {
  id: string
  tenant_id: string
  name: string
  logo: string
  banner: string
  contact_name: string
  contact_phone: string
  contact_email: string
  address: string
  description: string
  business_hours: string
  service_phone: string
  wechat_qrcode: string
  created_at: string
  updated_at: string
}

export interface UpdateShopConfigRequest {
  name?: string
  logo?: string
  banner?: string
  contact_name?: string
  contact_phone?: string
  contact_email?: string
  address?: string
  description?: string
  business_hours?: string
  service_phone?: string
  wechat_qrcode?: string
}

export interface ShopConfigResponse {
  config: ShopConfig
}

// API Functions

/**
 * Get shop configuration
 * GET /api/v1/operator/shop/config
 */
export function getShopConfig(): Promise<ShopConfigResponse> {
  return request.get('/operator/shop/config')
}

/**
 * Update shop configuration
 * PUT /api/v1/operator/shop/config
 */
export function updateShopConfig(data: UpdateShopConfigRequest): Promise<ShopConfigResponse> {
  return request.put('/operator/shop/config', data)
}

/**
 * Upload image (reuse from live API)
 */
export function uploadImage(file: File): Promise<{ url: string }> {
  const formData = new FormData()
  formData.append('file', file)
  return request.post<{ code: number; data: { url: string } }>('/operator/upload/image', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }).then(res => res.data)
}
