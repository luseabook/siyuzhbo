/**
 * DIY轮播图组件
 * 支持自动播放、指示点、自定义间隔等配置
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 轮播图配置
    config: {
      type: Object,
      value: {
        list: [],
        showDots: true,
        autoplay: true,
        interval: 3000,
        circular: true,
        height: 360
      }
    }
  },

  data: {
    current: 0,
    autoHeight: 0 // 自动计算的高度
  },

  methods: {
    /**
     * 轮播切换事件
     */
    onChange(e) {
      this.setData({ current: e.detail.current })
    },

    /**
     * 轮播项点击事件
     */
    onItemTap(e) {
      const { item, index } = e.currentTarget.dataset
      
      // 只触发事件，由父组件处理跳转逻辑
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
     * 图片加载完成 - 自动计算高度
     */
    onImageLoad(e) {
      const { width, height } = e.detail
      // 计算图片在屏幕上的实际高度（考虑左右边距48rpx）
      // 屏幕宽度 - 边距 = 实际显示宽度
      const systemInfo = wx.getSystemInfoSync()
      const screenWidth = systemInfo.windowWidth
      const displayWidth = screenWidth - 24 // 24rpx = 约12px边距
      const ratio = height / width
      const displayHeight = displayWidth * ratio
      
      // 只在第一张图片加载时设置高度，或者取最大高度
      if (!this.data.autoHeight || displayHeight > this.data.autoHeight) {
        // 转换为rpx (1px = 2rpx)
        const heightRpx = Math.round(displayHeight * 2)
        // 限制最大高度为600rpx，最小200rpx
        const finalHeight = Math.min(Math.max(heightRpx, 200), 600)
        this.setData({ autoHeight: finalHeight })
      }
      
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
