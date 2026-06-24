import { readFileSync } from 'fs'
import { resolve } from 'path'
import { describe, expect, it } from 'vitest'

describe('admin web vite config', () => {
  it('builds assets from site root so deep admin routes can be refreshed', () => {
    const configSource = readFileSync(resolve(process.cwd(), 'vite.config.ts'), 'utf-8')
    expect(configSource).toContain("base: '/'")
  })
})
