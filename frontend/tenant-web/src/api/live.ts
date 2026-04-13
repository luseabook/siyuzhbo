import request from './request'

// Types
export type LiveRoomStatus = 'pending' | 'live' | 'pushing' | 'ended'
export type LiveRoomType = 'video' | 'playback'
export type LiveRoomDisplayMode = 'horizontal' | 'vertical'
export type LiveRoomViewMode = 'free' | 'password' | 'whitelist'

export interface LiveRoomFeatures {
  enable_emoji: boolean
  enable_enter_message: boolean
  enable_order_message: boolean
  enable_share: boolean
  enable_like: boolean
  enable_co_host: boolean
  show_order_avatar: boolean
  show_order_nickname: boolean
  show_order_quantity: boolean
  enable_marquee: boolean
  enable_sign_in: boolean
  enable_anti_idle: boolean
}

export interface LiveRoomMarquee {
  content: string
  speed: number
  position: string
  color: string
}

export interface LiveRoomSignIn {
  start_time?: string
  end_time?: string
  reward_type?: string
  reward_value?: number
}

export interface LiveRoomExternalProduct {
  url: string
  title: string
  image?: string
  price?: string
}

export interface LiveRoom {
  id: string
  name: string
  cover?: string
  background?: string
  icon?: string
  description?: string
  type: LiveRoomType
  display_mode: LiveRoomDisplayMode
  view_mode: LiveRoomViewMode
  status: LiveRoomStatus
  scheduled_at?: string
  started_at?: string
  ended_at?: string
  view_count: number
  like_count: number
  sales_amount: number
  order_count: number
  enable_playback: boolean
  is_visible: boolean
  use_rts: boolean  // 是否使用 RTS 超低延迟播放
  anchor_id?: string
  anchor_name?: string
  features?: LiveRoomFeatures
  marquee?: LiveRoomMarquee
  sign_in?: LiveRoomSignIn
  sensitive_words?: string[]
  url_scheme?: string
  short_link?: string
  external_product?: LiveRoomExternalProduct | null
  created_at: string
  updated_at: string
}

export interface CreateRoomRequest {
  name: string
  cover?: string
  background?: string
  icon?: string
  description?: string
  type: LiveRoomType
  display_mode: LiveRoomDisplayMode
  view_mode: LiveRoomViewMode
  password?: string
  scheduled_at?: string
  enable_playback?: boolean
  anchor_id?: string
  features?: LiveRoomFeatures
  marquee?: LiveRoomMarquee
  sign_in?: LiveRoomSignIn
  sensitive_words?: string[]
}

export interface UpdateRoomRequest {
  name?: string
  cover?: string
  background?: string
  icon?: string
  description?: string
  display_mode?: LiveRoomDisplayMode
  view_mode?: LiveRoomViewMode
  password?: string
  scheduled_at?: string
  enable_playback?: boolean
  is_visible?: boolean
  anchor_id?: string
  features?: LiveRoomFeatures
  marquee?: LiveRoomMarquee
  sign_in?: LiveRoomSignIn
  sensitive_words?: string[]
}

export interface RoomFilter {
  name?: string
  status?: LiveRoomStatus
  type?: LiveRoomType
  page?: number
  per_page?: number
}

export interface RoomListResponse {
  total: number
  page: number
  per_page: number
  data: LiveRoom[]
}

// API functions
export function getLiveRooms(filter?: RoomFilter): Promise<RoomListResponse> {
  return request.get('/operator/rooms', { params: filter })
}

export function getLiveRoom(id: string): Promise<LiveRoom> {
  return request.get(`/operator/rooms/${id}`)
}

export function createLiveRoom(data: CreateRoomRequest): Promise<LiveRoom> {
  return request.post('/operator/rooms', data)
}

export function updateLiveRoom(id: string, data: UpdateRoomRequest): Promise<LiveRoom> {
  return request.put(`/operator/rooms/${id}`, data)
}

export function deleteLiveRoom(id: string): Promise<void> {
  return request.delete(`/operator/rooms/${id}`)
}

export function copyLiveRoom(id: string, data: { name: string; scheduled_at?: string }): Promise<LiveRoom> {
  return request.post(`/operator/rooms/${id}/copy`, data)
}

export function startLive(id: string): Promise<void> {
  return request.post(`/operator/rooms/${id}/start`)
}

export function endLive(id: string): Promise<void> {
  return request.post(`/operator/rooms/${id}/end`)
}

export function updateRoomFeatures(id: string, features: LiveRoomFeatures): Promise<void> {
  return request.put(`/operator/rooms/${id}/features`, { features })
}

export function updateRoomMarquee(id: string, marquee: LiveRoomMarquee): Promise<void> {
  return request.put(`/operator/rooms/${id}/marquee`, { marquee })
}

export function updateRoomSignIn(id: string, sign_in: LiveRoomSignIn): Promise<void> {
  return request.put(`/operator/rooms/${id}/sign-in`, { sign_in })
}

export function updateSensitiveWords(id: string, sensitive_words: string[]): Promise<void> {
  return request.put(`/operator/rooms/${id}/sensitive-words`, { sensitive_words })
}

export function setRoomVisibility(id: string, visible: boolean): Promise<void> {
  return request.post(`/operator/rooms/${id}/visibility`, { visible })
}

