import { describe, expect, it } from 'vitest'

import type { ComponentType } from './components/types'
import { isValidComponentType } from './components/types'
import { fromWireComponents, fromWireType, toWireComponents, toWireType } from './wireFormat'

/**
 * 装修组件 type 的 wire 契约测试。
 *
 * 这组断言锁死「编辑器内部 camelCase <-> 接口 kebab-case」的映射：
 * 一旦有人改动组件类型名或转换规则，这里会先失败，而不是等前台渲染不出来才发现。
 */

// 编辑器内部的全部 25 种组件类型，以及它们在接口/前台使用的写法
const TYPE_MATRIX: Array<[ComponentType, string]> = [
  // 基础组件
  ['banner', 'banner'],
  ['search', 'search'],
  ['notice', 'notice'],
  ['title', 'title'],
  ['richText', 'rich-text'],
  ['imageAd', 'image-ad'],
  // 商品组件
  ['productList', 'product-list'],
  ['categoryNav', 'category-nav'],
  ['ranking', 'ranking'],
  // 营销组件
  ['coupon', 'coupon'],
  ['seckill', 'seckill'],
  ['groupBuy', 'group-buy'],
  ['bargain', 'bargain'],
  // 直播组件
  ['liveEntry', 'live-entry'],
  // 媒体组件
  ['video', 'video'],
  // 布局组件
  ['magicCube', 'magic-cube'],
  ['navMenu', 'nav-menu'],
  ['tabNav', 'tab-nav'],
  ['hotspot', 'hotspot'],
  ['divider', 'divider'],
  ['blank', 'blank'],
  // 互动组件
  ['signIn', 'sign-in'],
  ['newsRoll', 'news-roll'],
  ['userInfo', 'user-info'],
  ['floatService', 'float-service']
]

describe('装修组件 type 的接口写法转换', () => {
  it('覆盖编辑器支持的全部组件类型', () => {
    expect(TYPE_MATRIX).toHaveLength(25)
    for (const [editorType] of TYPE_MATRIX) {
      expect(isValidComponentType(editorType), `${editorType} 不是合法的 ComponentType`).toBe(true)
    }
  })

  it('编辑器写法 -> 接口写法', () => {
    for (const [editorType, wireType] of TYPE_MATRIX) {
      expect(toWireType(editorType), `${editorType} 应转成 ${wireType}`).toBe(wireType)
    }
  })

  it('接口写法 -> 编辑器写法', () => {
    for (const [editorType, wireType] of TYPE_MATRIX) {
      expect(fromWireType(wireType), `${wireType} 应还原成 ${editorType}`).toBe(editorType)
    }
  })

  it('转换可往返', () => {
    for (const [editorType] of TYPE_MATRIX) {
      expect(fromWireType(toWireType(editorType))).toBe(editorType)
    }
  })

  it('单词型写法两套一致，不做多余变换', () => {
    for (const type of ['banner', 'search', 'notice', 'title', 'coupon', 'seckill', 'bargain', 'video', 'ranking', 'hotspot', 'divider', 'blank']) {
      expect(toWireType(type)).toBe(type)
      expect(fromWireType(type)).toBe(type)
    }
  })

  it('H5/小程序/后端约定的四种核心拼写必须对齐', () => {
    // 这四组是历史上真实出问题的部分（H5 判断 kebab，编辑器存 camel）
    expect(toWireType('productList')).toBe('product-list')
    expect(toWireType('categoryNav')).toBe('category-nav')
    expect(toWireType('imageAd')).toBe('image-ad')
    expect(toWireType('richText')).toBe('rich-text')
  })

  it('未知/自定义类型原样保留，不丢组件', () => {
    expect(toWireType('someFutureType')).toBe('some-future-type')
    expect(fromWireType('some-future-type')).toBe('some-future-type')
    expect(fromWireType('')).toBe('')
  })
})

describe('组件列表的读写转换', () => {
  const components = [
    { id: 'a', type: 'productList', name: '商品列表', props: { limit: 10 } },
    { id: 'b', type: 'richText', name: '富文本', props: { content: '<p>x</p>' } }
  ]

  it('写入前转成 kebab-case', () => {
    expect(toWireComponents(components).map(c => c.type)).toEqual(['product-list', 'rich-text'])
  })

  it('读取后还原成 camelCase', () => {
    const wire = toWireComponents(components)
    expect(fromWireComponents(wire).map(c => c.type)).toEqual(['productList', 'richText'])
  })

  it('不修改入参数组与其元素', () => {
    const snapshot = JSON.stringify(components)
    toWireComponents(components)
    fromWireComponents(toWireComponents(components))
    expect(JSON.stringify(components)).toBe(snapshot)
  })

  it('undefined 安全返回空数组', () => {
    expect(toWireComponents(undefined)).toEqual([])
    expect(fromWireComponents(undefined)).toEqual([])
  })
})
