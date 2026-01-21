// services/product.js - 商品服务
// Requirements: 4.1-4.5, 5.1-5.6 - 商品相关API
const { get, post, del } = require('./request')

/**
 * 获取分类列表
 * @returns {Promise<Array>}
 */
async function getCategories() {
  const res = await get('/public/shop/categories')
  return res.data || res || []
}

/**
 * 获取商品列表
 * @param {Object} params - 查询参数
 * @param {string} params.category_id - 分类ID
 * @param {string} params.keyword - 搜索关键词
 * @param {string} params.sort_by - 排序字段 (price, sales, created_at)
 * @param {string} params.sort_order - 排序方向 (asc, desc)
 * @param {number} params.page - 页码
 * @param {number} params.per_page - 每页数量
 * @returns {Promise<{data: Array, total: number}>}
 */
async function getProducts(params = {}) {
  const res = await get('/public/shop/products', params)
  return {
    data: res.data || res.list || [],
    total: res.total || 0
  }
}

/**
 * 获取商品详情
 * @param {string} productId - 商品ID
 * @returns {Promise<Object>}
 */
async function getProductDetail(productId) {
  // 使用公开API路径，与后端路由一致
  const res = await get(`/public/shop/products/${productId}`)
  return res.data || res
}

/**
 * 获取商品评价列表
 * @param {string} productId - 商品ID
 * @param {Object} params - 查询参数
 * @param {number} params.page - 页码
 * @param {number} params.per_page - 每页数量
 * @returns {Promise<{data: Array, total: number}>}
 */
async function getProductReviews(productId, params = {}) {
  const res = await get(`/public/shop/products/${productId}/reviews`, params)
  return {
    data: res.data || res.list || [],
    total: res.total || 0
  }
}

/**
 * 收藏商品
 * @param {string} productId - 商品ID
 * @returns {Promise}
 */
async function favoriteProduct(productId) {
  return post('/user/collections', { product_id: productId })
}

/**
 * 取消收藏商品
 * @param {string} productId - 商品ID
 * @returns {Promise}
 */
async function unfavoriteProduct(productId) {
  return del(`/user/collections/${productId}`)
}

/**
 * 获取热门搜索关键词
 * @returns {Promise<Array>}
 */
async function getHotSearch() {
  try {
    const res = await get('/public/shop/hot-search', {}, { showError: false })
    return res.data || res || []
  } catch (e) {
    return []
  }
}

/**
 * 获取推荐商品
 * @param {number} limit - 数量限制
 * @returns {Promise<Array>}
 */
async function getRecommendProducts(limit = 10) {
  try {
    const res = await get('/public/shop/products', { is_recommend: true, per_page: limit })
    return res.data || res || []
  } catch (e) {
    return []
  }
}

module.exports = {
  getCategories,
  getProducts,
  getProductDetail,
  getProductReviews,
  favoriteProduct,
  unfavoriteProduct,
  getHotSearch,
  getRecommendProducts
}
