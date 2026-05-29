import { afterEach, beforeEach, describe, expect, it } from 'vitest'

const userService = require('../../services/user')
const feedbackService = require('../../services/feedback')

describe('User and feedback services - response normalization', () => {
  let originalWxRequest
  let capturedOptions

  beforeEach(() => {
    global.resetMockStorage()
    capturedOptions = null
    originalWxRequest = global.wx.request
  })

  afterEach(() => {
    global.wx.request = originalWxRequest
  })

  it('loads customer service config from the public endpoint and exposes camelCase fields', async () => {
    global.wx.request = (options) => {
      capturedOptions = options
      options.success?.({
        statusCode: 200,
        data: {
          code: 0,
          data: {
            corp_id: 'wx-corp-id',
            url: 'https://work.weixin.qq.com/kfid/example'
          }
        }
      })
    }

    const config = await userService.getCustomerServiceConfig()

    expect(capturedOptions.url).toContain('/public/shop/customer-service')
    expect(config).toEqual({
      corpId: 'wx-corp-id',
      corp_id: 'wx-corp-id',
      url: 'https://work.weixin.qq.com/kfid/example'
    })
  })

  it('normalizes direct feedback list responses to the page contract', async () => {
    const createdAt = '2026-05-30T10:00:00Z'
    global.wx.request = (options) => {
      capturedOptions = options
      options.success?.({
        statusCode: 200,
        data: {
          total: 1,
          page: 1,
          per_page: 10,
          data: [
            {
              id: 'feedback-1',
              type: 'suggestion',
              status: 'pending',
              content: '希望优化直播体验',
              created_at: createdAt
            }
          ]
        }
      })
    }

    const result = await feedbackService.getFeedbackList({ page: 1, per_page: 10 })

    expect(capturedOptions.url).toContain('/user/feedbacks')
    expect(result).toEqual({
      total: 1,
      page: 1,
      per_page: 10,
      data: [
        {
          id: 'feedback-1',
          type: 'suggestion',
          status: 'pending',
          content: '希望优化直播体验',
          created_at: createdAt
        }
      ]
    })
  })

  it('normalizes wrapped feedback list responses to the same page contract', async () => {
    global.wx.request = (options) => {
      options.success?.({
        statusCode: 200,
        data: {
          code: 0,
          data: {
            total: 0,
            page: 1,
            per_page: 10,
            data: []
          }
        }
      })
    }

    const result = await feedbackService.getFeedbackList({ page: 1, per_page: 10 })

    expect(result).toEqual({
      total: 0,
      page: 1,
      per_page: 10,
      data: []
    })
  })
})
