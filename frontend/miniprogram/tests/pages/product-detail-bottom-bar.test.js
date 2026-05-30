import { readFileSync } from 'fs'
import { resolve } from 'path'
import { describe, expect, it } from 'vitest'

describe('product detail bottom action bar layout', () => {
  const wxss = readFileSync(
    resolve(process.cwd(), 'packageGoods/pages/detail/index.wxss'),
    'utf-8'
  )

  it('keeps left icon actions compact so purchase buttons have enough space', () => {
    expect(wxss).toMatch(/\.bottom-actions\s*\{[\s\S]*width:\s*252rpx;/)
    expect(wxss).toMatch(/\.action-item\s*\{[\s\S]*width:\s*84rpx;/)
    expect(wxss).toMatch(/\.bottom-buttons\s*\{[\s\S]*gap:\s*12rpx;[\s\S]*margin-left:\s*12rpx;/)
  })

  it('prevents the add-cart button label from wrapping', () => {
    expect(wxss).toMatch(/\.btn-cart\s+\.van-button,[\s\S]*\.btn-buy\s+\.van-button\s*\{[\s\S]*white-space:\s*nowrap;/)
  })
})
