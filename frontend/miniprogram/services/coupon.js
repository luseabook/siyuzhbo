// services/coupon.js - 优惠券服务
const { get, post } = require('./request')

/**
 * 获取我的优惠券列表
 * @param {Object} params 查询参数
 * @param {string} params.status 状态: unused(未使用) | used(已使用) | expired(已过期)
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 优惠券列表
 */
async function getMyCoupons(params = {}) {
  const res = await get('/user/coupons', params)
  return res.data || res || { data: [], total: 0 }
}

/**
 * 获取可领取的优惠券列表（领券中心）
 * @param {Object} params 查询参数
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 优惠券列表
 */
async function getAvailableCoupons(params = {}) {
  const res = await get('/user/coupons/center', params)
  return res.data || res || { data: [], total: 0 }
}

/**
 * 领取优惠券
 * @param {string} couponId 优惠券ID
 * @returns {Promise<Object>} 领取结果
 */
async function claimCoupon(couponId) {
  const res = await post(`/user/coupons/${couponId}/receive`)
  return res.data || res
}

/**
 * 获取订单可用优惠券
 * @param {number} amount 订单金额
 * @param {Array} productIds 商品ID列表（可选，用于筛选指定商品可用的优惠券）
 * @returns {Promise<Array>} 可用优惠券列表
 */
async function getOrderAvailableCoupons(amount, productIds = []) {
  const params = { amount }
  if (productIds && productIds.length > 0) {
    params.product_ids = productIds.join(',')
  }
  const res = await get('/user/coupons/available', params)
  return res.data || res || []
}

/**
 * 获取优惠券详情
 * @param {string} couponId 优惠券ID
 * @returns {Promise<Object>} 优惠券详情
 */
async function getCouponDetail(couponId) {
  const res = await get(`/public/coupons/${couponId}`)
  return res.data || res
}

/**
 * 获取我的优惠券数量统计
 * @returns {Promise<Object>} 优惠券数量统计
 */
async function getCouponStats() {
  try {
    const res = await get('/user/coupons/stats')
    return res.data || res || {
      unused: 0,
      used: 0,
      expired: 0
    }
  } catch (e) {
    return {
      unused: 0,
      used: 0,
      expired: 0
    }
  }
}

module.exports = {
  getMyCoupons,
  getAvailableCoupons,
  claimCoupon,
  getOrderAvailableCoupons,
  getCouponDetail,
  getCouponStats
}
