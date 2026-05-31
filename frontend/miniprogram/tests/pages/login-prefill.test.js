import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'fs'
import { resolve } from 'path'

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

const authService = require('../../services/auth')

describe('login page review-safe authorization', () => {
  let pageOptions
  let originalPage
  let originalGetCurrentPages
  let originalNavigateBack
  let originalSwitchTab
  let originalShowToast
  let originalGetUserProfile
  let originalSetTimeout
  let markPendingUserInfoPromptSpy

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
    vi.spyOn(authService, 'isLoggedIn').mockReturnValue(false)
    vi.spyOn(authService, 'isTokenValid').mockReturnValue(false)
    vi.spyOn(authService, 'wxLogin').mockResolvedValue({
      token: 'token',
      user: { id: 'user-1', nickname: 'WechatUser' },
    })
    vi.spyOn(authService, 'wxPhoneLogin').mockResolvedValue({
      token: 'token',
      user: { id: 'user-1', nickname: 'WechatUser', phone: '18053376318' },
    })
    vi.spyOn(authService, 'getLoginRedirect').mockReturnValue(null)
    markPendingUserInfoPromptSpy = vi
      .spyOn(authService, 'markPendingUserInfoPrompt')
      .mockImplementation(() => {})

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
    vi.restoreAllMocks()
  })

  it('allows users to skip login and browse first', () => {
    global.getCurrentPages = () => [{ route: 'pages/login/index', options: {} }]

    expect(pageOptions.data.allowSkip).toBe(true)

    pageOptions.skipLogin()

    expect(global.wx.switchTab).toHaveBeenCalledWith({ url: '/pages/index/index' })
    expect(global.wx.showToast).not.toHaveBeenCalledWith({
      title: '请先登录',
      icon: 'none',
    })
  })

  it('does not call getUserProfile during WeChat login', async () => {
    const ctx = createLoginContext(pageOptions)

    await pageOptions.wxLogin.call(ctx)

    expect(global.wx.getUserProfile).not.toHaveBeenCalled()
    expect(ctx.handleLoginSuccess).toHaveBeenCalled()
  })

  it('records a pending profile prompt after WeChat login succeeds', async () => {
    const ctx = createLoginContext(pageOptions)

    await pageOptions.wxLogin.call(ctx)

    expect(markPendingUserInfoPromptSpy).toHaveBeenCalledWith({
      id: 'user-1',
      nickname: 'WechatUser',
    })
  })

  it('does not call getUserProfile during phone login', async () => {
    const ctx = createLoginContext(pageOptions)

    await pageOptions.getPhoneNumber.call(ctx, {
      detail: {
        errMsg: 'getPhoneNumber:ok',
        code: 'phone-code',
      },
    })

    expect(global.wx.getUserProfile).not.toHaveBeenCalled()
    expect(ctx.handleLoginSuccess).toHaveBeenCalled()
  })

  it('keeps avatar and nickname collection out of login markup', () => {
    const wxml = readFileSync(resolve(process.cwd(), 'pages/login/index.wxml'), 'utf-8')
    const json = readFileSync(resolve(process.cwd(), 'pages/login/index.json'), 'utf-8')

    expect(wxml).not.toContain('user-info-modal')
    expect(json).not.toContain('user-info-modal')
  })

  it('makes WeChat authorization login the primary action before phone login', () => {
    const wxml = readFileSync(resolve(process.cwd(), 'pages/login/index.wxml'), 'utf-8')
    const wechatLoginIndex = wxml.indexOf('bindtap="wxLogin"')
    const phoneLoginIndex = wxml.indexOf('open-type="getPhoneNumber"')

    expect(wxml).toMatch(/class="login-btn primary"[\s\S]*bindtap="wxLogin"[\s\S]*微信授权登录/)
    expect(wechatLoginIndex).toBeGreaterThanOrEqual(0)
    expect(phoneLoginIndex).toBeGreaterThanOrEqual(0)
    expect(wechatLoginIndex).toBeLessThan(phoneLoginIndex)
  })
})

function createLoginContext(pageOptions) {
  return {
    data: {
      loading: false,
      agreed: true,
    },
    setData(payload) {
      this.data = {
        ...this.data,
        ...payload,
      }
    },
    checkAgreement: pageOptions.checkAgreement,
    saveLoginState: vi.fn(),
    handleLoginSuccess: vi.fn(),
  }
}
