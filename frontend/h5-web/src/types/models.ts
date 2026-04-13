/**
 * H5/小程序端 - 数据模型类型定义
 */

// ============ 商品相关 ============

/**
 * 商品
 */
export interface Product {
  id: string
  name: string
  description?: string
  main_image: string
  images: string[]
  video?: string
  price: number
  original_price?: number
  stock: number
  sales: number
  is_hot: boolean
  is_new: boolean
  is_best: boolean
  category_id?: string
  category_name?: string
  brand_name?: string
  labels?: string[]
  skus?: ProductSKU[]
  specs?: ProductSpec[]
  detail_content?: string
  freight_tpl_id?: string
  limit_buy: number
  min_buy: number
}

/**
 * 商品SKU
 */
export interface ProductSKU {
  id: string
  spec_values: Record<string, string>
  price: number
  stock: number
  image?: string
}

/**
 * 商品规格
 */
export interface ProductSpec {
  name: string
  values: SpecValue[]
}

/**
 * 规格值
 */
export interface SpecValue {
  value: string
  image?: string
}

/**
 * 商品分类
 */
export interface Category {
  id: string
  name: string
  icon?: string
  children?: Category[]
}

// ============ 购物车相关 ============

/**
 * 购物车商品
 */
export interface CartItem {
  id: string
  product_id: string
  sku_id?: string
  product_name: string
  product_image: string
  sku_spec?: string
  price: number
  quantity: number
  stock: number
  selected: boolean
  is_valid: boolean
  invalid_reason?: string
}

// ============ 订单相关 ============

/**
 * 订单状态
 */
export type OrderStatus = 'pending' | 'paid' | 'shipped' | 'completed' | 'cancelled' | 'refunding' | 'refunded'

/**
 * 订单
 */
export interface Order {
  id: string
  order_no: string
  status: OrderStatus
  status_name: string
  total_amount: number
  freight_amount: number
  discount_amount: number
  paid_amount: number
  pay_method?: string
  paid_at?: string
  receiver_name: string
  receiver_phone: string
  receiver_address: string
  express_company?: string
  express_no?: string
  shipped_at?: string
  completed_at?: string
  remark?: string
  items: OrderItem[]
  created_at: string
}

/**
 * 订单商品项
 */
export interface OrderItem {
  id: string
  product_id: string
  product_name: string
  product_image: string
  sku_spec?: string
  price: number
  quantity: number
  total_amount: number
}

/**
 * 订单确认数据
 */
export interface OrderConfirmData {
  items: OrderConfirmItem[]
  address: Address | null
  available_coupons: AvailableCoupon[]
  selected_coupon?: AvailableCoupon
  freight: number
  discount: number
  total_amount: number
  pay_amount: number
  promotions?: PromotionInfo[]
}

/**
 * 订单确认商品项
 */
export interface OrderConfirmItem {
  product_id: string
  sku_id?: string
  product_name: string
  product_image: string
  sku_spec?: string
  price: number
  quantity: number
}

/**
 * 促销信息
 */
export interface PromotionInfo {
  id: string
  name: string
  type: string
  discount_amount: number
}

// ============ 地址相关 ============

/**
 * 收货地址
 */
export interface Address {
  id: string
  name: string
  phone: string
  province: string
  city: string
  district: string
  address: string
  full_address: string
  is_default: boolean
}

// ============ 优惠券相关 ============

/**
 * 优惠券
 */
export interface Coupon {
  id: string
  name: string
  type: 'full_reduce' | 'discount' | 'product'
  type_name: string
  value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  scope: string
  scope_name: string
  description?: string
}

/**
 * 用户优惠券
 */
export interface UserCoupon {
  id: string
  coupon_id: string
  name: string
  type: string
  type_name: string
  value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  status: 'unused' | 'used' | 'expired'
  status_name: string
}

/**
 * 可用优惠券
 */
export interface AvailableCoupon {
  id: string
  name: string
  type: string
  value: number
  min_price: number
  is_available: boolean
  unavailable_reason?: string
}

// ============ 直播相关 ============

/**
 * 直播间
 */
export interface LiveRoom {
  id: string
  name: string
  cover: string
  status: 'pending' | 'live' | 'ended'
  status_name: string
  scheduled_at?: string
  started_at?: string
  view_count: number
  like_count: number
  anchor_name?: string
  anchor_avatar?: string
}

/**
 * 直播商品
 */
