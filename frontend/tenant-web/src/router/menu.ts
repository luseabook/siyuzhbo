/**
 * 租户端后台侧边栏菜单的**唯一定义源**。
 *
 * 这里只描述「信息架构」：分组、分组图标、分组顺序、以及分组下条目的顺序。
 * 条目的文案与图标来自路由 meta（`meta.menuLabel ?? meta.title`、`meta.menuIcon`），
 * 因此新增/改名/下线页面只需改路由，菜单会自动同步：
 *
 *   - 改页面名字    -> 改 router/index.ts 的 meta.title
 *   - 改菜单短文案  -> 改 router/index.ts 的 meta.menuLabel
 *   - 调整归属/排序 -> 改本文件的 menuGroups
 *
 * 不再存在「手写菜单 + 路由 meta + 页面标题映射」三份需要同时维护的文案。
 * 双向覆盖由 src/router/menu.test.ts 强制保证：
 * 每个菜单项都必须是真实路由，且每个未标记 meta.hidden 的后台页面都必须有且只有一个菜单入口。
 */

export interface MenuSubGroup {
  /** el-sub-menu 的 index，需全局唯一 */
  key: string
  label: string
  /** 路由 path 列表，顺序即菜单顺序 */
  items: string[]
}

export interface MenuGroup {
  /** el-sub-menu 的 index，需全局唯一 */
  key: string
  label: string
  /** 全局注册的 Element Plus 图标组件名 */
  icon: string
  /**
   * 分组直属条目。渲染顺序为：children 先，items 后
   * （店铺装修即「页面装修」子分组在前、主题风格/悬浮菜单在后）。
   */
  items?: string[]
  /** 二级分组，仅用于「店铺装修 -> 页面装修」这类需要再分一层的场景 */
  children?: MenuSubGroup[]
}

export const menuGroups: MenuGroup[] = [
  {
    key: 'product',
    label: '商品管理',
    icon: 'Goods',
    items: ['/product/list', '/product/category']
  },
  {
    key: 'order',
    label: '订单管理',
    icon: 'Document',
    items: [
      '/order/list',
      // 真实的售后工单页（退款单 -> 确认收货/换货发货）
      '/after-sale/list',
      // 退款单列表（含各状态统计）
      '/refund/list',
      // 退款单审核（原菜单把它错标为「售后管理」）
      '/order/aftersale'
    ]
  },
  {
    key: 'complaint',
    label: '客诉管理',
    icon: 'Warning',
    items: ['/complaint', '/complaint/dashboard', '/feedback/list']
  },
  {
    key: 'live',
    label: '直播管理',
    icon: 'VideoCamera',
    items: [
      '/live/list',
      '/live/robot',
      '/live/reward',
      '/live/red-packet',
      '/live/playback',
      '/live/statistics',
      '/live/push-logs',
      '/live/push-data'
    ]
  },
  {
    key: 'user',
    label: '用户管理',
    icon: 'User',
    items: ['/user/member', '/user/tag', '/member/points-settings', '/member/points-detail']
  },
  {
    key: 'distribution',
    label: '分销管理',
    icon: 'Share',
    items: [
      '/distribution/overview',
      '/distribution/config',
      '/distribution/promoter',
      '/distribution/spread-customer',
      '/distribution/level',
      '/distribution/order',
      '/distribution/commission',
      '/distribution/withdraw',
      '/distribution/rebind-log'
    ]
  },
  {
    key: 'finance',
    label: '财务管理',
    icon: 'Wallet',
    items: [
      '/finance/overview',
      '/finance/capital-flow',
      '/finance/commission',
      '/finance/withdraw',
      '/finance/recharge'
    ]
  },
  {
    key: 'marketing',
    label: '营销中心',
    icon: 'Present',
    items: [
      '/marketing/center',
      '/marketing/coupon',
      '/marketing/promotion',
      '/marketing/full-reduction',
      '/marketing/seckill',
      '/marketing/combination',
      '/marketing/sign-in',
      '/marketing/points-mall',
      '/marketing/task-center',
      '/marketing/bargain',
      '/marketing/presale',
      '/marketing/lottery',
      '/marketing/newcomer'
    ]
  },
  {
    key: 'logistics',
    label: '物流管理',
    icon: 'Van',
    items: ['/logistics/express', '/logistics/freight', '/logistics/waybill']
  },
  {
    key: 'store',
    label: '门店管理',
    icon: 'OfficeBuilding',
    items: ['/store/list', '/store/clerks', '/store/verifications']
  },
  {
    key: 'statistic',
    label: '数据统计',
    icon: 'DataLine',
    items: [
      '/statistic/product',
      '/statistic/transaction',
      '/statistic/order',
      '/statistic/sales',
      '/statistic/user'
    ]
  },
  {
    key: 'content',
    label: '内容管理',
    icon: 'Tickets',
    items: ['/content/articles', '/content/categories', '/content/agreement']
  },
  {
    key: 'message',
    label: '消息管理',
    icon: 'Bell',
    // 短信通道配置原本平铺在「系统管理」里，与短信模板分散在两组，
    // 租户要配短信得跑两个地方，这里统一收到消息管理下
    items: ['/message/list', '/message/sms', '/settings/sms']
  },
  {
    key: 'diy',
    label: '店铺装修',
    icon: 'Brush',
    children: [
      {
        key: 'diy-pages',
        label: '页面装修',
        items: ['/diy/templates', '/diy/category', '/diy/user-center', '/diy/product-detail']
      }
    ],
    items: ['/diy/theme', '/diy/floating-menu']
  },
  {
    key: 'settings',
    label: '系统管理',
    icon: 'Setting',
    // 原来 11 项平铺在一个分组里，认知负荷过高；
    // 现按用途分 4 组，顺序按「开店必经链路 -> 权限审计 -> 内容工具」排列
    children: [
      {
        key: 'settings-basic',
        label: '基础配置',
        items: ['/settings/shop', '/settings/miniprogram', '/settings/feature-switch']
      },
      {
        key: 'settings-trade',
        label: '交易与支付',
        items: ['/settings/payment', '/settings/trade']
      },
      {
        key: 'settings-account',
        label: '账号与权限',
        items: ['/settings/operator', '/settings/role', '/settings/operation-log']
      },
      {
        key: 'settings-tools',
        label: '内容与工具',
        items: ['/settings/attachment', '/settings/form']
      }
    ]
  }
]

