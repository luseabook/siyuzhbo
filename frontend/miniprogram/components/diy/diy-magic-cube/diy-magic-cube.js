/**
 * DIY魔方组件
 * 支持多种布局模式（1x2, 2x2, 1x3, 3x3）
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        layout: '2x2',
        gap: 4,
        list: []
      }
    }
  },

  computed: {
    layoutClass() {
      return `layout-${this.data.config.layout || '2x2'}`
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
