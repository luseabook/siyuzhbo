import { describe, expect, it } from 'vitest'

import { normalizeDiyComponents, normalizeDiyType, normalizeNoticeContent } from './typeCompat'

/**
 * H5 侧装修数据归一化测试。
 *
 * 背景：租户端编辑器历史数据存的是 camelCase（productList / richText），
 * 而 H5 页面模板与原生小程序按 kebab-case 匹配，导致首页装修渲染被整体停用
 * （见 pages/index/index.vue 的 fetchDiyConfig 历史注释）。
 * 这里锁死读取侧的容错行为。
 */
describe('normalizeDiyType', () => {
  it('把编辑器历史写法转成 kebab-case', () => {
    expect(normalizeDiyType('productList')).toBe('product-list')
    expect(normalizeDiyType('categoryNav')).toBe('category-nav')
    expect(normalizeDiyType('imageAd')).toBe('image-ad')
    expect(normalizeDiyType('richText')).toBe('rich-text')
    expect(normalizeDiyType('groupBuy')).toBe('group-buy')
    expect(normalizeDiyType('liveEntry')).toBe('live-entry')
  })

  it('已经是 kebab-case 或单词型时保持不变', () => {
    expect(normalizeDiyType('product-list')).toBe('product-list')
    expect(normalizeDiyType('category-nav')).toBe('category-nav')
    expect(normalizeDiyType('banner')).toBe('banner')
    expect(normalizeDiyType('notice')).toBe('notice')
  })

  it('空值安全', () => {
    expect(normalizeDiyType('')).toBe('')
  })
})

describe('normalizeDiyComponents', () => {
  it('归一化每个组件的 type 且不改动原数组', () => {
    const raw = [
      { id: 'a', type: 'productList', props: {} },
      { id: 'b', type: 'richText', props: {} },
      { id: 'c', type: 'banner', props: {} }
    ]
    const snapshot = JSON.stringify(raw)

    const normalized = normalizeDiyComponents(raw)

    expect(normalized.map(c => c.type)).toEqual(['product-list', 'rich-text', 'banner'])
    expect(JSON.stringify(raw)).toBe(snapshot)
  })

  it('undefined 安全返回空数组', () => {
    expect(normalizeDiyComponents(undefined)).toEqual([])
  })
})

describe('normalizeNoticeContent', () => {
  it('直接使用新字段 content', () => {
    expect(normalizeNoticeContent({ content: ['公告一', '公告二'] })).toEqual(['公告一', '公告二'])
  })

  it('兼容编辑器历史字段 notices:[{text}]', () => {
    expect(
      normalizeNoticeContent({
        notices: [
          { text: '欢迎光临本店', link: { type: 'none', value: '' } },
          { text: '满 99 包邮' }
        ]
      })
    ).toEqual(['欢迎光临本店', '满 99 包邮'])
  })

  it('过滤空文案并跳过非法项', () => {
    expect(normalizeNoticeContent({ notices: [{ text: '' }, { text: '有效' }, '纯字符串', {}] })).toEqual([
      '有效',
      '纯字符串'
    ])
  })

  it('两种字段都没有时返回空数组（不会渲染空壳）', () => {
    expect(normalizeNoticeContent({})).toEqual([])
    expect(normalizeNoticeContent(undefined)).toEqual([])
    expect(normalizeNoticeContent(null)).toEqual([])
  })
})
