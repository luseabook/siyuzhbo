/**
 * 优惠券卡片组件
 * 支持领取、使用、选择等多种场景
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 优惠券数据
    coupon: {
      type: Object,
      value: {}
    },
    // 状态：available(可领取) | unused(未使用) | used(已使用) | expired(已过期)
    status: {
      type: String,
      value: 'unused'
    },
    // 是否显示操作按钮
    showAction: {
      type: Boolean,
      value: true
    },
    // 操作按钮文字
    actionText: {
      type: String,
      value: ''
    },
    // 是否禁用
    disabled: {
      type: Boolean,
      value: false
    },
    // 是否可选择（用于订单页）
    selectable: {
      type: Boolean,
      value: false
    },
    // 是否选中
    selected: {
      type: Boolean,
      value: false
    }
  },

  data: {},

  methods: {
    /**
     * 卡片点击事件
     */
    onTap() {
      const { coupon, disabled, selectable } = this.properties
      
      if (disabled) return
      
      if (selectable) {
        this.triggerEvent('select', { coupon })
      } else {
        this.triggerEvent('tap', { coupon })
      }
    },

    /**
     * 操作按钮点击事件
     */
    onActionTap() {
      const { coupon, status, disabled } = this.properties
      
      if (disabled) return
      
      if (status === 'available') {
        // 领取优惠券
        this.triggerEvent('claim', { coupon })
      } else if (status === 'unused') {
        // 去使用
        this.triggerEvent('use', { coupon })
      }
    }
  }
})
