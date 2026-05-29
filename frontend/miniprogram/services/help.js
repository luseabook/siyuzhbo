// services/help.js - 帮助中心服务
const { get } = require('./request')

const DEFAULT_CATEGORIES = [
  { id: 'account', name: '账号与登录', sort_order: 1, article_count: 2 },
  { id: 'shopping', name: '购物与订单', sort_order: 2, article_count: 3 },
  { id: 'service', name: '售后与客服', sort_order: 3, article_count: 2 },
  { id: 'rules', name: '协议与隐私', sort_order: 4, article_count: 2 }
]

const DEFAULT_USER_AGREEMENT = `
<h2>用户协议</h2>
<p>欢迎使用本商城小程序。您在浏览、登录、下单、支付、售后或使用其他服务前，请仔细阅读并理解本协议。</p>
<h3>一、服务说明</h3>
<p>本小程序为用户提供商品浏览、购物下单、订单查询、售后申请、客服咨询及相关会员服务。具体服务内容以页面展示和实际开通情况为准。</p>
<h3>二、账号与使用规范</h3>
<p>您应使用真实、准确的信息完成登录、收货地址、联系方式等资料填写，并妥善保管账号相关信息。不得利用本小程序从事违法违规、虚假交易、恶意评价、干扰系统运行等行为。</p>
<h3>三、订单与售后</h3>
<p>商品价格、库存、配送、优惠及售后规则以提交订单时页面展示为准。订单支付成功后，商家将按约定履行发货或服务义务。退换货、退款等事项按照商品页面说明、平台规则及法律法规执行。</p>
<h3>四、知识产权</h3>
<p>本小程序中的页面、文字、图片、标识、程序及其他内容受法律保护。未经授权，您不得复制、传播、改编或用于商业用途。</p>
<h3>五、协议变更</h3>
<p>我们可能根据业务或法律要求更新本协议。更新后会在小程序内展示，您继续使用服务即表示接受更新后的内容。</p>
<h3>六、联系我们</h3>
<p>如您对本协议或服务有疑问，可通过小程序内客服入口与我们联系。</p>
`

const DEFAULT_PRIVACY_POLICY = `
<h2>隐私政策</h2>
<p>我们重视您的个人信息保护。本政策说明我们在提供商城服务过程中如何收集、使用、存储、保护和管理您的个人信息。</p>
<h3>一、我们可能收集的信息</h3>
<p>为提供登录、购物、配送、售后和客服服务，我们可能在您授权或主动填写时收集微信登录标识、昵称、头像、手机号、收货人姓名、收货地址、订单信息、支付状态、售后记录、客服沟通记录以及必要的设备和日志信息。</p>
<h3>二、信息使用目的</h3>
<p>上述信息将用于账号识别、商品交易、订单履约、物流配送、售后处理、客服沟通、安全风控、服务优化及法律法规要求的用途。</p>
<h3>三、信息共享与委托处理</h3>
<p>我们不会出售您的个人信息。为完成订单履约，可能会向支付、物流、客服、技术服务等必要合作方提供完成服务所需的最小信息，并要求其按照法律法规和本政策保护您的信息。</p>
<h3>四、信息存储与保护</h3>
<p>我们会采取合理的安全措施保护您的个人信息，防止未经授权的访问、泄露、篡改或丢失。信息保存期限以实现服务目的和法律法规要求所必需的期限为限。</p>
<h3>五、您的权利</h3>
<p>您可以在小程序内查看或修改个人资料、收货地址等信息，也可以通过客服联系我们，申请查询、更正、删除个人信息或撤回授权。撤回授权可能会影响部分服务的正常使用。</p>
<h3>六、未成年人保护</h3>
<p>未成年人使用本小程序服务前，应取得监护人同意。我们将按照法律法规要求保护未成年人的个人信息。</p>
<h3>七、政策更新与联系</h3>
<p>本政策可能根据业务或法律要求更新。若您对隐私保护有任何疑问，可通过小程序内客服入口与我们联系。</p>
`

