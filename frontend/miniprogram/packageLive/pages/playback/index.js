// packageLive/pages/playback/index.js - 回放播放页
// Requirements: 18.2 - 视频播放控制
// Requirements: 18.3 - 商品时间轴同步
// Requirements: 18.4 - 进度跳转与商品同步
// **Validates: Requirements 28.2, 28.3, 28.5 (Feature switch page access control)**

const liveService = require('../../../services/live')
const { featureSwitchStore } = require('../../../store/featureSwitch')
const { userStore } = require('../../../store/user')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    playbackId: '',
    playbackInfo: null,
    loading: true,
    error: null,

    // 播放状态 - Requirements 18.2
    playUrl: '',
    isPlaying: false,
    isMuted: false,
    isFullscreen: false,
    showControls: true,

    // 进度相关 - Requirements 18.2
    currentTime: 0,        // 当前播放时间（秒）
    duration: 0,           // 总时长（秒）
    progress: 0,           // 播放进度（0-100）
    buffered: 0,           // 缓冲进度（0-100）
    currentTimeText: '00:00',
    durationText: '00:00',

    // 商品相关 - Requirements 18.3, 18.4
    productList: [],
    productTimeline: [],   // 商品时间轴 [{time: 秒, product_id: '', action: 'explain_start/explain_end'}]
    currentProduct: null,  // 当前时间点对应的商品
    showProductList: false,

    // 功能开关
    featureEnabled: false,

    // 播放速度
    playbackRate: 1.0,
    playbackRates: [0.5, 0.75, 1.0, 1.25, 1.5, 2.0],
    showRateSelector: false
  },

  // 视频上下文
  videoContext: null,

  // 控制栏隐藏定时器
  controlsTimer: null,

  // 商品时间轴检查定时器
  timelineCheckTimer: null,

  onLoad(options) {
    // 使用功能守卫检查页面访问权限，必须早于参数校验，避免审核模式暴露回放文案
    if (!guardPage('/packageLive/pages/playback/index')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }
    this.setData({ featureEnabled: true })

    const playbackId = options.id || options.room_id || options.playback_id

    if (!playbackId) {
      this.setData({
        loading: false,
        error: '回放ID无效'
      })
      return
    }

    this.setData({ playbackId })

    this.initPlayback()
  },

  onReady() {
    if (!this.data.featureEnabled) return
    this.videoContext = wx.createVideoContext('playbackVideo', this)
  },

  onShow() {
    // 恢复播放
    if (this.data.playUrl && this.data.isPlaying) {
      this.videoContext && this.videoContext.play()
    }
  },

  onHide() {
    // 暂停播放
    this.videoContext && this.videoContext.pause()
    this.clearControlsTimer()
  },

  onUnload() {
    this.clearControlsTimer()
    this.clearTimelineCheckTimer()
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
   * 初始化回放
   */
  async initPlayback() {
    if (!this.data.featureEnabled) return

    try {
      // 获取回放详情
      const playbackInfo = await liveService.getPlaybackDetail(this.data.playbackId)

      if (!playbackInfo || !playbackInfo.play_url) {
        this.setData({
          loading: false,
          error: '回放不存在或已失效'
        })
        return
      }

      // 获取商品列表和时间轴
      let productList = []
      let productTimeline = []

      try {
        // 尝试获取回放关联的商品
        const roomId = playbackInfo.room_id || this.data.playbackId
        productList = await liveService.getRoomProducts(roomId).catch(() => [])

        // 获取商品时间轴（如果API支持）
        productTimeline = playbackInfo.product_timeline || playbackInfo.timeline || []
      } catch (e) {
        console.warn('获取商品信息失败:', e)
      }

      this.setData({
        playbackInfo,
        playUrl: playbackInfo.play_url || playbackInfo.playback_url,
        productList,
        productTimeline: this.normalizeTimeline(productTimeline),
        duration: playbackInfo.duration || 0,
        durationText: this.formatTime(playbackInfo.duration || 0),
        loading: false
      })

      // 设置导航栏标题
      wx.setNavigationBarTitle({ title: playbackInfo.name || playbackInfo.title || '直播回放' })

      // 启动控制栏自动隐藏
      this.startControlsTimer()

    } catch (e) {
      console.error('初始化回放失败:', e)
      this.setData({
        loading: false,
        error: e.message || '加载失败'
      })
    }
  },

  /**
   * 标准化商品时间轴数据
   * @param {Array} timeline - 原始时间轴数据
   * @returns {Array}
   */
  normalizeTimeline(timeline) {
    if (!Array.isArray(timeline)) return []

    return timeline.map(item => ({
      time: item.time || item.timestamp || 0,
      productId: item.product_id || item.productId,
      action: item.action || item.type || 'explain_start',
      productName: item.product_name || item.productName || ''
    })).sort((a, b) => a.time - b.time)
  },

  // ==================== 视频播放控制 - Requirements 18.2 ====================

  /**
   * 视频开始播放
   */
  onVideoPlay() {
    this.setData({ isPlaying: true })
    this.startTimelineCheck()
  },

  /**
   * 视频暂停
   */
  onVideoPause() {
    this.setData({ isPlaying: false })
    this.clearTimelineCheckTimer()
  },

  /**
   * 视频播放结束
   */
  onVideoEnded() {
    this.setData({
      isPlaying: false,
      currentTime: this.data.duration,
      progress: 100
    })
    this.clearTimelineCheckTimer()
  },

  /**
   * 视频播放错误
   */
  onVideoError(e) {
    console.error('视频播放错误:', e.detail)
    wx.showToast({ title: '播放失败，请重试', icon: 'none' })
  },

  /**
   * 视频时间更新 - Requirements 18.3, 18.4
   */
  onVideoTimeUpdate(e) {
    const { currentTime, duration } = e.detail
    const progress = duration > 0 ? (currentTime / duration) * 100 : 0

    this.setData({
      currentTime,
      duration: duration || this.data.duration,
      progress,
      currentTimeText: this.formatTime(currentTime),
      durationText: this.formatTime(duration || this.data.duration)
    })

    // 检查商品时间轴 - Requirements 18.3
    this.checkProductTimeline(currentTime)
  },

  /**
   * 视频缓冲进度更新
   */
  onVideoProgress(e) {
    const { buffered } = e.detail
    if (buffered && this.data.duration > 0) {
      this.setData({ buffered: (buffered / this.data.duration) * 100 })
    }
  },

  /**
   * 视频加载完成
   */
  onVideoLoadedMetaData(e) {
    const { duration } = e.detail
    if (duration) {
      this.setData({
        duration,
        durationText: this.formatTime(duration)
      })
    }
  },

  /**
   * 切换播放/暂停
   */
  togglePlay() {
    if (this.data.isPlaying) {
      this.videoContext && this.videoContext.pause()
    } else {
      this.videoContext && this.videoContext.play()
    }
  },

  /**
   * 切换静音
   */
  toggleMute() {
    this.setData({ isMuted: !this.data.isMuted })
  },

  /**
   * 切换全屏
   */
  toggleFullscreen() {
    if (this.data.isFullscreen) {
      this.videoContext && this.videoContext.exitFullScreen()
    } else {
      this.videoContext && this.videoContext.requestFullScreen({ direction: 0 })
    }
  },

  /**
   * 全屏状态变化
   */
  onFullscreenChange(e) {
    this.setData({ isFullscreen: e.detail.fullScreen })
  },

  /**
   * 进度条拖动 - Requirements 18.4
   */
  onProgressChange(e) {
    const progress = e.detail
    const seekTime = (progress / 100) * this.data.duration

    this.setData({
      progress,
      currentTime: seekTime,
      currentTimeText: this.formatTime(seekTime)
    })

    // 跳转到指定位置
    this.videoContext && this.videoContext.seek(seekTime)

    // 检查商品时间轴 - Requirements 18.4
    this.checkProductTimeline(seekTime)
  },

  /**
   * 进度条拖动中
   */
  onProgressDrag(e) {
    const progress = e.detail
    const seekTime = (progress / 100) * this.data.duration

    this.setData({
      currentTimeText: this.formatTime(seekTime)
    })
  },

  /**
   * 快进15秒
   */
  seekForward() {
    const newTime = Math.min(this.data.currentTime + 15, this.data.duration)
    this.videoContext && this.videoContext.seek(newTime)
  },

  /**
   * 快退15秒
   */
  seekBackward() {
    const newTime = Math.max(this.data.currentTime - 15, 0)
    this.videoContext && this.videoContext.seek(newTime)
  },

  /**
   * 显示/隐藏播放速度选择器
   */
  toggleRateSelector() {
    this.setData({ showRateSelector: !this.data.showRateSelector })
  },

  /**
   * 选择播放速度
   */
  selectPlaybackRate(e) {
    const rate = parseFloat(e.currentTarget.dataset.rate)
    this.setData({
      playbackRate: rate,
      showRateSelector: false
    })
    this.videoContext && this.videoContext.playbackRate(rate)
  },

  /**
   * 点击视频区域
   */
  onVideoTap() {
    this.setData({ showControls: !this.data.showControls })

    if (this.data.showControls) {
      this.startControlsTimer()
    } else {
      this.clearControlsTimer()
    }
  },

  /**
   * 启动控制栏自动隐藏定时器
   */
  startControlsTimer() {
    this.clearControlsTimer()
    this.controlsTimer = setTimeout(() => {
      if (this.data.isPlaying) {
        this.setData({ showControls: false })
      }
    }, 5000)
  },

  /**
   * 清除控制栏定时器
   */
  clearControlsTimer() {
    if (this.controlsTimer) {
      clearTimeout(this.controlsTimer)
      this.controlsTimer = null
    }
  },

  // ==================== 商品时间轴同步 - Requirements 18.3, 18.4 ====================

  /**
   * 启动商品时间轴检查
   */
  startTimelineCheck() {
    this.clearTimelineCheckTimer()

    // 每秒检查一次
    this.timelineCheckTimer = setInterval(() => {
      this.checkProductTimeline(this.data.currentTime)
    }, 1000)
  },

  /**
   * 清除时间轴检查定时器
   */
  clearTimelineCheckTimer() {
    if (this.timelineCheckTimer) {
      clearInterval(this.timelineCheckTimer)
      this.timelineCheckTimer = null
    }
  },

  /**
   * 检查商品时间轴 - Requirements 18.3, 18.4
   * @param {number} currentTime - 当前播放时间（秒）
   */
  checkProductTimeline(currentTime) {
    const { productTimeline, productList } = this.data

    if (!productTimeline.length || !productList.length) return

    // 找到当前时间点应该显示的商品
    let currentProductId = null

    for (let i = productTimeline.length - 1; i >= 0; i--) {
      const item = productTimeline[i]
      if (item.time <= currentTime) {
        if (item.action === 'explain_start') {
          currentProductId = item.productId
        } else if (item.action === 'explain_end') {
          currentProductId = null
        }
        break
      }
    }

    // 更新当前商品
    if (currentProductId) {
      const product = productList.find(p => p.id === currentProductId)
      if (product && (!this.data.currentProduct || this.data.currentProduct.id !== currentProductId)) {
        this.setData({ currentProduct: product })
      }
    } else if (this.data.currentProduct) {
      this.setData({ currentProduct: null })
    }
  },

  /**
   * 跳转到商品讲解时间点 - Requirements 18.4
   */
  seekToProduct(e) {
    const productId = e.currentTarget.dataset.id
    const { productTimeline } = this.data

    // 找到该商品的讲解开始时间
    const timelineItem = productTimeline.find(
      item => item.productId === productId && item.action === 'explain_start'
    )

    if (timelineItem) {
      this.videoContext && this.videoContext.seek(timelineItem.time)
      this.setData({ showProductList: false })
      wx.showToast({ title: '已跳转到商品讲解', icon: 'none' })
    } else {
      // 如果没有时间轴数据，直接跳转到商品详情
      this.goToProduct(e)
    }
  },

  // ==================== 商品相关 ====================

  /**
   * 显示/隐藏商品列表
   */
  toggleProductList() {
    this.setData({ showProductList: !this.data.showProductList })
  },

  /**
   * 关闭商品列表
   */
  closeProductList() {
    this.setData({ showProductList: false })
  },

  /**
   * 跳转商品详情
   */
  goToProduct(e) {
    const productId = e.currentTarget.dataset.id
    wx.navigateTo({
      url: `/packageGoods/pages/detail/index?id=${productId}`
    })
  },

  /**
   * 购买商品
   */
  buyProduct(e) {
    const productId = e.currentTarget.dataset.id
    wx.navigateTo({
      url: `/packageGoods/pages/detail/index?id=${productId}&action=buy`
    })
  },

  /**
   * 关闭当前商品卡片
   */
  closeCurrentProduct() {
    this.setData({ currentProduct: null })
  },

  // ==================== 工具方法 ====================

  /**
   * 格式化时间
   * @param {number} seconds - 秒数
   * @returns {string}
   */
  formatTime(seconds) {
    if (!seconds || seconds <= 0) return '00:00'

    seconds = Math.floor(seconds)
    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    const secs = seconds % 60

    if (hours > 0) {
      return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
    }
    return `${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
  },

  /**
   * 重试加载
   */
  onRetry() {
    this.setData({ loading: true, error: null })
    this.initPlayback()
  },

  /**
   * 返回
   */
  goBack() {
    wx.navigateBack({
      fail: () => {
        wx.redirectTo({ url: '/packageLive/pages/playback-list/index' })
      }
    })
  },

  /**
   * 分享
   */
  onShareAppMessage() {
    const { playbackInfo, playbackId } = this.data
    const promoterId = userStore.promoterId || ''

    return {
      title: (playbackInfo && playbackInfo.name) || (playbackInfo && playbackInfo.title) || '精彩直播回放',
      path: '/packageLive/pages/playback/index?id=' + playbackId + (promoterId ? '&spread_id=' + promoterId : ''),
      imageUrl: (playbackInfo && playbackInfo.cover) || ''
    }
  }
})
