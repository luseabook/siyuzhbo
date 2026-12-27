/**
 * 数据模型类型定义
 * 
 * 包含所有业务实体的类型定义
 */

// ============ 商品相关 ============

/**
 * 商品状态
 */
export type ProductStatus = 'draft' | 'online' | 'offline' | 'deleted'

/**
 * 商品
 */
export interface Product {
  id: string
  name: string
  description?: string
  main_image?: string
  images?: string[]
  video?: string
  price: number
  original_price?: number
  stock: number
  sales: number
  virtual_sales?: number
  status: ProductStatus
  category_id?: string
  category_name?: string
  brand_id?: string
  brand_name?: string
  is_virtual: boolean
  virtual_fields?: string[]
  limit_buy: number
  min_buy: number
  sort: number
  is_hot: boolean
  is_new: boolean
  is_best: boolean
  is_recommend: boolean
  show_stock: boolean
  freight_tpl_id?: string
  skus?: ProductSKU[]
  labels?: string[]
  created_at: string
  updated_at: string
}

/**
 * 商品SKU
 */
export interface ProductSKU {
  id: string
  product_id: string
  sku_code?: string
  spec_values?: Record<string, string>
  price: number
  stock: number
  created_at: string
}

/**
 * 商品分类
 */
export interface Category {
  id: string
  name: string
  icon?: string
  sort: number
  product_count?: number
}

/**
 * 品牌
 */
export interface Brand {
  id: string
  name: string
  logo?: string
  sort: number
  product_count?: number
}

/**
 * 商品标签
 */
export interface ProductLabel {
  id: string
  name: string
  color?: string
  sort: number
  product_count?: number
}

// ============ 订单相关 ============

/**
 * 订单状态
 */
export type OrderStatus = 'pending' | 'paid' | 'shipped' | 'completed' | 'cancelled' | 'refunding' | 'refunded'

/**
 * 订单来源
 */
export type OrderSource = 'live' | 'shop' | 'share'

/**
 * 订单商品项
 */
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

/**
 * 订单
 */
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
  pay_method?: string
  pay_transaction_id?: string
  paid_at?: string
  receiver_name: string
  receiver_phone: string
  receiver_address: string
  shipped_at?: string
  express_company?: string
  express_no?: string
  completed_at?: string
  source: OrderSource
  room_id?: string
  promoter_id?: string
  remark?: string
  seller_remark?: string
  items?: OrderItem[]
  created_at: string
  updated_at: string
}

/**
 * 订单状态日志
 */
export interface OrderStatusLog {
  id: string
  order_id: string
  from_status: OrderStatus
  to_status: OrderStatus
  operator?: string
  remark?: string
  created_at: string
}

// ============ 会员相关 ============

/**
 * 会员等级
 */
export type MemberLevel = 'normal' | 'silver' | 'gold' | 'platinum' | 'diamond'

/**
 * 会员状态
 */
export type MemberStatus = 'active' | 'removed'

/**
 * 会员
 */
export interface Member {
  id: string
  openid?: string
  unionid?: string
  nickname: string
  avatar?: string
  phone?: string
  real_name?: string
  gender?: number
  birthday?: string
  level: MemberLevel
  total_spent: number
  order_count: number
  points_balance?: number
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

/**
 * 收货地址
 */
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

// ============ 直播相关 ============

/**
 * 直播间状态
 */
export type LiveRoomStatus = 'pending' | 'live' | 'pushing' | 'ended'

/**
 * 直播间类型
 */
export type LiveRoomType = 'video' | 'playback'

/**
 * 直播间显示模式
 */
export type LiveRoomDisplayMode = 'horizontal' | 'vertical'

/**
 * 直播间观看模式
 */
export type LiveRoomViewMode = 'free' | 'password' | 'whitelist'

/**
 * 直播间功能配置
 */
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

/**
 * 跑马灯配置
 */
export interface LiveRoomMarquee {
  content: string
  speed: number
  position: string
  color: string
}

/**
 * 签到配置
 */
export interface LiveRoomSignIn {
  start_time?: string
  end_time?: string
  reward_type?: string
  reward_value?: number
}

/**
 * 直播间
 */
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
  anchor_id?: string
  anchor_name?: string
  features?: LiveRoomFeatures
  marquee?: LiveRoomMarquee
  sign_in?: LiveRoomSignIn
  sensitive_words?: string[]
  url_scheme?: string
  short_link?: string
  created_at: string
  updated_at: string
}

