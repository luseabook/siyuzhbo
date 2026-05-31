import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const orderService = require('../../services/order')
const uploadService = require('../../services/upload')

function applySetData(target, payload) {
  Object.entries(payload).forEach(([key, value]) => {
    const path = key.split('.')
    let cursor = target.data
    for (let i = 0; i < path.length - 1; i++) {
      cursor[path[i]] = cursor[path[i]] || {}
      cursor = cursor[path[i]]
    }
    cursor[path[path.length - 1]] = value
  })
}

function createPageContext(options = {}) {
  return {
    ...options,
    data: {
      orderId: 'order-1',
      currentReviewItem: {
        id: 'item-1',
        product_id: 'product-1'
      },
      reviewData: {
        rating: 5,
        content: '商品不错',
        images: ['wxfile://tmp/review.jpg'],
        anonymous: false
      },
      operating: false
    },
    setData(payload) {
      applySetData(this, payload)
    },
    loadOrderDetail: vi.fn()
  }
}

describe('order detail review image upload', () => {
  let pageOptions
  let originalPage

  beforeEach(() => {
    vi.restoreAllMocks()
    pageOptions = null
    originalPage = global.Page
    global.Page = (options) => {
      pageOptions = options
    }
    global.wx.showToast = vi.fn()
    global.wx.setStorageSync = vi.fn()

    delete require.cache[require.resolve('../../packageOrder/pages/detail/index.js')]
    require('../../packageOrder/pages/detail/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    vi.restoreAllMocks()
  })

  it('uploads local review images before submitting the review', async () => {
    vi.spyOn(uploadService, 'uploadImages').mockResolvedValue(['https://saas.hezechenxiu.cn/uploads/images/review/review-1.png'])
    vi.spyOn(orderService, 'submitReview').mockResolvedValue({})
    const ctx = createPageContext(pageOptions)

    await pageOptions.submitReview.call(ctx)

    expect(uploadService.uploadImages).toHaveBeenCalledWith(['wxfile://tmp/review.jpg'], 'review')
    expect(orderService.submitReview).toHaveBeenCalledWith({
      order_id: 'order-1',
      order_item_id: 'item-1',
      product_id: 'product-1',
      rating: 5,
      content: '商品不错',
      images: ['https://saas.hezechenxiu.cn/uploads/images/review/review-1.png'],
      anonymous: false
    })
  })

  it('does not submit a review when image upload fails', async () => {
    vi.spyOn(uploadService, 'uploadImages').mockRejectedValue(new Error('图片上传失败'))
    vi.spyOn(orderService, 'submitReview').mockResolvedValue({})
    const ctx = createPageContext(pageOptions)

    await pageOptions.submitReview.call(ctx)

    expect(orderService.submitReview).not.toHaveBeenCalled()
    expect(global.wx.showToast).toHaveBeenCalledWith({ title: '图片上传失败', icon: 'none' })
  })
})
