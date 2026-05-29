import { afterEach, beforeEach, describe, expect, it } from 'vitest'

const userService = require('../../services/user')

describe('User profile service', () => {
  let originalWxUploadFile
  let uploadOptions

  beforeEach(() => {
    global.resetMockStorage()
    originalWxUploadFile = global.wx.uploadFile
    uploadOptions = null
  })

  afterEach(() => {
    global.wx.uploadFile = originalWxUploadFile
  })

  it('uploads avatars to the avatar category and returns an absolute URL', async () => {
    global.wx.uploadFile = (options) => {
      uploadOptions = options
      options.success?.({
        statusCode: 200,
        data: JSON.stringify({
          code: 0,
          data: {
            url: '/uploads/images/avatar/avatar-1.png'
          }
        })
      })
    }

    const result = await userService.uploadAvatar('wxfile://tmp/avatar.jpg')

    expect(uploadOptions.url).toContain('/upload/image?category=avatar')
    expect(result.url).toBe('https://saas.hezechenxiu.cn/uploads/images/avatar/avatar-1.png')
  })
})
