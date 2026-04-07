import request from './request'

const SIGN_IN_PATH = '/operator/sign-in'
const POINTS_MALL_PATH = '/operator/points-mall'
const TASK_CENTER_PATH = '/operator/task-center'

// ============================================================
// 签到有礼
// ============================================================
export interface SignInConfig {
  is_enabled: boolean
  reward_type: string
  daily_reward: number
  continuous_bonus: string
  auto_reset_days: number
}

export function getSignInConfig(): Promise<SignInConfig> {
  return request.get(`${SIGN_IN_PATH}/config`)
}

export function updateSignInConfig(data: SignInConfig) {
  return request.put(`${SIGN_IN_PATH}/config`, data)
}

export function listSignInRecords(params: { page?: number; page_size?: number; date?: string }) {
  return request.get(`${SIGN_IN_PATH}/records`, { params })
}

// ============================================================
// 积分商城
// ============================================================
export interface PointsGoods {
  id: string
  name: string
  image: string
  points_price: number
  cash_price: number
  exchange_type: string
  stock: number
  sold_count: number
  limit_per_user: number
  status: string
  product_id: string
  sort: number
}

export function listPointsGoods(params: { status?: string; page?: number; page_size?: number }) {
  return request.get(`${POINTS_MALL_PATH}/goods`, { params })
}

export function createPointsGoods(data: Partial<PointsGoods>) {
  return request.post(`${POINTS_MALL_PATH}/goods`, data)
}

export function updatePointsGoods(id: string, data: Partial<PointsGoods>) {
  return request.put(`${POINTS_MALL_PATH}/goods/${id}`, data)
}

export function deletePointsGoods(id: string) {
  return request.delete(`${POINTS_MALL_PATH}/goods/${id}`)
}

export function listExchangeRecords(params: { page?: number; page_size?: number }) {
  return request.get(`${POINTS_MALL_PATH}/exchange-records`, { params })
}

// ============================================================
// 任务中心
// ============================================================
export interface TaskConfig {
  id: string
  name: string
  type: string
  description: string
  reward_type: string
  reward_amount: number
  daily_limit: number
  is_enabled: boolean
  sort: number
  config: string
}

export function listTaskConfigs(): Promise<TaskConfig[]> {
  return request.get(`${TASK_CENTER_PATH}/configs`)
}

export function createTaskConfig(data: Partial<TaskConfig>) {
  return request.post(`${TASK_CENTER_PATH}/configs`, data)
}

export function updateTaskConfig(id: string, data: Partial<TaskConfig>) {
  return request.put(`${TASK_CENTER_PATH}/configs/${id}`, data)
}

export function deleteTaskConfig(id: string) {
  return request.delete(`${TASK_CENTER_PATH}/configs/${id}`)
}

export function listTaskRecords(params: { task_type?: string; page?: number; page_size?: number }) {
  return request.get(`${TASK_CENTER_PATH}/records`, { params })
}
