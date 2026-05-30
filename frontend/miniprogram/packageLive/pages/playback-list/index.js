// packageLive/pages/playback-list/index.js - 回放列表页
// Requirements: 18.1 - 回放列表展示
// **Validates: Requirements 28.2, 28.3, 28.5 (Feature switch page access control)**

const liveService = require('../../../services/live')
const { featureSwitchStore } = require('../../../store/featureSwitch')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    loading: true,
    playbackList: [],
    page: 1,
    perPage: 10,
    hasMore: true,
    featureEnabled: false
  },

  onLoad() {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageLive/pages/playback-list/index')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }
    this.setData({ featureEnabled: true })

    if (typeof wx.setNavigationBarTitle === 'function') {
      wx.setNavigationBarTitle({ title: '直播回放' })
    }

    this.loadPlaybackList()
  },

  onShow() {
    this.checkFeatureEnabled()
  },

  onPullDownRefresh() {
    this.setData({ page: 1, playbackList: [], hasMore: true })
    this.loadPlaybackList().finally(() => wx.stopPullDownRefresh())
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadPlaybackList()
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
   * 加载回放列表 - Requirements 18.1
   */
  async loadPlaybackList() {
    if (!this.data.featureEnabled) return

    this.setData({ loading: true })

    try {
      const params = {
        page: this.data.page,
        per_page: this.data.perPage
      }

      const result = await liveService.getPlaybackList(params)
      const newPlaybacks = result.data || []

      // 格式化数据
      const formattedPlaybacks = newPlaybacks.map(item => ({
        ...item,
        durationText: this.formatDuration(item.duration),
        viewCountText: liveService.formatViewCount(item.view_count),
        createdAtText: this.formatDate(item.created_at || item.end_time)
      }))

      this.setData({
        playbackList: this.data.page === 1 ? formattedPlaybacks : [...this.data.playbackList, ...formattedPlaybacks],
        page: this.data.page + 1,
        hasMore: newPlaybacks.length >= this.data.perPage,
        loading: false
      })
    } catch (e) {
      console.error('加载回放列表失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
      this.setData({ loading: false })
    }
  },

  /**
   * 格式化时长
   * @param {number} seconds - 秒数
   * @returns {string}
   */
  formatDuration(seconds) {
    if (!seconds || seconds <= 0) return '00:00'

    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    const secs = Math.floor(seconds % 60)

    if (hours > 0) {
      return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
    }
    return `${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
  },

  /**
   * 格式化日期
   * @param {string} dateStr - 日期字符串
   * @returns {string}
   */
  formatDate(dateStr) {
    if (!dateStr) return ''

    const date = new Date(dateStr)
    const now = new Date()
    const diff = now.getTime() - date.getTime()
    const days = Math.floor(diff / (24 * 60 * 60 * 1000))

    if (days === 0) {
      return '今天'
    } else if (days === 1) {
      return '昨天'
    } else if (days < 7) {
      return `${days}天前`
    } else {
      const month = (date.getMonth() + 1).toString().padStart(2, '0')
      const day = date.getDate().toString().padStart(2, '0')
      return `${month}-${day}`
    }
  },

  /**
   * 跳转到回放播放页 - Requirements 18.2
   */
  goToPlayback(e) {
    const { id, roomId } = e.currentTarget.dataset
    const playbackId = id || roomId

    wx.navigateTo({
      url: `/packageLive/pages/playback/index?id=${playbackId}`
    })
  },

  /**
   * 分享
   */
  onShareAppMessage() {
    return {
      title: '精彩直播回放',
      path: '/packageLive/pages/playback-list/index',
      imageUrl: ''
    }
  },

  onShareTimeline() {
    return {
      title: '精彩直播回放',
      query: ''
    }
  }
})
