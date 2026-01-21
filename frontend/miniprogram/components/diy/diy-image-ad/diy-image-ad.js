/**
 * DIY图片广告组件
 * 支持单图/多图布局，可配置间距和圆角
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 图片广告配置
    config: {
      type: Object,
      value: {
        image: '',
        url: '',
        linkType: '',
        height: 200,
        borderRadius: 16,
        // 多图模式
        layout: 'single', // single | row | column
        list: [],
        gap: 10
      }
    }
  },

  methods: {
    /**
     * 图片点击事件
     */
    onImageTap(e) {
      const { item, index } = e.currentTarget.dataset
      const { config } = this.properties
      
      // 单图模式
      if (config.layout === 'single' || !config.list || config.list.length === 0) {
        this.triggerEvent('tap', { 
          image: config.image, 
          url: config.url,
          index: 0 
        })
        return
      }
      
      // 多图模式 - 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('tap', { item, index })
    },

    /**
     * 处理导航跳转
     */
    handleNavigation(url, linkType) {
      if (!url) return
      
      // 外部链接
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
      
      // 小程序内部页面
      if (linkType === 'switchTab') {
        wx.switchTab({ url })
      } else if (linkType === 'reLaunch') {
        wx.reLaunch({ url })
      } else {
        wx.navigateTo({
          url,
          fail: () => {
            wx.switchTab({ url })
          }
        })
      }
    },

    /**
     * 图片加载完成
     */
    onImageLoad(e) {
      this.triggerEvent('imageload', e.detail)
    },

    /**
     * 图片加载失败
     */
    onImageError(e) {
      const { index } = e.currentTarget.dataset
      this.triggerEvent('imageerror', { index, error: e.detail })
    }
  }
})
