import { describe, expect, it } from 'vitest'

import { buildLoginRedirectUrl } from './authRedirect'

describe('tenant auth redirect', () => {
  it('uses the tenant base path for login redirects', () => {
    expect(buildLoginRedirectUrl('/tenant/', '/tenant/orders')).toBe('/tenant/login?redirect=%2Ftenant%2Forders')
  })
})
