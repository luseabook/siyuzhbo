/**
 * 骨架屏组件
 * 支持预设模板和自定义骨架屏
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 是否显示骨架屏
    loading: {
      type: Boolean,
      value: true
    },
    // 骨架屏类型：product-list | product-detail | order-list | article-list | custom
    type: {
      type: String,
      value: 'custom'
    },
    // 行数（用于列表类型）
    rowCount: {
      type: Number,
      value: 3
    },
    // 是否显示动画
    animate: {
      type: Boolean,
      value: true
    },
    // 自定义行配置（用于custom类型）
    // 格式：[{ width: '100%', height: '32rpx', marginBottom: '24rpx', round: false }]
    rows: {
      type: Array,
      value: [
        { width: '100%', height: '32rpx' },
        { width: '80%', height: '32rpx' },
        { width: '60%', height: '32rpx' }
      ]
    }
  },

  data: {},

  methods: {}
})