/**
 * 推流地址信息
 */
export interface PushURLInfo {
  room_id: string
  push_url: string
  play_url: string
  stream_name: string
  expire_time: string
  expire_in: number
  created_at: string
}

/**
 * 推流状态
 */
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

/**
 * 推流指标
 */
export interface StreamMetrics {
  bitrate: number
  frame_rate: number
  resolution: string
  audio_rate: number
  latency: number
  packet_loss: number
  bandwidth: number
}

/**
 * 直播商品
 */
export interface RoomProduct {
  id: string
  room_id: string
  product_id: string
  product_name: string
  product_image: string
  product_price: number
  sort: number
  is_online: boolean
  is_explaining: boolean
  sales_count: number
  created_at: string
}

/**
 * 弹幕消息
 */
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

/**
 * 机器人
 */
export interface Robot {
  id: string
  nickname: string
  avatar: string
  gender: 'male' | 'female' | 'unknown'
  content: string[]
  created_at: string
}

/**
 * 直播间机器人
 */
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

/**
 * 主播
 */
export interface Anchor {
  id: string
  name: string
  avatar: string
  phone: string
  description: string
  status: 'active' | 'disabled'
  live_count: number
  total_views: number
  created_at: string
  updated_at: string
}

/**
 * 录播状态
 */
export type PlaybackStatus = 'processing' | 'ready' | 'failed' | 'deleted'

/**
 * 录播可见性
 */
export type PlaybackVisibility = 'public' | 'hidden' | 'whitelist'

/**
 * 录播
 */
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

// ============ 红包相关 ============

/**
 * 红包类型
 */
export type RedPacketType = 'random' | 'fixed'

/**
 * 红包状态
 */
export type RedPacketStatus = 'pending' | 'sent' | 'finished' | 'expired'

/**
 * 红包
 */
export interface RedPacket {
  id: string
  tenant_id?: string
  name: string
  type: RedPacketType
  total_amount: number
  total_num: number
  remain_num: number
  remain_amount: number
  min_amount?: number
  max_amount?: number
  fixed_amount?: number
  expire_minutes: number
  status: RedPacketStatus
  room_id?: string
  room_name?: string
  sent_at?: string
  scheduled_at?: string
  created_at: string
  updated_at: string
}

/**
 * 红包领取记录
 */
export interface RedPacketRecord {
  id: string
  red_packet_id: string
  red_packet_name: string
  user_id: string
  user_name: string
  user_avatar?: string
  amount: number
  room_id: string
  room_name?: string
  claimed_at: string
  created_at: string
}

// ============ 观看奖励相关 ============

/**
 * 观看奖励状态
 */
export type WatchRewardStatus = 'draft' | 'active' | 'paused' | 'ended'

/**
 * 观看奖励类型
 */
export type WatchRewardType = 'cash' | 'points' | 'coupon'

/**
 * 等级奖励配置
 */
export interface LevelReward {
  level: string
  amount: number
  count?: number
}

/**
 * 观看奖励
 */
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
  created_at: string
  updated_at: string
}

// ============ 分销相关 ============

/**
 * 分销模式
 */
export type DistributionMode = 'one_level' | 'two_level'

/**
 * 绑定规则
 */
export type BindingRule = 'first_order' | 'first_click'

/**
 * 推广员状态
 */