export interface LiveProduct {
  id: string
  product_id?: string
  product_type?: 'internal' | 'external'
  product_name: string
  product_image: string
  price: number
  original_price?: number
  external_url?: string
  external_title?: string
  external_image?: string
  external_price?: string
  is_explaining: boolean
  sales_count: number
}

/**
 * 弹幕消息
 */
export interface DanmakuMessage {
  id: string
  user_id: string
  nickname: string
  avatar: string
  content: string
  is_official: boolean
  created_at: string
}

/**
 * 红包
 */
export interface RedPacket {
  id: string
  name: string
  type: 'random' | 'fixed'
  total_amount: number
  remain_num: number
  expire_time: string
}

/**
 * 红包领取结果
 */
export interface RedPacketClaimResult {
  success: boolean
  amount?: number
  message: string
}

// ============ 分销相关 ============

/**
 * 推广员信息
 */
export interface PromoterInfo {
  id: string
  level_name: string
  total_commission: number
  available_commission: number
  pending_commission: number
  withdrawn_commission: number
  team_count: number
  customer_count: number
}

/**
 * 佣金记录
 */
export interface CommissionRecord {
  id: string
  order_no: string
  order_amount: number
  commission_amount: number
  level: number
  level_name: string
  status: string
  status_name: string
  created_at: string
}

/**
 * 团队成员
 */
export interface TeamMember {
  id: string
  nickname: string
  avatar: string
  level: number
  level_name: string
  total_orders: number
  total_commission: number
  joined_at: string
}

/**
 * 提现记录
 */
export interface WithdrawRecord {
  id: string
  amount: number
  fee: number
  actual_amount: number
  status: string
  status_name: string
  bank_name?: string
  bank_account?: string
  created_at: string
}

// ============ 秒杀相关 ============

/**
 * 秒杀活动
 */
export interface SeckillActivity {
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
  status: 'pending' | 'active' | 'ended'
  status_name: string
}

// ============ 拼团相关 ============

/**
 * 拼团活动
 */
export interface CombinationActivity {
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
  status: 'pending' | 'active' | 'ended'
  status_name: string
}

/**
 * 拼团组
 */
export interface CombinationGroup {
  id: string
  combination_id: string
  leader_id: string
  leader_name: string
  leader_avatar: string
  people_num: number
  joined_num: number
  remain_num: number
  status: 'pending' | 'success' | 'failed'
  status_name: string
  expire_time: string
  members: CombinationMember[]
}

/**
 * 拼团成员
 */
export interface CombinationMember {
  id: string
  nickname: string
  avatar: string
  is_leader: boolean
  joined_at: string
}

// ============ 售后相关 ============

/**
 * 售后申请
 */
export interface AfterSale {
  id: string
  after_sale_no: string
  order_id: string
  order_no: string
  type: 'refund' | 'return' | 'exchange'
  type_name: string
  status: string
  status_name: string
  reason: string
  description?: string
  images?: string[]
  refund_amount: number
  actual_refund_amount?: number
  express_company?: string
  express_no?: string
  created_at: string
}

// ============ 内容相关 ============

/**
 * 文章
 */
export interface Article {
  id: string
  title: string
  cover?: string
  content: string
  view_count: number
  created_at: string
}

/**
 * 文章分类
 */
export interface ArticleCategory {
  id: string
  name: string
  article_count: number
}

// ============ 反馈相关 ============

/**
 * 用户反馈
 */
export interface Feedback {
  id: string
  type: string
  type_name: string
  content: string
  images?: string[]
  status: string
  status_name: string
  reply?: string
  replied_at?: string
  created_at: string
}

// ============ 客服相关 ============

/**
 * 客服会话
 */
export interface ServiceSession {
  id: string
  service_name?: string
  service_avatar?: string
  last_message?: string
  last_message_time?: string
  unread_count: number
}

/**
 * 聊天消息
 */
export interface ChatMessage {
  id: string
  sender_type: 'member' | 'service' | 'system'
  sender_name: string
  sender_avatar?: string
  type: 'text' | 'image' | 'product' | 'order'
  content: string
  extra?: Record<string, unknown>
  created_at: string
}

// ============ 店铺装修相关 ============

/**
 * 首页配置
 */
export interface HomeConfig {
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
  enable_distribution: boolean
  enable_coupon: boolean
  enable_seckill: boolean
  enable_combination: boolean
  enable_points: boolean
  enable_recharge: boolean
}
