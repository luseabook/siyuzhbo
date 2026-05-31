import { afterEach, beforeEach, describe, expect, it } from 'vitest'

const uploadService = require('../../services/upload')

describe('upload image service', () => {
  let originalUploadFile
  let uploadOptions

  beforeEach(() => {
    global.resetMockStorage()
    originalUploadFile = global.wx.uploadFile
    uploadOptions = null
  })

  afterEach(() => {
    global.wx.uploadFile = originalUploadFile
  })

  it('uploads review images to the existing image endpoint and returns an absolute URL', async () => {
    global.wx.uploadFile = (options) => {
      uploadOptions = options
      options.success?.({
        statusCode: 200,
        data: JSON.stringify({
          code: 0,
          data: {
            url: '/uploads/images/review/review-1.png'
          }
        })
      })
    }

    const result = await uploadService.uploadImage('wxfile://tmp/review.jpg', 'review')

    expect(uploadOptions.url).toContain('/upload/image?category=review')
    expect(uploadOptions.name).toBe('file')
    expect(result.url).toBe('https://saas.hezechenxiu.cn/uploads/images/review/review-1.png')
  })
})
