// packageOrder/pages/detail/index.js - 订单详情页面
const orderService = require('../../../services/order')
const uploadService = require('../../../services/upload')
const { ORDER_STATUS, ORDER_STATUS_TEXT } = require('../../../config/constants')
const { featureSwitchStore } = require('../../../store/featureSwitch')

Page({
  data: {
    orderId: '',
    order: null,
    loading: true,

    // 物流信息
    logistics: null,
    showLogistics: false,

    // 评价相关
    showReviewPopup: false,
    reviewData: {
      rating: 5,
      content: '',
      images: [],
      anonymous: false
    },
    currentReviewItem: null,

    // 操作状态
    operating: false,

    // 支付中状态 - 防重复点击
    paying: false
  },

  onLoad(options) {
    if (featureSwitchStore.loaded && !featureSwitchStore.enableCommerce) {
      wx.reLaunch({ url: '/pages/index/index' })
      return
    }
    this.setData({ orderId: options.id })
    this.loadOrderDetail()

    // 如果带有pay参数，自动发起支付
    if (options.pay === '1') {
      // 延迟发起支付，等待订单详情加载完成
      this._autoPay = true
    }

    // 如果带有action参数，执行相应操作
    if (options.action === 'review') {
      // 延迟显示评价弹窗
      setTimeout(() => {
        this.showReviewPopup()
      }, 500)
    }
  },

  onShow() {
    // 检查是否需要刷新
    const needRefresh = wx.getStorageSync('order_detail_refresh')
    if (needRefresh) {
      wx.removeStorageSync('order_detail_refresh')
      this.loadOrderDetail()
    }
  },

  onPullDownRefresh() {
    this.loadOrderDetail().then(() => {
      wx.stopPullDownRefresh()
    })
  },

  // 加载订单详情
  async loadOrderDetail() {
    const { orderId } = this.data

    this.setData({ loading: true })

    try {
      const order = await orderService.getOrderDetail(orderId)

      // 处理订单数据
      const processedOrder = this.processOrder(order)

      this.setData({
        order: processedOrder,
        loading: false
      })

      // 如果需要自动支付
      if (this._autoPay && processedOrder.show_pay_btn) {
        this._autoPay = false
        setTimeout(() => {
          this.payOrder()
        }, 300)
      }

      // 如果是已发货状态，加载物流信息
      if (order.status === ORDER_STATUS.SHIPPED) {
        this.loadLogistics()
      }
    } catch (e) {
      console.error('加载订单详情失败:', e)
      this.setData({ loading: false })
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },

  // 处理订单数据
  processOrder(order) {
    return {
      ...order,
      status_text: ORDER_STATUS_TEXT[order.status] || order.status,
      // 计算订单总数量
      total_quantity: (order.items || []).reduce((sum, item) => sum + item.quantity, 0),
      // 是否显示各种按钮
      show_pay_btn: order.status === ORDER_STATUS.PENDING_PAYMENT,
      show_cancel_btn: order.status === ORDER_STATUS.PENDING_PAYMENT,
      show_confirm_btn: order.status === ORDER_STATUS.SHIPPED,
      show_review_btn: order.status === ORDER_STATUS.COMPLETED && !order.is_reviewed,
      show_refund_btn: [ORDER_STATUS.PENDING_SHIPMENT, ORDER_STATUS.SHIPPED].includes(order.status),
      show_logistics_btn: order.status === ORDER_STATUS.SHIPPED,
      show_delete_btn: [ORDER_STATUS.COMPLETED, ORDER_STATUS.CANCELLED].includes(order.status),
      // 状态描述
      status_desc: this.getStatusDesc(order),
      // 时间线
      timeline: this.buildTimeline(order)
    }
  },

  // 获取状态描述
  getStatusDesc(order) {
    switch (order.status) {
      case ORDER_STATUS.PENDING_PAYMENT:
        return '请尽快完成支付，超时订单将自动取消'
      case ORDER_STATUS.PENDING_SHIPMENT:
        return '商家正在准备发货，请耐心等待'
      case ORDER_STATUS.SHIPPED:
        return '商品已发出，请注意查收'
      case ORDER_STATUS.COMPLETED:
        return '订单已完成，感谢您的购买'
      case ORDER_STATUS.CANCELLED:
        return '订单已取消'
      case ORDER_STATUS.REFUNDING:
        return '退款申请处理中'
      default:
        return ''
    }
  },

  // 构建时间线
  buildTimeline(order) {
    const timeline = []

    if (order.created_at) {
      timeline.push({
        title: '订单提交',
        time: order.created_at,
        desc: '订单提交成功'
      })
    }

    if (order.paid_at) {
      timeline.push({
        title: '支付成功',
        time: order.paid_at,
        desc: '订单支付成功'
      })
    }

    if (order.shipped_at) {
      timeline.push({
        title: '商家发货',
        time: order.shipped_at,
        desc: order.express_company ? `${order.express_company} ${order.express_no}` : '商品已发出'
      })
    }

    if (order.completed_at) {
      timeline.push({
        title: '订单完成',
        time: order.completed_at,
        desc: '订单已完成'
      })
    }

    if (order.cancelled_at) {
      timeline.push({
        title: '订单取消',
        time: order.cancelled_at,
        desc: order.cancel_reason || '订单已取消'
      })
    }

    return timeline.reverse() // 最新的在前面
  },

  // 加载物流信息
  async loadLogistics() {
    const { orderId } = this.data

    try {
      const logistics = await orderService.getLogistics(orderId)
      this.setData({ logistics })
    } catch (e) {
      console.log('加载物流信息失败:', e)
    }
  },

  // 显示物流弹窗
  showLogisticsPopup() {
    this.setData({ showLogistics: true })
  },

  // 关闭物流弹窗
  closeLogisticsPopup() {
    this.setData({ showLogistics: false })
  },

  // 复制订单号
  copyOrderNo() {
    const { order } = this.data
    wx.setClipboardData({
      data: order.order_no,
      success: () => {
        wx.showToast({ title: '已复制', icon: 'success' })
      }
    })
  },

  // 复制快递单号
  copyExpressNo() {
    const { order } = this.data
    wx.setClipboardData({
      data: order.express_no,
      success: () => {
        wx.showToast({ title: '已复制', icon: 'success' })
      }
    })
  },

  // 拨打电话
  callPhone() {
    const { order } = this.data
    if (order.address && order.address.phone) {
      wx.makePhoneCall({
        phoneNumber: order.address.phone
      })
    }
  },

  // 跳转商品详情
  goToProduct(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({
      url: `/packageGoods/pages/detail/index?id=${id}`
    })
  },

  // 支付订单
  async payOrder() {
    const { orderId, paying } = this.data

    // 防重复点击：如果正在支付中，显示提示并返回
    if (paying) {
      wx.showToast({ title: '正在处理中，请稍候', icon: 'none' })
      return
    }

    // 设置支付中状态
    this.setData({ paying: true })

    try {
      const payParams = await orderService.getPayParams(orderId)

      await new Promise((resolve, reject) => {
        wx.requestPayment({
          timeStamp: payParams.timeStamp || payParams.timestamp,
          nonceStr: payParams.nonceStr || payParams.nonce_str,
          package: payParams.package,
          signType: payParams.signType || payParams.sign_type || 'MD5',
          paySign: payParams.paySign || payParams.pay_sign,
          success: resolve,
          fail: reject
        })
      })

      wx.showToast({ title: '支付成功', icon: 'success' })
      wx.setStorageSync('order_list_refresh', true)
      this.loadOrderDetail()

    } catch (e) {
      if (e.errMsg && e.errMsg.includes('cancel')) {
        // 用户取消支付
      } else if (e.message && e.message.includes('重新登录')) {
        // openid 缺失，需要重新登录
        wx.showModal({
          title: '提示',
          content: '支付信息已过期，请重新登录后再试',
          confirmText: '去登录',
          success: (res) => {
            if (res.confirm) {
              // 清除登录状态
              wx.removeStorageSync('token')
              wx.removeStorageSync('userInfo')
              wx.removeStorageSync('openid')
              wx.navigateTo({ url: '/pages/login/index' })
            }
          }
        })
      } else {
        wx.showToast({ title: e.message || '支付失败', icon: 'none' })
      }
    } finally {
      // 恢复按钮可点击状态
      this.setData({ paying: false })
    }
  },

  // 取消订单
  cancelOrder() {
    const { orderId } = this.data

    wx.showModal({
      title: '取消订单',
      content: '确定要取消该订单吗？',
      success: async (res) => {
        if (res.confirm) {
          try {
            await orderService.cancelOrder(orderId)
            wx.showToast({ title: '订单已取消', icon: 'success' })
            wx.setStorageSync('order_list_refresh', true)
            this.loadOrderDetail()
          } catch (e) {
            wx.showToast({ title: e.message || '取消失败', icon: 'none' })
          }
        }
      }
    })
  },

  // 确认收货
  confirmReceipt() {
    const { orderId } = this.data

    wx.showModal({
      title: '确认收货',
      content: '请确认您已收到商品',
      success: async (res) => {
        if (res.confirm) {
          try {
            await orderService.confirmReceipt(orderId)
            wx.showToast({ title: '已确认收货', icon: 'success' })
            wx.setStorageSync('order_list_refresh', true)
            this.loadOrderDetail()
          } catch (e) {
            wx.showToast({ title: e.message || '操作失败', icon: 'none' })
          }
        }
      }
    })
  },

  // 申请退款
  applyRefund(e) {
    const { orderId } = this.data
    const itemId = e.currentTarget.dataset.itemId

    let url = `/packageOrder/pages/refund/index?order_id=${orderId}`
    if (itemId) {
      url += `&item_id=${itemId}`
    }

    wx.navigateTo({ url })
  },

  // 删除订单
  deleteOrder() {
    const { orderId } = this.data

    wx.showModal({
      title: '删除订单',
      content: '确定要删除该订单吗？删除后无法恢复',
      success: async (res) => {
        if (res.confirm) {
          try {
            await orderService.deleteOrder(orderId)
            wx.showToast({ title: '订单已删除', icon: 'success' })
            wx.setStorageSync('order_list_refresh', true)
            setTimeout(() => {
              wx.navigateBack()
            }, 1500)
          } catch (e) {
            wx.showToast({ title: e.message || '删除失败', icon: 'none' })
          }
        }
      }
    })
  },

  // 显示评价弹窗
  showReviewPopup(e) {
    const { order } = this.data
    if (!order || !order.items || order.items.length === 0) return

    // 获取要评价的商品
    let item = order.items[0]
    if (e && e.currentTarget.dataset.itemId) {
      item = order.items.find(i => i.id === e.currentTarget.dataset.itemId) || item
    }

    this.setData({
      showReviewPopup: true,
      currentReviewItem: item,
      reviewData: {
        rating: 5,
        content: '',
        images: [],
        anonymous: false
      }
    })
  },

  // 关闭评价弹窗
  closeReviewPopup() {
    this.setData({ showReviewPopup: false })
  },

  // 评分变化
  onRatingChange(e) {
    this.setData({
      'reviewData.rating': e.detail
    })
  },

  // 评价内容输入
  onReviewInput(e) {
    this.setData({
      'reviewData.content': e.detail.value
    })
  },

  // 匿名评价切换
  onAnonymousChange(e) {
    this.setData({
      'reviewData.anonymous': e.detail.value
    })
  },

  // 选择评价图片
  chooseReviewImages() {
    const { reviewData } = this.data
    const remaining = 9 - reviewData.images.length

    if (remaining <= 0) {
      wx.showToast({ title: '最多上传9张图片', icon: 'none' })
      return
    }

    wx.chooseMedia({
      count: remaining,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const newImages = res.tempFiles.map(f => f.tempFilePath)
        this.setData({
          'reviewData.images': [...reviewData.images, ...newImages]
        })
      }
    })
  },

  // 删除评价图片
  removeReviewImage(e) {
    const { index } = e.currentTarget.dataset
    const { reviewData } = this.data
    const images = [...reviewData.images]
    images.splice(index, 1)
    this.setData({ 'reviewData.images': images })
  },

  async uploadReviewImages(images) {
    if (!images || images.length === 0) {
      return []
    }
    return uploadService.uploadImages(images, 'review')
  },

  // 提交评价
  async submitReview() {
    const { orderId, currentReviewItem, reviewData, operating } = this.data

    if (operating) return

    if (!reviewData.content.trim()) {
      wx.showToast({ title: '请输入评价内容', icon: 'none' })
      return
    }

    this.setData({ operating: true })

    try {
      const uploadedImages = await this.uploadReviewImages(reviewData.images)

      await orderService.submitReview({
        order_id: orderId,
        order_item_id: currentReviewItem.id,
        product_id: currentReviewItem.product_id,
        rating: reviewData.rating,
        content: reviewData.content,
        images: uploadedImages,
        anonymous: reviewData.anonymous
      })

      wx.showToast({ title: '评价成功', icon: 'success' })
      this.setData({ showReviewPopup: false })
      wx.setStorageSync('order_list_refresh', true)
      this.loadOrderDetail()

    } catch (e) {
      wx.showToast({ title: e.message || '评价失败', icon: 'none' })
    } finally {
      this.setData({ operating: false })
    }
  },

  // 联系客服
  contactService() {
    wx.openCustomerServiceChat({
      extInfo: { url: '' },
      corpId: '',
      fail: () => {
        wx.showToast({ title: '客服功能暂不可用', icon: 'none' })
      }
    })
  }
})
