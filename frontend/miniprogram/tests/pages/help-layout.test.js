import { readFileSync } from 'fs'
import { resolve } from 'path'
import { describe, expect, it } from 'vitest'

describe('help center layout', () => {
  it('keeps category tabs compact with a fixed scroll-view height', () => {
    const wxss = readFileSync(
      resolve(process.cwd(), 'packageUser/pages/help/index.wxss'),
      'utf-8'
    )

    expect(wxss).toContain('.category-tabs')
    expect(wxss).toContain('height: 72rpx;')
    expect(wxss).toContain('box-sizing: border-box;')
    expect(wxss).toContain('line-height: 48rpx;')
  })
})
