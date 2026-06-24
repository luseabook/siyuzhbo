import { describe, expect, it } from 'vitest'

import { getAdminRouterBase } from './runtimeBase'

describe('admin runtime base', () => {
  it('uses root path on the production admin domain', () => {
    expect(getAdminRouterBase('admin.1e1e.cn')).toBe('/')
  })

  it('keeps the admin subpath for non-production hosts', () => {
    expect(getAdminRouterBase('localhost')).toBe('/admin/')
    expect(getAdminRouterBase('14.103.49.35')).toBe('/admin/')
  })
})
