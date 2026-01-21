// services/redpacket.js - 红包服务
const { get, post } = require('./request')

/**
 * 获取红包余额
 * @returns {Promise<Object>} 红包余额信息
 */
async function getRedPacketBalance() {
  const res = await get('/user/red-packets/balance')
  return res.data || res || { balance: 0, total_received: 0 }
}

/**
 * 获取红包领取记录
 * @param {Object} params 查询参数
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 红包记录列表
 */
async function getRedPacketRecords(params = {}) {
  const { page = 1, per_page = 10 } = params
  const res = await get('/user/red-packets/records', { page, per_page })
  return {
    data: res.data || res.list || [],
    total: res.total || 0
  }
}

/**
 * 获取红包使用记录
 * @param {Object} params 查询参数
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 使用记录列表
 */
async function getRedPacketUsageRecords(params = {}) {
  const { page = 1, per_page = 10 } = params
  // 后端没有单独的使用记录接口，使用领取记录接口
  const res = await get('/user/red-packets/records', { page, per_page, type: 'used' })
  return {
    data: res.data || res.list || [],
    total: res.total || 0
  }
}

/**
 * 格式化红包金额
 * @param {number} amount 金额
 * @returns {string} 格式化后的金额
 */
function formatAmount(amount) {
  if (!amount && amount !== 0) return '0.00'
  return parseFloat(amount).toFixed(2)
}

/**
 * 格式化日期时间
 * @param {string} dateStr 日期字符串
 * @returns {string} 格式化后的日期
 */
function formatDateTime(dateStr) {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  if (isNaN(date.getTime())) return dateStr
  
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  
  return `${year}-${month}-${day} ${hours}:${minutes}`
}

/**
 * 获取红包来源文本
 * @param {string} source 来源类型
 * @returns {string} 来源文本
 */
function getSourceText(source) {
  const sourceMap = {
    'live_rain': '直播红包雨',
    'live_timed': '直播定时红包',
    'live_reward': '直播奖励',
    'activity': '活动红包',
    'system': '系统发放',
    'refund': '退款返还'
  }
  return sourceMap[source] || source || '红包'
}

module.exports = {
  getRedPacketBalance,
  getRedPacketRecords,
  getRedPacketUsageRecords,
  formatAmount,
  formatDateTime,
  getSourceText
}
