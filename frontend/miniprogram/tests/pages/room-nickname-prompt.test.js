import { readFileSync } from 'fs'
import { resolve } from 'path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mockUserStore = {
  userInfo: null,
  setUserInfo: vi.fn(function setUserInfo(info) {
    this.userInfo = info
  }),
}

vi.mock('../../services/live', () => ({
  getRoomDetail: vi.fn(),
  getRoomProducts: vi.fn(),
  enterRoom: vi.fn(),
  checkUserStatus: vi.fn(),
}))
vi.mock('../../store/featureSwitch', () => ({
  featureSwitchStore: {
    enableLive: true,
    reviewMode: false,
  },
}))
vi.mock('../../store/user', () => ({
  userStore: mockUserStore,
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

describe('live room first-danmaku nickname prompt', () => {
  let pageOptions
  let originalPage
  let originalGetApp
  let mockApp

  beforeEach(() => {
    pageOptions = null
    mockUserStore.userInfo = null
    mockUserStore.setUserInfo.mockClear()
    global.resetMockStorage()

    originalPage = global.Page
    originalGetApp = global.getApp
    mockApp = { globalData: { userInfo: null } }

    global.Page = (options) => {
      pageOptions = options
    }
    global.getApp = () => mockApp

    delete require.cache[require.resolve('../../packageLive/pages/room/index.js')]
    require('../../packageLive/pages/room/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.getApp = originalGetApp
    vi.clearAllMocks()
  })

  function createRoomCtx(overrides = {}) {
    const { data: dataOverrides, ...restOverrides } = overrides
    return {
      inputMessageValue: '你好呀',
      pendingDanmaku: null,
      hasSkippedNicknamePromptInRoom: false,
      ws: {
        isConnected: true,
        send: vi.fn(),
      },
      checkLogin: vi.fn(() => true),
      startSendCooldown: vi.fn(),
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
      ...restOverrides,
      data: {
        roomId: 'room-1',
        inputMessage: '',
        hasInputMessage: true,
        inputResetToggle: false,
        isMuted: false,
        canSendMessage: true,
        showEmojiBar: false,
        showUserInfoModal: false,
        userInfo: null,
        ...(dataOverrides || {}),
      },
    }
  }

  it('registers and mounts user-info-modal inside the feature-guarded live room block', () => {
    const json = JSON.parse(readFileSync(resolve(process.cwd(), 'packageLive/pages/room/index.json'), 'utf-8'))
    const wxml = readFileSync(resolve(process.cwd(), 'packageLive/pages/room/index.wxml'), 'utf-8')

    expect(json.usingComponents['user-info-modal']).toBe('/components/business/user-info-modal/index')
    expect(wxml).toContain('<user-info-modal')
    expect(wxml).toContain('show-phone="{{false}}"')
    expect(wxml).toContain('require-nickname="{{true}}"')

    const guardStart = wxml.indexOf('<block wx:if="{{featureEnabled}}">')
    const modalStart = wxml.indexOf('<user-info-modal')
    const guardEnd = wxml.lastIndexOf('</block>')
    expect(guardStart).toBeGreaterThan(-1)
    expect(modalStart).toBeGreaterThan(guardStart)
    expect(modalStart).toBeLessThan(guardEnd)
  })

  it.each(['WechatUser', '微信用户', '用户', 'User6318', ''])(
    'prompts before sending first danmaku when nickname is %j',
    (nickname) => {
      const userInfo = { id: 'u1', nickname, avatar: '', phone: '' }
      global.setMockStorage('userInfo', userInfo)
      const ctx = createRoomCtx()

      pageOptions.sendDanmaku.call(ctx)

      expect(ctx.data.showUserInfoModal).toBe(true)
      expect(ctx.data.userInfo).toEqual(userInfo)
      expect(ctx.pendingDanmaku).toEqual({ content: '你好呀', isEmoji: false })
      expect(ctx.ws.send).not.toHaveBeenCalled()
    }
  )

  it('persists updated nickname and dispatches pending danmaku on modal complete', () => {
    const { userStore } = require('../../store/user')
    const setUserInfoSpy = vi.spyOn(userStore, 'setUserInfo')
    const initialUser = { id: 'u1', nickname: 'WechatUser', avatar: '', phone: '13800001234' }
    global.setMockStorage('userInfo', initialUser)
    const ctx = createRoomCtx()

    pageOptions.sendDanmaku.call(ctx)
    expect(ctx.ws.send).not.toHaveBeenCalled()

    pageOptions.onUserInfoModalComplete.call(ctx, {
      detail: { nickname: '小橘猫', avatar: 'https://example.com/cat.png', phone: '' },
    })

    const expectedUser = {
      id: 'u1',
      nickname: '小橘猫',
      avatar: 'https://example.com/cat.png',
      phone: '13800001234',
    }
    expect(global.getMockStorage('userInfo')).toEqual(expectedUser)
    expect(setUserInfoSpy).toHaveBeenCalledWith(expectedUser)
    expect(mockApp.globalData.userInfo).toEqual(expectedUser)
    expect(ctx.data.userInfo).toEqual(expectedUser)
    expect(ctx.data.showUserInfoModal).toBe(false)
    expect(ctx.pendingDanmaku).toBeNull()
    expect(ctx.ws.send).toHaveBeenCalledWith('danmaku', {
      content: '你好呀',
      room_id: 'room-1',
    })
    expect(ctx.inputMessageValue).toBe('')
    expect(ctx.data.hasInputMessage).toBe(false)
    expect(ctx.data.inputResetToggle).toBe(true)
    expect(ctx.startSendCooldown).toHaveBeenCalledTimes(1)
  })

  it('dispatches pending danmaku and stops prompting in the same room session on skip', () => {
    global.setMockStorage('userInfo', { id: 'u1', nickname: 'WechatUser', avatar: '', phone: '' })
    const ctx = createRoomCtx()

    pageOptions.sendDanmaku.call(ctx)
    pageOptions.onUserInfoModalSkip.call(ctx)

    expect(ctx.data.showUserInfoModal).toBe(false)
    expect(ctx.hasSkippedNicknamePromptInRoom).toBe(true)
    expect(ctx.pendingDanmaku).toBeNull()
    expect(ctx.ws.send).toHaveBeenCalledTimes(1)
    expect(ctx.ws.send).toHaveBeenCalledWith('danmaku', {
      content: '你好呀',
      room_id: 'room-1',
    })

    ctx.inputMessageValue = '第二条消息'
    pageOptions.sendDanmaku.call(ctx)

    expect(ctx.data.showUserInfoModal).toBe(false)
    expect(ctx.ws.send).toHaveBeenCalledTimes(2)
    expect(ctx.ws.send).toHaveBeenLastCalledWith('danmaku', {
      content: '第二条消息',
      room_id: 'room-1',
    })
  })

  it('closes modal and drops pending danmaku on modal close', () => {
    global.setMockStorage('userInfo', { id: 'u1', nickname: 'WechatUser', avatar: '', phone: '' })
    const ctx = createRoomCtx()

    pageOptions.sendDanmaku.call(ctx)
    pageOptions.onUserInfoModalClose.call(ctx)

    expect(ctx.data.showUserInfoModal).toBe(false)
    expect(ctx.pendingDanmaku).toBeNull()
    expect(ctx.ws.send).not.toHaveBeenCalled()
  })

  it('sends immediately without prompting when user already has a custom nickname', () => {
    global.setMockStorage('userInfo', { id: 'u1', nickname: '小橘猫', avatar: '', phone: '' })
    const ctx = createRoomCtx()

    pageOptions.sendDanmaku.call(ctx)

    expect(ctx.data.showUserInfoModal).toBe(false)
    expect(ctx.ws.send).toHaveBeenCalledWith('danmaku', {
      content: '你好呀',
      room_id: 'room-1',
    })
  })

  it('prompts once on sendEmoji for default-nickname users and sends emoji on complete', () => {
    global.setMockStorage('userInfo', { id: 'u1', nickname: '微信用户123', avatar: '', phone: '' })
    const ctx = createRoomCtx({ data: { showEmojiBar: true } })

    pageOptions.sendEmoji.call(ctx, { currentTarget: { dataset: { emoji: '👍' } } })

    expect(ctx.data.showUserInfoModal).toBe(true)
    expect(ctx.data.showEmojiBar).toBe(false)
    expect(ctx.pendingDanmaku).toEqual({ content: '👍', isEmoji: true })
    expect(ctx.ws.send).not.toHaveBeenCalled()

    pageOptions.onUserInfoModalComplete.call(ctx, {
      detail: { nickname: '可乐', avatar: '', phone: '' },
    })

    expect(ctx.ws.send).toHaveBeenCalledWith('danmaku', {
      content: '👍',
      room_id: 'room-1',
    })
    expect(ctx.startSendCooldown).not.toHaveBeenCalled()
  })
})
