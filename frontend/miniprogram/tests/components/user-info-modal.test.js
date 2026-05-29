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

  it('renders an explicit action for using the WeChat nickname', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/business/user-info-modal/index.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('使用微信昵称')
    expect(wxml).toContain('bindtap="onUseWechatProfile"')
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

  it('fills nickname from getUserProfile when the helper action is used', async () => {
    expect(componentOptions).toBeTruthy()
    expect(componentOptions.methods).toBeTruthy()
    expect(typeof componentOptions.methods.onUseWechatProfile).toBe('function')

    global.wx.getUserProfile = ({ success }) => {
      success({
        userInfo: {
          nickName: '罗伯特',
          avatarUrl: 'https://example.com/avatar.png',
        },
      })
    }

    const ctx = {
      data: {
        nickname: '',
        avatar: '',
        tempAvatarFile: '',
      },
      isDefaultNickname: componentOptions.methods.isDefaultNickname,
      setData(payload) {
        this.data = {
          ...this.data,
          ...payload,
        }
      },
    }

    await componentOptions.methods.onUseWechatProfile.call(ctx)

    expect(ctx.data.nickname).toBe('罗伯特')
    expect(ctx.data.avatar).toBe('https://example.com/avatar.png')
  })

  it('ignores anonymous WeChat nicknames returned by the platform', async () => {
    global.wx.getUserProfile = ({ success }) => {
      success({
        userInfo: {
          nickName: '微信用户',
          avatarUrl: 'https://example.com/anonymous.png',
        },
      })
    }
    global.wx.showToast = vi.fn()

    const ctx = {
      data: {
        nickname: '',
        avatar: '',
        tempAvatarFile: '',
      },
      isDefaultNickname: componentOptions.methods.isDefaultNickname,
      setData(payload) {
        this.data = {
          ...this.data,
          ...payload,
        }
      },
    }

    await componentOptions.methods.onUseWechatProfile.call(ctx)

    expect(ctx.data.nickname).toBe('')
  })

  it('uploads a chosen temporary avatar before saving user info', async () => {
    const userService = require('../../services/user')
    const uploadAvatar = vi.spyOn(userService, 'uploadAvatar').mockResolvedValue({
      url: 'https://saas.hezechenxiu.cn/uploads/images/avatar/avatar-1.png'
    })
    const updateUserInfo = vi.spyOn(userService, 'updateUserInfo').mockResolvedValue({
      nickname: '罗伯特',
      avatar: 'https://saas.hezechenxiu.cn/uploads/images/avatar/avatar-1.png'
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
      avatar: 'https://saas.hezechenxiu.cn/uploads/images/avatar/avatar-1.png'
    })
    expect(events.some(event => event.name === 'complete')).toBe(true)
  })
})
