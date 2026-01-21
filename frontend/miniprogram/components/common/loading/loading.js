/**
 * 加载状态组件
 * 支持全屏加载和内联加载两种模式
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 是否显示
    show: {
      type: Boolean,
      value: true
    },
    // 加载类型：circular | spinner
    type: {
      type: String,
      value: 'circular'
    },
    // 加载图标颜色
    color: {
      type: String,
      value: '#ff4d4f'
    },
    // 加载图标大小
    size: {
      type: String,
      value: '30px'
    },
    // 加载文字
    text: {
      type: String,
      value: ''
    },
    // 是否垂直排列
    vertical: {
      type: Boolean,
      value: true
    },
    // 是否全屏显示
    fullscreen: {
      type: Boolean,
      value: false
    },
    // 是否显示遮罩层
    showMask: {
      type: Boolean,
      value: true
    }
  },

  data: {},

  methods: {}
})
