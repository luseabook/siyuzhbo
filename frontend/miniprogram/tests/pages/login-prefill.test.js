import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mockAuthService = {
  isLoggedIn: vi.fn(() => false),
  isTokenValid: vi.fn(() => false),
  shouldShowUserInfoModal: vi.fn(() => true),
}

const mockUserService = {
  updateUserInfo: vi.fn(async (payload) => payload),
}

vi.mock('../../services/auth', () => mockAuthService)
vi.mock('../../services/user', () => mockUserService)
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

describe('login page user info prefill', () => {
  let pageOptions
  let originalPage
  let originalGetCurrentPages
  let originalNavigateBack
  let originalSwitchTab
  let originalShowToast

  beforeEach(() => {
    pageOptions = null
    originalPage = global.Page
    originalGetCurrentPages = global.getCurrentPages
    originalNavigateBack = global.wx.navigateBack
    originalSwitchTab = global.wx.switchTab
    originalShowToast = global.wx.showToast
    global.Page = (options) => {
      pageOptions = options
    }
    global.wx.navigateBack = vi.fn()
    global.wx.switchTab = vi.fn()
    global.wx.showToast = vi.fn()

    delete require.cache[require.resolve('../../pages/login/index.js')]
    require('../../pages/login/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.getCurrentPages = originalGetCurrentPages
    global.wx.navigateBack = originalNavigateBack
    global.wx.switchTab = originalSwitchTab
    global.wx.showToast = originalShowToast
    vi.clearAllMocks()
  })

  it('merges captured WeChat nickname and avatar before showing the completion modal', () => {
    expect(pageOptions).toBeTruthy()
    expect(typeof pageOptions.checkAndShowUserInfoModal).toBe('function')

    const ctx = {
      data: {
        pendingWechatProfile: {
          nickname: '罗伯特',
          avatar: 'https://example.com/avatar.png',
        },
      },
      setData(payload) {
        this.data = {
          ...this.data,
          ...payload,
        }
      },
      handleLoginSuccess: vi.fn(),
      isDefaultNickname: pageOptions.isDefaultNickname,
      mergePendingWechatProfile: pageOptions.mergePendingWechatProfile,
    }

    pageOptions.checkAndShowUserInfoModal.call(ctx, {
      nickname: 'WechatUser',
      avatar: '',
      phone: '',
    })

    expect(ctx.data.showUserInfoModal).toBe(true)
    expect(ctx.data.pendingUserInfo.nickname).toBe('罗伯特')
    expect(ctx.data.pendingUserInfo.avatar).toBe('https://example.com/avatar.png')
  })

  it('skips the modal and persists WeChat profile when the merged user info is already complete', async () => {
    mockAuthService.shouldShowUserInfoModal.mockReturnValueOnce(false)

    const ctx = {
      data: {
        pendingWechatProfile: {
          nickname: '罗伯特',
          avatar: 'https://example.com/avatar.png',
        },
      },
      setData(payload) {
        this.data = {
          ...this.data,
          ...payload,
        }
      },
      handleLoginSuccess: vi.fn(),
      isDefaultNickname: pageOptions.isDefaultNickname,
      mergePendingWechatProfile: pageOptions.mergePendingWechatProfile,
      persistAutoFilledUserInfo: pageOptions.persistAutoFilledUserInfo,
      syncResolvedUserInfo: pageOptions.syncResolvedUserInfo,
    }

    await pageOptions.checkAndShowUserInfoModal.call(ctx, {
      nickname: 'WechatUser',
      avatar: '',
      phone: '18053376318',
      id: 'user-1',
    })

    expect(ctx.handleLoginSuccess).toHaveBeenCalled()
    expect(ctx.data.showUserInfoModal).not.toBe(true)
  })

  it('returns merged WeChat profile data for the post-login flow', async () => {
    const result = await pageOptions.persistAutoFilledUserInfo(
      {
        nickname: 'WechatUser',
        avatar: '',
        phone: '18053376318',
        id: 'user-1',
      },
      {
        nickname: '罗伯特',
        avatar: 'https://example.com/avatar.png',
        phone: '18053376318',
        id: 'user-1',
      }
    )

    expect(result.nickname).toBe('罗伯特')
    expect(result.avatar).toBe('https://example.com/avatar.png')
  })

  it('does not replace the user profile with an anonymous WeChat nickname', () => {
    const ctx = {
      data: {
        pendingWechatProfile: {
          nickname: '微信用户',
          avatar: 'https://example.com/anonymous.png',
        },
      },
      isDefaultNickname: pageOptions.isDefaultNickname,
    }

    const merged = pageOptions.mergePendingWechatProfile.call(ctx, {
      nickname: 'WechatUser',
      avatar: '',
      phone: '18053376318',
    })

    expect(merged.nickname).toBe('WechatUser')
  })

  it('does not allow users to skip the required login flow', () => {
    global.getCurrentPages = () => [{ route: 'pages/login/index', options: {} }]

    expect(pageOptions.data.allowSkip).toBe(false)

    pageOptions.skipLogin()

    expect(global.wx.navigateBack).not.toHaveBeenCalled()
    expect(global.wx.switchTab).not.toHaveBeenCalled()
    expect(global.wx.showToast).toHaveBeenCalledWith({
      title: '请先登录',
      icon: 'none'
    })
  })

  it('hides the skip-login link in markup by default', () => {
    const { readFileSync } = require('fs')
    const { resolve } = require('path')
    const wxml = readFileSync(resolve(process.cwd(), 'pages/login/index.wxml'), 'utf-8')

    expect(wxml).toContain('class="skip-login"')
    expect(wxml).toContain('wx:if="{{allowSkip}}"')
  })
})
