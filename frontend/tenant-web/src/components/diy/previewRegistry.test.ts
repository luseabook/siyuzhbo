import { describe, expect, it } from 'vitest'

import { componentConfigs } from './components/defaults'
import { footerIcons, getFooterIcon, getPreviewComponent, previewComponents } from './previewRegistry'

/**
 * 预览组件映射的完整性守卫。
 *
 * 编辑器画布、预览弹窗、独立预览页共用这份映射（此前在 editor.vue 与
 * PreviewDialog.vue 各写了一份且条目数不同）。这里保证组件面板里出现的
 * 每一种组件都有预览渲染器，或者被显式记录为已知缺口。
 */
describe('装修预览组件映射', () => {
  // 已知缺口：砍价活动目前没有独立的预览组件（画布上会显示「暂不支持预览」占位）
  const KNOWN_MISSING: string[] = ['bargain']

  it('组件面板里的每种组件都有预览渲染器或已被记录为缺口', () => {
    const missing = componentConfigs
      .map(config => config.type)
      .filter(type => !previewComponents[type])

    expect(missing).toEqual(KNOWN_MISSING)
  })

  it('映射里没有多余/拼写错误的 key', () => {
    const known = new Set(componentConfigs.map(config => config.type))
    const unknown = Object.keys(previewComponents).filter(key => !known.has(key as never))

    expect(unknown).toEqual([])
  })

  it('未注册的类型返回 null，交由调用方显示占位', () => {
    expect(getPreviewComponent('bargain')).toBeNull()
    expect(getPreviewComponent('notARealType')).toBeNull()
    expect(getPreviewComponent('banner')).toBeTruthy()
  })

  it('底部导航图标有兜底', () => {
    expect(Object.keys(footerIcons).length).toBeGreaterThan(0)
    expect(getFooterIcon('home')).toBeTruthy()
    expect(getFooterIcon('unknown-icon')).toBeTruthy()
  })
})
