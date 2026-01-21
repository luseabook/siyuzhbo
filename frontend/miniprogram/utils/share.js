// utils/share.js - 分享追踪工具

const { post } = require('../services/request')
const storage = require('./storage')

/**
 * 获取分享参数
 * @param {string} path 页面路径
 * @returns {Object} { path, query }
 */
function getShareParams(path) {
  const app = getApp()
  const promoterId = app.globalData.promoterId || ''
  
  if (!promoterId) {
    return { path, query: '' }
  }
  
  // 解析现有参数
  const [basePath, queryString] = path.split('?')
  const params = new URLSearchParams(queryString || '')
  params.set('spread_id', promoterId)
  
  const newQuery = params.toString()
  
  return {
    path: `${basePath}?${newQuery}`,
    query: newQuery
  }
}

/**
 * 解析分享参数并绑定关系
 * @param {Object} options 页面options
 */
async function handleShareParams(options) {
  const spreadId = options.spread_id || options.spreadId
  const app = getApp()
  
  if (spreadId && spreadId !== app.globalData.userId) {
    // 存储到本地，登录后绑定
    storage.set('pending_spread_id', spreadId)
    
    // 如果已登录，立即绑定
    if (app.globalData.isLoggedIn) {
      await bindSpreadRelation(spreadId, 'share')
    }
  }
}

/**
 * 绑定推广关系
 * @param {string} spreadId 推广员ID
 * @param {string} source 来源 (share/qrcode/invite_code)
 */
async function bindSpreadRelation(spreadId, source = 'share') {
  try {
    await post('/user/bind-spread', { spread_id: spreadId, source })
    storage.remove('pending_spread_id')
    return true
  } catch (e) {
    console.error('绑定推广关系失败:', e)
    return false
  }
}

/**
 * 登录后检查待绑定的推广关系
 */
async function checkPendingSpread() {
  const spreadId = storage.get('pending_spread_id')
  if (spreadId) {
    await bindSpreadRelation(spreadId, 'share')
  }
}

/**
 * 记录分享行为
 * @param {string} shareType 分享类型 (product/live/page)
 * @param {string} targetId 目标ID
 * @param {string} shareChannel 分享渠道 (friend/timeline/qrcode)
 */
async function recordShare(shareType, targetId, shareChannel = 'friend') {
  try {
    await post('/share/record', {
      share_type: shareType,
      target_id: targetId,
      share_channel: shareChannel
    })
    return true
  } catch (e) {
    console.error('记录分享失败:', e)
    return false
  }
}

/**
 * 生成商品分享配置
 * @param {Object} product 商品信息
 */
function getProductShareConfig(product) {
  const { path } = getShareParams(`/packageGoods/pages/detail/index?id=${product.id}`)
  
  return {
    title: product.name,
    path,
    imageUrl: product.main_image || product.image
  }
}

/**
 * 生成直播间分享配置
 * @param {Object} room 直播间信息
 */
function getLiveRoomShareConfig(room) {
  const { path } = getShareParams(`/packageLive/pages/room/index?id=${room.id}`)
  
  return {
    title: `${room.anchor_name}正在直播：${room.name}`,
    path,
    imageUrl: room.cover
  }
}

module.exports = {
  getShareParams,
  handleShareParams,
  bindSpreadRelation,
  checkPendingSpread,
  recordShare,
  getProductShareConfig,
  getLiveRoomShareConfig
}
