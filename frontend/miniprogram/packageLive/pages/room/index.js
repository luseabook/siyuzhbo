// packageLive/pages/room/index.js - 直播间页面
// Requirements: 10.1-10.7 视频播放, 11.1-11.8 弹幕聊天, 12.1-12.5 点赞互动
// Requirements: 13.1-13.6 商品展示, 14.1-14.7 红包功能, 16.1-16.5 观看奖励, 17.1-17.4 跑马灯

const liveService = require('../../../services/live')
const { featureSwitchStore } = require('../../../store/featureSwitch')
const { userStore } = require('../../../store/user')
const { createLiveWebSocket } = require('../../../utils/websocket')
const { guardPage } = require('../../../utils/featureGuard')
const {
  createSetDataOptimizer,
  preloadManager,
  performanceMonitor
} = require('../../../utils/performance')

const PLAYER_TYPE_VIDEO = 'video'
const PLAYER_TYPE_LIVE = 'live-player'
const DEFAULT_AVATAR = '/assets/images/default-avatar.png'

const PLAY_URL_FIELDS = [
  'play_url',
  'playUrl',
  'hls_url',
  'hlsUrl',
  'flv_url',
  'flvUrl',
  'stream_url',
  'streamUrl',
  'pull_url',
  'pullUrl'
]

const RTS_URL_FIELDS = [
  'rts_url',
  'rtsUrl',
  'artc_url',
  'artcUrl'
]

function pickFirstString(sources, fields) {
  for (const source of sources) {
    if (!source || typeof source !== 'object') continue

    for (const field of fields) {
      const value = source[field]
      if (typeof value === 'string' && value.trim()) {
        return value.trim()
      }
    }
  }

  return ''
}

function getEnterRoomPayload(enterRes) {
  if (!enterRes || typeof enterRes !== 'object') {
    return {}
  }
  return enterRes.data && typeof enterRes.data === 'object' ? enterRes.data : enterRes
}

function resolveLivePlayInfo(roomInfo = {}, enterRes = null, fallback = {}) {
  const enterPayload = getEnterRoomPayload(enterRes)
  const nestedRoom = enterPayload.room && typeof enterPayload.room === 'object' ? enterPayload.room : null
  const sources = [enterPayload, nestedRoom, roomInfo, fallback]

  return {
    playUrl: pickFirstString(sources, PLAY_URL_FIELDS),
    rtsUrl: pickFirstString(sources, RTS_URL_FIELDS)
  }
}

function resolvePlayerType(playUrl) {
  const normalizedUrl = (playUrl || '').toLowerCase()
  if (normalizedUrl.startsWith('rtmp://') || normalizedUrl.includes('.flv')) {
    return PLAYER_TYPE_LIVE
  }
  return PLAYER_TYPE_VIDEO
}

function normalizeAvatar(...values) {
  for (const value of values) {
    if (typeof value === 'string' && value.trim()) {
      return value.trim()
    }
  }

  return DEFAULT_AVATAR
}

function normalizeOnlineUsers(users = []) {
  if (!Array.isArray(users)) {
    return []
  }

  return users.slice(-3).map((user, index) => ({
    ...user,
    id: user.id || user.user_id || user.userId || `online-${index}`,
    nickname: user.nickname || user.user_name || '用户',
    avatar: normalizeAvatar(user.avatar, user.user_avatar)
  }))
}

function isDefaultNickname(nickname) {
  const trimmed = typeof nickname === 'string' ? nickname.trim() : ''
  if (!trimmed) return true
  return (
    trimmed === 'WechatUser' ||
    trimmed === '用户' ||
    trimmed.startsWith('微信用户') ||
    /^User\d{4}$/.test(trimmed)
  )
}

function getCurrentUserInfo(ctx) {
  const stored = typeof wx !== 'undefined' && typeof wx.getStorageSync === 'function'
    ? wx.getStorageSync('userInfo')
    : null
  if (stored && typeof stored === 'object') {
    return stored
  }

  if (ctx && ctx.data && ctx.data.userInfo && typeof ctx.data.userInfo === 'object') {
    return ctx.data.userInfo
  }

  if (userStore && userStore.userInfo && typeof userStore.userInfo === 'object') {
    return userStore.userInfo
  }

  const app = typeof getApp === 'function' ? getApp() : null
  if (app && app.globalData && app.globalData.userInfo && typeof app.globalData.userInfo === 'object') {
    return app.globalData.userInfo
  }

  return null
}

function shouldPromptNicknameBeforeDanmaku(ctx) {
  if (ctx && ctx.hasSkippedNicknamePromptInRoom) {
    return false
  }
  const info = getCurrentUserInfo(ctx)
  if (!info) {
    return false
  }
  return isDefaultNickname(info.nickname)
}

function promptNicknameForDanmaku(ctx, content, options = {}) {
  if (!ctx.ws || !ctx.ws.isConnected) {
    wx.showToast({ title: '连接已断开，请刷新重试', icon: 'none' })
    return true
  }
  ctx.pendingDanmaku = {
    content,
    isEmoji: Boolean(options.isEmoji)
  }
  ctx.setData({
    userInfo: getCurrentUserInfo(ctx),
    showUserInfoModal: true,
    showEmojiBar: false
  })
  return true
}

function dispatchDanmaku(ctx, content, options = {}) {
  if (ctx.ws && ctx.ws.isConnected) {
    ctx.ws.send('danmaku', {
      content,
      room_id: ctx.data.roomId
    })

    if (!options.isEmoji) {
      // 清空输入框。竖屏输入框不绑定 value，需要重建一次来清掉原生输入态。
      ctx.inputMessageValue = ''
      ctx.setData({
        inputMessage: '',
        hasInputMessage: false,
        inputResetToggle: !ctx.data.inputResetToggle
      })

      // 启动发送冷却 - Requirements 11.7
      if (typeof ctx.startSendCooldown === 'function') {
        ctx.startSendCooldown()
      }
    }
  } else {
    wx.showToast({ title: '连接已断开，请刷新重试', icon: 'none' })
  }
}

