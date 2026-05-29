// services/user.js - 用户服务
const { get, post, put, del, upload } = require('./request')
const { normalizeMediaUrl } = require('../utils/media')

/**
 * 获取用户信息
 * @returns {Promise<Object>} 用户信息
 */
async function getUserInfo() {
  // 后端接口是 /user/profile
  const res = await get('/user/profile')
  return res.data || res
}

/**
 * 更新用户信息
 * @param {Object} data 用户数据
 * @param {string} data.nickname 昵称
 * @param {string} data.avatar 头像
 * @param {number} data.gender 性别
 * @returns {Promise<Object>} 更新后的用户信息
 */
async function updateUserInfo(data) {
  // 后端接口是 PUT /user/profile
  const res = await put('/user/profile', data)
  return res.data || res
}

/**
 * 上传头像
 * @param {string} filePath 临时文件路径
 * @returns {Promise<Object>} 上传结果，包含url
 */
async function uploadAvatar(filePath) {
  const res = await upload('/upload/image?category=avatar', filePath, 'file', { type: 'avatar' })
  const data = res.data || res || {}
  if (data.url) {
    return {
      ...data,
      url: normalizeMediaUrl(data.url)
    }
  }
  return data
}

/**
 * 获取订单统计
 * @returns {Promise<Object>} 订单统计
 */
async function getOrderCounts() {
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
    console.error('获取订单统计失败:', e)
    return {
      pending: 0,
      paid: 0,
      shipped: 0,
      pending_review: 0,
      refunding: 0
    }
  }
}

/**
 * 获取地址列表
 * @returns {Promise<Array>} 地址列表
 */
async function getAddressList() {
  const res = await get('/user/addresses')
  return res.data || res || []
}

/**
 * 获取默认地址
 * @returns {Promise<Object|null>} 默认地址
 */
async function getDefaultAddress() {
  try {
    // 禁用错误提示，因为没有默认地址时返回404是正常的
    const res = await get('/user/addresses/default', {}, { showError: false })
    return res.data || res || null
  } catch (e) {
    return null
  }
}

/**
 * 添加地址
 * @param {Object} address 地址数据
 * @returns {Promise<Object>} 添加的地址
 */
async function addAddress(address) {
  const res = await post('/user/addresses', address)
  return res.data || res
}

/**
 * 更新地址
 * @param {string} addressId 地址ID
 * @param {Object} address 地址数据
 * @returns {Promise<Object>} 更新后的地址
 */
async function updateAddress(addressId, address) {
  const res = await put(`/user/addresses/${addressId}`, address)
  return res.data || res
}

/**
 * 删除地址
 * @param {string} addressId 地址ID
 * @returns {Promise}
 */
async function deleteAddress(addressId) {
  return post(`/user/addresses/${addressId}/delete`)
}

/**
 * 设置默认地址
 * @param {string} addressId 地址ID
 * @returns {Promise}
 */
async function setDefaultAddress(addressId) {
  return post(`/user/addresses/${addressId}/default`)
}

/**
 * 获取收藏列表
 * @param {Object} params 查询参数
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 收藏列表
 */
async function getCollectionList(params = {}) {
  const res = await get('/user/collections', params)
  return res.data || res || { data: [], total: 0 }
}

/**
 * 添加收藏
 * @param {string} productId 商品ID
 * @returns {Promise}
 */
async function addCollection(productId) {
  return post('/user/collections', { product_id: productId })
}

/**
 * 取消收藏
 * @param {string} productId 商品ID
 * @returns {Promise}
 */
async function removeCollection(productId) {
  return del(`/user/collections/${productId}`)
}

/**
 * 检查是否已收藏
 * @param {string} productId 商品ID
 * @returns {Promise<boolean>} 是否已收藏
 */
async function checkCollection(productId) {
  try {
    const res = await get('/user/collections/' + productId + '/check')
    return (res.data && res.data.collected) || res.collected || false
  } catch (e) {
    return false
  }
}

/**
 * 获取客服配置
 * @returns {Promise<Object>} 客服配置
 */
async function getCustomerServiceConfig() {
  const res = await get('/public/shop/customer-service')
  const config = (res && res.data) || res || {}
  const corpId = config.corpId || config.corp_id || ''

  return {
    ...config,
    corpId,
    corp_id: config.corp_id || corpId,
    url: config.url || ''
  }
}

module.exports = {
  getUserInfo,
  updateUserInfo,
  uploadAvatar,
  getOrderCounts,
  getAddressList,
  getDefaultAddress,
  addAddress,
  updateAddress,
  deleteAddress,
  setDefaultAddress,
  getCollectionList,
  addCollection,
  removeCollection,
  checkCollection,
  getCustomerServiceConfig
}
