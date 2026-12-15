// services/live.js - 直播服务
const { get, post } = require('./request')
const apiConfig = require('../config/api')

function unwrapData(res) {
  if (res && Object.prototype.hasOwnProperty.call(res, 'data')) {
    return res.data
  }
  return res
}

function normalizeListResponse(res) {
  const data = unwrapData(res)
  if (Array.isArray(data)) return data
  if (data && Array.isArray(data.list)) return data.list
  if (res && Array.isArray(res.list)) return res.list
  return []
}

/**
 * 获取直播间列表
 * @param {Object} params - 查询参数
 * @param {number} params.page - 页码
 * @param {number} params.per_page - 每页数量
 * @param {string} params.status - 状态筛选 (live/pending/ended)
 * @returns {Promise<{data: Array, total: number}>}
 */
async function getLiveRooms(params = {}) {
  const { page = 1, per_page = 10, status } = params
  const query = { page, per_page }
  if (status) query.status = status
  
  const res = await get(apiConfig.paths.live.list, query)
  return {
    data: res.data || res.list || [],
    total: res.total || 0
  }
}

/**
 * 获取直播间详情
 * @param {string} roomId - 直播间ID
 * @returns {Promise<Object>}
 */
async function getRoomDetail(roomId) {
  const url = apiConfig.paths.live.detail.replace(':id', roomId)
  const res = await get(url)
  return res.data || res
}

/**
 * 进入直播间
 * @param {string} roomId - 直播间ID
 * @returns {Promise<Object>}
 */
async function enterRoom(roomId) {
  const url = apiConfig.paths.live.enter.replace(':id', roomId)
  const res = await post(url)
  return res.data || res
}

/**
 * 续期播放地址（签名地址会过期，长时间观看需要重新获取）
 * @param {string} roomId - 直播间ID
 * @returns {Promise<{play_url: string, rts_url: string, expire_in: number}>}
 */
async function renewPlayUrl(roomId) {
  const url = apiConfig.paths.live.playUrl.replace(':id', roomId)
  const res = await post(url, {}, { showError: false })
  return res.data || res
}

/**
 * 检查用户在直播间的状态（禁言/拉黑）
 * @param {string} roomId - 直播间ID
 * @returns {Promise<{is_muted: boolean, is_banned: boolean}>}
 */
async function checkUserStatus(roomId) {
  // 未登录用户直接返回默认状态，允许观看直播
  const token = wx.getStorageSync('token')
  if (!token) {
    return { is_muted: false, is_banned: false }
  }
  
  const url = apiConfig.paths.live.userStatus.replace(':id', roomId)
  try {
    const res = await get(url)
    return {
      is_muted: (res.data && res.data.is_muted) || res.is_muted || false,
      is_banned: (res.data && res.data.is_banned) || res.is_banned || false
    }
  } catch (e) {
    console.error('检查用户状态失败:', e)
    // 默认允许进入
    return { is_muted: false, is_banned: false }
  }
}

/**
 * 获取直播间商品列表
 * @param {string} roomId - 直播间ID
 * @returns {Promise<Array>}
 */
async function getRoomProducts(roomId) {
  const url = apiConfig.paths.live.products.replace(':id', roomId)
  const res = await get(url)
  return res.data || res.list || []
}

/**
 * 预约直播提醒
 * @param {string} roomId - 直播间ID
 * @returns {Promise<Object>}
 */
async function subscribeReminder(roomId) {
  return { subscribed: true }
}

/**
 * 取消预约提醒
 * @param {string} roomId - 直播间ID
 * @returns {Promise<Object>}
 */
async function unsubscribeReminder(roomId) {
  return { subscribed: false }
}

/**
 * 格式化直播状态文本
 * @param {string} status - 状态
 * @returns {string}
 */
function formatStatus(status) {
  const statusMap = {
    'live': '直播中',
    'pending': '预告',
    'ended': '已结束'
  }
  return statusMap[status] || status
}

/**
 * 格式化观看人数
 * @param {number} count - 人数
 * @returns {string}
 */
function formatViewCount(count) {
  if (!count) return '0'
  if (count >= 10000) {
    return (count / 10000).toFixed(1) + '万'
  }
  return count.toString()
}

/**
 * 格式化预约时间
 * @param {string} startTime - 开始时间
 * @returns {string}
 */
