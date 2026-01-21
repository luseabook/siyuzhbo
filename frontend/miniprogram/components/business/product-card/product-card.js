/**
 * 商品卡片组件
 * 支持列表模式和网格模式
 */
Component({
  options: {
    addGlobalClass: true
  },

  properties: {
    // 商品数据
    product: {
      type: Object,
      value: {}
    },
    // 显示模式：grid | list | horizontal
    mode: {
      type: String,
      value: 'grid'
    },
    // 是否显示标签
    showTags: {
      type: Boolean,
      value: true
    },
    // 是否显示描述
    showDesc: {
      type: Boolean,
      value: false
    },
    // 是否显示原价
    showOriginalPrice: {
      type: Boolean,
      value: true
    },
    // 是否显示销量/库存信息
    showMeta: {
      type: Boolean,
      value: true
    },
    // 是否显示库存
    showStock: {
      type: Boolean,
      value: false
    },
    // 是否显示操作按钮
    showAction: {
      type: Boolean,
      value: false
    },
    // 操作按钮文字
    actionText: {
      type: String,
      value: '加入购物车'
    }
  },

  data: {
    priceInfo: {
      integer: '0',
      decimal: '00'
    }
  },

  observers: {
    'product.price': function(price) {
      this.formatPrice(price)
    }
  },

  lifetimes: {
    attached() {
      const product = this.properties.product
      this.formatPrice(product && product.price)
    }
  },

  methods: {
    /**
     * 格式化价格
     */
    formatPrice(price) {
      if (price === undefined || price === null) {
        this.setData({
          priceInfo: { integer: '0', decimal: '00' }
        })
        return
      }
      
      const priceStr = Number(price).toFixed(2)
      const [integer, decimal] = priceStr.split('.')
      
      this.setData({
        priceInfo: { integer, decimal }
      })
    },

    /**
     * 卡片点击事件
     */
    onTap() {
      const { product } = this.properties
      if (!product || !product.id) return
      
      this.triggerEvent('tap', { product })
      
      // 默认跳转到商品详情
      wx.navigateTo({
        url: `/packageGoods/pages/detail/index?id=${product.id}`
      })
    },

    /**
     * 操作按钮点击事件
     */
    onActionTap() {
      const { product } = this.properties
      if (!product || product.stock <= 0) return
      
      this.triggerEvent('action', { product })
    }
  }
})
