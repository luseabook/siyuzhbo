/**
 * 空状态组件
 * 用于展示列表为空、搜索无结果等空状态
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 图标名称（使用vant图标）
    icon: {
      type: String,
      value: 'info-o'
    },
    // 图标大小
    iconSize: {
      type: String,
      value: '120px'
    },
    // 图标颜色
    iconColor: {
      type: String,
      value: '#dcdee0'
    },
    // 自定义图片地址
    image: {
      type: String,
      value: ''
    },
    // 图片大小
    imageSize: {
      type: Number,
      value: 200
    },
    // 描述文字
    description: {
      type: String,
      value: '暂无数据'
    },
    // 是否显示操作按钮
    showAction: {
      type: Boolean,
      value: false
    },
    // 操作按钮文字
    actionText: {
      type: String,
      value: '去看看'
    },
    // 操作按钮类型
    actionType: {
      type: String,
      value: 'primary'
    },
    // 顶部内边距
    paddingTop: {
      type: Number,
      value: 100
    }
  },

  data: {},

  methods: {
    /**
     * 操作按钮点击事件
     */
    onActionTap() {
      this.triggerEvent('action')
    }
  }
})
