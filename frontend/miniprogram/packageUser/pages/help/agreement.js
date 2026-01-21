// packageUser/pages/help/agreement.js - 用户协议页面
const helpService = require('../../../services/help')

Page({
  data: {
    loading: true,
    title: '用户协议',
    content: ''
  },

  onLoad() {
    this.loadAgreement()
  },

  // 加载用户协议
  async loadAgreement() {
    this.setData({ loading: true })
    
    try {
      const data = await helpService.getUserAgreement()
      
      this.setData({
        title: data.title || '用户协议',
        content: data.content || ''
      })
      
      // 设置页面标题
      wx.setNavigationBarTitle({ title: data.title || '用户协议' })
    } catch (e) {
      console.error('加载用户协议失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  }
})
