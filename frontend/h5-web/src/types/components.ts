/**
 * H5/小程序端 - 组件Props类型定义
 */

// ============ 导航栏组件 ============

/**
 * 导航栏Props
 */
export interface NavBarProps {
  title?: string
  leftText?: string
  rightText?: string
  leftArrow?: boolean
  fixed?: boolean
  placeholder?: boolean
  safeAreaInsetTop?: boolean
  border?: boolean
  bgColor?: string
  titleColor?: string
}

// ============ 空状态组件 ============

/**
 * 空状态Props
 */
export interface EmptyPageProps {
  image?: string
  description?: string
  buttonText?: string
  showButton?: boolean
}

// ============ 加载组件 ============

/**
 * 加载Props
 */
export interface LoadingProps {
  loading: boolean
  text?: string
  type?: 'spinner' | 'circular'
  color?: string
  size?: string | number
}

// ============ 骨架屏组件 ============

/**
 * 骨架屏Props
 */
export interface SkeletonProps {
  loading: boolean
  rows?: number
  avatar?: boolean
  title?: boolean
  animated?: boolean
}

// ============ 金额显示组件 ============

/**
 * 金额显示Props
 */
export interface BaseMoneyProps {
  value: number | string
  prefix?: string
  size?: 'small' | 'normal' | 'large'
  color?: string
  bold?: boolean
  decimals?: number
}

// ============ 标签组件 ============

/**
 * 标签Props
 */
export interface BaseTagProps {
  text: string
  type?: 'primary' | 'success' | 'warning' | 'danger' | 'info'
  plain?: boolean
  round?: boolean
  size?: 'small' | 'normal' | 'large'
}

// ============ 商品弹窗组件 ============

/**
 * 商品弹窗Props
 */
export interface ProductWindowProps {
  visible: boolean
  product: ProductInfo | null
  mode?: 'cart' | 'buy'
}

/**
 * 商品信息
 */
