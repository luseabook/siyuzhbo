// utils/performance.js - 性能优化工具
// **Validates: Requirements 27.1, 27.2, 27.3, 27.4, 27.5**

/**
 * setData 优化器
 * 批量合并 setData 调用，减少渲染次数
 */
class SetDataOptimizer {
  constructor(context, options = {}) {
    this.context = context
    this.pendingData = {}
    this.timer = null
    this.delay = options.delay || 16 // 约60fps的一帧时间
    this.maxDelay = options.maxDelay || 100 // 最大延迟时间
    this.startTime = 0
  }

  /**
   * 批量设置数据
   * @param {Object} data 要设置的数据
   * @param {Function} callback 回调函数
   */
  set(data, callback) {
    // 合并数据
    Object.assign(this.pendingData, data)
    
    // 记录开始时间
    if (!this.startTime) {
      this.startTime = Date.now()
    }
    
    // 清除之前的定时器
    if (this.timer) {
      clearTimeout(this.timer)
    }
    
    // 检查是否超过最大延迟
    const elapsed = Date.now() - this.startTime
    if (elapsed >= this.maxDelay) {
      this.flush(callback)
      return
    }
    
    // 设置新的定时器
    this.timer = setTimeout(() => {
      this.flush(callback)
    }, this.delay)
  }

  /**
   * 立即执行 setData
   * @param {Function} callback 回调函数
   */
  flush(callback) {
    if (Object.keys(this.pendingData).length === 0) {
      callback && callback()
      return
    }
    
    const data = this.pendingData
    this.pendingData = {}
    this.timer = null
    this.startTime = 0
    
    this.context.setData(data, callback)
  }

  /**
   * 销毁优化器
   */
  destroy() {
    if (this.timer) {
      clearTimeout(this.timer)
      this.timer = null
    }
    this.pendingData = {}
  }
}

/**
 * 创建 setData 优化器
 * @param {Object} context 页面或组件上下文
 * @param {Object} options 配置选项
 */
function createSetDataOptimizer(context, options) {
  return new SetDataOptimizer(context, options)
}

/**
 * 差量更新数据
 * 只更新变化的字段，减少数据传输量
 * @param {Object} oldData 旧数据
 * @param {Object} newData 新数据
 * @param {string} prefix 路径前缀
 * @returns {Object} 差量数据
 */
function diffData(oldData, newData, prefix = '') {
  const diff = {}
  
  // 处理新数据中的字段
  for (const key in newData) {
    const path = prefix ? `${prefix}.${key}` : key
    const oldValue = oldData ? oldData[key] : undefined
    const newValue = newData[key]
    
    // 值相同，跳过
    if (oldValue === newValue) continue
    
    // 新值为 null 或 undefined
    if (newValue === null || newValue === undefined) {
      diff[path] = newValue
      continue
    }
    
    // 数组类型，直接替换
    if (Array.isArray(newValue)) {
      if (!Array.isArray(oldValue) || JSON.stringify(oldValue) !== JSON.stringify(newValue)) {
        diff[path] = newValue
      }
      continue
    }
    
    // 对象类型，递归比较
    if (typeof newValue === 'object') {
      if (typeof oldValue !== 'object' || oldValue === null) {
        diff[path] = newValue
      } else {
        const nestedDiff = diffData(oldValue, newValue, path)
        Object.assign(diff, nestedDiff)
      }
      continue
    }
    
    // 基本类型
    diff[path] = newValue
  }
  
  return diff
}

/**
 * 数组差量更新
 * 用于列表数据的增量更新
 * @param {string} listPath 列表路径
 * @param {Array} oldList 旧列表
 * @param {Array} newList 新列表
 * @param {string} keyField 唯一标识字段
 * @returns {Object} 差量数据
 */
function diffList(listPath, oldList, newList, keyField = 'id') {
  const diff = {}
  
  // 如果旧列表为空，直接设置新列表
  if (!oldList || oldList.length === 0) {
    diff[listPath] = newList
    return diff
  }
  
  // 创建旧列表的索引映射
  const oldIndexMap = new Map()
  oldList.forEach((item, index) => {
    if (item && item[keyField]) {
      oldIndexMap.set(item[keyField], index)
    }
  })
  
  // 检查是否需要完全替换
  let needFullReplace = false
  
  // 长度变化超过50%，直接替换
  if (Math.abs(newList.length - oldList.length) > oldList.length * 0.5) {
    needFullReplace = true
  }
  
  if (needFullReplace) {
    diff[listPath] = newList
    return diff
  }
  
  // 逐项比较
  newList.forEach((newItem, newIndex) => {
    if (!newItem) return
    
    const key = newItem[keyField]
    const oldIndex = oldIndexMap.get(key)
    
    if (oldIndex === undefined) {
      // 新增项
      diff[`${listPath}[${newIndex}]`] = newItem
    } else {
      // 已存在项，检查是否有变化
      const oldItem = oldList[oldIndex]
      if (JSON.stringify(oldItem) !== JSON.stringify(newItem)) {
        diff[`${listPath}[${newIndex}]`] = newItem
      }
    }
  })
  
  // 处理长度变化
  if (newList.length !== oldList.length) {
    diff[`${listPath}.length`] = newList.length
  }
  
  return diff
}

