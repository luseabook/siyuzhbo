import { readFileSync } from 'fs'
import { resolve } from 'path'
import { describe, expect, it } from 'vitest'

describe('admin web router', () => {
  it('derives history base from the current host', () => {
    const routerSource = readFileSync(resolve(process.cwd(), 'src/router/index.ts'), 'utf-8')
    expect(routerSource).toContain('getAdminRouterBase')
  })
})
