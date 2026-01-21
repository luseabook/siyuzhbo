// packageGoods/pages/search/index.js - 搜索页面
// Requirements: 4.3 - 搜索功能
const { get } = require('../../../services/request')

const HISTORY_KEY = 'search_history'
const MAX_HISTORY = 10

Page({
  data: {
    keyword: '',
    searching: false,
    showResult: false,
    
    // 搜索历史
    historyList: [],
    
    // 热门搜索
    hotList: [],
    
    // 搜索结果
    products: [],
    page: 1,
    perPage: 10,
    hasMore: true,
    loadingMore: false
  },

  onLoad() {
    this.loadHistory()
    this.loadHotSearch()
  },

  onShow() {
    // 聚焦搜索框
    this.setData({ focus: true })
  },

  /**
   * 加载搜索历史
   */
  loadHistory() {
    const history = wx.getStorageSync(HISTORY_KEY) || []
    this.setData({ historyList: history })
  },

  /**
   * 保存搜索历史
   */
  saveHistory(keyword) {
    if (!keyword.trim()) return
    
    let history = wx.getStorageSync(HISTORY_KEY) || []
    
    // 移除重复项
    history = history.filter(item => item !== keyword)
    
    // 添加到开头
    history.unshift(keyword)
    
    // 限制数量
    if (history.length > MAX_HISTORY) {
      history = history.slice(0, MAX_HISTORY)
    }
    
    wx.setStorageSync(HISTORY_KEY, history)
    this.setData({ historyList: history })
  },

  /**
   * 清空搜索历史
   */
  clearHistory() {
    wx.showModal({
      title: '提示',
      content: '确定要清空搜索历史吗？',
      success: (res) => {
        if (res.confirm) {
          wx.removeStorageSync(HISTORY_KEY)
          this.setData({ historyList: [] })
        }
      }
    })
  },

  /**
   * 加载热门搜索
   */
  async loadHotSearch() {
    try {
      const res = await get('/public/shop/products/hot-search', {}, { showError: false })
      const hotList = res.data || res || []
      this.setData({ hotList })
    } catch (e) {
      // 热门搜索加载失败不影响使用
      console.log('热门搜索加载失败:', e)
    }
  },

  /**
   * 输入框变化
   */
  onInput(e) {
    const keyword = e.detail.value
    this.setData({ keyword })
    
    // 清空关键词时返回搜索首页
    if (!keyword.trim()) {
      this.setData({
        showResult: false,
        products: [],
        page: 1,
        hasMore: true
      })
    }
  },

  /**
   * 清空输入
   */
  onClear() {
    this.setData({
      keyword: '',
      showResult: false,
      products: [],
      page: 1,
      hasMore: true
    })
  },

  /**
   * 取消搜索
   */
  onCancel() {
    wx.navigateBack()
  },

  /**
   * 确认搜索
   */
  onConfirm() {
    const keyword = this.data.keyword.trim()
    if (!keyword) {
      wx.showToast({ title: '请输入搜索关键词', icon: 'none' })
      return
    }
    
    this.doSearch(keyword)
  },

  /**
   * 点击历史/热门关键词
   */
  onKeywordTap(e) {
    const { keyword } = e.currentTarget.dataset
    this.setData({ keyword })
    this.doSearch(keyword)
  },

  /**
   * 执行搜索
   */
  doSearch(keyword) {
    this.saveHistory(keyword)
    
    this.setData({
      keyword,
      showResult: true,
      products: [],
      page: 1,
      hasMore: true,
      searching: true
    })
    
    this.loadProducts()
  },

  /**
   * 加载商品列表
   */
  async loadProducts() {
    if (this.data.loadingMore || (!this.data.searching && !this.data.hasMore)) return
    
    if (!this.data.searching) {
      this.setData({ loadingMore: true })
    }
    
    try {
      const res = await get('/public/shop/products', {
        keyword: this.data.keyword,
        page: this.data.page,
        per_page: this.data.perPage
      })
      
      const newProducts = res.data || res.list || []
      
      // 高亮关键词
      const highlightedProducts = this.highlightKeyword(newProducts, this.data.keyword)
      
      this.setData({
        products: this.data.page === 1 ? highlightedProducts : [...this.data.products, ...highlightedProducts],
        page: this.data.page + 1,
        hasMore: newProducts.length >= this.data.perPage,
        searching: false,
        loadingMore: false
      })
    } catch (e) {
      console.error('搜索失败:', e)
      this.setData({ 
        searching: false, 
        loadingMore: false 
      })
      wx.showToast({ title: '搜索失败', icon: 'none' })
    }
  },

  /**
   * 高亮关键词
   */
  highlightKeyword(products, keyword) {
    if (!keyword) return products
    
    return products.map(product => ({
      ...product,
      highlightName: this.createHighlightText(product.name, keyword)
    }))
  },

  /**
   * 创建高亮文本数组
   */
  createHighlightText(text, keyword) {
    if (!text || !keyword) return [{ text, highlight: false }]
    
    const result = []
    const lowerText = text.toLowerCase()
    const lowerKeyword = keyword.toLowerCase()
    let lastIndex = 0
    let index = lowerText.indexOf(lowerKeyword)
    
    while (index !== -1) {
      // 添加非高亮部分
      if (index > lastIndex) {
        result.push({
          text: text.substring(lastIndex, index),
          highlight: false
        })
      }
      
      // 添加高亮部分
      result.push({
        text: text.substring(index, index + keyword.length),
        highlight: true
      })
      
      lastIndex = index + keyword.length
      index = lowerText.indexOf(lowerKeyword, lastIndex)
    }
    
    // 添加剩余部分
    if (lastIndex < text.length) {
      result.push({
        text: text.substring(lastIndex),
        highlight: false
      })
    }
    
    return result
  },

  /**
   * 滚动到底部
   */
  onReachBottom() {
    if (this.data.showResult) {
      this.loadProducts()
    }
  },

  /**
   * 跳转到商品详情
   */
  goToProduct(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({ url: `/packageGoods/pages/detail/index?id=${id}` })
  },

  /**
   * 跳转到商品列表（带搜索关键词）
   */
  goToList() {
    const keyword = this.data.keyword.trim()
    if (!keyword) return
    
    wx.redirectTo({
      url: `/packageGoods/pages/list/index?keyword=${encodeURIComponent(keyword)}`
    })
  }
})
