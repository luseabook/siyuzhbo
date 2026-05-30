/**
 * DIY组件索引
 * 导出所有DIY组件的配置信息
 */

// DIY组件类型映射
const DIY_COMPONENT_TYPES = {
  // 现有组件
  'banner': 'diy-banner',
  'product-list': 'diy-product-list',
  'category-nav': 'diy-category-nav',
  'image-ad': 'diy-image-ad',
  'notice': 'diy-notice',
  'rich-text': 'diy-rich-text',
  // 新增基础组件
  'search': 'diy-search',
  'title': 'diy-title',
  'divider': 'diy-divider',
  'blank': 'diy-blank',
  // 新增营销组件
  'coupon': 'diy-coupon',
  'seckill': 'diy-seckill',
  'group-buy': 'diy-group-buy',
  'live-entry': 'diy-live-entry',
  // 新增媒体组件
  'video': 'diy-video',
  'magic-cube': 'diy-magic-cube',
  'nav-menu': 'diy-nav-menu'
}

// DIY组件默认配置
const DIY_COMPONENT_DEFAULTS = {
  // 现有组件默认配置
  'banner': {
    list: [],
    showDots: true,
    autoplay: true,
    interval: 3000,
    circular: true,
    height: 300
  },
  'product-list': {
    title: '',
    showMore: true,
    moreUrl: '',
    layout: 'grid',
    columns: 2,
    products: [],
    showPrice: true,
    showSales: true,
    showOriginalPrice: false
  },
  'category-nav': {
    list: [],
    layout: 'grid',
    columns: 5,
    showBackground: true,
    iconSize: 88,
    iconRadius: 50
  },
  'image-ad': {
    image: '',
    url: '',
    linkType: '',
    height: 200,
    borderRadius: 16,
    layout: 'single',
    list: [],
    gap: 10
  },
  'notice': {
    list: [],
    icon: 'volume-o',
    iconColor: '#ff4d4f',
    backgroundColor: '#fff8f8',
    textColor: '#666666',
    scrollDirection: 'vertical',
    speed: 3000,
    showIcon: true
  },
  'rich-text': {
    content: '',
    backgroundColor: '#ffffff',
    padding: 24,
    borderRadius: 16,
    showBackground: true
  },
  // 新增基础组件默认配置
  'search': {
    placeholder: '搜索商品',
    backgroundColor: '#f5f5f5',
    borderRadius: 32,
    textAlign: 'left',
    height: 72
  },
  'title': {
    text: '标题文字',
    fontSize: 32,
    fontWeight: 'bold',
    color: '#333333',
    textAlign: 'left',
    showMore: false,
    moreText: '查看更多',
    moreUrl: '',
    padding: 24
  },
  'divider': {
    style: 'solid',
    color: '#eeeeee',
    height: 1,
    margin: 24
  },
  'blank': {
    height: 20,
    backgroundColor: 'transparent'
  },
  // 新增营销组件默认配置
  'coupon': {
    title: '优惠券',
    showTitle: true,
    limit: 3,
    style: 'card'
  },
  'seckill': {
    title: '限时秒杀',
    showTitle: true,
    showCountdown: true,
    limit: 4,
    style: 'scroll'
  },
  'group-buy': {
    title: '拼团专区',
    showTitle: true,
    limit: 4,
    style: 'list'
  },
  'live-entry': {
    title: '直播中',
    showTitle: true,
    limit: 2,
    style: 'card',
    layout: 'card',
    source: 'live',
    showStatus: true,
    showViewers: true
  },
  // 新增媒体组件默认配置
  'video': {
    src: '',
    poster: '',
    autoplay: false,
    loop: false,
    muted: false,
    controls: true,
    height: 400
  },
  'magic-cube': {
    layout: '2x2',
    gap: 4,
    list: []
  },
  'nav-menu': {
    columns: 4,
    rows: 2,
    iconSize: 88,
    showText: true,
    list: []
  }
}

