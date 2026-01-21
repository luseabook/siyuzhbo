import request from './request'

// API base path for operator order endpoints
const ORDER_BASE = '/operator/orders'

// Types
export type OrderStatus = 'pending' | 'paid' | 'shipped' | 'completed' | 'cancelled' | 'refunding' | 'refunded'
export type OrderSource = 'live' | 'shop' | 'share'

export interface OrderItem {
  id: string
  order_id: string
  product_id: string
  sku_id?: string
  product_name: string
  product_img?: string
  sku_spec?: string
  price: number
  quantity: number
  total_amount: number
  is_virtual: boolean
  created_at: string
}

export interface Order {
  id: string
  order_no: string
  member_id: string
  member_name?: string
  member_phone?: string
  status: OrderStatus
  total_amount: number
  freight_amount: number
  discount_amount: number
  paid_amount: number
  refunded_amount?: number  // 已退款金额
  pay_method?: string
  pay_transaction_id?: string
  paid_at?: string
  // Receiver info
  receiver_name: string
  receiver_phone: string
  receiver_address: string
  // Shipping info
  shipped_at?: string
  express_company?: string
  express_no?: string
  // Completion
  completed_at?: string
  // Source tracking
  source: OrderSource
  room_id?: string
  promoter_id?: string
  // Remarks
  remark?: string
  seller_remark?: string
  // Order items
  items?: OrderItem[]
  // Timestamps
  created_at: string
  updated_at: string
}

export interface OrderStatusLog {
  id: string
  order_id: string
  from_status: OrderStatus
  to_status: OrderStatus
  operator?: string
  remark?: string
  created_at: string
}

export interface OrderShipment {
  id: string
  order_id: string
  express_company: string
  express_no: string
  shipped_at: string
  items?: string[]
  created_at: string
}

export interface OrderFilter {
  status?: OrderStatus
  member_id?: string
  order_no?: string
  receiver_name?: string
  receiver_phone?: string
  member_name?: string
  promoter_id?: string
  room_id?: string
  source?: OrderSource
  start_date?: string
  end_date?: string
  min_amount?: number
  max_amount?: number
  product_name?: string  // 商品名称筛选
  product_id?: string    // 商品ID筛选
  page?: number
  per_page?: number
}

export interface OrderListResponse {
  total: number
  page: number
  per_page: number
  data: Order[]
}

export interface OrderStatistics {
  pending: number
  paid: number
  shipped: number
  completed: number
  cancelled: number
  refunding: number
  refunded: number
  total: number
}

export interface ShipOrderRequest {
  express_company: string
  express_no: string
  ship_time?: string
  no_logistics?: boolean
}

export interface UpdateReceiverRequest {
  receiver_name?: string
  receiver_phone?: string
  receiver_address?: string
}

export interface UpdateSellerRemarkRequest {
  seller_remark: string
}

// API functions

/**
 * Get order list with pagination and filters
 * GET /api/v1/operator/orders
 */
export function getOrderList(params: OrderFilter): Promise<OrderListResponse> {
  return request.get(ORDER_BASE, { params })
}

/**
 * Get order by ID
 * GET /api/v1/operator/orders/:id
 */
export function getOrder(id: string): Promise<Order> {
  return request.get(`${ORDER_BASE}/${id}`)
}

/**
 * Get order statistics
 * GET /api/v1/operator/orders/statistics
 */
export function getOrderStatistics(): Promise<OrderStatistics> {
  return request.get(`${ORDER_BASE}/statistics`)
}

/**
 * Get order status logs
 * GET /api/v1/operator/orders/:id/logs
 */
export function getOrderStatusLogs(id: string): Promise<OrderStatusLog[]> {
  return request.get(`${ORDER_BASE}/${id}/logs`)
}

/**
 * Get order shipments
 * GET /api/v1/operator/orders/:id/shipments
 */
export function getOrderShipments(id: string): Promise<OrderShipment[]> {
  return request.get(`${ORDER_BASE}/${id}/shipments`)
}

/**
 * Add a shipment to an order (supports multiple packages)
 * POST /api/v1/operator/orders/:id/shipments
 */
export function addOrderShipment(id: string, data: { express_company: string; express_no: string }): Promise<OrderShipment> {
  return request.post(`${ORDER_BASE}/${id}/shipments`, data)
}

/**
 * Ship an order
 * POST /api/v1/operator/orders/:id/ship
 */
export function shipOrder(id: string, data: ShipOrderRequest): Promise<Order> {
  return request.post(`${ORDER_BASE}/${id}/ship`, data)
}

/**
 * Complete an order
 * POST /api/v1/operator/orders/:id/complete
 */
export function completeOrder(id: string): Promise<Order> {
  return request.post(`${ORDER_BASE}/${id}/complete`)
}

/**
 * Cancel an order
 * POST /api/v1/operator/orders/:id/cancel
 */
