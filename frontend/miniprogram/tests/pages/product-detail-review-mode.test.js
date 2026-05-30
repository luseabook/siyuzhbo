import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('../../services/request', () => ({
  get: vi.fn(),
  post: vi.fn()
}))

vi.mock('../../store/cart', () => ({
  cartStore: {
    count: 0
  }
}))

vi.mock('../../store/user', () => ({
  userStore: {
    isLoggedIn: false,
    promoterId: '',
    setPromoterId: vi.fn()
  }
}))

vi.mock('../../utils/performance', () => ({
  createSetDataOptimizer: vi.fn(() => ({
    set: vi.fn(),
    destroy: vi.fn()
  })),
  preloadManager: {
    get: vi.fn(),
    set: vi.fn()
  },
  performanceMonitor: {
    mark: vi.fn(),
    measure: vi.fn(() => 0)
  }
}))

const { featureSwitchStore } = require('../../store/featureSwitch')

describe('product detail review-mode video hiding', () => {
  let pageOptions
  let originalPage

  beforeEach(() => {
    pageOptions = null
    originalPage = global.Page
    global.Page = (options) => {
      pageOptions = options
    }

    featureSwitchStore.config = null
    featureSwitchStore.loading = false
    featureSwitchStore.loaded = false

    delete require.cache[require.resolve('../../packageGoods/pages/detail/index.js')]
    require('../../packageGoods/pages/detail/index.js')
  })

  afterEach(() => {
    global.Page = originalPage
    featureSwitchStore.config = null
    featureSwitchStore.loading = false
    featureSwitchStore.loaded = false
  })

  it('removes product main video data in review mode', () => {
    featureSwitchStore.setConfig({
      review_mode: true,
      enable_live: true
    })

    const processed = pageOptions.processProduct({
      id: 'product-1',
      name: '测试商品',
      price: 12.5,
      stock: 10,
      sales: 1,
      main_image: 'https://cdn.example.com/main.mp4',
      image: 'https://cdn.example.com/fallback.jpg',
      images: [
        'https://cdn.example.com/main.mp4',
        'https://cdn.example.com/detail.jpg'
      ],
      video: 'https://cdn.example.com/main.mp4',
      video_url: 'https://cdn.example.com/main.mp4',
      description: '<p>商品介绍</p><video src="https://cdn.example.com/detail.mp4"></video>'
    })

    expect(processed.video).toBe('')
    expect(processed.video_url).toBe('')
    expect(processed.main_image).toBe('https://cdn.example.com/detail.jpg')
    expect(processed.images).toEqual(['https://cdn.example.com/detail.jpg'])
    expect(processed.description).not.toContain('<video')
    expect(processed.description).not.toContain('detail.mp4')
  })
})
