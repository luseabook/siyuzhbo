import { get, post, put, del, publicGet, publicPost } from '../utils/request'

// 认证相关
export * from './auth'

// 装修相关
export * from './diy'

// 内容相关（帮助中心、协议）
export * from './content'

// 功能开关相关 (Requirements 16.6)
export const getFeatureSwitchConfig = () => publicGet('/feature-switch')

// 店铺配置 (公开接口)
export const getShopConfig = () => publicGet('/shop/config')

// 用户相关
export const getUserInfo = () => get('/profile')
export const updateUserInfo = (data: any) => put('/profile', data)

// 商品相关 (公开接口，不需要登录)
export const getProductList = (params: any) => publicGet('/shop/products', params)
export const getProductDetail = (id: string) => publicGet(`/shop/products/${id}`)
export const getCategories = () => publicGet('/shop/categories')
export const getCategoryDetail = (id: string) => publicGet(`/shop/categories/${id}`)
export const getCategoryProducts = (categoryId: string, params?: any) => 
  publicGet('/shop/products', { ...params, category_id: categoryId })
export const getBrands = () => publicGet('/shop/brands')

// 搜索相关 (公开接口)
export const searchProducts = (params: { keyword: string; page?: number; page_size?: number; sort?: string }) => 
  publicGet('/shop/products/search', params)
export const getHotSearchKeywords = () => publicGet('/shop/search/hot-keywords')

// 购物车
export const getCart = () => get('/shop/cart')
export const addToCart = (data: any) => post('/shop/cart', data)
export const updateCartItem = (id: string, data: any) => put(`/shop/cart/${id}`, data)
export const removeCartItem = (id: string) => del(`/shop/cart/${id}`)
export const selectAllCartItems = (selected: boolean) => post('/shop/cart/select-all', { selected })
export const getCartCount = () => get('/shop/cart/count')

// 订单相关
export const getOrderList = (params: any) => get('/orders', params)
export const getOrderDetail = (id: string) => get(`/orders/${id}`)
export const getOrderCounts = () => get('/orders/counts')
export const createOrder = (data: any) => post('/orders', data)
export const payOrder = (id: string, data: any) => post(`/orders/${id}/pay`, data)
export const confirmOrder = (id: string) => post(`/orders/${id}/confirm`)
export const applyRefund = (id: string, data: any) => post(`/orders/${id}/refund`, data)
export const cancelOrder = (id: string) => post(`/orders/${id}/cancel`)
export const calculateFreight = (data: any) => post('/orders/calculate-freight', data)
export const previewOrder = (data: any) => post('/orders/preview', data)

// 退款相关
export const getRefundReasons = () => get('/refund/reasons')
export const getRefundDetail = (id: string) => get(`/refunds/${id}`)
export const getRefundList = (params?: any) => get('/refunds', params)

// 评价相关
export const submitEvaluation = (orderId: string, data: any) => post(`/orders/${orderId}/evaluate`, data)
export const getOrderEvaluation = (orderId: string) => get(`/orders/${orderId}/evaluation`)
export const deleteOrder = (id: string) => del(`/orders/${id}`)

// 地址相关
export const getAddressList = () => get('/addresses')
export const addAddress = (data: any) => post('/addresses', data)
export const updateAddress = (id: string, data: any) => put(`/addresses/${id}`, data)
export const deleteAddress = (id: string) => del(`/addresses/${id}`)

// 直播相关 (列表和详情公开，互动需要登录)
export const getLiveRoomList = (params?: any) => publicGet('/live/rooms', params)
export const getLiveRoomDetail = (id: string) => publicGet(`/live/rooms/${id}`)
export const getLiveRoomExternalProduct = (id: string) => publicGet(`/live/rooms/${id}/external-product`)
export const getLiveRoomProducts = (id: string) => publicGet(`/live/rooms/${id}/products`)
export const getExplainingProduct = (id: string) => publicGet(`/live/rooms/${id}/products/explaining`)
export const enterLiveRoom = (id: string) => publicPost(`/live/rooms/${id}/enter`)
export const renewLivePlayUrl = (id: string) => publicPost(`/live/rooms/${id}/play-url`)
export const leaveLiveRoom = (id: string) => publicPost(`/live/rooms/${id}/leave`)
export const likeLiveRoom = (id: string) => publicPost(`/live/rooms/${id}/like`)
export const sendComment = (id: string, data: any) => post(`/live/rooms/${id}/comments`, data)
export const followAnchor = (anchorId: string) => post(`/anchors/${anchorId}/follow`)
export const unfollowAnchor = (anchorId: string) => post(`/anchors/${anchorId}/unfollow`)

// 回放相关 (公开接口)
export const getPlaybackList = (params?: any) => publicGet('/live/playbacks', params)
export const getPlaybackDetail = (id: string) => publicGet(`/live/playbacks/${id}`)

// 观看奖励相关
export const getWatchRewardInfo = (roomId: string) => get(`/live/rooms/${roomId}/watch-reward`)
export const claimWatchReward = (roomId: string, rewardId: string) => post(`/live/rooms/${roomId}/watch-reward/${rewardId}/claim`)
export const getWatchRewardProgress = (roomId: string) => get(`/live/rooms/${roomId}/watch-reward/progress`)

// 签到相关
export const getSignInInfo = (roomId: string) => get(`/live/rooms/${roomId}/sign-in`)
export const doSignIn = (roomId: string) => post(`/live/rooms/${roomId}/sign-in`)

// 推广员相关
export const getPromoterInfo = () => get('/promoter/info')
export const getCommissionList = (params: any) => get('/promoter/commission', params)
export const getTeamList = (params: any) => get('/promoter/team', params)
export const applyWithdraw = (data: any) => post('/promoter/withdraw', data)

// 优惠券相关
export * from './coupon'

// 促销活动相关
export * from './promotion'

// 秒杀活动相关
export * from './seckill'

// 收藏相关
export const getCollectionList = () => get('/collections')
export const addCollection = (productId: string) => post('/collections', { productId })
export const removeCollection = (id: string) => del(`/collections/${id}`)

// 红包相关
export const getRedPacketInfo = (redPacketId: string) => get(`/red-packets/${redPacketId}`)
export const claimRedPacket = (redPacketId: string) => post(`/red-packets/${redPacketId}/claim`)
export const getMyRedPacketRecords = (params?: any) => get('/user/red-packet-records', params)
export const getRedPacketRecordDetail = (recordId: string) => get(`/user/red-packet-records/${recordId}`)
export const getActiveRedPackets = (roomId: string) => get(`/live/rooms/${roomId}/red-packets`)
export const claimRoomRedPacket = (roomId: string, packetId: string) => post(`/live/rooms/${roomId}/red-packets/${packetId}/claim`)

// 用户反馈相关
export * from './feedback'

// RTC 连麦相关
export * from './rtc'