export type PromoterStatus = 'pending' | 'active' | 'disabled'

/**
 * 分销配置
 */
export interface DistributionConfig {
  id: string
  tenant_id: string
  enabled: boolean
  mode: DistributionMode
  self_purchase: boolean
  binding_rule: BindingRule
  need_audit: boolean
  poster_image?: string
  qrcode_position?: { x: number; y: number }
  created_at: string
  updated_at: string
}

/**
 * 推广员
 */
export interface Promoter {
  id: string
  member_id: string
  member_name?: string
  member_phone?: string
  member_avatar?: string
  name: string
  phone: string
  level: string
  level_name?: string
  parent_id?: string
  parent_name?: string
  total_commission: number
  pending_commission: number
  withdrawn_commission: number
  available_commission: number
  customer_count: number
  sub_promoter_count: number
  total_sales: number
  order_count: number
  status: PromoterStatus
  audit_remark?: string
  disable_reason?: string
  created_at: string
  updated_at: string
}

/**
 * 推广员等级
 */
export interface PromoterLevel {
  id: string
  name: string
  icon?: string
  sort_order: number
  commission_rate_1: number
  commission_rate_2: number
  upgrade_type: string
  upgrade_sales: number
  upgrade_orders: number
  upgrade_sub_count: number
  promoter_count: number
  created_at: string
  updated_at: string
}

/**
 * 佣金状态
 */
export type CommissionStatus = 'pending' | 'settled' | 'withdrawn' | 'rollback'

/**
 * 佣金记录
 */
export interface Commission {
  id: string
  order_id: string
  order_no: string
  promoter_id: string
  promoter_name: string
  level: number
  amount: number
  status: CommissionStatus
  created_at: string
}

// ============ 优惠券相关 ============

/**
 * 优惠券类型
 */
export type CouponType = 'full_reduce' | 'discount' | 'product'

/**
 * 优惠券状态
 */
export type CouponStatus = 'draft' | 'active' | 'paused' | 'expired' | 'finished'

/**
 * 优惠券适用范围
 */
export type CouponScope = 'all' | 'category' | 'product'

/**
 * 优惠券领取方式
 */
export type CouponReceiveType = 'manual' | 'auto' | 'admin'

/**
 * 优惠券
 */
export interface Coupon {
  id: string
  name: string
  type: CouponType
  type_name: string
  value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  total: number
  remain: number
  per_limit: number
  scope: CouponScope
  scope_name: string
  scope_ids: string
  receive_type: CouponReceiveType
  status: CouponStatus
  status_name: string
  receive_count: number
  use_count: number
  description: string
  created_at: string
  updated_at: string
}

/**
 * 用户优惠券状态
 */
export type UserCouponStatus = 'unused' | 'used' | 'expired'

/**
 * 用户优惠券
 */
export interface UserCoupon {
  id: string
  coupon_id: string
  user_id: string
  user_name: string
  coupon_name: string
  coupon_type: CouponType
  type_name: string
  coupon_value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  status: UserCouponStatus
  status_name: string
  order_id?: string
  order_no?: string
  used_at?: string
  source: string
  source_name: string
  received_at: string
  created_at: string
}

// ============ 促销活动相关 ============

/**
 * 促销活动状态
 */
export type PromotionStatus = 'draft' | 'pending' | 'active' | 'paused' | 'ended'

/**
 * 促销活动类型
 */
export type PromotionType = 'full_reduce' | 'full_discount' | 'full_gift'

/**
 * 促销规则
 */
export interface PromotionRule {
  id: string
  promotion_id: string
  condition_type: string
  condition_value: number
  benefit_type: string
  benefit_value: number
  gift_product_id?: string
  gift_product_name?: string
}

/**
 * 促销活动
 */
export interface Promotion {
  id: string
  name: string
  type: PromotionType
  status: PromotionStatus
  start_time: string
  end_time: string
  scope: string
  scope_ids?: string[]
  rules: PromotionRule[]
  description?: string
  created_at: string
  updated_at: string
}

