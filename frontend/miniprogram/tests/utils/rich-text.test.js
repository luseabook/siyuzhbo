import { describe, expect, it } from 'vitest'

const { formatProductDescriptionRichText } = require('../../utils/rich-text')

describe('product detail rich text formatting', () => {
  it('forces HTML images to fit the mini program viewport', () => {
    const html = '<p>详情</p><img src="https://example.com/detail.jpg" width="790" height="1200" style="width: 790px; height: 1200px; object-fit: cover;">'

    const formatted = formatProductDescriptionRichText(html)

    expect(formatted).toContain('max-width: 100%;')
    expect(formatted).toContain('width: 100%;')
    expect(formatted).toContain('height: auto;')
    expect(formatted).toContain('display: block;')
    expect(formatted).toContain('object-fit: cover;')
    expect(formatted).not.toContain('width="790"')
    expect(formatted).not.toContain('height="1200"')
    expect(formatted).not.toContain('width: 790px;')
    expect(formatted).not.toContain('height: 1200px;')
  })

  it('leaves empty product descriptions empty', () => {
    expect(formatProductDescriptionRichText('')).toBe('')
  })

  it('normalizes relative uploaded image URLs for rich-text rendering', () => {
    const html = '<p><img src="/uploads/images/2026/05/30/detail.png"></p>'

    const formatted = formatProductDescriptionRichText(html)

    expect(formatted).toContain('src="https://saas.hezechenxiu.cn/uploads/images/2026/05/30/detail.png"')
    expect(formatted).not.toContain('src="/uploads/images/2026/05/30/detail.png"')
  })
})