export function setRoomRts(id: string, use_rts: boolean): Promise<void> {
  return request.post(`/operator/rooms/${id}/rts`, { use_rts })
}

export function getRoomExternalProduct(id: string): Promise<LiveRoomExternalProduct> {
  return request.get(`/operator/rooms/${id}/external-product`)
}

export function updateRoomExternalProduct(id: string, data: LiveRoomExternalProduct): Promise<LiveRoomExternalProduct> {
  return request.put(`/operator/rooms/${id}/external-product`, data)
}

export function clearRoomExternalProduct(id: string): Promise<void> {
  return request.delete(`/operator/rooms/${id}/external-product`)
}

export interface URLSchemeInfo {
  scheme: string
  short_link: string
  short_code?: string
  room_id?: string
  expire_time?: string
}

export function generateURLScheme(id: string, shop_name?: string): Promise<URLSchemeInfo> {
  return request.post(`/operator/rooms/${id}/scheme`, null, { params: { shop_name } })
}

export function getURLScheme(id: string): Promise<URLSchemeInfo> {
  return request.get(`/operator/rooms/${id}/scheme`)
}

// Image upload (reuse from product API or create a common upload)
export function uploadImage(file: File): Promise<{ url: string }> {
  const formData = new FormData()
  formData.append('file', file)
  return request.post<{ code: number; data: { url: string } }>('/operator/upload/image', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }).then(res => res.data)
}

// Push Stream Types
export interface PushURLInfo {
  room_id: string
  push_url: string
  play_url: string
  stream_name: string
  expire_time: string
  expire_in: number
  created_at: string
}

export interface PushURLExpiryStatus {
  room_id: string
  has_url: boolean
  expire_time?: string
  time_remaining: number
  is_expired: boolean
  is_expiring_soon: boolean
}

export interface StreamMetrics {
  bitrate: number
  frame_rate: number
  resolution: string
  audio_rate: number
  latency: number
  packet_loss: number
  bandwidth: number
}

export interface StreamStatus {
  room_id: string
  is_streaming: boolean
  stream_name?: string
  start_time?: string
  duration?: number
  metrics?: StreamMetrics
  error?: string
  last_check: string
}

// Push Stream API functions
export function requestPushURL(roomId: string): Promise<PushURLInfo> {
  return request.post(`/operator/rooms/${roomId}/push-url`)
}

export function getPushURL(roomId: string): Promise<PushURLInfo> {
  return request.get(`/operator/rooms/${roomId}/push-url`)
}

export function refreshPushURL(roomId: string): Promise<PushURLInfo> {
  return request.post(`/operator/rooms/${roomId}/push-url/refresh`)
}

export function checkPushURLExpiry(roomId: string): Promise<PushURLExpiryStatus> {
  return request.get(`/operator/rooms/${roomId}/push-url/expiry`)
}

export function startStreamMonitoring(roomId: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/stream/monitor/start`)
}

export function stopStreamMonitoring(roomId: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/stream/monitor/stop`)
}

export function getStreamStatus(roomId: string): Promise<StreamStatus> {
  return request.get(`/operator/rooms/${roomId}/stream/status`)
}

// Room Product Types
export interface RoomProduct {
  id: string
  room_id: string
  product_id?: string
  product_type: 'internal' | 'external'
  product_name: string
  product_image: string
  product_price: number
  external_url?: string
  external_title?: string
  external_image?: string
  external_price?: string
  sort: number
  is_online: boolean
  is_explaining: boolean
  in_cart: boolean
  sales_count: number
  created_at: string
}

export interface RoomProductFilter {
  product_name?: string
  is_online?: boolean
  in_cart?: boolean
  page?: number
  per_page?: number
}

export interface RoomProductListResponse {
  total: number
  page: number
  per_page: number
  data: RoomProduct[]
}

export interface AddRoomProductRequest {
  product_id?: string
  product_type?: 'internal' | 'external'
  external_url?: string
  external_title?: string
  external_image?: string
  external_price?: string
  sort?: number
}

export interface BatchAddRoomProductsRequest {
  product_ids: string[]
}

export interface RoomProductSortUpdate {
  id: string
  sort: number
}

export interface UpdateRoomProductSortRequest {
  updates: RoomProductSortUpdate[]
}

export interface UpdateRoomProductStatusRequest {
  is_online?: boolean
  is_explaining?: boolean
}

// Room Product API functions

/**
 * Get room products list
 * GET /api/v1/operator/rooms/:id/products
 */
export function getRoomProducts(roomId: string, filter?: RoomProductFilter): Promise<RoomProductListResponse> {
  return request.get(`/operator/rooms/${roomId}/products`, { params: filter })
}

/**
 * Add product to room
 * POST /api/v1/operator/rooms/:id/products
 */
export function addRoomProduct(roomId: string, data: AddRoomProductRequest): Promise<RoomProduct> {
  return request.post(`/operator/rooms/${roomId}/products`, data)
}

/**
 * Batch add products to room
 * POST /api/v1/operator/rooms/:id/products/batch
 */
export function batchAddRoomProducts(roomId: string, data: BatchAddRoomProductsRequest): Promise<{ message: string; added: number }> {
  return request.post(`/operator/rooms/${roomId}/products/batch`, data)
}

/**
 * Remove product from room
 * DELETE /api/v1/operator/rooms/:id/products/:pid
 */
export function removeRoomProduct(roomId: string, productId: string): Promise<void> {
  return request.delete(`/operator/rooms/${roomId}/products/${productId}`)
}

