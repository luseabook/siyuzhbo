import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const { featureSwitchStore } = require('../../store/featureSwitch')
const { checkPageAccess } = require('../../utils/featureGuard')
const request = require('../../services/request')

describe('feature switch runtime review safety', () => {
  let consoleErrorSpy

  beforeEach(() => {
    featureSwitchStore.config = null
    featureSwitchStore.loading = false
    featureSwitchStore.loaded = false
    consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
  })

  afterEach(() => {
    consoleErrorSpy.mockRestore()
    vi.restoreAllMocks()
  })

  it('fails closed for live while feature switch config is still loading', () => {
    expect(featureSwitchStore.isEnabled('live')).toBe(false)
    expect(featureSwitchStore.enableLive).toBe(false)
  })

  it('blocks live pages before feature switch config has loaded', () => {
    const result = checkPageAccess('/packageLive/pages/room/index?id=room-1')

    expect(result.allowed).toBe(false)
    expect(result.message).toBe('该功能暂未开放')
  })

  it('hides live in review mode even if the backend flag is enabled', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    expect(featureSwitchStore.isEnabled('live')).toBe(false)
    expect(featureSwitchStore.enableLive).toBe(false)
  })

  it('hides standalone video playback surfaces in review mode', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    expect(featureSwitchStore.isEnabled('video')).toBe(false)
  })

  it('keeps live and video disabled when feature switch loading fails', async () => {
    vi.spyOn(request, 'get').mockRejectedValueOnce(new Error('network down'))

    await featureSwitchStore.load()

    expect(featureSwitchStore.enableLive).toBe(false)
    expect(featureSwitchStore.isEnabled('live')).toBe(false)
    expect(featureSwitchStore.enableVideo).toBe(false)
    expect(featureSwitchStore.isEnabled('video')).toBe(false)
  })
})