// ============ 秒杀活动相关 ============

/**
 * 秒杀活动状态
 */
export type SeckillStatus = 'draft' | 'pending' | 'active' | 'paused' | 'ended'

/**
 * 秒杀活动
 */
export interface Seckill {
  id: string
  title: string
  product_id: string
  product_name: string
  product_image: string
  original_price: number
  seckill_price: number
  stock: number
  sold_count: number
  limit_per_user: number
  start_time: string
  end_time: string
  status: SeckillStatus
  created_at: string
  updated_at: string
}

// ============ 拼团活动相关 ============

/**
 * 拼团活动状态
 */
export type CombinationStatus = 'draft' | 'pending' | 'active' | 'paused' | 'ended'

/**
 * 拼团组状态
 */
export type CombinationGroupStatus = 'pending' | 'success' | 'failed' | 'cancelled'

/**
 * 拼团活动
 */
export interface Combination {
  id: string
  title: string
  product_id: string
  product_name: string
  product_image: string
  original_price: number
  combination_price: number
  people_num: number
  stock: number
  sold_count: number
  effective_hours: number
  start_time: string
  end_time: string
  status: CombinationStatus
  created_at: string
  updated_at: string
}

/**
 * 拼团组
 */
export interface CombinationGroup {
  id: string
  combination_id: string
  leader_id: string
  leader_name: string
  people_num: number
  joined_num: number
  status: CombinationGroupStatus
  expire_time: string
  created_at: string
}

// ============ 售后相关 ============

/**
 * 售后状态
 */
export type AfterSaleStatus = 'pending' | 'processing' | 'wait_return' | 'returned' | 'completed' | 'rejected' | 'cancelled'

/**
 * 售后类型
 */
export type AfterSaleType = 'refund' | 'return' | 'exchange'

/**
 * 售后申请
 */
export interface AfterSale {
  id: string
  after_sale_no: string
  order_id: string
  order_no: string
  member_id: string
  member_name: string
  type: AfterSaleType
  status: AfterSaleStatus
  reason: string
  description?: string
  images?: string[]
  refund_amount: number
  actual_refund_amount?: number
  express_company?: string
  express_no?: string
  audit_remark?: string
  created_at: string
  updated_at: string
}

// ============ 物流相关 ============

/**
 * 快递公司
 */
export interface ExpressCompany {
  id: string
  name: string
  code: string
  sort_order: number
  status: 'enabled' | 'disabled'
  created_at: string
}

/**
 * 运费模板
 */
export interface FreightTemplate {
  id: string
  name: string
  charge_type: 'piece' | 'weight'
  default_first_unit: number
  default_first_fee: number
  default_continue_unit: number
  default_continue_fee: number
  free_condition_type: 'none' | 'amount' | 'quantity'
  free_condition_value: number
  rules: FreightTemplateRule[]
  created_at: string
}

/**
 * 运费模板规则
 */
export interface FreightTemplateRule {
  id: string
  template_id: string
  regions: string[]
  first_unit: number
  first_fee: number
  continue_unit: number
  continue_fee: number
}

/**
 * 物流轨迹
 */
export interface LogisticsTrack {
  express_code: string
  express_name: string
  tracking_no: string
  status: 'pending' | 'transit' | 'delivered' | 'exception'
  traces: LogisticsTrace[]
  updated_at: string
}

/**
 * 物流轨迹节点
 */
export interface LogisticsTrace {
  time: string
  location: string
  description: string
}

// ============ 财务相关 ============

/**
 * 资金流水类型
 */
export type CapitalFlowType = 'order_income' | 'refund_expense' | 'commission_expense' | 'withdraw_expense'

/**
 * 资金流水
 */
