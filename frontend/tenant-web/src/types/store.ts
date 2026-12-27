/**
 * Store状态类型定义
 * 
 * 包含所有Pinia Store的状态类型
 */

// ============ 用户Store ============

/**
 * 用户信息
 */
export interface UserInfo {
  id: string
  username: string
  tenantId: string
  role: string
  permissions: string[]
  avatar?: string
  nickname?: string
  phone?: string
  email?: string
}

/**
 * 用户Store状态
 */
export interface UserStoreState {
  token: string
  userInfo: UserInfo | null
  isLoggedIn: boolean
}

/**
 * 用户Store Actions
 */
export interface UserStoreActions {
  setToken: (token: string) => void
  setUserInfo: (info: UserInfo) => void
  logout: () => void
  initToken: () => void
}

// ============ 应用Store ============

/**
 * 应用Store状态
 */
export interface AppStoreState {
  sidebarCollapsed: boolean
  loading: boolean
  theme: 'light' | 'dark'
  locale: string
}

/**
 * 应用Store Actions
 */
export interface AppStoreActions {
  toggleSidebar: () => void
  setLoading: (value: boolean) => void
  setTheme: (theme: 'light' | 'dark') => void
  setLocale: (locale: string) => void
}

// ============ 直播Store ============

/**
 * 直播中控台实时数据
 */
export interface LiveScreenRealtimeData {
  online_count: number
  total_views: number
  like_count: number
  sales_amount: number
  order_count: number
  danmaku_count: number
}

/**
 * 直播Store状态
 */
export interface LiveStoreState {
  currentRoomId: string | null
  isConnected: boolean
  connectionState: 'disconnected' | 'connecting' | 'connected' | 'reconnecting'
  realtimeData: LiveScreenRealtimeData | null
  danmakuList: DanmakuMessage[]
  productList: RoomProductItem[]
  robotList: RoomRobotItem[]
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
 * 直播商品项
 */
export interface RoomProductItem {
  id: string
  product_id: string
  product_name: string
  product_image: string
  product_price: number
  sort: number
  is_online: boolean
  is_explaining: boolean
  sales_count: number
}

/**
 * 直播间机器人项
 */
export interface RoomRobotItem {
  id: string
  robot_id: string
  nickname: string
  avatar: string
  content: string[]
  auto_send: boolean
  interval: number
  is_active: boolean
}

// ============ 购物车Store ============

/**
 * 购物车商品项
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
}

/**
 * 购物车Store状态
 */
export interface CartStoreState {
  items: CartItem[]
  selectedIds: string[]
  totalCount: number
  totalAmount: number
}

/**
 * 购物车Store Actions
 */
export interface CartStoreActions {
  addItem: (item: Omit<CartItem, 'id' | 'selected'>) => void
  removeItem: (id: string) => void
  updateQuantity: (id: string, quantity: number) => void
  toggleSelect: (id: string) => void
  selectAll: () => void
  unselectAll: () => void
  clearCart: () => void
}

// ============ 订单Store ============

/**
 * 订单确认页数据
 */
export interface OrderConfirmData {
  items: OrderConfirmItem[]
  address: AddressInfo | null
  coupon: CouponInfo | null
  freight: number
  discount: number
  totalAmount: number
  payAmount: number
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
 * 地址信息
 */
export interface AddressInfo {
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

/**
 * 优惠券信息
 */
export interface CouponInfo {
  id: string
  name: string
  type: string
  value: number
  min_price: number
}

// ============ 分销Store ============

/**
 * 分销中心数据
 */
export interface DistributionCenterData {
  is_promoter: boolean
  promoter_status: string
  level_name: string
  total_commission: number
  available_commission: number
  pending_commission: number
  withdrawn_commission: number
  team_count: number
  customer_count: number
}

/**
 * 分销Store状态
 */
export interface DistributionStoreState {
  centerData: DistributionCenterData | null
  isLoading: boolean
}

// ============ 消息Store ============

/**
 * 消息通知
 */
export interface NotificationMessage {
  id: string
  type: 'system' | 'order' | 'promotion' | 'service'
  title: string
  content: string
  is_read: boolean
  created_at: string
}

/**
 * 消息Store状态
 */
export interface MessageStoreState {
  notifications: NotificationMessage[]
  unreadCount: number
}

// ============ 设置Store ============

/**
 * 店铺配置
 */
export interface ShopConfig {
  name: string
  logo: string
  description: string
  contact_phone: string
  service_time: string
  address: string
}

/**
 * 支付配置
 */
export interface PaymentConfig {
  wechat_enabled: boolean
  alipay_enabled: boolean
  balance_enabled: boolean
}

/**
 * 设置Store状态
 */
export interface SettingsStoreState {
  shopConfig: ShopConfig | null
  paymentConfig: PaymentConfig | null
  featureSwitch: FeatureSwitchConfig | null
}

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

// ============ 统计Store ============

/**
 * 仪表盘统计数据
 */
export interface DashboardStats {
  today_orders: number
  today_sales: number
  today_visitors: number
  today_new_members: number
  yesterday_orders: number
  yesterday_sales: number
  yesterday_visitors: number
  yesterday_new_members: number
  order_trend: TrendDataItem[]
  sales_trend: TrendDataItem[]
}

/**
 * 趋势数据项
 */
export interface TrendDataItem {
  date: string
  value: number
}

/**
 * 统计Store状态
 */
export interface StatisticsStoreState {
  dashboardStats: DashboardStats | null
  isLoading: boolean
  lastUpdated: string | null
}
