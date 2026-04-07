import request from './request'

const POINTS_PATH = '/operator/points'
const TRADE_PATH = '/operator/trade'
const SMS_PATH = '/operator/sms'

// ============================================================
// 积分配置
// ============================================================
export interface PointsSettings {
  id: string
  name: string
  description: string
  reward_enabled: boolean
  reward_ratio: number
  reward_trigger: string
  deduct_enabled: boolean
  deduct_rate: number
  deduct_min_order: number
  deduct_max_ratio: number
  convert_to_balance: boolean
  convert_rate: number
}

export function getPointsSettings(): Promise<PointsSettings> {
  return request.get(`${POINTS_PATH}/settings`)
}

export function updatePointsSettings(data: Partial<PointsSettings>) {
  return request.put(`${POINTS_PATH}/settings`, data)
}

// ============================================================
// 资产流水
// ============================================================
export interface AssetTransaction {
  id: string
  user_id: string
  asset_type: string
  amount: number
  balance_after: number
  scene: string
  description: string
  admin_remark: string
  reference_id: string
  created_at: string
  nickname?: string
  avatar?: string
  phone?: string
}

export interface TransactionListParams {
  asset_type: string
  user_id?: string
  scene?: string
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface TransactionListResponse {
  items: AssetTransaction[]
  total: number
}

export function listTransactions(params: TransactionListParams): Promise<TransactionListResponse> {
  return request.get(`${POINTS_PATH}/transactions`, { params })
}

export function adminAdjust(data: { user_id: string; asset_type: string; amount: number; remark: string }) {
  return request.post(`${POINTS_PATH}/adjust`, data)
}

export function getUserAssets(userId: string) {
  return request.get(`${POINTS_PATH}/user/${userId}/assets`)
}

// ============================================================
// 交易设置
// ============================================================
export interface TradeSettings {
  unpaid_cancel_minutes: number
  auto_receive_days: number
  auto_complete_days: number
  after_sale_days: number
  freight_overlay: boolean
  invoice_enabled: boolean
}

export function getTradeSettings(): Promise<TradeSettings> {
  return request.get(`${TRADE_PATH}/settings`)
}

export function updateTradeSettings(data: TradeSettings) {
  return request.put(`${TRADE_PATH}/settings`, data)
}

// ============================================================
// 短信多通道
// ============================================================
export interface SMSChannelConfig {
  id: string
  provider: string
  access_key: string
  secret_key: string
  sign_name: string
  region: string
  sdk_app_id: string
  is_enabled: boolean
  is_primary: boolean
}

export function listSMSConfigs(): Promise<SMSChannelConfig[]> {
  return request.get(`${SMS_PATH}/configs`)
}

export function createSMSConfig(data: Partial<SMSChannelConfig>) {
  return request.post(`${SMS_PATH}/configs`, data)
}

export function updateSMSConfig(id: string, data: Partial<SMSChannelConfig>) {
  return request.put(`${SMS_PATH}/configs/${id}`, data)
}

export function deleteSMSConfig(id: string) {
  return request.delete(`${SMS_PATH}/configs/${id}`)
}
