import { describe, expect, it } from 'vitest'

import { buildLoginPath, buildLoginRedirectUrl } from './authRedirect'

describe('admin auth redirect', () => {
  it('uses the admin base path for login redirects', () => {
    expect(buildLoginRedirectUrl('/admin/', '/tenant/list')).toBe('/admin/login?redirect=%2Ftenant%2Flist')
  })

  it('uses the root login path on the production admin domain', () => {
    expect(buildLoginPath('/')).toBe('/login')
    expect(buildLoginRedirectUrl('/', '/tenant/list')).toBe('/login?redirect=%2Ftenant%2Flist')
  })
})