/**
 * 图片优化工具
 */
const imageOptimizer = {
  /**
   * 获取优化后的图片URL
   * 根据显示尺寸添加OSS图片处理参数
   * @param {string} url 原始图片URL
   * @param {Object} options 配置选项
   * @returns {string} 优化后的URL
   */
  getOptimizedUrl(url, options = {}) {
    if (!url) return ''
    
    const {
      width = 0,
      height = 0,
      quality = 80,
      format = 'webp'
    } = options
    
    // 非OSS图片，直接返回
    if (!url.includes('aliyuncs.com') && !url.includes('oss-')) {
      return url
    }
    
    // 已经有处理参数，直接返回
    if (url.includes('x-oss-process=')) {
      return url
    }
    
    // 构建处理参数
    const params = ['image']
    
    // 尺寸调整
    if (width > 0 || height > 0) {
      const w = width > 0 ? Math.ceil(width * 2) : '' // 2倍图适配高清屏
      const h = height > 0 ? Math.ceil(height * 2) : ''
      params.push(`resize,m_fill${w ? ',w_' + w : ''}${h ? ',h_' + h : ''}`)
    }
    
    // 质量压缩
    if (quality < 100) {
      params.push(`quality,q_${quality}`)
    }
    
    // 格式转换
    if (format) {
      params.push(`format,${format}`)
    }
    
    const separator = url.includes('?') ? '&' : '?'
    return `${url}${separator}x-oss-process=${params.join('/')}`
  },

  /**
   * 获取缩略图URL
   * @param {string} url 原始图片URL
   * @param {number} size 缩略图尺寸
   * @returns {string} 缩略图URL
   */
  getThumbnail(url, size = 200) {
    return this.getOptimizedUrl(url, {
      width: size,
      height: size,
      quality: 75
    })
  },

  /**
   * 获取列表图URL
   * @param {string} url 原始图片URL
   * @returns {string} 列表图URL
   */
  getListImage(url) {
    return this.getOptimizedUrl(url, {
      width: 375,
      height: 375,
      quality: 80
    })
  },

  /**
   * 获取详情图URL
   * @param {string} url 原始图片URL
   * @returns {string} 详情图URL
   */
  getDetailImage(url) {
    return this.getOptimizedUrl(url, {
      width: 750,
      quality: 85
    })
  }
}

/**
 * 数据预加载管理器
 */
class PreloadManager {
  constructor() {
    this.cache = new Map()
    this.pending = new Map()
    this.maxCacheSize = 50
    this.defaultTTL = 5 * 60 * 1000 // 5分钟
  }

  /**
   * 预加载数据
   * @param {string} key 缓存键
   * @param {Function} fetcher 数据获取函数
   * @param {Object} options 配置选项
   * @returns {Promise}
   */
  async preload(key, fetcher, options = {}) {
    const { ttl = this.defaultTTL, force = false } = options
    
    // 检查缓存
    if (!force) {
      const cached = this.get(key)
      if (cached !== null) {
        return cached
      }
    }
    
    // 检查是否正在加载
    if (this.pending.has(key)) {
      return this.pending.get(key)
    }
    
    // 开始加载
    const promise = fetcher()
      .then(data => {
        this.set(key, data, ttl)
        this.pending.delete(key)
        return data
      })
      .catch(err => {
        this.pending.delete(key)
        throw err
      })
    
    this.pending.set(key, promise)
    return promise
  }

  /**
   * 获取缓存数据
   * @param {string} key 缓存键
   * @returns {any} 缓存数据或null
   */
  get(key) {
    const item = this.cache.get(key)
    if (!item) return null
    
    // 检查是否过期
    if (Date.now() > item.expireAt) {
      this.cache.delete(key)
      return null
    }
    
    return item.data
  }

  /**
   * 设置缓存数据
   * @param {string} key 缓存键
   * @param {any} data 数据
   * @param {number} ttl 过期时间(毫秒)
   */
  set(key, data, ttl = this.defaultTTL) {
    // 清理过期缓存
    this.cleanup()
    
    // 检查缓存大小
    if (this.cache.size >= this.maxCacheSize) {
      // 删除最早的缓存
      const firstKey = this.cache.keys().next().value
      this.cache.delete(firstKey)
    }
    
    this.cache.set(key, {
      data,
      expireAt: Date.now() + ttl
    })
  }

  /**
   * 删除缓存
   * @param {string} key 缓存键
   */
  delete(key) {
    this.cache.delete(key)
  }

