// services/cart.js - 购物车服务
const { get, post, put, del } = require('./request')

/**
 * 获取购物车列表
 * @returns {Promise<Array>} 购物车商品列表
 */
async function getCartList() {
  try {
    // 后端接口是 /user/shop/cart
    const res = await get('/user/shop/cart')
    // 确保返回数组
    const data = res.data || res
    if (Array.isArray(data)) {
      return data
    }
    if (data && Array.isArray(data.items)) {
      return data.items
    }
    if (data && Array.isArray(data.list)) {
      return data.list
    }
    return []
  } catch (e) {
    console.error('获取购物车失败:', e)
    return []
  }
}

/**
 * 添加商品到购物车
 * @param {Object} params 商品参数
 * @param {string} params.product_id 商品ID
 * @param {string} params.sku_id SKU ID
 * @param {number} params.quantity 数量
 * @returns {Promise}
 */
async function addToCart(params) {
  return post('/user/shop/cart', params)
}

/**
 * 更新购物车商品数量
 * @param {string} cartId 购物车项ID
 * @param {number} quantity 新数量
 * @returns {Promise}
 */
async function updateCartQuantity(cartId, quantity) {
  return put(`/user/shop/cart/${cartId}`, { quantity })
}

/**
 * 删除购物车商品
 * @param {string} cartId 购物车项ID
 * @returns {Promise}
 */
async function deleteCartItem(cartId) {
  return del(`/user/shop/cart/${cartId}`)
}

/**
 * 批量删除购物车商品
 * @param {Array<string>} cartIds 购物车项ID数组
 * @returns {Promise}
 */
async function batchDeleteCartItems(cartIds) {
  return del('/user/shop/cart/batch', { ids: cartIds })
}

/**
 * 清空失效商品
 * @returns {Promise}
 */
async function clearInvalidItems() {
  return del('/user/shop/cart/invalid')
}

/**
 * 选中/取消选中购物车商品
 * @param {string} cartId 购物车项ID
 * @param {boolean} selected 是否选中
 * @returns {Promise}
 */
async function selectCartItem(cartId, selected) {
  return put(`/user/shop/cart/${cartId}/select`, { selected })
}

/**
 * 全选/取消全选
 * @param {boolean} selected 是否全选
 * @returns {Promise}
 */
async function selectAllCartItems(selected) {
  return post('/user/shop/cart/select-all', { selected })
}

/**
 * 获取购物车数量
 * @returns {Promise<number>}
 */
async function getCartCount() {
  try {
    const res = await get('/user/shop/cart/count')
    return (res.data && res.data.count) || res.count || 0
  } catch (e) {
    return 0
  }
}

module.exports = {
  getCartList,
  addToCart,
  updateCartQuantity,
  deleteCartItem,
  batchDeleteCartItems,
  clearInvalidItems,
  selectCartItem,
  selectAllCartItems,
  getCartCount
}
