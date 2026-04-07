import request from './request'

const STORE_PATH = '/operator/store'

// ============================================================
// 门店管理
// ============================================================
export interface Store {
  id: string
  name: string
  phone: string
  province: string
  city: string
  district: string
  address: string
  latitude: number
  longitude: number
  business_hours: string
  image: string
  is_enabled: boolean
  sort: number
  clerk_count: number
}

export function listStores(params: { page?: number; page_size?: number }) {
  return request.get(`${STORE_PATH}/list`, { params })
}

export function createStore(data: Partial<Store>) {
  return request.post(STORE_PATH, data)
}

export function updateStore(id: string, data: Partial<Store>) {
  return request.put(`${STORE_PATH}/${id}`, data)
}

export function deleteStore(id: string) {
  return request.delete(`${STORE_PATH}/${id}`)
}

// ============================================================
// 店员管理
// ============================================================
export interface StoreClerk {
  id: string
  store_id: string
  store_name: string
  name: string
  phone: string
  role: string
  is_enabled: boolean
}

export function listClerks(params: { store_id?: string; page?: number; page_size?: number }) {
  return request.get(`${STORE_PATH}/clerks`, { params })
}

export function createClerk(data: Partial<StoreClerk>) {
  return request.post(`${STORE_PATH}/clerks`, data)
}

export function deleteClerk(id: string) {
  return request.delete(`${STORE_PATH}/clerks/${id}`)
}

// ============================================================
// 核销记录
// ============================================================
export interface VerificationRecord {
  id: string
  store_id: string
  store_name: string
  clerk_name: string
  order_id: string
  order_no: string
  verify_code: string
  amount: number
  status: string
  verified_at: string
}

export function listVerifications(params: { store_id?: string; page?: number; page_size?: number }) {
  return request.get(`${STORE_PATH}/verifications`, { params })
}
