import request from './request'

/**
 * Daily statistic data point
 */
export interface DailyStatistic {
  date: string
  value: number
  count: number
}

/**
 * Sales statistics response
 */
export interface SalesStatistics {
  total_sales: number
  total_orders: number
  avg_order_amount: number
  refund_amount: number
  refund_count: number
  today_sales: number
  today_orders: number
  yesterday_sales: number
  yesterday_orders: number
  sales_growth: number
  orders_growth: number
  trend: DailyStatistic[]
}

/**
 * User statistics response
 */
export interface UserStatistics {
  total_users: number
  today_new_users: number
  yesterday_new_users: number
  users_growth: number
  active_users: number
  promoter_count: number
  trend: DailyStatistic[]
}

/**
 * Product ranking item
 */
export interface ProductRanking {
  id: string
  name: string
  image: string
  sales: number
  amount: number
}

/**
 * Product statistics response
 */
export interface ProductStatistics {
  total_products: number
  on_sale_products: number
  low_stock_count: number
  top_products: ProductRanking[]
}

// ============ 商品统计相关类型 ============

/**
 * 统计项（包含数值和环比）
 */
export interface StatItem {
  num: number | string
  percent: number
}

/**
 * 商品统计基础数据
 */
export interface ProductBasicStats {
  browse: StatItem      // 商品浏览量
  user: StatItem        // 商品访客数
  cart: StatItem        // 加购件数
  order: StatItem       // 下单件数
  pay: StatItem         // 支付件数
  payPrice: StatItem    // 支付金额
  cost: StatItem        // 成本金额
  refundPrice: StatItem // 退款金额
  refund: StatItem      // 退款件数
  payPercent: StatItem  // 访客-支付转化率
}

/**
 * 趋势数据系列
 */
export interface TrendSeries {
  name: string
  type: string
  data: number[]
  yAxisIndex?: number
  itemStyle?: {
    normal: {
      color: string
    }
  }
}

/**
 * 商品趋势数据
 */
export interface ProductTrendData {
  xAxis: string[]
  series: TrendSeries[]
}

/**
 * 商品排行项
 */
export interface ProductRankItem {
  product_id: string
  image: string
  store_name: string
  visit: number
  user: number
  cart: number
  orders: number
  pay: number
  price: number
  profit: number
  collect: number
  changes: number
}

// ============ 交易统计相关类型 ============

/**
 * 交易系列数据
 */
export interface TradeSeries {
  money: number
  value: Record<string, number>
}

/**
 * 今日系列数据
 */
export interface TodaySeries {
  now_money: number
  last_money: number
  rate: number
  value: Record<string, number>
}

/**
 * 月度系列数据
 */
export interface MonthSeries {
  now_money: number
  last_money: number
  rate: number
}

/**
 * 交易统计今日数据
 */
export interface TradeTopData {
  left: {
    x: string[]
    series: TradeSeries[]
  }
  right: {
    today: {
      x: string[]
      series: TodaySeries[]
    }
    month: MonthSeries[]
  }
}

/**
 * 交易统计项
 */
export interface TradeStatItem {
  name: string
  money: number
  rate: number
  type: number
  value: Record<string, number>
  desc: string
  icon?: string
}

/**
 * 交易统计概况数据
 */
export interface TradeBottomData {
  x: string[]
  series: TradeStatItem[]
  export: string
}

// ============ 订单统计相关类型 ============

/**
 * 订单统计基础数据
 */
export interface OrderBasicStats {
  pay_count: number
  pay_price: number
  refund_count: number
  refund_price: number
  coupon_price: number
  coupon_count: number
}

/**
 * 订单趋势数据
 */
export interface OrderTrendData {
  xAxis: string[]
  series: TrendSeries[]
}

/**
 * 分析项
 */
export interface AnalysisItem {
  name: string
  value: number
  percent: number
}

/**
 * 订单分析数据
 */
export interface OrderAnalysisData {
  list: AnalysisItem[]
}

const BASE_PATH = '/operator/statistic'

/**
 * Get sales statistics
 * GET /api/v1/operator/statistic/sales
 * @param days - Number of days for trend data
 */
export async function getSalesStatistics(days: number = 7): Promise<SalesStatistics> {
  const res = await request.get<{ code: number; data: SalesStatistics }>(`${BASE_PATH}/sales`, {
    params: { days }
  })
  return (res as any).data || res
}

/**
 * Get user statistics
 * GET /api/v1/operator/statistic/users
 * @param days - Number of days for trend data
 */
export async function getUserStatistics(days: number = 7): Promise<UserStatistics> {
  const res = await request.get<{ code: number; data: UserStatistics }>(`${BASE_PATH}/users`, {
    params: { days }
  })
  return (res as any).data || res
}

/**
 * Get product statistics
 * GET /api/v1/operator/statistic/products
 */
export async function getProductStatistics(): Promise<ProductStatistics> {
  const res = await request.get<{ code: number; data: ProductStatistics }>(`${BASE_PATH}/products`)
  return (res as any).data || res
}

