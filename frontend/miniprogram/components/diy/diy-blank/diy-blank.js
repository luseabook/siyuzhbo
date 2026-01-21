/**
 * DIY空白组件
 * 支持高度、背景色配置
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    config: {
      type: Object,
      value: {
        height: 20,
        backgroundColor: 'transparent'
      }
    }
  }
})
