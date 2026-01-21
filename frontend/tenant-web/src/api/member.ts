import request from './request'

// API base path for operator member endpoints
const MEMBER_BASE = '/operator/members'

// Types
export type MemberLevel = 'normal' | 'silver' | 'gold' | 'platinum' | 'diamond'
export type MemberStatus = 'active' | 'removed'

export interface Member {
  id: string
  openid?: string
  unionid?: string
  nickname: string
  avatar?: string
  phone?: string
  real_name?: string
  gender?: number // 0: unknown, 1: male, 2: female
  birthday?: string
  level: MemberLevel
  total_spent: number
  order_count: number
  points_balance?: number // Current points balance
  promoter_id?: string
  promoter_name?: string
  first_room_id?: string
  first_room_time?: string
  last_login_at?: string
  status: MemberStatus
  remark?: string
  default_address?: Address
  created_at: string
  updated_at: string
}

export interface Address {
  id: string
  member_id: string
  name: string
  phone: string
  province: string
  city: string
  district: string
  address: string
  is_default: boolean
  created_at: string
  updated_at: string
}

export interface MemberFilter {
  member_id?: string  // 会员ID精确搜索
  keyword?: string
  level?: MemberLevel
  promoter_id?: string
  status?: MemberStatus
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface MemberListResponse {
  total: number
  page: number
  per_page: number
  data: Member[]
}

export interface CreateMemberRequest {
  nickname: string
  phone?: string
  real_name?: string
  gender?: number
  birthday?: string
  promoter_id?: string
  remark?: string
}

export interface UpdateMemberRequest {
  nickname?: string
  phone?: string
  real_name?: string
  gender?: number
  birthday?: string
  promoter_id?: string
  remark?: string
}

// Level adjustment request
export interface AdjustLevelRequest {
  level: MemberLevel
  remark?: string
}

// Points adjustment request
export interface AdjustPointsRequest {
  action: 'add' | 'deduct'
  amount: number
  remark?: string
}

export interface MemberStatistics {
  total_members: number
  new_today: number
  new_this_week: number
  new_this_month: number
  active_members: number
  total_spent: number
  average_spent: number
}

export interface MemberImportItem {
  nickname: string
  phone?: string
  level?: MemberLevel
  real_name?: string
  gender?: number
  birthday?: string
  promoter_id?: string
  remark?: string
}

export interface MemberImportResponse {
  total: number
  success: number
  failed: number
  errors?: string[]
}

// Export types - Requirements 4.1, 4.2
export interface MemberExportItem {
  member_id: string
  nickname: string
  phone: string
  level: string
  balance: number
  points: number
  register_time: string
  promoter_name: string
}

export interface MemberExportResponse {
  total: number
  data: MemberExportItem[]
}

// Import update types - Requirements 4.3, 4.4, 4.5
export interface MemberImportUpdateItem {
  member_id: string
  level?: MemberLevel
  remark?: string
}

export interface MemberImportPreviewItem {
  member_id: string
  nickname: string
  current_level: string
  new_level: string
  status: 'valid' | 'invalid' | 'not_found'
  error?: string
}

export interface MemberImportPreviewResponse {
  total: number
  valid: number
  invalid: number
  items: MemberImportPreviewItem[]
}

export interface MemberImportConfirmResponse {
  total: number
  success: number
  failed: number
  errors?: string[]
}

// Points record interface
export interface PointsRecord {
  id: string
  member_id: string
  type: 'earn' | 'spend' | 'adjust'
  points: number
  balance: number
  source: string
  source_id?: string
  remark?: string
  created_at: string
}

export interface PointsRecordListResponse {
  total: number
  page: number
  per_page: number
  data: PointsRecord[]
}

// Coupon interface
export interface MemberCoupon {
  id: string
  coupon_id: string
  member_id: string
  name: string
  type: 'full_reduce' | 'discount' | 'product'
  value: number
  min_price: number
  status: 'unused' | 'used' | 'expired'
  use_start_time: string
  use_end_time: string
  used_at?: string
  used_order_id?: string
  created_at: string
}

export interface MemberCouponListResponse {
  total: number
  page: number
  per_page: number
  data: MemberCoupon[]
}

// API functions

/**
 * Get member list with pagination and filters
 * GET /api/v1/operator/members
 */
export function getMemberList(params: MemberFilter): Promise<MemberListResponse> {
  return request.get(MEMBER_BASE, { params })
}

/**
 * Get member by ID
 * GET /api/v1/operator/members/:id
 */
export function getMember(id: string): Promise<Member> {
  return request.get(`${MEMBER_BASE}/${id}`)
}

/**
 * Create a new member
 * POST /api/v1/operator/members
 */
export function createMember(data: CreateMemberRequest): Promise<Member> {
  return request.post(MEMBER_BASE, data)
}

/**
 * Update a member
 * PUT /api/v1/operator/members/:id
 */
export function updateMember(id: string, data: UpdateMemberRequest): Promise<Member> {
  return request.put(`${MEMBER_BASE}/${id}`, data)
}

/**
 * Remove a member
 * DELETE /api/v1/operator/members/:id
 */
export function removeMember(id: string): Promise<void> {
  return request.delete(`${MEMBER_BASE}/${id}`)
}

/**
 * Get member statistics
 * GET /api/v1/operator/members/statistics
 */
export function getMemberStatistics(): Promise<MemberStatistics> {
  return request.get(`${MEMBER_BASE}/statistics`)
}

/**
 * Search members
 * GET /api/v1/operator/members/search
 */
export function searchMembers(keyword: string): Promise<MemberListResponse> {
  return request.get(`${MEMBER_BASE}/search`, { params: { keyword } })
}

/**
 * Import members
 * POST /api/v1/operator/members/import
 */
export function importMembers(members: MemberImportItem[]): Promise<MemberImportResponse> {
  return request.post(`${MEMBER_BASE}/import`, { members })
}

/**
 * Export members
 * GET /api/v1/operator/members/export
 * Requirements 4.1, 4.2: Member export functionality
 */
export function exportMembers(params: MemberFilter): Promise<MemberExportResponse> {
  return request.get(`${MEMBER_BASE}/export`, { params })
}

/**
 * Import preview - validate and preview import data
 * POST /api/v1/operator/members/import/preview
 * Requirements 4.3, 4.4: Import preview
 */
export function importMembersPreview(members: MemberImportUpdateItem[]): Promise<MemberImportPreviewResponse> {
  return request.post(`${MEMBER_BASE}/import/preview`, { members })
}

/**
 * Import confirm - execute member level updates
 * POST /api/v1/operator/members/import/confirm
 * Requirements 4.5: Confirm import
 */
export function importMembersConfirm(members: MemberImportUpdateItem[]): Promise<MemberImportConfirmResponse> {
  return request.post(`${MEMBER_BASE}/import/confirm`, { members })
}

/**
 * Calculate member level
 * POST /api/v1/operator/members/:id/calculate-level
 */
export function calculateMemberLevel(id: string): Promise<Member> {
  return request.post(`${MEMBER_BASE}/${id}/calculate-level`)
}

/**
 * Adjust member level manually
 * POST /api/v1/operator/members/:id/adjust-level
 */
export function adjustMemberLevel(id: string, data: AdjustLevelRequest): Promise<Member> {
  return request.post(`${MEMBER_BASE}/${id}/adjust-level`, data)
}

/**
 * Adjust member points
 * POST /api/v1/operator/members/:id/adjust-points
 */
export function adjustMemberPoints(id: string, data: AdjustPointsRequest): Promise<{ balance: number; message: string }> {
  return request.post(`${MEMBER_BASE}/${id}/adjust-points`, data)
}

/**
 * Recalculate all member levels
 * POST /api/v1/operator/members/recalculate-levels
 */
export function recalculateAllLevels(): Promise<{ message: string; updated: number }> {
  return request.post(`${MEMBER_BASE}/recalculate-levels`)
}

/**
 * Get member tags
 * GET /api/v1/operator/members/:id/tags
 */
export function getMemberTags(id: string): Promise<any[]> {
  return request.get(`${MEMBER_BASE}/${id}/tags`)
}

/**
 * Get member orders (using order API with member_id filter)
 * GET /api/v1/operator/orders?member_id=xxx
 */
export function getMemberOrders(memberId: string, params?: { page?: number; per_page?: number }): Promise<any> {
  return request.get('/operator/orders', { params: { member_id: memberId, ...params } })
}

/**
 * Get member points records
 * GET /api/v1/operator/members/:id/points
 */
export function getMemberPointsRecords(id: string, params?: { page?: number; per_page?: number }): Promise<PointsRecordListResponse> {
  return request.get(`${MEMBER_BASE}/${id}/points`, { params })
}

/**
 * Get member coupons
 * GET /api/v1/operator/members/:id/coupons
 */
export function getMemberCoupons(id: string, params?: { status?: string; page?: number; per_page?: number }): Promise<MemberCouponListResponse> {
  return request.get(`${MEMBER_BASE}/${id}/coupons`, { params })
}

// Level display helpers
export const MEMBER_LEVEL_MAP: Record<MemberLevel, { label: string; color: string }> = {
  normal: { label: '普通会员', color: '#909399' },
  silver: { label: '白银会员', color: '#C0C0C0' },
  gold: { label: '黄金会员', color: '#FFD700' },
  platinum: { label: '铂金会员', color: '#E5E4E2' },
  diamond: { label: '钻石会员', color: '#B9F2FF' }
}

export const MEMBER_STATUS_MAP: Record<MemberStatus, { label: string; type: string }> = {
  active: { label: '正常', type: 'success' },
  removed: { label: '已移除', type: 'danger' }
}

export const GENDER_MAP: Record<number, string> = {
  0: '未知',
  1: '男',
  2: '女'
}

export function getLevelLabel(level: MemberLevel): string {
  return MEMBER_LEVEL_MAP[level]?.label || level
}

export function getLevelColor(level: MemberLevel): string {
  return MEMBER_LEVEL_MAP[level]?.color || '#909399'
}

export function getStatusLabel(status: MemberStatus): string {
  return MEMBER_STATUS_MAP[status]?.label || status
}

export function getStatusType(status: MemberStatus): string {
  return MEMBER_STATUS_MAP[status]?.type || 'info'
}

export function getGenderLabel(gender: number): string {
  return GENDER_MAP[gender] || '未知'
}
