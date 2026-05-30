// packageLive/pages/list/index.js - 直播列表页
// **Validates: Requirements 28.2, 28.3, 28.5 (Feature switch page access control)**
const liveService = require('../../../services/live')
const { featureSwitchStore } = require('../../../store/featureSwitch')
const { userStore } = require('../../../store/user')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    loading: true,
    liveRooms: [],
    page: 1,
    perPage: 10,
    hasMore: true,
    activeTab: 'all', // all, live, pending
    tabs: [
      { key: 'all', name: '全部' },
      { key: 'live', name: '直播中' },
      { key: 'pending', name: '预告' },
      { key: 'playback', name: '回放' }
    ],
    subscribedRooms: {}, // 已预约的直播间
    featureEnabled: false
  },

  onLoad() {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageLive/pages/list/index')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }
    this.setData({ featureEnabled: true })

    if (typeof wx.setNavigationBarTitle === 'function') {
      wx.setNavigationBarTitle({ title: '直播列表' })
    }

    this.loadSubscribedRooms()
    this.loadLiveRooms()
  },

  onShow() {
    // 每次显示时检查功能开关
    this.checkFeatureEnabled()
  },

  onPullDownRefresh() {
    this.setData({ page: 1, liveRooms: [], hasMore: true })
    this.loadLiveRooms().finally(() => wx.stopPullDownRefresh())
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadLiveRooms()
    }
  },

  /**
   * 检查直播功能是否启用
   * Requirements 28.2, 28.3, 28.5: 功能开关页面访问控制
   */
  checkFeatureEnabled() {
    const enabled = featureSwitchStore.enableLive
    this.setData({ featureEnabled: enabled })

    if (!enabled) {
      // 审核模式下静默跳转，不显示任何提示
      if (featureSwitchStore.reviewMode) {
        wx.reLaunch({ url: '/pages/index/index' })
      } else {
        wx.showModal({
          title: '提示',
          content: '该功能暂未开放',
          showCancel: false,
          success: () => {
            wx.navigateBack({ fail: () => wx.switchTab({ url: '/pages/index/index' }) })
          }
        })
      }
    }
  },

  /**
   * 加载已预约的直播间
   */
  loadSubscribedRooms() {
    const subscribed = wx.getStorageSync('subscribed_rooms') || {}
    this.setData({ subscribedRooms: subscribed })
  },

  /**
   * 切换Tab
   */
  onTabChange(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.activeTab) return

    // 如果是回放Tab，跳转到回放列表页
    if (key === 'playback') {
      wx.navigateTo({ url: '/packageLive/pages/playback-list/index' })
      return
    }

    this.setData({
      activeTab: key,
      page: 1,
      liveRooms: [],
      hasMore: true,
      loading: true
    })
    this.loadLiveRooms()
  },

  /**
   * 加载直播间列表
   */
  async loadLiveRooms() {
    if (!this.data.featureEnabled) return

    this.setData({ loading: true })

    try {
      const params = {
        page: this.data.page,
        per_page: this.data.perPage
      }

      // 根据Tab筛选状态
      if (this.data.activeTab !== 'all') {
        params.status = this.data.activeTab
      }

      const result = await liveService.getLiveRooms(params)
      const newRooms = result.data || []

      // 格式化数据
      const formattedRooms = newRooms.map(room => ({
        ...room,
        statusText: liveService.formatStatus(room.status),
        viewCountText: liveService.formatViewCount(room.view_count),
        scheduleTimeText: room.status === 'pending' ?
          liveService.formatScheduleTime(room.start_time) : '',
        isSubscribed: !!this.data.subscribedRooms[room.id]
      }))

      this.setData({
        liveRooms: this.data.page === 1 ? formattedRooms : [...this.data.liveRooms, ...formattedRooms],
        page: this.data.page + 1,
        hasMore: newRooms.length >= this.data.perPage,
        loading: false
      })
    } catch (e) {
      console.error('加载直播列表失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
      this.setData({ loading: false })
    }
  },

  /**
   * 进入直播间
   */
  async goToRoom(e) {
    const { id, status } = e.currentTarget.dataset

    // 检查登录状态
    if (!userStore.isLoggedIn) {
      wx.showModal({
        title: '提示',
        content: '请先登录后再进入直播间',
        confirmText: '去登录',
        success: (res) => {
          if (res.confirm) {
            wx.navigateTo({ url: '/pages/login/index' })
          }
        }
      })
      return
    }

    // 预告状态的直播间不能进入
    if (status === 'pending') {
      wx.showToast({ title: '直播尚未开始', icon: 'none' })
      return
    }

    // 已结束的直播间跳转到回放
    if (status === 'ended') {
      wx.navigateTo({ url: `/packageLive/pages/playback/index?id=${id}` })
      return
    }

    wx.showLoading({ title: '进入直播间...', mask: true })

    try {
      // 检查用户状态（禁言/拉黑）
      const userStatus = await liveService.checkUserStatus(id)

      if (userStatus.is_banned) {
        wx.hideLoading()
        wx.showModal({
          title: '无法进入',
          content: '您已被拉黑，无法进入直播间',
          showCancel: false
        })
        return
      }

      // 调用进入直播间API
      await liveService.enterRoom(id)

      wx.hideLoading()

      // 跳转到直播间页面，传递禁言状态
      wx.navigateTo({
        url: `/packageLive/pages/room/index?id=${id}&muted=${userStatus.is_muted ? 1 : 0}`
      })
    } catch (e) {
      wx.hideLoading()
      console.error('进入直播间失败:', e)

      // 处理特定错误
      if (e.statusCode === 403 || (e.message && e.message.includes('banned')) || (e.message && e.message.includes('拉黑'))) {
        wx.showModal({
          title: '无法进入',
          content: '您已被拉黑，无法进入直播间',
          showCancel: false
        })
      } else {
        wx.showToast({ title: e.message || '进入失败', icon: 'none' })
      }
    }
  },

  /**
   * 预约/取消预约直播提醒
   */
  async toggleSubscribe(e) {
    const { id, subscribed } = e.currentTarget.dataset

    // 阻止事件冒泡
    e.stopPropagation && e.stopPropagation()

    // 检查登录状态
    if (!userStore.isLoggedIn) {
      wx.showModal({
        title: '提示',
        content: '请先登录后再预约',
        confirmText: '去登录',
        success: (res) => {
          if (res.confirm) {
            wx.navigateTo({ url: '/pages/login/index' })
          }
        }
      })
      return
    }

    try {
      if (subscribed) {
        // 取消预约
        await liveService.unsubscribeReminder(id)

        // 更新本地存储
        const subscribedRooms = { ...this.data.subscribedRooms }
        delete subscribedRooms[id]
        wx.setStorageSync('subscribed_rooms', subscribedRooms)

        // 更新状态
        this.updateRoomSubscribeStatus(id, false)
        wx.showToast({ title: '已取消预约', icon: 'success' })
      } else {
        // 请求订阅消息权限
        await this.requestSubscribeMessage()

        // 预约
        await liveService.subscribeReminder(id)

        // 更新本地存储
        const subscribedRooms = { ...this.data.subscribedRooms, [id]: true }
        wx.setStorageSync('subscribed_rooms', subscribedRooms)

        // 更新状态
        this.updateRoomSubscribeStatus(id, true)
        wx.showToast({ title: '预约成功', icon: 'success' })
      }
    } catch (e) {
      console.error('预约操作失败:', e)
      wx.showToast({ title: e.message || '操作失败', icon: 'none' })
    }
  },

  /**
   * 更新直播间预约状态
   */
  updateRoomSubscribeStatus(roomId, isSubscribed) {
    const liveRooms = this.data.liveRooms.map(room => {
      if (room.id === roomId) {
        return { ...room, isSubscribed }
      }
      return room
    })

    const subscribedRooms = { ...this.data.subscribedRooms }
    if (isSubscribed) {
      subscribedRooms[roomId] = true
    } else {
      delete subscribedRooms[roomId]
    }

    this.setData({ liveRooms, subscribedRooms })
  },

  /**
   * 请求订阅消息权限
   */
  requestSubscribeMessage() {
    return new Promise((resolve, reject) => {
      // 获取订阅消息模板ID（需要在微信公众平台配置）
      const tmplIds = ['your_template_id'] // 替换为实际的模板ID

      wx.requestSubscribeMessage({
        tmplIds,
        success: (res) => {
          // 用户同意或拒绝都继续
          resolve(res)
        },
        fail: (err) => {
          // 订阅消息失败不影响预约功能
          console.warn('订阅消息请求失败:', err)
          resolve(err)
        }
      })
    })
  },

  /**
   * 分享
   */
  onShareAppMessage() {
    return {
      title: '精彩直播等你来看',
      path: '/packageLive/pages/list/index',
      imageUrl: '' // 可配置分享图片
    }
  },

  onShareTimeline() {
    return {
      title: '精彩直播等你来看',
      query: ''
    }
  }
})
