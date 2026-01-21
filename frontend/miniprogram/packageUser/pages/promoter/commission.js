// packageUser/pages/promoter/commission.js - 佣金明细页面
// **Validates: Requirements 28.4, 28.5 (Feature switch page access control for distribution)**
const promoterService = require('../../../services/promoter')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    // 功能是否启用
    featureEnabled: true,
    
    // 当前筛选状态: all | pending | settled | cancelled
    currentStatus: 'all',
    
    // 状态Tab配置
    statusTabs: [
      { key: 'all', name: '全部' },
      { key: 'pending', name: '待结算' },
      { key: 'settled', name: '已结算' },
      { key: 'cancelled', name: '已取消' }
    ],
    
    // 佣金列表
    commissionList: [],
    
    // 加载状态
    loading: true,
    loadingMore: false,
    noMore: false,
    
    // 分页
    page: 1,
    total: 0,
    
    // 统计数据
    stats: {
      total: '0.00',
      pending: '0.00',
      settled: '0.00'
    }
  },

  onLoad() {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageUser/pages/promoter/commission')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }
    
    this.loadStats()
    this.loadCommissionList(true)
  },

  onPullDownRefresh() {
    Promise.all([
      this.loadStats(),
      this.loadCommissionList(true)
    ]).finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  onReachBottom() {
    this.loadMore()
  },

  // 加载统计数据
  async loadStats() {
    try {
      const info = await promoterService.getPromoterInfo()
      this.setData({
        stats: {
          total: this.formatMoney(info.total_commission),
          pending: this.formatMoney(info.pending_commission),
          settled: this.formatMoney(info.withdrawn_commission)
        }
      })
    } catch (e) {
      console.error('加载统计失败:', e)
    }
  },

  // 加载佣金列表
  async loadCommissionList(refresh = false) {
    const { currentStatus, page, loadingMore } = this.data
    
    if (!refresh && loadingMore) return
    
    const currentPage = refresh ? 1 : page
    
    this.setData({
      loading: refresh,
      loadingMore: !refresh
    })
    
    try {
      const params = {
        page: currentPage,
        per_page: 20
      }
      
      // 添加状态筛选
      if (currentStatus !== 'all') {
        params.status = currentStatus
      }
      
      const result = await promoterService.getCommissionList(params)
      
      const list = result.data || result || []
      const total = result.total || list.length
      
      // 格式化数据
      const formattedList = list.map(item => this.formatCommission(item))
      
      this.setData({
        commissionList: refresh ? formattedList : [...this.data.commissionList, ...formattedList],
        total,
        page: currentPage + 1,
        noMore: formattedList.length < 20,
        loading: false,
        loadingMore: false
      })
    } catch (e) {
      console.error('加载佣金列表失败:', e)
      this.setData({
        loading: false,
        loadingMore: false
      })
      if (refresh) {
        wx.showToast({ title: '加载失败', icon: 'none' })
      }
    }
  },

  // 格式化佣金数据
  formatCommission(commission) {
    // 状态文本和样式
    const statusMap = {
      pending: { text: '待结算', class: 'pending' },
      settled: { text: '已结算', class: 'settled' },
      cancelled: { text: '已取消', class: 'cancelled' }
    }
    
    const statusInfo = statusMap[commission.status] || { text: '未知', class: '' }
    
    return {
      ...commission,
      // 格式化时间
      created_at_formatted: this.formatDate(commission.created_at),
      settled_at_formatted: this.formatDate(commission.settled_at),
      // 格式化金额
      commission_amount_formatted: this.formatMoney(commission.commission_amount),
      order_amount_formatted: this.formatMoney(commission.order_amount),
      // 状态信息
      status_text: statusInfo.text,
      status_class: statusInfo.class,
      // 层级文本
      level_text: commission.level === 1 ? '直推' : '间推'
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
    const hour = String(date.getHours()).padStart(2, '0')
    const minute = String(date.getMinutes()).padStart(2, '0')
    return `${year}-${month}-${day} ${hour}:${minute}`
  },

  // 格式化金额
  formatMoney(amount) {
    if (!amount && amount !== 0) return '0.00'
    return parseFloat(amount).toFixed(2)
  },

  // 切换状态Tab
  onStatusChange(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.currentStatus) return
    
    this.setData({
      currentStatus: key,
      commissionList: [],
      page: 1,
      noMore: false
    })
    
    this.loadCommissionList(true)
  },

  // 加载更多
  loadMore() {
    if (this.data.noMore || this.data.loadingMore) return
    this.loadCommissionList(false)
  },

  // 查看订单详情
  onCommissionTap(e) {
    const { commission } = e.currentTarget.dataset
    
    if (commission.order_id) {
      wx.navigateTo({
        url: `/packageOrder/pages/detail/index?id=${commission.order_id}`
      })
    }
  }
})