const DEFAULT_ARTICLES = [
  {
    id: 'account-login',
    category_id: 'account',
    category_name: '账号与登录',
    title: '如何登录和完善个人资料',
    summary: '了解微信授权登录、资料完善和账号安全相关说明。',
    content: '<h2>如何登录和完善个人资料</h2><p>进入小程序后，可根据页面提示使用微信授权登录。登录后可在个人中心维护头像、昵称、联系方式等资料。请确保联系方式准确，以便接收订单和售后通知。</p>',
    view_count: 0,
    created_at: '2026-05-29',
    updated_at: '2026-05-29'
  },
  {
    id: 'place-order',
    category_id: 'shopping',
    category_name: '购物与订单',
    title: '如何浏览商品并提交订单',
    summary: '选择商品、填写地址、确认金额并完成下单。',
    content: '<h2>如何浏览商品并提交订单</h2><p>您可以在首页、分类页或搜索页浏览商品，进入商品详情后选择规格和数量，确认收货地址、优惠信息和应付金额后提交订单。</p>',
    view_count: 0,
    created_at: '2026-05-29',
    updated_at: '2026-05-29'
  },
  {
    id: 'order-status',
    category_id: 'shopping',
    category_name: '购物与订单',
    title: '在哪里查看订单状态',
    summary: '在个人中心查看待付款、待发货、待收货和已完成订单。',
    content: '<h2>在哪里查看订单状态</h2><p>进入个人中心的订单入口，可查看全部订单及不同状态的订单。订单状态发生变化时，请以订单详情页展示为准。</p>',
    view_count: 0,
    created_at: '2026-05-29',
    updated_at: '2026-05-29'
  },
  {
    id: 'after-sale',
    category_id: 'service',
    category_name: '售后与客服',
    title: '如何申请售后服务',
    summary: '查看退换货、退款和客服处理流程。',
    content: '<h2>如何申请售后服务</h2><p>如商品存在问题或需要咨询售后，请在订单详情页查看售后入口，按页面提示提交原因、凭证和联系方式。商家会根据订单情况和售后规则处理。</p>',
    view_count: 0,
    created_at: '2026-05-29',
    updated_at: '2026-05-29'
  },
  {
    id: 'privacy-guide',
    category_id: 'rules',
    category_name: '协议与隐私',
    title: '用户协议和隐私政策说明',
    summary: '了解小程序服务规则和个人信息保护说明。',
    content: '<h2>用户协议和隐私政策说明</h2><p>您可以在帮助中心底部查看《用户协议》和《隐私政策》。使用小程序前，请阅读并理解相关条款。</p>',
    view_count: 0,
    created_at: '2026-05-29',
    updated_at: '2026-05-29'
  }
]

function isNonEmptyString(value) {
  return typeof value === 'string' && value.trim().length > 0
}

function getConfiguredContent(value, fallback) {
  return isNonEmptyString(value) ? value : fallback
}

function normalizePage(page, perPage) {
  return {
    page: Number(page) > 0 ? Number(page) : 1,
    perPage: Number(perPage) > 0 ? Number(perPage) : 20
  }
}

function paginate(items, page, perPage) {
  const start = (page - 1) * perPage
  return items.slice(start, start + perPage)
}

function filterArticles(params = {}) {
  const keyword = (params.keyword || '').trim().toLowerCase()
  const categoryId = params.category_id || ''

  return DEFAULT_ARTICLES.filter(article => {
    if (categoryId && article.category_id !== categoryId) {
      return false
    }

    if (!keyword) {
      return true
    }

    return [article.title, article.summary, article.content, article.category_name]
      .some(value => (value || '').toLowerCase().includes(keyword))
  })
}

/**
 * 获取帮助文章分类列表
 * @returns {Promise<Array>} 分类列表
 */
async function getCategories() {
  return DEFAULT_CATEGORIES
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
  const { page, perPage } = normalizePage(params.page, params.per_page)
  const filtered = filterArticles(params)

  return {
    data: paginate(filtered, page, perPage),
    total: filtered.length
  }
}

/**
 * 获取文章详情
 * @param {string} articleId 文章ID
 * @returns {Promise<Object>} 文章详情
 */
async function getArticleDetail(articleId) {
  return DEFAULT_ARTICLES.find(article => article.id === articleId) || null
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

function getAgreementSettingsFromResponse(res) {
  const payload = res && res.data ? res.data : res
  const config = payload && payload.config ? payload.config : payload

  if (!config || typeof config !== 'object') {
    return {}
  }

  if (config.user_agreement || config.privacy_policy) {
    return config
  }

  return parseSettings(config.settings)
}

async function loadAgreementSettings() {
  const endpoints = [
    '/public/agreement/config',
    '/public/shop/config'
  ]

  for (const endpoint of endpoints) {
    try {
      const res = await get(endpoint, {}, { showError: false })
      const settings = getAgreementSettingsFromResponse(res)
      if (settings.user_agreement || settings.privacy_policy) {
        return settings
      }
    } catch (e) {
      // 继续尝试下一个来源，最终使用本地默认内容
    }
  }

  return {}
}

/**
 * 获取用户协议
 * @returns {Promise<Object>} 用户协议内容
 */
async function getUserAgreement() {
  try {
    const settings = await loadAgreementSettings()
    return { 
      title: '用户协议', 
      content: getConfiguredContent(settings.user_agreement, DEFAULT_USER_AGREEMENT)
    }
  } catch (e) {
    console.error('获取用户协议失败:', e)
    return { title: '用户协议', content: DEFAULT_USER_AGREEMENT }
  }
}

/**
 * 获取隐私政策
 * @returns {Promise<Object>} 隐私政策内容
 */
async function getPrivacyPolicy() {
  try {
    const settings = await loadAgreementSettings()
    return { 
      title: '隐私政策', 
      content: getConfiguredContent(settings.privacy_policy, DEFAULT_PRIVACY_POLICY)
    }
  } catch (e) {
    console.error('获取隐私政策失败:', e)
    return { title: '隐私政策', content: DEFAULT_PRIVACY_POLICY }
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
