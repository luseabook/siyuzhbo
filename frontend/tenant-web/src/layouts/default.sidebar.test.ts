import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import { createMemoryHistory, createRouter } from 'vue-router'

import { routes } from '@/router'
import DefaultLayout from './default.vue'

// 布局挂载时会拉取客诉统计（用于菜单角标），测试里隔离掉，避免真实网络请求
vi.mock('@/store/complaint', () => ({
  useComplaintStore: () => ({
    pendingCount: 0,
    fetchStatistics: vi.fn().mockResolvedValue(undefined),
    refreshUnreadCount: vi.fn().mockResolvedValue(undefined)
  })
}))

/**
 * 侧边栏渲染冒烟测试。
 *
 * menu.test.ts 校验的是「菜单定义 vs 路由」的数据一致性；
 * 这里再补一层运行时验证：用同一份 routes 把布局挂起来，确认
 *  1) 侧边栏能正常渲染（动态图标、两级分组、v-for 都没有运行时错误）
 *  2) 菜单文案全部来自路由 meta，没有退化成路由 path
 *  3) 页头标题与菜单高亮随路由正确变化（详情页此前是空白 + 不高亮）
 */
describe('租户端侧边栏', () => {
  async function mountSidebar(targetPath: string) {
    const router = createRouter({
      history: createMemoryHistory('/tenant/'),
      routes
    })
    await router.push(targetPath)
    await router.isReady()
    const wrapper = mount(DefaultLayout, {
      global: {
        plugins: [ElementPlus, createPinia(), router],
        // 与 main.ts 一致：图标全局注册
        components: { ...ElementPlusIconsVue },
        // 只关心侧边栏，不挂载具体业务页面，也不加载会发请求的通知组件
        stubs: { RouterView: true, NotificationIcon: true }
      }
    })
    return wrapper
  }

  it('渲染出分组与条目，且文案不出现 path 兜底', async () => {
    const wrapper = await mountSidebar('/dashboard')
    // el-sub-menu 的子项在 DOM 中但处于收起状态，textContent 仍可断言
    const text = wrapper.text().replace(/\s+/g, '')

    for (const expected of [
      '商品管理',
      '订单管理',
      '客诉管理',
      '直播管理',
      '分销管理',
      '财务管理',
      '营销中心',
      '物流管理',
      '门店管理',
      '数据统计',
      '内容管理',
      '消息管理',
      '店铺装修',
      '页面装修',
      '系统管理',
      '基础配置',
      '交易与支付',
      '账号与权限',
      '内容与工具'
    ]) {
      expect(text, `侧边栏缺少分组「${expected}」`).toContain(expected)
    }

    for (const expected of ['店铺设置', '角色权限', '操作日志', '素材管理', '万能表单', '满减满折', '退款审核', '用户反馈管理']) {
      expect(text, `侧边栏缺少菜单项「${expected}」`).toContain(expected)
    }

    // 菜单文案回退成路由 path，说明该路由缺 meta.title / meta.menuLabel
    expect(text, '存在回退成路由 path 的菜单文案').not.toMatch(/\/(dashboard|settings|marketing|diy)[a-z/-]*/)
  })

  it('页头标题与菜单高亮跟随路由（详情页指回列表页）', async () => {
    const wrapper = await mountSidebar('/order/detail/123')

    // 页头标题来自 meta.title，详情页也应有标题（此前是空白）
    expect(wrapper.find('.page-title').text()).toBe('订单详情')

    // 详情页自身不在菜单里，应高亮它所属的列表页
    const activeLabels = wrapper
      .findAll('li.el-menu-item')
      .filter(item => item.classes().includes('is-active'))
      .map(item => item.text())
    expect(activeLabels).toContain('订单列表')
  })

  it('装修编辑器等详情页同样能正确高亮与显示标题', async () => {
    const wrapper = await mountSidebar('/diy/editor/42')

    expect(wrapper.find('.page-title').text()).toBe('装修编辑器')
    const activeLabels = wrapper
      .findAll('li.el-menu-item')
      .filter(item => item.classes().includes('is-active'))
      .map(item => item.text())
    expect(activeLabels).toContain('首页')
  })
})
