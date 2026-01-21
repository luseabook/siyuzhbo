import request from './request'

// API base path for logistics endpoints
const LOGISTICS_BASE = '/operator/logistics'

// Types
export type LogisticsStatus = 
  | 'pending'    // 待揽收
  | 'picked_up'  // 已揽收
  | 'transit'    // 运输中
  | 'delivering' // 派送中
  | 'delivered'  // 已签收
  | 'trouble'    // 疑难件
  | 'returning'  // 退回中
  | 'returned'   // 已退回
  | 'refused'    // 已拒收

export interface LogisticsTrace {
  time: string
  location: string
  description: string
}

export interface LogisticsTrackResponse {
  express_code: string
  express_name: string
  tracking_no: string
  status: LogisticsStatus
  status_text: string
  traces: LogisticsTrace[]
  updated_at: string
}

export interface LogisticsTrackRequest {
  express_code: string
  express_name?: string
  tracking_no: string
  phone?: string
}

// API functions

/**
 * Query logistics tracking information
 * POST /api/v1/operator/logistics/track
 */
export function queryLogisticsTrack(data: LogisticsTrackRequest): Promise<LogisticsTrackResponse> {
  return request.post(`${LOGISTICS_BASE}/track`, data)
}

// Status display helpers
export const LOGISTICS_STATUS_MAP: Record<LogisticsStatus, { label: string; type: string }> = {
  pending: { label: '待揽收', type: 'info' },
  picked_up: { label: '已揽收', type: 'primary' },
  transit: { label: '运输中', type: 'primary' },
  delivering: { label: '派送中', type: 'warning' },
  delivered: { label: '已签收', type: 'success' },
  trouble: { label: '疑难件', type: 'danger' },
  returning: { label: '退回中', type: 'warning' },
  returned: { label: '已退回', type: 'info' },
  refused: { label: '已拒收', type: 'danger' }
}

export function getLogisticsStatusLabel(status: LogisticsStatus): string {
  return LOGISTICS_STATUS_MAP[status]?.label || status
}

export function getLogisticsStatusType(status: LogisticsStatus): string {
  return LOGISTICS_STATUS_MAP[status]?.type || 'info'
}
