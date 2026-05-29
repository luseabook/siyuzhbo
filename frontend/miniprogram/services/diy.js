// services/diy.js - DIY页面服务
// 处理DIY装修页面相关的API调用

const { get } = require('./request')

/**
 * 转换组件数据格式
 * 将后端返回的 props 字段转换为小程序端期望的 config 字段
 * @param {Object} component - 原始组件配置
 * @returns {Object} 转换后的组件配置
 */
function transformComponent(component) {
  if (!component) return component
  
  // 保持 type 和 id 字段不变
  const { type, id, props, config, ...rest } = component
  
  return {
    type,
    id,
    // 优先使用 props，如果没有则使用 config，都没有则使用空对象
    config: props || config || {},
    ...rest
  }
}

/**
 * 获取DIY页面配置
 * @param {string} type - 页面类型 (home, category, etc.)
 * @param {Object} options - 请求选项
 * @returns {Promise<Object>} DIY页面配置
 */
async function getDiyPage(type = 'home', options = {}) {
  try {
    // 根据类型选择不同的 API 路径
    let path = '/public/diy/home'
    if (type === 'category') {
      path = '/public/diy/category'
    } else if (type === 'user-center') {
      path = '/public/diy/user-center'
    }
    
    const res = await get(path, {}, {
      showError: false,
      ...options
    })
    return res.data || res
  } catch (e) {
    console.error('获取DIY页面配置失败:', e)
    return null
  }
}

/**
 * 获取首页DIY配置
 * @param {Object} options - 请求选项
 * @returns {Promise<Object>} 首页配置
 */
async function getHomePage(options = {}) {
  return getDiyPage('home', options)
}

/**
 * 处理DIY组件配置
 * 为组件添加默认值和必要的处理
 * @param {Array} components - 组件配置数组
 * @returns {Array} 处理后的组件配置
 */
function processComponents(components) {
  if (!components || !Array.isArray(components)) {
    return []
  }

  return components.map((component, index) => {
    // 首先进行数据格式转换 (props → config)
    const transformed = transformComponent(component)
    
    const processed = {
      ...transformed,
      _id: transformed.id || `component_${index}`,
      _index: index
    }

    // 根据组件类型进行特殊处理
    switch (transformed.type) {
      case 'banner':
        processed.config = processBannerConfig(transformed.config)
        break
      case 'product-list':
        processed.config = processProductListConfig(transformed.config)
        break
      case 'category-nav':
        processed.config = processCategoryNavConfig(transformed.config)
        break
      case 'notice':
        processed.config = processNoticeConfig(transformed.config)
        break
      case 'image-ad':
        processed.config = processImageAdConfig(transformed.config)
        break
      case 'rich-text':
        processed.config = processRichTextConfig(transformed.config)
        break
      // 新增组件类型处理
      case 'search':
        processed.config = processSearchConfig(transformed.config)
        break
      case 'title':
        processed.config = processTitleConfig(transformed.config)
        break
      case 'coupon':
        processed.config = processCouponConfig(transformed.config)
        break
      case 'seckill':
        processed.config = processSeckillConfig(transformed.config)
        break
      case 'group-buy':
        processed.config = processGroupBuyConfig(transformed.config)
        break
      case 'live-entry':
        processed.config = processLiveEntryConfig(transformed.config)
        break
      case 'video':
        processed.config = processVideoConfig(transformed.config)
        break
      case 'magic-cube':
        processed.config = processMagicCubeConfig(transformed.config)
        break
      case 'nav-menu':
        processed.config = processNavMenuConfig(transformed.config)
        break
      case 'divider':
        processed.config = processDividerConfig(transformed.config)
        break
      case 'blank':
        processed.config = processBlankConfig(transformed.config)
        break
      default:
        // 对于未知类型，保持原有config
        processed.config = transformed.config || {}
    }

    return processed
  })
}

/**
 * 处理轮播图配置
 */
function processBannerConfig(config) {
  // 后端可能返回 images 或 list，需要兼容处理
  let list = config.list || []
  
  // 如果 list 为空但有 images，使用 images
  if ((!list || list.length === 0) && config.images && config.images.length > 0) {
    list = config.images
  }
  
  return {
    list: list,
    showDots: true,
    autoplay: true,
    interval: 3000,
    circular: true,
    height: 300,
    ...config,
    // 确保 list 字段正确
    list: list
  }
}

/**
 * 处理商品列表配置
 */
