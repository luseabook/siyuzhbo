import { readFileSync } from 'fs'
import { resolve } from 'path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mockLiveService = {
  getRoomDetail: vi.fn(),
  getRoomProducts: vi.fn(),
  enterRoom: vi.fn(),
  checkUserStatus: vi.fn(),
}
const mockGuardPage = vi.hoisted(() => vi.fn(() => true))

vi.mock('../../services/live', () => mockLiveService)
vi.mock('../../store/featureSwitch', () => ({
  featureSwitchStore: {
    enableLive: true,
    reviewMode: false,
  },
}))
vi.mock('../../store/user', () => ({
  userStore: {},
}))
vi.mock('../../utils/websocket', () => ({
  createLiveWebSocket: vi.fn(),
}))
vi.mock('../../utils/featureGuard', () => ({
  guardPage: mockGuardPage,
}))
vi.mock('../../utils/performance', () => ({
  createSetDataOptimizer: vi.fn(() => ({
    set: vi.fn(),
    destroy: vi.fn(),
  })),
  preloadManager: {
    get: vi.fn(() => null),
  },
  performanceMonitor: {
    mark: vi.fn(),
    measure: vi.fn(() => 0),
  },
}))

describe('live room page player behavior', () => {
  let pageOptions
  let originalPage
  let originalSetNavigationBarTitle

  beforeEach(() => {
    pageOptions = null
    originalPage = global.Page
    originalSetNavigationBarTitle = global.wx.setNavigationBarTitle
    global.Page = (options) => {
      pageOptions = options
    }
    global.wx.setNavigationBarTitle = vi.fn()
    mockGuardPage.mockReturnValue(true)

    delete require.cache[require.resolve('../../packageLive/pages/room/index.js')]
    require('../../packageLive/pages/room/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.wx.setNavigationBarTitle = originalSetNavigationBarTitle
    vi.clearAllMocks()
  })

  it('renders the right player components for live streaming pages', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'packageLive/pages/room/index.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('<video')
    expect(wxml).toContain('wx:if="{{playerType === \'video\'}}"')
    expect(wxml).toContain('bindplay="onVideoPlay"')
    expect(wxml).toContain('bindwaiting="onVideoWaiting"')
    expect(wxml).toContain('binderror="onVideoError"')
    expect(wxml).toContain('<live-player')
    expect(wxml).toContain('wx:elif="{{playerType === \'live-player\'}}"')
    expect(wxml).toContain('bindstatechange="onPlayerStateChange"')
    expect(wxml).toContain('binderror="onPlayerError"')
  })

  it('normalizes live play urls from enter room responses and room details', () => {
    expect(typeof pageOptions.resolveLivePlayInfo).toBe('function')

    const directResult = pageOptions.resolveLivePlayInfo(
      { hls_url: 'https://detail.example.com/live.m3u8' },
      { playUrl: 'https://enter.example.com/live.m3u8', rts_url: 'artc://enter.example.com/live' }
    )
    expect(directResult.playUrl).toBe('https://enter.example.com/live.m3u8')
    expect(directResult.rtsUrl).toBe('artc://enter.example.com/live')

    const nestedResult = pageOptions.resolveLivePlayInfo(
      { play_url: 'https://detail.example.com/live.m3u8' },
      { room: { play_url: 'https://room.example.com/live.m3u8' } }
    )
    expect(nestedResult.playUrl).toBe('https://room.example.com/live.m3u8')

    const compatibilityResult = pageOptions.resolveLivePlayInfo(
      { streamUrl: 'https://detail.example.com/compat.m3u8' },
      null,
      { playUrl: 'https://fallback.example.com/live.m3u8' }
    )
    expect(compatibilityResult.playUrl).toBe('https://detail.example.com/compat.m3u8')
  })

  it('uses video for HLS and live-player for native live protocols', () => {
    expect(typeof pageOptions.resolvePlayerType).toBe('function')

    expect(pageOptions.resolvePlayerType('https://play.example.com/live/room.m3u8')).toBe('video')
    expect(pageOptions.resolvePlayerType('rtmp://play.example.com/live/room')).toBe('live-player')
    expect(pageOptions.resolvePlayerType('https://play.example.com/live/room.flv?auth_key=abc')).toBe('live-player')
  })

  it('blocks review-hidden live rooms before showing the login prompt', () => {
    const originalShowModal = global.wx.showModal
    const originalReLaunch = global.wx.reLaunch
    global.wx.showModal = vi.fn()
    global.wx.reLaunch = vi.fn()

    const ctx = {
      data: {},
      _setDataOptimizer: null,
      initRoom: vi.fn(),
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
    }

    try {
      pageOptions.onLoad.call(ctx, { id: 'room-1' })

      expect(global.wx.reLaunch).toHaveBeenCalledWith({ url: '/pages/index/index' })
      expect(global.wx.showModal).not.toHaveBeenCalled()
      expect(ctx.data.featureEnabled).toBe(false)
      expect(ctx.data.loading).toBe(false)
      expect(ctx.initRoom).not.toHaveBeenCalled()
    } finally {
      global.wx.showModal = originalShowModal
      global.wx.reLaunch = originalReLaunch
    }
  })

  it('does not render live room UI when the feature guard blocks the page', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'packageLive/pages/room/index.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('<block wx:if="{{featureEnabled}}"')
    expect(wxml).toContain('<view wx:elif="{{isVerticalMode}}" class="live-container vertical">')
    expect(wxml).toContain('<view wx:else class="live-container horizontal">')
  })

  it('does not render custom share buttons in the live room controls', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'packageLive/pages/room/index.wxml'),
      'utf-8'
    )

    expect(wxml).not.toContain('open-type="share"')
    expect(wxml).not.toContain('v-share-btn')
    expect(wxml).not.toContain('share-btn')
  })

  it('uses the system close control instead of custom top-right close buttons', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'packageLive/pages/room/index.wxml'),
      'utf-8'
    )

    expect(wxml).not.toContain('class="v-close-btn"')
    expect(wxml).not.toContain('class="close-btn"')
  })

  it('renders vertical comments with a default avatar and larger readable text', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'packageLive/pages/room/index.wxml'),
      'utf-8'
    )
    const wxss = readFileSync(
      resolve(process.cwd(), 'packageLive/pages/room/index.wxss'),
      'utf-8'
    )

    expect(wxml).toContain('class="v-chat-avatar" src="{{item.avatar || \'/assets/images/default-avatar.png\'}}"')
    expect(wxml).not.toContain('wx:if="{{item.avatar}}" class="v-chat-avatar"')
    expect(wxss).toMatch(/\.v-chat-avatar\s*\{[\s\S]*width:\s*60rpx[\s\S]*height:\s*60rpx/)
    expect(wxss).toMatch(/\.v-chat-body\s*\{[\s\S]*padding:\s*16rpx 22rpx/)
    expect(wxss).toMatch(/\.v-chat-nickname\s*\{[\s\S]*font-size:\s*28rpx/)
    expect(wxss).toMatch(/\.v-chat-content\s*\{[\s\S]*font-size:\s*36rpx/)
    expect(wxss).toMatch(/\.v-system-msg\s*\{[\s\S]*font-size:\s*30rpx/)
    expect(wxss).toMatch(/\.v-order-text\s*\{[\s\S]*font-size:\s*30rpx/)
  })

  it('keeps the vertical live comment input from shifting the native player on each keystroke', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'packageLive/pages/room/index.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('data-input-mode="vertical"')
    expect(wxml).toContain('adjust-position="{{false}}"')
    expect(wxml).toContain('wx:if="{{hasInputMessage}}" class="v-send-btn-inline"')
    expect(wxml).not.toContain('value="{{inputMessage}}" \n          bindinput="onInputMessage"')
    expect(wxml).not.toContain('adjust-position="{{true}}"')
  })

  it('caches vertical live comment typing without setData on every character', () => {
    expect(typeof pageOptions.onInputMessage).toBe('function')

    const ctx = {
      data: {
        hasInputMessage: false,
      },
      setData: vi.fn(function setData(payload) {
        this.data = { ...this.data, ...payload }
      }),
    }

    pageOptions.onInputMessage.call(ctx, {
      detail: { value: '你' },
      currentTarget: { dataset: { inputMode: 'vertical' } },
    })
    pageOptions.onInputMessage.call(ctx, {
      detail: { value: '你好' },
      currentTarget: { dataset: { inputMode: 'vertical' } },
    })

    expect(ctx.inputMessageValue).toBe('你好')
    expect(ctx.setData).toHaveBeenCalledTimes(1)
    expect(ctx.setData).toHaveBeenCalledWith({ hasInputMessage: true })
    expect(ctx.data.inputMessage).toBeUndefined()
  })

  it('sends cached vertical live comment text and clears the direct input state', () => {
    expect(typeof pageOptions.sendDanmaku).toBe('function')

    const ctx = {
      data: {
        roomId: 'room-1',
        inputMessage: '',
        hasInputMessage: true,
        inputResetToggle: false,
        isMuted: false,
        canSendMessage: true,
      },
      inputMessageValue: '  你好直播间  ',
      ws: {
        isConnected: true,
        send: vi.fn(),
      },
      checkLogin: vi.fn(() => true),
      startSendCooldown: vi.fn(),
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
    }

    pageOptions.sendDanmaku.call(ctx)

    expect(ctx.ws.send).toHaveBeenCalledWith('danmaku', {
      content: '你好直播间',
      room_id: 'room-1',
    })
    expect(ctx.inputMessageValue).toBe('')
    expect(ctx.data.hasInputMessage).toBe(false)
    expect(ctx.data.inputResetToggle).toBe(true)
    expect(ctx.startSendCooldown).toHaveBeenCalled()
  })

  it('uses the confirm event value when sending from the keyboard action', () => {
    const ctx = {
      data: {
        roomId: 'room-1',
        inputMessage: '',
        hasInputMessage: true,
        inputResetToggle: false,
        isMuted: false,
        canSendMessage: true,
      },
      inputMessageValue: '',
      ws: {
        isConnected: true,
        send: vi.fn(),
      },
      checkLogin: vi.fn(() => true),
      startSendCooldown: vi.fn(),
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
    }

    pageOptions.sendDanmaku.call(ctx, {
      detail: { value: '键盘发送' },
    })

    expect(ctx.ws.send).toHaveBeenCalledWith('danmaku', {
      content: '键盘发送',
      room_id: 'room-1',
    })
  })

  it('normalizes incoming live comment avatars before rendering', () => {
    const ctx = {
      data: { danmakuList: [] },
      setDataOptimized(payload) {
        this.data = { ...this.data, ...payload }
      },
      scrollToBottom: vi.fn(),
    }

    pageOptions.handleDanmaku.call(ctx, {
      id: 'msg-1',
      nickname: '用户',
      content: '字体和头像要统一',
    })

    expect(ctx.data.danmakuList).toEqual([
      expect.objectContaining({
        id: 'msg-1',
        avatar: '/assets/images/default-avatar.png',
      }),
    ])
  })

  it('blocks review-hidden live rooms before validating room id', () => {
    const originalReLaunch = global.wx.reLaunch
    global.wx.reLaunch = vi.fn()

    const ctx = {
      data: {},
      _setDataOptimizer: null,
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
    }

    try {
      pageOptions.onLoad.call(ctx, {})

      expect(global.wx.reLaunch).toHaveBeenCalledWith({ url: '/pages/index/index' })
      expect(ctx.data.error).toBeUndefined()
      expect(ctx.data.featureEnabled).toBe(false)
      expect(ctx.data.loading).toBe(false)
    } finally {
      global.wx.reLaunch = originalReLaunch
    }
  })

  it('starts playback through the selected mini program player context', () => {
    expect(typeof pageOptions.startPlayerPlayback).toBe('function')

    const videoPlay = vi.fn()
    const livePlayerPlay = vi.fn()
    const originalCreateVideoContext = global.wx.createVideoContext
    const originalCreateLivePlayerContext = global.wx.createLivePlayerContext
    global.wx.createVideoContext = vi.fn(() => ({ play: videoPlay }))
    global.wx.createLivePlayerContext = vi.fn(() => ({ play: livePlayerPlay }))

    try {
      pageOptions.startPlayerPlayback.call({ data: { playerType: 'video' } })
      expect(global.wx.createVideoContext).toHaveBeenCalledWith('liveVideo', expect.any(Object))
      expect(videoPlay).toHaveBeenCalled()

      pageOptions.startPlayerPlayback.call({ data: { playerType: 'live-player' } })
      expect(global.wx.createLivePlayerContext).toHaveBeenCalledWith('liveVideo', expect.any(Object))
      expect(livePlayerPlay).toHaveBeenCalled()
    } finally {
      global.wx.createVideoContext = originalCreateVideoContext
      global.wx.createLivePlayerContext = originalCreateLivePlayerContext
    }
  })

  it('queues playback with the resolved url before optimized setData flushes', () => {
    expect(typeof pageOptions.queuePlayerPlayback).toBe('function')
    expect(typeof pageOptions.clearPlayerStartTimer).toBe('function')

    vi.useFakeTimers()
    const startPlayerPlayback = vi.fn()
    const ctx = {
      data: { playUrl: '' },
      playerStartTimer: null,
      clearPlayerStartTimer: pageOptions.clearPlayerStartTimer,
      startPlayerPlayback,
    }

    try {
      pageOptions.queuePlayerPlayback.call(ctx, 'https://play.example.com/live/room.m3u8')
      vi.advanceTimersByTime(300)

      expect(startPlayerPlayback).toHaveBeenCalled()
    } finally {
      vi.useRealTimers()
    }
  })

  it('switches to the ended state when the latest room state is ended', async () => {
    expect(pageOptions).toBeTruthy()
    expect(typeof pageOptions.applyRoomState).toBe('function')

    const ctx = {
      data: {
        roomId: 'room-1',
        featureEnabled: true,
        isMuted: false,
        watchRewardEnabled: false,
      },
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
      setDataOptimized(payload) {
        this.data = { ...this.data, ...payload }
      },
      checkUserStatus: vi.fn().mockResolvedValue({ is_muted: false, is_banned: false }),
      handleBannedUser: vi.fn(),
      startControlsTimer: vi.fn(),
      startWatchTimer: vi.fn(),
      connectWebSocket: vi.fn(),
    }

    pageOptions.applyRoomState.call(
      ctx,
      {
        id: 'room-1',
        name: '测试直播间',
        status: 'ended',
        enable_playback: true,
        playback_url: 'https://example.com/playback.mp4',
        display_mode: 'vertical',
        like_count: 0,
        features: {},
        marquee: {},
      },
      [],
      { is_muted: false, is_banned: false },
      '',
      ''
    )

    expect(ctx.data.isLiveEnded).toBe(true)
    expect(ctx.data.hasPlayback).toBe(true)
    expect(ctx.data.loading).toBe(false)
  })

  it('does not mark an HLS live stream ended until the latest room status confirms it', async () => {
    const liveServiceModule = require('../../services/live')
    const originalGetRoomDetail = liveServiceModule.getRoomDetail
    liveServiceModule.getRoomDetail = mockLiveService.getRoomDetail
    mockLiveService.getRoomDetail.mockResolvedValue({
      id: 'room-1',
      status: 'live',
      play_url: 'https://play.example.com/live/room.m3u8',
    })

    const ctx = {
      data: {
        roomId: 'room-1',
        roomInfo: {
          id: 'room-1',
          status: 'live',
          enable_playback: false,
        },
        isLiveEnded: false,
      },
      resolveLivePlayInfo: pageOptions.resolveLivePlayInfo,
      resolvePlayerType: pageOptions.resolvePlayerType,
      queuePlayerPlayback: vi.fn(),
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
    }

    try {
      await pageOptions.onVideoEnded.call(ctx)

      expect(mockLiveService.getRoomDetail).toHaveBeenCalledWith('room-1')
      expect(ctx.data.isPlaying).toBe(false)
      expect(ctx.data.isLiveEnded).toBe(false)
      expect(ctx.data.playerType).toBe('video')
      expect(ctx.queuePlayerPlayback).toHaveBeenCalledWith('https://play.example.com/live/room.m3u8')
    } finally {
      liveServiceModule.getRoomDetail = originalGetRoomDetail
    }
  })
})