// 需要功能开关控制的组件类型
const FEATURE_CONTROLLED_COMPONENTS = {
  'coupon': 'coupon',
  'seckill': 'seckill',
  'group-buy': 'combination',
  'live-entry': 'live',
  'video': 'video'
}

/**
 * 获取组件名称
 * @param {string} type 组件类型
 * @returns {string} 组件名称
 */
function getComponentName(type) {
  return DIY_COMPONENT_TYPES[type] || null
}

/**
 * 获取组件默认配置
 * @param {string} type 组件类型
 * @returns {Object} 默认配置
 */
function getDefaultConfig(type) {
  return DIY_COMPONENT_DEFAULTS[type] || {}
}

/**
 * 合并组件配置
 * @param {string} type 组件类型
 * @param {Object} config 用户配置
 * @returns {Object} 合并后的配置
 */
function mergeConfig(type, config) {
  const defaults = getDefaultConfig(type)
  return { ...defaults, ...config }
}

/**
 * 获取组件对应的功能开关名称
 * @param {string} type 组件类型
 * @returns {string|null} 功能开关名称
 */
function getFeatureSwitchName(type) {
  return FEATURE_CONTROLLED_COMPONENTS[type] || null
}

/**
 * 检查组件是否需要功能开关控制
 * @param {string} type 组件类型
 * @returns {boolean} 是否需要功能开关
 */
function requiresFeatureSwitch(type) {
  return type in FEATURE_CONTROLLED_COMPONENTS
}

/**
 * 验证组件配置
 * @param {string} type 组件类型
 * @param {Object} config 组件配置
 * @returns {boolean} 是否有效
 */
function validateConfig(type, config) {
  if (!type || !DIY_COMPONENT_TYPES[type]) {
    return false
  }
  
  switch (type) {
    // 现有组件验证
    case 'banner':
      return !!(config.list && Array.isArray(config.list))
    case 'product-list':
      return !!(config.products && Array.isArray(config.products))
    case 'category-nav':
      return !!(config.list && Array.isArray(config.list))
    case 'image-ad':
      return !!(config.image || (config.list && config.list.length > 0))
    case 'notice':
      return !!(config.list && Array.isArray(config.list))
    case 'rich-text':
      return config.content !== undefined
    // 新增基础组件验证
    case 'search':
      return true // 搜索框无必填项
    case 'title':
      return config.text !== undefined
    case 'divider':
      return true // 分割线无必填项
    case 'blank':
      return config.height !== undefined && config.height > 0
    // 新增营销组件验证
    case 'coupon':
      return true // 优惠券组件会自动加载数据
    case 'seckill':
      return true // 秒杀组件会自动加载数据
    case 'group-buy':
      return true // 拼团组件会自动加载数据
    case 'live-entry':
      return true // 直播入口会自动加载数据
    // 新增媒体组件验证
    case 'video':
      return !!(config.src) // 视频必须有源地址
    case 'magic-cube':
      return !!(config.list && Array.isArray(config.list))
    case 'nav-menu':
      return !!(config.list && Array.isArray(config.list))
    default:
      return true
  }
}

/**
 * 获取所有支持的组件类型
 * @returns {Array<string>} 组件类型列表
 */
function getSupportedTypes() {
  return Object.keys(DIY_COMPONENT_TYPES)
}

/**
 * 检查组件类型是否支持
 * @param {string} type 组件类型
 * @returns {boolean} 是否支持
 */
function isTypeSupported(type) {
  return type in DIY_COMPONENT_TYPES
}

module.exports = {
  DIY_COMPONENT_TYPES,
  DIY_COMPONENT_DEFAULTS,
  FEATURE_CONTROLLED_COMPONENTS,
  getComponentName,
  getDefaultConfig,
  mergeConfig,
  getFeatureSwitchName,
  requiresFeatureSwitch,
  validateConfig,
  getSupportedTypes,
  isTypeSupported
}
