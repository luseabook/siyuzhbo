// packageUser/pages/promoter/team.js - 团队管理页面
// **Validates: Requirements 28.4, 28.5 (Feature switch page access control for distribution)**
const promoterService = require('../../../services/promoter')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    // 功能是否启用
    featureEnabled: true,
    
    // 当前筛选层级: all | 1(直推) | 2(间推)
    currentLevel: 'all',
    
    // 层级Tab配置
    levelTabs: [
      { key: 'all', name: '全部' },
      { key: '1', name: '直推' },
      { key: '2', name: '间推' }
    ],
    
    // 团队成员列表
    teamList: [],
    
    // 加载状态
    loading: true,
    loadingMore: false,
    noMore: false,
    
    // 分页
    page: 1,
    total: 0,
    
    // 统计数据
    stats: {
      total: 0,
      direct: 0,
      indirect: 0
    }
  },

  onLoad() {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageUser/pages/promoter/team')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }
    
    this.loadStats()
    this.loadTeamList(true)
  },

  onPullDownRefresh() {
    Promise.all([
      this.loadStats(),
      this.loadTeamList(true)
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
          total: info.team_count || 0,
          direct: info.direct_count || 0,
          indirect: info.indirect_count || 0
        }
      })
    } catch (e) {
      console.error('加载统计失败:', e)
    }
  },

  // 加载团队列表
  async loadTeamList(refresh = false) {
    const { currentLevel, page, loadingMore } = this.data
    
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
      
      // 添加层级筛选
      if (currentLevel !== 'all') {
        params.level = parseInt(currentLevel)
      }
      
      const result = await promoterService.getTeamList(params)
      
      const list = result.data || result || []
      const total = result.total || list.length
      
      // 格式化数据
      const formattedList = list.map(item => this.formatMember(item))
      
      this.setData({
        teamList: refresh ? formattedList : [...this.data.teamList, ...formattedList],
        total,
        page: currentPage + 1,
        noMore: formattedList.length < 20,
        loading: false,
        loadingMore: false
      })
    } catch (e) {
      console.error('加载团队列表失败:', e)
      this.setData({
        loading: false,
        loadingMore: false
      })
      if (refresh) {
        wx.showToast({ title: '加载失败', icon: 'none' })
      }
    }
  },

  // 格式化成员数据
  formatMember(member) {
    return {
      ...member,
      // 格式化加入时间
      joined_at_formatted: this.formatDate(member.joined_at),
      // 层级文本
      level_text: member.level === 1 ? '直推' : '间推',
      // 格式化金额
      order_amount_formatted: this.formatMoney(member.order_amount),
      commission_amount_formatted: this.formatMoney(member.commission_amount)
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
    return `${year}-${month}-${day}`
  },

  // 格式化金额
  formatMoney(amount) {
    if (!amount && amount !== 0) return '0.00'
    return parseFloat(amount).toFixed(2)
  },

  // 切换层级Tab
  onLevelChange(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.currentLevel) return
    
    this.setData({
      currentLevel: key,
      teamList: [],
      page: 1,
      noMore: false
    })
    
    this.loadTeamList(true)
  },

  // 加载更多
  loadMore() {
    if (this.data.noMore || this.data.loadingMore) return
    this.loadTeamList(false)
  },

  // 查看成员详情
  onMemberTap(e) {
    const { member } = e.currentTarget.dataset
    // 可以跳转到成员详情页或显示更多信息
    wx.showModal({
      title: member.nickname || '团队成员',
      content: `加入时间：${member.joined_at_formatted}\n订单数：${member.order_count || 0}\n订单金额：¥${member.order_amount_formatted}\n贡献佣金：¥${member.commission_amount_formatted}`,
      showCancel: false,
      confirmText: '知道了'
    })
  }
})