/**
 * Update room products sort order
 * PUT /api/v1/operator/rooms/:id/products/sort
 */
export function updateRoomProductSort(roomId: string, data: UpdateRoomProductSortRequest): Promise<void> {
  return request.put(`/operator/rooms/${roomId}/products/sort`, data)
}

/**
 * Get currently explaining product
 * GET /api/v1/operator/rooms/:id/products/explaining
 */
export function getExplainingProduct(roomId: string): Promise<RoomProduct | null> {
  return request.get(`/operator/rooms/${roomId}/products/explaining`)
}

/**
 * Set product as explaining
 * POST /api/v1/operator/rooms/:id/products/:pid/explain
 */
export function setProductExplaining(roomId: string, productId: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/products/${productId}/explain`)
}

/**
 * Cancel product explaining
 * DELETE /api/v1/operator/rooms/:id/products/:pid/explain
 */
export function cancelProductExplaining(roomId: string, productId: string): Promise<void> {
  return request.delete(`/operator/rooms/${roomId}/products/${productId}/explain`)
}

/**
 * Update room product status
 * PUT /api/v1/operator/rooms/:id/products/:pid/status
 */
export function updateRoomProductStatus(roomId: string, productId: string, data: UpdateRoomProductStatusRequest): Promise<void> {
  return request.put(`/operator/rooms/${roomId}/products/${productId}/status`, data)
}

/**
 * Hide product from room
 * POST /api/v1/operator/rooms/:id/products/:pid/hide
 */
export function hideRoomProduct(roomId: string, productId: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/products/${productId}/hide`)
}

/**
 * Show product in room
 * POST /api/v1/operator/rooms/:id/products/:pid/show
 */
export function showRoomProduct(roomId: string, productId: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/products/${productId}/show`)
}

/**
 * Set product as sold out
 * POST /api/v1/operator/rooms/:id/products/:pid/sold-out
 */
export function setRoomProductSoldOut(roomId: string, productId: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/products/${productId}/sold-out`)
}

/**
 * Add product to cart (show in mini program shopping bag)
 * POST /api/v1/operator/rooms/:id/products/:pid/cart
 */
