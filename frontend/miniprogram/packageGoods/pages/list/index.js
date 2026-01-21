// packageGoods/pages/list/index.js - 商品列表页
// Requirements: 4.3, 4.4, 4.5 - 商品列表展示、排序功能、搜索功能
const { get } = require('../../../services/request')

Page({
  data: {
    loading: true,
    products: [],
    page: 1,
    perPage: 10,
    hasMore: true,
    loadingMore: false,
    refreshing: false,
    
    // 筛选条件
    categoryId: '',
    categoryName: '',
    keyword: '',
    
    // 排序
    sortOptions: [
      { key: 'default', label: '综合' },
      { key: 'sales', label: '销量' },
      { key: 'price_asc', label: '价格升序' },
      { key: 'price_desc', label: '价格降序' },
      { key: 'newest', label: '最新' }
    ],
    currentSort: 'default',
    
    // 价格排序状态
    priceSort: '', // '' | 'asc' | 'desc'
    
    // 显示模式
    viewMode: 'grid' // grid | list
  },

  onLoad(options) {
    const { category_id, category_name, keyword } = options
    
    this.setData({
      categoryId: category_id || '',
      categoryName: category_name ? decodeURIComponent(category_name) : '',
      keyword: keyword ? decodeURIComponent(keyword) : ''
    })
    
    // 设置导航栏标题
    if (this.data.categoryName) {
      wx.setNavigationBarTitle({ title: this.data.categoryName })
    } else if (this.data.keyword) {
      wx.setNavigationBarTitle({ title: `搜索: ${this.data.keyword}` })
    }
    
    this.loadProducts()
  },

  onPullDownRefresh() {
    this.setData({ refreshing: true })
    this.resetAndLoadProducts().finally(() => {
      wx.stopPullDownRefresh()
      this.setData({ refreshing: false })
    })
  },

  onReachBottom() {
    this.loadProducts()
  },

  /**
   * 重置并加载商品
   */
  async resetAndLoadProducts() {
    this.setData({
      products: [],
      page: 1,
      hasMore: true,
      loading: true
    })
    return this.loadProducts()
  },

  /**
   * 加载商品列表
   */
  async loadProducts() {
    if (this.data.loadingMore || (!this.data.loading && !this.data.hasMore)) return
    
    if (!this.data.loading) {
      this.setData({ loadingMore: true })
    }
    
    try {
      const params = {
        page: this.data.page,
        per_page: this.data.perPage
      }
      
      // 分类筛选
      if (this.data.categoryId) {
        params.category_id = this.data.categoryId
      }
      
      // 关键词搜索
      if (this.data.keyword) {
        params.keyword = this.data.keyword
      }
      
      // 排序
      const sortMap = {
        'default': {},
        'sales': { sort_by: 'sales', sort_order: 'desc' },
        'price_asc': { sort_by: 'price', sort_order: 'asc' },
        'price_desc': { sort_by: 'price', sort_order: 'desc' },
        'newest': { sort_by: 'created_at', sort_order: 'desc' }
      }
      
      Object.assign(params, sortMap[this.data.currentSort] || {})
      
      const res = await get('/products', params)
      const newProducts = res.data || res.list || []
      
      this.setData({
        products: this.data.page === 1 ? newProducts : [...this.data.products, ...newProducts],
        page: this.data.page + 1,
        hasMore: newProducts.length >= this.data.perPage,
        loading: false,
        loadingMore: false
      })
    } catch (e) {
      console.error('加载商品失败:', e)
      this.setData({ 
        loading: false, 
        loadingMore: false 
      })
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },

  /**
   * 切换排序
   */
  onSortChange(e) {
    const { key } = e.currentTarget.dataset
    
    // 处理价格排序的切换逻辑
    if (key === 'price') {
      let newPriceSort = 'asc'
      if (this.data.priceSort === 'asc') {
        newPriceSort = 'desc'
      } else if (this.data.priceSort === 'desc') {
        newPriceSort = ''
      }
      
      this.setData({
        priceSort: newPriceSort,
        currentSort: newPriceSort ? `price_${newPriceSort}` : 'default'
      })
    } else {
      this.setData({
        currentSort: key,
        priceSort: ''
      })
    }
    
    this.resetAndLoadProducts()
  },

  /**
   * 切换显示模式
   */
  toggleViewMode() {
    this.setData({
      viewMode: this.data.viewMode === 'grid' ? 'list' : 'grid'
    })
  },

  /**
   * 跳转到搜索页
   */
  goToSearch() {
    wx.navigateTo({ url: '/packageGoods/pages/search/index' })
  },

  /**
   * 跳转到商品详情
   */
  goToProduct(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({ url: `/packageGoods/pages/detail/index?id=${id}` })
  },

  /**
   * 分享
   */
  onShareAppMessage() {
    const { categoryName, keyword } = this.data
    let title = '精选好物'
    let path = '/packageGoods/pages/list/index'
    
    if (categoryName) {
      title = categoryName
      path += `?category_id=${this.data.categoryId}&category_name=${encodeURIComponent(categoryName)}`
    } else if (keyword) {
      title = `搜索: ${keyword}`
      path += `?keyword=${encodeURIComponent(keyword)}`
    }
    
    return { title, path }
  }
})
