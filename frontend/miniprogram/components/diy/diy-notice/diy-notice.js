/**
 * DIY公告栏组件
 * 支持垂直滚动和横向滚动两种模式
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 公告配置
    config: {
      type: Object,
      value: {
        list: [],
        icon: 'volume-o',
        iconColor: '#ff4d4f',
        backgroundColor: '#fff8f8',
        textColor: '#666666',
        scrollDirection: 'vertical', // vertical | horizontal
        speed: 3000, // 垂直滚动间隔
        showIcon: true
      }
    }
  },

  data: {
    currentIndex: 0
  },

  methods: {
    /**
     * 垂直滚动切换
     */
    onSwiperChange(e) {
      this.setData({ currentIndex: e.detail.current })
    },

    /**
     * 公告点击事件
     */
    onNoticeTap(e) {
      const { item, index } = e.currentTarget.dataset
      
      this.triggerEvent('tap', { item, index })
      
      // 处理跳转
      if (item && item.url) {
        this.handleNavigation(item.url, item.linkType)
      }
    },

    /**
     * 处理导航跳转
     */
    handleNavigation(url, linkType) {
      // 确保 url 是字符串
      if (!url || typeof url !== 'string') return
      
      // 外部链接
      if (url.startsWith('http://') || url.startsWith('https://')) {
        wx.navigateTo({
          url: `/pages/webview/index?url=${encodeURIComponent(url)}`
        })
        return
      }
      
      // 小程序内部页面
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
