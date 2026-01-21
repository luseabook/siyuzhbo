/**
 * DIY 配置序列化模块
 * 实现组件配置的序列化和反序列化
 * Requirements: 10.1-10.4
 * 
 * Property 16: Configuration Serialization Round Trip
 * Property 17: Special Characters Preserved in Serialization
 */

import type { DiyPageConfig, DIYComponent, PageSettings, FooterConfig } from './components/types'
import { defaultPageSettings, defaultFooterConfig } from './components/defaults'

/**
 * 序列化配置为 JSON 字符串
 * Requirements: 10.1 - 将所有组件配置序列化为JSON格式
 * 
 * @param config 页面配置对象
 * @returns JSON 字符串
 */
export function serializeConfig(config: DiyPageConfig): string {
  try {
    // 使用 JSON.stringify 进行序列化
    // 第二个参数为 replacer，第三个参数为缩进
    return JSON.stringify(config, null, 2)
  } catch (error) {
    console.error('Serialization error:', error)
    throw new Error('Failed to serialize configuration')
  }
}

/**
 * 反序列化 JSON 字符串为配置对象
 * Requirements: 10.2 - 从JSON正确反序列化并渲染所有组件
 * Requirements: 10.3 - 序列化后再反序列化组件配置，反序列化结果与原始配置在功能上等价
 * Requirements: 10.4 - 组件配置包含特殊字符或中文时，序列化过程正确处理编码
 * 
 * @param json JSON 字符串
 * @returns 页面配置对象，如果解析失败返回 null
 */
export function deserializeConfig(json: string): DiyPageConfig | null {
  try {
    const parsed = JSON.parse(json)
    
    // 验证并规范化配置
    return normalizeConfig(parsed)
  } catch (error) {
    console.error('Deserialization error:', error)
    return null
  }
}

/**
 * 规范化配置对象，确保所有必需字段存在
 * 
 * @param config 原始配置对象
 * @returns 规范化后的配置对象
 */
export function normalizeConfig(config: unknown): DiyPageConfig {
  if (!config || typeof config !== 'object') {
    return createEmptyConfig()
  }

  const rawConfig = config as Record<string, unknown>

  return {
    page: normalizePageSettings(rawConfig.page),
    components: normalizeComponents(rawConfig.components),
    footer: normalizeFooterConfig(rawConfig.footer)
  }
}

/**
 * 规范化页面设置
 */
function normalizePageSettings(page: unknown): PageSettings {
  if (!page || typeof page !== 'object') {
    return { ...defaultPageSettings }
  }

  const rawPage = page as Record<string, unknown>

  return {
    title: typeof rawPage.title === 'string' ? rawPage.title : defaultPageSettings.title,
    backgroundColor: typeof rawPage.backgroundColor === 'string' ? rawPage.backgroundColor : defaultPageSettings.backgroundColor,
    backgroundImage: typeof rawPage.backgroundImage === 'string' ? rawPage.backgroundImage : defaultPageSettings.backgroundImage,
    backgroundMode: isValidBackgroundMode(rawPage.backgroundMode) ? rawPage.backgroundMode : defaultPageSettings.backgroundMode
  }
}

/**
 * 检查背景模式是否有效
 */
function isValidBackgroundMode(mode: unknown): mode is 'cover' | 'contain' | 'repeat' {
  return mode === 'cover' || mode === 'contain' || mode === 'repeat'
}

/**
 * 规范化组件列表
 */
function normalizeComponents(components: unknown): DIYComponent[] {
  if (!Array.isArray(components)) {
    return []
  }

  return components
    .filter(isValidComponent)
    .map(normalizeComponent)
}

/**
 * 检查组件是否有效
 */
function isValidComponent(component: unknown): boolean {
  if (!component || typeof component !== 'object') {
    return false
  }

  const rawComponent = component as Record<string, unknown>
  
  return (
    typeof rawComponent.id === 'string' &&
    typeof rawComponent.type === 'string' &&
    typeof rawComponent.name === 'string' &&
    rawComponent.props !== undefined &&
    typeof rawComponent.props === 'object'
  )
}

/**
 * 规范化单个组件
 */
function normalizeComponent(component: unknown): DIYComponent {
  const rawComponent = component as Record<string, unknown>

  return {
    id: rawComponent.id as string,
    type: rawComponent.type as DIYComponent['type'],
    name: rawComponent.name as string,
    props: rawComponent.props as DIYComponent['props'],
    isHidden: typeof rawComponent.isHidden === 'boolean' ? rawComponent.isHidden : false
  }
}

/**
 * 规范化底部导航配置
 */
