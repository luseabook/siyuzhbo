import { describe, expect, it } from 'vitest'

import { buildTenantConsoleUrl } from './tenantConsole'

describe('tenant console url', () => {
  it('uses the saas subdomain in production', () => {
    expect(buildTenantConsoleUrl('http://admin.1e1e.cn', 'tenant-123')).toBe(
      'http://saas.1e1e.cn/tenant/login?tenant_id=tenant-123'
    )
  })

  it('preserves https when switching to the saas subdomain', () => {
    expect(buildTenantConsoleUrl('https://admin.1e1e.cn', 'tenant-123')).toBe(
      'https://saas.1e1e.cn/tenant/login?tenant_id=tenant-123'
    )
  })

  it('uses the tenant dev port when launched from local admin web', () => {
    expect(buildTenantConsoleUrl('http://localhost:3000', 'tenant-123')).toBe(
      'http://localhost:3001/tenant/login?tenant_id=tenant-123'
    )
  })

  it('falls back to the current origin for non-admin hosts', () => {
    expect(buildTenantConsoleUrl('http://14.103.49.35', 'tenant-123')).toBe(
      'http://14.103.49.35/tenant/login?tenant_id=tenant-123'
    )
  })
})
