/**
 * DIY标题组件
 * 支持标题文字、字体大小、颜色、对齐方式等配置
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        text: '标题文字',
        fontSize: 32,
        fontWeight: 'bold',
        color: '#333333',
        textAlign: 'left',
        showMore: false,
        moreText: '查看更多',
        moreUrl: '',
        padding: 24
      }
    }
  },

  methods: {
    /**
     * 点击查看更多
     */
    onMoreTap() {
      const { moreUrl } = this.data.config
      if (!moreUrl) return

      this.triggerEvent('moretap', { url: moreUrl })
      
      if (moreUrl.startsWith('http://') || moreUrl.startsWith('https://')) {
        wx.navigateTo({
          url: `/pages/webview/index?url=${encodeURIComponent(moreUrl)}`
        })
      } else {
        wx.navigateTo({
          url: moreUrl,
          fail: () => {
            wx.switchTab({ url: moreUrl })
          }
        })
      }
    }
  }
})