export interface CapitalFlow {
  id: string
  type: CapitalFlowType
  amount: number
  balance: number
  related_id?: string
  related_no?: string
  remark?: string
  created_at: string
}

/**
 * 提现状态
 */
export type WithdrawStatus = 'pending' | 'approved' | 'rejected' | 'paid'

/**
 * 提现记录
 */
export interface Withdraw {
  id: string
  promoter_id: string
  promoter_name: string
  amount: number
  fee: number
  actual_amount: number
  status: WithdrawStatus
  bank_name?: string
  bank_account?: string
  bank_holder?: string
  audit_remark?: string
  paid_at?: string
  created_at: string
}

/**
 * 充值记录
 */
export interface RechargeRecord {
  id: string
  member_id: string
  member_name: string
  amount: number
  pay_method: string
  transaction_id?: string
  status: 'pending' | 'success' | 'failed'
  created_at: string
}

// ============ 内容管理相关 ============

/**
 * 文章分类
 */
export interface ArticleCategory {
  id: string
  name: string
  sort_order: number
  status: 'enabled' | 'disabled'
  created_at: string
}

/**
 * 文章
 */
export interface Article {
  id: string
  category_id: string
  category_name: string
  title: string
  cover?: string
  content: string
  sort_order: number
  view_count: number
  status: 'draft' | 'published' | 'offline'
  published_at?: string
  created_at: string
}

/**
 * 协议配置
 */
export interface AgreementConfig {
  user_agreement: string
  privacy_policy: string
  updated_at: string
}

// ============ 客服相关 ============

/**
 * 客服会话状态
 */
export type ServiceSessionStatus = 'waiting' | 'active' | 'closed'

/**
 * 客服会话
 */
export interface ServiceSession {
  id: string
  member_id: string
  member_name: string
  member_avatar?: string
  service_id?: string
  service_name?: string
  status: ServiceSessionStatus
  last_message?: string
  last_message_time?: string
  unread_count: number
  created_at: string
  updated_at: string
}

/**
 * 聊天消息类型
 */
export type ChatMessageType = 'text' | 'image' | 'product' | 'order' | 'system'

/**
 * 聊天消息
 */
export interface ChatMessage {
  id: string
  session_id: string
  sender_type: 'member' | 'service' | 'system'
  sender_id: string
  sender_name: string
  sender_avatar?: string
  type: ChatMessageType
  content: string
  extra?: Record<string, unknown>
  created_at: string
}

// ============ 用户反馈相关 ============

/**
 * 反馈状态
 */
export type FeedbackStatus = 'pending' | 'processing' | 'replied' | 'closed'

/**
 * 反馈类型
 */
export type FeedbackType = 'suggestion' | 'complaint' | 'question' | 'other'

/**
 * 用户反馈
 */
export interface Feedback {
  id: string
  member_id: string
  member_name: string
  member_phone?: string
  type: FeedbackType
  content: string
  images?: string[]
  status: FeedbackStatus
  reply?: string
  replied_at?: string
  created_at: string
}

// ============ 店铺装修相关 ============

/**
 * DIY页面
 */
export interface DiyPage {
  id: string
  name: string
  type: 'home' | 'custom'
  is_default: boolean
  is_published: boolean
  config: DiyPageConfig
  created_at: string
  updated_at: string
}

/**
 * DIY页面配置
 */
export interface DiyPageConfig {
  page_title?: string
  page_bg_color?: string
  components: DiyComponent[]
}

/**
 * DIY组件
 */
export interface DiyComponent {
  id: string
  type: string
  props: Record<string, unknown>
}

// ============ 功能开关相关 ============

/**
 * 功能开关配置
 */
export interface FeatureSwitchConfig {
  review_mode: boolean
  enable_live: boolean
  enable_commerce?: boolean
  enable_distribution: boolean
  enable_coupon: boolean
  enable_seckill: boolean
  enable_combination: boolean
  enable_points: boolean
  enable_recharge: boolean
}