export function cancelOrder(id: string, reason?: string): Promise<Order> {
  return request.post(`${ORDER_BASE}/${id}/cancel`, { reason })
}

/**
 * Update receiver info
 * PUT /api/v1/operator/orders/:id/receiver
 */
export function updateOrderReceiver(id: string, data: UpdateReceiverRequest): Promise<Order> {
  return request.put(`${ORDER_BASE}/${id}/receiver`, data)
}

/**
 * Update seller remark
 * PUT /api/v1/operator/orders/:id/remark
 */
export function updateOrderSellerRemark(id: string, data: UpdateSellerRemarkRequest): Promise<Order> {
  return request.put(`${ORDER_BASE}/${id}/remark`, data)
}

/**
 * Get print data for an order
 * GET /api/v1/operator/orders/:id/print
 */
export function getOrderPrintData(id: string, printType: 'receipt' | 'shipping_label' = 'receipt'): Promise<any> {
  return request.get(`${ORDER_BASE}/${id}/print`, { params: { print_type: printType } })
}

/**
 * Export orders to Excel
 * POST /api/v1/operator/orders/export/excel
 */
export function exportOrdersExcel(params: {
  status?: OrderStatus
  start_date?: string
  end_date?: string
  order_ids?: string[]
}): Promise<Blob> {
  return request.post(`${ORDER_BASE}/export/excel`, params, { responseType: 'blob' })
}

/**
 * Export orders with commission data (JSON format)
 * POST /api/v1/operator/orders/export
 * Requirements 5.1, 5.2, 5.3: Export with commission information
 */
export interface OrderExportRow {
  order_no: string
  status: string
  member_name: string
  member_phone: string
  receiver_name: string
  receiver_phone: string
  receiver_address: string
  product_info: string
  total_amount: number
  freight_amount: number
  discount_amount: number
  paid_amount: number
  pay_method: string
  paid_at: string
  shipped_at: string
  express_company: string
  express_no: string
  remark: string
  seller_remark: string
  created_at: string
  // Commission fields - Requirements 5.1, 5.2, 5.3
  commission_type: string
  first_rate: number
  second_rate: number
  first_commission: number
  second_commission: number
}

export interface OrderExportResponse {
  data: OrderExportRow[]
  total: number
}

export function exportOrdersWithCommission(params: {
  status?: OrderStatus
  start_date?: string
  end_date?: string
  order_ids?: string[]
}): Promise<OrderExportResponse> {
  return request.post(`${ORDER_BASE}/export`, params)
}

/**
 * Batch ship orders
 * POST /api/v1/operator/orders/batch/ship
 */
export interface BatchShipItem {
  order_id: string
  order_no: string
  express_company: string
  express_no: string
}

export interface BatchShipResult {
  message: string
  success: number
  failed: number
  failed_items?: Array<{
    order_no: string
    reason: string
  }>
}

export function batchShipOrders(orders: BatchShipItem[]): Promise<BatchShipResult> {
  return request.post(`${ORDER_BASE}/batch/ship`, { orders })
}

/**
 * Get pending shipment orders for batch export
 * GET /api/v1/operator/orders/batch/pending
 */
export interface PendingShipmentOrder {
  id: string
  order_no: string
  receiver_name: string
  receiver_phone: string
  receiver_address: string
  product_info: string
  total_amount: number
  created_at: string
}

export function getPendingShipmentOrders(): Promise<PendingShipmentOrder[]> {
  return request.get(`${ORDER_BASE}/batch/pending`)
}

// Status display helpers
export const ORDER_STATUS_MAP: Record<OrderStatus, { label: string; type: string }> = {
  pending: { label: '待支付', type: 'warning' },
  paid: { label: '待发货', type: 'primary' },
  shipped: { label: '已发货', type: 'info' },
  completed: { label: '已完成', type: 'success' },
  cancelled: { label: '已取消', type: 'info' },
  refunding: { label: '退款中', type: 'danger' },
  refunded: { label: '已退款', type: 'info' }
}

export const ORDER_SOURCE_MAP: Record<OrderSource, string> = {
  live: '直播间',
  shop: '商城',
  share: '分享链接'
}

export function getStatusLabel(status: OrderStatus): string {
  return ORDER_STATUS_MAP[status]?.label || status
}

export function getStatusType(status: OrderStatus): string {
  return ORDER_STATUS_MAP[status]?.type || 'info'
}

export function getSourceLabel(source: OrderSource): string {
  return ORDER_SOURCE_MAP[source] || source
}


/**
 * Create partial refund for an order
 * POST /api/v1/operator/orders/:id/partial-refund
 */
export interface PartialRefundRequest {
  amount: number
  reason: string
  description?: string
}

export function createPartialRefund(orderId: string, data: PartialRefundRequest): Promise<any> {
  return request.post(`${ORDER_BASE}/${orderId}/partial-refund`, data)
}
