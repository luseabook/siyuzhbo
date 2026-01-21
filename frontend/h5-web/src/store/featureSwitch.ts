import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { publicGet } from '../utils/request'

/**
 * Feature switch configuration interface
 * Requirements 16.1-16.7: Feature switch for mini program review mode
 */
export interface FeatureSwitchConfig {
  review_mode: boolean           // 审核模式开关
  enable_live: boolean           // 直播功能开关
  enable_distribution: boolean   // 分销功能开关
  enable_coupon: boolean         // 优惠券功能开关
  enable_red_packet: boolean     // 红包功能开关
  enable_seckill: boolean        // 秒杀功能开关
  enable_combination: boolean    // 拼团功能开关
  enable_bargain: boolean        // 砍价功能开关
  enable_integral: boolean       // 积分商城开关
  enable_lottery: boolean        // 抽奖功能开关
  enable_promotion: boolean      // 促销活动开关
  enable_newcomer: boolean       // 新人专享开关
  enable_customer_service: boolean // 客服功能开关
  enable_feedback: boolean       // 反馈功能开关
}

// Default config with all features enabled
const defaultConfig: FeatureSwitchConfig = {
  review_mode: false,
  enable_live: true,
  enable_distribution: true,
  enable_coupon: true,
  enable_red_packet: true,
  enable_seckill: true,
  enable_combination: true,
  enable_bargain: true,
  enable_integral: true,
  enable_lottery: true,
  enable_promotion: true,
  enable_newcomer: true,
  enable_customer_service: true,
  enable_feedback: true
}

/**
 * Feature switch store
 * Requirements 16.5, 16.6: Real-time update and return feature switch config
 */
export const useFeatureSwitchStore = defineStore('featureSwitch', () => {
  // State
  const config = ref<FeatureSwitchConfig>({ ...defaultConfig })
  const loaded = ref(false)
  const loading = ref(false)

  // Computed - convenience getters for each feature
  // 审核模式开启时，自动隐藏直播和分销功能
  const isReviewMode = computed(() => config.value.review_mode)
  const enableLive = computed(() => !config.value.review_mode && config.value.enable_live)
  const enableDistribution = computed(() => !config.value.review_mode && config.value.enable_distribution)
  const enableCoupon = computed(() => config.value.enable_coupon)
  const enableRedPacket = computed(() => config.value.enable_red_packet)
  const enableSeckill = computed(() => config.value.enable_seckill)
  const enableCombination = computed(() => config.value.enable_combination)
  const enableBargain = computed(() => config.value.enable_bargain)
  const enableIntegral = computed(() => config.value.enable_integral)
  const enableLottery = computed(() => config.value.enable_lottery)
  const enablePromotion = computed(() => config.value.enable_promotion)
  const enableNewcomer = computed(() => config.value.enable_newcomer)
  const enableCustomerService = computed(() => config.value.enable_customer_service)
  const enableFeedback = computed(() => config.value.enable_feedback)

  /**
   * Fetch feature switch config from server
   * Requirements 16.6: Return current review mode status and feature switch list
   */
  const fetchConfig = async (): Promise<FeatureSwitchConfig> => {
    if (loading.value) {
      // Wait for existing request to complete
      return new Promise((resolve) => {
        const checkLoaded = setInterval(() => {
          if (!loading.value) {
            clearInterval(checkLoaded)
            resolve(config.value)
          }
        }, 100)
      })
    }

    loading.value = true
    try {
      // Use public endpoint that doesn't require authentication
      const res = await publicGet<FeatureSwitchConfig>('/feature-switch')
      if (res) {
        config.value = {
          ...defaultConfig,
          ...res
        }
      }
      loaded.value = true
      return config.value
    } catch (error) {
      console.error('Failed to fetch feature switch config:', error)
      // Use default config on error
      loaded.value = true
      return config.value
    } finally {
      loading.value = false
    }
  }

  /**
   * Check if a specific feature is enabled
   * @param feature - Feature key name
   */
  const isFeatureEnabled = (feature: keyof FeatureSwitchConfig): boolean => {
    return config.value[feature] as boolean
  }

  /**
   * Check if a page/route should be accessible
   * Requirements 16.2, 16.3: Hide live and distribution features in review mode
   * @param path - Page path to check
   */
  const isPageAccessible = (path: string): boolean => {
    // Live related pages
    const livePages = [
      '/pages/live/list',
      '/pages/live/room',
      '/pages/live/playback',
      '/pages/live/player',
      '/pages/live/PlaybackList',
      '/pages/live/PlaybackPlayer'
    ]

    // Distribution related pages
    const distributionPages = [
      '/pages/users/promoter/index',
      '/pages/users/promoter/team',
      '/pages/users/promoter/commission',
      '/pages/users/promoter/withdraw',
      '/pages/users/promoter/poster'
    ]

    // Red packet pages
    const redPacketPages = [
      '/pages/users/red-packet/list'
    ]

    // Coupon pages
    const couponPages = [
      '/pages/users/coupon/list'
    ]

    // Feedback pages
    const feedbackPages = [
      '/pages/users/feedback/submit',
      '/pages/users/feedback/list',
      '/pages/users/feedback/detail'
    ]

    // Check live pages - 审核模式下也要隐藏
    if (livePages.some(p => path.startsWith(p))) {
      return !config.value.review_mode && config.value.enable_live
    }

    // Check distribution pages - 审核模式下也要隐藏
    if (distributionPages.some(p => path.startsWith(p))) {
      return !config.value.review_mode && config.value.enable_distribution
    }

    // Check red packet pages
    if (redPacketPages.some(p => path.startsWith(p))) {
      return config.value.enable_red_packet
    }

    // Check coupon pages
    if (couponPages.some(p => path.startsWith(p))) {
      return config.value.enable_coupon
    }

    // Check feedback pages
    if (feedbackPages.some(p => path.startsWith(p))) {
      return config.value.enable_feedback
    }

    // All other pages are accessible
    return true
  }

  /**
   * Reset config to default
   */
  const reset = () => {
    config.value = { ...defaultConfig }
    loaded.value = false
  }

  return {
    // State
    config,
    loaded,
    loading,
    // Computed
    isReviewMode,
    enableLive,
    enableDistribution,
    enableCoupon,
    enableRedPacket,
    enableSeckill,
    enableCombination,
    enableBargain,
    enableIntegral,
    enableLottery,
    enablePromotion,
    enableNewcomer,
    enableCustomerService,
    enableFeedback,
    // Methods
    fetchConfig,
    isFeatureEnabled,
    isPageAccessible,
    reset
  }
})
