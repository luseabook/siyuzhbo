// packageUser/pages/promoter/index.js - 推广中心页面
// **Validates: Requirements 28.4, 28.5 (Feature switch page access control for distribution)**
const app = getApp()
const promoterService = require('../../../services/promoter')
const shareUtils = require('../../../utils/share')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    // 加载状态
    loading: true,
    
    // 功能是否启用
    featureEnabled: true,
    
    // 是否是推广员
    isPromoter: false,
    
    // 推广员状态: pending(审核中) | approved(已通过) | rejected(已拒绝) | none(未申请)
    promoterStatus: 'none',
    
    // 推广员信息
    promoterInfo: null,
    
    // 用户基本信息（用于申请表单）
    userInfo: null,
    
    // 分销配置
    config: null,
    
    // 分享统计
    shareStats: null,
    
    // 申请表单 - 只需要邀请码
    applyForm: {
      invite_code: ''
    },
    
    // 申请中
    applying: false,
    
    // 功能菜单
    menuList: [
      { icon: 'friends-o', title: '我的团队', url: '/packageUser/pages/promoter/team' },
      { icon: 'balance-list-o', title: '佣金明细', url: '/packageUser/pages/promoter/commission' },
      { icon: 'cash-back-record', title: '提现记录', url: '/packageUser/pages/promoter/withdraw' },
      { icon: 'share-o', title: '分享推广', url: '/packageUser/pages/promoter/share' }
    ]
  },

  onLoad() {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageUser/pages/promoter/index')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }
    
    this.loadData()
  },

  onShow() {
    // 页面显示时刷新数据
    if (this.data.isPromoter) {
      this.loadPromoterInfo()
    }
  },

  onPullDownRefresh() {
    this.loadData().finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  // 加载数据
  async loadData() {
    this.setData({ loading: true })
    
    try {
      // 先获取分销配置
      const config = await promoterService.getDistributionConfig()
      this.setData({ config })
      
      // 获取用户基本信息
      await this.loadUserBasicInfo()
      
      // 获取推广员信息
      await this.loadPromoterInfo()
    } catch (e) {
      console.error('加载数据失败:', e)
      // 不显示错误提示，因为未申请推广员是正常情况
    } finally {
      this.setData({ loading: false })
    }
  },

  // 加载用户基本信息
  async loadUserBasicInfo() {
    try {
      const info = await promoterService.getUserBasicInfo()
      this.setData({ userInfo: info })
      
      // 根据状态设置推广员状态
      if (info.status === 'approved') {
        this.setData({ isPromoter: true, promoterStatus: 'approved' })
      } else if (info.status === 'pending') {
        this.setData({ isPromoter: false, promoterStatus: 'pending' })
      } else if (info.status === 'rejected') {
        this.setData({ isPromoter: false, promoterStatus: 'rejected' })
      } else {
        this.setData({ isPromoter: false, promoterStatus: 'none' })
      }
    } catch (e) {
      console.error('加载用户信息失败:', e)
    }
  },

  // 加载推广员信息
  async loadPromoterInfo() {
    try {
      const info = await promoterService.getPromoterInfo()
      
      if (info && info.id) {
        const isApproved = info.levelName !== '待审核'
        this.setData({
          isPromoter: isApproved,
          promoterStatus: isApproved ? 'approved' : 'pending',
          promoterInfo: info
        })
        
        // 如果是推广员，加载分享统计
        if (isApproved) {
          this.loadShareStats()
          // 保存推广员ID到全局
          app.globalData.promoterId = info.id
        }
      }
    } catch (e) {
      // 400/404 表示未申请或不是推广员，这是正常情况
      const statusCode = e.statusCode || (e.data && e.data.statusCode)
      const message = e.message || (e.data && e.data.message) || ''
      
      if (statusCode === 404 || statusCode === 400 || 
          message.includes('不是推广员') || message.includes('未申请') || message.includes('用户不存在')) {
        // 保持 loadUserBasicInfo 设置的状态
      } else {
        // 其他错误才抛出
        throw e
      }
    }
  },

  // 加载分享统计
  async loadShareStats() {
    try {
      const stats = await promoterService.getShareStats()
      this.setData({ shareStats: stats })
    } catch (e) {
      console.error('加载分享统计失败:', e)
    }
  },

  // 表单输入
  onInputChange(e) {
    const { field } = e.currentTarget.dataset
    const { value } = e.detail
    this.setData({
      [`applyForm.${field}`]: value
    })
  },

  // 提交申请
  async onSubmitApply() {
    const { applyForm, applying, userInfo } = this.data
    
    if (applying) return
    
    // 检查用户信息
    if (!userInfo || !userInfo.nickname) {
      wx.showToast({ title: '请先完善个人信息', icon: 'none' })
      return
    }
    
    this.setData({ applying: true })
    
    try {
      await promoterService.applyPromoter({
        name: userInfo.nickname,
        phone: userInfo.phone || '',
        invite_code: applyForm.invite_code.trim() || undefined
      })
      
      wx.showToast({ title: '申请已提交', icon: 'success' })
      
      // 刷新状态
      await this.loadUserBasicInfo()
      await this.loadPromoterInfo()
    } catch (e) {
      console.error('申请失败:', e)
      const message = e.message || (e.data && e.data.message) || '申请失败'
      wx.showToast({ title: message, icon: 'none' })
    } finally {
      this.setData({ applying: false })
    }
  },

  // 重新申请
  onReapply() {
    this.setData({ promoterStatus: 'none' })
  },

  // 菜单点击
  onMenuTap(e) {
    const { item } = e.currentTarget.dataset
    
    if (item.url) {
      wx.navigateTo({ url: item.url })
    }
  },

  // 跳转提现
  goToWithdraw() {
    const { promoterInfo, config } = this.data
    
    if (!promoterInfo) return
    
    if (promoterInfo.available_commission <= 0) {
      wx.showToast({ title: '暂无可提现金额', icon: 'none' })
      return
    }
    
    if (config && promoterInfo.available_commission < config.min_withdraw_amount) {
      wx.showToast({ 
        title: `最低提现金额${config.min_withdraw_amount}元`, 
        icon: 'none' 
      })
      return
    }
    
    wx.navigateTo({ url: '/packageUser/pages/promoter/withdraw?action=apply' })
  },

  // 复制邀请码
  copyInviteCode() {
    const { promoterInfo } = this.data
    if (!promoterInfo || !promoterInfo.invite_code) return
    
    wx.setClipboardData({
      data: promoterInfo.invite_code,
      success: () => {
        wx.showToast({ title: '已复制邀请码', icon: 'success' })
      }
    })
  },

  // 分享给好友
  onShareAppMessage() {
    const { promoterInfo } = this.data
    const { path } = shareUtils.getShareParams('/pages/index/index')
    
    // 记录分享
    shareUtils.recordShare('page', 'promoter', 'friend')
    
    return {
      title: '加入我们，一起赚钱',
      path,
      imageUrl: '' // 可配置分享图片
    }
  },

  // 分享到朋友圈
  onShareTimeline() {
    const { path, query } = shareUtils.getShareParams('/pages/index/index')
    
    // 记录分享
    shareUtils.recordShare('page', 'promoter', 'timeline')
    
    return {
      title: '加入我们，一起赚钱',
      query
    }
  }
})
