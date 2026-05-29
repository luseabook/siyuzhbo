import { readFileSync } from 'fs'
import { resolve } from 'path'
import { describe, expect, it } from 'vitest'

describe('home visual polish', () => {
  it('uses a softer home background and better breathing room', () => {
    const wxss = readFileSync(resolve(process.cwd(), 'pages/index/index.wxss'), 'utf-8')

    expect(wxss).toMatch(/\.container\s*\{[\s\S]*background-color:\s*#f7f8fa/)
    expect(wxss).toMatch(/\.home-content\s*\{[\s\S]*padding:\s*16rpx 0 140rpx/)
  })

  it('adds structure to product section headers', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-product-list/diy-product-list.wxml'),
      'utf-8'
    )
    const wxss = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-product-list/diy-product-list.wxss'),
      'utf-8'
    )

    expect(wxml).toContain('class="section-title-group"')
    expect(wxml).toContain('class="section-title-mark"')
    expect(wxss).toContain('.section-title-mark')
    expect(wxss).toMatch(/\.section-title\s*\{[\s\S]*font-weight:\s*700/)
  })

  it('keeps the welcome title integrated with the page surface', () => {
    const wxml = readFileSync(resolve(process.cwd(), 'components/diy/diy-title/diy-title.wxml'), 'utf-8')
    const wxss = readFileSync(resolve(process.cwd(), 'components/diy/diy-title/diy-title.wxss'), 'utf-8')

    expect(wxml).toContain("config.fontSize || 34")
    expect(wxml).toContain("config.color || '#1f1f1f'")
    expect(wxss).toMatch(/\.diy-title\s*\{[\s\S]*background-color:\s*transparent/)
    expect(wxss).toMatch(/\.title-text\s*\{[\s\S]*letter-spacing:\s*0/)
  })

  it('turns a single grid product into a featured horizontal card', () => {
    const wxml = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-product-list/diy-product-list.wxml'),
      'utf-8'
    )
    const wxss = readFileSync(
      resolve(process.cwd(), 'components/diy/diy-product-list/diy-product-list.wxss'),
      'utf-8'
    )

    expect(wxml).toContain("formattedProducts.length === 1 ? 'single' : ''")
    expect(wxss).toContain('.product-grid.single .product-card')
    expect(wxss).toContain('.product-grid.single .product-image-wrapper')
    expect(wxss).toContain('.product-grid.single .product-info')
  })
})