function processProductListConfig(config) {
  const processed = {
    title: '',
    showMore: true,
    moreUrl: '',
    layout: 'grid',
    columns: 2,
    products: [],
    showPrice: true,
    showSales: true,
    showOriginalPrice: false,
    loadMore: false,
    pageSize: 10,
    ...config
  }

  // 处理商品数据
  if (processed.products && Array.isArray(processed.products)) {
    processed.products = processed.products.map(product => ({
      ...product,
      // 确保价格是数字
      price: Number(product.price) || 0,
      original_price: product.original_price ? Number(product.original_price) : null,
      sales: Number(product.sales) || 0,
      stock: Number(product.stock) || 0
    }))
  }

  return processed
}

/**
 * 处理分类导航配置
 */
function processCategoryNavConfig(config) {
  return {
    list: [],
    layout: 'grid',
    columns: 5,
    showBackground: true,
    iconSize: 88,
    iconRadius: 50,
    ...config
  }
}

/**
 * 处理公告配置
 */
function processNoticeConfig(config) {
  return {
    list: [],
    icon: 'volume-o',
    iconColor: '#ff4d4f',
    backgroundColor: '#fff8f8',
    textColor: '#666666',
    scrollDirection: 'vertical',
    speed: 3000,
    showIcon: true,
    ...config
  }
}

/**
 * 处理图片广告配置
 */
function processImageAdConfig(config) {
  return {
    image: '',
    url: '',
    linkType: '',
    height: 200,
    borderRadius: 16,
    layout: 'single',
    list: [],
    gap: 10,
    ...config
  }
}

/**
 * 处理富文本配置
 */
function processRichTextConfig(config) {
  return {
    content: '',
    backgroundColor: '#ffffff',
    padding: 24,
    borderRadius: 16,
    showBackground: true,
    ...config
  }
}

/**
 * 处理搜索框配置
 */
function processSearchConfig(config) {
  return {
    placeholder: '搜索商品',
    backgroundColor: '#f5f5f5',
    borderRadius: 32,
    textAlign: 'left',
    height: 72,
    ...config
  }
}

/**
 * 处理标题配置
 */
function processTitleConfig(config) {
  return {
    text: '标题文字',
    fontSize: 32,
    fontWeight: 'bold',
    color: '#333333',
    textAlign: 'left',
    showMore: false,
    moreText: '查看更多',
    moreUrl: '',
    padding: 24,
    ...config
  }
}

/**
 * 处理优惠券配置
 */
function processCouponConfig(config) {
  return {
    title: '优惠券',
    showTitle: true,
    limit: 3,
    style: 'card',
    ...config
  }
}

/**
 * 处理秒杀配置
 */
function processSeckillConfig(config) {
  return {
    title: '限时秒杀',
    showTitle: true,
    showCountdown: true,
    limit: 4,
    style: 'scroll',
    ...config
  }
}

/**
 * 处理拼团配置
 */
function processGroupBuyConfig(config) {
  return {
    title: '拼团专区',
    showTitle: true,
    limit: 4,
    style: 'list',
    ...config
  }
}

/**
 * 处理直播入口配置
 */
function processLiveEntryConfig(config) {
  const layout = config.layout || config.style || 'card'

  return {
    title: '直播中',
    showTitle: true,
    limit: 2,
    style: 'card',
    layout: 'card',
    source: 'live',
    showStatus: true,
    showViewers: true,
    ...config,
    layout,
    style: layout
  }
}

/**
 * 处理视频配置
 */
function processVideoConfig(config) {
  return {
    src: '',
    poster: '',
    autoplay: false,
    loop: false,
    muted: false,
    controls: true,
    height: 400,
    ...config
  }
}

/**
 * 处理魔方配置
 */
function processMagicCubeConfig(config) {
  return {
    layout: '2x2',
    gap: 4,
    list: [],
    ...config
  }
}

/**
 * 处理导航菜单配置
 */
function processNavMenuConfig(config) {
  return {
    columns: 4,
    rows: 2,
    iconSize: 88,
    showText: true,
    list: [],
    ...config
  }
}

/**
 * 处理分割线配置
 */
function processDividerConfig(config) {
  return {
    style: 'solid',
    color: '#eeeeee',
    height: 1,
    margin: 24,
    ...config
  }
}

/**
 * 处理空白配置
 */
function processBlankConfig(config) {
  return {
    height: 20,
    backgroundColor: 'transparent',
    ...config
  }
}

module.exports = {
  getDiyPage,
  getHomePage,
  processComponents,
  transformComponent,
  processBannerConfig,
  processProductListConfig,
  processCategoryNavConfig,
  processNoticeConfig,
  processImageAdConfig,
  processRichTextConfig,
  processSearchConfig,
  processTitleConfig,
  processCouponConfig,
  processSeckillConfig,
  processGroupBuyConfig,
  processLiveEntryConfig,
  processVideoConfig,
  processMagicCubeConfig,
  processNavMenuConfig,
  processDividerConfig,
  processBlankConfig
}
