// pages/webview/index.js - 内嵌网页
Page({
  data: {
    url: '',
    title: '加载中...',
    loading: true
  },

  onLoad(options) {
    if (options.url) {
      const url = decodeURIComponent(options.url)
      this.setData({ url })
    } else {
      wx.showToast({ title: '链接无效', icon: 'none' })
      setTimeout(() => wx.navigateBack(), 1500)
    }

    if (options.title) {
      wx.setNavigationBarTitle({ title: decodeURIComponent(options.title) })
    }
  },

  onWebviewLoad() {
    this.setData({ loading: false })
  },

  onWebviewError(e) {
    console.error('网页加载失败:', e.detail)
    this.setData({ loading: false })
    wx.showToast({ title: '页面加载失败', icon: 'none' })
  },

  onShareAppMessage() {
    return {
      title: this.data.title || '分享链接',
      path: `/pages/webview/index?url=${encodeURIComponent(this.data.url)}`
    }
  }
})
