import { describe, expect, it } from 'vitest'
import type { RouteRecordRaw } from 'vue-router'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'

import router, { routes } from './index'
import {
  flattenMenuPaths,
  menuGroups,
  resolveMenu,
  resolveStandaloneMenu,
  standaloneMenuItems
} from './menu'

/**
 * 菜单与路由的一致性守卫。
 *
 * 背景：此前「侧边栏菜单」是 layouts/default.vue 里手写的 180 行，
 * 「路由」在 router/index.ts，「页面标题」又是另一份手写映射，
 * 三份文案各自漂移，并导致 11 个已上线页面没有任何菜单入口、
 * `/marketing/promotion` 被重复注册后其中一个页面永久不可达。
 *
 * 现在菜单结构来自 router/menu.ts，文案来自路由 meta.title / meta.menuLabel，
 * 下面这些断言保证新增页面时不会再次出现「路由加了但菜单忘了」或相反的情况。
 */

const layoutRecord = routes.find(record => record.path === '/')
const layoutChildren = (layoutRecord?.children ?? []) as RouteRecordRaw[]

function toFullPath(childPath: string): string {
  return childPath.startsWith('/') ? childPath : `/${childPath}`
}

const childRecords = layoutChildren.map(child => ({
  path: toFullPath(child.path),
  name: child.name ? String(child.name) : undefined,
  meta: child.meta ?? {},
  hasRedirect: Boolean(child.redirect)
}))

/** 有意不进菜单的页面（详情页 / 独立页 / 重定向 / 暂不开放） */
const hiddenChildPaths = childRecords.filter(record => record.meta.hidden).map(record => record.path)

const menuPaths = [...standaloneMenuItems, ...flattenMenuPaths()]

const getMeta = (path: string) => router.getRoutes().find(record => record.path === path)?.meta

