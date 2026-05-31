import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

describe('traffic views', () => {
  it('do not fall back to demo data when live traffic APIs fail', () => {
    const files = [
      'src/views/traffic/TrafficDashboard.vue',
      'src/views/traffic/TrafficAlertConfig.vue',
      'src/views/resource/traffic.vue'
    ]

    const source = files
      .map((file) => readFileSync(resolve(process.cwd(), file), 'utf-8'))
      .join('\n')

    const forbiddenFallbacks = [
      `Use ${'mock'} ${'data'}`,
      `Mock ${'data'}`,
      `get${'Mock'}`,
      `示例${'租户'}`,
      `初始${'采购'}`
    ]

    forbiddenFallbacks.forEach((pattern) => {
      expect(source).not.toContain(pattern)
    })
  })
})
