/**
 * DIY分割线组件
 * 支持线条样式、颜色、高度、边距配置
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        style: 'solid',
        color: '#eeeeee',
        height: 1,
        margin: 24
      }
    }
  }
})
