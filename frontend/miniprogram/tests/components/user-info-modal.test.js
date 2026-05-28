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
})