  /**
   * 清理过期缓存
   */
  cleanup() {
    const now = Date.now()
    for (const [key, item] of this.cache) {
      if (now > item.expireAt) {
        this.cache.delete(key)
      }
    }
  }

  /**
   * 清空所有缓存
   */
  clear() {
    this.cache.clear()
    this.pending.clear()
  }
}

// 全局预加载管理器实例
const preloadManager = new PreloadManager()

/**
 * 页面预加载
 * 在页面跳转前预加载目标页面数据
 * @param {string} pagePath 页面路径
 * @param {Object} params 页面参数
 */
async function preloadPage(pagePath, params = {}) {
  const { get } = require('../services/request')
  
  // 根据页面路径预加载对应数据
  const preloadTasks = []
  
  // 商品详情页
  if (pagePath.includes('packageGoods/pages/detail')) {
    const productId = params.id
    if (productId) {
      preloadTasks.push(
        preloadManager.preload(
          `product_${productId}`,
          () => get(`/public/shop/products/${productId}`),
          { ttl: 5 * 60 * 1000 }
        )
      )
    }
  }
  
  // 直播间页面
  if (pagePath.includes('packageLive/pages/room')) {
    const roomId = params.id || params.room_id
    if (roomId) {
      preloadTasks.push(
        preloadManager.preload(
          `live_room_${roomId}`,
          () => get(`/public/live/rooms/${roomId}`),
          { ttl: 30 * 1000 }
        ),
        preloadManager.preload(
          `live_products_${roomId}`,
          () => get(`/public/live/rooms/${roomId}/products`),
          { ttl: 60 * 1000 }
        )
      )
    }
  }
  
  // 订单详情页
  if (pagePath.includes('packageOrder/pages/detail')) {
    const orderId = params.id
    if (orderId) {
      preloadTasks.push(
        preloadManager.preload(
          `order_${orderId}`,
          () => get(`/user/shop/orders/${orderId}`),
          { ttl: 30 * 1000 }
        )
      )
    }
  }
  
  // 并行执行预加载
  if (preloadTasks.length > 0) {
    try {
      await Promise.all(preloadTasks)
    } catch (e) {
      // 预加载失败不影响页面跳转
      console.warn('预加载失败:', e)
    }
  }
}

/**
 * 增强的页面跳转
 * 支持数据预加载
 * @param {Object} options 跳转选项
 */
function navigateToWithPreload(options) {
  const { url, ...rest } = options
  
  // 解析URL参数
  const [path, queryString] = url.split('?')
  const params = {}
  if (queryString) {
    queryString.split('&').forEach(pair => {
      const [key, value] = pair.split('=')
      if (key) params[decodeURIComponent(key)] = decodeURIComponent(value || '')
    })
  }
  
  // 预加载数据
  preloadPage(path, params)
  
  // 执行跳转
  wx.navigateTo({ url, ...rest })
}

/**
 * 性能监控
 */
const performanceMonitor = {
  marks: new Map(),
  measures: [],

  /**
   * 标记时间点
   * @param {string} name 标记名称
   */
  mark(name) {
    this.marks.set(name, Date.now())
  },

  /**
   * 测量两个标记之间的时间
   * @param {string} name 测量名称
   * @param {string} startMark 开始标记
   * @param {string} endMark 结束标记
   * @returns {number} 耗时(毫秒)
   */
  measure(name, startMark, endMark) {
    const start = this.marks.get(startMark)
    const end = endMark ? this.marks.get(endMark) : Date.now()
    
    if (start === undefined) {
      console.warn(`标记 ${startMark} 不存在`)
      return -1
    }
    
    const duration = end - start
    this.measures.push({ name, duration, timestamp: Date.now() })
    
    // 只保留最近100条记录
    if (this.measures.length > 100) {
      this.measures.shift()
    }
    
    return duration
  },

  /**
   * 获取性能报告
   * @returns {Object} 性能报告
   */
  getReport() {
    const report = {
      measures: this.measures.slice(-20),
      summary: {}
    }
    
    // 按名称分组统计
    const groups = {}
    this.measures.forEach(m => {
      if (!groups[m.name]) {
        groups[m.name] = []
      }
      groups[m.name].push(m.duration)
    })
    
    // 计算统计数据
    for (const name in groups) {
      const durations = groups[name]
      report.summary[name] = {
        count: durations.length,
        avg: Math.round(durations.reduce((a, b) => a + b, 0) / durations.length),
        min: Math.min(...durations),
        max: Math.max(...durations)
      }
    }
    
    return report
  },

  /**
   * 清除所有记录
   */
  clear() {
    this.marks.clear()
    this.measures = []
  }
}

module.exports = {
  SetDataOptimizer,
  createSetDataOptimizer,
  diffData,
  diffList,
  imageOptimizer,
  PreloadManager,
  preloadManager,
  preloadPage,
  navigateToWithPreload,
  performanceMonitor
}
