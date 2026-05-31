import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'fs'
import { resolve } from 'path'

const mockAuthService = {
  isLoggedIn: vi.fn(() => false),
  isTokenValid: vi.fn(() => false),
  wxLogin: vi.fn(async () => ({
    token: 'token',
    user: { id: 'user-1', nickname: 'WechatUser' },
  })),
  wxPhoneLogin: vi.fn(async () => ({
    token: 'token',
    user: { id: 'user-1', nickname: 'WechatUser', phone: '18053376318' },
  })),
  saveLoginState: vi.fn(),
  getLoginRedirect: vi.fn(() => null),
  markPendingUserInfoPrompt: vi.fn(),
}

vi.mock('../../services/auth', () => mockAuthService)
vi.mock('../../services/user', () => ({
  updateUserInfo: vi.fn(async (payload) => payload),
}))
vi.mock('../../store/user', () => ({
  userStore: {
    setToken: vi.fn(),
    setUserInfo: vi.fn(),
  },
}))
vi.mock('../../store/shop', () => ({
  shopStore: {
    loaded: true,
    config: null,
    load: vi.fn(),
  },
}))

describe('mini program review login gating', () => {
  let pageOptions
  let originalPage
  let originalGetCurrentPages
  let originalNavigateBack
  let originalSwitchTab
  let originalShowToast
  let originalGetUserProfile
  let originalSetTimeout

  beforeEach(() => {
    pageOptions = null
    originalPage = global.Page
    originalGetCurrentPages = global.getCurrentPages
    originalNavigateBack = global.wx.navigateBack
    originalSwitchTab = global.wx.switchTab
    originalShowToast = global.wx.showToast
    originalGetUserProfile = global.wx.getUserProfile
    originalSetTimeout = global.setTimeout

    global.Page = (options) => {
      pageOptions = options
    }
    global.wx.navigateBack = vi.fn()
    global.wx.switchTab = vi.fn()
    global.wx.showToast = vi.fn()
    global.wx.getUserProfile = vi.fn()
    global.setTimeout = (callback) => {
      callback()
      return 1
    }

    delete require.cache[require.resolve('../../pages/login/index.js')]
    require('../../pages/login/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.getCurrentPages = originalGetCurrentPages
    global.wx.navigateBack = originalNavigateBack
    global.wx.switchTab = originalSwitchTab
    global.wx.showToast = originalShowToast
    global.wx.getUserProfile = originalGetUserProfile
    global.setTimeout = originalSetTimeout
    vi.clearAllMocks()
  })

  it('keeps the app launch page on the browseable home page', () => {
    const appJson = JSON.parse(readFileSync(resolve(process.cwd(), 'app.json'), 'utf-8'))

    expect(appJson.pages[0]).toBe('pages/index/index')
  })

  it('allows users to leave the login page and browse without authorizing', () => {
    global.getCurrentPages = () => [{ route: 'pages/login/index', options: {} }]

    expect(pageOptions.data.allowSkip).toBe(true)

    pageOptions.skipLogin()

    expect(global.wx.navigateBack).not.toHaveBeenCalled()
    expect(global.wx.switchTab).toHaveBeenCalledWith({ url: '/pages/index/index' })
    expect(global.wx.showToast).not.toHaveBeenCalledWith({
      title: '请先登录',
      icon: 'none',
    })
  })

  it('does not request avatar or nickname during login', async () => {
    const ctx = {
      data: { loading: false, agreed: true },
      setData(payload) {
        this.data = {
          ...this.data,
          ...payload,
        }
      },
      saveLoginState: vi.fn(),
      handleLoginSuccess: vi.fn(),
      checkAgreement: pageOptions.checkAgreement,
    }

    await pageOptions.wxLogin.call(ctx)

    expect(global.wx.getUserProfile).not.toHaveBeenCalled()
    expect(ctx.data.showUserInfoModal).not.toBe(true)
    expect(ctx.handleLoginSuccess).toHaveBeenCalled()
  })

  it('only exposes getPhoneNumber after the privacy agreement is selected', () => {
    const wxml = readFileSync(resolve(process.cwd(), 'pages/login/index.wxml'), 'utf-8')

    expect(wxml).toMatch(/wx:if="\{\{agreed\}\}"[\s\S]*open-type="getPhoneNumber"/)
    expect(wxml).toMatch(/wx:else[\s\S]*bindtap="checkAgreement"/)
  })

})
