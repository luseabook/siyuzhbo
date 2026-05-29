import { describe, expect, it } from 'vitest'

import {
  buildProductDetailImageHtml,
  insertHtmlAtSelection,
} from './productDetailHtml'

describe('product detail HTML helpers', () => {
  it('builds responsive image HTML for product details', () => {
    const html = buildProductDetailImageHtml('https://example.com/a.png?name="箱包"&v=1')

    expect(html).toContain('<img')
    expect(html).toContain('src="https://example.com/a.png?name=&quot;箱包&quot;&amp;v=1"')
    expect(html).toContain('max-width: 100%;')
    expect(html).toContain('width: 100%;')
    expect(html).toContain('height: auto;')
    expect(html).toContain('display: block;')
  })

  it('inserts HTML at the current textarea selection', () => {
    const updated = insertHtmlAtSelection('hello old world', '<p>image</p>', 6, 9)

    expect(updated).toBe('hello <p>image</p> world')
  })
})
