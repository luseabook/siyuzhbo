// services/order.js - 订单服务
const { get, post, put, del } = require('./request')

/**
 * 获取订单列表
 * @param {Object} params 查询参数
 * @param {string} params.status 订单状态
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 订单列表
 */
async function getOrderList(params = {}) {
  const res = await get('/user/orders', params)
  return res.data || res || { data: [], total: 0 }
}

/**
 * 获取订单详情
 * @param {string} orderId 订单ID
 * @returns {Promise<Object>} 订单详情
 */
async function getOrderDetail(orderId) {
  const res = await get(`/user/orders/${orderId}`)
  return res.data || res
}

/**
 * 创建订单
 * @param {Object} orderData 订单数据
 * @param {string} orderData.address_id 地址ID
 * @param {Array} orderData.items 商品列表
 * @param {string} orderData.coupon_id 优惠券ID
 * @param {string} orderData.remark 备注
 * @param {string} orderData.source 来源(cart/buy_now)
 * @param {Array} orderData.cart_ids 购物车ID列表
 * @returns {Promise<Object>} 创建的订单
 */
async function createOrder(orderData) {
  const res = await post('/user/orders', orderData)
  return res.data || res
}

/**
 * 获取支付参数
 * @param {string} orderId 订单ID
 * @returns {Promise<Object>} 微信支付参数
 */
async function getPayParams(orderId) {
  // 获取用户 openid
  let openid = wx.getStorageSync('openid') || ''
  
  // 如果本地没有 openid，尝试从 userInfo 中获取
  if (!openid) {
    const userInfo = wx.getStorageSync('userInfo')
    if (userInfo && userInfo.openid) {
      openid = userInfo.openid
      // 保存到本地，下次直接使用
      wx.setStorageSync('openid', openid)
    }
  }
  
  console.log('[OrderService] getPayParams called, orderId:', orderId, 'openid:', openid)
  
  // 如果还是没有 openid，提示用户重新登录
  if (!openid) {
    console.error('[OrderService] openid is empty, user needs to re-login')
    throw new Error('支付信息缺失，请退出重新登录后再试')
  }
  
  try {
    const res = await post(`/user/orders/${orderId}/pay`, { open_id: openid })
    console.log('[OrderService] getPayParams response:', JSON.stringify(res))
    return res.data || res
  } catch (e) {
    console.error('[OrderService] getPayParams error:', e)
    throw e
  }
}

/**
 * 取消订单
 * @param {string} orderId 订单ID
 * @param {string} reason 取消原因
 * @returns {Promise}
 */
async function cancelOrder(orderId, reason = '') {
  return post(`/user/orders/${orderId}/cancel`, { reason })
}

/**
 * 确认收货
 * @param {string} orderId 订单ID
 * @returns {Promise}
 */
async function confirmReceipt(orderId) {
  return post(`/user/orders/${orderId}/confirm`)
}

/**
 * 删除订单
 * @param {string} orderId 订单ID
 * @returns {Promise}
 */
async function deleteOrder(orderId) {
  return del(`/user/orders/${orderId}`)
}

/**
 * 获取物流信息
 * @param {string} orderId 订单ID
 * @returns {Promise<Object>} 物流信息
 */
async function getLogistics(orderId) {
  const res = await get(`/user/orders/${orderId}/logistics`)
  return res.data || res
}

/**
 * 申请退款
 * @param {Object} refundData 退款数据
 * @param {string} refundData.order_id 订单ID
 * @param {string} refundData.order_item_id 订单项ID
 * @param {string} refundData.reason 退款原因
 * @param {string} refundData.description 退款说明
 * @param {Array} refundData.images 图片列表
 * @param {number} refundData.amount 退款金额
 * @returns {Promise<Object>} 退款申请结果
 */
async function applyRefund(refundData) {
  // Backend expects POST /user/orders/:id/refund with order_id in path
  const orderId = refundData.order_id
  const res = await post(`/user/orders/${orderId}/refund`, {
    type: 'refund_only',  // 退款类型: refund_only(仅退款), return_refund(退货退款)
    reason: refundData.reason,
    description: refundData.description || '',
    images: refundData.images || [],
    amount: refundData.amount
  })
  return res.data || res
}

