import { readFileSync } from 'fs'
import { resolve } from 'path'
import { describe, expect, it } from 'vitest'

describe('tenant web vite config', () => {
  it('builds assets under the tenant base path', () => {
    const configSource = readFileSync(resolve(process.cwd(), 'vite.config.ts'), 'utf-8')
    expect(configSource).toContain("base: '/tenant/'")
  })
})
