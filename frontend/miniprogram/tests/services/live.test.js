import { beforeEach, describe, expect, it, vi } from 'vitest'

const { config } = require('../../services/request')
const liveService = require('../../services/live')

describe('live service route contracts', () => {
  let requestCalls
  let responseQueue

  beforeEach(() => {
    requestCalls = []
    responseQueue = []
    global.wx.getStorageSync = vi.fn(() => 'token')
    global.wx.request = vi.fn((options) => {
      requestCalls.push(options)
      const data = responseQueue.length > 0 ? responseQueue.shift() : {}
      options.success({ statusCode: 200, data })
    })
    vi.clearAllMocks()
  })

  function requestPath(index) {
    return requestCalls[index].url.replace(config.baseURL, '')
  }

  it('uses authenticated user live routes before requesting room playback data', async () => {
    responseQueue.push(
      { data: { id: 'room-1' } },
      { data: { play_url: 'https://play.example.com/live.m3u8' } },
      { data: [{ id: 'product-1' }] }
    )

    await liveService.getRoomDetail('room-1')
    await liveService.enterRoom('room-1')
    await liveService.getRoomProducts('room-1')

    expect(requestPath(0)).toBe('/user/live/rooms/room-1')
    expect(requestPath(1)).toBe('/user/live/rooms/room-1/enter')
    expect(requestPath(2)).toBe('/user/live/rooms/room-1/products')
  })

  it('loads playback list and detail from public live playback routes', async () => {
    responseQueue.push(
      { data: [{ id: 'playback-1' }], total: 1 },
      { data: { id: 'playback-1' } }
    )

    await liveService.getPlaybackList({ page: 2, per_page: 5 })
    await liveService.getPlaybackDetail('playback-1')

    expect(requestPath(0)).toBe('/public/live/playbacks')
    expect(requestCalls[0].data).toEqual({
      page: 2,
      per_page: 5,
    })
    expect(requestPath(1)).toBe('/public/live/playbacks/playback-1')
  })

  it('claims the first active watch reward through user live reward routes', async () => {
    responseQueue.push(
      [{ id: 'reward-1' }],
      { data: { id: 'record-1' } },
      { data: { status: 'eligible' } },
      { data: { message: '领取成功' } }
    )

    const result = await liveService.claimWatchReward('room-1', undefined, 360)

    expect(requestPath(0)).toBe('/user/live/rooms/room-1/rewards')
    expect(requestPath(1)).toBe('/user/live/rooms/room-1/rewards/reward-1/join')
    expect(requestPath(2)).toBe('/user/live/rooms/room-1/rewards/reward-1/duration')
    expect(requestCalls[2].data).toEqual({
      watch_duration: 360,
    })
    expect(requestPath(3)).toBe('/user/live/rooms/room-1/rewards/reward-1/claim')
    expect(result).toEqual({ message: '领取成功' })
  })

  it('uses the user sign-in route instead of a room-scoped placeholder route', async () => {
    responseQueue.push({ data: { reward_amount: 1 } })

    await liveService.signIn('room-1')

    expect(requestPath(0)).toBe('/user/sign-in')
  })

  it('keeps live reminder subscribe state local when no backend reservation route exists', async () => {
    await expect(liveService.subscribeReminder('room-1')).resolves.toEqual({ subscribed: true })
    await expect(liveService.unsubscribeReminder('room-1')).resolves.toEqual({ subscribed: false })

    expect(global.wx.request).not.toHaveBeenCalled()
  })
})
