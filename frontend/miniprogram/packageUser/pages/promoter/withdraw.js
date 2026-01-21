// packageUser/pages/promoter/withdraw.js - 提现页面
// **Validates: Requirements 28.4, 28.5 (Feature switch page access control for distribution)**
const promoterService = require('../../../services/promoter')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    // 功能是否启用
    featureEnabled: true,
    
    // 当前视图: apply(申请提现) | list(提现记录)
    currentView: 'list',
    
    // 推广员信息
    promoterInfo: null,
    
    // 分销配置
    config: null,
    
    // 提现表单
    withdrawForm: {
      amount: ''
    },
    
    // 提现中
    withdrawing: false,
    
    // 提现记录列表
    withdrawList: [],
    
    // 加载状态
    loading: true,
    loadingMore: false,
    noMore: false,
    
    // 分页
    page: 1,
    total: 0,
    
    // 状态筛选
    currentStatus: 'all',
    statusTabs: [
      { key: 'all', name: '全部' },
      { key: 'pending', name: '审核中' },
      { key: 'approved', name: '已通过' },
      { key: 'rejected', name: '已拒绝' },
      { key: 'completed', name: '已完成' }
    ]
  },

  onLoad(options) {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageUser/pages/promoter/withdraw')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }
    
    // 支持从外部指定初始视图
    if (options.action === 'apply') {
      this.setData({ currentView: 'apply' })
    }
    
    this.loadData()
  },

  onPullDownRefresh() {
    this.loadData().finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  onReachBottom() {
    if (this.data.currentView === 'list') {
      this.loadMore()
    }
  },

  // 加载数据
  async loadData() {
    this.setData({ loading: true })
    
    try {
      // 并行加载推广员信息、配置和提现记录
      const [info, config] = await Promise.all([
        promoterService.getPromoterInfo(),
        promoterService.getDistributionConfig()
      ])
      
      this.setData({
        promoterInfo: info,
        config
      })
      
      // 加载提现记录
      await this.loadWithdrawList(true)
    } catch (e) {
      console.error('加载数据失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  // 加载提现记录
  async loadWithdrawList(refresh = false) {
    const { currentStatus, page, loadingMore } = this.data
    
    if (!refresh && loadingMore) return
    
    const currentPage = refresh ? 1 : page
    
    this.setData({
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
      
      const result = await promoterService.getWithdrawList(params)
      
      // 兼容多种返回格式
      let list = []
      let total = 0
      
      if (Array.isArray(result)) {
        list = result
        total = result.length
      } else if (result && typeof result === 'object') {
        list = result.data || result.items || result.list || []
        total = result.total || list.length
      }
      
      // 确保 list 是数组
      if (!Array.isArray(list)) {
        list = []
      }
      
      // 格式化数据
      const formattedList = list.map(item => this.formatWithdraw(item))
      
      this.setData({
        withdrawList: refresh ? formattedList : [...this.data.withdrawList, ...formattedList],
        total,
        page: currentPage + 1,
        noMore: formattedList.length < 20,
        loadingMore: false
      })
    } catch (e) {
      console.error('加载提现记录失败:', e)
      // 出错时设置空列表，不显示错误
      if (refresh) {
        this.setData({ 
          withdrawList: [],
          total: 0,
          noMore: true
        })
      }
      this.setData({ loadingMore: false })
    }
  },

  // 格式化提现数据
  formatWithdraw(withdraw) {
    // 状态文本和样式
    const statusMap = {
      pending: { text: '审核中', class: 'pending' },
      approved: { text: '已通过', class: 'approved' },
      rejected: { text: '已拒绝', class: 'rejected' },
      completed: { text: '已完成', class: 'completed' }
    }
    
    const statusInfo = statusMap[withdraw.status] || { text: '未知', class: '' }
    
    return {
      ...withdraw,
      // 格式化时间
      created_at_formatted: this.formatDate(withdraw.created_at),
      completed_at_formatted: this.formatDate(withdraw.completed_at),
      // 格式化金额
      amount_formatted: this.formatMoney(withdraw.amount),
      // 状态信息
      status_text: statusInfo.text,
      status_class: statusInfo.class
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

  // 切换视图
  onViewChange(e) {
    const { view } = e.currentTarget.dataset
    if (view === this.data.currentView) return
    
    this.setData({ currentView: view })
    
    if (view === 'list' && this.data.withdrawList.length === 0) {
      this.loadWithdrawList(true)
    }
  },

  // 切换状态筛选
  onStatusChange(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.currentStatus) return
    
    this.setData({
      currentStatus: key,
      withdrawList: [],
      page: 1,
      noMore: false
    })
    
    this.loadWithdrawList(true)
  },

  // 加载更多
  loadMore() {
    if (this.data.noMore || this.data.loadingMore) return
    this.loadWithdrawList(false)
  },

  // 输入金额
  onAmountInput(e) {
    let value = e.detail.value
    
    // 限制只能输入数字和小数点
    value = value.replace(/[^\d.]/g, '')
    
    // 限制只能有一个小数点
    const parts = value.split('.')
    if (parts.length > 2) {
      value = parts[0] + '.' + parts.slice(1).join('')
    }
    
    // 限制小数点后两位
    if (parts.length === 2 && parts[1].length > 2) {
      value = parts[0] + '.' + parts[1].slice(0, 2)
    }
    
    this.setData({
      'withdrawForm.amount': value
    })
  },

  // 全部提现
  onWithdrawAll() {
    const { promoterInfo } = this.data
    if (!promoterInfo) return
    
    this.setData({
      'withdrawForm.amount': this.formatMoney(promoterInfo.available_commission)
    })
  },

  // 提交提现申请
  async onSubmitWithdraw() {
    const { withdrawForm, promoterInfo, config, withdrawing } = this.data
    
    if (withdrawing) return
    
    const amount = parseFloat(withdrawForm.amount)
    
    // 验证金额
    if (!amount || amount <= 0) {
      wx.showToast({ title: '请输入提现金额', icon: 'none' })
      return
    }
    
    if (amount > promoterInfo.available_commission) {
      wx.showToast({ title: '提现金额不能超过可提现余额', icon: 'none' })
      return
    }
    
    if (config && amount < config.min_withdraw_amount) {
      wx.showToast({ 
        title: `最低提现金额${config.min_withdraw_amount}元`, 
        icon: 'none' 
      })
      return
    }
    
    this.setData({ withdrawing: true })
    
    try {
      await promoterService.applyWithdraw({ amount })
      
      wx.showToast({ title: '提现申请已提交', icon: 'success' })
      
      // 清空表单
      this.setData({
        'withdrawForm.amount': ''
      })
      
      // 刷新数据
      await this.loadData()
      
      // 切换到记录列表
      this.setData({ currentView: 'list' })
    } catch (e) {
      console.error('提现申请失败:', e)
      const message = e.message || (e.data && e.data.message) || '提现申请失败'
      wx.showToast({ title: message, icon: 'none' })
    } finally {
      this.setData({ withdrawing: false })
    }
  },

  // 查看提现详情
  onWithdrawTap(e) {
    const { withdraw } = e.currentTarget.dataset
    
    let content = `提现金额：¥${withdraw.amount_formatted}\n申请时间：${withdraw.created_at_formatted}\n状态：${withdraw.status_text}`
    
    if (withdraw.status === 'rejected' && withdraw.reject_reason) {
      content += `\n拒绝原因：${withdraw.reject_reason}`
    }
    
    if (withdraw.status === 'completed' && withdraw.completed_at_formatted) {
      content += `\n完成时间：${withdraw.completed_at_formatted}`
    }
    
    wx.showModal({
      title: '提现详情',
      content,
      showCancel: false,
      confirmText: '知道了'
    })
  }
})
