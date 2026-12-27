// packageOrder/pages/confirm/index.js - 订单确认页面
const { get, post } = require('../../../services/request')
const orderService = require('../../../services/order')
const { featureSwitchStore } = require('../../../store/featureSwitch')

Page({
  data: {
    loading: true,
    // 来源类型: cart(购物车) / buy_now(立即购买)
    sourceType: '',
    cartIds: [],
    productId: '',
    skuId: '',
    quantity: 1,

    // 收货地址
    address: null,

    // 商品列表
    orderItems: [],

    // 优惠券
    coupons: [],
    selectedCoupon: null,
    showCouponPopup: false,

    // 金额计算
    goodsAmount: 0,      // 商品总额
    freightAmount: 0,    // 运费
    discountAmount: 0,   // 优惠金额
    totalAmount: 0,      // 应付金额

    // 备注
    remark: '',

    // 提交状态
    submitting: false,

    // 下单/支付入口开关（审核模式下隐藏）
    enableCommerce: false
  },

  onLoad(options) {
    console.log('[OrderConfirm] onLoad options:', JSON.stringify(options))

    const enableCommerce = featureSwitchStore.enableCommerce
    this.setData({ enableCommerce })
    if (featureSwitchStore.loaded && !enableCommerce) {
      wx.reLaunch({ url: '/pages/index/index' })
      return
    }

    // 解析来源参数
    if (options.items) {
      // 从商品详情页立即购买 - 直接传递商品信息
      try {
        const items = JSON.parse(decodeURIComponent(options.items))
        console.log('[OrderConfirm] Parsed items:', JSON.stringify(items))
        this.setData({
          sourceType: 'buy_now',
          orderItems: items
        })
        // 直接加载地址和计算金额，不需要再请求商品信息
        this.loadOrderDataWithItems()
        return
      } catch (e) {
        console.error('[OrderConfirm] Failed to parse items:', e)
      }
    }

    if (options.cart_ids) {
      // 从购物车结算
      this.setData({
        sourceType: 'cart',
        cartIds: options.cart_ids.split(',')
      })
    } else if (options.product_id) {
      // 立即购买（旧方式，通过product_id获取商品信息）
      this.setData({
        sourceType: 'buy_now',
        productId: options.product_id,
        skuId: options.sku_id || '',
        quantity: parseInt(options.quantity) || 1
      })
    }

    this.loadOrderData()
  },

  // 已有商品信息时加载订单数据
  async loadOrderDataWithItems() {
    this.setData({ loading: true })

    try {
      // 只需要加载地址
      await this.loadDefaultAddress()

      // 计算商品金额
      this.calculateGoodsAmount()

      // 加载可用优惠券（静默失败）
      try {
        await this.loadAvailableCoupons()
      } catch (e) {
        console.log('加载优惠券失败，忽略:', e)
      }

      // 计算运费和总金额
      await this.calculateFreight()
      this.calculateAmount()

      this.setData({ loading: false })
    } catch (e) {
      console.error('[OrderConfirm] loadOrderDataWithItems error:', e)
      this.setData({ loading: false })
      // 不显示错误提示，让用户可以继续操作
    }
  },

  onShow() {
    const enableCommerce = featureSwitchStore.enableCommerce
    if (enableCommerce !== this.data.enableCommerce) {
      this.setData({ enableCommerce })
    }
    if (featureSwitchStore.loaded && !enableCommerce) {
      wx.reLaunch({ url: '/pages/index/index' })
      return
    }
    // 从地址选择页返回时检查是否有选中的地址
    const selectedAddress = wx.getStorageSync('selected_address')
    if (selectedAddress) {
      this.setData({ address: selectedAddress })
      wx.removeStorageSync('selected_address')
      // 重新计算运费
      this.calculateFreight()
    }
  },

  // 加载订单数据
  async loadOrderData() {
    this.setData({ loading: true })

    try {
      // 并行加载地址和订单商品
      await Promise.all([
        this.loadDefaultAddress(),
        this.loadOrderItems()
      ])

      // 计算商品金额后加载可用优惠券
      this.calculateGoodsAmount()
      await this.loadAvailableCoupons()

      // 计算运费和总金额
      await this.calculateFreight()
      this.calculateAmount()

      this.setData({ loading: false })
    } catch (e) {
      console.error('加载订单数据失败:', e)
      this.setData({ loading: false })
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },

  // 加载默认地址
  async loadDefaultAddress() {
    try {
      const address = await orderService.getDefaultAddress()
      if (address && address.id) {
        this.setData({ address })
      }
      return address
    } catch (e) {
      console.log('无默认地址')
      return null
    }
  },

  // 加载订单商品
  async loadOrderItems() {
    const { sourceType, cartIds, productId, skuId, quantity } = this.data

    try {
      let orderItems = []

      if (sourceType === 'cart') {
        // 从购物车获取选中商品
        orderItems = await orderService.getCheckoutItems(cartIds)
      } else if (sourceType === 'buy_now') {
        // 立即购买 - 获取商品信息
        const res = await get(`/products/${productId}`)
        const product = res.data || res

        // 查找SKU
        let sku = null
        if (skuId && product.skus) {
          sku = product.skus.find(s => s.id === skuId)
        }

        orderItems = [{
          product_id: product.id,
          product_name: product.name,
          product_image: product.image || (product.images && product.images[0]),
          sku_id: skuId,
          sku_name: sku ? sku.spec_text : '',
          price: sku ? sku.price : product.price,
          quantity: quantity,
          stock: sku ? sku.stock : product.stock
        }]
      }

      this.setData({ orderItems })
      return orderItems
    } catch (e) {
      console.error('加载商品失败:', e)
      throw e
    }
  },

  // 计算商品金额
  calculateGoodsAmount() {
    const { orderItems } = this.data
    let goodsAmount = 0
    orderItems.forEach(item => {
      goodsAmount += item.price * item.quantity
    })
    this.setData({ goodsAmount })
    return goodsAmount
  },

  // 加载可用优惠券
  async loadAvailableCoupons() {
    try {
      const { goodsAmount } = this.data
      const coupons = await orderService.getAvailableCoupons(goodsAmount)
      this.setData({ coupons: coupons || [] })
    } catch (e) {
      console.log('加载优惠券失败:', e)
      this.setData({ coupons: [] })
    }
  },

  // 计算运费
  async calculateFreight() {
    const { address, orderItems, goodsAmount } = this.data

    if (!address || orderItems.length === 0) {
      this.setData({ freightAmount: 0 })
      return
    }

    try {
      const items = orderItems.map(item => ({
        product_id: item.product_id,
        quantity: item.quantity
      }))
      const result = await orderService.calculateFreight(address.id, items)

      if (!result.canDeliver) {
        wx.showToast({ title: result.noDeliverMsg || '该地区暂不支持配送', icon: 'none' })
      }

      this.setData({ freightAmount: result.freight || 0 })
    } catch (e) {
      console.error('计算运费失败:', e)
      // 默认运费逻辑：满99免运费，否则10元
      const freightAmount = goodsAmount >= 99 ? 0 : 10
      this.setData({ freightAmount })
    }
  },

  // 计算金额
  calculateAmount() {
    const { goodsAmount, freightAmount, selectedCoupon } = this.data

    // 优惠金额
    let discountAmount = 0
    if (selectedCoupon) {
      if (selectedCoupon.type === 'fixed' || selectedCoupon.type === 'amount') {
        discountAmount = selectedCoupon.value || selectedCoupon.amount || 0
      } else if (selectedCoupon.type === 'percent' || selectedCoupon.type === 'discount') {
        const rate = selectedCoupon.value || selectedCoupon.discount || 0
        discountAmount = goodsAmount * rate / 100
      }
      // 优惠金额不能超过商品金额
      discountAmount = Math.min(discountAmount, goodsAmount)
    }

    // 应付金额
    const totalAmount = Math.max(0, goodsAmount + freightAmount - discountAmount)

    this.setData({
      goodsAmount: parseFloat(goodsAmount).toFixed(2),
      freightAmount: parseFloat(freightAmount).toFixed(2),
      discountAmount: parseFloat(discountAmount).toFixed(2),
      totalAmount: parseFloat(totalAmount).toFixed(2)
    })
  },

  // 选择地址
  goToSelectAddress() {
    wx.navigateTo({
      url: '/packageUser/pages/address/index?select=1'
    })
  },

  // 显示优惠券选择弹窗
  showCouponSelector() {
    const { coupons } = this.data

    if (coupons.length === 0) {
      wx.showToast({ title: '暂无可用优惠券', icon: 'none' })
      return
    }

    this.setData({ showCouponPopup: true })
  },

  // 关闭优惠券弹窗
  closeCouponPopup() {
    this.setData({ showCouponPopup: false })
  },

  // 选择优惠券
  selectCoupon(e) {
    const { index } = e.currentTarget.dataset
    const { coupons } = this.data

    if (index === -1) {
      // 不使用优惠券
      this.setData({
        selectedCoupon: null,
        showCouponPopup: false
      })
    } else {
      this.setData({
        selectedCoupon: coupons[index],
        showCouponPopup: false
      })
    }

    this.calculateAmount()
  },

  // 输入备注
  onRemarkInput(e) {
    this.setData({ remark: e.detail.value })
  },

  // 提交订单
  async submitOrder() {
    if (!featureSwitchStore.enableCommerce) return
    const {
      address, orderItems, selectedCoupon,
      sourceType, cartIds, remark, submitting
    } = this.data

    if (submitting) return

    // 验证地址
    if (!address) {
      wx.showToast({ title: '请选择收货地址', icon: 'none' })
      return
    }

    // 验证商品
    if (orderItems.length === 0) {
      wx.showToast({ title: '请选择商品', icon: 'none' })
      return
    }

    // 检查库存
    const outOfStockItem = orderItems.find(item => item.stock !== undefined && item.quantity > item.stock)
    if (outOfStockItem) {
      wx.showToast({ title: `${outOfStockItem.product_name}库存不足`, icon: 'none' })
      return
    }

    this.setData({ submitting: true })
    wx.showLoading({ title: '提交中...', mask: true })

    try {
      // 构建订单数据 - 后端需要 receiver_name, receiver_phone, receiver_address
      const receiverAddress = `${address.province || ''}${address.city || ''}${address.district || ''}${address.detail || ''}`

      const orderData = {
        receiver_name: address.name || address.receiver_name || '',
        receiver_phone: address.phone || address.receiver_phone || '',
        receiver_address: receiverAddress,
        items: orderItems.map(item => ({
          product_id: item.product_id,
          sku_id: item.sku_id || '',
          quantity: item.quantity
        })),
        coupon_id: selectedCoupon ? selectedCoupon.id : '',
        remark: remark || '',
        source: sourceType || 'buy_now'
      }

      console.log('[OrderConfirm] Creating order with data:', JSON.stringify(orderData))

      // 创建订单
      const result = await orderService.createOrder(orderData)
      console.log('[OrderConfirm] Order created:', JSON.stringify(result))

      const order = result.order || result

      if (!order || !order.id) {
        throw new Error('订单创建失败')
      }

      wx.hideLoading()

      // 调用微信支付
      await this.requestPayment(order)

    } catch (e) {
      wx.hideLoading()
      console.error('提交订单失败:', e)
      const errorMsg = e.message || (e.data && e.data.message) || (e.data && e.data.error) || '提交失败'
      wx.showToast({ title: errorMsg, icon: 'none' })
    } finally {
      this.setData({ submitting: false })
    }
  },

  // 调用微信支付
  async requestPayment(order) {
    try {
      // 获取支付参数
      console.log('[OrderConfirm] Getting pay params for order:', order.id)
      const payParams = await orderService.getPayParams(order.id)
      console.log('[OrderConfirm] Pay params received:', JSON.stringify(payParams))

      // 调用微信支付
      await new Promise((resolve, reject) => {
        const paymentParams = {
          timeStamp: payParams.timeStamp || payParams.timestamp || payParams.time_stamp,
          nonceStr: payParams.nonceStr || payParams.nonce_str,
          package: payParams.package,
          signType: payParams.signType || payParams.sign_type || 'RSA',
          paySign: payParams.paySign || payParams.pay_sign
        }
        console.log('[OrderConfirm] Calling wx.requestPayment with:', JSON.stringify(paymentParams))
        wx.requestPayment({
          ...paymentParams,
          success: resolve,
          fail: (err) => {
            console.error('[OrderConfirm] wx.requestPayment failed:', JSON.stringify(err))
            reject(err)
          }
        })
      })

      // 支付成功
      wx.showToast({ title: '支付成功', icon: 'success' })

      // 清除购物车缓存
      if (this.data.sourceType === 'cart') {
        // 触发购物车更新
        const pages = getCurrentPages()
        const cartPage = pages.find(p => p.route === 'pages/cart/index')
        if (cartPage && cartPage.loadCartData) {
          cartPage.loadCartData()
        }
      }

      // 跳转到订单详情
      setTimeout(() => {
        wx.redirectTo({
          url: `/packageOrder/pages/detail/index?id=${order.id}`
        })
      }, 1500)

    } catch (e) {
      if (e.errMsg && e.errMsg.includes('cancel')) {
        // 用户取消支付
        wx.showModal({
          title: '支付取消',
          content: '订单已创建，您可以稍后在订单列表中继续支付',
          showCancel: false,
          success: () => {
            wx.redirectTo({
              url: `/packageOrder/pages/detail/index?id=${order.id}`
            })
          }
        })
      } else {
        // 支付失败 - 不再递归调用，直接跳转到订单详情
        wx.showModal({
          title: '支付失败',
          content: '您可以稍后在订单详情中重新支付',
          showCancel: false,
          success: () => {
            wx.redirectTo({
              url: `/packageOrder/pages/detail/index?id=${order.id}`
            })
          }
        })
      }
    }
  }
})
