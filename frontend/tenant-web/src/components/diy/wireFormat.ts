import type { ComponentType } from './components/types'
import { isValidComponentType } from './components/types'

/**
 * 装修组件 type 在「编辑器内部」与「接口/存储（wire）」之间的唯一转换点。
 *
 * 背景（修前的线上契约，经代码核实）：
 *   - 编辑器内部（ComponentType 联合类型、defaults.ts、preview 映射）用 camelCase：richText、productList、categoryNav、imageAd
 *   - 接口与前台（H5 首页渲染判断、后端金刚区过滤、原生小程序归一化后的写法）用 kebab-case：rich-text、product-list、category-nav、image-ad
 *   - 编辑器把这套 camelCase 原样存进 diy_pages.config，于是 H5 首页的装修渲染
 *     因为 `comp.type === 'product-list'` 永远匹配不上而被整体停用
 *     （见 h5-web/src/pages/index/index.vue 的 fetchDiyConfig 注释「API返回的组件类型与前端组件不匹配」）
 *
 * 现在的约定：
 *   - **接口/存储一律 kebab-case**（写入侧 toWireType，读取侧 fromWireType）
 *   - 编辑器内部保持 camelCase，不改动 25 种组件的既有实现与测试
 *   - 读取侧对两种拼写都容错，因此**存量数据无需迁移**
 */

const toKebabCache = new Map<string, string>()
const toCamelCache = new Map<string, ComponentType>()

/** 编辑器内部写法 -> 接口写法（richText -> rich-text） */
export function toWireType(type: string): string {
  if (!type) return type
  const cached = toKebabCache.get(type)
  if (cached !== undefined) return cached

  const kebab = /[A-Z]/.test(type)
    ? type.replace(/([a-z0-9])([A-Z])/g, '$1-$2').toLowerCase()
    : type

  toKebabCache.set(type, kebab)
  return kebab
}

/**
 * 接口写法 -> 编辑器内部写法（rich-text -> richText）。
 * 未识别的类型原样返回：既保证历史/自定义组件不被丢弃，也避免误映射。
 */
export function fromWireType(type: string): ComponentType {
  if (!type || !type.includes('-')) return type as ComponentType

  const cached = toCamelCache.get(type)
  if (cached !== undefined) return cached

  const camel = type.replace(/-([a-z0-9])/g, (_match, char: string) => char.toUpperCase())
  const resolved = isValidComponentType(camel) ? camel : (type as ComponentType)

  toCamelCache.set(type, resolved)
  return resolved
}

/** 写入接口前：把组件列表的 type 统一成 kebab-case */
export function toWireComponents<T extends { type: string }>(components: readonly T[] | undefined): T[] {
  return (components ?? []).map(component => ({ ...component, type: toWireType(component.type) }))
}

/** 从接口读取后：把组件列表的 type 还原成编辑器内部写法 */
export function fromWireComponents<T extends { type: string }>(components: readonly T[] | undefined): T[] {
  return (components ?? []).map(component => ({ ...component, type: fromWireType(component.type) }))
}
