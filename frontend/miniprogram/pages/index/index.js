// pages/index/index.js
// 首页 - 支持DIY装修配置渲染
// **Validates: Requirements 3.1, 3.3, 3.4, 3.5**
// **Validates: Requirements 28.2, 28.3 (Live entry hiding)**
// **Validates: Requirements 27.1, 27.2, 27.3, 27.4, 27.5 (Performance optimization)**

const app = getApp()
const { get } = require('../../services/request')
const authService = require('../../services/auth')
const { featureSwitchStore } = require('../../store/featureSwitch')
const { shopStore } = require('../../store/shop')
const { 
  createSetDataOptimizer, 
  preloadManager, 
  navigateToWithPreload,
  performanceMonitor 
} = require('../../utils/performance')

function isPackageLiveUrl(url) {
  if (!url || typeof url !== 'string') return false
  const rawPath = url.split('?')[0]
  const normalizedPath = rawPath.startsWith('/') ? rawPath : `/${rawPath}`
  return normalizedPath === '/packageLive' || normalizedPath.startsWith('/packageLive/')
}

function shouldSilentlyBlockLive() {
  return featureSwitchStore.reviewMode || !featureSwitchStore.loaded
}

function isLiveFeatureAvailable() {
  const storeEnabled = featureSwitchStore.isEnabled('live')
  if (!storeEnabled) return false

  if (app && typeof app.isFeatureEnabled === 'function') {
    return app.isFeatureEnabled('live')
  }

  return true
}

function blockLiveNavigationIfNeeded() {
  if (isLiveFeatureAvailable()) {
    return false
  }

  if (!shouldSilentlyBlockLive()) {
    wx.showToast({ title: '该功能暂未开放', icon: 'none' })
  }

  return true
}

function getHomeShareTitle() {
  if (shopStore.config && shopStore.config.shop_name) {
    return shopStore.config.shop_name
  }

  return isLiveFeatureAvailable() ? '欢迎来到直播商城' : '欢迎来到商城'
}

function normalizeLiveLayout(layout) {
  const normalizedLayout = layout || 'card'
  if (normalizedLayout === 'list' || normalizedLayout === 'float' || normalizedLayout === 'card') {
    return normalizedLayout
  }

  return 'card'
}

