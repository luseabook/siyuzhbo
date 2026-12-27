import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

describe('profile page avatar upload and save', () => {
  let pageOptions
  let originalPage
  let originalGetApp
  let mockApp

  beforeEach(() => {
    pageOptions = null
    global.resetMockStorage()
    originalPage = global.Page
    originalGetApp = global.getApp
    mockApp = {
      globalData: {
        userInfo: {
          id: 'u1',
          nickname: 'WechatUser',
          avatar: 'https://saas.1e1e.cn/uploads/images/avatar/old.png',
          gender: 0,
        },
      },
    }

    global.Page = (options) => {
      pageOptions = options
    }
    global.getApp = () => mockApp

    delete require.cache[require.resolve('../../packageUser/pages/profile/index.js')]
    require('../../packageUser/pages/profile/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.getApp = originalGetApp
    vi.restoreAllMocks()
  })

  function createProfileCtx(overrides = {}) {
    return {
      data: {
        userInfo: {
          id: 'u1',
          nickname: '罗伯特',
          avatar: 'https://saas.1e1e.cn/uploads/images/avatar/old.png',
          gender: 0,
        },
        avatar: 'https://saas.1e1e.cn/uploads/images/avatar/old.png',
        nickname: '罗伯特',
        gender: 0,
        saving: false,
        hasChanges: true,
        ...(overrides.data || {}),
      },
      validateForm: pageOptions.validateForm,
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
    }
  }

  it('previews temp avatar immediately, replaces with remote URL on success, and hides loading before toast', async () => {
    const userService = require('../../services/user')
    let resolveUpload
    vi.spyOn(userService, 'uploadAvatar').mockImplementation(
      () => new Promise((resolve) => { resolveUpload = resolve })
    )

    const calls = []
    global.wx.showLoading = vi.fn(() => calls.push('showLoading'))
    global.wx.hideLoading = vi.fn(() => calls.push('hideLoading'))
    global.wx.showToast = vi.fn((opts) => calls.push(`showToast:${opts.title}`))

    const ctx = createProfileCtx()
    const uploadPromise = pageOptions.uploadAvatar.call(ctx, 'wxfile://tmp/new.png')

    expect(ctx.data.avatar).toBe('wxfile://tmp/new.png')

    resolveUpload({ url: 'https://saas.1e1e.cn/uploads/images/avatar/new.png' })
    await uploadPromise

    expect(ctx.data.avatar).toBe('https://saas.1e1e.cn/uploads/images/avatar/new.png')
    expect(ctx.data.hasChanges).toBe(true)

    const toastIdx = calls.indexOf('showToast:头像上传成功')
    expect(toastIdx).toBeGreaterThan(-1)
    expect(calls[toastIdx - 1]).toBe('hideLoading')
    expect(calls.slice(toastIdx + 1)).not.toContain('hideLoading')
  })

  it('restores previous avatar on upload failure and hides loading before toast', async () => {
    const userService = require('../../services/user')
    vi.spyOn(userService, 'uploadAvatar').mockRejectedValue({ statusCode: 405 })

    const calls = []
    global.wx.showLoading = vi.fn(() => calls.push('showLoading'))
    global.wx.hideLoading = vi.fn(() => calls.push('hideLoading'))
    global.wx.showToast = vi.fn((opts) => calls.push(`showToast:${opts.title}`))

    const ctx = createProfileCtx()
    await pageOptions.uploadAvatar.call(ctx, 'wxfile://tmp/fail.png')

    expect(ctx.data.avatar).toBe('https://saas.1e1e.cn/uploads/images/avatar/old.png')

    const toastIdx = calls.indexOf('showToast:头像上传失败，请稍后重试')
    expect(toastIdx).toBeGreaterThan(-1)
    expect(calls[toastIdx - 1]).toBe('hideLoading')
    expect(calls.slice(toastIdx + 1)).not.toContain('hideLoading')
  })

  it('syncs storage, app.globalData, and userStore when saving profile', async () => {
    const userService = require('../../services/user')
    const { userStore } = require('../../store/user')
    const setUserInfoSpy = vi.spyOn(userStore, 'setUserInfo')
    vi.spyOn(userService, 'updateUserInfo').mockResolvedValue({
      id: 'u1',
      nickname: '罗伯特',
      avatar: 'https://saas.1e1e.cn/uploads/images/avatar/saved.png',
      gender: 1,
    })

    global.wx.showToast = vi.fn()
    global.wx.navigateBack = vi.fn()

    const ctx = createProfileCtx({
      data: {
        nickname: '罗伯特',
        avatar: 'https://saas.1e1e.cn/uploads/images/avatar/saved.png',
        gender: 1,
      },
    })

    await pageOptions.saveProfile.call(ctx)

    const expected = {
      id: 'u1',
      nickname: '罗伯特',
      avatar: 'https://saas.1e1e.cn/uploads/images/avatar/saved.png',
      gender: 1,
    }
    expect(global.getMockStorage('userInfo')).toEqual(expected)
    expect(mockApp.globalData.userInfo).toEqual(expected)
    expect(setUserInfoSpy).toHaveBeenCalledWith(expected)
    expect(ctx.data.hasChanges).toBe(false)
    expect(ctx.data.saving).toBe(false)
  })
})
