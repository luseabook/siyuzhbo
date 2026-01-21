// packageUser/pages/help/index.js - 帮助中心页面
const helpService = require('../../../services/help')

Page({
  data: {
    loading: true,
    categories: [],
    articles: [],
    currentCategory: '', // 空字符串表示全部
    keyword: '',
    page: 1,
    perPage: 20,
    total: 0,
    hasMore: true,
    loadingMore: false,
    searchFocused: false
  },

  onLoad() {
    this.loadData()
  },

  onPullDownRefresh() {
    this.setData({ page: 1, hasMore: true })
    this.loadData().finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.loadingMore) {
      this.loadMore()
    }
  },

  // 加载数据
  async loadData() {
    this.setData({ loading: true })
    
    try {
      const [categories, articlesRes] = await Promise.all([
        helpService.getCategories(),
        helpService.getArticles({
          category_id: this.data.currentCategory,
          keyword: this.data.keyword,
          page: 1,
          per_page: this.data.perPage
        })
      ])
      
      const articles = articlesRes.data || articlesRes || []
      const total = articlesRes.total || articles.length
      
      this.setData({
        categories,
        articles,
        total,
        page: 1,
        hasMore: articles.length >= this.data.perPage
      })
    } catch (e) {
      console.error('加载帮助中心数据失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  // 加载更多
  async loadMore() {
    if (this.data.loadingMore || !this.data.hasMore) return
    
    this.setData({ loadingMore: true })
    
    try {
      const nextPage = this.data.page + 1
      const res = await helpService.getArticles({
        category_id: this.data.currentCategory,
        keyword: this.data.keyword,
        page: nextPage,
        per_page: this.data.perPage
      })
      
      const newArticles = res.data || res || []
      
      this.setData({
        articles: [...this.data.articles, ...newArticles],
        page: nextPage,
        hasMore: newArticles.length >= this.data.perPage
      })
    } catch (e) {
      console.error('加载更多失败:', e)
    } finally {
      this.setData({ loadingMore: false })
    }
  },

  // 搜索输入
  onSearchInput(e) {
    this.setData({ keyword: e.detail.value })
  },

  // 搜索聚焦
  onSearchFocus() {
    this.setData({ searchFocused: true })
  },

  // 搜索失焦
  onSearchBlur() {
    this.setData({ searchFocused: false })
  },

  // 执行搜索
  onSearch() {
    this.setData({ page: 1, hasMore: true })
    this.loadArticles()
  },

  // 清除搜索
  onClearSearch() {
    this.setData({ keyword: '', page: 1, hasMore: true })
    this.loadArticles()
  },

  // 切换分类
  onCategoryChange(e) {
    const categoryId = e.currentTarget.dataset.id || ''
    if (categoryId === this.data.currentCategory) return
    
    this.setData({
      currentCategory: categoryId,
      page: 1,
      hasMore: true
    })
    this.loadArticles()
  },

  // 加载文章列表
  async loadArticles() {
    this.setData({ loading: true })
    
    try {
      const res = await helpService.getArticles({
        category_id: this.data.currentCategory,
        keyword: this.data.keyword,
        page: 1,
        per_page: this.data.perPage
      })
      
      const articles = res.data || res || []
      const total = res.total || articles.length
      
      this.setData({
        articles,
        total,
        page: 1,
        hasMore: articles.length >= this.data.perPage
      })
    } catch (e) {
      console.error('加载文章列表失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  // 跳转文章详情
  goToDetail(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({
      url: `/packageUser/pages/help/detail?id=${id}`
    })
  },

  // 跳转用户协议
  goToAgreement() {
    wx.navigateTo({
      url: '/packageUser/pages/help/agreement'
    })
  },

  // 跳转隐私政策
  goToPrivacy() {
    wx.navigateTo({
      url: '/packageUser/pages/help/privacy'
    })
  },

  // 高亮搜索关键词
  highlightKeyword(text, keyword) {
    if (!keyword || !text) return text
    const regex = new RegExp(`(${keyword})`, 'gi')
    return text.replace(regex, '<span class="highlight">$1</span>')
  }
})
