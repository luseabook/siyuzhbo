// services/groupon.js - 拼团服务
// 处理拼团活动相关的API调用

const { get } = require('./request')

/**
 * 获取拼团活动列表
 * @param {Object} params 查询参数
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @param {string} params.status 状态: ongoing(进行中) | upcoming(即将开始) | ended(已结束)
 * @returns {Promise<Object>} 拼团活动列表
 */
async function getGrouponActivities(params = {}) {
  try {
    const res = await get('/user/groupon/activities', params)
    return res.data || res || { data: [], total: 0 }
  } catch (e) {
    console.error('获取拼团活动列表失败:', e)
    return { data: [], total: 0 }
  }
}

/**
 * 获取拼团活动详情
 * @param {string|number} activityId 活动ID
 * @returns {Promise<Object>} 拼团活动详情
 */
async function getGrouponActivityDetail(activityId) {
  try {
    const res = await get(`/user/groupon/activities/${activityId}`)
    return res.data || res || null
  } catch (e) {
    console.error('获取拼团活动详情失败:', e)
    return null
  }
}

/**
 * 获取拼团详情（某个具体的拼团）
 * @param {string|number} groupId 拼团ID
 * @returns {Promise<Object>} 拼团详情
 */
async function getGroupDetail(groupId) {
  try {
    const res = await get(`/user/groupon/groups/${groupId}`)
    return res.data || res || null
  } catch (e) {
    console.error('获取拼团详情失败:', e)
    return null
  }
}

/**
 * 获取进行中的拼团活动（用于首页展示）
 * @param {number} limit 数量限制
 * @returns {Promise<Array>} 拼团活动列表
 */
async function getOngoingGrouponActivities(limit = 4) {
  try {
    const res = await getGrouponActivities({
      status: 'ongoing',
      per_page: limit
    })
    return res.data || []
  } catch (e) {
    console.error('获取进行中拼团活动失败:', e)
    return []
  }
}

/**
 * 获取正在拼团的团列表（可参与的团）
 * @param {string|number} activityId 活动ID
 * @param {Object} params 查询参数
 * @returns {Promise<Array>} 拼团列表
 */
async function getAvailableGroups(activityId, params = {}) {
  try {
    const res = await get(`/user/groupon/activities/${activityId}/groups`, params)
    return res.data || res || []
  } catch (e) {
    console.error('获取可参与拼团列表失败:', e)
    return []
  }
}

module.exports = {
  getGrouponActivities,
  getGrouponActivityDetail,
  getGroupDetail,
  getOngoingGrouponActivities,
  getAvailableGroups
}
