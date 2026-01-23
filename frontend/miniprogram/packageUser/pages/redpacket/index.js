// packageUser/pages/redpacket/index.js - 我的红包页面
// **Validates: Requirements 28.8 (Feature switch page access control for red packet)**
const app = getApp()
const redpacketService = require('../../../services/redpacket')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    // 功能是否启用
    featureEnabled: true,

    // 直播功能是否启用（审核模式下隐藏直播相关入口）
    enableLive: false,

    // 红包余额信息
    balance: '0.00',
    totalReceived: '0.00',

    // 当前Tab: received(领取记录) | used(使用记录)
    activeTab: 'received',

    // Tab配置
    tabs: [
      { key: 'received', name: '领取记录' },
      { key: 'used', name: '使用记录' }
    ],

    // 领取记录数据
    receivedRecords: [],
    receivedLoading: true,
    receivedLoadingMore: false,
    receivedNoMore: false,
    receivedPage: 1,

    // 使用记录数据
    usedRecords: [],
    usedLoading: true,
    usedLoadingMore: false,
    usedNoMore: false,
    usedPage: 1,

    // 页面加载状态
    pageLoading: true
  },

  onLoad() {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageUser/pages/redpacket/index')) {
      this.setData({ featureEnabled: false, pageLoading: false })
      return
    }

    this.loadData()
  },

  onShow() {
    // 页面显示时刷新余额
    this.loadBalance()
    // 更新直播功能开关状态
    this.updateFeatureSwitchState()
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
    this.setData({ pageLoading: true })

    try {
      await Promise.all([
        this.loadBalance(),
        this.loadReceivedRecords(true)
      ])
    } catch (e) {
      console.error('加载数据失败:', e)
    } finally {
      this.setData({ pageLoading: false })
    }
  },

  // 刷新当前Tab数据
  async refreshCurrentTab() {
    await this.loadBalance()

    const { activeTab } = this.data
    if (activeTab === 'received') {
      await this.loadReceivedRecords(true)
    } else {
      await this.loadUsedRecords(true)
    }
  },

  // 加载红包余额
  async loadBalance() {
    try {
      const result = await redpacketService.getRedPacketBalance()
      this.setData({
        balance: redpacketService.formatAmount(result.balance),
        totalReceived: redpacketService.formatAmount(result.total_received)
      })
    } catch (e) {
      console.error('加载红包余额失败:', e)
    }
  },

  // 加载领取记录
  async loadReceivedRecords(refresh = false) {
    const { receivedPage, receivedLoadingMore } = this.data

    if (!refresh && receivedLoadingMore) return

    const page = refresh ? 1 : receivedPage

    this.setData({
      receivedLoading: refresh,
      receivedLoadingMore: !refresh
    })

    try {
      const result = await redpacketService.getRedPacketRecords({
        page,
        per_page: 10
      })

      const records = (result.data || []).map(r => this.formatRecord(r, 'received'))

      this.setData({
        receivedRecords: refresh ? records : [...this.data.receivedRecords, ...records],
        receivedPage: page + 1,
        receivedNoMore: records.length < 10,
        receivedLoading: false,
        receivedLoadingMore: false
      })
    } catch (e) {
      console.error('加载领取记录失败:', e)
      this.setData({
        receivedLoading: false,
        receivedLoadingMore: false
      })
      if (refresh) {
        wx.showToast({ title: '加载失败', icon: 'none' })
      }
    }
  },

  // 加载使用记录
  async loadUsedRecords(refresh = false) {
    const { usedPage, usedLoadingMore } = this.data

    if (!refresh && usedLoadingMore) return

    const page = refresh ? 1 : usedPage

    this.setData({
      usedLoading: refresh,
      usedLoadingMore: !refresh
    })

    try {
      const result = await redpacketService.getRedPacketUsageRecords({
        page,
        per_page: 10
      })

      const records = (result.data || []).map(r => this.formatRecord(r, 'used'))

      this.setData({
        usedRecords: refresh ? records : [...this.data.usedRecords, ...records],
        usedPage: page + 1,
        usedNoMore: records.length < 10,
        usedLoading: false,
        usedLoadingMore: false
      })
    } catch (e) {
      console.error('加载使用记录失败:', e)
      this.setData({
        usedLoading: false,
        usedLoadingMore: false
      })
      if (refresh) {
        wx.showToast({ title: '加载失败', icon: 'none' })
      }
    }
  },

  // 格式化记录
  formatRecord(record, type) {
    return {
      ...record,
      amount: redpacketService.formatAmount(record.amount),
      created_at: redpacketService.formatDateTime(record.created_at),
      source_text: type === 'received'
        ? redpacketService.getSourceText(record.source)
        : (record.order_no ? `订单: ${record.order_no}` : '订单抵扣'),
      type
    }
  },

  // 切换Tab
  onTabChange(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.activeTab) return

    this.setData({ activeTab: key })

    // 如果数据为空则加载
    if (key === 'received' && this.data.receivedRecords.length === 0) {
      this.loadReceivedRecords(true)
    } else if (key === 'used' && this.data.usedRecords.length === 0) {
      this.loadUsedRecords(true)
    }
  },

  // 加载更多
  loadMore() {
    const { activeTab, receivedNoMore, usedNoMore } = this.data

    if (activeTab === 'received' && !receivedNoMore) {
      this.loadReceivedRecords(false)
    } else if (activeTab === 'used' && !usedNoMore) {
      this.loadUsedRecords(false)
    }
  },

  // 更新功能开关状态
  updateFeatureSwitchState() {
    const { featureSwitchStore } = require('../../../store/featureSwitch')
    this.setData({ enableLive: featureSwitchStore.enableLive })
  },

  // 跳转到直播列表
  goToLive() {
    if (!app.isFeatureEnabled('live')) {
      wx.showToast({ title: '直播功能暂未开放', icon: 'none' })
      return
    }
    wx.navigateTo({ url: '/packageLive/pages/list/index' })
  },

  // 跳转到商城首页
  goToShop() {
    wx.switchTab({ url: '/pages/index/index' })
  }
})
