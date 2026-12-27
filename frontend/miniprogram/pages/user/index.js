// pages/user/index.js - 用户中心页面
const app = getApp()
const authService = require('../../services/auth')
const userService = require('../../services/user')

Page({
  data: {
    // 用户状态
    isLoggedIn: false,
    userInfo: null,
    loading: true,
    
    // 订单统计 - 与后端状态保持一致
    orderCounts: {
      pending: 0,      // 待付款
      paid: 0,         // 待发货
      shipped: 0,      // 待收货
      pending_review: 0,
      refunding: 0
    },
    
    // 功能菜单
    menuList: [],
    
    // 功能开关
    enableCommerce: false,
    enableCustomerService: true,
    enableFeedback: true,
    enableDistribution: true,
    showUserInfoModal: false,
    
    // 订单快捷入口 - 与后端状态保持一致
    orderTabs: [
      { status: 'pending', icon: 'balance-pay', text: '待付款', countKey: 'pending' },
      { status: 'paid', icon: 'logistics', text: '待发货', countKey: 'paid' },
      { status: 'shipped', icon: 'send-gift-o', text: '待收货', countKey: 'shipped' },
      { status: 'pending_review', icon: 'comment-o', text: '待评价', countKey: 'pending_review' },
      { status: 'refund', icon: 'after-sale', text: '退款/售后', countKey: 'refunding' }
    ]
  },

  onLoad() {
    this.initMenuList()
  },

  onShow() {
    // 设置TabBar选中状态
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 3 })
    }
    
    // 刷新登录状态和数据
    this.refreshData()
  },

  onPullDownRefresh() {
    this.refreshData().finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  // 刷新数据
  async refreshData() {
    this.checkLoginState()
    
    if (app.globalData.isLoggedIn) {
      this.setData({ loading: true })
      
      try {
        await Promise.all([
          this.loadUserInfo(),
          this.loadOrderCounts()
        ])
      } catch (e) {
        console.error('刷新数据失败:', e)
      } finally {
        this.setData({ loading: false })
      }
    } else {
      this.setData({ loading: false, showUserInfoModal: false })
    }
    
    // 更新菜单列表（根据功能开关）
    this.initMenuList()
    this.maybeShowUserInfoModal()
  },

  // 检查登录状态
  checkLoginState() {
    this.setData({
      isLoggedIn: app.globalData.isLoggedIn,
      userInfo: app.globalData.userInfo
    })
  },

  // 初始化菜单列表
  initMenuList() {
    const allMenus = [
      { 
        icon: 'location-o', 
        title: '收货地址', 
        url: '/packageUser/pages/address/index',
        feature: 'commerce',
        requireLogin: true
      },
      { 
        icon: 'coupon-o', 
        title: '优惠券', 
        url: '/packageUser/pages/coupon/index', 
        feature: 'coupon',
        requireLogin: true
      },
      { 
        icon: 'like-o', 
        title: '我的收藏', 
        url: '/packageUser/pages/collection/index',
        requireLogin: true
      },
      { 
        icon: 'gift-o', 
        title: '我的红包', 
        url: '/packageUser/pages/redpacket/index', 
        feature: 'red_packet',
        requireLogin: true
      }
    ]
    
    // 根据功能开关过滤菜单
    const menuList = allMenus.filter(item => {
      if (!item.feature) return true
      return app.isFeatureEnabled(item.feature)
    })
    
    // 更新功能开关状态
    this.setData({ 
      menuList,
      enableCommerce: app.isFeatureEnabled('commerce'),
      enableCustomerService: app.isFeatureEnabled('customer_service'),
      enableFeedback: app.isFeatureEnabled('feedback'),
      enableDistribution: app.isFeatureEnabled('distribution')
    })
  },

  // 加载用户信息
  async loadUserInfo() {
    try {
      const userInfo = await userService.getUserInfo()
      app.globalData.userInfo = userInfo
      wx.setStorageSync('userInfo', userInfo)
      this.setData({ userInfo })
    } catch (e) {
      console.error('获取用户信息失败:', e)
    }
  },

  maybeShowUserInfoModal() {
    if (!this.data.isLoggedIn || !this.data.userInfo) return
    if (!authService.consumePendingUserInfoPrompt(this.data.userInfo)) return

    this.setData({ showUserInfoModal: true })
  },

  onUserInfoModalClose() {
    this.setData({ showUserInfoModal: false })
  },

  onUserInfoModalComplete(e) {
    const nextUserInfo = {
      ...(this.data.userInfo || {}),
      ...(e.detail || {})
    }

    app.globalData.userInfo = nextUserInfo
    wx.setStorageSync('userInfo', nextUserInfo)
    this.setData({
      userInfo: nextUserInfo,
      showUserInfoModal: false
    })
  },

  // 加载订单统计
  async loadOrderCounts() {
    try {
      const orderCounts = await userService.getOrderCounts()
      this.setData({ orderCounts })
    } catch (e) {
      console.error('获取订单统计失败:', e)
    }
  },

  // 跳转登录
  goToLogin() {
    wx.navigateTo({ url: '/pages/login/index' })
  },

  // 跳转个人资料
  goToProfile() {
    if (!this.data.isLoggedIn) {
      this.goToLogin()
      return
    }
    wx.navigateTo({ url: '/packageUser/pages/profile/index' })
  },

  // 跳转订单列表
  goToOrders(e) {
    if (!this.data.enableCommerce) return
    if (!this.data.isLoggedIn) {
      this.goToLogin()
      return
    }
    const { status } = e.currentTarget.dataset
    wx.navigateTo({ url: `/packageOrder/pages/list/index?status=${status || ''}` })
  },

  // 菜单点击
  onMenuTap(e) {
    const { item } = e.currentTarget.dataset
    
    // 检查功能开关
    if (item.feature && !app.isFeatureEnabled(item.feature)) {
      wx.showToast({ title: '该功能暂未开放', icon: 'none' })
      return
    }
    
    // 需要登录的功能
    if (item.requireLogin && !this.data.isLoggedIn) {
      this.goToLogin()
      return
    }
    
    // 特殊操作
    if (item.action === 'openCustomerService') {
      this.openCustomerService()
      return
    }
    
    // 跳转页面
    if (item.url) {
      wx.navigateTo({ url: item.url })
    }
  },

  // 打开客服
  async openCustomerService() {
    // 检查功能开关
    if (!app.isFeatureEnabled('customer_service')) {
      wx.showToast({ title: '该功能暂未开放', icon: 'none' })
      return
    }
    
    try {
      const config = await userService.getCustomerServiceConfig()
      
      if (!config || !config.corpId) {
        wx.showToast({ title: '客服功能未配置', icon: 'none' })
        return
      }
      
      wx.openCustomerServiceChat({
        extInfo: { url: config.url },
        corpId: config.corpId,
        success: () => {
          console.log('打开客服成功')
        },
        fail: (err) => {
          console.error('打开客服失败:', err)
          // 显示错误信息和备用联系方式
          this.showCustomerServiceFallback(config, err)
        }
      })
    } catch (e) {
      console.error('获取客服配置失败:', e)
      wx.showToast({ title: '获取客服配置失败', icon: 'none' })
    }
  },

  // 显示客服备用联系方式
  showCustomerServiceFallback(config, error) {
    const fallbackPhone = (config && config.fallback_phone) || ''
    const fallbackWechat = (config && config.fallback_wechat) || ''
    
    let content = '打开客服失败'
    if (fallbackPhone || fallbackWechat) {
      content += '，您可以通过以下方式联系我们：'
      if (fallbackPhone) {
        content += '\n电话：' + fallbackPhone
      }
      if (fallbackWechat) {
        content += '\n微信：' + fallbackWechat
      }
    }
    
    wx.showModal({
      title: '提示',
      content: content,
      showCancel: fallbackPhone ? true : false,
      cancelText: '取消',
      confirmText: fallbackPhone ? '拨打电话' : '知道了',
      success: (res) => {
        if (res.confirm && fallbackPhone) {
          wx.makePhoneCall({
            phoneNumber: fallbackPhone,
            fail: () => {
              wx.showToast({ title: '拨打电话失败', icon: 'none' })
            }
          })
        }
      }
    })
  },

  // 退出登录
  logout() {
    wx.showModal({
      title: '提示',
      content: '确定退出登录吗？',
      confirmColor: '#ff4d4f',
      success: (res) => {
        if (res.confirm) {
          app.clearLoginState()
          this.setData({
            isLoggedIn: false,
            userInfo: null,
            orderCounts: {
              pending: 0,
              paid: 0,
              shipped: 0,
              pending_review: 0,
              refunding: 0
            }
          })
          wx.showToast({ title: '已退出登录', icon: 'success' })
        }
      }
    })
  },

  // 获取会员等级名称
  getLevelName(level) {
    const levelNames = {
      0: '普通会员',
      1: '铜牌会员',
      2: '银牌会员',
      3: '金牌会员',
      4: '钻石会员',
      5: 'VIP会员'
    }
    return levelNames[level] || `Lv.${level}`
  },

  // 跳转帮助中心
  goToHelp() {
    wx.navigateTo({ url: '/packageUser/pages/help/index' })
  },

  // 跳转推广中心
  goToPromoter() {
    if (!this.data.enableDistribution) {
      wx.showToast({ title: '该功能暂未开放', icon: 'none' })
      return
    }
    if (!this.data.isLoggedIn) {
      this.goToLogin()
      return
    }
    wx.navigateTo({ url: '/packageUser/pages/promoter/index' })
  },

  // 跳转投诉反馈
  goToFeedback() {
    if (!this.data.enableFeedback) {
      wx.showToast({ title: '该功能暂未开放', icon: 'none' })
      return
    }
    if (!this.data.isLoggedIn) {
      this.goToLogin()
      return
    }
    wx.navigateTo({ url: '/packageUser/pages/feedback/index' })
  }
})
