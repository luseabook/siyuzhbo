/**
 * DIY导航菜单组件
 * 支持多行多列布局，图标和文字显示
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        columns: 4,
        rows: 2,
        iconSize: 88,
        showText: true,
        list: []
      }
    }
  },

  methods: {
    onItemTap(e) {
      const { item, index } = e.currentTarget.dataset
      this.triggerEvent('tap', { item, index })
      
      if (item && item.url) {
        this.handleNavigation(item.url, item.linkType)
      }
    },

    handleNavigation(url, linkType) {
      if (!url) return
      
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
      
      if (linkType === 'switchTab') {
        wx.switchTab({ url })
      } else {
        wx.navigateTo({
          url,
          fail: () => {
            wx.switchTab({ url })
          }
        })
      }
    }
  }
})
