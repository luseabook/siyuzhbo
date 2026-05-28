import { readFileSync } from 'fs'
import { resolve } from 'path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mockLiveService = {
  getRoomDetail: vi.fn(),
  getRoomProducts: vi.fn(),
  enterRoom: vi.fn(),
  checkUserStatus: vi.fn(),
}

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
  guardPage: vi.fn(() => true),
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

    delete require.cache[require.resolve('../../packageLive/pages/room/index.js')]
    require('../../packageLive/pages/room/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.wx.setNavigationBarTitle = originalSetNavigationBarTitle
    vi.clearAllMocks()
  })

  it('renders video playback for live streaming pages', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'packageLive/pages/room/index.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('<video')
    expect(wxml).toContain('bindplay="onVideoPlay"')
    expect(wxml).toContain('bindwaiting="onVideoWaiting"')
    expect(wxml).toContain('binderror="onVideoError"')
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
})
