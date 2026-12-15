import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

export const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录' }
  },
  // 独立页面 - 无布局框架
  {
    path: '/live/screen/:roomId',
    name: 'LiveScreen',
    component: () => import('@/views/live/screen.vue'),
    meta: { title: '直播中控', standalone: true }
  },
  // 装修页面独立预览：编辑器的「扫码预览 / 在新窗口打开」指向这里
  // （此前指向 h5-web 的 /h5/preview，而该页面并不存在）
  {
    path: '/diy/preview/:id',
    name: 'DiyPreview',
    component: () => import('@/views/diy/preview.vue'),
    meta: { title: '页面预览', standalone: true, hidden: true }
  },
  {
    path: '/',
    component: () => import('@/layouts/default.vue'),
    redirect: '/dashboard',
    children: [
      // 页面文案（页头 + 菜单）以 meta.title 为准；meta.menuLabel 仅在菜单需要更短文案时覆盖。
      // 菜单的分组与排序在 src/router/menu.ts，二者由 menu.test.ts 强制保持一致。
      { path: 'dashboard', name: 'Dashboard', component: () => import('@/views/dashboard/index.vue'), meta: { title: '首页工作台' } },
      // 商品管理
      { path: 'product/list', name: 'ProductList', component: () => import('@/views/product/list.vue'), meta: { title: '商品列表' } },
      { path: 'product/category', name: 'ProductCategory', component: () => import('@/views/product/category.vue'), meta: { title: '商品分类' } },
      // 订单管理
      { path: 'order/list', name: 'OrderList', component: () => import('@/views/order/list.vue'), meta: { title: '订单列表' } },
      { path: 'order/detail/:id', name: 'OrderDetail', component: () => import('@/views/order/detail.vue'), meta: { title: '订单详情', hidden: true, activeMenu: '/order/list' } },
      { path: 'order/aftersale', name: 'OrderAfterSale', component: () => import('@/views/order/aftersale.vue'), meta: { title: '退款审核' } },
      // 退款管理
      { path: 'refund/list', name: 'RefundList', component: () => import('@/views/refund/list.vue'), meta: { title: '退款列表' } },
      // 售后管理
      { path: 'after-sale/list', name: 'AfterSaleList', component: () => import('@/views/afterSale/list.vue'), meta: { title: '售后管理' } },
      // 直播管理
      { path: 'live/list', name: 'LiveList', component: () => import('@/views/live/list.vue'), meta: { title: '直播间列表' } },
      { path: 'live/robot', name: 'RobotList', component: () => import('@/views/live/robot.vue'), meta: { title: '机器人库管理', menuLabel: '机器人库' } },
      { path: 'live/reward', name: 'WatchRewardList', component: () => import('@/views/live/reward.vue'), meta: { title: '观看奖励管理', menuLabel: '观看奖励' } },
      { path: 'live/playback', name: 'PlaybackList', component: () => import('@/views/live/playback.vue'), meta: { title: '录播管理' } },
      { path: 'live/statistics', name: 'LiveStatistics', component: () => import('@/views/live/statistics.vue'), meta: { title: '直播统计' } },
      { path: 'live/red-packet', name: 'RedPacketList', component: () => import('@/views/live/red-packet.vue'), meta: { title: '红包管理' } },
      { path: 'live/push-logs', name: 'PushLogs', component: () => import('@/views/live/push-logs.vue'), meta: { title: '推流日志' } },
      { path: 'live/push-logs/:id', name: 'PushLogDetail', component: () => import('@/views/live/PushLogDetail.vue'), meta: { title: '推流日志详情', hidden: true, activeMenu: '/live/push-logs' } },
      { path: 'live/push-data', name: 'PushData', component: () => import('@/views/live/push-data.vue'), meta: { title: '推流数据', menuLabel: '流量统计' } },
      // 与营销中心「优惠券管理」是同一个组件，保留重定向避免旧链接失效
      { path: 'live/coupon', redirect: '/marketing/coupon', meta: { title: '优惠券管理', hidden: true } },
      // 用户管理
      { path: 'user/member', name: 'MemberList', component: () => import('@/views/user/member.vue'), meta: { title: '会员列表' } },
      { path: 'user/member/:id', name: 'MemberDetail', component: () => import('@/views/user/MemberDetail.vue'), meta: { title: '会员详情', hidden: true, activeMenu: '/user/member' } },
      { path: 'user/tag', name: 'TagManager', component: () => import('@/views/user/TagManager.vue'), meta: { title: '标签管理' } },
      // 消息管理
      { path: 'message/list', name: 'MessageList', component: () => import('@/views/message/list.vue'), meta: { title: '站内信管理' } },
      { path: 'message/sms', name: 'SmsTemplateList', component: () => import('@/views/message/sms.vue'), meta: { title: '短信模板管理' } },
      // 分销管理
      { path: 'distribution/overview', name: 'DistributionOverview', component: () => import('@/views/distribution/overview.vue'), meta: { title: '分销统计' } },
      { path: 'distribution/config', name: 'DistributionConfig', component: () => import('@/views/distribution/config.vue'), meta: { title: '分销配置' } },
      { path: 'distribution/promoter', name: 'PromoterList', component: () => import('@/views/distribution/promoter.vue'), meta: { title: '推广员列表' } },
      { path: 'distribution/promoter/:id', name: 'PromoterDetail', component: () => import('@/views/distribution/promoter-detail.vue'), meta: { title: '推广员详情', hidden: true, activeMenu: '/distribution/promoter' } },
      { path: 'distribution/level', name: 'PromoterLevelList', component: () => import('@/views/distribution/level.vue'), meta: { title: '推广员等级' } },
      { path: 'distribution/order', name: 'PromotionOrderList', component: () => import('@/views/distribution/order.vue'), meta: { title: '推广订单' } },
      { path: 'distribution/commission', name: 'DistributionCommission', component: () => import('@/views/distribution/commission.vue'), meta: { title: '佣金记录' } },
      { path: 'distribution/withdraw', name: 'DistributionWithdraw', component: () => import('@/views/distribution/withdraw.vue'), meta: { title: '分销提现' } },
      { path: 'distribution/spread-customer', name: 'SpreadCustomer', component: () => import('@/views/distribution/spread-customer.vue'), meta: { title: '推广客户' } },
      // 暂时不在菜单中开放
      { path: 'distribution/commission-policy', name: 'CommissionPolicy', component: () => import('@/views/distribution/commission-policy.vue'), meta: { title: '分佣政策', hidden: true } },
      { path: 'distribution/rebind-log', name: 'RebindLog', component: () => import('@/views/distribution/rebind-log.vue'), meta: { title: '换绑日志' } },
      // 数据统计
      { path: 'statistic/sales', name: 'SalesStatistic', component: () => import('@/views/statistic/sales.vue'), meta: { title: '销售统计' } },
      { path: 'statistic/user', name: 'UserStatistic', component: () => import('@/views/statistic/user.vue'), meta: { title: '用户统计' } },
      { path: 'statistic/product', name: 'ProductStatistic', component: () => import('@/views/statistic/product.vue'), meta: { title: '商品统计' } },
      { path: 'statistic/transaction', name: 'TransactionStatistic', component: () => import('@/views/statistic/transaction.vue'), meta: { title: '交易统计' } },
      { path: 'statistic/order', name: 'OrderStatistic', component: () => import('@/views/statistic/order.vue'), meta: { title: '订单统计' } },
      // 物流管理
      { path: 'logistics/express', name: 'ExpressList', component: () => import('@/views/logistics/express.vue'), meta: { title: '快递公司管理', menuLabel: '快递公司' } },
      { path: 'logistics/freight', name: 'FreightTemplateList', component: () => import('@/views/logistics/freight.vue'), meta: { title: '运费模板管理', menuLabel: '运费模板' } },
      // 店铺装修
      { path: 'diy/templates', name: 'DiyTemplates', component: () => import('@/views/diy/templates.vue'), meta: { title: '首页装修', menuLabel: '首页' } },
      { path: 'diy/editor/:id', name: 'DiyEditor', component: () => import('@/views/diy/editor.vue'), meta: { title: '装修编辑器', hidden: true, activeMenu: '/diy/templates' } },
      { path: 'diy/theme', name: 'DiyTheme', component: () => import('@/views/diy/theme.vue'), meta: { title: '主题风格' } },
      { path: 'diy/category', name: 'DiyCategory', component: () => import('@/views/diy/category.vue'), meta: { title: '商品分类装修', menuLabel: '商品分类' } },
      { path: 'diy/user-center', name: 'DiyUserCenter', component: () => import('@/views/diy/user-center.vue'), meta: { title: '个人中心装修', menuLabel: '个人中心' } },
      { path: 'diy/product-detail', name: 'DiyProductDetail', component: () => import('@/views/diy/product-detail.vue'), meta: { title: '商品详情装修', menuLabel: '商品详情' } },
      { path: 'diy/floating-menu', name: 'DiyFloatingMenu', component: () => import('@/views/diy/floating-menu.vue'), meta: { title: '悬浮菜单' } },
      // 内容管理
      { path: 'content/articles', name: 'ArticleList', component: () => import('@/views/content/ArticleList.vue'), meta: { title: '文章管理' } },
      { path: 'content/categories', name: 'ArticleCategoryList', component: () => import('@/views/content/ArticleCategoryList.vue'), meta: { title: '文章分类管理' } },
      { path: 'content/agreement', name: 'AgreementConfig', component: () => import('@/views/content/AgreementConfig.vue'), meta: { title: '协议管理' } },
      // 财务管理
      { path: 'finance/overview', name: 'FinanceOverview', component: () => import('@/views/finance/BillList.vue'), meta: { title: '财务统计' } },
      { path: 'finance/capital-flow', name: 'CapitalFlowList', component: () => import('@/views/finance/CapitalFlowList.vue'), meta: { title: '资金流水' } },
      { path: 'finance/commission', name: 'CommissionList', component: () => import('@/views/finance/CommissionList.vue'), meta: { title: '佣金管理' } },
      { path: 'finance/withdraw', name: 'WithdrawList', component: () => import('@/views/finance/WithdrawList.vue'), meta: { title: '提现管理' } },
      { path: 'finance/recharge', name: 'RechargeList', component: () => import('@/views/finance/RechargeList.vue'), meta: { title: '充值记录' } },
      // 营销中心
      { path: 'marketing/coupon', name: 'CouponList', component: () => import('@/views/marketing/CouponList.vue'), meta: { title: '优惠券管理' } },
      { path: 'marketing/promotion', name: 'PromotionList', component: () => import('@/views/marketing/PromotionList.vue'), meta: { title: '促销活动管理', menuLabel: '促销活动' } },
      { path: 'marketing/seckill', name: 'SeckillList', component: () => import('@/views/marketing/SeckillList.vue'), meta: { title: '秒杀活动管理', menuLabel: '秒杀活动' } },
      { path: 'marketing/combination', name: 'CombinationList', component: () => import('@/views/marketing/CombinationList.vue'), meta: { title: '拼团活动管理', menuLabel: '拼团活动' } },
      // 系统设置
      { path: 'settings/shop', name: 'ShopSettings', component: () => import('@/views/settings/ShopConfig.vue'), meta: { title: '店铺设置' } },
      { path: 'settings/miniprogram', name: 'MiniProgramConfig', component: () => import('@/views/settings/MiniProgramConfig.vue'), meta: { title: '小程序配置', menuIcon: 'Iphone' } },
      { path: 'settings/payment', name: 'PaymentSettings', component: () => import('@/views/settings/PaymentConfig.vue'), meta: { title: '支付配置' } },
      { path: 'settings/feature-switch', name: 'FeatureSwitchConfig', component: () => import('@/views/settings/featureSwitch.vue'), meta: { title: '功能开关配置', menuLabel: '功能开关' } },
      { path: 'settings/operator', name: 'OperatorList', component: () => import('@/views/settings/operator-list.vue'), meta: { title: '操作员管理' } },
      { path: 'settings/role', name: 'RolePermission', component: () => import('@/views/settings/role-permission.vue'), meta: { title: '角色权限' } },
      // 用户反馈管理
      { path: 'feedback/list', name: 'FeedbackList', component: () => import('@/views/feedback/FeedbackList.vue'), meta: { title: '用户反馈管理' } },
      // 客诉管理
      { path: 'complaint', name: 'ComplaintList', component: () => import('@/views/complaint/index.vue'), meta: { title: '投诉列表' } },
      { path: 'complaint/dashboard', name: 'ComplaintDashboard', component: () => import('@/views/complaint/dashboard.vue'), meta: { title: '客诉统计' } },
      { path: 'complaint/:id', name: 'ComplaintDetail', component: () => import('@/views/complaint/detail.vue'), meta: { title: '投诉详情', hidden: true, activeMenu: '/complaint' } },
      // 客服管理 - 暂时禁用
      // { path: 'service/workbench', name: 'ServiceWorkbench', component: () => import('@/views/service/ServiceWorkbench.vue'), meta: { title: '客服工作台', icon: 'Headset' } },
      // ===== 第一批次新增模块 =====
      // 积分体系
      { path: 'member/points-settings', name: 'PointsSettings', component: () => import('@/views/member/PointsSettings.vue'), meta: { title: '积分配置' } },
      { path: 'member/points-detail', name: 'PointsDetail', component: () => import('@/views/member/PointsDetail.vue'), meta: { title: '积分明细' } },
      // 交易设置
      { path: 'settings/trade', name: 'TradeSettings', component: () => import('@/views/settings/TradeSettings.vue'), meta: { title: '交易设置' } },
      // 短信多通道
      { path: 'settings/sms', name: 'SMSConfig', component: () => import('@/views/settings/SMSConfig.vue'), meta: { title: '短信通道配置' } },
      // ===== 第二批次新增模块 =====
      // 营销中心
      { path: 'marketing/center', name: 'MarketingCenter', component: () => import('@/views/marketing/MarketingCenter.vue'), meta: { title: '营销中心', menuLabel: '营销总览' } },
      { path: 'marketing/sign-in', name: 'SignInConfig', component: () => import('@/views/marketing/SignInConfig.vue'), meta: { title: '签到有礼' } },
      { path: 'marketing/points-mall', name: 'PointsMall', component: () => import('@/views/marketing/PointsMall.vue'), meta: { title: '积分商城' } },
      { path: 'marketing/task-center', name: 'TaskCenter', component: () => import('@/views/marketing/TaskCenter.vue'), meta: { title: '任务中心' } },
      // ===== 第三批次新增模块 =====
      // 门店O2O
      { path: 'store/list', name: 'StoreList', component: () => import('@/views/store/StoreList.vue'), meta: { title: '门店管理', menuLabel: '门店列表' } },
      { path: 'store/clerks', name: 'ClerkList', component: () => import('@/views/store/ClerkList.vue'), meta: { title: '店员管理' } },
      { path: 'store/verifications', name: 'VerificationRecord', component: () => import('@/views/store/VerificationRecord.vue'), meta: { title: '核销记录' } },
      // ===== 第四批次新增模块 =====
      { path: 'marketing/bargain', name: 'BargainActivity', component: () => import('@/views/marketing/BargainActivity.vue'), meta: { title: '砍价活动' } },
      { path: 'marketing/presale', name: 'PresaleActivity', component: () => import('@/views/marketing/PresaleActivity.vue'), meta: { title: '预售活动' } },
      { path: 'marketing/lottery', name: 'LotteryActivity', component: () => import('@/views/marketing/LotteryActivity.vue'), meta: { title: '抽奖活动', menuLabel: '转盘抽奖' } },
      { path: 'logistics/waybill', name: 'WaybillConfig', component: () => import('@/views/logistics/WaybillConfig.vue'), meta: { title: '电子面单' } },
      { path: 'settings/form', name: 'FormManager', component: () => import('@/views/settings/FormManager.vue'), meta: { title: '万能表单' } },
      // ===== P0 升级模块 =====
      { path: 'settings/operation-log', name: 'OperationLog', component: () => import('@/views/settings/operation-log.vue'), meta: { title: '操作日志' } },
      { path: 'settings/attachment', name: 'AttachmentManager', component: () => import('@/views/settings/attachment.vue'), meta: { title: '素材管理' } },
      // 满减/满折促销（原与上方 marketing/promotion 重名注册，导致本页不可达）
      { path: 'marketing/full-reduction', name: 'PromotionManage', component: () => import('@/views/marketing/promotion.vue'), meta: { title: '满减满折' } },
      { path: 'marketing/newcomer', name: 'NewcomerBenefit', component: () => import('@/views/marketing/newcomer.vue'), meta: { title: '新人专享' } },
    ]
  }
]

const router = createRouter({
  history: createWebHistory('/tenant/'),
  routes
})

// 路由守卫 - 检查登录状态
router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('tenant_token')
  
  if (to.path === '/login') {
    // 已登录时访问登录页，跳转到首页
    if (token) {
      next('/dashboard')
    } else {
      next()
    }
  } else {
    // 未登录时访问其他页面，跳转到登录页
    if (!token) {
      next('/login')
    } else {
      next()
    }
  }
})

export default router
