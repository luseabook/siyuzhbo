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
const authService = require('../../services/auth')

describe('home page review mode live hiding', () => {
  let pageOptions
  let originalPage
  let originalGetApp
  let originalNavigateTo
  let originalShowToast
  let requireLoginSpy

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
    requireLoginSpy = vi.spyOn(authService, 'requireLogin')
    requireLoginSpy.mockReturnValue(true)

    delete require.cache[require.resolve('../../pages/index/index.js')]
    require('../../pages/index/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    global.getApp = originalGetApp
    global.wx.navigateTo = originalNavigateTo
    global.wx.showToast = originalShowToast
    requireLoginSpy.mockRestore()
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

  it('filters DIY video components in review mode', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    const ctx = {
      convertComponentConfig: pageOptions.convertComponentConfig
    }

    const components = pageOptions.processComponents.call(ctx, [
      { id: 'banner-1', type: 'banner', props: { list: [] } },
      { id: 'video-1', type: 'video', props: { src: 'https://cdn.example.com/demo.mp4' } }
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

  it('requires login before loading homepage data and preserves share query in redirect', () => {
    requireLoginSpy.mockReturnValue(false)

    const ctx = {
      _setDataOptimizer: null,
      handleShareParams: pageOptions.handleShareParams,
      loadDiyConfig: vi.fn(),
      waitForFeatureSwitchAndUpdate: vi.fn(),
      setDataOptimized: vi.fn()
    }

    pageOptions.onLoad.call(ctx, { spread_id: 'sp-1', scene: 'qr code' })

    expect(requireLoginSpy).toHaveBeenCalledWith('/pages/index/index?spread_id=sp-1&scene=qr%20code')
    expect(ctx.loadDiyConfig).not.toHaveBeenCalled()
    expect(ctx.waitForFeatureSwitchAndUpdate).not.toHaveBeenCalled()
  })

  it('loads homepage data on show after a required-login redirect succeeds', () => {
    const isLoggedInSpy = vi.spyOn(authService, 'isLoggedIn').mockReturnValue(true)
    const isTokenValidSpy = vi.spyOn(authService, 'isTokenValid').mockReturnValue(true)

    const ctx = {
      data: {
        diyConfig: null,
        loading: false
      },
      getTabBar: vi.fn(() => null),
      updateFeatureSwitchState: vi.fn(),
      loadDiyConfig: vi.fn(),
      waitForFeatureSwitchAndUpdate: vi.fn()
    }

    try {
      pageOptions.onShow.call(ctx)

      expect(ctx.loadDiyConfig).toHaveBeenCalled()
      expect(ctx.waitForFeatureSwitchAndUpdate).toHaveBeenCalled()
    } finally {
      isLoggedInSpy.mockRestore()
      isTokenValidSpy.mockRestore()
    }
  })

  it('converts live-entry layout for the mini program renderer', () => {
    const config = pageOptions.convertComponentConfig('live-entry', {
      layout: 'list',
      source: 'all',
      limit: 3
    })

    expect(config.layout).toBe('list')
    expect(config.style).toBe('list')
    expect(config.source).toBe('all')
    expect(config.limit).toBe(3)
  })

  it('binds live component more taps and hides the global live button when DIY live exists', () => {
    const { readFileSync } = require('fs')
    const { resolve } = require('path')
    const wxml = readFileSync(resolve(process.cwd(), 'pages/index/index.wxml'), 'utf-8')

    expect(wxml).toContain('bind:moretap="goToLive"')
    expect(wxml).toContain('bind:roomtap="onLiveEntryTap"')
    expect(wxml).not.toContain('bind:tap="onLiveEntryTap"')
    expect(wxml).toContain('wx:if="{{!loading && enableLive && !hasLiveComponent}}"')
  })
})