/**
 * 获取退款详情
 * @param {string} refundId 退款ID
 * @returns {Promise<Object>} 退款详情
 */
async function getRefundDetail(refundId) {
  const res = await get(`/user/refunds/${refundId}`)
  return res.data || res
}

/**
 * 取消退款申请
 * @param {string} refundId 退款ID
 * @returns {Promise}
 */
async function cancelRefund(refundId) {
  return post(`/user/refunds/${refundId}/cancel`)
}

/**
 * 提交评价
 * @param {Object} reviewData 评价数据
 * @param {string} reviewData.order_id 订单ID
 * @param {string} reviewData.order_item_id 订单项ID
 * @param {string} reviewData.product_id 商品ID
 * @param {number} reviewData.rating 评分(1-5)
 * @param {string} reviewData.content 评价内容
 * @param {Array} reviewData.images 图片列表
 * @param {boolean} reviewData.anonymous 是否匿名
 * @returns {Promise<Object>} 评价结果
 */
async function submitReview(reviewData) {
  const res = await post('/user/reviews', reviewData)
  return res.data || res
}

/**
 * 获取可用优惠券
 * @param {number} amount 订单金额
 * @returns {Promise<Array>} 可用优惠券列表
 */
async function getAvailableCoupons(amount) {
  const res = await get('/user/coupons/available', { amount })
  return res.data || res || []
}

/**
 * 获取默认地址
 * @returns {Promise<Object|null>} 默认地址
 */
async function getDefaultAddress() {
  try {
    // 先尝试获取默认地址
    const res = await get('/user/addresses/default', {}, { showError: false })
    if (res && (res.data || res.id)) {
      return res.data || res
    }
    // 如果没有默认地址，获取地址列表的第一个
    const listRes = await get('/user/addresses', { page: 1, per_page: 1 }, { showError: false })
    const list = listRes.data || listRes.list || listRes || []
    if (Array.isArray(list) && list.length > 0) {
      return list[0]
    }
    return null
  } catch (e) {
    console.log('获取默认地址失败:', e)
    return null
  }
}

/**
 * 获取结算商品信息
 * @param {Array} cartIds 购物车ID列表
 * @returns {Promise<Array>} 商品列表
 */
async function getCheckoutItems(cartIds) {
  const res = await get('/cart/checkout', { ids: cartIds.join(',') })
  return res.data || res || []
}

/**
 * 计算运费
 * @param {string} addressId 地址ID
 * @param {Array} items 商品列表
 * @returns {Promise<Object>} 运费信息
 */
async function calculateFreight(addressId, items) {
  try {
    const res = await post('/user/orders/calculate-freight', { 
      address_id: addressId, 
      items: items.map(item => ({
        product_id: item.product_id,
        quantity: item.quantity
      }))
    })
    const data = res.data || res
    return {
      freight: data.freight || 0,
      canDeliver: data.can_deliver !== false,
      noDeliverMsg: data.no_deliver_msg || ''
    }
  } catch (e) {
    console.error('计算运费失败:', e)
    // 返回默认值，不隐藏错误
    throw e
  }
}

/**
 * 获取订单统计
 * @returns {Promise<Object>} 订单统计
 */
async function getOrderStats() {
  try {
    const res = await get('/user/orders/counts')
    return res.data || res || {
      pending: 0,
      paid: 0,
      shipped: 0,
      pending_review: 0,
      refunding: 0
    }
  } catch (e) {
    return {
      pending: 0,
      paid: 0,
      shipped: 0,
      pending_review: 0,
      refunding: 0
    }
  }
}

module.exports = {
  getOrderList,
  getOrderDetail,
  createOrder,
  getPayParams,
  cancelOrder,
  confirmReceipt,
  deleteOrder,
  getLogistics,
  applyRefund,
  getRefundDetail,
  cancelRefund,
  submitReview,
  getAvailableCoupons,
  getDefaultAddress,
  getCheckoutItems,
  calculateFreight,
  getOrderStats
}
