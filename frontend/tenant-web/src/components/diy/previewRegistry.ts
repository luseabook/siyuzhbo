import { defineAsyncComponent } from 'vue'
import type { Component } from 'vue'
import { Grid, HomeFilled, ShoppingCart, User } from '@element-plus/icons-vue'

/**
 * 装修组件的预览组件映射（编辑器画布、预览弹窗、独立预览页共用）。
 *
 * key 使用编辑器内部写法（camelCase）；从接口拿到的数据请先用
 * fromWireComponents / fromWireType 归一化，再接 getPreviewComponent。
 * 此前这份映射在 editor.vue 与 PreviewDialog.vue 各写了一份且条目数不一致
 * （25 条 vs 17 条，PreviewDialog 缺 8 种），这里合并为唯一的 25 条超集。
 */
export const previewComponents: Record<string, Component> = {
  banner: defineAsyncComponent(() => import('./preview/BannerPreview.vue')),
  search: defineAsyncComponent(() => import('./preview/SearchPreview.vue')),
  notice: defineAsyncComponent(() => import('./preview/NoticePreview.vue')),
  title: defineAsyncComponent(() => import('./preview/TitlePreview.vue')),
  richText: defineAsyncComponent(() => import('./preview/RichTextPreview.vue')),
  imageAd: defineAsyncComponent(() => import('./preview/ImageAdPreview.vue')),
  productList: defineAsyncComponent(() => import('./preview/ProductListPreview.vue')),
  categoryNav: defineAsyncComponent(() => import('./preview/CategoryNavPreview.vue')),
  ranking: defineAsyncComponent(() => import('./preview/RankingPreview.vue')),
  coupon: defineAsyncComponent(() => import('./preview/CouponPreview.vue')),
  seckill: defineAsyncComponent(() => import('./preview/SeckillPreview.vue')),
  groupBuy: defineAsyncComponent(() => import('./preview/GroupBuyPreview.vue')),
  liveEntry: defineAsyncComponent(() => import('./preview/LivePreview.vue')),
  video: defineAsyncComponent(() => import('./preview/VideoPreview.vue')),
  magicCube: defineAsyncComponent(() => import('./preview/MagicCubePreview.vue')),
  navMenu: defineAsyncComponent(() => import('./preview/NavMenuPreview.vue')),
  tabNav: defineAsyncComponent(() => import('./preview/TabNavPreview.vue')),
  hotspot: defineAsyncComponent(() => import('./preview/HotspotPreview.vue')),
  signIn: defineAsyncComponent(() => import('./preview/SignInPreview.vue')),
  newsRoll: defineAsyncComponent(() => import('./preview/NewsRollPreview.vue')),
  userInfo: defineAsyncComponent(() => import('./preview/UserInfoPreview.vue')),
  floatService: defineAsyncComponent(() => import('./preview/FloatServicePreview.vue')),
  divider: defineAsyncComponent(() => import('./preview/DividerPreview.vue')),
  blank: defineAsyncComponent(() => import('./preview/BlankPreview.vue'))
}

export const footerIcons: Record<string, Component> = {
  home: HomeFilled,
  'home-fill': HomeFilled,
  category: Grid,
  'category-fill': Grid,
  cart: ShoppingCart,
  'cart-fill': ShoppingCart,
  user: User,
  'user-fill': User
}

export function getPreviewComponent(type: string): Component | null {
  return previewComponents[type] ?? null
}

export function getFooterIcon(icon: string): Component {
  return footerIcons[icon] ?? HomeFilled
}
