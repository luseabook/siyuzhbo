// config/api.js - API配置

// 环境配置
const ENV = {
  development: {
    baseURL: 'https://saas.1e1e.cn/api/v1',
    wsURL: 'wss://saas.1e1e.cn/ws',
    tenantID: ''
  },
  production: {
    baseURL: 'https://saas.1e1e.cn/api/v1',
    wsURL: 'wss://saas.1e1e.cn/ws',
    tenantID: ''
  }
}

// 当前环境 - 开发和生产都使用线上API
const currentEnv = 'production'

module.exports = {
  baseURL: ENV[currentEnv].baseURL,
  wsURL: ENV[currentEnv].wsURL,
  tenantID: ENV[currentEnv].tenantID,
  timeout: 30000,
  
  // API路径
  paths: {
    // 认证 (公开)
    auth: {
      login: '/auth/wx-login',
      refresh: '/auth/refresh'
    },
    // 用户 (需登录)
    user: {
      info: '/user',
      update: '/user/edit',
      bindSpread: '/user/bindSpread'
    },
    // 商品 (公开)
    product: {
      list: '/public/shop/products',
      detail: '/public/shop/products/:id',
      categories: '/public/shop/categories'
    },
    // 购物车 (需登录)
    cart: {
      list: '/member/cart',
      add: '/member/cart',
      update: '/member/cart/:id',
      delete: '/member/cart/:id'
    },
    // 订单 (需登录)
    order: {
      list: '/member/orders',
      detail: '/member/orders/:id',
      create: '/member/orders',
      pay: '/member/orders/:id/pay',
      cancel: '/member/orders/:id/cancel'
    },
    // 直播 (公开)
    live: {
      list: '/public/live/rooms',
      detail: '/user/live/rooms/:id',
      enter: '/user/live/rooms/:id/enter',
      playUrl: '/user/live/rooms/:id/play-url',
      products: '/user/live/rooms/:id/products',
      userStatus: '/user/live/rooms/:id/user-status'
    },
    // DIY页面 (公开)
    diy: {
      home: '/public/diy/home',
      theme: '/public/diy/theme',
      userCenter: '/public/diy/user-center',
      category: '/public/diy/category'
    },
    // 功能开关 (公开)
    featureSwitch: '/public/feature-switch',
    // 反馈 (需登录)
    feedback: {
      list: '/user/feedbacks',
      create: '/user/feedbacks',
      detail: '/user/feedbacks/:id'
    },
    // 分销 (需登录)
    distribution: {
      config: '/public/distribution/config',
      promoterInfo: '/member/promoter/info',
      apply: '/member/promoter/apply',
      commissions: '/member/promoter/commissions',
      team: '/member/promoter/team',
      withdraw: '/member/promoter/withdraw',
      withdraws: '/member/promoter/withdraws',
      shareStats: '/member/promoter/share-stats'
    },
    // 分享 (需登录)
    share: {
      record: '/member/share/record'
    },
    // 店铺 (公开)
    shop: {
      config: '/public/shop/config',
      customerService: '/public/shop/customer-service'
    },
    // 优惠券
    coupon: {
      list: '/public/coupons',
      detail: '/public/coupons/:id',
      claim: '/member/coupons/:id/claim',
      myCoupons: '/member/coupons',
      available: '/member/coupons/available',
      stats: '/member/coupons/stats'
    }
  }
}
