// packageOrder/pages/list/index.js - 订单列表页面
const orderService = require('../../../services/order')
const { ORDER_STATUS, ORDER_STATUS_TEXT, PAGE_SIZE } = require('../../../config/constants')
const { featureSwitchStore } = require('../../../store/featureSwitch')

Page({
  data: {
    // Tab配置 - 与后端状态保持一致
    tabs: [
      { key: 'all', name: '全部' },
      { key: 'pending', name: '待付款' },
      { key: 'paid', name: '待发货' },
      { key: 'shipped', name: '待收货' },
      { key: 'completed', name: '已完成' },
      { key: 'refund', name: '退款/售后' }
    ],
    currentTab: 'all',
    
    // 订单列表
    orders: [],
    loading: true,
    loadingMore: false,
    hasMore: true,
    page: 1,
    
    // 操作状态
    operating: false
  },

  onLoad(options) {
    if (featureSwitchStore.loaded && !featureSwitchStore.enableCommerce) {
      wx.reLaunch({ url: '/pages/index/index' })
      return
    }
    // 从参数获取初始Tab
    if (options.status) {
      this.setData({ currentTab: options.status })
    }
    this.loadOrders()
  },

  onShow() {
    // 检查是否需要刷新
    const needRefresh = wx.getStorageSync('order_list_refresh')
    if (needRefresh) {
      wx.removeStorageSync('order_list_refresh')
      this.refreshOrders()
    }
  },

  onPullDownRefresh() {
    this.refreshOrders()
  },

  onReachBottom() {
    this.loadMoreOrders()
  },

  // 切换Tab
  switchTab(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.currentTab) return
    
    this.setData({
      currentTab: key,
      orders: [],
      page: 1,
      hasMore: true
    })
    this.loadOrders()
  },

  // 加载订单列表
  async loadOrders() {
    const { currentTab, page } = this.data
    
    this.setData({ loading: true })
    
    try {
      const params = {
        page,
        per_page: PAGE_SIZE
      }
      
      // 非全部时添加状态筛选
      if (currentTab !== 'all') {
        params.status = currentTab
      }
      
      const result = await orderService.getOrderList(params)
      
      // 确保 orders 是数组
      let orders = []
      if (Array.isArray(result)) {
        orders = result
      } else if (result && Array.isArray(result.data)) {
        orders = result.data
      } else if (result && Array.isArray(result.list)) {
        orders = result.list
      }
      
      const total = (result && result.total) || orders.length
      
      // 处理订单数据
      const processedOrders = orders.map(order => this.processOrder(order))
      
      this.setData({
        orders: processedOrders,
        hasMore: processedOrders.length >= PAGE_SIZE && processedOrders.length < total,
        loading: false
      })
    } catch (e) {
      console.error('加载订单失败:', e)
      this.setData({ loading: false, orders: [] })
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },

  // 刷新订单列表
  async refreshOrders() {
    this.setData({ page: 1, hasMore: true })
    await this.loadOrders()
    wx.stopPullDownRefresh()
  },

  // 加载更多订单
  async loadMoreOrders() {
    const { loadingMore, hasMore, page, orders, currentTab } = this.data
    
    if (loadingMore || !hasMore) return
    
    this.setData({ loadingMore: true })
    
    try {
      const params = {
        page: page + 1,
        per_page: PAGE_SIZE
      }
      
      if (currentTab !== 'all') {
        params.status = currentTab
      }
      
      const result = await orderService.getOrderList(params)
      
      // 确保 newOrders 是数组
      let newOrders = []
      if (Array.isArray(result)) {
        newOrders = result
      } else if (result && Array.isArray(result.data)) {
        newOrders = result.data
      } else if (result && Array.isArray(result.list)) {
        newOrders = result.list
      }
      
      const total = (result && result.total) || (orders.length + newOrders.length)
      
      // 处理订单数据
      const processedOrders = newOrders.map(order => this.processOrder(order))
      
      this.setData({
        orders: [...orders, ...processedOrders],
        page: page + 1,
        hasMore: processedOrders.length >= PAGE_SIZE && (orders.length + processedOrders.length) < total,
        loadingMore: false
      })
    } catch (e) {
      console.error('加载更多订单失败:', e)
      this.setData({ loadingMore: false })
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
      show_delete_btn: [ORDER_STATUS.COMPLETED, ORDER_STATUS.CANCELLED].includes(order.status),
      // 待付款倒计时
      countdown: this.calculateCountdown(order)
    }
  },

  // 计算倒计时
  calculateCountdown(order) {
    if (order.status !== ORDER_STATUS.PENDING_PAYMENT) return null
    
    const expireTime = order.expire_time || order.created_at
    if (!expireTime) return null
    
    // 假设订单30分钟后过期
    const expireTimestamp = new Date(expireTime).getTime() + 30 * 60 * 1000
    const now = Date.now()
    const remaining = expireTimestamp - now
    
    if (remaining <= 0) return null
    
    const minutes = Math.floor(remaining / 60000)
    const seconds = Math.floor((remaining % 60000) / 1000)
    
    return `${minutes}分${seconds}秒`
  },

  // 跳转订单详情
  goToDetail(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({
      url: `/packageOrder/pages/detail/index?id=${id}`
    })
  },

  // 跳转商品详情
  goToProduct(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({
      url: `/packageGoods/pages/detail/index?id=${id}`
    })
  },

  // 支付订单
  async payOrder(e) {
    const { id } = e.currentTarget.dataset
    const { operating } = this.data
    
    if (operating) return
    this.setData({ operating: true })
    
    try {
      // 获取支付参数
      const payParams = await orderService.getPayParams(id)
      
      // 调用微信支付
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
      this.refreshOrders()
      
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
      this.setData({ operating: false })
    }
  },

  // 取消订单
  cancelOrder(e) {
    const { id } = e.currentTarget.dataset
    
    wx.showModal({
      title: '取消订单',
      content: '确定要取消该订单吗？',
      success: async (res) => {
        if (res.confirm) {
          try {
            await orderService.cancelOrder(id)
            wx.showToast({ title: '订单已取消', icon: 'success' })
            this.refreshOrders()
          } catch (e) {
            wx.showToast({ title: e.message || '取消失败', icon: 'none' })
          }
        }
      }
    })
  },

  // 确认收货
  confirmReceipt(e) {
    const { id } = e.currentTarget.dataset
    
    wx.showModal({
      title: '确认收货',
      content: '请确认您已收到商品',
      success: async (res) => {
        if (res.confirm) {
          try {
            await orderService.confirmReceipt(id)
            wx.showToast({ title: '已确认收货', icon: 'success' })
            this.refreshOrders()
          } catch (e) {
            wx.showToast({ title: e.message || '操作失败', icon: 'none' })
          }
        }
      }
    })
  },

  // 申请退款
  applyRefund(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({
      url: `/packageOrder/pages/refund/index?order_id=${id}`
    })
  },

  // 去评价
  goToReview(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({
      url: `/packageOrder/pages/detail/index?id=${id}&action=review`
    })
  },

  // 删除订单
  deleteOrder(e) {
    const { id } = e.currentTarget.dataset
    
    wx.showModal({
      title: '删除订单',
      content: '确定要删除该订单吗？删除后无法恢复',
      success: async (res) => {
        if (res.confirm) {
          try {
            await orderService.deleteOrder(id)
            wx.showToast({ title: '订单已删除', icon: 'success' })
            this.refreshOrders()
          } catch (e) {
            wx.showToast({ title: e.message || '删除失败', icon: 'none' })
          }
        }
      }
    })
  },

  // 再次购买
  buyAgain(e) {
    const { id } = e.currentTarget.dataset
    const order = this.data.orders.find(o => o.id === id)
    
    if (!order || !order.items || order.items.length === 0) {
      wx.showToast({ title: '订单信息异常', icon: 'none' })
      return
    }
    
    // 跳转到第一个商品详情页
    const firstItem = order.items[0]
    wx.navigateTo({
      url: `/packageGoods/pages/detail/index?id=${firstItem.product_id}`
    })
  },

  // 去逛逛
  goShopping() {
    wx.switchTab({
      url: '/pages/index/index'
    })
  }
})
