import request from './request'

// Payment Configuration Types

// WeChat Pay Configuration
export interface WechatPayConfig {
  enabled: boolean
  app_id: string
  mch_id: string
  api_key: string
  api_v3_key: string
  serial_no: string
  private_key: string
  certificate: string
  notify_url: string
  has_private_key?: boolean
  has_certificate?: boolean
}

// Alipay Configuration
export interface AlipayConfig {
  enabled: boolean
  app_id: string
  private_key: string
  alipay_public_key: string
  notify_url: string
  return_url: string
  sign_type: 'RSA2' | 'RSA'
}

// Huifu Pay Configuration
export interface HuifuPayConfig {
  enabled: boolean
  sys_id: string
  product_id: string
  huifu_id: string
  private_key: string
  public_key: string
  notify_url: string
  sub_appid: string
}

// Full Payment Configuration
export interface PaymentConfig {
  id: string
  tenant_id: string
  wechat_pay: WechatPayConfig
  alipay: AlipayConfig
  huifu: HuifuPayConfig
  created_at: string
  updated_at: string
}

// Update Request Types
export interface UpdateWechatPayConfigRequest {
  enabled?: boolean
  app_id?: string
  mch_id?: string
  api_key?: string
  api_v3_key?: string
  serial_no?: string
  private_key?: string
  certificate?: string
  notify_url?: string
}

export interface UpdateAlipayConfigRequest {
  enabled?: boolean
  app_id?: string
  private_key?: string
  alipay_public_key?: string
  notify_url?: string
  return_url?: string
  sign_type?: 'RSA2' | 'RSA'
}

export interface UpdatePaymentConfigRequest {
  wechat_pay?: UpdateWechatPayConfigRequest
  alipay?: UpdateAlipayConfigRequest
}

export interface PaymentConfigResponse {
  config: PaymentConfig
}

// API Functions

/**
 * Get payment configuration
 * GET /api/v1/operator/payment/config
 */
export function getPaymentConfig(): Promise<PaymentConfigResponse> {
  return request.get('/operator/payment/config')
}

/**
 * Update payment configuration
 * PUT /api/v1/operator/payment/config
 */
export function updatePaymentConfig(data: UpdatePaymentConfigRequest): Promise<PaymentConfigResponse> {
  return request.put('/operator/payment/config', data)
}

/**
 * Test WeChat Pay connection
 * POST /api/v1/operator/payment/wechat/test
 */
export function testWechatPayConnection(): Promise<{ success: boolean; message: string }> {
  return request.post('/operator/payment/wechat/test')
}

/**
 * Test Alipay connection
 * POST /api/v1/operator/payment/alipay/test
 */
export function testAlipayConnection(): Promise<{ success: boolean; message: string }> {
  return request.post('/operator/payment/alipay/test')
}

// Huifu Pay Configuration Types
export interface UpdateHuifuConfigRequest {
  enabled?: boolean
  sys_id?: string
  product_id?: string
  huifu_id?: string
  private_key?: string
  public_key?: string
  notify_url?: string
  sub_appid?: string
}

/**
 * Update Huifu Pay configuration
 * PUT /api/v1/operator/payment/config/huifu
 */
export function updateHuifuConfig(data: UpdateHuifuConfigRequest): Promise<{ code: number; message: string }> {
  return request.put('/operator/payment/config/huifu', data)
}

/**
 * Test Huifu Pay connection
 * POST /api/v1/operator/payment/huifu/test
 */
export function testHuifuConnection(): Promise<{ success: boolean; message: string }> {
  return request.post('/operator/payment/huifu/test')
}