Page({
  data: {
    loading: true,
    refreshing: false,
    diyConfig: null,
    components: [],
    // 商品列表分页相关
    productListStates: {}, // 存储各商品列表组件的分页状态
    loadingMore: false,
    hasMore: true,
    // 功能开关 - 默认隐藏，等配置加载后再显示（审核安全）
    enableLive: false,
    hasLiveComponent: false,
    userInfo: null,
    showUserInfoModal: false
  },

  // setData优化器
  _setDataOptimizer: null,

  onLoad(options = {}) {
    // 标记页面加载开始
    performanceMonitor.mark('index_load_start')
    
    // 初始化setData优化器
    this._setDataOptimizer = createSetDataOptimizer(this, {
      delay: 16,
      maxDelay: 100
    })
    
    // 处理分享参数
    this.handleShareParams(options)

    // 加载DIY配置
    this.loadDiyConfig()
    // 等待功能开关加载完成后更新状态
    this.waitForFeatureSwitchAndUpdate()
  },

  onShow() {
    // 设置TabBar选中状态
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 0 })
    }
    // 每次显示时更新功能开关状态
    this.updateFeatureSwitchState()

    if (!this.data.diyConfig && !this.data.loading) {
      this.loadDiyConfig()
      this.waitForFeatureSwitchAndUpdate()
    }

    if (typeof this.maybeShowUserInfoModal === 'function') {
      this.maybeShowUserInfoModal()
    }
  },

  onUnload() {
    // 销毁优化器
    if (this._setDataOptimizer) {
      this._setDataOptimizer.destroy()
      this._setDataOptimizer = null
    }
  },

  /**
   * 优化的setData方法
   * 批量合并多次调用
   */
  setDataOptimized(data, callback) {
    if (this._setDataOptimizer) {
      this._setDataOptimizer.set(data, callback)
    } else {
      this.setData(data, callback)
    }
  },

  /**
   * 等待功能开关加载完成后更新状态
   * 解决首次进入时配置未加载导致直播按钮闪现的问题
   */
  async waitForFeatureSwitchAndUpdate() {
    // 如果已加载，直接更新
    if (featureSwitchStore.loaded) {
      this.updateFeatureSwitchState()
      return
    }
    
    // 等待加载完成（最多等待3秒）
    let retryCount = 0
    const maxRetry = 30
    
    const checkAndUpdate = () => {
      if (featureSwitchStore.loaded) {
        this.updateFeatureSwitchState()
        return
      }
      
      retryCount++
      if (retryCount < maxRetry) {
        setTimeout(checkAndUpdate, 100)
      } else {
        // 超时后使用默认值（隐藏直播）
        this.setDataOptimized({ enableLive: false })
      }
    }
    
    checkAndUpdate()
  },

  /**
   * 更新功能开关状态
   * Requirements 28.2, 28.3: 根据功能开关隐藏直播入口
   */
  updateFeatureSwitchState() {
    const enableLive = featureSwitchStore.enableLive
    this.setDataOptimized({ enableLive })
  },

  maybeShowUserInfoModal() {
    const userInfo = (app.globalData && app.globalData.userInfo) || wx.getStorageSync('userInfo')
    const isLoggedIn = !!(app.globalData && app.globalData.isLoggedIn)

    if (!isLoggedIn || !userInfo) return
    if (!authService.consumePendingUserInfoPrompt(userInfo)) return

    this.setHomeData({
      userInfo,
      showUserInfoModal: true
    })
  },

  onUserInfoModalClose() {
    this.setHomeData({ showUserInfoModal: false })
  },

  onUserInfoModalComplete(e) {
    const nextUserInfo = {
      ...(this.data.userInfo || wx.getStorageSync('userInfo') || {}),
      ...(e.detail || {})
    }

    app.globalData.userInfo = nextUserInfo
    wx.setStorageSync('userInfo', nextUserInfo)
    this.setHomeData({
      userInfo: nextUserInfo,
      showUserInfoModal: false
    })
  },

  setHomeData(data) {
    if (typeof this.setDataOptimized === 'function') {
      this.setDataOptimized(data)
      return
    }

    this.setData(data)
  },

  /**
   * 下拉刷新
   * Requirements 3.5: 下拉刷新
   */
  onPullDownRefresh() {
    this.setData({ refreshing: true })
    // 重置分页状态
    this.resetProductListStates()
    this.loadDiyConfig().finally(() => {
      wx.stopPullDownRefresh()
      this.setData({ refreshing: false })
    })
  },

  /**
   * 触底加载更多
   * Requirements 3.5: 无限滚动加载
   */
  onReachBottom() {
    if (this.data.loadingMore || !this.data.hasMore) return
    this.loadMoreProducts()
  },

  /**
   * 处理分享参数
   */
  handleShareParams(options) {
    const spreadId = options.spread_id || options.spreadId
    if (spreadId) {
      // 存储推广员ID，登录后绑定
      wx.setStorageSync('pending_spread_id', spreadId)
      
      // 如果已登录，立即绑定
      if (app.globalData.isLoggedIn) {
        this.bindSpreadRelation(spreadId)
      }
    }
  },

  /**
   * 绑定推广关系
   */
  async bindSpreadRelation(spreadId) {
    try {
      await require('../../utils/share').bindSpreadRelation(spreadId, 'share')
    } catch (e) {
      console.error('绑定推广关系失败:', e)
    }
  },

  /**
   * 加载DIY页面配置
   * Requirements 3.1: 获取DIY配置并渲染
   */
  async loadDiyConfig() {
    try {
      performanceMonitor.mark('index_diy_fetch_start')
      this.setDataOptimized({ loading: true })

      // 先等功能开关加载完成，避免首次冷启动时 live-entry 被误过滤成空页面
      if (!featureSwitchStore.loaded) {
        await featureSwitchStore.load()
      }
      
      // 清除缓存，确保获取最新数据
      preloadManager.delete('diy_home')
      
      // 使用正确的后端路由 /public/diy/home
      const res = await get('/public/diy/home', {}, { showError: false })
      const diyConfig = res.data || res
      

      
      // 缓存DIY配置
      preloadManager.set('diy_home', diyConfig, 10 * 60 * 1000) // 10分钟
      
      performanceMonitor.mark('index_diy_fetch_end')
      
      // 处理组件配置
      const components = this.processComponents(diyConfig.components || [])
      
      const hasLiveComponent = components.some(component => component.type === 'live-entry')

      this.setDataOptimized({
        diyConfig,
        components,
        hasLiveComponent,
        loading: false
      })
      
      // 初始化商品列表分页状态
      this.initProductListStates(components)
      
      // 记录性能
      const fetchTime = performanceMonitor.measure('diy_fetch', 'index_diy_fetch_start', 'index_diy_fetch_end')
      console.log(`DIY配置加载耗时: ${fetchTime}ms`)
      
    } catch (e) {
      console.error('加载首页配置失败:', e)
      this.setDataOptimized({ 
        loading: false,
        components: [],
        hasLiveComponent: false
      })
      // 静默失败，不显示错误提示
    }
  },

  /**
   * 处理组件配置
   * 为每个组件添加唯一ID和默认配置
   * 根据功能开关过滤需要隐藏的组件
   * 转换后端数据格式为小程序端格式
   * Requirements 12.3, 12.4, 14.1, 14.3, 14.4: 功能开关过滤
   */
  processComponents(components) {
    if (!components || !Array.isArray(components)) {
      return []
    }
    
    // 组件类型转换映射 (camelCase -> kebab-case)
    const typeConvertMap = {
      'productList': 'product-list',
      'categoryNav': 'category-nav',
      'imageAd': 'image-ad',
      'richText': 'rich-text',
      'groupBuy': 'group-buy',
      'liveEntry': 'live-entry',
      'magicCube': 'magic-cube',
      'navMenu': 'nav-menu'
    }
    
    // 组件类型与功能开关的映射
    const componentFeatureMap = {
      'coupon': 'coupon',
      'seckill': 'seckill',
      'group-buy': 'combination',
      'groupBuy': 'combination',
      'live-entry': 'live',
      'liveEntry': 'live',
      'video': 'video'
    }
    
    return components
      .filter(component => {
        // 转换组件类型
        const normalizedType = typeConvertMap[component.type] || component.type
        
        // 检查组件是否需要功能开关控制
        const featureName = componentFeatureMap[component.type] || componentFeatureMap[normalizedType]
        if (!featureName) {
          return true // 不需要功能开关控制的组件直接显示
        }
        
        // 检查功能开关是否启用
        return featureSwitchStore.isEnabled(featureName)
      })
      .map((component, index) => {
        // 转换组件类型为小程序端格式
        const normalizedType = typeConvertMap[component.type] || component.type
        
        // 转换 props 为 config，并进行格式转换
        const rawConfig = component.props || component.config || {}
        const config = this.convertComponentConfig(normalizedType, rawConfig)
        
        return {
          ...component,
          type: normalizedType,
          config: config,
          _id: component.id || `component_${index}`,
          _index: index
        }
      })
  },

  /**
   * 转换组件配置格式
   * 将后端/编辑器格式转换为小程序端格式
   */
  convertComponentConfig(type, config) {
    if (!config) return {}
    
    switch (type) {
      case 'banner':
        // 转换轮播图配置: images -> list
        const bannerList = config.images || config.list || []
        const transformedList = bannerList.map(img => {
          // 处理多种可能的数据格式
          if (typeof img === 'string') {
            return { image: img, url: '', linkType: '', title: '' }
          }
          // 后端返回格式: { image: "xxx", url: "xxx" } 或 { image: "xxx", link: "xxx" }
          // 需要将 url 字段作为跳转链接，image 字段作为图片地址
          const imageUrl = img.image || img.src || ''
          const linkUrl = img.link || img.linkValue || img.url || ''
          // 如果 url 是图片地址（以 http 开头且包含图片扩展名），则作为图片使用
          const isImageUrl = linkUrl && /\.(jpg|jpeg|png|gif|webp)/i.test(linkUrl)
          return {
            image: imageUrl || (isImageUrl ? linkUrl : ''),
            url: isImageUrl ? '' : linkUrl,
            linkType: img.linkType || '',
            title: img.title || ''
          }
        })
        return {
          ...config,
          list: transformedList,
          showDots: config.indicatorType !== 'none',
          autoplay: config.autoplay !== false,
          interval: config.interval || 3000,
          height: config.height || 300
        }
        
      case 'category-nav':
        // 转换分类导航配置: categories -> list
        if (config.categories && Array.isArray(config.categories)) {
          return {
            ...config,
            list: config.categories.map(cat => ({
              id: cat.id,
              name: cat.name,
              icon: cat.icon || cat.image,
              image: cat.image || cat.icon,
              url: cat.link || cat.url
            })),
            columns: config.columns || 5
          }
        }
        return config
        
      case 'image-ad':
        // 转换图片广告配置: images -> list
        if (config.images && Array.isArray(config.images)) {
          return {
            ...config,
            list: config.images.map(img => ({
              image: img.url || img.image,
              url: img.link || img.linkValue,
              linkType: img.linkType
            }))
          }
        }
        return config
        
      case 'notice':
        // 转换公告配置: notices/items -> list, text -> content
        const noticeItems = config.notices || config.items || config.list || []
        return {
          ...config,
          list: noticeItems.map(n => {
            // 处理 link 可能是对象或字符串的情况
            let linkUrl = ''
            if (n.link) {
              if (typeof n.link === 'string') {
                linkUrl = n.link
              } else if (typeof n.link === 'object' && n.link.value) {
                linkUrl = n.link.value
              }
            } else if (n.url) {
              linkUrl = typeof n.url === 'string' ? n.url : ''
            }
            return {
              content: n.text || n.content || '',
              text: n.text || n.content || '',
              url: linkUrl
            }
          }),
          showIcon: config.showIcon !== false,
          iconColor: config.iconColor || '#de8c17',
          backgroundColor: config.backgroundColor || '#fffbe8',
          textColor: config.textColor || '#de8c17',
          speed: config.speed || 3000
        }
        
      case 'product-list':
        // 转换商品列表配置
        return {
          ...config,
          products: config.products || config.list || [],
          layout: config.layout || 'grid',
          columns: config.columns || 2
        }

      case 'live-entry':
        const liveLayout = normalizeLiveLayout(config.layout || config.style)
        return {
          ...config,
          layout: liveLayout,
          style: liveLayout,
          source: config.source || 'live',
          limit: config.limit || (liveLayout === 'float' ? 1 : 2)
        }
        
      case 'rich-text':
        // 转换富文本配置
        return {
          ...config,
          content: config.content || config.html || ''
        }
        
      default:
        return config
    }
  },

  /**
   * 初始化商品列表分页状态
   */
  initProductListStates(components) {
    const productListStates = {}
    
    components.forEach((component, index) => {
      if (component.type === 'product-list' && component.config && component.config.loadMore) {
        productListStates[index] = {
          page: 1,
          pageSize: component.config.pageSize || 10,
          hasMore: true,
          loading: false,
          categoryId: component.config.categoryId
        }
      }
    })
    
    this.setData({ productListStates })
  },

  /**
   * 重置商品列表分页状态
   */
  resetProductListStates() {
    const { productListStates } = this.data
    const resetStates = {}
    
    Object.keys(productListStates).forEach(key => {
      resetStates[key] = {
        ...productListStates[key],
        page: 1,
        hasMore: true,
        loading: false
      }
    })
    
    this.setData({ 
      productListStates: resetStates,
      hasMore: true
    })
  },

  /**
   * 加载更多商品
   * Requirements 3.5: 无限滚动加载
   * Requirements 27.3: setData优化
   */
  async loadMoreProducts() {
    const { components, productListStates } = this.data
    
    // 找到需要加载更多的商品列表组件
    const loadMoreComponents = components.filter((c, i) => 
      c.type === 'product-list' && 
      c.config && c.config.loadMore && 
      productListStates[i] && productListStates[i].hasMore
    )
    
    if (loadMoreComponents.length === 0) {
      this.setDataOptimized({ hasMore: false })
      return
    }
    
    this.setDataOptimized({ loadingMore: true })
    
    try {
      // 加载第一个可加载更多的商品列表
      const targetIndex = components.findIndex((c, i) => 
        c.type === 'product-list' && 
        c.config && c.config.loadMore && 
        productListStates[i] && productListStates[i].hasMore
      )
      
      if (targetIndex === -1) {
        this.setDataOptimized({ loadingMore: false, hasMore: false })
        return
      }
      
      const state = productListStates[targetIndex]
      const component = components[targetIndex]
      
      // 请求更多商品
      const params = {
        page: state.page + 1,
        page_size: state.pageSize
      }
      
      if (state.categoryId) {
        params.category_id = state.categoryId
      }
      
      const res = await get('/products', params)
      const newProducts = (res.data && res.data.list) || res.list || []
      
      if (newProducts.length > 0) {
        // 使用路径更新，避免传输整个列表
        const oldProducts = component.config.products || []
        const updates = {}
        
        // 增量更新商品列表
        newProducts.forEach((product, index) => {
          updates[`components[${targetIndex}].config.products[${oldProducts.length + index}]`] = product
        })
        
        // 更新分页状态
        updates[`productListStates.${targetIndex}.page`] = state.page + 1
        updates[`productListStates.${targetIndex}.hasMore`] = newProducts.length >= state.pageSize
        updates.loadingMore = false
        
        this.setData(updates)
      } else {
        // 没有更多数据
        this.setDataOptimized({
          [`productListStates.${targetIndex}.hasMore`]: false,
          loadingMore: false,
          hasMore: false
        })
      }
    } catch (e) {
      console.error('加载更多商品失败:', e)
      this.setDataOptimized({ loadingMore: false })
    }
  },

  /**
   * 轮播图点击事件
   * Requirements 3.3: 轮播图点击跳转
   */
  onBannerTap(e) {
    const { item } = e.detail
    if (item && item.url) {
      this.handleNavigation(item.url, item.linkType)
    }
  },

  /**
   * 分类导航点击事件
   */
  onCategoryTap(e) {
    const { item } = e.detail
    if (item) {
      if (item.url) {
        this.handleNavigation(item.url, item.linkType)
      } else if (item.id) {
        wx.navigateTo({
          url: `/packageGoods/pages/list/index?category_id=${item.id}`
        })
      }
    }
  },

  /**
   * 商品点击事件
   * Requirements 3.4: 商品点击跳转详情
   * Requirements 27.4: 预加载策略
   */
  onProductTap(e) {
    const { product } = e.detail
    if (product && product.id) {
      // 使用带预加载的跳转
      navigateToWithPreload({
        url: `/packageGoods/pages/detail/index?id=${product.id}`
      })
    }
  },

  /**
   * 商品列表更多点击
   */
  onProductListMore(e) {
    const { config } = e.detail
    if (config.moreUrl) {
      this.handleNavigation(config.moreUrl)
    } else if (config.categoryId) {
      wx.navigateTo({
        url: `/packageGoods/pages/list/index?category_id=${config.categoryId}`
      })
    } else {
      wx.navigateTo({
        url: '/packageGoods/pages/list/index'
      })
    }
  },

  /**
   * 图片广告点击事件
   */
  onImageAdTap(e) {
    const { url, item } = e.detail
    const targetUrl = url || (item && item.url)
    if (targetUrl) {
      this.handleNavigation(targetUrl)
    }
  },

  /**
   * 公告点击事件
   */
  onNoticeTap(e) {
    const { item } = e.detail
    if (item && item.url) {
      this.handleNavigation(item.url, item.linkType)
    }
  },

  /**
   * 处理导航跳转
   */
  handleNavigation(url, linkType) {
    // 确保 url 是字符串
    if (!url || typeof url !== 'string') return

    if (isPackageLiveUrl(url) && blockLiveNavigationIfNeeded()) {
      return
    }
    
    // 外部链接
    if (url.startsWith('http://') || url.startsWith('https://')) {
      wx.navigateTo({
        url: `/pages/webview/index?url=${encodeURIComponent(url)}`,
        fail: () => {
          wx.setClipboardData({
            data: url,
            success: () => {
              wx.showToast({ title: '链接已复制', icon: 'none' })
            }
          })
        }
      })
      return
    }
    
    // 小程序内部页面
    if (linkType === 'switchTab') {
      wx.switchTab({ url })
    } else if (linkType === 'reLaunch') {
      wx.reLaunch({ url })
    } else {
      wx.navigateTo({
        url,
        fail: () => {
          wx.switchTab({ url })
        }
      })
    }
  },

  /**
   * 跳转到直播列表
   */
  goToLive() {
    if (blockLiveNavigationIfNeeded()) {
      return
    }
    wx.navigateTo({ url: '/packageLive/pages/list/index' })
  },

  /**
   * 跳转到搜索
   */
  goToSearch() {
    wx.navigateTo({ url: '/packageGoods/pages/search/index' })
  },

  /**
   * 标题更多点击
   */
  onTitleMore(e) {
    const { config } = e.detail || {}
    if (config && config.moreUrl) {
      this.handleNavigation(config.moreUrl)
    }
  },

  /**
   * 优惠券点击
   */
  onCouponTap(e) {
    const { item } = e.detail || {}
    if (item && item.id) {
      // 跳转到优惠券详情或领取
      wx.navigateTo({ url: `/packageUser/pages/coupon/index?id=${item.id}` })
    } else {
      // 跳转到优惠券列表
      wx.navigateTo({ url: '/packageUser/pages/coupon/index' })
    }
  },

  /**
   * 秒杀点击
   */
  onSeckillTap(e) {
    const { item } = e.detail || {}
    if (item && item.id) {
      wx.navigateTo({ url: `/packageGoods/pages/detail/index?id=${item.id}&type=seckill` })
    } else {
      wx.navigateTo({ url: '/packageGoods/pages/list/index?type=seckill' })
    }
  },

  /**
   * 拼团点击
   */
  onGroupBuyTap(e) {
    const { item } = e.detail || {}
    if (item && item.id) {
      wx.navigateTo({ url: `/packageGoods/pages/detail/index?id=${item.id}&type=combination` })
    } else {
      wx.navigateTo({ url: '/packageGoods/pages/list/index?type=combination' })
    }
  },

  /**
   * 直播入口点击
   */
  onLiveEntryTap(e) {
    if (blockLiveNavigationIfNeeded()) {
      return
    }

    const { item } = e.detail || {}
    if (item && item.id) {
      wx.navigateTo({ url: `/packageLive/pages/room/index?id=${item.id}` })
    } else {
      this.goToLive()
    }
  },

  /**
   * 魔方点击
   */
  onMagicCubeTap(e) {
    const { item } = e.detail || {}
    if (item && item.link) {
      this.handleNavigation(item.link.value || item.link, item.link.type)
    }
  },

  /**
   * 导航菜单点击
   */
  onNavMenuTap(e) {
    const { item } = e.detail || {}
    if (item && item.link) {
      this.handleNavigation(item.link.value || item.link, item.link.type)
    }
  },

  /**
   * 分享给好友
   */
  onShareAppMessage() {
    const promoterId = app.globalData.promoterId || ''
    return {
      title: getHomeShareTitle(),
      path: '/pages/index/index' + (promoterId ? '?spread_id=' + promoterId : ''),
      imageUrl: (this.data.diyConfig && this.data.diyConfig.shareImage) || ''
    }
  },

  /**
   * 分享到朋友圈
   */
  onShareTimeline() {
    const promoterId = app.globalData.promoterId || ''
    return {
      title: getHomeShareTitle(),
      query: promoterId ? 'spread_id=' + promoterId : '',
      imageUrl: (this.data.diyConfig && this.data.diyConfig.shareImage) || ''
    }
  }
})
