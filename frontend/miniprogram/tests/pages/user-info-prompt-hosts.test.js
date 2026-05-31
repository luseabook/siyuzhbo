import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'fs'
import { resolve } from 'path'

vi.mock('../../services/user', () => ({
  getUserInfo: vi.fn(async () => ({
    id: 'user-1',
    nickname: '微信用户',
    avatar: '',
    phone: '',
  })),
  getOrderCounts: vi.fn(async () => ({
    pending: 0,
    paid: 0,
    shipped: 0,
    pending_review: 0,
    refunding: 0,
  })),
}))

describe('profile completion prompt hosts', () => {
  let pageOptions
  let originalPage
  let originalGetApp

  beforeEach(() => {
    pageOptions = null
    global.resetMockStorage()
    originalPage = global.Page
    originalGetApp = global.getApp

    global.Page = (options) => {
      pageOptions = options
    }
    global.getApp = () => ({
      globalData: {
        isLoggedIn: true,
        userInfo: {
          id: 'user-1',
          nickname: '微信用户',
          avatar: '',
          phone: '',
        },
      },
      isFeatureEnabled: () => true,
    })

    delete require.cache[require.resolve('../../pages/user/index.js')]
    require('../../pages/user/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.getApp = originalGetApp
    vi.clearAllMocks()
  })

  it('mounts the profile completion modal on non-transactional home and user pages', () => {
    const userWxml = readFileSync(resolve(process.cwd(), 'pages/user/index.wxml'), 'utf-8')
    const userJson = readFileSync(resolve(process.cwd(), 'pages/user/index.json'), 'utf-8')
    const homeWxml = readFileSync(resolve(process.cwd(), 'pages/index/index.wxml'), 'utf-8')
    const homeJson = readFileSync(resolve(process.cwd(), 'pages/index/index.json'), 'utf-8')

    expect(userJson).toContain('user-info-modal')
    expect(userWxml).toContain('showUserInfoModal')
    expect(homeJson).toContain('user-info-modal')
    expect(homeWxml).toContain('showUserInfoModal')
  })

  it('shows the user page profile prompt once when login left a pending prompt', () => {
    const ctx = createUserPageContext(pageOptions)
    global.setMockStorage('pending_user_info_prompt', true)

    pageOptions.maybeShowUserInfoModal.call(ctx)

    expect(ctx.data.showUserInfoModal).toBe(true)
    expect(global.getMockStorage('pending_user_info_prompt')).toBeUndefined()
  })

  it('closes the user page profile prompt without changing login state', () => {
    const ctx = createUserPageContext(pageOptions)
    ctx.data.showUserInfoModal = true

    pageOptions.onUserInfoModalClose.call(ctx)

    expect(ctx.data.showUserInfoModal).toBe(false)
    expect(ctx.data.isLoggedIn).toBe(true)
  })
})

function createUserPageContext(pageOptions) {
  return {
    data: {
      isLoggedIn: true,
      userInfo: {
        id: 'user-1',
        nickname: '微信用户',
        avatar: '',
        phone: '',
      },
      showUserInfoModal: false,
    },
    setData(payload) {
      this.data = {
        ...this.data,
        ...payload,
      }
    },
    checkLoginState: pageOptions.checkLoginState,
  }
}
