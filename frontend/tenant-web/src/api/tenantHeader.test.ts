import { describe, expect, it } from 'vitest'

import { getTenantHeaderValue } from './tenantHeader'

describe('tenant header helper', () => {
  it('prefers query tenant id and falls back to storage', () => {
    const storage = new Map<string, string>()
    storage.set('tenant_id', 'tenant-storage')

    expect(getTenantHeaderValue('?tenant_id=tenant-query', storage)).toBe('tenant-query')
    expect(getTenantHeaderValue('', storage)).toBe('tenant-storage')
    expect(getTenantHeaderValue('', new Map())).toBe('')
  })
})
