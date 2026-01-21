import request from './request'

/**
 * Dashboard overview statistics
 */
export interface DashboardOverview {
  today_sales: number
  sales_growth: number
  today_orders: number
  orders_growth: number
  today_users: number
  users_growth: number
  today_lives: number
  today_views: number
}

/**
 * Dashboard todo items
 */
export interface DashboardTodos {
  pending_ship: number
  pending_aftersale: number
  pending_withdraw: number
  low_stock: number
}

/**
 * Live room summary for dashboard
 */
export interface DashboardLiveRoom {
  id: string
  name: string
  cover: string
  status: 'pending' | 'living' | 'ended'
  scheduled_time: string
}

/**
 * Dashboard overview response
 */
export interface DashboardOverviewResponse {
  stats: DashboardOverview
  todos: DashboardTodos
  live_rooms: DashboardLiveRoom[]
}

/**
 * Chart dataset
 */
export interface ChartDataset {
  label: string
  data: number[]
}

/**
 * Chart data response
 */
export interface ChartDataResponse {
  labels: string[]
  datasets: ChartDataset[]
}

/**
 * Chart type
 */
export type ChartType = 'sales' | 'orders' | 'users'

/**
 * Product rank item
 */
export interface ProductRankItem {
  id: string
  name: string
  image: string
  quantity: number
  amount: number
}

/**
 * Product rank response
 */
export interface ProductRankResponse {
  items: ProductRankItem[]
  total: number
}

const BASE_PATH = '/operator/dashboard'

/**
 * Get dashboard overview data
 * GET /api/v1/operator/dashboard/overview
 */
export function getDashboardOverview(): Promise<DashboardOverviewResponse> {
  return request.get(`${BASE_PATH}/overview`)
}

/**
 * Get dashboard chart data
 * GET /api/v1/operator/dashboard/chart/:type
 * @param type - Chart type: 'sales' | 'orders' | 'users'
 * @param days - Number of days to fetch data for
 */
export function getDashboardChartData(type: ChartType, days: number = 7): Promise<ChartDataResponse> {
  return request.get(`${BASE_PATH}/chart/${type}`, {
    params: { days }
  })
}

/**
 * Get sales trend data
 * GET /api/v1/operator/dashboard/sales-trend
 * @param days - Number of days
 */
export function getSalesTrend(days: number = 7): Promise<ChartDataResponse> {
  return request.get(`${BASE_PATH}/sales-trend`, {
    params: { days }
  })
}

/**
 * Get order trend data
 * GET /api/v1/operator/dashboard/order-trend
 * @param days - Number of days
 */
export function getOrderTrend(days: number = 7): Promise<ChartDataResponse> {
  return request.get(`${BASE_PATH}/order-trend`, {
    params: { days }
  })
}

/**
 * Get user growth data
 * GET /api/v1/operator/dashboard/user-growth
 * @param days - Number of days
 */
export function getUserGrowth(days: number = 7): Promise<ChartDataResponse> {
  return request.get(`${BASE_PATH}/user-growth`, {
    params: { days }
  })
}

/**
 * Get product sales rank
 * GET /api/v1/operator/dashboard/product-rank
 * @param range - Time range: 'today' | '7' | '30' | 'month' | 'year'
 * @param limit - Number of items to return
 */
export function getProductRank(range: string = '30', limit: number = 10): Promise<ProductRankResponse> {
  return request.get(`${BASE_PATH}/product-rank`, {
    params: { range, limit }
  })
}
