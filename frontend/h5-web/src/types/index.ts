/**
 * H5/小程序端 - TypeScript类型定义
 *
 * 使用显式导出避免 barrel export 的同名冲突。
 */

export type {
  PaginationParams,
  PaginatedResponse,
  ApiResponse,
  MessageResponse,
  PhoneLoginRequest,
  WechatLoginRequest,
  LoginResponse,
  SendCodeRequest,
  SendCodeResponse,
  UploadResponse,
  ApiError,
} from './api'

export type {
  Product,
  ProductSKU,
  ProductSpec,
  SpecValue,
  Category,
  CartItem,
  OrderStatus,
  Order,
  OrderItem,
  OrderConfirmData,
  OrderConfirmItem,
  PromotionInfo,
  Address,
  Coupon,
  UserCoupon,
  AvailableCoupon,
  LiveRoom,
  LiveProduct,
  DanmakuMessage,
  RedPacket,
  RedPacketClaimResult,
  FeatureSwitchConfig,
} from './models'

export type {
  UserStoreState,
  UserStoreActions,
  CartStoreState,
  CartStoreGetters,
  CartStoreActions,
  FeatureSwitchStoreState,
  FeatureSwitchStoreActions,
  AddressStoreState,
  AddressStoreActions,
  CouponInfo,
  OrderStoreState,
  LiveRoomRealtimeData,
  LiveStoreState,
  DanmakuItem,
  DistributionCenterData,
  DistributionStoreState,
  SearchHistory,
  SearchStoreState,
  SearchStoreActions,
  UserInfo as StoreUserInfo,
  CartItem as StoreCartItem,
  FeatureSwitchConfig as StoreFeatureSwitchConfig,
  Address as StoreAddress,
  OrderConfirmData as StoreOrderConfirmData,
  OrderConfirmItem as StoreOrderConfirmItem,
  LiveProductItem as StoreLiveProductItem,
} from './store'

export * from './components'
