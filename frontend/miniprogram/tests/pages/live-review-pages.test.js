import { readFileSync } from 'fs'
import { resolve } from 'path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mockLiveService = {
  getPlaybackDetail: vi.fn(),
  getRoomProducts: vi.fn()
}

vi.mock('../../services/live', () => mockLiveService)
vi.mock('../../store/user', () => ({
  userStore: {}
}))

const { featureSwitchStore } = require('../../store/featureSwitch')

describe('live package review-mode page safety', () => {
  it.each([
    'packageLive/pages/room/index.wxml',
    'packageLive/pages/playback/index.wxml',
    'packageLive/pages/list/index.wxml',
    'packageLive/pages/playback-list/index.wxml'
  ])('%s renders live-related content only when featureEnabled is true', (filePath) => {
    const wxml = readFileSync(resolve(process.cwd(), filePath), 'utf-8')

    expect(wxml).toContain('<block wx:if="{{featureEnabled}}"')
    expect(wxml).not.toContain('该功能暂未开放')
  })

  it.each([
    '../../packageLive/pages/room/index.js',
    '../../packageLive/pages/playback/index.js',
    '../../packageLive/pages/list/index.js',
    '../../packageLive/pages/playback-list/index.js'
  ])('%s keeps live UI hidden before the feature guard passes', (modulePath) => {
    const originalPage = global.Page
    let pageOptions

    try {
      global.Page = (options) => {
        pageOptions = options
      }
      delete require.cache[require.resolve(modulePath)]
      require(modulePath)

      expect(pageOptions.data.featureEnabled).toBe(false)
    } finally {
      global.Page = originalPage
    }
  })

  it.each([
    'packageLive/pages/room/index.json',
    'packageLive/pages/playback/index.json',
    'packageLive/pages/list/index.json',
    'packageLive/pages/playback-list/index.json'
  ])('%s uses a neutral static navigation title', (filePath) => {
    const pageConfig = JSON.parse(readFileSync(resolve(process.cwd(), filePath), 'utf-8'))

    expect(pageConfig.navigationBarTitleText || '').not.toMatch(/直播|回放|弹幕|聊天|视频|播放|观看/)
  })

  describe('playback direct route guard', () => {
    let pageOptions
    let originalPage
    let originalReLaunch

    beforeEach(() => {
      pageOptions = null
      originalPage = global.Page
      originalReLaunch = global.wx.reLaunch
      global.Page = (options) => {
        pageOptions = options
      }
      global.wx.reLaunch = vi.fn()
      featureSwitchStore.setConfig({
        review_mode: true,
        enable_live: true
      })

      delete require.cache[require.resolve('../../packageLive/pages/playback/index.js')]
      require('../../packageLive/pages/playback/index.js')
    })

    afterEach(() => {
      global.Page = originalPage
      global.wx.reLaunch = originalReLaunch
      featureSwitchStore.config = null
      featureSwitchStore.loading = false
      featureSwitchStore.loaded = false
      vi.clearAllMocks()
    })

    it('blocks before playback id validation so review mode stays blank', () => {
      const ctx = {
        data: {},
        initPlayback: vi.fn(),
        setData(payload) {
          this.data = { ...this.data, ...payload }
        }
      }

      pageOptions.onLoad.call(ctx, {})

      expect(global.wx.reLaunch).toHaveBeenCalledWith({ url: '/pages/index/index' })
      expect(ctx.data.featureEnabled).toBe(false)
      expect(ctx.data.loading).toBe(false)
      expect(ctx.data.error).toBeUndefined()
      expect(ctx.initPlayback).not.toHaveBeenCalled()
    })
  })
})
