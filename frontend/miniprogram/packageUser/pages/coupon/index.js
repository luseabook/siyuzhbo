// packageUser/pages/coupon/index.js - 优惠券页面
// **Validates: Requirements 28.7 (Feature switch page access control for coupon)**
const app = getApp()
const couponService = require('../../../services/coupon')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    // 功能是否启用
    featureEnabled: true,
    
    // 当前Tab: my(我的优惠券) | center(领券中心)
    activeTab: 'my',
    
    // 我的优惠券状态Tab: unused | used | expired
    myStatus: 'unused',
    
    // 我的优惠券数据
    myCoupons: [],
    myLoading: true,
    myLoadingMore: false,
    myNoMore: false,
    myPage: 1,
    myTotal: 0,
    
    // 领券中心数据
    centerCoupons: [],
    centerLoading: true,
    centerLoadingMore: false,
    centerNoMore: false,
    centerPage: 1,
    centerTotal: 0,
    
    // 优惠券统计
    couponStats: {
      unused: 0,
      used: 0,
      expired: 0
    },
    
    // 状态Tab配置
    statusTabs: [
      { key: 'unused', name: '未使用' },
      { key: 'used', name: '已使用' },
      { key: 'expired', name: '已过期' }
    ],
    
    // 主Tab配置
    mainTabs: [
      { key: 'my', name: '我的优惠券' },
      { key: 'center', name: '领券中心' }
    ],
    
    // 领取中的优惠券ID
    claimingIds: []
  },

  onLoad(options) {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageUser/pages/coupon/index')) {
      this.setData({ featureEnabled: false })
      return
    }
    
    // 支持从外部指定初始Tab
    if (options.tab === 'center') {
      this.setData({ activeTab: 'center' })
    }
    
    this.loadData()
  },

  onShow() {
    // 页面显示时刷新数据
    this.refreshCurrentTab()
  },

  onPullDownRefresh() {
    this.refreshCurrentTab().finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  onReachBottom() {
    this.loadMore()
  },

  // 加载数据
  async loadData() {
    await Promise.all([
      this.loadCouponStats(),
      this.loadMyCoupons(true),
      this.loadCenterCoupons(true)
    ])
  },

  // 刷新当前Tab数据
  async refreshCurrentTab() {
    const { activeTab } = this.data
    
    await this.loadCouponStats()
    
    if (activeTab === 'my') {
      await this.loadMyCoupons(true)
    } else {
      await this.loadCenterCoupons(true)
    }
  },

  // 加载优惠券统计
  async loadCouponStats() {
    try {
      const stats = await couponService.getCouponStats()
      this.setData({ couponStats: stats })
    } catch (e) {
      console.error('加载优惠券统计失败:', e)
    }
  },

  // 加载我的优惠券
  async loadMyCoupons(refresh = false) {
    const { myStatus, myPage, myLoadingMore } = this.data
    
    if (!refresh && myLoadingMore) return
    
    const page = refresh ? 1 : myPage
    
    this.setData({
      myLoading: refresh,
      myLoadingMore: !refresh
    })
    
    try {
      const result = await couponService.getMyCoupons({
        status: myStatus,
        page,
        per_page: 10
      })
      
      // 确保 coupons 是数组
      let coupons = []
      if (Array.isArray(result)) {
        coupons = result
      } else if (result && Array.isArray(result.data)) {
        coupons = result.data
      } else if (result && Array.isArray(result.list)) {
        coupons = result.list
      }
      const total = (result && result.total) || coupons.length
      
      // 格式化优惠券数据
      const formattedCoupons = coupons.map(c => this.formatCoupon(c))
      
      this.setData({
        myCoupons: refresh ? formattedCoupons : [...this.data.myCoupons, ...formattedCoupons],
        myTotal: total,
        myPage: page + 1,
        myNoMore: formattedCoupons.length < 10,
        myLoading: false,
        myLoadingMore: false
      })
    } catch (e) {
      console.error('加载我的优惠券失败:', e)
      this.setData({
        myLoading: false,
        myLoadingMore: false,
        myCoupons: refresh ? [] : this.data.myCoupons
      })
      if (refresh) {
        wx.showToast({ title: '加载失败', icon: 'none' })
      }
    }
  },

  // 加载领券中心
  async loadCenterCoupons(refresh = false) {
    const { centerPage, centerLoadingMore } = this.data
    
    if (!refresh && centerLoadingMore) return
    
    const page = refresh ? 1 : centerPage
    
    this.setData({
      centerLoading: refresh,
      centerLoadingMore: !refresh
    })
    
    try {
      const result = await couponService.getAvailableCoupons({
        page,
        per_page: 10
      })
      
      // 确保 coupons 是数组
      let coupons = []
      if (Array.isArray(result)) {
        coupons = result
      } else if (result && Array.isArray(result.data)) {
        coupons = result.data
      } else if (result && Array.isArray(result.list)) {
        coupons = result.list
      }
      const total = (result && result.total) || coupons.length
      
      // 格式化优惠券数据
      const formattedCoupons = coupons.map(c => this.formatCoupon(c, 'available'))
      
      this.setData({
        centerCoupons: refresh ? formattedCoupons : [...this.data.centerCoupons, ...formattedCoupons],
        centerTotal: total,
        centerPage: page + 1,
        centerNoMore: formattedCoupons.length < 10,
        centerLoading: false,
        centerLoadingMore: false
      })
    } catch (e) {
      console.error('加载领券中心失败:', e)
      this.setData({
        centerLoading: false,
        centerLoadingMore: false,
        centerCoupons: refresh ? [] : this.data.centerCoupons
      })
      if (refresh) {
        wx.showToast({ title: '加载失败', icon: 'none' })
      }
    }
  },

  // 格式化优惠券数据
  formatCoupon(coupon, defaultStatus) {
    // 格式化时间
    const startTime = this.formatDate(coupon.start_time)
    const endTime = this.formatDate(coupon.end_time)
    
    // 确定状态
    let status = defaultStatus || coupon.status || 'unused'
    if (!defaultStatus) {
      if (coupon.used_at) {
        status = 'used'
      } else if (coupon.is_expired || this.isExpired(coupon.end_time)) {
        status = 'expired'
      }
    }
    
    // 确定使用范围文本
    let scopeText = '全场通用'
    if (coupon.scope === 'category') {
      scopeText = coupon.category_names || '指定分类可用'
    } else if (coupon.scope === 'product') {
      scopeText = coupon.product_names || '指定商品可用'
    }
    
    return {
      ...coupon,
      start_time: startTime,
      end_time: endTime,
      status,
      scope_text: scopeText,
      // 兼容不同字段名
      amount: coupon.amount || coupon.discount_amount || coupon.value || 0,
      min_amount: coupon.min_amount || coupon.min_order_amount || 0
    }
  },

  // 格式化日期
  formatDate(dateStr) {
    if (!dateStr) return ''
    const date = new Date(dateStr)
    if (isNaN(date.getTime())) return dateStr
    
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    return `${year}.${month}.${day}`
  },

  // 判断是否过期
  isExpired(endTime) {
    if (!endTime) return false
    const end = new Date(endTime)
    return end.getTime() < Date.now()
  },

  // 切换主Tab
  onMainTabChange(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.activeTab) return
    
    this.setData({ activeTab: key })
    
    // 如果数据为空则加载
    if (key === 'my' && this.data.myCoupons.length === 0) {
      this.loadMyCoupons(true)
    } else if (key === 'center' && this.data.centerCoupons.length === 0) {
      this.loadCenterCoupons(true)
    }
  },

  // 切换状态Tab
  onStatusTabChange(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.myStatus) return
    
    this.setData({
      myStatus: key,
      myCoupons: [],
      myPage: 1,
      myNoMore: false
    })
    
    this.loadMyCoupons(true)
  },

  // 加载更多
  loadMore() {
    const { activeTab, myNoMore, centerNoMore } = this.data
    
    if (activeTab === 'my' && !myNoMore) {
      this.loadMyCoupons(false)
    } else if (activeTab === 'center' && !centerNoMore) {
      this.loadCenterCoupons(false)
    }
  },

  // 领取优惠券
  async onClaimCoupon(e) {
    const { coupon } = e.detail
    const { claimingIds } = this.data
    
    if (!coupon || !coupon.id) return
    
    // 防止重复点击
    if (claimingIds.includes(coupon.id)) return
    
    this.setData({
      claimingIds: [...claimingIds, coupon.id]
    })
    
    try {
      await couponService.claimCoupon(coupon.id)
      
      wx.showToast({ title: '领取成功', icon: 'success' })
      
      // 更新领券中心列表（标记为已领取或移除）
      const centerCoupons = this.data.centerCoupons.map(c => {
        if (c.id === coupon.id) {
          return { ...c, claimed: true }
        }
        return c
      })
      
      this.setData({ centerCoupons })
      
      // 刷新统计和我的优惠券
      this.loadCouponStats()
      
    } catch (e) {
      console.error('领取优惠券失败:', e)
      const message = e.message || (e.data && e.data.message) || '领取失败'
      wx.showToast({ title: message, icon: 'none' })
    } finally {
      this.setData({
        claimingIds: claimingIds.filter(id => id !== coupon.id)
      })
    }
  },

  // 去使用优惠券
  onUseCoupon(e) {
    const { coupon } = e.detail
    
    // 跳转到首页或商品列表
    if (coupon.scope === 'product' && coupon.product_id) {
      // 指定商品
      wx.navigateTo({
        url: `/packageGoods/pages/detail/index?id=${coupon.product_id}`
      })
    } else if (coupon.scope === 'category' && coupon.category_id) {
      // 指定分类
      wx.navigateTo({
        url: `/packageGoods/pages/list/index?category_id=${coupon.category_id}`
      })
    } else {
      // 全场通用 - 跳转首页
      wx.switchTab({ url: '/pages/index/index' })
    }
  },

  // 点击优惠券
  onCouponTap(e) {
    const { coupon } = e.detail
    // 可以跳转到优惠券详情或显示使用说明
    this.showCouponDetail(coupon)
  },

  // 显示优惠券详情
  showCouponDetail(coupon) {
    const scopeText = coupon.scope_text || '全场通用'
    const conditionText = coupon.min_amount > 0 
      ? `满${coupon.min_amount}元可用` 
      : '无门槛'
    
    wx.showModal({
      title: coupon.name,
      content: `优惠金额：¥${coupon.amount}\n使用条件：${conditionText}\n适用范围：${scopeText}\n有效期：${coupon.start_time} - ${coupon.end_time}`,
      showCancel: false,
      confirmText: '知道了'
    })
  }
})
