// services/feedback.js - 意见反馈服务
const { get, post, upload } = require('./request')

function toPositiveInteger(value, fallback) {
  const number = Number(value)
  return Number.isFinite(number) && number > 0 ? number : fallback
}

function normalizeFeedbackListResponse(res, params = {}) {
  const fallbackPage = toPositiveInteger(params.page, 1)
  const fallbackPerPage = toPositiveInteger(params.per_page || params.perPage, 10)

  if (Array.isArray(res)) {
    return {
      total: res.length,
      page: fallbackPage,
      per_page: fallbackPerPage,
      data: res
    }
  }

  const raw = res || {}
  const wrappedData = raw.data
  const source = wrappedData && typeof wrappedData === 'object' && !Array.isArray(wrappedData)
    ? wrappedData
    : raw

  let data = []
  if (Array.isArray(source.data)) {
    data = source.data
  } else if (Array.isArray(source.list)) {
    data = source.list
  } else if (Array.isArray(wrappedData)) {
    data = wrappedData
  }

  return {
    total: Number.isFinite(Number(source.total)) ? Number(source.total) : data.length,
    page: toPositiveInteger(source.page, fallbackPage),
    per_page: toPositiveInteger(source.per_page || source.perPage, fallbackPerPage),
    data
  }
}

/**
 * 提交反馈
 * @param {Object} data 反馈数据
 * @param {string} data.type 反馈类型 (suggestion/bug/complaint/other)
 * @param {string} data.content 反馈内容
 * @param {string[]} data.images 图片URL列表
 * @param {string} data.contact 联系方式
 * @returns {Promise<Object>} 创建的反馈
 */
async function createFeedback(data) {
  const res = await post('/user/feedbacks', data)
  return res.data || res
}

/**
 * 获取反馈列表
 * @param {Object} params 查询参数
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @param {string} params.status 状态筛选
 * @returns {Promise<Object>} 反馈列表
 */
async function getFeedbackList(params = {}) {
  const res = await get('/user/feedbacks', params)
  return normalizeFeedbackListResponse(res, params)
}

/**
 * 获取反馈详情
 * @param {string} feedbackId 反馈ID
 * @returns {Promise<Object>} 反馈详情
 */
async function getFeedbackDetail(feedbackId) {
  const res = await get(`/user/feedbacks/${feedbackId}`)
  return res.data || res
}

/**
 * 上传反馈图片
 * @param {string} filePath 临时文件路径
 * @returns {Promise<Object>} 上传结果，包含url
 */
async function uploadFeedbackImage(filePath) {
  const res = await upload('/upload/image', filePath, 'file', { type: 'feedback' })
  return res.data || res
}

/**
 * 反馈类型映射
 */
const FEEDBACK_TYPES = {
  suggestion: '建议',
  bug: 'Bug反馈',
  complaint: '投诉',
  other: '其他'
}

/**
 * 反馈状态映射
 */
const FEEDBACK_STATUS = {
  pending: '待处理',
  processing: '处理中',
  replied: '已回复',
  closed: '已关闭'
}

/**
 * 获取反馈类型文本
 * @param {string} type 类型代码
 * @returns {string} 类型文本
 */
function getTypeText(type) {
  return FEEDBACK_TYPES[type] || type
}

/**
 * 获取反馈状态文本
 * @param {string} status 状态代码
 * @returns {string} 状态文本
 */
function getStatusText(status) {
  return FEEDBACK_STATUS[status] || status
}

module.exports = {
  createFeedback,
  getFeedbackList,
  normalizeFeedbackListResponse,
  getFeedbackDetail,
  uploadFeedbackImage,
  FEEDBACK_TYPES,
  FEEDBACK_STATUS,
  getTypeText,
  getStatusText
}
