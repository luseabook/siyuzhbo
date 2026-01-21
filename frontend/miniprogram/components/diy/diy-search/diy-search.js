/**
 * DIY搜索框组件
 * 支持占位文字、背景色、圆角等配置
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        placeholder: '搜索商品',
        backgroundColor: '#f5f5f5',
        borderRadius: 36,
        textAlign: 'left',
        height: 72
      }
    }
  },

  methods: {
    /**
     * 点击搜索框跳转到搜索页面
     */
    onTap() {
      this.triggerEvent('tap')
      wx.navigateTo({
        url: '/packageGoods/pages/search/index',
        fail: () => {
          wx.showToast({ title: '搜索页面不存在', icon: 'none' })
        }
      })
    }
  }
})
