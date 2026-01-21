// pages/category/index.js - 分类页面
// Requirements: 4.1, 4.2 - 分类树展示、分类筛选商品
const { get } = require('../../services/request')

Page({
  data: {
    loading: true,
    categories: [],           // 一级分类列表
    currentCategoryId: '',    // 当前选中的一级分类ID
    subCategories: [],        // 二级分类列表
    currentSubCategoryId: '', // 当前选中的二级分类ID（空表示全部）
    products: [],
    page: 1,
    perPage: 10,
    hasMore: true,
    loadingMore: false,
    refreshing: false
  },

  onLoad() {
    this.loadCategories()
  },

  onShow() {
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 1 })
    }
  },

  onPullDownRefresh() {
    this.setData({ refreshing: true })
    this.loadCategories().finally(() => {
      wx.stopPullDownRefresh()
      this.setData({ refreshing: false })
    })
  },

  /**
   * 加载分类列表
   */
  async loadCategories() {
    try {
      const res = await get('/public/shop/categories')
      // 处理不同的返回格式
      let categories = []
      if (Array.isArray(res)) {
        categories = res
      } else if (res && Array.isArray(res.data)) {
        categories = res.data
      } else if (res && res.data && Array.isArray(res.data.list)) {
        categories = res.data.list
      } else if (res && Array.isArray(res.list)) {
        categories = res.list
      }
      
      // 处理分类数据，支持层级结构
      const processedCategories = this.processCategories(categories)
      
      const firstCategory = processedCategories[0]
      this.setData({
        categories: processedCategories,
        currentCategoryId: (firstCategory && firstCategory.id) || '',
        subCategories: (firstCategory && firstCategory.children) || [],
        currentSubCategoryId: '',
        loading: false
      })
      
      if (processedCategories.length > 0) {
        this.resetAndLoadProducts()
      }
    } catch (e) {
      console.error('加载分类失败:', e)
      this.setData({ loading: false })
      wx.showToast({ title: '加载分类失败', icon: 'none' })
    }
  },

  /**
   * 处理分类数据，构建层级结构
   */
  processCategories(categories) {
    // 确保是数组
    if (!Array.isArray(categories)) {
      console.warn('categories 不是数组:', categories)
      return []
    }
    
    // 如果已经是层级结构，直接返回
    if (categories.length > 0 && categories.some(function(c) { return c.children && c.children.length > 0 })) {
      return categories
    }
    
    // 构建层级结构
    const categoryMap = new Map()
    const rootCategories = []
    
    // 先将所有分类放入map
    categories.forEach(cat => {
      categoryMap.set(cat.id, { ...cat, children: [] })
    })
    
    // 构建树形结构
    categories.forEach(cat => {
      const category = categoryMap.get(cat.id)
      if (!cat.parent_id || cat.parent_id === '0' || cat.parent_id === 0) {
        rootCategories.push(category)
      } else {
        const parent = categoryMap.get(cat.parent_id)
        if (parent) {
          parent.children.push(category)
        } else {
          // 如果找不到父级，作为根分类
          rootCategories.push(category)
        }
      }
    })
    
    return rootCategories
  },

  /**
   * 选择一级分类
   */
  selectCategory(e) {
    const { id } = e.currentTarget.dataset
    if (id === this.data.currentCategoryId) return
    
    const category = this.data.categories.find(c => c.id === id)
    
    this.setData({
      currentCategoryId: id,
      subCategories: (category && category.children) || [],
      currentSubCategoryId: ''
    })
    
    this.resetAndLoadProducts()
  },

  /**
   * 选择二级分类
   */
  selectSubCategory(e) {
    const { id } = e.currentTarget.dataset
    if (id === this.data.currentSubCategoryId) return
    
    this.setData({
      currentSubCategoryId: id
    })
    
    this.resetAndLoadProducts()
  },

  /**
   * 重置并加载商品
   */
  resetAndLoadProducts() {
    this.setData({
      products: [],
      page: 1,
      hasMore: true
    })
    this.loadProducts()
  },

  /**
   * 加载商品列表
   */
  async loadProducts() {
    if (this.data.loadingMore || !this.data.hasMore) return
    
    this.setData({ loadingMore: true })
    
    try {
      // 确定要查询的分类ID
      const categoryId = this.data.currentSubCategoryId || this.data.currentCategoryId
      
      const res = await get('/public/shop/products', {
        category_id: categoryId,
        page: this.data.page,
        per_page: this.data.perPage
      })
      
      const newProducts = res.data || res.list || []
      const total = res.total || 0
      
      this.setData({
        products: [...this.data.products, ...newProducts],
        page: this.data.page + 1,
        hasMore: newProducts.length >= this.data.perPage,
        loadingMore: false
      })
    } catch (e) {
      console.error('加载商品失败:', e)
      this.setData({ loadingMore: false })
      wx.showToast({ title: '加载商品失败', icon: 'none' })
    }
  },

  /**
   * 滚动到底部加载更多
   */
  onReachBottom() {
    this.loadProducts()
  },

  /**
   * 跳转到商品详情
   */
  goToProduct(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({ url: `/packageGoods/pages/detail/index?id=${id}` })
  },

  /**
   * 跳转到搜索页
   */
  goToSearch() {
    wx.navigateTo({ url: '/packageGoods/pages/search/index' })
  }
})
