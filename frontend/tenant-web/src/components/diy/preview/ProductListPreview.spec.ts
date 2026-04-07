import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import ProductListPreview from './ProductListPreview.vue'

describe('ProductListPreview', () => {
  it('renders cart buttons for the current DIY product list model', () => {
    const wrapper = mount(ProductListPreview, {
      props: {
        props: {
          title: '商品列表',
          showTitle: true,
          layout: 'list',
          source: 'manual',
          productIds: [],
          categoryId: 0,
          limit: 4,
          showPrice: true,
          showOriginalPrice: false,
          showSales: true,
          showCart: true,
          cardStyle: 'shadow',
          priceColor: '#e93323',
          buttonColor: '#123456',
          borderRadius: 8,
        },
      },
    })

    expect(wrapper.find('.product-grid').classes()).toContain('layout-list')
    expect(wrapper.findAll('.cart-btn').length).toBeGreaterThan(0)
    expect(wrapper.find('.cart-btn').attributes('style')).toContain('#123456')
  })
})