function normalizeFooterConfig(footer: unknown): FooterConfig {
  if (!footer || typeof footer !== 'object') {
    return { ...defaultFooterConfig }
  }

  const rawFooter = footer as Record<string, unknown>

  return {
    enabled: typeof rawFooter.enabled === 'boolean' ? rawFooter.enabled : defaultFooterConfig.enabled,
    style: isValidFooterStyle(rawFooter.style) ? rawFooter.style : defaultFooterConfig.style,
    backgroundColor: typeof rawFooter.backgroundColor === 'string' ? rawFooter.backgroundColor : defaultFooterConfig.backgroundColor,
    activeColor: typeof rawFooter.activeColor === 'string' ? rawFooter.activeColor : defaultFooterConfig.activeColor,
    inactiveColor: typeof rawFooter.inactiveColor === 'string' ? rawFooter.inactiveColor : defaultFooterConfig.inactiveColor,
    items: normalizeFooterItems(rawFooter.items)
  }
}

/**
 * 检查底部导航样式是否有效
 */
function isValidFooterStyle(style: unknown): style is 'default' | 'custom' {
  return style === 'default' || style === 'custom'
}

/**
 * 规范化底部导航项
 */
function normalizeFooterItems(items: unknown): FooterConfig['items'] {
  if (!Array.isArray(items)) {
    return [...defaultFooterConfig.items]
  }

  return items
    .filter(isValidFooterItem)
    .map(normalizeFooterItem)
}

/**
 * 检查底部导航项是否有效
 */
function isValidFooterItem(item: unknown): boolean {
  if (!item || typeof item !== 'object') {
    return false
  }

  const rawItem = item as Record<string, unknown>
  
  return (
    typeof rawItem.icon === 'string' &&
    typeof rawItem.text === 'string' &&
    typeof rawItem.link === 'string'
  )
}

/**
 * 规范化单个底部导航项
 */
function normalizeFooterItem(item: unknown): FooterConfig['items'][0] {
  const rawItem = item as Record<string, unknown>

  return {
    icon: rawItem.icon as string,
    activeIcon: typeof rawItem.activeIcon === 'string' ? rawItem.activeIcon : rawItem.icon as string,
    text: rawItem.text as string,
    link: rawItem.link as string
  }
}

/**
 * 创建空配置
 */
export function createEmptyConfig(): DiyPageConfig {
  return {
    page: { ...defaultPageSettings },
    components: [],
    footer: { ...defaultFooterConfig }
  }
}

/**
 * 深度比较两个配置是否等价
 * 用于验证序列化往返的正确性
 * 
 * @param config1 第一个配置
 * @param config2 第二个配置
 * @returns 是否等价
 */
export function configsAreEquivalent(config1: DiyPageConfig, config2: DiyPageConfig): boolean {
  // 比较页面设置
  if (!pageSettingsAreEquivalent(config1.page, config2.page)) {
    return false
  }

  // 比较组件列表
  if (!componentsAreEquivalent(config1.components, config2.components)) {
    return false
  }

  // 比较底部导航
  if (!footerConfigsAreEquivalent(config1.footer, config2.footer)) {
    return false
  }

  return true
}

/**
 * 比较页面设置是否等价
 */
function pageSettingsAreEquivalent(page1: PageSettings, page2: PageSettings): boolean {
  return (
    page1.title === page2.title &&
    page1.backgroundColor === page2.backgroundColor &&
    page1.backgroundImage === page2.backgroundImage &&
    page1.backgroundMode === page2.backgroundMode
  )
}

/**
 * 比较组件列表是否等价
 */
function componentsAreEquivalent(components1: DIYComponent[], components2: DIYComponent[]): boolean {
  if (components1.length !== components2.length) {
    return false
  }

  for (let i = 0; i < components1.length; i++) {
    if (!componentIsEquivalent(components1[i], components2[i])) {
      return false
    }
  }

  return true
}

/**
 * 比较单个组件是否等价
 */
function componentIsEquivalent(comp1: DIYComponent, comp2: DIYComponent): boolean {
  return (
    comp1.id === comp2.id &&
    comp1.type === comp2.type &&
    comp1.name === comp2.name &&
    comp1.isHidden === comp2.isHidden &&
    JSON.stringify(comp1.props) === JSON.stringify(comp2.props)
  )
}

/**
 * 比较底部导航配置是否等价
 */
function footerConfigsAreEquivalent(footer1: FooterConfig, footer2: FooterConfig): boolean {
  return (
    footer1.enabled === footer2.enabled &&
    footer1.style === footer2.style &&
    footer1.backgroundColor === footer2.backgroundColor &&
    footer1.activeColor === footer2.activeColor &&
    footer1.inactiveColor === footer2.inactiveColor &&
    JSON.stringify(footer1.items) === JSON.stringify(footer2.items)
  )
}

/**
 * 克隆配置（深拷贝）
 * 
 * @param config 原始配置
 * @returns 克隆后的配置
 */
export function cloneConfig(config: DiyPageConfig): DiyPageConfig {
  return deserializeConfig(serializeConfig(config))!
}

export default {
  serializeConfig,
  deserializeConfig,
  normalizeConfig,
  createEmptyConfig,
  configsAreEquivalent,
  cloneConfig
}