describe('菜单与路由一致性', () => {
  it('每个菜单项都能解析到真实路由', () => {
    for (const path of menuPaths) {
      const resolved = router.resolve(path)
      expect(resolved.matched.length, `菜单项 ${path} 无法匹配到任何路由`).toBeGreaterThan(0)
      expect(String(resolved.name ?? ''), `菜单项 ${path} 未匹配到具名路由`).not.toBe('')
    }
  })

  it('每个菜单项都有非空文案', () => {
    const items = [
      ...resolveStandaloneMenu(getMeta),
      ...resolveMenu(getMeta).flatMap(group => [
        ...group.items,
        ...group.children.flatMap(sub => sub.items)
      ])
    ]
    expect(items.length).toBeGreaterThan(0)
    for (const item of items) {
      expect(item.title, `菜单项 ${item.path} 文案为空，请补 meta.title`).toBeTruthy()
      expect(item.title, `菜单项 ${item.path} 退回到了 path，说明缺少 meta.title`).not.toBe(item.path)
    }
  })

  it('菜单项不重复（同一个页面只允许一个入口）', () => {
    const duplicated = menuPaths.filter((path, index) => menuPaths.indexOf(path) !== index)
    expect(duplicated, `菜单中存在重复入口: ${duplicated.join(', ')}`).toEqual([])
  })

  it('同一分组内不能出现同名菜单项', () => {
    for (const group of resolveMenu(getMeta)) {
      const labels = [
        ...group.items.map(item => item.title),
        ...group.children.flatMap(sub => sub.items.map(item => item.title))
      ]
      const duplicated = labels.filter((label, index) => labels.indexOf(label) !== index)
      expect(duplicated, `分组「${group.label}」存在同名菜单项: ${duplicated.join(', ')}`).toEqual([])
    }
  })

  it('路由不存在重复注册的 path（重复注册会让其中一个页面不可达）', () => {
    const allPaths = [
      ...routes.map(record => record.path),
      ...childRecords.map(record => record.path)
    ]
    const duplicated = allPaths.filter((path, index) => allPaths.indexOf(path) !== index)
    expect(duplicated, `重复注册的路由: ${duplicated.join(', ')}`).toEqual([])
  })

  it('每个未隐藏的后台页面都有且只有一个菜单入口', () => {
    const visible = childRecords.filter(record => !record.meta.hidden)
    const missing = visible
      .filter(record => !menuPaths.includes(record.path))
      .map(record => `${record.path}(${record.name})`)
    expect(missing, `以下页面没有菜单入口（补进 menu.ts，或标记 meta.hidden）: ${missing.join(', ')}`).toEqual([])
  })

  it('不存在菜单里有、路由里没有的入口', () => {
    const known = new Set(childRecords.map(record => record.path))
    const orphan = menuPaths.filter(path => !known.has(path))
    expect(orphan, `菜单指向了不存在的路由: ${orphan.join(', ')}`).toEqual([])
  })

  it('每个分组都有条目，且分组 key 唯一', () => {
    const keys = menuGroups.map(group => group.key)
    expect(keys.filter((key, index) => keys.indexOf(key) !== index)).toEqual([])
    for (const group of menuGroups) {
      const count = (group.items?.length ?? 0) + (group.children?.length ?? 0)
      expect(count, `分组「${group.label}」没有任何条目`).toBeGreaterThan(0)
    }
  })

  it('详情页的 meta.activeMenu 指向真实菜单项（否则菜单不高亮）', () => {
    for (const record of childRecords) {
      if (!record.meta.activeMenu) continue
      expect(
        menuPaths,
        `${record.path} 的 activeMenu=${record.meta.activeMenu} 不是菜单项`
      ).toContain(record.meta.activeMenu)
    }
  })

  it('每个未隐藏页面都要有 meta.title，否则页头会空白', () => {
    for (const record of childRecords) {
      if (record.meta.hidden || record.hasRedirect) continue
      expect(record.meta.title, `${record.path} 缺少 meta.title`).toBeTruthy()
    }
  })

  it('隐藏项必须显式声明，避免页面静默消失', () => {
    // 这里只做数量兜底：隐藏项应该都是详情页/重定向/明确下线的功能
    for (const path of hiddenChildPaths) {
      expect(path).toMatch(/\/:[a-zA-Z]+|^\/(live\/coupon|distribution\/commission-policy)$/)
    }
  })

  it('分组图标必须是真实存在的 Element Plus 图标（写错会静默不显示）', () => {
    for (const group of menuGroups) {
      expect(
        Object.keys(ElementPlusIconsVue),
        `分组「${group.label}」的图标 ${group.icon} 不存在`
      ).toContain(group.icon)
    }
  })

  it('原先没有菜单入口的页面都已挂到菜单上', () => {
    // 这批页面此前只能靠首页快捷入口或页面间跳转到达
    const previouslyUnreachable = [
      '/refund/list',
      '/after-sale/list',
      '/live/statistics',
      '/message/list',
      '/message/sms',
      '/content/articles',
      '/content/categories',
      '/content/agreement',
      '/finance/overview',
      '/finance/recharge',
      '/feedback/list'
    ]
    for (const path of previouslyUnreachable) {
      expect(menuPaths, `${path} 又失去菜单入口了`).toContain(path)
    }
  })

  it('重名路由拆分后两个页面都在菜单里可达', () => {
    // /marketing/promotion 曾被 PromotionList 与 promotion.vue 重复注册，
    // 导致「满减满折」永久不可达
    expect(menuPaths).toContain('/marketing/promotion')
    expect(menuPaths).toContain('/marketing/full-reduction')
    expect(router.resolve('/marketing/promotion').name).toBe('PromotionList')
    expect(router.resolve('/marketing/full-reduction').name).toBe('PromotionManage')
  })

  it('系统管理按用途分组，不再是 11 项平铺', () => {
    const settings = menuGroups.find(group => group.key === 'settings')

    expect(settings?.label).toBe('系统管理')
    expect(settings?.children?.map(sub => sub.label)).toEqual([
      '基础配置',
      '交易与支付',
      '账号与权限',
      '内容与工具'
    ])
    // 全部条目都收进了子分组，分组本身不再有直属条目
    expect(settings?.items ?? []).toEqual([])

    const subItems = settings?.children?.flatMap(sub => sub.items) ?? []
    expect(subItems).toHaveLength(10)
    expect(new Set(subItems).size).toBe(subItems.length)
  })

  it('短信通道与短信模板归在同一个分组（此前分散、模板还不可达）', () => {
    const group = menuGroups.find(menuGroup => (menuGroup.items ?? []).includes('/settings/sms'))

    expect(group, '短信通道配置不在任何分组里').toBeTruthy()
    expect(group?.items, '短信模板管理应与短信通道配置同组').toContain('/message/sms')
    expect(group?.items, '站内信管理应与短信配置同组').toContain('/message/list')
  })
})
