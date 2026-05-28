import { afterEach, beforeEach, describe, expect, it } from 'vitest'

const { get } = require('../../services/request')

describe('Request Service - Media URL normalization', () => {
  let originalWxRequest

  beforeEach(() => {
    global.resetMockStorage()
    originalWxRequest = global.wx.request
  })

  afterEach(() => {
    global.wx.request = originalWxRequest
  })

  it('normalizes relative media urls returned by the API', async () => {
    global.wx.request = (options) => {
      options.success?.({
        statusCode: 200,
        data: {
          data: {
            cover: '/uploads/images/live-cover.png',
            anchor_avatar: 'uploads/images/avatar.png',
            play_url: '/streams/live/index.m3u8',
            images: ['/uploads/images/product-1.png', '/assets/images/default-product.png'],
            online_users: [
              { avatar: '/uploads/images/user-1.png' },
              { avatar: 'https://cdn.example.com/user-2.png' }
            ],
            product: {
              main_image: '/assets/images/default-product.png',
              cover: '/uploads/images/product-cover.png'
            }
          }
        }
      })
    }

    const result = await get('/public/live/rooms', {}, { showError: false })

    expect(result.data.cover).toBe('https://saas.hezechenxiu.cn/uploads/images/live-cover.png')
    expect(result.data.anchor_avatar).toBe('https://saas.hezechenxiu.cn/uploads/images/avatar.png')
    expect(result.data.play_url).toBe('https://saas.hezechenxiu.cn/streams/live/index.m3u8')
    expect(result.data.images).toEqual([
      'https://saas.hezechenxiu.cn/uploads/images/product-1.png',
      'https://saas.hezechenxiu.cn/assets/images/default-product.png'
    ])
    expect(result.data.online_users[0].avatar).toBe('https://saas.hezechenxiu.cn/uploads/images/user-1.png')
    expect(result.data.online_users[1].avatar).toBe('https://cdn.example.com/user-2.png')
    expect(result.data.product.main_image).toBe('https://saas.hezechenxiu.cn/assets/images/default-product.png')
    expect(result.data.product.cover).toBe('https://saas.hezechenxiu.cn/uploads/images/product-cover.png')
  })
})