/** 侧边栏顶部不参与分组的独立入口 */
export const standaloneMenuItems: string[] = ['/dashboard']

/** 展平所有分组内的路由 path（用于一致性校验） */
export function flattenMenuPaths(groups: MenuGroup[] = menuGroups): string[] {
  const paths: string[] = []
  for (const group of groups) {
    for (const sub of group.children ?? []) {
      paths.push(...sub.items)
    }
    paths.push(...(group.items ?? []))
  }
  return paths
}

/** 菜单渲染所需的 meta 字段（避免本模块依赖 vue-router） */
export interface MenuRouteMetaLike {
  title?: string
  menuLabel?: string
  menuIcon?: string
}

export interface ResolvedMenuItem {
  path: string
  title: string
  icon?: string
}

export interface ResolvedSubGroup {
  key: string
  label: string
  items: ResolvedMenuItem[]
}

export interface ResolvedMenuGroup {
  key: string
  label: string
  icon: string
  items: ResolvedMenuItem[]
  children: ResolvedSubGroup[]
}

/**
 * 把菜单定义与路由 meta 合成渲染树。
 * 文案优先级：meta.menuLabel > meta.title > path（保证菜单绝不会出现空白项）。
 */
export function resolveMenuItem(
  path: string,
  getMeta: (path: string) => MenuRouteMetaLike | undefined
): ResolvedMenuItem {
  const meta = getMeta(path)
  return {
    path,
    title: meta?.menuLabel || meta?.title || path,
    icon: meta?.menuIcon
  }
}

export function resolveMenu(
  getMeta: (path: string) => MenuRouteMetaLike | undefined,
  groups: MenuGroup[] = menuGroups
): ResolvedMenuGroup[] {
  return groups.map(group => ({
    key: group.key,
    label: group.label,
    icon: group.icon,
    items: (group.items ?? []).map(path => resolveMenuItem(path, getMeta)),
    children: (group.children ?? []).map(sub => ({
      key: sub.key,
      label: sub.label,
      items: sub.items.map(path => resolveMenuItem(path, getMeta))
    }))
  }))
}

export function resolveStandaloneMenu(
  getMeta: (path: string) => MenuRouteMetaLike | undefined,
  paths: string[] = standaloneMenuItems
): ResolvedMenuItem[] {
  return paths.map(path => resolveMenuItem(path, getMeta))
}
