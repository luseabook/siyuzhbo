import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('../../services/request', () => ({
  get: vi.fn()
}))

vi.mock('../../store/shop', () => ({
  shopStore: {
    config: {
      shop_name: '测试商城'
    }
  }
}))

vi.mock('../../utils/performance', () => ({
  createSetDataOptimizer: vi.fn(() => ({
    set: vi.fn(),
    destroy: vi.fn()
  })),
  preloadManager: {
    delete: vi.fn(),
    set: vi.fn()
  },
  navigateToWithPreload: vi.fn(),
  performanceMonitor: {
    mark: vi.fn(),
    measure: vi.fn(() => 0)
  }
}))

const { featureSwitchStore } = require('../../store/featureSwitch')
const { shopStore } = require('../../store/shop')

describe('home page review mode live hiding', () => {
  let pageOptions
  let originalPage
  let originalGetApp
  let originalNavigateTo
  let originalShowToast

  beforeEach(() => {
    pageOptions = null
    originalPage = global.Page
    originalGetApp = global.getApp
    originalNavigateTo = global.wx.navigateTo
    originalShowToast = global.wx.showToast

    global.Page = (options) => {
      pageOptions = options
    }
    global.wx.navigateTo = vi.fn()
    global.wx.showToast = vi.fn()
    global.getApp = () => ({
      globalData: {
        isLoggedIn: false,
        promoterId: ''
      },
      isFeatureEnabled: (feature) => featureSwitchStore.isEnabled(feature)
    })

    featureSwitchStore.config = null
    featureSwitchStore.loading = false
    featureSwitchStore.loaded = false

    delete require.cache[require.resolve('../../pages/index/index.js')]
    require('../../pages/index/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.getApp = originalGetApp
    global.wx.navigateTo = originalNavigateTo
    global.wx.showToast = originalShowToast
  })

  it('filters both live-entry and liveEntry DIY components in review mode', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    const ctx = {
      convertComponentConfig: pageOptions.convertComponentConfig
    }

    const components = pageOptions.processComponents.call(ctx, [
      { id: 'banner-1', type: 'banner', props: { list: [] } },
      { id: 'live-1', type: 'live-entry', props: {} },
      { id: 'live-2', type: 'liveEntry', props: {} }
    ])

    expect(components.map(item => item.type)).toEqual(['banner'])
  })

  it('blocks live room navigation from hidden live-entry data in review mode', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    pageOptions.onLiveEntryTap.call(
      { goToLive: vi.fn() },
      { detail: { item: { id: 'room-1' } } }
    )

    expect(global.wx.navigateTo).not.toHaveBeenCalled()
    expect(global.wx.showToast).not.toHaveBeenCalled()
  })

  it('blocks generic DIY links that point into packageLive in review mode', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    pageOptions.handleNavigation.call({}, '/packageLive/pages/list/index')

    expect(global.wx.navigateTo).not.toHaveBeenCalled()
    expect(global.wx.showToast).not.toHaveBeenCalled()
  })

  it('blocks generic DIY links into packageLive even without a leading slash', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    pageOptions.handleNavigation.call({}, 'packageLive/pages/list/index')

    expect(global.wx.navigateTo).not.toHaveBeenCalled()
    expect(global.wx.showToast).not.toHaveBeenCalled()
  })

  it('uses a neutral share title when live is hidden and shop name is missing', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    const originalConfig = shopStore.config
    shopStore.config = null

    try {
      const shareConfig = pageOptions.onShareAppMessage.call({
        data: {
          diyConfig: {}
        }
      })

      expect(shareConfig.title).toBe('欢迎来到商城')
      expect(shareConfig.title).not.toContain('直播')
    } finally {
      shopStore.config = originalConfig
    }
  })
})
