import request from './request'

// API base path for operator user tag endpoints
const USER_TAG_BASE = '/operator/user-tags'

// Types
export interface UserTag {
  id: string
  name: string
  color?: string
  description?: string
  user_count: number
  created_at: string
  updated_at: string
}

export interface UserTagFilter {
  keyword?: string
  page?: number
  per_page?: number
}

export interface UserTagListResponse {
  total: number
  page: number
  per_page: number
  data: UserTag[]
}

export interface CreateUserTagRequest {
  name: string
  color?: string
  description?: string
}

export interface UpdateUserTagRequest {
  name?: string
  color?: string
  description?: string
}

export interface MemberTag {
  id: string
  member_id: string
  tag_id: string
  tag_name?: string
  tag_color?: string
  created_at: string
}

export interface AddMemberTagRequest {
  member_id: string
  tag_ids: string[]
}

export interface BatchAddMemberTagRequest {
  member_ids: string[]
  tag_ids: string[]
}

export interface RemoveMemberTagRequest {
  member_id: string
  tag_id: string
}

export interface MembersByTagFilter {
  tag_id: string
  page?: number
  per_page?: number
}

export interface TagMember {
  id: string
  nickname: string
  avatar?: string
  phone?: string
  level: string
  created_at: string
}

export interface MembersByTagResponse {
  total: number
  page: number
  per_page: number
  data: TagMember[]
}

export interface UserTagStatistics {
  total_tags: number
  total_tagged_users: number
  tag_distribution: TagDistribution[]
}

export interface TagDistribution {
  tag_id: string
  tag_name: string
  tag_color: string
  user_count: number
}

// API functions

/**
 * Get user tag list with pagination
 * GET /api/v1/operator/user-tags
 */
export function getUserTagList(params: UserTagFilter): Promise<UserTagListResponse> {
  return request.get(USER_TAG_BASE, { params })
}

/**
 * Get all user tags (for dropdowns)
 * GET /api/v1/operator/user-tags/all
 */
export function getAllUserTags(): Promise<UserTag[]> {
  return request.get(`${USER_TAG_BASE}/all`)
}

/**
 * Get user tag by ID
 * GET /api/v1/operator/user-tags/:id
 */
export function getUserTag(id: string): Promise<UserTag> {
  return request.get(`${USER_TAG_BASE}/${id}`)
}

/**
 * Create a new user tag
 * POST /api/v1/operator/user-tags
 */
export function createUserTag(data: CreateUserTagRequest): Promise<UserTag> {
  return request.post(USER_TAG_BASE, data)
}

/**
 * Update a user tag
 * PUT /api/v1/operator/user-tags/:id
 */
export function updateUserTag(id: string, data: UpdateUserTagRequest): Promise<UserTag> {
  return request.put(`${USER_TAG_BASE}/${id}`, data)
}

/**
 * Delete a user tag
 * DELETE /api/v1/operator/user-tags/:id
 */
export function deleteUserTag(id: string): Promise<void> {
  return request.delete(`${USER_TAG_BASE}/${id}`)
}

/**
 * Get user tag statistics
 * GET /api/v1/operator/user-tags/statistics
 */
export function getUserTagStatistics(): Promise<UserTagStatistics> {
  return request.get(`${USER_TAG_BASE}/statistics`)
}

/**
 * Add tags to a member
 * POST /api/v1/operator/user-tags/member
 */
export function addMemberTags(data: AddMemberTagRequest): Promise<void> {
  return request.post(`${USER_TAG_BASE}/member`, data)
}

/**
 * Batch add tags to multiple members
 * POST /api/v1/operator/user-tags/members/batch
 */
export function batchAddMemberTags(data: BatchAddMemberTagRequest): Promise<void> {
  return request.post(`${USER_TAG_BASE}/members/batch`, data)
}

/**
 * Remove a tag from a member
 * DELETE /api/v1/operator/user-tags/member
 */
export function removeMemberTag(data: RemoveMemberTagRequest): Promise<void> {
  return request.delete(`${USER_TAG_BASE}/member`, { data })
}

/**
 * List members by tag
 * GET /api/v1/operator/user-tags/:id/members
 */
export function getMembersByTag(tagId: string, params?: { page?: number; per_page?: number }): Promise<MembersByTagResponse> {
  return request.get(`${USER_TAG_BASE}/${tagId}/members`, { params })
}

// Color presets for tags
export const TAG_COLOR_PRESETS = [
  '#409EFF', // Primary blue
  '#67C23A', // Success green
  '#E6A23C', // Warning orange
  '#F56C6C', // Danger red
  '#909399', // Info gray
  '#9B59B6', // Purple
  '#1ABC9C', // Teal
  '#E91E63', // Pink
  '#3498DB', // Light blue
  '#2ECC71', // Emerald
  '#F39C12', // Yellow
  '#E74C3C', // Coral
]
