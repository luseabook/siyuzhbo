import { describe, expect, it } from 'vitest'

import { createEditorSnapshot, restoreEditorSnapshot } from './editorHistory'
import type { PageConfig } from '@/api/diy'
import type { DIYComponent, FooterConfig } from '@/components/diy/components/types'

describe('editorHistory', () => {
  it('stores page config and footer config together with components', () => {
    const components: DIYComponent[] = [
      {
        id: 'comp-1',
        type: 'title',
        name: '标题',
        props: {
          text: '欢迎光临',
        },
      },
    ]
    const pageConfig: PageConfig = {
      title: '自定义首页',
      backgroundColor: '#ffffff',
      backgroundImage: 'https://example.com/bg.png',
    }
    const footerConfig: FooterConfig = {
      enabled: true,
      style: 'default',
      backgroundColor: '#101010',
      activeColor: '#e93323',
      inactiveColor: '#999999',
      items: [
        { icon: 'home', activeIcon: 'home-fill', text: '首页', link: '/pages/index/index' },
      ],
    }

    const snapshot = createEditorSnapshot({
      components,
      pageConfig,
      footerConfig,
    })
    const restored = restoreEditorSnapshot(snapshot)

    expect(restored.components).toEqual(components)
    expect(restored.pageConfig).toEqual(pageConfig)
    expect(restored.footerConfig).toEqual(footerConfig)
  })

  it('restores previous page-level state during undo', () => {
    const first = createEditorSnapshot({
      components: [],
      pageConfig: {
        title: '首页',
        backgroundColor: '#f5f5f5',
        backgroundImage: '',
      },
      footerConfig: {
        enabled: true,
        style: 'default',
        backgroundColor: '#ffffff',
        activeColor: '#e93323',
        inactiveColor: '#999999',
        items: [],
      },
    })
    const second = createEditorSnapshot({
      components: [],
      pageConfig: {
        title: '活动页',
        backgroundColor: '#000000',
        backgroundImage: '',
      },
      footerConfig: {
        enabled: false,
        style: 'default',
        backgroundColor: '#000000',
        activeColor: '#ffffff',
        inactiveColor: '#666666',
        items: [],
      },
    })

    expect(restoreEditorSnapshot(second).pageConfig.title).toBe('活动页')
    expect(restoreEditorSnapshot(first).pageConfig.title).toBe('首页')
    expect(restoreEditorSnapshot(first).footerConfig.enabled).toBe(true)
    expect(restoreEditorSnapshot(second).footerConfig.enabled).toBe(false)
  })
})
