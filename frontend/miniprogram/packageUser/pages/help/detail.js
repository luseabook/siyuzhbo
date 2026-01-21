// packageUser/pages/help/detail.js - 文章详情页面
const helpService = require('../../../services/help')

Page({
  data: {
    loading: true,
    article: null,
    articleId: ''
  },

  onLoad(options) {
    const { id } = options
    if (!id) {
      wx.showToast({ title: '参数错误', icon: 'none' })
      setTimeout(() => wx.navigateBack(), 1500)
      return
    }
    
    this.setData({ articleId: id })
    this.loadArticle()
  },

  onShareAppMessage() {
    const { article } = this.data
    return {
      title: (article && article.title) || '帮助文章',
      path: '/packageUser/pages/help/detail?id=' + this.data.articleId
    }
  },

  // 加载文章详情
  async loadArticle() {
    this.setData({ loading: true })
    
    try {
      const article = await helpService.getArticleDetail(this.data.articleId)
      
      if (!article) {
        wx.showToast({ title: '文章不存在', icon: 'none' })
        setTimeout(() => wx.navigateBack(), 1500)
        return
      }
      
      // 设置页面标题
      wx.setNavigationBarTitle({ title: article.title || '文章详情' })
      
      this.setData({ article })
    } catch (e) {
      console.error('加载文章详情失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  // 格式化日期
  formatDate(dateStr) {
    if (!dateStr) return ''
    const date = new Date(dateStr)
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  }
})
