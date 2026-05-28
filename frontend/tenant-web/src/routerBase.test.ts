import { describe, expect, it } from 'vitest'

import router from './router'

describe('tenant web router', () => {
  it('resolves login under the tenant base path', () => {
    expect(router.resolve('/login').href).toBe('/tenant/login')
  })
})
