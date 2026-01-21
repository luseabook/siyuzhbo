// store/shop.js - 店铺配置状态管理

// 简化版店铺 store，不依赖 mobx
const shopStore = {
  // 状态
  config: null,
  loading: false,
  loaded: false,

  // 计算属性
  get shopName() {
    return (this.config && this.config.shop_name) || '我的店铺'
  },

  get slogan() {
    return (this.config && this.config.shop_slogan) || '精选好物 品质购物'
  },

  get logo() {
    return (this.config && this.config.shop_logo) || '/assets/images/logo.png'
  },

  get customerService() {
    return (this.config && this.config.customer_service) || null
  },

  // Actions
  setConfig(config) {
    this.config = config
    this.loaded = true
  },

  setLoading(loading) {
    this.loading = loading
  },

  // 加载配置
  async load() {
    if (this.loading) return
    this.loading = true

    try {
      const { get } = require('../services/request')
      const res = await get('/public/shop/config')
      this.setConfig(res.data || res)
    } catch (e) {
      console.error('加载店铺配置失败:', e)
    } finally {
      this.loading = false
    }
  }
}

module.exports = { shopStore }
