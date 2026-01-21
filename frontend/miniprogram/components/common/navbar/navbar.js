/**
 * 自定义导航栏组件
 * 支持自定义标题、返回按钮、首页按钮等
 */
Component({
  options: {
    multipleSlots: true,
    addGlobalClass: true
  },

  properties: {
    // 导航栏标题
    title: {
      type: String,
      value: ''
    },
    // 是否显示返回按钮
    showBack: {
      type: Boolean,
      value: true
    },
    // 是否显示首页按钮
    showHome: {
      type: Boolean,
      value: false
    },
    // 是否固定在顶部
    fixed: {
      type: Boolean,
      value: true
    },
    // 文字颜色
    textColor: {
      type: String,
      value: '#333333'
    },
    // 背景颜色
    bgColor: {
      type: String,
      value: '#ffffff'
    },
    // 返回按钮点击时的delta值
    delta: {
      type: Number,
      value: 1
    }
  },

  data: {
    statusBarHeight: 20,
    navBarHeight: 44
  },

  lifetimes: {
    attached() {
      this.initNavBarInfo()
    }
  },

  methods: {
    /**
     * 初始化导航栏信息
     */
    initNavBarInfo() {
      try {
        const systemInfo = wx.getSystemInfoSync()
        const menuButtonInfo = wx.getMenuButtonBoundingClientRect()
        
        // 状态栏高度
        const statusBarHeight = systemInfo.statusBarHeight || 20
        
        // 导航栏高度 = 胶囊按钮高度 + 上下间距
        const navBarHeight = (menuButtonInfo.top - statusBarHeight) * 2 + menuButtonInfo.height
        
        this.setData({
          statusBarHeight,
          navBarHeight: navBarHeight || 44
        })
      } catch (e) {
        console.error('获取导航栏信息失败:', e)
        // 使用默认值
        this.setData({
          statusBarHeight: 20,
          navBarHeight: 44
        })
      }
    },

    /**
     * 左侧按钮点击事件
     */
    onLeftTap() {
      if (this.properties.showBack) {
        this.goBack()
      } else if (this.properties.showHome) {
        this.goHome()
      }
      this.triggerEvent('leftTap')
    },

    /**
     * 返回上一页
     */
    goBack() {
      const pages = getCurrentPages()
      if (pages.length > 1) {
        wx.navigateBack({
          delta: this.properties.delta,
          fail: () => {
            // 返回失败时跳转首页
            this.goHome()
          }
        })
      } else {
        // 没有上一页时跳转首页
        this.goHome()
      }
    },

    /**
     * 跳转首页
     */
    goHome() {
      wx.switchTab({
        url: '/pages/index/index'
      })
    },

    /**
     * 获取导航栏总高度（供外部使用）
     */
    getNavBarHeight() {
      return this.data.statusBarHeight + this.data.navBarHeight
    }
  }
})