/**
 * Get sales trend data
 * GET /api/v1/operator/statistic/sales/trend
 * @param days - Number of days
 */
export async function getSalesTrend(days: number = 30): Promise<DailyStatistic[]> {
  const res = await request.get<{ code: number; data: DailyStatistic[] }>(`${BASE_PATH}/sales/trend`, {
    params: { days }
  })
  return (res as any).data || res
}

/**
 * Get product sales ranking
 * GET /api/v1/operator/statistic/products/rank
 * @param range - Time range: 'today' | '7' | '30' | 'month' | 'year'
 * @param limit - Number of items to return
 */
export async function getProductSalesRank(range: string = '30', limit: number = 10): Promise<ProductRanking[]> {
  const res = await request.get<{ code: number; data: ProductRanking[] }>(`${BASE_PATH}/products/rank`, {
    params: { range, limit }
  })
  return (res as any).data || res
}


// ============ 商品统计API ============

/**
 * 获取商品统计基础数据
 * GET /api/v1/operator/statistic/product/basic
 * @param data - 时间范围，格式：yyyy/MM/dd-yyyy/MM/dd
 */
export async function getProductBasicStats(data: string): Promise<ProductBasicStats> {
  const res = await request.get<{ code: number; data: ProductBasicStats }>(`${BASE_PATH}/product/basic`, {
    params: { data }
  })
  return (res as any).data || res
}

/**
 * 获取商品统计趋势数据
 * GET /api/v1/operator/statistic/product/trend
 * @param data - 时间范围
 */
export async function getProductTrendData(data: string): Promise<ProductTrendData> {
  const res = await request.get<{ code: number; data: ProductTrendData }>(`${BASE_PATH}/product/trend`, {
    params: { data }
  })
  return (res as any).data || res
}

/**
 * 获取商品排行数据
 * GET /api/v1/operator/statistic/product/ranking
 * @param params - 查询参数
 */
export async function getProductRankingList(params: {
  data: string
  sort: string
  cate_id?: number[]
  page?: number
  limit?: number
}): Promise<ProductRankItem[]> {
  const res = await request.get<{ code: number; data: ProductRankItem[] }>(`${BASE_PATH}/product/ranking`, {
    params
  })
  return (res as any).data || res
}

/**
 * 导出商品统计数据
 * GET /api/v1/operator/statistic/product/export
 * @param data - 时间范围
 */
export async function exportProductStats(data: string): Promise<{
  filename: string
  filekey: string[]
  header: string[]
  export: any[]
}> {
  const res = await request.get<{ code: number; data: { filename: string; filekey: string[]; header: string[]; export: any[] } }>(`${BASE_PATH}/product/export`, {
    params: { data }
  })
  return (res as any).data || res
}

// ============ 交易统计API ============

/**
 * 获取交易统计今日数据
 * GET /api/v1/operator/statistic/trade/top
 * @param time - 时间类型，如 'today'
 */
export async function getTradeTopData(time: string = 'today'): Promise<TradeTopData> {
  const res = await request.get<{ code: number; data: TradeTopData }>(`${BASE_PATH}/trade/top`, {
    params: { time }
  })
  return (res as any).data || res
}

/**
 * 获取交易统计概况数据
 * GET /api/v1/operator/statistic/trade/bottom
 * @param data - 时间范围
 */
export async function getTradeBottomData(data: string): Promise<TradeBottomData> {
  const res = await request.get<{ code: number; data: TradeBottomData }>(`${BASE_PATH}/trade/bottom`, {
    params: { data }
  })
  return (res as any).data || res
}

// ============ 订单统计API ============

/**
 * 获取订单统计基础数据
 * GET /api/v1/operator/statistic/order/basic
 * @param time - 时间范围
 */
export async function getOrderBasicStats(time: string): Promise<OrderBasicStats> {
  const res = await request.get<{ code: number; data: OrderBasicStats }>(`${BASE_PATH}/order/basic`, {
    params: { time }
  })
  return (res as any).data || res
}

/**
 * 获取订单统计趋势数据
 * GET /api/v1/operator/statistic/order/trend
 * @param time - 时间范围
 */
export async function getOrderTrendData(time: string): Promise<OrderTrendData> {
  const res = await request.get<{ code: number; data: OrderTrendData }>(`${BASE_PATH}/order/trend`, {
    params: { time }
  })
  return (res as any).data || res
}

/**
 * 获取订单来源分析数据
 * GET /api/v1/operator/statistic/order/channel
 * @param time - 时间范围
 */
export async function getOrderChannelData(time: string): Promise<OrderAnalysisData> {
  const res = await request.get<{ code: number; data: OrderAnalysisData }>(`${BASE_PATH}/order/channel`, {
    params: { time }
  })
  return (res as any).data || res
}

/**
 * 获取订单类型分析数据
 * GET /api/v1/operator/statistic/order/type
 * @param time - 时间范围
 */
export async function getOrderTypeData(time: string): Promise<OrderAnalysisData> {
  const res = await request.get<{ code: number; data: OrderAnalysisData }>(`${BASE_PATH}/order/type`, {
    params: { time }
  })
  return (res as any).data || res
}
