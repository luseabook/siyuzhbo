// services/seckill.js - 秒杀服务
// 处理秒杀活动相关的API调用

const { get } = require('./request')

/**
 * 获取秒杀活动列表
 * @param {Object} params 查询参数
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @param {string} params.status 状态: ongoing(进行中) | upcoming(即将开始) | ended(已结束)
 * @returns {Promise<Object>} 秒杀活动列表
 */
async function getSeckillActivities(params = {}) {
  try {
    const res = await get('/user/seckill/activities', params)
    return res.data || res || { data: [], total: 0 }
  } catch (e) {
    console.error('获取秒杀活动列表失败:', e)
    return { data: [], total: 0 }
  }
}

/**
 * 获取秒杀活动详情
 * @param {string|number} activityId 活动ID
 * @returns {Promise<Object>} 秒杀活动详情
 */
async function getSeckillActivityDetail(activityId) {
  try {
    const res = await get(`/user/seckill/activities/${activityId}`)
    return res.data || res || null
  } catch (e) {
    console.error('获取秒杀活动详情失败:', e)
    return null
  }
}

/**
 * 获取进行中的秒杀活动（用于首页展示）
 * @param {number} limit 数量限制
 * @returns {Promise<Array>} 秒杀活动列表
 */
async function getOngoingSeckillActivities(limit = 4) {
  try {
    const res = await getSeckillActivities({
      status: 'ongoing',
      per_page: limit
    })
    return res.data || []
  } catch (e) {
    console.error('获取进行中秒杀活动失败:', e)
    return []
  }
}

/**
 * 获取秒杀商品详情
 * @param {string|number} productId 商品ID
 * @param {string|number} activityId 活动ID
 * @returns {Promise<Object>} 秒杀商品详情
 */
async function getSeckillProductDetail(productId, activityId) {
  try {
    const res = await get(`/user/seckill/activities/${activityId}/products/${productId}`)
    return res.data || res || null
  } catch (e) {
    console.error('获取秒杀商品详情失败:', e)
    return null
  }
}

module.exports = {
  getSeckillActivities,
  getSeckillActivityDetail,
  getOngoingSeckillActivities,
  getSeckillProductDetail
}