export interface ProductInfo {
  id: string
  name: string
  main_image: string
  price: number
  original_price?: number
  stock: number
  specs?: ProductSpec[]
  skus?: ProductSKU[]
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
 * 商品SKU
 */
export interface ProductSKU {
  id: string
  spec_values: Record<string, string>
  price: number
  stock: number
  image?: string
}

// ============ 优惠券弹窗组件 ============

/**
 * 优惠券弹窗Props
 */
export interface CouponWindowProps {
  visible: boolean
  coupons: CouponItem[]
  selectedId?: string
  orderAmount?: number
}

/**
 * 优惠券项
 */
export interface CouponItem {
  id: string
  name: string
  type: string
  type_name: string
  value: number
  min_price: number
  use_end_time: string
  is_available: boolean
  unavailable_reason?: string
}

// ============ 地址弹窗组件 ============

/**
 * 地址弹窗Props
 */
export interface AddressWindowProps {
  visible: boolean
  addresses: AddressItem[]
  selectedId?: string
}

/**
 * 地址项
 */
export interface AddressItem {
  id: string
  name: string
  phone: string
  full_address: string
  is_default: boolean
}

// ============ 地区选择弹窗组件 ============

/**
 * 地区选择弹窗Props
 */
export interface AreaWindowProps {
  visible: boolean
  value?: string[]
  level?: 1 | 2 | 3
}

// ============ 商品卡片组件 ============

/**
 * 商品卡片Props
 */
export interface ProductCardProps {
  product: ProductCardItem
  mode?: 'list' | 'grid' | 'horizontal'
  showSales?: boolean
  showTags?: boolean
}

/**
 * 商品卡片项
 */
export interface ProductCardItem {
  id: string
  name: string
  main_image: string
  price: number
  original_price?: number
  sales?: number
  is_hot?: boolean
  is_new?: boolean
  tags?: string[]
}

// ============ 订单卡片组件 ============

/**
 * 订单卡片Props
 */
export interface OrderCardProps {
  order: OrderCardItem
  showActions?: boolean
}

/**
 * 订单卡片项
 */
export interface OrderCardItem {
  id: string
  order_no: string
  status: string
  status_name: string
  total_amount: number
  items: OrderItemInfo[]
  created_at: string
}

/**
 * 订单商品信息
 */
export interface OrderItemInfo {
  product_name: string
  product_image: string
  sku_spec?: string
  price: number
  quantity: number
}

// ============ 优惠券卡片组件 ============

/**
 * 优惠券卡片Props
 */
export interface CouponCardProps {
  coupon: CouponCardItem
  showButton?: boolean
  buttonText?: string
  disabled?: boolean
}

/**
 * 优惠券卡片项
 */
export interface CouponCardItem {
  id: string
  name: string
  type: string
  type_name: string
  value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  status?: string
  status_name?: string
}

// ============ 倒计时组件 ============

/**
 * 倒计时Props
 */
export interface CountdownProps {
  endTime: string | number | Date
  format?: string
  autoStart?: boolean
}

/**
 * 倒计时时间
 */
export interface CountdownTime {
  days: number
  hours: number
  minutes: number
  seconds: number
}

// ============ 上传组件 ============

/**
 * 图片上传Props
 */
export interface ImageUploadProps {
  modelValue: string | string[]
  multiple?: boolean
  maxCount?: number
  maxSize?: number
  disabled?: boolean
  deletable?: boolean
  previewSize?: string | number
}

/**
 * 视频上传Props
 */
export interface VideoUploadProps {
  modelValue: string
  maxSize?: number
  maxDuration?: number
  disabled?: boolean
}

// ============ 评价组件 ============

/**
 * 评价列表Props
 */
export interface EvaluationListProps {
  productId: string
  showHeader?: boolean
  limit?: number
}

/**
 * 评价项
 */
export interface EvaluationItem {
  id: string
  nickname: string
  avatar: string
  rating: number
  content: string
  images?: string[]
  sku_spec?: string
  reply?: string
  created_at: string
}

// ============ 推荐商品组件 ============

/**
 * 推荐商品Props
 */
export interface RecommendProps {
  title?: string
  type?: 'hot' | 'new' | 'best'
  limit?: number
  columns?: 1 | 2 | 3
}

// ============ 商品轮播组件 ============

/**
 * 商品轮播Props
 */
export interface ProductSwiperProps {
  images: string[]
  video?: string
  autoplay?: boolean
  interval?: number
  indicatorDots?: boolean
}

// ============ 瀑布流组件 ============

/**
 * 瀑布流Props
 */
export interface WaterfallsFlowProps {
  items: WaterfallItem[]
  columns?: number
  gap?: number
}

/**
 * 瀑布流项
 */
export interface WaterfallItem {
  id: string
  image: string
  height?: number
  [key: string]: unknown
}

// ============ 通知栏组件 ============

/**
 * 通知栏Props
 */
export interface NoticeBarProps {
  text: string | string[]
  mode?: 'closeable' | 'link'
  color?: string
  background?: string
  leftIcon?: string
  speed?: number
  scrollable?: boolean
}

// ============ 直播相关组件 ============

/**
 * 直播商品列表Props
 */
export interface LiveProductListProps {
  products: LiveProductItem[]
  currentExplaining?: string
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
  original_price?: number
  is_explaining: boolean
  sales_count: number
}

/**
 * 弹幕列表Props
 */
export interface DanmakuListProps {
  messages: DanmakuMessage[]
  maxCount?: number
}

/**
 * 弹幕消息
 */
export interface DanmakuMessage {
  id: string
  nickname: string
  avatar: string
  content: string
  is_official: boolean
}

/**
 * 红包雨Props
 */
export interface RedPacketRainProps {
  visible: boolean
  redPacket: RedPacketInfo | null
}

/**
 * 红包信息
 */
export interface RedPacketInfo {
  id: string
  name: string
  total_amount: number
  remain_num: number
}

/**
 * 红包结果弹窗Props
 */
export interface RedPacketResultProps {
  visible: boolean
  success: boolean
  amount?: number
  message?: string
}

// ============ 分销相关组件 ============

/**
 * 推广海报Props
 */
export interface PromoterPosterProps {
  posterUrl: string
  qrcodeUrl: string
}

/**
 * 团队成员列表Props
 */
export interface TeamListProps {
  members: TeamMemberItem[]
  level?: 1 | 2
}

/**
 * 团队成员项
 */
export interface TeamMemberItem {
  id: string
  nickname: string
  avatar: string
  level_name: string
  total_orders: number
  total_commission: number
  joined_at: string
}

/**
 * 佣金记录列表Props
 */
export interface CommissionListProps {
  records: CommissionRecordItem[]
}

/**
 * 佣金记录项
 */
export interface CommissionRecordItem {
  id: string
  order_no: string
  order_amount: number
  commission_amount: number
  level_name: string
  status_name: string
  created_at: string
}