Page({
  data: {
    roomId: '',
    roomInfo: null,
    loading: true,
    error: null,

    // 布局模式：true=竖屏(抖音风格)，false=横屏(传统布局)
    isVerticalMode: true,

    // 输入弹窗（竖屏模式用）
    showInputPopup: false,

    // 用户状态
    isMuted: false,      // 是否被禁言
    isBanned: false,     // 是否被拉黑

    // 播放状态 - Requirements 10.1-10.7
    playUrl: '',
    rtsUrl: '',
    playerType: PLAYER_TYPE_VIDEO,
    isPlaying: false,
    isMutedAudio: false,
    isFullscreen: false,
    showControls: true,
    isBuffering: false,   // 缓冲状态
    videoError: null,     // 视频错误信息

    // 直播状态
    isLiveEnded: false,
    hasPlayback: false,

    // 弹幕聊天 - Requirements 11.2-11.8
    danmakuList: [],      // 弹幕列表
    inputMessage: '',     // 输入的消息
    hasInputMessage: false, // 是否已有可发送输入
    inputResetToggle: false, // 用于发送后重建无绑定输入框
    canSendMessage: true, // 是否可以发送消息（频率限制）
    sendCooldown: 0,      // 发送冷却时间

    // 点赞互动 - Requirements 12.1-12.5
    likeCount: 0,
    isLiked: false,
    likeAnimations: [],   // 点赞动画列表
    isFollowed: false,    // 是否已关注主播

    // 商品相关 - Requirements 13.1-13.6
    productList: [],
    explainingProduct: null,  // 正在讲解的商品
    showProductList: false,
    explainingProductIndex: -1, // 讲解中商品的索引

    // 红包相关 - Requirements 14.1-14.7
    showRedPacketRain: false,     // 是否显示红包雨
    redPacketRainList: [],        // 红包雨列表
    activeRedPacket: null,        // 当前活跃的红包
    showRedPacketPopup: false,    // 红包领取弹窗
    redPacketResult: null,        // 红包领取结果
    floatingRedPacket: null,      // 悬浮红包（定时红包）
    floatingRedPacketCountdown: 0, // 悬浮红包倒计时

    // 观看奖励与签到 - Requirements 16.1-16.5
    watchRewardEnabled: false,    // 观看奖励是否启用
    watchRewardAvailable: false,  // 观看奖励是否可领取
    watchDuration: 0,             // 观看时长（秒）
    activeWatchRewardId: '',      // 当前可领取观看奖励ID
    watchRewardThreshold: 300,    // 奖励阈值（秒）
    signInEnabled: false,         // 签到是否启用
    hasSignedIn: false,           // 是否已签到

    // 跑马灯 - Requirements 17.1-17.4
    marqueeEnabled: false,        // 跑马灯是否启用
    marqueeContent: '',           // 跑马灯内容
    marqueeColor: '#ffffff',      // 跑马灯颜色
    marqueeSpeed: 10,             // 跑马灯速度（秒）

    // 功能开关
    featureEnabled: false,
    enableCommerce: false,

    // WebSocket状态
    wsConnected: false,
    wsReconnecting: false,

    // 半屏快速购买弹窗
    showQuickBuyPopup: false,     // 是否显示快速购买弹窗
    quickBuyProduct: null,        // 快速购买的商品详情
    selectedSpecs: {},            // 已选规格
    buyQuantity: 1,               // 购买数量
    totalPrice: '0.00',           // 合计金额
    defaultAddress: null,         // 默认收货地址

    // 外链商品卡片
    externalLinkProduct: null,    // 外链商品信息 { url, title, image, price }

    // UI 升级状态
    onlineUsers: [],              // 在线用户头像列表 (最多3个)
    likeCombo: 0,                 // 点赞连击计数
    showEmojiBar: false,          // 快捷表情面板
    showNotice: false,            // 直播公告
    noticeContent: '',            // 公告内容
    badgeBounce: false,           // 购物车badge弹跳
    userInfo: null,               // 当前用户信息（用于昵称引导弹窗）
    showUserInfoModal: false      // 是否显示设置昵称弹窗
  },

  // WebSocket实例
  ws: null,

  // 控制栏隐藏定时器
  controlsTimer: null,

  // 发送冷却定时器
  cooldownTimer: null,

  // 视频重试次数
  retryCount: 0,
  maxRetryCount: 3,
  playerStartTimer: null,

  // 点赞动画ID计数器
  likeAnimationId: 0,

  // 红包雨动画ID计数器
  redPacketAnimationId: 0,

  // 观看时长计时器
  watchTimer: null,

  // 直播间输入框的即时值，避免竖屏原生播放器上方每个字都 setData 重排
  inputMessageValue: '',

  // 悬浮红包倒计时定时器
  floatingRedPacketTimer: null,

  // 连击点赞重置定时器
  likeComboTimer: null,

  // 待发送的弹幕（设置昵称后自动补发）
  pendingDanmaku: null,

  // 当前直播间会话内是否已跳过昵称设置引导
  hasSkippedNicknamePromptInRoom: false,

  // setData优化器
  _setDataOptimizer: null,

  onLoad(options) {
    // 标记页面加载开始
    performanceMonitor.mark('live_room_load_start')

    // 初始化setData优化器
    this._setDataOptimizer = createSetDataOptimizer(this, {
      delay: 16,
      maxDelay: 50 // 直播间需要更快的响应
    })

    const roomId = options.id || options.room_id
    const isMuted = options.muted === '1' || options.muted === 1

    // 使用功能守卫检查页面访问权限，必须早于参数和登录校验，避免审核模式暴露直播文案
    if (!guardPage('/packageLive/pages/room/index')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }
    this.setData({
      featureEnabled: true,
      enableCommerce: featureSwitchStore.enableCommerce
    })

    if (!roomId) {
      this.setData({
        loading: false,
        error: '直播间ID无效'
      })
      return
    }

    this.setData({
      roomId,
      isMuted
    })

    // 检查登录状态 - 未登录不允许进入直播间
    const token = wx.getStorageSync('token')
    if (!token) {
      wx.showModal({
        title: '提示',
        content: '观看直播需要先登录',
        confirmText: '去登录',
        cancelText: '返回',
        success: (res) => {
          if (res.confirm) {
            // 保存当前页面路径，登录后返回
            wx.setStorageSync('login_redirect', `/packageLive/pages/room/index?id=${roomId}`)
            wx.redirectTo({ url: '/pages/login/index' })
          } else {
            wx.navigateBack({
              fail: () => wx.switchTab({ url: '/pages/index/index' })
            })
          }
        }
      })
      return
    }

    this.initRoom()
  },

  onShow() {
    const enableCommerce = featureSwitchStore.enableCommerce
    if (enableCommerce !== this.data.enableCommerce) {
      this.setData({ enableCommerce })
    }
    // 恢复播放
    if (this.data.playUrl && !this.data.isLiveEnded) {
      this.setData({ isPlaying: true })
      this.queuePlayerPlayback()
    }
    // 重连WebSocket
    if (this.ws && !this.ws.isConnected && !this.data.isLiveEnded) {
      this.connectWebSocket()
    }
    // 检查是否有选中的收货地址（从地址选择页面返回）
    const selectedAddress = wx.getStorageSync('selected_address')
    if (selectedAddress) {
      this.setData({ defaultAddress: selectedAddress })
      // 不在这里删除，让 loadDefaultAddress 处理
    }
  },

  onHide() {
    // 暂停播放
    this.setData({ isPlaying: false })
    this.clearControlsTimer()
  },

  onUnload() {
    this.clearControlsTimer()
    this.clearPlayerStartTimer()
    this.clearCooldownTimer()
    this.clearWatchTimer()
    this.clearFloatingRedPacketTimer()
    this.clearPlayUrlRenewal()
    this.pendingDanmaku = null
    // 关闭WebSocket
    if (this.ws) {
      this.ws.destroy()
      this.ws = null
    }
    // 销毁优化器
    if (this._setDataOptimizer) {
      this._setDataOptimizer.destroy()
      this._setDataOptimizer = null
    }
  },

  /**
   * 优化的setData方法
   * 批量合并多次调用，适用于高频更新场景
   */
  setDataOptimized(data, callback) {
    if (this._setDataOptimizer) {
      this._setDataOptimizer.set(data, callback)
    } else {
      this.setData(data, callback)
    }
  },

  resolveLivePlayInfo,

  resolvePlayerType,

  normalizeAvatar,

  normalizeOnlineUsers,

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
   * 检查登录状态
   * @param {string} action - 操作名称，用于提示
   * @returns {boolean} - 是否已登录
   */
  checkLogin(action) {
    const token = wx.getStorageSync('token')
    if (!token) {
      wx.showModal({
        title: '提示',
        content: `${action}需要先登录`,
        confirmText: '去登录',
        success: (res) => {
          if (res.confirm) {
            // 保存当前页面路径，登录后返回
            const roomId = this.data.roomId
            wx.setStorageSync('login_redirect', `/packageLive/pages/room/index?id=${roomId}`)
            wx.navigateTo({ url: '/pages/login/index' })
          }
        }
      })
      return false
    }
    return true
  },

  /**
   * 初始化直播间
   * 优先使用预加载的数据
   */
  async initRoom() {
    if (!this.data.featureEnabled) return

    try {
      performanceMonitor.mark('live_room_init_start')

      // 先检查用户状态 - Requirements 11.8, 11.9
      const userStatus = await this.checkUserStatus()

      if (userStatus.is_banned) {
        this.handleBannedUser()
        return
      }

      // 尝试从预加载缓存获取数据
      let roomInfo = preloadManager.get(`live_room_${this.data.roomId}`)
      let products = preloadManager.get(`live_products_${this.data.roomId}`)

      // 如果没有预加载数据，则请求
      if (!roomInfo || !products) {
        const [roomRes, productsRes] = await Promise.all([
          roomInfo ? Promise.resolve(roomInfo) : liveService.getRoomDetail(this.data.roomId),
          products ? Promise.resolve(products) : liveService.getRoomProducts(this.data.roomId).catch(() => [])
        ])
        roomInfo = roomRes
        products = productsRes
      }

      performanceMonitor.mark('live_room_init_end')

      // 记录性能
      const initTime = performanceMonitor.measure('live_room_init', 'live_room_init_start', 'live_room_init_end')
      console.log(`直播间初始化耗时: ${initTime}ms`)

      // 检查直播状态
      if (roomInfo.status === 'ended') {
        this.setDataOptimized({
          roomInfo,
          isLiveEnded: true,
          hasPlayback: roomInfo.enable_playback || !!roomInfo.playback_url,
          playUrl: '',
          rtsUrl: '',
          playerType: PLAYER_TYPE_VIDEO,
          loading: false
        })
        return
      }

      if (roomInfo.status === 'pending') {
        this.setDataOptimized({
          roomInfo,
          playUrl: '',
          rtsUrl: '',
          playerType: PLAYER_TYPE_VIDEO,
          loading: false,
          error: '直播尚未开始'
        })
        return
      }

      // 进入直播间，获取播放地址
      let playInfo = this.resolveLivePlayInfo(roomInfo)
      let playUrl = playInfo.playUrl
      let rtsUrl = playInfo.rtsUrl
      try {
        const enterRes = await liveService.enterRoom(this.data.roomId)
        console.log('进入直播间返回:', enterRes)
        // 从 enterRoom 返回值获取播放地址
        if (enterRes) {
          playInfo = this.resolveLivePlayInfo(roomInfo, enterRes, playInfo)
          playUrl = playInfo.playUrl
          rtsUrl = playInfo.rtsUrl
          // 如果返回了更新的房间信息，使用它
          if (enterRes.room) {
            roomInfo = enterRes.room
          } else if (enterRes.data && enterRes.data.room) {
            roomInfo = enterRes.data.room
          }
        }
      } catch (e) {
        console.error('进入直播间失败:', e)
      }

      // 进入直播间后再次检查最新状态，避免房间已结束但页面仍停留在黑屏直播态
      if (roomInfo.status === 'ended') {
        this.setDataOptimized({
          roomInfo,
          isLiveEnded: true,
          hasPlayback: roomInfo.enable_playback || !!roomInfo.playback_url,
          playUrl: '',
          rtsUrl: '',
          playerType: PLAYER_TYPE_VIDEO,
          loading: false,
          videoError: null
        })
        return
      }

      if (roomInfo.status === 'pending') {
        this.setDataOptimized({
          roomInfo,
          playUrl: '',
          rtsUrl: '',
          playerType: PLAYER_TYPE_VIDEO,
          loading: false,
          error: '直播尚未开始',
          videoError: null
        })
        return
      }

      this.applyRoomState(roomInfo, products, userStatus, playUrl, rtsUrl)
      this.queuePlayerPlayback(playUrl)

      // 如果没有播放地址，显示提示
      if (!playUrl) {
        console.warn('未获取到播放地址')
      }

      // 设置导航栏标题
      wx.setNavigationBarTitle({ title: roomInfo.name || '直播间' })

      // 启动控制栏自动隐藏
      this.startControlsTimer()

      // 启动观看时长计时 - Requirements 16.2
      if (this.data.watchRewardEnabled) {
        this.startWatchTimer()
      }

      // 连接WebSocket - Requirements 11.1
      this.connectWebSocket()

      // 播放地址签名会过期，开播状态下定期换新
      if (playUrl) {
        this.startPlayUrlRenewal()
      }

    } catch (e) {
      console.error('初始化直播间失败:', e)
      this.setDataOptimized({
        loading: false,
        error: e.message || '加载失败'
      })
    }
  },

  applyRoomState(roomInfo, products, userStatus, playUrl, rtsUrl) {
    if (roomInfo.status === 'ended') {
      this.setDataOptimized({
        roomInfo,
        isLiveEnded: true,
        hasPlayback: roomInfo.enable_playback || !!roomInfo.playback_url,
        playUrl: '',
        rtsUrl: '',
        playerType: PLAYER_TYPE_VIDEO,
        loading: false,
        videoError: null
      })
      return false
    }

    if (roomInfo.status === 'pending') {
      this.setDataOptimized({
        roomInfo,
        playUrl: '',
        rtsUrl: '',
        playerType: PLAYER_TYPE_VIDEO,
        loading: false,
        error: '直播尚未开始',
        videoError: null
      })
      return false
    }

    const features = roomInfo.features || {}
    const marquee = roomInfo.marquee || {}
    const isVerticalMode = (roomInfo.display_mode || roomInfo.displayMode || 'vertical') === 'vertical'
    const playerType = this.resolvePlayerType(playUrl)

    this.setDataOptimized({
      roomInfo,
      playUrl: playUrl,
      rtsUrl: rtsUrl,
      playerType,
      isVerticalMode: isVerticalMode,
      isMuted: userStatus.is_muted || this.data.isMuted,
      isPlaying: !!playUrl,
      videoError: playUrl ? null : '暂未获取到直播画面，请稍后重试',
      likeCount: roomInfo.like_count || 0,
      productList: products,
      loading: false,
      marqueeEnabled: features.enable_marquee || !!marquee.content,
      marqueeContent: marquee.content || '',
      marqueeColor: marquee.color || '#ffffff',
      marqueeSpeed: marquee.speed || 10,
      watchRewardEnabled: features.enable_watch_reward || false,
      watchRewardThreshold: features.watch_reward_threshold || 300,
      signInEnabled: features.enable_sign_in || false,
      showNotice: !!(roomInfo.notice || roomInfo.announcement),
      noticeContent: roomInfo.notice || roomInfo.announcement || '',
      onlineUsers: normalizeOnlineUsers(roomInfo.online_users || [])
    })

    return true
  },

  /**
   * 检查用户状态（禁言/拉黑）
   */
  async checkUserStatus() {
    try {
      const status = await liveService.checkUserStatus(this.data.roomId)

      this.setData({
        isMuted: status.is_muted,
        isBanned: status.is_banned
      })

      return status
    } catch (e) {
      console.error('检查用户状态失败:', e)
      return { is_muted: false, is_banned: false }
    }
  },

  /**
   * 处理被拉黑用户 - Requirements 11.9
   */
  handleBannedUser() {
    this.setData({
      loading: false,
      isBanned: true,
      error: '您已被拉黑，无法进入直播间'
    })

    wx.showModal({
      title: '无法进入',
      content: '您已被拉黑，无法进入直播间',
      showCancel: false,
      success: () => {
        wx.navigateBack({
          fail: () => wx.switchTab({ url: '/pages/index/index' })
        })
      }
    })
  },

  // ==================== 视频播放相关 - Requirements 10.1-10.7 ====================

  /**
   * live-player 状态变化处理
   */
  onPlayerStateChange(e) {
    const code = e.detail.code
    console.log('[LivePlayer] 状态变化:', code, e.detail.message)

    switch (code) {
      case 2001: // 已经连接服务器
        console.log('[LivePlayer] 已连接服务器')
        break
      case 2002: // 已经连接服务器,开始拉流
        console.log('[LivePlayer] 开始拉流')
        this.setData({ isBuffering: true })
        break
      case 2003: // 网络接收到首个视频数据包(IDR)
        console.log('[LivePlayer] 收到首个视频数据包')
        break
      case 2004: // 视频播放开始
        console.log('[LivePlayer] 视频播放开始')
        this.setData({
          isPlaying: true,
          isBuffering: false,
          videoError: null
        })
        break
      case 2005: // 视频播放进度
        break
      case 2006: // 视频播放结束
        console.log('[LivePlayer] 视频播放结束')
        this.setData({ isPlaying: false })
        break
      case 2007: // 视频播放Loading
        console.log('[LivePlayer] 视频加载中')
        this.setData({ isBuffering: true })
        break
      case 2008: // 解码器启动
        console.log('[LivePlayer] 解码器启动')
        break
      case -2301: // 网络断连，且经多次重连抢救无效
        console.error('[LivePlayer] 网络断连')
        this.setData({
          videoError: '网络连接失败',
          isBuffering: false
        })
        break
      case -2302: // 获取加速拉流地址失败
        console.error('[LivePlayer] 获取加速拉流地址失败')
        break
      case 2101: // 当前视频帧解码失败
      case 2102: // 当前音频帧解码失败
        console.warn('[LivePlayer] 解码失败:', code)
        break
      case 2103: // 网络断连, 已启动自动重连
        console.log('[LivePlayer] 网络断连，自动重连中')
        this.setData({ isBuffering: true })
        break
      case 2104: // 网络来包不稳
        console.warn('[LivePlayer] 网络不稳定')
        break
      case 2105: // 当前视频播放出现卡顿
        console.warn('[LivePlayer] 视频卡顿')
        break
      case 2106: // 硬解启动失败,采用软解
        console.log('[LivePlayer] 使用软解码')
        break
      case 3001: // RTMP -Loss 丢包率
      case 3002: // RTMP -NetSpeed 网速
      case 3003: // RTMP -NetJitter 网络抖动
        break
      default:
        console.log('[LivePlayer] 其他状态:', code)
    }
  },

  /**
   * 视频开始播放 - Requirements 10.1
   */
  onVideoPlay() {
    this.setData({
      isPlaying: true,
      isBuffering: false,
      videoError: null
    })
  },

  /**
   * 视频暂停
   */
  onVideoPause() {
    this.setData({ isPlaying: false })
  },

  /**
   * 视频播放结束 - Requirements 10.5
   */
  async onVideoEnded() {
    this.setData({
      isPlaying: false
    })

    const applyEndedState = (roomInfo = this.data.roomInfo) => {
      const hasPlayback = !!(roomInfo && (roomInfo.enable_playback || roomInfo.playback_url))
      this.setData({
        isLiveEnded: true,
        hasPlayback
      })
    }

    try {
      const latestRoomInfo = await liveService.getRoomDetail(this.data.roomId)
      if (latestRoomInfo && latestRoomInfo.status !== 'ended') {
        const playInfo = this.resolveLivePlayInfo(latestRoomInfo, null, {
          playUrl: this.data.playUrl,
          rtsUrl: this.data.rtsUrl
        })
        const playUrl = playInfo.playUrl
        const rtsUrl = playInfo.rtsUrl

        this.setData({
          roomInfo: latestRoomInfo,
          isLiveEnded: false,
          hasPlayback: false,
          playUrl,
          rtsUrl,
          playerType: this.resolvePlayerType(playUrl),
          videoError: null
        })

        if (playUrl) {
          this.queuePlayerPlayback(playUrl)
        }
        return
      }

      applyEndedState(latestRoomInfo || this.data.roomInfo)
    } catch (e) {
      console.error('确认直播结束状态失败:', e)
      if (this.data.roomInfo && this.data.roomInfo.status === 'ended') {
        applyEndedState()
        return
      }

      this.setData({
        isLiveEnded: false,
        videoError: '直播画面中断，正在重连'
      })
      if (this.data.playUrl) {
        this.queuePlayerPlayback(this.data.playUrl)
      }
    }
  },

  /**
   * 视频播放错误 - Requirements 10.6
   */
  onVideoError(e) {
    console.error('视频播放错误:', e.detail)

    const errorMsg = this.getVideoErrorMessage(e.detail)
    this.setData({
      videoError: errorMsg,
      isBuffering: false
    })

    // 尝试重新加载 - Requirements 10.6
    if (this.retryCount < this.maxRetryCount) {
      this.retryCount++
      console.log('视频重试 ' + this.retryCount + '/' + this.maxRetryCount)

      const roomInfo = this.data.roomInfo
      const currentPlayUrl = this.data.playUrl
      const currentRtsUrl = this.data.rtsUrl
      setTimeout(() => {
        this.setData({ playUrl: '', rtsUrl: '' })
        setTimeout(async () => {
          try {
            const enterRes = await liveService.enterRoom(this.data.roomId)
            const enterPayload = getEnterRoomPayload(enterRes)
            const nextRoomInfo = (enterPayload && enterPayload.room) || roomInfo || {}
            const nextPlayInfo = this.resolveLivePlayInfo(nextRoomInfo, enterRes, {
              playUrl: currentPlayUrl,
              rtsUrl: currentRtsUrl
            })
            const nextPlayUrl = nextPlayInfo.playUrl
            const nextRtsUrl = nextPlayInfo.rtsUrl

            if (nextRoomInfo.status === 'ended') {
              this.setData({
                roomInfo: nextRoomInfo,
                isLiveEnded: true,
                hasPlayback: nextRoomInfo.enable_playback || !!nextRoomInfo.playback_url,
                playUrl: '',
                rtsUrl: '',
                playerType: PLAYER_TYPE_VIDEO,
                videoError: null,
                loading: false
              })
              return
            }

            if (nextRoomInfo.status === 'pending') {
              this.setData({
                roomInfo: nextRoomInfo,
                playUrl: '',
                rtsUrl: '',
                playerType: PLAYER_TYPE_VIDEO,
                videoError: null,
                error: '直播尚未开始',
                loading: false
              })
              return
            }

            this.setData({
              roomInfo: nextRoomInfo,
              playUrl: nextPlayUrl,
              rtsUrl: nextRtsUrl,
              playerType: this.resolvePlayerType(nextPlayUrl),
              videoError: nextPlayUrl ? null : '暂未获取到直播画面，请稍后重试'
            })
            this.queuePlayerPlayback(nextPlayUrl)
          } catch (retryError) {
            console.error('重新获取直播地址失败:', retryError)
            this.setData({
              playUrl: currentPlayUrl,
              rtsUrl: currentRtsUrl,
              playerType: this.resolvePlayerType(currentPlayUrl),
              videoError: currentPlayUrl ? null : errorMsg
            })
            this.queuePlayerPlayback(currentPlayUrl)
          }
        }, 100)
      }, 1000 * this.retryCount)
    } else {
      wx.showToast({ title: '播放失败，请重试', icon: 'none' })
    }
  },

  /**
   * live-player 播放错误
   */
  onPlayerError(e) {
    const detail = e && e.detail ? e.detail : {}
    const normalizedDetail = {
      errCode: detail.errCode || detail.code || '',
      errMsg: detail.errMsg || detail.message || ''
    }
    this.onVideoError({ detail: normalizedDetail })
  },

  /**
   * 获取视频错误信息
   */
  getVideoErrorMessage(detail) {
    const errCode = (detail && detail.errMsg) || (detail && detail.errCode) || ''
    if (errCode.includes('network')) {
      return '网络连接不稳定'
    }
    if (errCode.includes('decode')) {
      return '视频解码失败'
    }
    if (errCode.includes('src')) {
      return '视频地址无效'
    }
    return '播放出错，正在重试...'
  },

  queuePlayerPlayback(playUrl) {
    const nextPlayUrl = playUrl || this.data.playUrl
    if (!nextPlayUrl) {
      return
    }

    this.clearPlayerStartTimer()
    this.playerStartTimer = setTimeout(() => {
      this.playerStartTimer = null
      this.startPlayerPlayback()
    }, 300)
  },

  /**
   * 播放地址带签名，有效期有限。开播前提前换新地址，
   * 避免长时间观看时中途拉流失败。
   */
  startPlayUrlRenewal() {
    this.clearPlayUrlRenewal()

    const renew = async () => {
      if (this.data.isLiveEnded || !this.data.playUrl) {
        return
      }
      try {
        const res = await liveService.renewPlayUrl(this.data.roomId)
        const playUrl = res && (res.play_url || res.playUrl)
        if (!playUrl || playUrl === this.data.playUrl) {
          return
        }
        this.setDataOptimized({ playUrl })
        this.queuePlayerPlayback(playUrl)
      } catch (e) {
        console.warn('播放地址续期失败，将在下次重试:', e)
      }
    }

    // 签名默认 1 小时，25 分钟换一次留足余量
    this.playUrlRenewalTimer = setInterval(renew, 25 * 60 * 1000)
  },

  clearPlayUrlRenewal() {
    if (this.playUrlRenewalTimer) {
      clearInterval(this.playUrlRenewalTimer)
      this.playUrlRenewalTimer = null
    }
  },

  clearPlayerStartTimer() {
    if (this.playerStartTimer) {
      clearTimeout(this.playerStartTimer)
      this.playerStartTimer = null
    }
  },

  startPlayerPlayback() {
    try {
      const playerType = this.data.playerType || this.resolvePlayerType(this.data.playUrl)
      if (playerType === PLAYER_TYPE_LIVE && wx.createLivePlayerContext) {
        const livePlayerContext = wx.createLivePlayerContext('liveVideo', this)
        if (livePlayerContext && typeof livePlayerContext.play === 'function') {
          livePlayerContext.play()
        }
        return
      }

      if (wx.createVideoContext) {
        const videoContext = wx.createVideoContext('liveVideo', this)
        if (videoContext && typeof videoContext.play === 'function') {
          videoContext.play()
        }
      }
    } catch (e) {
      console.warn('启动直播播放器失败:', e)
    }
  },

  /**
   * 视频缓冲中 - Requirements 10.2, 10.7
   */
  onVideoWaiting() {
    this.setData({ isBuffering: true })
  },

  /**
   * 视频时间更新
   */
  onVideoTimeUpdate() {
    // 缓冲结束
    if (this.data.isBuffering) {
      this.setData({ isBuffering: false })
    }
  },

  /**
   * 切换静音 - Requirements 10.3
   */
  toggleMute() {
    this.setData({ isMutedAudio: !this.data.isMutedAudio })
  },

  /**
   * 切换全屏 - Requirements 10.4
   */
  toggleFullscreen() {
    const playerContext =
      this.data.playerType === PLAYER_TYPE_LIVE && wx.createLivePlayerContext
        ? wx.createLivePlayerContext('liveVideo', this)
        : wx.createVideoContext('liveVideo', this)

    if (this.data.isFullscreen) {
      playerContext.exitFullScreen()
    } else {
      playerContext.requestFullScreen({ direction: 0 })
    }
  },

  /**
   * 全屏状态变化
   */
  onFullscreenChange(e) {
    this.setData({ isFullscreen: e.detail.fullScreen })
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
      this.setData({ showControls: false })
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

  // ==================== WebSocket通信 - Requirements 11.1, 11.6 ====================

  /**
   * 连接WebSocket
   */
  connectWebSocket() {
    if (this.ws) {
      this.ws.destroy()
    }

    const token = wx.getStorageSync('token')
    this.ws = createLiveWebSocket(this.data.roomId)

    // 绑定事件
    this.ws.on('open', () => {
      console.log('[LiveRoom] WebSocket connected')
      this.setData({ wsConnected: true, wsReconnecting: false })
    })

    this.ws.on('close', () => {
      console.log('[LiveRoom] WebSocket closed')
      this.setData({ wsConnected: false })
    })

    this.ws.on('error', (data) => {
      console.error('[LiveRoom] WebSocket error:', data)
    })

    this.ws.on('max_reconnect', () => {
      this.setData({ wsReconnecting: false })
      wx.showToast({ title: '连接失败，请刷新重试', icon: 'none' })
    })

    // 弹幕消息 - Requirements 11.2
    this.ws.on('danmaku', (msg) => this.handleDanmaku(msg))
    this.ws.on('chat', (msg) => this.handleDanmaku(msg))

    // 系统消息 - Requirements 11.5
    this.ws.on('system', (msg) => this.handleSystemMessage(msg))
    this.ws.on('user_enter', (msg) => this.handleUserEnter(msg))

    // 点赞消息 - Requirements 12.3
    this.ws.on('like', (msg) => this.handleLikeMessage(msg))

    // 商品讲解 - Requirements 13.3, 13.4
    this.ws.on('product_explain', (msg) => this.handleProductExplain(msg))
    this.ws.on('product_explain_end', (msg) => this.handleProductExplainEnd(msg))
    // 兼容不同的消息类型名称
    this.ws.on('productExplain', (msg) => this.handleProductExplain(msg))
    this.ws.on('productExplainEnd', (msg) => this.handleProductExplainEnd(msg))
    this.ws.on('explain', (msg) => this.handleProductExplain(msg))
    this.ws.on('explain_end', (msg) => this.handleProductExplainEnd(msg))
    // 商品更新消息（含外链商品）
    this.ws.on('product_update', (msg) => this.handleProductUpdate(msg))

    // 机器人消息 - 显示为普通弹幕
    this.ws.on('robot_message', (msg) => this.handleRobotMessage(msg))
    this.ws.on('robotMessage', (msg) => this.handleRobotMessage(msg))

    // 红包消息 - Requirements 14.1-14.7
    this.ws.on('red_packet', (msg) => this.handleRedPacket(msg))
    this.ws.on('red_packet_rain', (msg) => this.handleRedPacketRain(msg))
    this.ws.on('timed_red_packet', (msg) => this.handleTimedRedPacket(msg))
    // 兼容不同的消息类型名称
    this.ws.on('redpacket', (msg) => this.handleRedPacket(msg))
    this.ws.on('redPacket', (msg) => this.handleRedPacket(msg))

    // 直播结束
    this.ws.on('room_end', () => this.handleRoomEnd())
    this.ws.on('live_end', () => this.handleRoomEnd())

    // 用户被禁言
    this.ws.on('user_muted', () => {
      this.setData({ isMuted: true })
      wx.showToast({ title: '您已被禁言', icon: 'none' })
    })

    // 用户被解除禁言
    this.ws.on('user_unmuted', () => {
      this.setData({ isMuted: false })
      wx.showToast({ title: '您已被解除禁言', icon: 'none' })
    })

    // 用户被拉黑
    this.ws.on('user_banned', () => {
      if (this.ws) {
        this.ws.destroy()
        this.ws = null
      }
      this.handleBannedUser()
    })

    // 连接
    this.ws.connect({ token, roomId: this.data.roomId })
  },

  // ==================== 弹幕聊天 - Requirements 11.2-11.8 ====================

  /**
   * 处理弹幕消息 - Requirements 11.2, 11.3
   * 使用优化的setData减少渲染次数
   */
  handleDanmaku(msg) {
    const danmaku = {
      id: msg.id || Date.now() + Math.random(),
      userId: msg.user_id || msg.userId,
      nickname: msg.nickname || msg.user_name || '用户',
      avatar: normalizeAvatar(msg.avatar, msg.user_avatar),
      content: msg.content || msg.message,
      isAnchor: msg.is_anchor || msg.isAnchor || false,
      is_anchor: msg.is_anchor || msg.isAnchor || false,
      timestamp: msg.timestamp || Date.now()
    }

    // 添加到弹幕列表，保持最多100条
    const danmakuList = [...this.data.danmakuList, danmaku]
    if (danmakuList.length > 100) {
      danmakuList.shift()
    }

    // 使用优化的setData，批量合并高频更新
    this.setDataOptimized({ danmakuList })

    // 滚动到底部
    this.scrollToBottom()
  },

  /**
   * 处理系统消息 - Requirements 11.5
   */
  handleSystemMessage(msg) {
    const systemMsg = {
      id: Date.now() + Math.random(),
      type: 'system',
      content: msg.content || msg.message,
      timestamp: Date.now()
    }

    const danmakuList = [...this.data.danmakuList, systemMsg]
    if (danmakuList.length > 100) {
      danmakuList.shift()
    }

    this.setData({ danmakuList })
    this.scrollToBottom()
  },

  /**
   * 处理用户进入消息（升级版：含在线用户头像+VIP进场）
   */
  handleUserEnter(msg) {
    const nickname = msg.nickname || msg.user_name || '用户'
    const isVip = msg.level >= 5 || msg.is_vip  // 高等级用户触发VIP进场
    const userId = msg.user_id || msg.userId || nickname
    const avatar = normalizeAvatar(msg.avatar, msg.user_avatar)

    const enterMsg = {
      id: Date.now() + Math.random(),
      type: isVip ? 'vip_enter' : 'enter',
      nickname: nickname,
      avatar,
      content: '进入直播间',
      timestamp: Date.now()
    }

    const danmakuList = [...this.data.danmakuList, enterMsg]
    if (danmakuList.length > 100) {
      danmakuList.shift()
    }

    // 维护在线用户头像列表（最多保留 3 个最新进场用户）
    const onlineUsers = [...this.data.onlineUsers]
    if (userId) {
      // 去重
      const exists = onlineUsers.findIndex(u => u.id === userId)
      if (exists >= 0) onlineUsers.splice(exists, 1)
      onlineUsers.push({ id: userId, avatar, nickname })
      if (onlineUsers.length > 3) onlineUsers.shift()
    }

    this.setData({ danmakuList, onlineUsers })
  },

  /**
   * 滚动弹幕列表到底部
   */
  scrollToBottom() {
    setTimeout(() => {
      this.setData({ scrollToView: 'danmaku-bottom' })
    }, 50)
  },

  /**
   * 显示输入弹窗（竖屏模式）
   */
  focusInput() {
    // 检查登录状态
    if (!this.checkLogin('发送弹幕')) {
      return
    }

    if (this.data.isMuted) {
      wx.showToast({ title: '您已被禁言', icon: 'none' })
      return
    }
    this.setData({ showInputPopup: true })
  },

  /**
   * 隐藏输入弹窗
   */
  hideInputPopup() {
    this.setData({ showInputPopup: false })
  },

  /**
   * 输入消息
   */
  onInputMessage(e) {
    const value = (e.detail && e.detail.value) || ''
    const mode = e.currentTarget && e.currentTarget.dataset
      ? e.currentTarget.dataset.inputMode
      : ''
    const hasInputMessage = value.trim().length > 0

    this.inputMessageValue = value

    if (mode === 'vertical') {
      if (this.data.hasInputMessage !== hasInputMessage) {
        this.setData({ hasInputMessage })
      }
      return
    }

    const updates = { inputMessage: value }
    if (this.data.hasInputMessage !== hasInputMessage) {
      updates.hasInputMessage = hasInputMessage
    }
    this.setData(updates)
  },

  /**
   * 发送弹幕 - Requirements 11.4, 11.7, 11.8
   */
  sendDanmaku(e) {
    // 检查登录状态
    if (!this.checkLogin('发送弹幕')) {
      return
    }

    const { isMuted, canSendMessage } = this.data

    // 检查禁言状态 - Requirements 11.8
    if (isMuted) {
      wx.showToast({ title: '您已被禁言', icon: 'none' })
      return
    }

    // 检查发送频率 - Requirements 11.7
    if (!canSendMessage) {
      wx.showToast({ title: `请等待${this.data.sendCooldown}秒`, icon: 'none' })
      return
    }

    // 检查消息内容
    if (e && e.detail && typeof e.detail.value === 'string') {
      this.inputMessageValue = e.detail.value
    }
    const inputMessage = typeof this.inputMessageValue === 'string'
      ? this.inputMessageValue
      : (this.data.inputMessage || '')
    const content = inputMessage.trim()
    if (!content) {
      wx.showToast({ title: '请输入消息内容', icon: 'none' })
      return
    }

    if (content.length > 50) {
      wx.showToast({ title: '消息不能超过50个字符', icon: 'none' })
      return
    }

    // 发送消息
    if (shouldPromptNicknameBeforeDanmaku(this)) {
      promptNicknameForDanmaku(this, content, { isEmoji: false })
      return
    }
    dispatchDanmaku(this, content, { isEmoji: false })
  },

  /**
   * 启动发送冷却 - Requirements 11.7
   */
  startSendCooldown() {
    const cooldownSeconds = 2 // 2秒冷却
    this.setData({
      canSendMessage: false,
      sendCooldown: cooldownSeconds
    })

    this.clearCooldownTimer()

    this.cooldownTimer = setInterval(() => {
      const remaining = this.data.sendCooldown - 1
      if (remaining <= 0) {
        this.setData({ canSendMessage: true, sendCooldown: 0 })
        this.clearCooldownTimer()
      } else {
        this.setData({ sendCooldown: remaining })
      }
    }, 1000)
  },

  /**
   * 清除冷却定时器
   */
  clearCooldownTimer() {
    if (this.cooldownTimer) {
      clearInterval(this.cooldownTimer)
      this.cooldownTimer = null
    }
  },

  // ==================== UI 升级新增方法 ====================

  /**
   * 切换快捷表情面板
   */
  toggleEmojiBar() {
    this.setData({ showEmojiBar: !this.data.showEmojiBar })
  },

  /**
   * 快捷发送表情
   */
  sendEmoji(e) {
    const emoji = e.currentTarget.dataset.emoji
    if (!emoji) return

    // 检查禁言
    if (this.data.isMuted) {
      wx.showToast({ title: '您已被禁言', icon: 'none' })
      return
    }

    // 直接发送表情
    if (shouldPromptNicknameBeforeDanmaku(this)) {
      promptNicknameForDanmaku(this, emoji, { isEmoji: true })
      return
    }

    dispatchDanmaku(this, emoji, { isEmoji: true })
    this.setData({ showEmojiBar: false })
  },

  isDefaultNickname,

  onUserInfoModalComplete(e) {
    const detail = (e && e.detail) || {}
    const nextUserInfo = {
      ...(getCurrentUserInfo(this) || {})
    }
    if (detail.nickname) nextUserInfo.nickname = detail.nickname
    if (detail.avatar) nextUserInfo.avatar = detail.avatar
    if (detail.phone) nextUserInfo.phone = detail.phone

    if (typeof wx !== 'undefined' && typeof wx.setStorageSync === 'function') {
      wx.setStorageSync('userInfo', nextUserInfo)
    }
    if (userStore && typeof userStore.setUserInfo === 'function') {
      userStore.setUserInfo(nextUserInfo)
    }
    const app = typeof getApp === 'function' ? getApp() : null
    if (app && app.globalData) {
      app.globalData.userInfo = nextUserInfo
    }

    this.setData({
      userInfo: nextUserInfo,
      showUserInfoModal: false
    })

    const pending = this.pendingDanmaku
    this.pendingDanmaku = null
    if (pending && pending.content) {
      dispatchDanmaku(this, pending.content, pending)
    }
  },

  onUserInfoModalSkip() {
    this.hasSkippedNicknamePromptInRoom = true
    this.setData({ showUserInfoModal: false })

    const pending = this.pendingDanmaku
    this.pendingDanmaku = null
    if (pending && pending.content) {
      dispatchDanmaku(this, pending.content, pending)
    }
  },

  onUserInfoModalClose() {
    this.pendingDanmaku = null
    this.setData({ showUserInfoModal: false })
  },

  /**
   * 关闭直播公告
   */
  closeNotice() {
    this.setData({ showNotice: false })
  },

  /**
   * 点击直播公告
   */
  toggleNotice() {
    // 点击公告区域暂不做特殊处理
  },

  /**
   * 阻止事件冒泡
   */
  preventBubble() {
    // 空方法用于阻止事件冒泡
  },

  /**
   * 点赞（连击 combo 升级版） - Requirements 12.1, 12.2
   */
  async onLike() {
    // 发送点赞消息
    if (this.ws && this.ws.isConnected) {
      this.ws.send('like', { room_id: this.data.roomId })
    }

    // 连击 combo 计数
    const newCombo = this.data.likeCombo + 1
    this.setData({
      likeCount: this.data.likeCount + 1,
      isLiked: true,
      likeCombo: newCombo
    })

    // 重置 combo 计时器（2秒无操作归零）
    if (this.likeComboTimer) clearTimeout(this.likeComboTimer)
    this.likeComboTimer = setTimeout(() => {
      this.setData({ likeCombo: 0 })
    }, 2000)

    // 显示点赞动画 - Requirements 12.2
    this.showLikeAnimation()

    // 调用API记录点赞
    try {
      await liveService.likeRoom(this.data.roomId).catch(() => { })
    } catch (e) {
      // 忽略错误
    }
  },

  /**
   * 显示点赞动画 - Requirements 12.2
   */
  showLikeAnimation() {
    const animationId = ++this.likeAnimationId
    // 随机选择一个表情
    const emojis = ['❤️', '💖', '💕', '🧡', '💛', '💚', '💙', '💜', '⭐', '✨', '🌟', '💫', '🎉', '👍', '🔥', '💯']
    const emoji = emojis[Math.floor(Math.random() * emojis.length)]

    const animation = {
      id: animationId,
      emoji: emoji,
      left: 20 + Math.random() * 60, // 随机水平位置
      delay: Math.random() * 200,
      duration: 1500 + Math.random() * 500,
      size: 28 + Math.floor(Math.random() * 16) // 随机大小 28-44rpx
    }

    const likeAnimations = [...this.data.likeAnimations, animation]
    this.setData({ likeAnimations })

    // 动画结束后移除
    setTimeout(() => {
      const animations = this.data.likeAnimations.filter(a => a.id !== animationId)
      this.setData({ likeAnimations: animations })
    }, animation.duration + animation.delay + 100)
  },

  /**
   * 处理点赞消息 - Requirements 12.3
   */
  handleLikeMessage(msg) {
    // 更新点赞数
    const newCount = msg.like_count || msg.likeCount || (this.data.likeCount + 1)
    this.setData({ likeCount: newCount })

    // 显示动画
    this.showLikeAnimation()
  },

  /**
   * 分享 - Requirements 12.4
   */
  onShareAppMessage() {
    const { roomInfo, roomId } = this.data
    const promoterId = userStore.promoterId || ''

    return {
      title: (roomInfo && roomInfo.name) || '精彩直播进行中',
      path: '/packageLive/pages/room/index?id=' + roomId + (promoterId ? '&spread_id=' + promoterId : ''),
      imageUrl: (roomInfo && roomInfo.cover) || ''
    }
  },

  /**
   * 显示分享提示
   */
  showShareTip() {
    wx.showToast({ title: '点击右上角分享给好友', icon: 'none' })
  },

  /**
   * 关注主播 - Requirements 12.5
   */
  async onFollow() {
    if (this.data.isFollowed) {
      wx.showToast({ title: '已关注', icon: 'none' })
      return
    }

    const roomInfo = this.data.roomInfo
    try {
      await liveService.followAnchor(roomInfo && roomInfo.anchor_id).catch(() => { })
      this.setData({ isFollowed: true })
      wx.showToast({ title: '关注成功', icon: 'success' })
    } catch (e) {
      wx.showToast({ title: '关注失败', icon: 'none' })
    }
  },

  // ==================== 商品相关 - Requirements 13.1-13.6 ====================

  /**
   * 处理商品讲解消息 - Requirements 13.3, 13.4
   */
  handleProductExplain(msg) {
    console.log('[LiveRoom] 收到商品讲解消息:', msg)
    const productId = msg.product_id || msg.productId

    // 先在商品列表中查找
    let productIndex = this.data.productList.findIndex(p =>
      (p.product_id === productId) || (p.id === productId)
    )
    let listProduct = productIndex >= 0 ? this.data.productList[productIndex] : null

    // 构建讲解商品对象，优先使用 WebSocket 消息中的数据，其次使用商品列表中的数据
    // 这样可以确保价格等信息是最新的
    let product = null
    if (listProduct || msg.product_name) {
      product = {
        id: productId,
        product_id: productId,
        // 名称：优先用消息中的，其次用列表中的
        name: msg.product_name || (listProduct && listProduct.product_name) || (listProduct && listProduct.name) || '',
        product_name: msg.product_name || (listProduct && listProduct.product_name) || (listProduct && listProduct.name) || '',
        // 图片：优先用消息中的，其次用列表中的
        image: msg.product_image || (listProduct && listProduct.product_image) || (listProduct && listProduct.image) || '',
        product_image: msg.product_image || (listProduct && listProduct.product_image) || (listProduct && listProduct.image) || '',
        // 价格：优先用消息中的 live_price/price，其次用列表中的 product_price/price
        price: msg.live_price || msg.price || (listProduct && listProduct.product_price) || (listProduct && listProduct.price) || 0,
        product_price: msg.live_price || msg.price || (listProduct && listProduct.product_price) || (listProduct && listProduct.price) || 0,
        // 其他字段从列表中获取
        sales_count: (listProduct && listProduct.sales_count) || 0,
        hot_sales: msg.hot_sales || (listProduct && listProduct.hot_sales) || ''
      }
    }

    if (product) {
      // 更新商品列表中的讲解状态
      const updatedProductList = this.data.productList.map((p, idx) => ({
        ...p,
        is_explaining: (p.product_id === productId) || (p.id === productId)
      }))

      this.setData({
        explainingProduct: product,
        explainingProductIndex: productIndex >= 0 ? productIndex : -1,
        productList: updatedProductList
      })

      // 显示系统消息
      const productName = product.product_name || product.name
      this.handleSystemMessage({
        content: `主播正在讲解: ${productName}`
      })
    }
  },

  /**
   * 处理商品讲解结束消息
   */
  handleProductExplainEnd(msg) {
    console.log('[LiveRoom] 收到商品讲解结束消息:', msg)

    // 清除所有商品的讲解状态
    const updatedProductList = this.data.productList.map(p => ({
      ...p,
      is_explaining: false
    }))

    this.setData({
      explainingProduct: null,
      explainingProductIndex: -1,
      productList: updatedProductList
    })
  },

  /**
   * 处理商品更新消息
   */
  handleProductUpdate(msg) {
    console.log('[LiveRoom] 收到商品更新消息:', msg)
    const action = msg.action
    const product = msg.product

    if (action === 'explain' && product) {
      // 开始讲解，包含 hot_sales 字段（中控台自定义的热卖数字）
      const explainingProduct = {
        id: product.product_id || product.id,
        product_id: product.product_id || product.id,
        name: product.product_name || product.name,
        product_name: product.product_name || product.name,
        image: product.product_image || product.image,
        product_image: product.product_image || product.image,
        price: product.product_price || product.price || 0,
        product_price: product.product_price || product.price || 0,
        sales_count: product.sales_count || 0,
        hot_sales: product.hot_sales || '' // 中控台自定义的热卖数字
      }

      // 更新商品列表中的讲解状态
      const productId = explainingProduct.product_id
      const productIndex = this.data.productList.findIndex(p =>
        (p.product_id === productId) || (p.id === productId)
      )
      const updatedProductList = this.data.productList.map((p) => ({
        ...p,
        is_explaining: (p.product_id === productId) || (p.id === productId)
      }))

      this.setData({
        explainingProduct: explainingProduct,
        explainingProductIndex: productIndex >= 0 ? productIndex : -1,
        productList: updatedProductList
      })

      // 显示系统消息
      this.handleSystemMessage({
        content: `主播正在讲解: ${explainingProduct.product_name}`
      })
    } else if (action === 'close_explain') {
      // 结束讲解
      this.handleProductExplainEnd(msg)
    } else if (action === 'add' && product) {
      // 添加商品
      const productList = [...this.data.productList, product]
      this.setData({ productList })
    } else if (action === 'remove') {
      // 移除商品
      const productId = msg.product_id || (product && product.id)
      const productList = this.data.productList.filter(p =>
        (p.product_id !== productId) && (p.id !== productId)
      )
      this.setData({ productList })
    } else if (action === 'add_to_cart') {
      // 商品上架到购物袋 - 重新加载商品列表
      console.log('[LiveRoom] 商品上架，刷新购物袋')
      this.refreshProductList()
    } else if (action === 'remove_from_cart') {
      // 商品从购物袋下架 - 从列表中移除该商品
      console.log('[LiveRoom] 商品下架，从购物袋移除')
      // 后端推送格式: { action: 'remove_from_cart', product_id: 'xxx' }
      const productId = msg.product_id
      if (productId) {
        const productList = this.data.productList.filter(p =>
          (p.product_id !== productId) && (p.id !== productId)
        )
        this.setData({ productList })
      } else {
        // 如果没有 product_id，刷新整个列表
        this.refreshProductList()
      }
    } else if (action === 'external_link') {
      // 外链商品推送
      console.log('[LiveRoom] 收到外链商品推送:', msg)
      this.setData({
        externalLinkProduct: {
          url: msg.external_url || '',
          title: msg.external_title || '外链商品',
          image: msg.external_image || '',
          price: msg.external_price || ''
        }
      })
      this.handleSystemMessage({ content: '主播推荐了一个商品' })
    } else if (action === 'close_external_link') {
      // 关闭外链商品卡片
      console.log('[LiveRoom] 关闭外链商品卡片')
      this.setData({ externalLinkProduct: null })
    }
  },

  /**
   * 刷新商品列表
   */
  async refreshProductList() {
    try {
      const products = await liveService.getRoomProducts(this.data.roomId)
      this.setData({ productList: products || [] })
    } catch (e) {
      console.error('[LiveRoom] 刷新商品列表失败:', e)
    }
  },

  /**
   * 显示/隐藏商品列表 - Requirements 13.1
   */
  toggleProductList() {
    if (!featureSwitchStore.enableCommerce) return
    this.setData({ showProductList: !this.data.showProductList })
  },

  /**
   * 关闭商品列表
   */
  closeProductList() {
    this.setData({ showProductList: false })
  },

  /**
   * 跳转商品详情 - Requirements 13.5
   */
  goToProduct(e) {
    const dataId = e.currentTarget.dataset.id
    console.log('[LiveRoom] 点击商品，传入ID:', dataId)

    // 在商品列表中查找商品，获取真实的 product_id
    const product = this.data.productList.find(p =>
      (p.product_id === dataId) || (p.id === dataId)
    )

    // 优先使用 product_id（商品表的真实ID），其次使用传入的 id
    const productId = (product && product.product_id) || dataId
    console.log('[LiveRoom] 跳转商品详情，使用ID:', productId)

    wx.navigateTo({
      url: `/packageGoods/pages/detail/index?id=${productId}`
    })
  },

  /**
   * 购买商品 - Requirements 13.6
   */
  buyProduct(e) {
    if (!featureSwitchStore.enableCommerce) return
    // 检查登录状态
    if (!this.checkLogin('购买商品')) {
      return
    }

    const dataId = e.currentTarget.dataset.id
    console.log('[LiveRoom] 点击购买，传入ID:', dataId)

    // 查找商品时需要同时匹配 product_id 和 id
    const product = this.data.productList.find(p =>
      (p.product_id === dataId) || (p.id === dataId)
    )

    if (!product) {
      // 如果在商品列表中找不到，可能是讲解中的商品
      const explainingProduct = this.data.explainingProduct
      if (explainingProduct && ((explainingProduct.product_id === dataId) || (explainingProduct.id === dataId))) {
        const targetProductId = explainingProduct.product_id || dataId
        console.log('[LiveRoom] 购买讲解商品，使用ID:', targetProductId)
        wx.navigateTo({
          url: `/packageGoods/pages/detail/index?id=${targetProductId}&action=buy`
        })
        return
      }

      wx.showToast({ title: '商品不存在', icon: 'none' })
      return
    }

    // 使用 product_id 跳转到商品详情页
    const targetProductId = product.product_id || dataId
    console.log('[LiveRoom] 购买商品，使用ID:', targetProductId)
    wx.navigateTo({
      url: `/packageGoods/pages/detail/index?id=${targetProductId}&action=buy`
    })
  },

  /**
   * 关闭讲解商品卡片
   */
  closeExplainingProduct() {
    this.setData({ explainingProduct: null, explainingProductIndex: -1 })
  },

  /**
   * 复制外链商品链接到剪贴板
   */
  copyExternalLink() {
    const product = this.data.externalLinkProduct
    if (!product || !product.url) {
      wx.showToast({ title: '链接无效', icon: 'none' })
      return
    }
    wx.setClipboardData({
      data: product.url,
      success: () => {
        wx.showModal({
          title: '链接已复制',
          content: '商品链接已复制到剪贴板，请在浏览器中粘贴打开购买',
          showCancel: false,
          confirmText: '知道了'
        })
      }
    })
  },

  /**
   * 关闭外链商品卡片
   */
  closeExternalLinkCard() {
    this.setData({ externalLinkProduct: null })
  },

  // ==================== 半屏快速购买 ====================

  /**
   * 显示快速购买弹窗
   */
  async showQuickBuy(e) {
    if (!featureSwitchStore.enableCommerce) return
    // 检查登录状态
    if (!this.checkLogin('购买商品')) {
      return
    }

    const dataId = e.currentTarget.dataset.id
    console.log('[LiveRoom] showQuickBuy 被调用')
    console.log('[LiveRoom] e.currentTarget.dataset:', JSON.stringify(e.currentTarget.dataset))
    console.log('[LiveRoom] 传入的 dataId:', dataId, '类型:', typeof dataId)

    if (!dataId) {
      console.error('[LiveRoom] dataId 为空!')
      wx.showToast({ title: '商品不存在', icon: 'none' })
      return
    }

    // 打印当前商品列表，帮助调试
    console.log('[LiveRoom] 当前商品列表:', JSON.stringify(this.data.productList.map(p => ({
      id: p.id,
      product_id: p.product_id,
      name: p.product_name || p.name
    }))))

    // 在商品列表中查找商品，获取真实的 product_id
    const roomProduct = this.data.productList.find(p =>
      (p.product_id === dataId) || (p.id === dataId)
    )
    console.log('[LiveRoom] 在商品列表中找到的商品:', roomProduct ? JSON.stringify({
      id: roomProduct.id,
      product_id: roomProduct.product_id,
      name: roomProduct.product_name || roomProduct.name
    }) : 'null')

    // 如果在商品列表中找不到，检查讲解中的商品
    let realProductId = dataId
    if (roomProduct) {
      realProductId = roomProduct.product_id || dataId
    } else if (this.data.explainingProduct) {
      const ep = this.data.explainingProduct
      console.log('[LiveRoom] 讲解中的商品:', JSON.stringify({
        id: ep.id,
        product_id: ep.product_id,
        name: ep.product_name || ep.name
      }))
      if ((ep.product_id === dataId) || (ep.id === dataId)) {
        realProductId = ep.product_id || dataId
      }
    }

    console.log('[LiveRoom] 最终使用的真实商品ID:', realProductId)

    wx.showLoading({ title: '加载中...' })

    try {
      // 获取商品详情
      const productService = require('../../../services/product')
      const product = await productService.getProductDetail(realProductId)

      console.log('[LiveRoom] 商品详情:', product)

      // 解析规格信息
      let specs = []
      if (product.specs && product.specs.length > 0) {
        specs = product.specs
      } else if (product.skus && product.skus.length > 0) {
        // 从SKU列表解析规格
        const specMap = {}
        product.skus.forEach(sku => {
          if (sku.spec_values) {
            sku.spec_values.forEach(sv => {
              if (!specMap[sv.name]) {
                specMap[sv.name] = new Set()
              }
              specMap[sv.name].add(sv.value)
            })
          }
        })
        specs = Object.keys(specMap).map(name => ({
          name,
          values: Array.from(specMap[name])
        }))
      }

      // 初始化选中的规格（默认选第一个）
      const selectedSpecs = {}
      specs.forEach(spec => {
        if (spec.values && spec.values.length > 0) {
          selectedSpecs[spec.name] = spec.values[0]
        }
      })

      const quickBuyProduct = {
        id: product.id || realProductId,
        name: product.name || product.product_name,
        image: product.main_image || product.image || product.product_image || (product.images && product.images[0]),
        price: product.price || product.product_price || 0,
        stock: product.stock || product.total_stock || 999,
        specs: specs,
        skus: product.skus || []
      }

      this.setData({
        showQuickBuyPopup: true,
        quickBuyProduct,
        selectedSpecs,
        buyQuantity: 1
      })

      // 计算初始价格
      this.calculateTotalPrice()

      // 加载默认地址（等待完成）
      await this.loadDefaultAddress()
      console.log('[LiveRoom] 地址加载完成，当前地址:', this.data.defaultAddress)

    } catch (e) {
      console.error('[LiveRoom] 获取商品详情失败:', e)
      wx.showToast({ title: e.message || '加载失败', icon: 'none' })
      return // 确保失败时不继续执行
    } finally {
      wx.hideLoading()
    }
  },

  /**
   * 关闭快速购买弹窗
   */
  closeQuickBuy() {
    this.setData({
      showQuickBuyPopup: false,
      quickBuyProduct: null,
      selectedSpecs: {},
      buyQuantity: 1,
      totalPrice: '0.00'
    })
  },

  /**
   * 选择规格
   */
  selectSpec(e) {
    const { specName, specValue } = e.currentTarget.dataset
    const selectedSpecs = { ...this.data.selectedSpecs }
    selectedSpecs[specName] = specValue

    this.setData({ selectedSpecs })
    this.calculateTotalPrice()
  },

  /**
   * 增加数量
   */
  increaseQuantity() {
    const { buyQuantity, quickBuyProduct } = this.data
    const maxStock = (quickBuyProduct && quickBuyProduct.stock) || 999

    if (buyQuantity >= maxStock) {
      wx.showToast({ title: '库存不足', icon: 'none' })
      return
    }

    this.setData({ buyQuantity: buyQuantity + 1 })
    this.calculateTotalPrice()
  },

  /**
   * 减少数量
   */
  decreaseQuantity() {
    const { buyQuantity } = this.data
    if (buyQuantity <= 1) return

    this.setData({ buyQuantity: buyQuantity - 1 })
    this.calculateTotalPrice()
  },

  /**
   * 计算合计金额
   */
  calculateTotalPrice() {
    const { quickBuyProduct, selectedSpecs, buyQuantity } = this.data
    if (!quickBuyProduct) return

    let price = quickBuyProduct.price

    // 如果有SKU列表，根据选中的规格查找对应SKU的价格
    if (quickBuyProduct.sku_list && quickBuyProduct.sku_list.length > 0) {
      const selectedValues = Object.values(selectedSpecs)
      const matchedSku = quickBuyProduct.sku_list.find(sku => {
        if (!sku.spec_values) return false
        const skuValues = sku.spec_values.map(sv => sv.value)
        return selectedValues.every(v => skuValues.includes(v))
      })

      if (matchedSku) {
        price = matchedSku.price || price
      }
    }

    const totalPrice = (price * buyQuantity).toFixed(2)
    this.setData({ totalPrice })
  },

  /**
   * 加载默认收货地址
   */
  async loadDefaultAddress() {
    try {
      // 先检查是否有选中的地址（从地址选择页面返回）
      const selectedAddress = wx.getStorageSync('selected_address')
      if (selectedAddress) {
        console.log('[LiveRoom] 使用选中的地址:', selectedAddress)
        this.setData({ defaultAddress: selectedAddress })
        wx.removeStorageSync('selected_address') // 使用后删除
        return
      }

      // 如果已经有地址了，不再请求
      if (this.data.defaultAddress) {
        console.log('[LiveRoom] 已有地址，跳过加载')
        return
      }

      // 再尝试获取默认地址
      console.log('[LiveRoom] 开始获取默认地址...')
      const userService = require('../../../services/user')
      const address = await userService.getDefaultAddress()

      console.log('[LiveRoom] 获取到的默认地址:', address)

      if (address) {
        this.setData({ defaultAddress: address })
      } else {
        console.log('[LiveRoom] 没有默认地址')
      }
    } catch (e) {
      console.error('[LiveRoom] 加载默认地址失败:', e)
    }
  },

  /**
   * 选择收货地址
   */
  chooseAddress() {
    wx.navigateTo({
      url: '/packageUser/pages/address/index?select=1'
    })
  },

  /**
   * 提交快速订单
   */
  async submitQuickOrder() {
    if (!featureSwitchStore.enableCommerce) return
    const { quickBuyProduct, selectedSpecs, buyQuantity, defaultAddress } = this.data

    if (!quickBuyProduct) {
      wx.showToast({ title: '商品不存在', icon: 'none' })
      return
    }

    if (!defaultAddress) {
      wx.showToast({ title: '请选择收货地址', icon: 'none' })
      return
    }

    // 检查规格是否选择完整
    if (quickBuyProduct.specs && quickBuyProduct.specs.length > 0) {
      const specNames = quickBuyProduct.specs.map(s => s.name)
      const selectedNames = Object.keys(selectedSpecs)
      if (specNames.length !== selectedNames.length) {
        wx.showToast({ title: '请选择完整规格', icon: 'none' })
        return
      }
    }

    wx.showLoading({ title: '提交中...' })

    try {
      const orderService = require('../../../services/order')

      // 查找匹配的SKU ID
      let skuId = null
      if (quickBuyProduct.sku_list && quickBuyProduct.sku_list.length > 0) {
        const selectedValues = Object.values(selectedSpecs)
        const matchedSku = quickBuyProduct.sku_list.find(sku => {
          if (!sku.spec_values) return false
          const skuValues = sku.spec_values.map(sv => sv.value)
          return selectedValues.every(v => skuValues.includes(v))
        })
        if (matchedSku) {
          skuId = matchedSku.id || matchedSku.sku_id
        }
      }

      // 构建订单数据 - 后端需要 receiver_name, receiver_phone, receiver_address
      const receiverAddress = `${defaultAddress.province || ''}${defaultAddress.city || ''}${defaultAddress.district || ''}${defaultAddress.detail || ''}`

      const orderData = {
        receiver_name: defaultAddress.name,
        receiver_phone: defaultAddress.phone,
        receiver_address: receiverAddress,
        items: [{
          product_id: quickBuyProduct.id,
          sku_id: skuId,
          quantity: buyQuantity
        }],
        source: 'live_room',
        room_id: this.data.roomId,
        remark: ''
      }

      // 创建订单
      const result = await orderService.createOrder(orderData)

      console.log('[LiveRoom] 创建订单返回:', result)

      wx.hideLoading()

      // 关闭弹窗
      this.closeQuickBuy()

      // 获取订单ID - 兼容不同的返回格式
      // 后端返回格式: { order: { id: xxx }, payment_info: {...} }
      const order = result.order || result.data || result
      const orderId = order.id || order.order_id || result.id

      // 跳转到支付或订单详情
      if (orderId) {
        wx.navigateTo({
          url: `/packageOrder/pages/detail/index?id=${orderId}&pay=1`
        })
      } else {
        // 如果没有订单ID，提示成功并跳转到订单列表
        wx.showToast({ title: '下单成功', icon: 'success' })
        setTimeout(() => {
          wx.navigateTo({
            url: '/packageOrder/pages/list/index?status=pending'
          })
        }, 1500)
      }

    } catch (e) {
      wx.hideLoading()
      console.error('[LiveRoom] 创建订单失败:', e)
      wx.showToast({ title: e.message || '下单失败', icon: 'none' })
    }
  },

  // ==================== 红包功能 - Requirements 14.1-14.7 ====================

  /**
   * 处理红包消息 - Requirements 14.1
   * 正确流程：收到红包 → 显示红包雨动画 + 左上角悬浮红包（带倒计时）→ 倒计时结束后可开红包
   */
  handleRedPacket(msg) {
    console.log('[LiveRoom] 收到红包消息:', msg)

    // 提取红包数据 - 可能在 msg.data 中或直接在 msg 中
    const redPacketData = msg.data || msg

    // 所有红包都先显示红包雨动画，然后显示悬浮红包图标
    const countdown = redPacketData.countdown || msg.countdown || msg.duration || 10 // 默认10秒倒计时

    // 1. 显示红包雨动画
    this.showRedPacketRainAnimation()

    // 2. 显示左上角悬浮红包图标（带倒计时）
    // 确保保存红包的真实ID - 优先使用 red_packet_id
    const realRedPacketId = redPacketData.red_packet_id || redPacketData.id || msg.red_packet_id || msg.id

    this.setData({
      floatingRedPacket: {
        ...redPacketData,
        id: realRedPacketId, // 使用真正的红包ID
        countdown: countdown
      },
      floatingRedPacketCountdown: countdown
    })

    console.log('[LiveRoom] 保存的红包数据:', this.data.floatingRedPacket)

    // 3. 启动倒计时
    this.startFloatingRedPacketCountdown()

    // 4. 显示系统消息
    this.handleSystemMessage({
      content: '🧧 红包来啦！'
    })
  },

  /**
   * 显示红包雨动画
   */
  showRedPacketRainAnimation() {
    const duration = 5000 // 红包雨持续5秒
    const count = 15 // 红包数量

    // 生成红包雨动画
    const redPacketRainList = []
    for (let i = 0; i < count; i++) {
      redPacketRainList.push({
        id: ++this.redPacketAnimationId,
        left: Math.random() * 80 + 10, // 10%-90%
        delay: Math.random() * (duration * 0.6), // 随机延迟
        duration: 2000 + Math.random() * 1000 // 2-3秒下落
      })
    }

    this.setData({
      showRedPacketRain: true,
      redPacketRainList
    })

    // 红包雨结束后清理
    setTimeout(() => {
      this.setData({
        showRedPacketRain: false,
        redPacketRainList: []
      })
    }, duration + 3000)
  },

  /**
   * 处理红包雨消息（兼容旧格式）
   */
  handleRedPacketRain(msg) {
    // 直接调用统一的红包处理
    this.handleRedPacket(msg)
  },

  /**
   * 处理定时红包（兼容旧格式）
   */
  handleTimedRedPacket(msg) {
    // 直接调用统一的红包处理
    this.handleRedPacket(msg)
  },

  /**
   * 启动悬浮红包倒计时
   */
  startFloatingRedPacketCountdown() {
    this.clearFloatingRedPacketTimer()

    this.floatingRedPacketTimer = setInterval(() => {
      const countdown = this.data.floatingRedPacketCountdown - 1

      if (countdown <= 0) {
        this.clearFloatingRedPacketTimer()
        // 倒计时结束，更新状态（不自动弹窗，等用户点击）
        this.setData({
          floatingRedPacketCountdown: 0
        })
        // 提示用户可以开红包了
        wx.showToast({
          title: '红包可以开啦！',
          icon: 'none'
        })
      } else {
        this.setData({ floatingRedPacketCountdown: countdown })
      }
    }, 1000)
  },

  /**
   * 清除悬浮红包倒计时
   */
  clearFloatingRedPacketTimer() {
    if (this.floatingRedPacketTimer) {
      clearInterval(this.floatingRedPacketTimer)
      this.floatingRedPacketTimer = null
    }
  },

  /**
   * 点击红包雨中的红包 - Requirements 14.3
   * 红包雨期间点击只是提示，不弹窗
   */
  onTapRedPacketRain(e) {
    // 红包雨期间点击只提示，不弹窗
    if (this.data.floatingRedPacketCountdown > 0) {
      wx.showToast({
        title: `还有${this.data.floatingRedPacketCountdown}秒开抢`,
        icon: 'none'
      })
      return
    }

    // 倒计时结束后才能打开弹窗
    this.setData({
      showRedPacketPopup: true,
      activeRedPacket: this.data.floatingRedPacket
    })
  },

  /**
   * 点击悬浮红包
   */
  onTapFloatingRedPacket() {
    // 倒计时未结束，只提示不弹窗
    if (this.data.floatingRedPacketCountdown > 0) {
      wx.showToast({
        title: `还有${this.data.floatingRedPacketCountdown}秒开抢`,
        icon: 'none'
      })
      return
    }

    // 倒计时结束后才能打开弹窗
    this.setData({
      showRedPacketPopup: true,
      activeRedPacket: this.data.floatingRedPacket
    })
  },

  /**
   * 领取红包 - Requirements 14.4, 14.5
   */
  async claimRedPacket() {
    console.log('[LiveRoom] claimRedPacket 被调用')
    const { activeRedPacket, floatingRedPacketCountdown } = this.data

    console.log('[LiveRoom] activeRedPacket:', activeRedPacket)
    console.log('[LiveRoom] floatingRedPacketCountdown:', floatingRedPacketCountdown)

    // 检查倒计时是否结束
    if (floatingRedPacketCountdown > 0) {
      wx.showToast({
        title: `还有${floatingRedPacketCountdown}秒开抢`,
        icon: 'none'
      })
      return
    }

    if (!activeRedPacket) {
      wx.showToast({ title: '红包不存在', icon: 'none' })
      return
    }

    // 防止重复点击 - 使用超时自动重置
    if (this._claimingRedPacket) {
      console.log('[LiveRoom] 正在领取中，防止重复点击')
      return
    }
    this._claimingRedPacket = true

    // 设置超时自动重置（10秒）
    const claimTimeout = setTimeout(() => {
      console.log('[LiveRoom] 红包领取超时，重置状态')
      this._claimingRedPacket = false
      wx.showToast({ title: '网络超时，请重试', icon: 'none' })
    }, 10000)

    console.log('[LiveRoom] 开始领取红包:', activeRedPacket.id || activeRedPacket.red_packet_id)

    try {
      const result = await liveService.claimRedPacket(
        this.data.roomId,
        activeRedPacket.id || activeRedPacket.red_packet_id
      )

      clearTimeout(claimTimeout)
      console.log('[LiveRoom] 红包领取结果:', result)

      // 显示领取结果 - Requirements 14.5
      this.setData({
        redPacketResult: {
          success: true,
          amount: result.amount || (result.data && result.data.amount) || 0,
          message: result.message || '恭喜领取成功！'
        }
      })

      // 领取成功后清除悬浮红包
      this.clearFloatingRedPacketTimer()
      this.setData({ floatingRedPacket: null })

      // 显示系统消息
      this.handleSystemMessage({
        content: `🎉 恭喜领取红包 ¥${result.amount || 0}`
      })

    } catch (e) {
      clearTimeout(claimTimeout)
      console.error('[LiveRoom] 红包领取失败:', e)
      // 红包已被抢完 - Requirements 14.6
      this.setData({
        redPacketResult: {
          success: false,
          amount: 0,
          message: e.message || '红包已被抢完'
        }
      })
    } finally {
      clearTimeout(claimTimeout)
      this._claimingRedPacket = false
    }
  },

  /**
   * 关闭红包弹窗
   * 注意：关闭弹窗不清除悬浮红包，只有领取成功后才清除
   */
  closeRedPacketPopup() {
    this.setData({
      showRedPacketPopup: false,
      activeRedPacket: null,
      redPacketResult: null
      // 不清除 floatingRedPacket，让用户可以再次点击
    })
  },

  /**
   * 处理公告消息 - Requirement 7
   */
  handleAnnouncement(msg) {
    console.log('[LiveRoom] 收到公告消息:', msg)
    const announcement = {
      id: Date.now() + Math.random(),
      type: 'announcement',
      content: msg.content || msg.message,
      color: msg.color || '#ff0000',
      timestamp: Date.now()
    }

    const danmakuList = [...this.data.danmakuList, announcement]
    if (danmakuList.length > 100) {
      danmakuList.shift()
    }

    this.setData({ danmakuList })
    this.scrollToBottom()

    // 如果有跑马灯配置,也更新跑马灯内容
    if (msg.show_in_marquee !== false) {
      this.setData({
        marqueeEnabled: true,
        marqueeContent: msg.content || msg.message,
        marqueeColor: msg.color || '#ffffff'
      })
    }
  },

  /**
   * 处理机器人消息 - Requirement 8
   */
  handleRobotMessage(msg) {
    console.log('[LiveRoom] 收到机器人消息:', msg)
    // 机器人消息显示为普通弹幕,不做区分
    const danmaku = {
      id: msg.id || Date.now() + Math.random(),
      userId: msg.user_id || 'robot_' + Date.now(),
      nickname: msg.nickname || msg.user_name || '用户',
      avatar: normalizeAvatar(msg.avatar, msg.user_avatar),
      content: msg.content || msg.message,
      isAnchor: false,
      is_anchor: false,
      timestamp: msg.timestamp || Date.now()
    }

    const danmakuList = [...this.data.danmakuList, danmaku]
    if (danmakuList.length > 100) {
      danmakuList.shift()
    }

    this.setDataOptimized({ danmakuList })
    this.scrollToBottom()
  },

  // ==================== 观看奖励与签到 - Requirements 16.1-16.5 ====================

  /**
   * 启动观看时长计时 - Requirements 16.2
   */
  startWatchTimer() {
    this.clearWatchTimer()

    this.watchTimer = setInterval(() => {
      const watchDuration = this.data.watchDuration + 1
      const watchRewardAvailable = watchDuration >= this.data.watchRewardThreshold

      this.setData({
        watchDuration,
        watchRewardAvailable
      })
    }, 1000)
  },

  /**
   * 清除观看时长计时器
   */
  clearWatchTimer() {
    if (this.watchTimer) {
      clearInterval(this.watchTimer)
      this.watchTimer = null
    }
  },

  /**
   * 领取观看奖励 - Requirements 16.3
   */
  async claimWatchReward() {
    if (!this.data.watchRewardAvailable) {
      const remaining = this.data.watchRewardThreshold - this.data.watchDuration
      wx.showToast({
        title: `还需观看${remaining}秒`,
        icon: 'none'
      })
      return
    }

    try {
      const result = await liveService.claimWatchReward(
        this.data.roomId,
        this.data.activeWatchRewardId,
        this.data.watchDuration
      )

      wx.showToast({
        title: result.message || '领取成功！',
        icon: 'success'
      })

      // 重置观看时长
      this.setData({
        watchDuration: 0,
        watchRewardAvailable: false
      })

      // 显示系统消息
      this.handleSystemMessage({
        content: `🎁 领取观看奖励成功！`
      })

    } catch (e) {
      wx.showToast({ title: e.message || '领取失败', icon: 'none' })
    }
  },

  /**
   * 签到 - Requirements 16.4, 16.5
   */
  async onSignIn() {
    if (this.data.hasSignedIn) {
      wx.showToast({ title: '今日已签到', icon: 'none' })
      return
    }

    try {
      const result = await liveService.signIn(this.data.roomId)

      this.setData({ hasSignedIn: true })

      wx.showToast({
        title: result.message || '签到成功！',
        icon: 'success'
      })

      // 显示系统消息
      this.handleSystemMessage({
        content: `✅ 签到成功！${result.reward ? '获得' + result.reward : ''}`
      })

    } catch (e) {
      wx.showToast({ title: e.message || '签到失败', icon: 'none' })
    }
  },

  // ==================== 其他功能 ====================

  /**
   * 处理直播结束
   */
  handleRoomEnd() {
    const roomInfo = this.data.roomInfo
    this.setData({
      isPlaying: false,
      isLiveEnded: true,
      hasPlayback: (roomInfo && roomInfo.enable_playback) || false
    })

    // 关闭WebSocket
    if (this.ws) {
      this.ws.close()
    }
  },

  /**
   * 重试加载
   */
  onRetry() {
    this.retryCount = 0
    this.setData({ loading: true, error: null, videoError: null })
    this.initRoom()
  },

  /**
   * 观看回放
   */
  goToPlayback() {
    wx.redirectTo({
      url: `/packageLive/pages/playback/index?id=${this.data.roomId}`
    })
  },

  /**
   * 返回列表
   */
  goBack() {
    wx.navigateBack({
      fail: () => {
        wx.redirectTo({ url: '/packageLive/pages/list/index' })
      }
    })
  }
})
