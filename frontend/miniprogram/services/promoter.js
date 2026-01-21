// services/promoter.js - 分销推广服务
const { get, post } = require('./request')

/**
 * 获取推广员信息
 * @returns {Promise<Object>} 推广员信息
 */
async function getPromoterInfo() {
  const res = await get('/user/promoter/info')
  return res.data || res
}

/**
 * 获取用户基本信息（用于申请表单）
 * @returns {Promise<Object>} 用户基本信息
 */
async function getUserBasicInfo() {
  const res = await get('/user/promoter/user-info')
  return res.data || res
}

/**
 * 申请成为推广员
 * @param {Object} data 申请数据
 * @param {string} data.invite_code 邀请码（可选）
 * @returns {Promise<Object>} 申请结果
 */
async function applyPromoter(data) {
  const res = await post('/user/promoter/apply', data)
  return res.data || res
}

/**
 * 生成邀请码
 * @returns {Promise<Object>} 邀请码
 */
async function generateInviteCode() {
  const res = await post('/user/promoter/invite-code')
  return res.data || res
}

/**
 * 获取佣金列表
 * @param {Object} params 查询参数
 * @param {string} params.status 状态筛选 (pending/settled/cancelled)
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 佣金列表
 */
async function getCommissionList(params = {}) {
  const res = await get('/user/promoter/commissions', params)
  return res.data || res || { data: [], total: 0 }
}

/**
 * 获取团队成员列表
 * @param {Object} params 查询参数
 * @param {number} params.level 层级筛选 (1-直推 2-间推)
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 团队成员列表
 */
async function getTeamList(params = {}) {
  const res = await get('/user/promoter/team', params)
  return res.data || res || { data: [], total: 0 }
}

/**
 * 申请提现
 * @param {Object} data 提现数据
 * @param {number} data.amount 提现金额
 * @returns {Promise<Object>} 提现结果
 */
async function applyWithdraw(data) {
  const res = await post('/user/promoter/withdraw', data)
  return res.data || res
}

/**
 * 获取提现记录
 * @param {Object} params 查询参数
 * @param {string} params.status 状态筛选
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 提现记录列表
 */
async function getWithdrawList(params = {}) {
  const res = await get('/user/promoter/withdraws', params)
  return res.data || res || { data: [], total: 0 }
}

/**
 * 获取分销配置
 * @returns {Promise<Object>} 分销配置
 */
async function getDistributionConfig() {
  const res = await get('/public/distribution/config')
  return res.data || res
}

/**
 * 获取分享统计
 * @returns {Promise<Object>} 分享统计
 */
async function getShareStats() {
  const res = await get('/user/promoter/share-stats')
  return res.data || res
}

/**
 * 生成推广海报
 * @param {Object} params 参数
 * @param {string} params.type 海报类型 (default/product/live)
 * @param {string} params.target_id 目标ID（商品ID或直播间ID）
 * @returns {Promise<Object>} 海报URL
 */
async function generatePoster(params = {}) {
  const res = await post('/user/promoter/poster', params)
  return res.data || res
}

module.exports = {
  getPromoterInfo,
  getUserBasicInfo,
  applyPromoter,
  generateInviteCode,
  getCommissionList,
  getTeamList,
  applyWithdraw,
  getWithdrawList,
  getDistributionConfig,
  getShareStats,
  generatePoster
}
