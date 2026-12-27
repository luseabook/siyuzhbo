// store/featureSwitch.js - 功能开关状态管理
// **Validates: Requirements 13.1, 13.2, 13.3, 13.4, 14.3, 14.4**

const REVIEW_HIDDEN_FEATURES = {
  live: true,
  commerce: true,
  distribution: true,
  seckill: true,
  combination: true,
  coupon: true,
  red_packet: true,
  video: true
}

function isReviewHiddenFeature(feature) {
  return REVIEW_HIDDEN_FEATURES[feature] === true
}

// 简化版功能开关 store，不依赖 mobx
const featureSwitchStore = {
  // 状态
  config: null,
  loading: false,
  loaded: false,

  // 计算属性
  get reviewMode() {
    return this.config && this.config.review_mode || false
  },

  get enableLive() {
    // 配置未加载完成时，默认隐藏直播（审核安全）
    if (!this.loaded || !this.config) return false
    if (this.reviewMode) return false
    return this.config.enable_live !== false
  },

  get enableCommerce() {
    // 配置未加载完成时默认隐藏下单/支付入口（审核安全）
    if (!this.loaded || !this.config) return false
    if (this.reviewMode) return false
    // 未显式开启时保持关闭，避免过审后自动露出购买入口
    return this.config.enable_commerce === true
  },

  get enableDistribution() {
    // 配置未加载完成时，默认隐藏分销（审核安全）
    if (!this.loaded || !this.config) return false
    if (this.reviewMode) return false
    return this.config.enable_distribution !== false
  },

  get enableCoupon() {
    // 配置未加载完成时，默认隐藏审核敏感能力
    if (!this.loaded || !this.config) return false
    if (this.reviewMode) return false
    return this.config.enable_coupon !== false
  },

  get enableRedPacket() {
    // 配置未加载完成时，默认隐藏审核敏感能力
    if (!this.loaded || !this.config) return false
    if (this.reviewMode) return false
    return this.config.enable_red_packet !== false
  },

  get enableVideo() {
    // 配置未加载完成时，默认隐藏审核敏感能力
    if (!this.loaded || !this.config) return false
    if (this.reviewMode) return false
    return this.config.enable_video !== false
  },

  // 新增：秒杀功能开关
  // 配置未加载完成时，默认隐藏审核敏感能力
  get enableSeckill() {
    if (!this.loaded || !this.config) return false
    if (this.reviewMode) return false
    return this.config.enable_seckill !== false
  },

  // 新增：拼团功能开关
  // 配置未加载完成时，默认隐藏审核敏感能力
  get enableCombination() {
    if (!this.loaded || !this.config) return false
    if (this.reviewMode) return false
    return this.config.enable_combination !== false
  },

  // 新增：积分功能开关
  get enableIntegral() {
    return !this.config || this.config.enable_integral !== false
  },

  // 新增：抽奖功能开关
  get enableLottery() {
    return !this.config || this.config.enable_lottery !== false
  },

  get enableFeedback() {
    return !this.config || this.config.enable_feedback !== false
  },

  get enableCustomerService() {
    return !this.config || this.config.enable_customer_service !== false
  },

  // Actions
  setConfig(config) {
    this.config = config
    this.loaded = true
  },

  setLoading(loading) {
    this.loading = loading
  },

  // 检查功能是否可用
  isEnabled(feature) {
    if (!this.loaded || !this.config) {
      return !isReviewHiddenFeature(feature)
    }

    // 审核模式下隐藏直播、交易、分销、秒杀、拼团、优惠券、红包、视频播放
    if (this.reviewMode && isReviewHiddenFeature(feature)) {
      return false
    }

    if (feature === 'commerce') {
      return this.config.enable_commerce === true
    }

    const featureKey = 'enable_' + feature
    return this.config[featureKey] !== false
  },

  // 加载配置
  async load() {
    if (this.loaded) return
    if (this._loadPromise) return this._loadPromise
    this.loading = true

    this._loadPromise = (async () => {
      try {
        const { get } = require('../services/request')
        const res = await get('/public/feature-switch')
        this.setConfig(res.data || res)
      } catch (e) {
        console.error('加载功能开关失败:', e)
        // 默认配置：审核敏感能力在配置失败时保持关闭，避免异常路径露出直播/视频界面
        this.setConfig({
          review_mode: false,
          enable_live: false,
          enable_commerce: false,
          enable_distribution: true,
          enable_coupon: true,
          enable_red_packet: true,
          enable_video: false,
          enable_seckill: false,
          enable_combination: false,
          enable_integral: true,
          enable_lottery: false,
          enable_feedback: true,
          enable_customer_service: true
        })
      } finally {
        this.loading = false
        this._loadPromise = null
      }
    })()

    return this._loadPromise
  }
}

module.exports = { featureSwitchStore, isReviewHiddenFeature }
