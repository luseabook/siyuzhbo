import { describe, expect, it } from 'vitest'

import { getTenantRouterBase } from './runtimeBase'

describe('tenant runtime base', () => {
  it('uses root path on the production tenant domain', () => {
    expect(getTenantRouterBase('saas.1e1e.cn')).toBe('/')
  })

  it('keeps the tenant subpath for non-production hosts', () => {
    expect(getTenantRouterBase('localhost')).toBe('/tenant/')
    expect(getTenantRouterBase('14.103.49.35')).toBe('/tenant/')
  })
})
