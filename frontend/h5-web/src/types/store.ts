/**
 * H5/小程序端 - Store状态类型定义
 */

// ============ 用户Store ============

/**
 * 用户信息
 */
export interface UserInfo {
  id: string
  nickname: string
  avatar: string
  phone?: string
  level: string
  level_name: string
  points_balance: number
  is_promoter: boolean
  promoter_status?: string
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
  updateUserInfo: (info: Partial<UserInfo>) => void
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
  is_valid: boolean
}

/**
 * 购物车Store状态
 */
export interface CartStoreState {
  items: CartItem[]
  isLoading: boolean
}

/**
 * 购物车Store Getters
 */
export interface CartStoreGetters {
  selectedItems: CartItem[]
  selectedCount: number
  totalAmount: number
  totalCount: number
  isAllSelected: boolean
}

/**
 * 购物车Store Actions
 */
export interface CartStoreActions {
  fetchCart: () => Promise<void>
  addItem: (productId: string, skuId?: string, quantity?: number) => Promise<void>
  updateQuantity: (id: string, quantity: number) => Promise<void>
  removeItem: (id: string) => Promise<void>
  toggleSelect: (id: string) => void
  selectAll: () => void
  unselectAll: () => void
  clearSelected: () => Promise<void>
}

// ============ 功能开关Store ============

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

/**
 * 功能开关Store状态
 */
export interface FeatureSwitchStoreState {
  config: FeatureSwitchConfig | null
  isLoaded: boolean
}

/**
 * 功能开关Store Actions
 */
export interface FeatureSwitchStoreActions {
  fetchConfig: () => Promise<void>
  isFeatureEnabled: (feature: keyof FeatureSwitchConfig) => boolean
}

// ============ 地址Store ============

/**
 * 地址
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

/**
 * 地址Store状态
 */
export interface AddressStoreState {
  addresses: Address[]
  defaultAddress: Address | null
  isLoading: boolean
}

/**
 * 地址Store Actions
 */
export interface AddressStoreActions {
  fetchAddresses: () => Promise<void>
  addAddress: (address: Omit<Address, 'id' | 'full_address'>) => Promise<void>
  updateAddress: (id: string, address: Partial<Address>) => Promise<void>
  deleteAddress: (id: string) => Promise<void>
  setDefault: (id: string) => Promise<void>
}

// ============ 订单Store ============

/**
 * 订单确认数据
 */
export interface OrderConfirmData {
  items: OrderConfirmItem[]
  address: Address | null
  coupon: CouponInfo | null
  freight: number
  discount: number
  total_amount: number
  pay_amount: number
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
 * 优惠券信息
 */
export interface CouponInfo {
  id: string
  name: string
  type: string
  value: number
  min_price: number
}

/**
 * 订单Store状态
 */
export interface OrderStoreState {
  confirmData: OrderConfirmData | null
  isLoading: boolean
}

// ============ 直播Store ============

/**
 * 直播间实时数据
 */
export interface LiveRoomRealtimeData {
  online_count: number
  like_count: number
  sales_amount: number
}

/**
 * 直播Store状态
 */
export interface LiveStoreState {
  currentRoomId: string | null
  isConnected: boolean
  realtimeData: LiveRoomRealtimeData | null
  products: LiveProductItem[]
  danmakuList: DanmakuItem[]
}

/**
 * 直播商品项
 */
export interface LiveProductItem {
  id: string
  product_id: string
  product_name: string
  product_image: string
  price: number
  is_explaining: boolean
}

/**
 * 弹幕项
 */
export interface DanmakuItem {
  id: string
  nickname: string
  avatar: string
  content: string
  is_official: boolean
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

// ============ 搜索Store ============

/**
 * 搜索历史
 */
export interface SearchHistory {
  keyword: string
  timestamp: number
}

/**
 * 搜索Store状态
 */
export interface SearchStoreState {
  history: SearchHistory[]
  hotKeywords: string[]
}

/**
 * 搜索Store Actions
 */
export interface SearchStoreActions {
  addHistory: (keyword: string) => void
  clearHistory: () => void
  fetchHotKeywords: () => Promise<void>
}
