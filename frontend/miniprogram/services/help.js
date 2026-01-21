// services/help.js - 帮助中心服务
const { get } = require('./request')

/**
 * 获取帮助文章分类列表
 * @returns {Promise<Array>} 分类列表
 */
async function getCategories() {
  // 暂未实现帮助中心功能，返回空数组
  return []
}

/**
 * 获取帮助文章列表
 * @param {Object} params 查询参数
 * @param {string} params.category_id 分类ID
 * @param {string} params.keyword 搜索关键词
 * @param {number} params.page 页码
 * @param {number} params.per_page 每页数量
 * @returns {Promise<Object>} 文章列表
 */
async function getArticles(params = {}) {
  // 暂未实现帮助中心功能，返回空数据
  return { data: [], total: 0 }
}

/**
 * 获取文章详情
 * @param {string} articleId 文章ID
 * @returns {Promise<Object>} 文章详情
 */
async function getArticleDetail(articleId) {
  // 暂未实现帮助中心功能
  return { title: '', content: '' }
}

/**
 * 搜索文章
 * @param {string} keyword 搜索关键词
 * @param {number} page 页码
 * @param {number} perPage 每页数量
 * @returns {Promise<Object>} 搜索结果
 */
async function searchArticles(keyword, page = 1, perPage = 20) {
  return getArticles({ keyword, page, per_page: perPage })
}

/**
 * 解析 settings 字段（可能是字符串或对象）
 * @param {any} settings 
 * @returns {Object}
 */
function parseSettings(settings) {
  if (!settings) return {}
  if (typeof settings === 'string') {
    try {
      return JSON.parse(settings)
    } catch (e) {
      console.error('解析 settings 失败:', e)
      return {}
    }
  }
  return settings
}

/**
 * 获取用户协议
 * @returns {Promise<Object>} 用户协议内容
 */
async function getUserAgreement() {
  try {
    const res = await get('/public/shop/config')
    console.log('shop config response:', res)
    const config = res.data || res || {}
    const settings = parseSettings(config.settings)
    console.log('parsed settings:', settings)
    return { 
      title: '用户协议', 
      content: settings.user_agreement || '暂无用户协议内容'
    }
  } catch (e) {
    console.error('获取用户协议失败:', e)
    return { title: '用户协议', content: '暂无用户协议内容' }
  }
}

/**
 * 获取隐私政策
 * @returns {Promise<Object>} 隐私政策内容
 */
async function getPrivacyPolicy() {
  try {
    const res = await get('/public/shop/config')
    console.log('shop config response:', res)
    const config = res.data || res || {}
    const settings = parseSettings(config.settings)
    console.log('parsed settings:', settings)
    return { 
      title: '隐私政策', 
      content: settings.privacy_policy || '暂无隐私政策内容'
    }
  } catch (e) {
    console.error('获取隐私政策失败:', e)
    return { title: '隐私政策', content: '暂无隐私政策内容' }
  }
}

module.exports = {
  getCategories,
  getArticles,
  getArticleDetail,
  searchArticles,
  getUserAgreement,
  getPrivacyPolicy
}