export function addRoomProductToCart(roomId: string, productId: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/products/${productId}/cart`)
}

/**
 * Remove product from cart (hide from mini program shopping bag)
 * DELETE /api/v1/operator/rooms/:id/products/:pid/cart
 */
export function removeRoomProductFromCart(roomId: string, productId: string): Promise<void> {
  return request.delete(`/operator/rooms/${roomId}/products/${productId}/cart`)
}

// Message Management Types
export interface DanmakuItem {
  id: string
  room_id: string
  member_id: string
  nickname: string
  avatar: string
  content: string
  is_official: boolean
  is_pinned: boolean
  created_at: string
}

export interface DanmakuFilter {
  keyword?: string
  member_id?: string
  page?: number
  per_page?: number
}

export interface DanmakuListResponse {
  total: number
  page: number
  per_page: number
  data: DanmakuItem[]
}

export interface MuteUserRequest {
  duration?: number  // Duration in minutes, 0 means permanent
  reason?: string
}

export interface MuteUserResponse {
  member_id: string
  nickname: string
  muted_at: string
  expires_at?: string
  reason?: string
}

export interface ExportDanmakuRequest {
  start_time?: string
  end_time?: string
  format?: 'csv' | 'excel'
}

export interface ExportDanmakuResponse {
  file_name: string
  file_url: string
  total: number
}

// Message Management API functions

/**
 * Get danmaku list for live screen
 * GET /api/v1/operator/screen/:roomId/danmaku
 */
export function getDanmakuList(roomId: string, filter?: DanmakuFilter): Promise<DanmakuListResponse> {
  return request.get(`/operator/screen/${roomId}/danmaku`, { params: filter })
}

/**
 * Delete a danmaku message
 * DELETE /api/v1/operator/screen/:roomId/danmaku/:danmakuId
 */
export function deleteDanmaku(roomId: string, danmakuId: string): Promise<void> {
  return request.delete(`/operator/screen/${roomId}/danmaku/${danmakuId}`)
}

// Screen User Types
export interface ScreenUser {
  id: string
  nickname: string
  avatar: string
  joined_at: string
  is_online: boolean
}

export interface ScreenUserFilter {
  status?: 'online' | 'offline' | 'muted' | 'banned'
  keyword?: string
  page?: number
  per_page?: number
}

export interface ScreenUserListResponse {
  total: number
  page: number
  per_page: number
  data: ScreenUser[]
}

/**
 * Get users list for live screen
 * GET /api/v1/operator/screen/:roomId/users
 */
export function getScreenUsers(roomId: string, filter?: ScreenUserFilter): Promise<ScreenUserListResponse> {
  return request.get(`/operator/screen/${roomId}/users`, { params: filter })
}

/**
 * Mute a user in the live room
 * POST /api/v1/operator/screen/:roomId/users/:memberId/mute
 */
export function muteUser(roomId: string, memberId: string, data?: MuteUserRequest): Promise<MuteUserResponse> {
  return request.post(`/operator/screen/${roomId}/users/${memberId}/mute`, data || {})
}

/**
 * Unmute a user in the live room
 * POST /api/v1/operator/screen/:roomId/users/:memberId/unmute
 */
export function unmuteUser(roomId: string, memberId: string): Promise<void> {
  return request.post(`/operator/screen/${roomId}/users/${memberId}/unmute`)
}

/**
 * Send message from live screen (operator)
 * POST /api/v1/operator/screen/:roomId/message
 */
export function sendScreenMessage(roomId: string, data: { content: string; message_type?: string; nickname?: string }): Promise<{ id: string; content: string; message_type: string; sent_at: string }> {
  return request.post(`/operator/screen/${roomId}/message`, data)
}

/**
 * Export danmaku messages
 * POST /api/v1/operator/screen/:roomId/danmaku/export
 */
export function exportDanmaku(roomId: string, data?: ExportDanmakuRequest): Promise<ExportDanmakuResponse> {
  return request.post(`/operator/screen/${roomId}/danmaku/export`, data || {})
}

// Robot Management Types
export interface Robot {
  id: string
  nickname: string
  avatar: string
  gender: 'male' | 'female' | 'unknown'
  content: string[]
  created_at: string
}

export interface RobotFilter {
  keyword?: string
  page?: number
  per_page?: number
}

export interface RobotListResponse {
  total: number
  page: number
  per_page: number
  data: Robot[]
}

export interface ScreenRobotItem {
  id: string
  robot_id: string
  nickname: string
  avatar: string
  content_count: number
  content: string[]
  auto_send: boolean
  interval: number
  is_active: boolean
}

export interface ScreenRobotListResponse {
  total: number
  data: ScreenRobotItem[]
}

export interface AddScreenRobotRequest {
  robot_id: string
  content?: string[]
  auto_send?: boolean
  interval?: number
}

export interface RobotControlRequest {
  robot_id: string
  action: 'send' | 'start_auto' | 'stop_auto'
  content?: string
}

export interface RobotControlResponse {
  robot_id: string
  action: string
  success: boolean
  message?: string
}

// Robot Library API functions

/**
 * Get robot library list
 * GET /api/v1/operator/robots
 */
export function getRobotList(filter?: RobotFilter): Promise<RobotListResponse> {
  return request.get('/operator/robots', { params: filter })
}

/**
 * Get all robots (for dropdowns)
 * GET /api/v1/operator/robots/all
 */
export function getAllRobots(): Promise<Robot[]> {
  return request.get('/operator/robots/all')
}

/**
 * Get robot by ID
 * GET /api/v1/operator/robots/:id
 */
export function getRobot(id: string): Promise<Robot> {
  return request.get(`/operator/robots/${id}`)
}

/**
 * Create a new robot
 * POST /api/v1/operator/robots
 */
export interface CreateRobotRequest {
  nickname: string
  avatar?: string
  gender?: 'male' | 'female' | 'unknown'
  content?: string[]
}

export function createRobot(data: CreateRobotRequest): Promise<Robot> {
  // Convert gender string to number for backend
  const payload = {
    ...data,
    gender: data.gender === 'male' ? 1 : data.gender === 'female' ? 2 : 0,
  }
  return request.post('/operator/robots', payload)
}

/**
 * Update a robot
 * PUT /api/v1/operator/robots/:id
 */
export interface UpdateRobotRequest {
  nickname?: string
  avatar?: string
  gender?: 'male' | 'female' | 'unknown'
  content?: string[]
}

export function updateRobot(id: string, data: UpdateRobotRequest): Promise<Robot> {
  // Convert gender string to number for backend
  const payload: Record<string, unknown> = { ...data }
  if (data.gender !== undefined) {
    payload.gender = data.gender === 'male' ? 1 : data.gender === 'female' ? 2 : 0
  }
  return request.put(`/operator/robots/${id}`, payload)
}

/**
 * Delete a robot
 * DELETE /api/v1/operator/robots/:id
 */
export function deleteRobot(id: string): Promise<void> {
  return request.delete(`/operator/robots/${id}`)
}

// Room Robot API functions (Live Screen)

/**
 * Get room robots list for live screen
 * GET /api/v1/operator/screen/:roomId/robots
 */
export function getScreenRobots(roomId: string): Promise<ScreenRobotListResponse> {
  return request.get(`/operator/screen/${roomId}/robots`)
}

/**
 * Add robot to room from live screen
 * POST /api/v1/operator/screen/:roomId/robots
 */
export function addScreenRobot(roomId: string, data: AddScreenRobotRequest): Promise<ScreenRobotItem> {
  return request.post(`/operator/screen/${roomId}/robots`, data)
}

/**
 * Remove robot from room
 * DELETE /api/v1/operator/screen/:roomId/robots/:robotId
 */
export function removeScreenRobot(roomId: string, robotId: string): Promise<void> {
  return request.delete(`/operator/screen/${roomId}/robots/${robotId}`)
}

/**
 * Control robot (send message, start/stop auto send)
 * POST /api/v1/operator/screen/:roomId/robot
 */
export function controlRobot(roomId: string, data: RobotControlRequest): Promise<RobotControlResponse> {
  return request.post(`/operator/screen/${roomId}/robot`, data)
}

/**
 * Update room robot settings
 * PUT /api/v1/operator/screen/:roomId/robots/:robotId
 */
export function updateScreenRobot(roomId: string, robotId: string, data: Partial<AddScreenRobotRequest>): Promise<ScreenRobotItem> {
  return request.put(`/operator/screen/${roomId}/robots/${robotId}`, data)
}


// Watch Reward Types
export type WatchRewardStatus = 'draft' | 'active' | 'paused' | 'ended'
export type WatchRewardType = 'cash' | 'points' | 'coupon'

export interface LevelReward {
  level: string
  amount: number
  count?: number
}

export interface WatchReward {
  id: string
  room_id: string
  name: string
  type: WatchRewardType
  status: WatchRewardStatus
  start_time: string
  end_time: string
  watch_duration: number
  auto_claim: boolean
  auto_claim_delay: number
  total_budget: number
  used_budget: number
  max_participants: number
  participants: number
  level_rewards: LevelReward[]
  coupon_id?: string
  created_at: string
  updated_at: string
}

export interface WatchRewardFilter {
  room_id?: string
  status?: WatchRewardStatus
  type?: WatchRewardType
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface WatchRewardListResponse {
  total: number
  page: number
  per_page: number
  data: WatchReward[]
}

export interface CreateWatchRewardRequest {
  room_id: string
  name: string
  type: WatchRewardType
  coupon_id?: string
  start_time: string
  end_time: string
  watch_duration: number
  auto_claim?: boolean
  auto_claim_delay?: number
  total_budget: number
  max_participants?: number
  level_rewards: LevelReward[]
}

export interface UpdateWatchRewardRequest {
  name?: string
  start_time?: string
  end_time?: string
  watch_duration?: number
  auto_claim?: boolean
  auto_claim_delay?: number
  total_budget?: number
  max_participants?: number
  level_rewards?: LevelReward[]
  status?: WatchRewardStatus
}

export interface WatchRewardRecord {
  id: string
  reward_id: string
  room_id: string
  member_id: string
  member_name?: string
  member_avatar?: string
  member_level?: string
  watch_duration: number
  amount: number
  status: string
  joined_at: string
  eligible_at?: string
  claimed_at?: string
  created_at: string
  updated_at: string
}

export interface WatchRewardRecordFilter {
  reward_id?: string
  room_id?: string
  member_id?: string
  status?: string
  page?: number
  per_page?: number
}

export interface WatchRewardRecordListResponse {
  total: number
  page: number
  per_page: number
  data: WatchRewardRecord[]
}

export interface WatchRewardStatistics {
  reward_id: string
  total_budget: number
  used_budget: number
  remaining_budget: number
  participants: number
  eligible_count: number
  claimed_count: number
  total_claimed: number
}

// Watch Reward API functions

/**
 * Get watch rewards list
 * GET /api/v1/operator/watch-rewards
 */
export function getWatchRewards(filter?: WatchRewardFilter): Promise<WatchRewardListResponse> {
  return request.get('/operator/watch-rewards', { params: filter })
}

/**
 * Get watch reward by ID
 * GET /api/v1/operator/watch-rewards/:id
 */
export function getWatchReward(id: string): Promise<WatchReward> {
  return request.get(`/operator/watch-rewards/${id}`)
}

/**
 * Create a new watch reward
 * POST /api/v1/operator/watch-rewards
 */
export function createWatchReward(data: CreateWatchRewardRequest): Promise<WatchReward> {
  return request.post('/operator/watch-rewards', data)
}

/**
 * Update a watch reward
 * PUT /api/v1/operator/watch-rewards/:id
 */
export function updateWatchReward(id: string, data: UpdateWatchRewardRequest): Promise<WatchReward> {
  return request.put(`/operator/watch-rewards/${id}`, data)
}

/**
 * Delete a watch reward
 * DELETE /api/v1/operator/watch-rewards/:id
 */
export function deleteWatchReward(id: string): Promise<void> {
  return request.delete(`/operator/watch-rewards/${id}`)
}

/**
 * Activate a watch reward
 * POST /api/v1/operator/watch-rewards/:id/activate
 */
export function activateWatchReward(id: string): Promise<WatchReward> {
  return request.post(`/operator/watch-rewards/${id}/activate`)
}

/**
 * Pause a watch reward
 * POST /api/v1/operator/watch-rewards/:id/pause
 */
export function pauseWatchReward(id: string): Promise<WatchReward> {
  return request.post(`/operator/watch-rewards/${id}/pause`)
}

/**
 * End a watch reward
 * POST /api/v1/operator/watch-rewards/:id/end
 */
export function endWatchReward(id: string): Promise<WatchReward> {
  return request.post(`/operator/watch-rewards/${id}/end`)
}

/**
 * Get watch reward statistics
 * GET /api/v1/operator/watch-rewards/:id/statistics
 */
export function getWatchRewardStatistics(id: string): Promise<WatchRewardStatistics> {
  return request.get(`/operator/watch-rewards/${id}/statistics`)
}

/**
 * Get watch reward records
 * GET /api/v1/operator/watch-rewards/:id/records
 */
export function getWatchRewardRecords(id: string, filter?: WatchRewardRecordFilter): Promise<WatchRewardRecordListResponse> {
  return request.get(`/operator/watch-rewards/${id}/records`, { params: filter })
}

/**
 * Get watch rewards for a room
 * GET /api/v1/operator/rooms/:id/watch-rewards
 */
export function getRoomWatchRewards(roomId: string): Promise<WatchReward[]> {
  return request.get(`/operator/rooms/${roomId}/watch-rewards`)
}


// Playback Management Types
export type PlaybackStatus = 'processing' | 'ready' | 'failed' | 'deleted'
export type PlaybackVisibility = 'public' | 'hidden' | 'whitelist'

export interface Playback {
  id: string
  room_id: string
  room_name?: string
  title: string
  cover?: string
  description?: string
  video_url?: string
  duration: number
  file_size?: number
  status: PlaybackStatus
  visibility: PlaybackVisibility
  view_count: number
  live_start_at?: string
  live_end_at?: string
  error_message?: string
  created_at: string
  updated_at: string
}

export interface PlaybackFilter {
  room_id?: string
  status?: PlaybackStatus
  visibility?: PlaybackVisibility
  start_date?: string
  end_date?: string
  keyword?: string
  page?: number
  per_page?: number
}

export interface PlaybackListResponse {
  total: number
  page: number
  per_page: number
  data: Playback[]
}

export interface UpdatePlaybackRequest {
  title?: string
  cover?: string
  description?: string
  visibility?: PlaybackVisibility
}

export interface PlaybackStatistics {
  total_count: number
  ready_count: number
  processing_count: number
  failed_count: number
  total_views: number
  total_duration: number
}


// Playback Management API functions

/**
 * Get playbacks list
 * GET /api/v1/operator/playbacks
 */
export function getPlaybacks(filter?: PlaybackFilter): Promise<PlaybackListResponse> {
  return request.get('/operator/playbacks', { params: filter })
}

/**
 * Get playback by ID
 * GET /api/v1/operator/playbacks/:id
 */
export function getPlayback(id: string): Promise<Playback> {
  return request.get(`/operator/playbacks/${id}`)
}

/**
 * Update a playback
 * PUT /api/v1/operator/playbacks/:id
 */
export function updatePlayback(id: string, data: UpdatePlaybackRequest): Promise<Playback> {
  return request.put(`/operator/playbacks/${id}`, data)
}

/**
 * Delete a playback
 * DELETE /api/v1/operator/playbacks/:id
 */
export function deletePlayback(id: string): Promise<void> {
  return request.delete(`/operator/playbacks/${id}`)
}

/**
 * Set playback visibility
 * POST /api/v1/operator/playbacks/:id/visibility
 */
export function setPlaybackVisibility(id: string, visibility: PlaybackVisibility): Promise<Playback> {
  return request.post(`/operator/playbacks/${id}/visibility`, { visibility })
}

/**
 * Get playback statistics
 * GET /api/v1/operator/playbacks/statistics
 */
export function getPlaybackStatistics(): Promise<PlaybackStatistics> {
  return request.get('/operator/playbacks/statistics')
}

/**
 * Get playback for a room
 * GET /api/v1/operator/rooms/:id/playback
 */
export function getRoomPlayback(roomId: string): Promise<Playback | null> {
  return request.get(`/operator/rooms/${roomId}/playback`)
}


// Anchor Management Types
export type AnchorStatus = 'active' | 'disabled'

export interface Anchor {
  id: string
  name: string
  avatar: string
  phone: string
  description: string
  status: AnchorStatus
  live_count: number
  total_views: number
  created_at: string
  updated_at: string
}

export interface AnchorFilter {
  keyword?: string
  page?: number
  page_size?: number
}

export interface AnchorListResponse {
  list: Anchor[]
  total: number
}

export interface CreateAnchorRequest {
  name: string
  avatar?: string
  phone?: string
  description?: string
}

export interface UpdateAnchorRequest {
  name?: string
  avatar?: string
  phone?: string
  description?: string
  status?: AnchorStatus
}

export interface AnchorLiveRoom {
  id: string
  name: string
  status: string
  view_count: number
  created_at: string
}

// Anchor Management API functions

/**
 * Get anchors list with pagination
 * GET /api/v1/operator/anchors
 */
export function getAnchorList(filter?: AnchorFilter): Promise<AnchorListResponse> {
  return request.get('/operator/anchors', { params: filter }).then(res => res.data)
}

/**
 * Get all active anchors (for dropdowns)
 * GET /api/v1/operator/anchors/all
 */
export function getAllAnchors(): Promise<Anchor[]> {
  return request.get('/operator/anchors/all').then(res => res.data)
}

/**
 * Get anchor by ID
 * GET /api/v1/operator/anchors/:id
 */
export function getAnchor(id: string): Promise<Anchor> {
  return request.get(`/operator/anchors/${id}`).then(res => res.data)
}

/**
 * Create a new anchor
 * POST /api/v1/operator/anchors
 */
export function createAnchor(data: CreateAnchorRequest): Promise<Anchor> {
  return request.post('/operator/anchors', data).then(res => res.data)
}

/**
 * Update an anchor
 * PUT /api/v1/operator/anchors/:id
 */
export function updateAnchor(id: string, data: UpdateAnchorRequest): Promise<void> {
  return request.put(`/operator/anchors/${id}`, data)
}

/**
 * Delete an anchor
 * DELETE /api/v1/operator/anchors/:id
 */
export function deleteAnchor(id: string): Promise<void> {
  return request.delete(`/operator/anchors/${id}`)
}

/**
 * Get anchor's live rooms
 * GET /api/v1/operator/anchors/:id/live-rooms
 */
export function getAnchorLiveRooms(id: string): Promise<AnchorLiveRoom[]> {
  return request.get(`/operator/anchors/${id}/live-rooms`).then(res => res.data)
}


// Live Statistics Types
export interface DailyStatistic {
  date: string
  value: number
  count: number
}

export interface LiveOverviewStatistics {
  total_rooms: number
  total_views: number
  total_likes: number
  today_rooms: number
  today_views: number
  avg_view_duration: number
  trend: DailyStatistic[]
}

export interface RoomStatisticsFilter {
  room_id?: string
  start_date?: string
  end_date?: string
  days?: number
}

export interface RoomDetailStatistics {
  room_id: string
  room_name: string
  room_cover?: string
  status: string
  view_count: number
  peak_online: number
  like_count: number
  share_count: number
  danmaku_count: number
  sales_amount: number
  order_count: number
  duration: number
  started_at?: string
  ended_at?: string
  product_sales: ProductSalesStats[]
  region_stats: RegionDistribution[]
  device_stats: DeviceDistribution[]
  interaction_trend: InteractionTrendItem[]
}

export interface ProductSalesStats {
  product_id: string
  product_name: string
  product_image: string
  sales_count: number
  sales_amount: number
  percentage: number
}

export interface RegionDistribution {
  province: string
  city?: string
  count: number
  percentage: number
}

export interface DeviceDistribution {
  device_type: string
  count: number
  percentage: number
}

export interface InteractionTrendItem {
  time: string
  online_count: number
  danmaku_count: number
  like_count: number
}

// Live Statistics API functions

/**
 * Get live overview statistics
 * GET /api/v1/operator/statistics/live
 */
export function getLiveStatistics(days?: number): Promise<LiveOverviewStatistics> {
  return request.get('/operator/statistics/live', { params: { days } })
}

/**
 * Get room detail statistics
 * GET /api/v1/operator/screen/:roomId/statistics
 */
export function getRoomStatistics(roomId: string): Promise<RoomDetailStatistics> {
  return request.get(`/operator/screen/${roomId}/statistics`)
}

/**
 * Get all rooms for statistics filter
 * GET /api/v1/operator/rooms (reuse existing)
 */
export function getRoomsForStatistics(): Promise<RoomListResponse> {
  return request.get('/operator/rooms', { params: { per_page: 100 } })
}


// Watch Reward Red Packet Config Types
export interface WatchRewardRedPacketLevelConfig {
  level_id: string
  level_name: string
  amount: number
  enabled: boolean
}

export interface WatchRewardRedPacketConfig {
  room_id: string
  enabled: boolean
  auto_claim_enabled: boolean
  auto_claim_time?: string
  level_configs: WatchRewardRedPacketLevelConfig[]
  created_at?: string
  updated_at?: string
}

export interface UpdateWatchRewardRedPacketConfigRequest {
  enabled?: boolean
  auto_claim_enabled?: boolean
  auto_claim_time?: string
  level_configs?: WatchRewardRedPacketLevelConfig[]
}

// Watch Reward Red Packet Config API functions

/**
 * Get watch reward red packet config for a room
 * GET /api/v1/operator/rooms/:roomId/watch-reward-red-packets
 */
export function getWatchRewardRedPacketConfig(roomId: string): Promise<WatchRewardRedPacketConfig> {
  return request.get(`/operator/rooms/${roomId}/watch-reward-red-packets`)
}

/**
 * Update watch reward red packet config for a room
 * PUT /api/v1/operator/rooms/:roomId/watch-reward-red-packets
 */
export function updateWatchRewardRedPacketConfig(
  roomId: string,
  data: UpdateWatchRewardRedPacketConfigRequest
): Promise<WatchRewardRedPacketConfig> {
  return request.put(`/operator/rooms/${roomId}/watch-reward-red-packets`, data)
}

/**
 * Trigger auto claim for watch reward red packets
 * POST /api/v1/operator/rooms/:roomId/watch-reward-red-packets/trigger
 */
export function triggerWatchRewardRedPacketAutoClaim(roomId: string): Promise<{ message: string; triggered: number }> {
  return request.post(`/operator/rooms/${roomId}/watch-reward-red-packets/trigger`)
}

// Member Level Types (for dropdown)
export interface MemberLevel {
  id: string
  name: string
  sort_order: number
}

/**
 * Get member levels for dropdown
 * GET /api/v1/operator/member-levels
 */
export function getMemberLevels(): Promise<MemberLevel[]> {
  return request.get('/operator/member-levels')
}


// Push URL Log Types
export type TrafficSyncStatus = 0 | 1 | 2 | 3  // 0-待同步 1-同步中 2-已同步 3-同步失败

export interface PushURLLog {
  id: string
  tenant_id: string
  room_id: string
  room_name: string
  push_url: string
  stream_name: string
  expire_time: string
  used_at?: string
  status: 'generated' | 'used' | 'expired' | 'invalidated'
  created_at: string
  // Traffic fields (Requirements 5.1, 9.1)
  push_traffic_bytes?: number      // 推流流量(字节)
  play_traffic_bytes?: number      // 播放流量(字节)
  rtmp_traffic_bytes?: number      // RTMP协议流量(字节)
  flv_traffic_bytes?: number       // FLV协议流量(字节)
  hls_traffic_bytes?: number       // HLS协议流量(字节)
  traffic_sync_status?: TrafficSyncStatus  // 同步状态
  traffic_synced_at?: string       // 同步时间
}

export interface PushURLLogFilter {
  room_id?: string
  status?: string
  start_time?: string
  end_time?: string
  page?: number
  per_page?: number
}

export interface PushURLLogListResponse {
  total: number
  page: number
  per_page: number
  data: PushURLLog[]
}

export interface PushURLLogStats {
  total: number
  generated: number
  used: number
  expired: number
  invalidated: number
}

// Push URL Log API functions

/**
 * Get push URL logs list
 * GET /api/v1/operator/live/push-url-logs
 */
export function getPushURLLogs(filter?: PushURLLogFilter): Promise<PushURLLogListResponse> {
  return request.get('/operator/live/push-url-logs', { params: filter })
}

/**
 * Get push URL log statistics
 * GET /api/v1/operator/live/push-url-logs/stats
 */
export function getPushURLLogStats(): Promise<PushURLLogStats> {
  return request.get('/operator/live/push-url-logs/stats')
}


// Screen Product Explain API (with hot_sales support)

/**
 * Set product as explaining from screen (with hot_sales)
 * POST /api/v1/operator/screen/:roomId/products/:productId/explain
 */
export function setScreenProductExplaining(roomId: string, productId: string, hotSales?: string): Promise<void> {
  return request.post(`/operator/screen/${roomId}/products/${productId}/explain`, { hot_sales: hotSales || '' })
}


// Global Mute/Ban Types (Requirements 8.1, 9.1)
export type MuteDurationType = '10min' | '30min' | '1hour' | '24hour' | 'permanent'

export interface GlobalMuteUserRequest {
  duration_type?: MuteDurationType  // 禁言时效，默认永久
  reason?: string
}

export interface GlobalMuteRecord {
  id: string
  tenant_id: string
  member_id: string
  nickname: string
  avatar: string
  duration_type: MuteDurationType
  muted_at: string
  expires_at?: string
  reason?: string
  operator_id: string
  created_at: string
  updated_at: string
}

export interface GlobalMuteUserResponse {
  message: string
  mute_record: GlobalMuteRecord
  remaining_seconds: number
}

export interface GlobalMuteListResponse {
  total: number
  page: number
  per_page: number
  data: GlobalMuteRecord[]
}

export interface GlobalBanUserRequest {
  reason?: string
}

export interface GlobalBanRecord {
  id: string
  tenant_id: string
  member_id: string
  nickname: string
  avatar: string
  banned_at: string
  reason?: string
  operator_id: string
  created_at: string
  updated_at: string
}

export interface GlobalBanUserResponse {
  message: string
  ban_record: GlobalBanRecord
}

export interface GlobalBanListResponse {
  total: number
  page: number
  per_page: number
  data: GlobalBanRecord[]
}

// Global Mute/Ban API functions

/**
 * Global mute a user (across all live rooms)
 * POST /api/v1/operator/screen/:roomId/users/:memberId/global-mute
 * Requirements 8.1, 8.2: Global mute with duration options
 */
export function globalMuteUser(roomId: string, memberId: string, data?: GlobalMuteUserRequest): Promise<GlobalMuteUserResponse> {
  return request.post(`/operator/screen/${roomId}/users/${memberId}/global-mute`, data || {})
}

/**
 * Remove global mute from a user
 * DELETE /api/v1/operator/screen/:roomId/users/:memberId/global-mute
 * Requirements 8.8: Unmute user
 */
export function globalUnmuteUser(roomId: string, memberId: string): Promise<void> {
  return request.delete(`/operator/screen/${roomId}/users/${memberId}/global-mute`)
}

/**
 * List all globally muted users
 * GET /api/v1/operator/screen/:roomId/global-muted-users
 * Requirements 8.7: Display muted user list
 */
export function listGlobalMutedUsers(roomId: string, page?: number, perPage?: number): Promise<GlobalMuteListResponse> {
  return request.get(`/operator/screen/${roomId}/global-muted-users`, { params: { page, per_page: perPage } })
}

/**
 * Global ban a user (across all live rooms)
 * POST /api/v1/operator/screen/:roomId/users/:memberId/global-ban
 * Requirements 9.1, 9.2: Global ban and kick from all rooms
 */
export function globalBanUser(roomId: string, memberId: string, data?: GlobalBanUserRequest): Promise<GlobalBanUserResponse> {
  return request.post(`/operator/screen/${roomId}/users/${memberId}/global-ban`, data || {})
}

/**
 * Remove global ban from a user
 * DELETE /api/v1/operator/screen/:roomId/users/:memberId/global-ban
 * Requirements 9.5: Unban user
 */
export function globalUnbanUser(roomId: string, memberId: string): Promise<void> {
  return request.delete(`/operator/screen/${roomId}/users/${memberId}/global-ban`)
}

/**
 * List all globally banned users
 * GET /api/v1/operator/screen/:roomId/global-banned-users
 * Requirements 9.4: Display banned user list
 */
export function listGlobalBannedUsers(roomId: string, page?: number, perPage?: number): Promise<GlobalBanListResponse> {
  return request.get(`/operator/screen/${roomId}/global-banned-users`, { params: { page, per_page: perPage } })
}

/**
 * Get online count for a room
 * GET /api/v1/operator/screen/:roomId/online-count
 * Requirements 1.1, 1.2: Display real-time online count
 */
export function getOnlineCount(roomId: string): Promise<{ online_count: number; room_id: string }> {
  return request.get(`/operator/screen/${roomId}/online-count`)
}
