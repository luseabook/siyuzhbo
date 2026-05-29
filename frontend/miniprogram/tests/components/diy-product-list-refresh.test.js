import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

describe('diy product list freshness', () => {
  let componentOptions
  let originalComponent
  let originalWxRequest

  beforeEach(() => {
    componentOptions = null
    originalComponent = global.Component
    originalWxRequest = global.wx.request
    global.Component = (options) => {
      componentOptions = options
    }

    delete require.cache[require.resolve('../../components/diy/diy-product-list/diy-product-list.js')]
    require('../../components/diy/diy-product-list/diy-product-list.js')
  })

  afterEach(() => {
    global.Component = originalComponent
    global.wx.request = originalWxRequest
  })

  it('refreshes configured product snapshots by ID before rendering', async () => {
    global.wx.request = vi.fn(({ success }) => {
      success({
        statusCode: 200,
        data: {
          data: {
            id: 'demo-product-001',
            name: '清新薄荷牙膏',
            price: 9.9,
            original_price: 19.9,
            sales: 28,
            stock: 500,
            main_image: 'https://saas.hezechenxiu.cn/uploads/images/product/2026/05/29/fresh-toothpaste.png'
          }
        }
      })
    })

    global.setMockStorage('tenant_id', 'tenant_001')

    const ctx = {
      properties: {
        config: {
          products: [
            {
              id: 'demo-product-001',
              name: '演示商品',
              price: 99,
              original_price: 129,
              sales: 12,
              stock: 100,
              image: '/assets/images/default-product.png'
            }
          ],
          showPrice: true,
          showSales: true
        }
      }
      ,
      data: {},
      formatProducts: componentOptions.methods.formatProducts,
      formatPrice: componentOptions.methods.formatPrice,
      refreshConfiguredProducts: componentOptions.methods.refreshConfiguredProducts,
      setData(payload) {
        this.data = {
          ...this.data,
          ...payload
        }
      }
    }

    await componentOptions.methods.loadProducts.call(ctx)

    expect(global.wx.request).toHaveBeenCalledWith(expect.objectContaining({
      url: expect.stringContaining('/public/shop/products/demo-product-001'),
      method: 'GET',
      data: {},
      header: expect.objectContaining({
        'X-Tenant-ID': 'tenant_001'
      })
    }))
    expect(ctx.data.formattedProducts).toHaveLength(1)
    expect(ctx.data.formattedProducts[0]).toMatchObject({
      id: 'demo-product-001',
      name: '清新薄荷牙膏',
      price: 9.9,
      original_price: 19.9,
      sales: 28,
      stock: 500,
      image: 'https://saas.hezechenxiu.cn/uploads/images/product/2026/05/29/fresh-toothpaste.png'
    })
  })
})
