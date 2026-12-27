// packageGoods/pages/detail/index.js - 商品详情页
// Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6 - 商品信息展示、SKU选择器、加入购物车、立即购买、商品评价
// **Validates: Requirements 27.1, 27.2, 27.3, 27.4, 27.5 (Performance optimization)**
const { get, post } = require('../../../services/request')
const { cartStore } = require('../../../store/cart')
const { featureSwitchStore } = require('../../../store/featureSwitch')
const { userStore } = require('../../../store/user')
const { formatNumber } = require('../../../utils/format')
const { formatProductDescriptionRichText } = require('../../../utils/rich-text')
const { 
  createSetDataOptimizer, 
  preloadManager,
  performanceMonitor 
} = require('../../../utils/performance')

const DEFAULT_PRODUCT_IMAGE = '/assets/images/default-product.png'
const VIDEO_URL_PATTERN = /\.(mp4|m3u8|mov|avi|webm|flv|mkv|mpeg|mpg|3gp)(?:[?#].*)?$/i
const VIDEO_TAG_PATTERN = /<video\b[^>]*(?:\/>|>[\s\S]*?<\/video>)/gi

function isVideoUrl(url) {
  if (!url || typeof url !== 'string') return false
  return url.startsWith('data:video/') || VIDEO_URL_PATTERN.test(url)
}

function stripVideoTags(content) {
  if (!content || typeof content !== 'string') return content
  return content.replace(VIDEO_TAG_PATTERN, '')
}

function stripProductVideoForReview(product) {
  if (featureSwitchStore.isEnabled('video')) {
    return product
  }

  const nonVideoImages = Array.isArray(product.images)
    ? product.images.filter(image => !isVideoUrl(image))
    : []
  const primaryImage = nonVideoImages[0] ||
    (!isVideoUrl(product.image) && product.image) ||
    (!isVideoUrl(product.main_image) && product.main_image) ||
    DEFAULT_PRODUCT_IMAGE

  return {
    ...product,
    video: '',
    video_url: '',
    videoUrl: '',
    description: stripVideoTags(product.description),
    main_image: isVideoUrl(product.main_image) ? primaryImage : (product.main_image || primaryImage),
    image: isVideoUrl(product.image) ? primaryImage : (product.image || primaryImage),
    images: nonVideoImages.length > 0 ? nonVideoImages : [primaryImage]
  }
}

Page({
  data: {
    loading: true,
    productId: '',
    product: null,
    
    // 轮播图
    currentSwiper: 0,
    
    // SKU相关
    showSkuSelector: false,
    skuMode: 'both', // cart | buy | both
    selectedSkuText: '',
    
    // 评价
    reviews: [],
    reviewTotal: 0,
    reviewPage: 1,
    hasMoreReviews: true,
    loadingReviews: false,
    
    // 收藏状态
    isFavorite: false,
    
    // 购物车数量
    cartCount: 0,

    // 下单/支付入口开关（审核模式下隐藏）
    enableCommerce: false,

    // 底部安全区域
    safeAreaBottom: 0
  },

  // setData优化器
  _setDataOptimizer: null,

  onLoad(options) {
    // 标记页面加载开始
    performanceMonitor.mark('product_detail_load_start')
    
    // 初始化setData优化器
    this._setDataOptimizer = createSetDataOptimizer(this, {
      delay: 16,
      maxDelay: 100
    })
    
    let productId = options.id || options.product_id
    
    // 处理小程序码扫码进入的情况，参数在scene中
    if (!productId && options.scene) {
      const scene = decodeURIComponent(options.scene)
      // scene格式: id=xxx 或 id=xxx&spread_id=xxx
      const params = {}
      scene.split('&').forEach(item => {
        const [key, value] = item.split('=')
        if (key && value) params[key] = value
      })
      productId = params.id
      // 处理推广员ID
      if (params.spread_id) {
        userStore.setPromoterId(params.spread_id)
      }
    }
    
    if (!productId) {
      wx.showToast({ title: '商品不存在', icon: 'none' })
      setTimeout(() => wx.navigateBack(), 1500)
      return
    }
    
    this.setData({ productId })
    this.loadProductDetail()
    this.loadReviews()
    this.getSafeArea()
    this.updateFeatureState()
  },

  onShow() {
    this.updateFeatureState()
    this.updateCartCount()
  },

  updateFeatureState() {
    this.setDataOptimized({
      enableCommerce: featureSwitchStore.enableCommerce
    })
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
   */
  setDataOptimized(data, callback) {
    if (this._setDataOptimizer) {
      this._setDataOptimizer.set(data, callback)
    } else {
      this.setData(data, callback)
    }
  },

  /**
   * 获取安全区域
   */
  getSafeArea() {
    const systemInfo = wx.getSystemInfoSync()
    this.setDataOptimized({
      safeAreaBottom: (systemInfo.safeAreaInsets && systemInfo.safeAreaInsets.bottom) || 0
    })
  },

  /**
   * 更新购物车数量
   */
  updateCartCount() {
    this.setDataOptimized({
      cartCount: cartStore.count
    })
  },

  /**
   * 加载商品详情
   * 优先使用预加载的数据
   */
  async loadProductDetail() {
    try {
      performanceMonitor.mark('product_fetch_start')
      
      // 尝试从预加载缓存获取
      let product = preloadManager.get(`product_${this.data.productId}`)
      
      if (!product) {
        const res = await get(`/public/shop/products/${this.data.productId}`)
        product = res.data || res
      }
      
      performanceMonitor.mark('product_fetch_end')
      
      // 处理商品数据
      const processedProduct = this.processProduct(product)
      
      this.setDataOptimized({
        product: processedProduct,
        loading: false,
        isFavorite: product.is_favorite || false
      })
      
      // 设置页面标题
      wx.setNavigationBarTitle({ title: product.name || '商品详情' })
      
      // 记录性能
      const fetchTime = performanceMonitor.measure('product_fetch', 'product_fetch_start', 'product_fetch_end')
      console.log(`商品详情加载耗时: ${fetchTime}ms`)
    } catch (e) {
      console.error('加载商品详情失败:', e)
      this.setDataOptimized({ loading: false })
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },

  /**
   * 处理商品数据
   */
  processProduct(product) {
    console.log('[ProductDetail] 原始商品数据:', JSON.stringify({
      id: product.id,
      name: product.name,
      main_image: product.main_image,
      image: product.image,
      images: product.images
    }))
    
    // 处理图片列表
    // 后端返回的字段是 main_image，兼容 image 字段
    let images = product.images || []
    if (images.length === 0) {
      const mainImg = product.main_image || product.image
      if (mainImg) {
        images = [mainImg]
      }
    }
    
    console.log('[ProductDetail] 处理后的图片列表:', images)
    
    // 处理规格
    const specs = product.specs || []
    const skus = product.skus || []
    
    // 如果没有SKU，创建默认SKU
    if (skus.length === 0) {
      skus.push({
        id: product.id,
        spec_values: [],
        price: product.price,
        stock: product.stock,
        image: product.main_image || product.image
      })
    }
    
    return stripProductVideoForReview({
      ...product,
      description: formatProductDescriptionRichText(product.description || ''),
      images,
      specs,
      skus,
      formattedSales: formatNumber(product.sales || 0)
    })
  },

  /**
   * 加载商品评价
   */
  async loadReviews() {
    if (this.data.loadingReviews || !this.data.hasMoreReviews) return
    
    this.setData({ loadingReviews: true })
    
    try {
      // 添加 showError: false 避免404时显示"资源不存在"提示
      const res = await get(`/public/shop/products/${this.data.productId}/reviews`, {
        page: this.data.reviewPage,
        per_page: 5
      }, { showError: false })
      
      const newReviews = res.data || res.list || []
      const total = res.total || 0
      
      this.setData({
        reviews: [...this.data.reviews, ...newReviews],
        reviewTotal: total,
        reviewPage: this.data.reviewPage + 1,
        hasMoreReviews: newReviews.length >= 5,
        loadingReviews: false
      })
    } catch (e) {
      console.error('加载评价失败:', e)
      this.setData({ loadingReviews: false, hasMoreReviews: false })
    }
  },

  /**
   * 轮播图切换
   */
  onSwiperChange(e) {
    this.setData({
      currentSwiper: e.detail.current
    })
  },

  /**
   * 预览图片
   */
  previewImage(e) {
    const { index } = e.currentTarget.dataset
    const { images } = this.data.product
    
    wx.previewImage({
      current: images[index],
      urls: images
    })
  },

  /**
   * 图片加载失败
   */
  onImageError(e) {
    const src = e.currentTarget.dataset.src
    console.error('[ProductDetail] 图片加载失败:', src, e.detail)
  },

  /**
   * 显示SKU选择器
   */
  showSku(e) {
    if (!featureSwitchStore.enableCommerce) return
    const mode = e.currentTarget.dataset.mode || 'both'
    console.log('[ProductDetail] showSku called, mode:', mode)
    this.setData({
      showSkuSelector: true,
      skuMode: mode
    })
  },

  /**
   * 显示SKU选择器 - 加入购物车模式
   */
  showSkuForCart() {
    if (!featureSwitchStore.enableCommerce) return
    console.log('[ProductDetail] showSkuForCart called')
    if (this.data.product && this.data.product.stock <= 0) {
      wx.showToast({ title: '商品已售罄', icon: 'none' })
      return
    }
    this.setData({
      showSkuSelector: true,
      skuMode: 'cart'
    })
  },

  /**
   * 显示SKU选择器 - 立即购买模式
   */
  showSkuForBuy() {
    if (!featureSwitchStore.enableCommerce) return
    console.log('[ProductDetail] showSkuForBuy called')
    if (this.data.product && this.data.product.stock <= 0) {
      wx.showToast({ title: '商品已售罄', icon: 'none' })
      return
    }
    this.setData({
      showSkuSelector: true,
      skuMode: 'buy'
    })
  },

  /**
   * 关闭SKU选择器
   */
  onSkuClose() {
    this.setData({ showSkuSelector: false })
  },

  /**
   * 加入购物车
   */
  async onAddCart(e) {
    if (!featureSwitchStore.enableCommerce) return
    const { product, sku, quantity, specText } = e.detail
    
    // 检查登录状态
    if (!userStore.isLoggedIn) {
      wx.navigateTo({ url: '/pages/login/index' })
      return
    }
    
    try {
      wx.showLoading({ title: '加入购物车...', mask: true })
      
      // 判断是否是默认SKU（无规格商品）
      const isDefaultSku = sku.id === product.id
      
      await post('/user/shop/cart', {
        product_id: product.id,
        sku_id: isDefaultSku ? '' : sku.id,  // 无规格商品不传 sku_id
        quantity: quantity
      })
      
      wx.hideLoading()
      wx.showToast({ title: '已加入购物车', icon: 'success' })
      
      // 更新购物车数量
      this.setData({
        cartCount: this.data.cartCount + quantity,
        showSkuSelector: false,
        selectedSkuText: specText
      })
      
      // 刷新购物车store
      this.refreshCart()
    } catch (e) {
      wx.hideLoading()
      console.error('加入购物车失败:', e)
      wx.showToast({ title: e.message || '加入购物车失败', icon: 'none' })
    }
  },

  /**
   * 立即购买
   */
  async onBuyNow(e) {
    if (!featureSwitchStore.enableCommerce) return
    console.log('[ProductDetail] onBuyNow triggered, e.detail:', JSON.stringify(e.detail))
    
    const { product, sku, quantity, specText } = e.detail || {}
    
    // 检查数据完整性
    if (!product || !sku) {
      console.error('[ProductDetail] onBuyNow missing data:', { product, sku })
      wx.showToast({ title: '请先选择规格', icon: 'none' })
      return
    }
    
    // 检查登录状态
    if (!userStore.isLoggedIn) {
      wx.navigateTo({ url: '/pages/login/index' })
      return
    }
    
    this.setData({ showSkuSelector: false })
    
    // 判断是否是默认SKU（无规格商品）
    // 如果 sku.id 等于 product.id，说明是无规格商品，不传 sku_id
    const isDefaultSku = sku.id === product.id
    
    // 跳转到订单确认页
    const orderItem = {
      product_id: product.id,
      sku_id: isDefaultSku ? '' : sku.id,  // 无规格商品不传 sku_id
      quantity: quantity || 1,
      product_name: product.name,
      product_image: sku.image || product.main_image || product.image,
      price: sku.price,
      spec_text: specText || ''
    }
    
    console.log('[ProductDetail] Navigating to confirm page with item:', JSON.stringify(orderItem))
    
    wx.navigateTo({
      url: `/packageOrder/pages/confirm/index?items=${encodeURIComponent(JSON.stringify([orderItem]))}`,
      fail: (err) => {
        console.error('[ProductDetail] Navigate to confirm failed:', err)
        wx.showToast({ title: '跳转失败', icon: 'none' })
      }
    })
  },

  /**
   * 刷新购物车
   */
  async refreshCart() {
    try {
      const res = await get('/user/shop/cart')
      const items = res.data || res.list || []
      cartStore.setItems(items)
      this.updateCartCount()
    } catch (e) {
      console.error('刷新购物车失败:', e)
    }
  },

  /**
   * 切换收藏状态
   */
  async toggleFavorite() {
    if (!userStore.isLoggedIn) {
      wx.navigateTo({ url: '/pages/login/index' })
      return
    }
    
    const { isFavorite, productId } = this.data
    
    try {
      if (isFavorite) {
        await require('../../../services/request').del(`/user/collections/${productId}`)
        wx.showToast({ title: '已取消收藏', icon: 'none' })
      } else {
        await post('/user/collections', { product_id: productId })
        wx.showToast({ title: '已收藏', icon: 'success' })
      }
      
      this.setData({ isFavorite: !isFavorite })
    } catch (e) {
      console.error('收藏操作失败:', e)
      wx.showToast({ title: '操作失败', icon: 'none' })
    }
  },

  /**
   * 跳转到购物车
   */
  goToCart() {
    if (!featureSwitchStore.enableCommerce) return
    wx.switchTab({ url: '/pages/cart/index' })
  },

  /**
   * 联系客服
   */
  contactService() {
    // 使用微信客服
    wx.openCustomerServiceChat({
      extInfo: { url: '' },
      corpId: '',
      fail: () => {
        wx.showToast({ title: '客服功能暂不可用', icon: 'none' })
      }
    })
  },

  /**
   * 查看全部评价
   */
  viewAllReviews() {
    wx.navigateTo({
      url: `/packageGoods/pages/reviews/index?product_id=${this.data.productId}`
    })
  },

  /**
   * 分享
   */
  onShareAppMessage() {
    const { product, productId } = this.data
    const promoterId = userStore.promoterId || ''
    
    let path = '/packageGoods/pages/detail/index?id=' + productId
    if (promoterId) {
      path += '&spread_id=' + promoterId
    }
    
    return {
      title: (product && product.name) || '精选好物',
      path,
      imageUrl: (product && (product.main_image || product.image)) || ''
    }
  },

  onShareTimeline() {
    const { product, productId } = this.data
    const promoterId = userStore.promoterId || ''
    
    let query = 'id=' + productId
    if (promoterId) {
      query += '&spread_id=' + promoterId
    }
    
    return {
      title: (product && product.name) || '精选好物',
      query,
      imageUrl: (product && (product.main_image || product.image)) || ''
    }
  }
})
