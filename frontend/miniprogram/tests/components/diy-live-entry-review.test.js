import { readFileSync } from 'fs'
import { resolve } from 'path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const { featureSwitchStore } = require('../../store/featureSwitch')
const liveService = require('../../services/live')

describe('diy live entry review safety', () => {
  let componentOptions
  let originalComponent
  let getLiveRoomsSpy

  beforeEach(() => {
    componentOptions = null
    originalComponent = global.Component
    global.Component = (options) => {
      componentOptions = options
    }

    featureSwitchStore.config = null
    featureSwitchStore.loading = false
    featureSwitchStore.loaded = false
    getLiveRoomsSpy = vi.spyOn(liveService, 'getLiveRooms')
    getLiveRoomsSpy.mockReset()

    delete require.cache[require.resolve('../../components/diy/diy-live-entry/diy-live-entry.js')]
    require('../../components/diy/diy-live-entry/diy-live-entry.js')
  })

  afterEach(() => {
    global.Component = originalComponent
    getLiveRoomsSpy.mockRestore()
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

    expect(getLiveRoomsSpy).not.toHaveBeenCalled()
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

  it('uses editor layout and source settings when loading rooms', async () => {
    featureSwitchStore.setConfig({
      review_mode: false,
      enable_live: true
    })
    getLiveRoomsSpy.mockResolvedValue({
      data: [
        { id: 'room-1', name: '直播间1', status: 'live' },
        { id: 'room-2', name: '直播间2', status: 'pending' }
      ]
    })

    const ctx = {
      data: {
        config: {
          layout: 'list',
          source: 'all',
          limit: 3
        }
      },
      setData(payload) {
        this.data = { ...this.data, ...payload }
      }
    }

    await componentOptions.methods.loadRooms.call(ctx)

    expect(getLiveRoomsSpy).toHaveBeenCalledWith({ per_page: 3 })
    expect(ctx.data.displayStyle).toBe('list')
    expect(ctx.data.rooms).toHaveLength(2)
  })

  it('renders list and float layouts from resolved displayStyle', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-live-entry/diy-live-entry.wxml'),
      'utf-8'
    )
    const wxss = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-live-entry/diy-live-entry.wxss'),
      'utf-8'
    )

    expect(wxml).toContain('displayStyle === \'float\'')
    expect(wxml).toContain('displayStyle === \'list\'')
    expect(wxml).toContain('data-item="{{rooms[0]}}"')
    expect(wxss).toContain('.live-list.list')
    expect(wxss).toContain('.live-float')
  })

  it('uses a dedicated roomtap event so blank space does not navigate', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-live-entry/diy-live-entry.wxml'),
      'utf-8'
    )

    expect(wxml).toContain('catchtap="onRoomTap"')
    expect(wxml).toContain('catchtap="onMoreTap"')
    expect(componentOptions.methods.onRoomTap.toString()).toContain("triggerEvent('roomtap'")
  })

  it('expands a single card room to fill the live section without a blank second slot', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-live-entry/diy-live-entry.wxml'),
      'utf-8'
    )
    const wxss = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-live-entry/diy-live-entry.wxss'),
      'utf-8'
    )

    expect(wxml).toContain("rooms.length === 1 ? 'single' : ''")
    expect(wxss).toContain('.live-list.card.single')
    expect(wxss).toContain('.live-list.card.single .live-item')
  })
})
