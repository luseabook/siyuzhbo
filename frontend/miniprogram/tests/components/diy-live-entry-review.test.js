import { readFileSync } from 'fs'
import { resolve } from 'path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mockLiveService = {
  getLiveRooms: vi.fn()
}

vi.mock('../../services/live', () => mockLiveService)

const { featureSwitchStore } = require('../../store/featureSwitch')

describe('diy live entry review safety', () => {
  let componentOptions
  let originalComponent

  beforeEach(() => {
    componentOptions = null
    originalComponent = global.Component
    global.Component = (options) => {
      componentOptions = options
    }

    featureSwitchStore.config = null
    featureSwitchStore.loading = false
    featureSwitchStore.loaded = false
    mockLiveService.getLiveRooms.mockReset()

    delete require.cache[require.resolve('../../components/diy/diy-live-entry/diy-live-entry.js')]
    require('../../components/diy/diy-live-entry/diy-live-entry.js')
  })

  afterEach(() => {
    global.Component = originalComponent
  })

  it('does not request live rooms while review mode hides live', async () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    const ctx = {
      data: {
        config: {
          limit: 2
        }
      },
      loadRooms: componentOptions.methods.loadRooms,
      setData(payload) {
        this.data = { ...this.data, ...payload }
      }
    }

    await componentOptions.methods.loadRooms.call(ctx)

    expect(mockLiveService.getLiveRooms).not.toHaveBeenCalled()
    expect(ctx.data.rooms).toEqual([])
    expect(ctx.data.loading).toBe(false)
    expect(ctx.data.hidden).toBe(true)
  })

  it('does not render live entry markup while hidden', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-live-entry/diy-live-entry.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('<view class="diy-live-entry" wx:if="{{!hidden}}"')
  })
})
