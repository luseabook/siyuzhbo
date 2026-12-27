import { readFileSync } from 'fs'
import { resolve } from 'path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

describe('user-info-modal', () => {
  let componentOptions
  let originalComponent

  beforeEach(() => {
    componentOptions = null
    originalComponent = global.Component
    global.Component = (options) => {
      componentOptions = options
    }

    delete require.cache[require.resolve('../../components/business/user-info-modal/index.js')]
    require('../../components/business/user-info-modal/index.js')
  })

  afterEach(() => {
    global.Component = originalComponent
    vi.restoreAllMocks()
  })

  it('uses only current avatar and nickname filling capabilities', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/business/user-info-modal/index.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('open-type="chooseAvatar"')
    expect(wxml).toContain('type="nickname"')
    expect(wxml).not.toContain('使用微信昵称')
    expect(wxml).not.toContain('bindtap="onUseWechatProfile"')
  })

  it('lets the native WeChat nickname picker write back into the input field', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/business/user-info-modal/index.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('type="nickname"')
    expect(wxml).toContain('model:value="{{nickname}}"')
    expect(wxml).not.toContain('bindinput="onNicknameInput"')
  })

  it('avoids selectors that are invalid in component WXSS', () => {
    const wxss = readFileSync(
      resolve(process.cwd(), 'components/business/user-info-modal/index.wxss'),
      'utf-8'
    )

    const selectors = wxss
      .split('}')
      .map((block) => block.split('{')[0].trim())
      .filter(Boolean)

    const invalidSelectors = selectors.filter((selector) => {
      return selector
        .split(',')
        .map((item) => item.trim())
        .some((item) => {
          const hasTagSelector = /(^|[\s>+~])(view|text|button|image|input)(?=$|[\s.#[:>+~])/.test(item)
          const hasIdSelector = /#[A-Za-z_-][\w-]*/.test(item)
          const hasAttributeSelector = /\[[^\]]+\]/.test(item)

          return hasTagSelector || hasIdSelector || hasAttributeSelector
        })
    })

    expect(invalidSelectors).toEqual([])
  })

  it('does not call getUserProfile from the profile completion component', async () => {
    expect(componentOptions).toBeTruthy()
    expect(componentOptions.methods).toBeTruthy()

    expect(componentOptions.methods.onUseWechatProfile).toBeUndefined()
  })

  it('uploads a chosen temporary avatar before saving user info', async () => {
    const userService = require('../../services/user')
    const uploadAvatar = vi.spyOn(userService, 'uploadAvatar').mockResolvedValue({
      url: 'https://saas.1e1e.cn/uploads/images/avatar/avatar-1.png'
    })
    const updateUserInfo = vi.spyOn(userService, 'updateUserInfo').mockResolvedValue({
      nickname: '罗伯特',
      avatar: 'https://saas.1e1e.cn/uploads/images/avatar/avatar-1.png'
    })

    global.wx.showLoading = vi.fn()
    global.wx.hideLoading = vi.fn()
    global.wx.showToast = vi.fn()
    global.wx.getStorageSync = vi.fn(() => '')

    const events = []
    const ctx = {
      data: {
        nickname: '罗伯特',
        avatar: 'wxfile://tmp/avatar.jpg',
        phone: '18053376318',
        saving: false,
        tempAvatarFile: 'wxfile://tmp/avatar.jpg'
      },
      setData(payload) {
        this.data = {
          ...this.data,
          ...payload,
        }
      },
      triggerEvent(name, detail) {
        events.push({ name, detail })
      },
    }

    await componentOptions.methods.onSave.call(ctx)

    expect(uploadAvatar).toHaveBeenCalledWith('wxfile://tmp/avatar.jpg')
    expect(updateUserInfo).toHaveBeenCalledWith({
      nickname: '罗伯特',
      avatar: 'https://saas.1e1e.cn/uploads/images/avatar/avatar-1.png'
    })
    expect(events.some(event => event.name === 'complete')).toBe(true)
  })

  it('clears placeholder nicknames including 用户 and User6318 in initFormData', () => {
    const ctx = {
      data: {},
      isDefaultNickname: componentOptions.methods.isDefaultNickname,
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
    }

    componentOptions.methods.initFormData.call(ctx, { nickname: '用户', avatar: '', phone: '' })
    expect(ctx.data.nickname).toBe('')

    componentOptions.methods.initFormData.call(ctx, { nickname: 'User6318', avatar: '', phone: '' })
    expect(ctx.data.nickname).toBe('')

    componentOptions.methods.initFormData.call(ctx, { nickname: '小橘猫', avatar: '', phone: '' })
    expect(ctx.data.nickname).toBe('小橘猫')
  })

  it('requires a non-blank nickname when requireNickname is enabled', async () => {
    const userService = require('../../services/user')
    const updateUserInfo = vi.spyOn(userService, 'updateUserInfo').mockResolvedValue({})
    global.wx.showToast = vi.fn()

    const ctx = {
      properties: { requireNickname: true },
      data: {
        nickname: '   ',
        avatar: 'https://example.com/avatar.png',
        phone: '',
        saving: false,
        tempAvatarFile: '',
      },
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
      triggerEvent: vi.fn(),
    }

    await componentOptions.methods.onSave.call(ctx)

    expect(global.wx.showToast).toHaveBeenCalledWith({ title: '请输入昵称', icon: 'none' })
    expect(updateUserInfo).not.toHaveBeenCalled()
    expect(ctx.triggerEvent).not.toHaveBeenCalled()
  })

  it('still saves nickname and hides loading before toast when avatar upload fails', async () => {
    const userService = require('../../services/user')
    vi.spyOn(userService, 'uploadAvatar').mockRejectedValue({ statusCode: 405, message: '上传失败' })
    const updateUserInfo = vi.spyOn(userService, 'updateUserInfo').mockResolvedValue({
      nickname: '罗伯特',
      avatar: '',
    })

    const calls = []
    global.wx.showLoading = vi.fn(() => calls.push('showLoading'))
    global.wx.hideLoading = vi.fn(() => calls.push('hideLoading'))
    global.wx.showToast = vi.fn((opts) => calls.push(`showToast:${opts.title}`))
    global.wx.getStorageSync = vi.fn(() => ({ id: 'u1', nickname: 'WechatUser', avatar: '', phone: '18053376318' }))
    global.wx.setStorageSync = vi.fn()

    const events = []
    const ctx = {
      data: {
        nickname: '罗伯特',
        avatar: 'wxfile://tmp/avatar.jpg',
        remoteAvatar: '',
        phone: '18053376318',
        saving: false,
        tempAvatarFile: 'wxfile://tmp/avatar.jpg',
      },
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
      triggerEvent(name, detail) {
        events.push({ name, detail })
      },
    }

    await componentOptions.methods.onSave.call(ctx)

    expect(updateUserInfo).toHaveBeenCalledWith({ nickname: '罗伯特' })
    expect(events).toContainEqual({
      name: 'complete',
      detail: { nickname: '罗伯特', avatar: '', phone: '18053376318' },
    })

    const toastIdx = calls.indexOf('showToast:昵称已保存，头像上传失败')
    expect(toastIdx).toBeGreaterThan(-1)
    expect(calls[toastIdx - 1]).toBe('hideLoading')
    expect(calls.slice(toastIdx + 1)).not.toContain('hideLoading')
  })

  it('restores previous avatar and aborts save when nickname is blank and upload fails', async () => {
    const userService = require('../../services/user')
    vi.spyOn(userService, 'uploadAvatar').mockRejectedValue({ statusCode: 405, message: '上传失败' })
    const updateUserInfo = vi.spyOn(userService, 'updateUserInfo').mockResolvedValue({})

    const calls = []
    global.wx.showLoading = vi.fn(() => calls.push('showLoading'))
    global.wx.hideLoading = vi.fn(() => calls.push('hideLoading'))
    global.wx.showToast = vi.fn((opts) => calls.push(`showToast:${opts.title}`))

    const ctx = {
      data: {
        nickname: '   ',
        avatar: 'wxfile://tmp/avatar.jpg',
        remoteAvatar: 'https://saas.1e1e.cn/uploads/images/avatar/old.png',
        phone: '',
        saving: false,
        tempAvatarFile: 'wxfile://tmp/avatar.jpg',
      },
      setData(payload) {
        this.data = { ...this.data, ...payload }
      },
      triggerEvent: vi.fn(),
    }

    await componentOptions.methods.onSave.call(ctx)

    expect(updateUserInfo).not.toHaveBeenCalled()
    expect(ctx.triggerEvent).not.toHaveBeenCalled()
    expect(ctx.data.avatar).toBe('https://saas.1e1e.cn/uploads/images/avatar/old.png')
    expect(ctx.data.tempAvatarFile).toBe('')
    expect(ctx.data.saving).toBe(false)

    const toastIdx = calls.indexOf('showToast:头像上传失败，请稍后重试')
    expect(toastIdx).toBeGreaterThan(-1)
    expect(calls[toastIdx - 1]).toBe('hideLoading')
    expect(calls.slice(toastIdx + 1)).not.toContain('hideLoading')
  })
})
