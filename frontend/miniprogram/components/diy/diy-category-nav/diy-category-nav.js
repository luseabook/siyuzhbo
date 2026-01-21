/**
 * DIY分类导航组件
 * 支持网格/滚动布局，可配置列数和样式
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 分类导航配置
    config: {
      type: Object,
      value: {
        list: [],
        layout: 'grid', // grid | scroll
        columns: 5,
        showBackground: true,
        iconSize: 88,
        iconRadius: 50 // 百分比，50为圆形
      }
    }
  },

  methods: {
    /**
     * 分类点击事件
     */
    onCategoryTap(e) {
      const { item, index } = e.currentTarget.dataset
      
      // 只触发事件，由父组件处理跳转逻辑
      this.triggerEvent('tap', { item, index })
    },

    /**
     * 处理导航跳转
     */
    handleNavigation(item) {
      // 自定义链接
      if (item.url) {
        if (item.url.startsWith('http://') || item.url.startsWith('https://')) {
          wx.navigateTo({
            url: `/pages/webview/index?url=${encodeURIComponent(item.url)}`
          })
        } else if (item.linkType === 'switchTab') {
          wx.switchTab({ url: item.url })
        } else {
          wx.navigateTo({
            url: item.url,
            fail: () => {
              wx.switchTab({ url: item.url })
            }
          })
        }
        return
      }
      
      // 默认跳转到分类商品列表
      if (item.id) {
        wx.navigateTo({
          url: `/packageGoods/pages/list/index?category_id=${item.id}`
        })
      }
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
