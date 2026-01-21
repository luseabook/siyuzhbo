// packageUser/pages/help/privacy.js - 隐私政策页面
const helpService = require('../../../services/help')

Page({
  data: {
    loading: true,
    title: '隐私政策',
    content: ''
  },

  onLoad() {
    this.loadPrivacy()
  },

  // 加载隐私政策
  async loadPrivacy() {
    this.setData({ loading: true })
    
    try {
      const data = await helpService.getPrivacyPolicy()
      
      this.setData({
        title: data.title || '隐私政策',
        content: data.content || ''
      })
      
      // 设置页面标题
      wx.setNavigationBarTitle({ title: data.title || '隐私政策' })
    } catch (e) {
      console.error('加载隐私政策失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  }
})