function formatScheduleTime(startTime) {
  if (!startTime) return ''
  
  const date = new Date(startTime)
  const now = new Date()
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const tomorrow = new Date(today.getTime() + 24 * 60 * 60 * 1000)
  const targetDate = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  
  const hours = date.getHours().toString().padStart(2, '0')
  const minutes = date.getMinutes().toString().padStart(2, '0')
  const time = `${hours}:${minutes}`
  
  if (targetDate.getTime() === today.getTime()) {
    return `今天 ${time}`
  } else if (targetDate.getTime() === tomorrow.getTime()) {
    return `明天 ${time}`
  } else {
    const month = (date.getMonth() + 1).toString().padStart(2, '0')
    const day = date.getDate().toString().padStart(2, '0')
    return `${month}-${day} ${time}`
  }
}

/**
 * 点赞直播间
 * @param {string} roomId - 直播间ID
 * @returns {Promise<Object>}
 */
async function likeRoom(roomId) {
  const url = `/user/live/rooms/${roomId}/like`
  const res = await post(url)
  return res.data || res
}

/**
 * 关注主播
 * @param {string} anchorId - 主播ID
 * @returns {Promise<Object>}
 */
async function followAnchor(anchorId) {
  const url = `/user/follow`
  const res = await post(url, { user_id: anchorId })
  return res.data || res
}

/**
 * 取消关注主播
 * @param {string} anchorId - 主播ID
 * @returns {Promise<Object>}
 */
async function unfollowAnchor(anchorId) {
  const url = `/user/unfollow`
  const res = await post(url, { user_id: anchorId })
  return res.data || res
}

/**
 * 获取回放列表
 * @param {Object} params - 查询参数
 * @returns {Promise<{data: Array, total: number}>}
 */
async function getPlaybackList(params = {}) {
  const { page = 1, per_page = 10 } = params
  const res = await get('/public/live/playbacks', { page, per_page })
  return {
    data: res.data || res.list || [],
    total: res.total || 0
  }
}

/**
 * 获取回放详情
 * @param {string} playbackId - 回放ID
 * @returns {Promise<Object>}
 */
async function getPlaybackDetail(playbackId) {
  const url = `/public/live/playbacks/${playbackId}`
  const res = await get(url)
  return res.data || res
}

/**
 * 领取红包
 * @param {string} roomId - 直播间ID
 * @param {string} redPacketId - 红包ID
 * @returns {Promise<Object>}
 */
async function claimRedPacket(roomId, redPacketId) {
  // 使用正确的API路径：/user/live/rooms/:id/red-packets/:packetId/claim
  const url = `/user/live/rooms/${roomId}/red-packets/${redPacketId}/claim`
  const res = await post(url)
  return res.data || res
}

/**
 * 领取观看奖励
 * @param {string} roomId - 直播间ID
 * @returns {Promise<Object>}
 */
async function getActiveWatchRewards(roomId) {
  const res = await get(`/user/live/rooms/${roomId}/rewards`)
  return normalizeListResponse(res)
}

async function claimWatchReward(roomId, rewardId, watchDuration = 0) {
  let targetRewardId = rewardId
  if (!targetRewardId) {
    const rewards = await getActiveWatchRewards(roomId)
    const reward = rewards[0]
    targetRewardId = reward && (reward.id || reward.reward_id)
  }

  if (!targetRewardId) {
    throw new Error('暂无可领取奖励')
  }

  await post(`/user/live/rooms/${roomId}/rewards/${targetRewardId}/join`)

  if (watchDuration > 0) {
    await post(`/user/live/rooms/${roomId}/rewards/${targetRewardId}/duration`, {
      watch_duration: watchDuration
    })
  }

  const res = await post(`/user/live/rooms/${roomId}/rewards/${targetRewardId}/claim`)
  return unwrapData(res)
}

/**
 * 直播间签到
 * @param {string} roomId - 直播间ID
 * @returns {Promise<Object>}
 */
async function signIn(roomId) {
  const res = await post('/user/sign-in')
  return res.data || res
}

module.exports = {
  getLiveRooms,
  getRoomDetail,
  enterRoom,
  renewPlayUrl,
  checkUserStatus,
  getRoomProducts,
  subscribeReminder,
  unsubscribeReminder,
  likeRoom,
  followAnchor,
  unfollowAnchor,
  getPlaybackList,
  getPlaybackDetail,
  claimRedPacket,
  getActiveWatchRewards,
  claimWatchReward,
  signIn,
  formatStatus,
  formatViewCount,
  formatScheduleTime
}
