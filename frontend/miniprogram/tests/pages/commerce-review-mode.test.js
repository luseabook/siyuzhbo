import { readFileSync } from 'fs'
import { resolve } from 'path'
import { describe, expect, it } from 'vitest'

function read(relativePath) {
  return readFileSync(resolve(process.cwd(), relativePath), 'utf-8')
}

describe('commerce entry hiding in review mode', () => {
  it('hides add-to-cart and buy controls on product detail', () => {
    const wxml = read('packageGoods/pages/detail/index.wxml')
    const js = read('packageGoods/pages/detail/index.js')

    expect(wxml).toContain('wx:if="{{enableCommerce}}" class="bottom-buttons"')
    expect(wxml).toContain('wx:if="{{enableCommerce}}" class="action-item cart-action"')
    expect(wxml).toMatch(/wx:if="\{\{enableCommerce\}\}"\s+show="\{\{showSkuSelector\}\}"/)
    expect(js).toContain("if (!featureSwitchStore.enableCommerce) return")
  })

  it('hides cart checkout, order submit, and user order entries', () => {
    const cartWxml = read('pages/cart/index.wxml')
    const confirmWxml = read('packageOrder/pages/confirm/index.wxml')
    const userWxml = read('pages/user/index.wxml')

    expect(cartWxml).toContain('wx:if="{{enableCommerce}}" class="cart-footer safe-area-bottom"')
    expect(confirmWxml).toContain('wx:if="{{enableCommerce}}" class="footer safe-area-bottom"')
    expect(userWxml).toContain('wx:if="{{enableCommerce}}" class="order-section"')
  })

  it('hides live room buy buttons when commerce is disabled', () => {
    const roomWxml = read('packageLive/pages/room/index.wxml')

    expect(roomWxml).toContain('wx:if="{{enableCommerce}}" class="v-buy-btn"')
    expect(roomWxml).toContain('wx:if="{{enableCommerce}}" class="product-buy-btn"')
    expect(roomWxml).toContain('wx:if="{{enableCommerce}}" class="quick-buy-footer"')
  })
})
