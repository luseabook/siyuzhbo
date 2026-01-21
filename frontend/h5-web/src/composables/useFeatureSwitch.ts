import { computed } from 'vue'
import { useFeatureSwitchStore } from '../store/featureSwitch'

/**
 * Composable for feature switch functionality
 * Requirements 16.1-16.7: Feature switch for mini program review mode
 */
export function useFeatureSwitch() {
  const store = useFeatureSwitchStore()

  // Computed properties for each feature
  const isReviewMode = computed(() => store.isReviewMode)
  const enableLive = computed(() => store.enableLive)
  const enableDistribution = computed(() => store.enableDistribution)
  const enableCoupon = computed(() => store.enableCoupon)
  const enableRedPacket = computed(() => store.enableRedPacket)
  const enableSeckill = computed(() => store.enableSeckill)
  const enableCombination = computed(() => store.enableCombination)
  const enableBargain = computed(() => store.enableBargain)
  const enableIntegral = computed(() => store.enableIntegral)
  const enableLottery = computed(() => store.enableLottery)
  const enablePromotion = computed(() => store.enablePromotion)
  const enableNewcomer = computed(() => store.enableNewcomer)
  const enableCustomerService = computed(() => store.enableCustomerService)
  const enableFeedback = computed(() => store.enableFeedback)

  /**
   * Check if a feature is enabled and show toast if not
   * @param feature - Feature key
   * @param message - Custom message to show
   * @returns true if feature is enabled
   */
  const checkFeature = (
    feature: 'live' | 'distribution' | 'coupon' | 'redPacket' | 'feedback',
    message = '该功能暂未开放'
  ): boolean => {
    const featureMap = {
      live: enableLive.value,
      distribution: enableDistribution.value,
      coupon: enableCoupon.value,
      redPacket: enableRedPacket.value,
      feedback: enableFeedback.value
    }

    const isEnabled = featureMap[feature]
    if (!isEnabled) {
      uni.showToast({ title: message, icon: 'none', duration: 2000 })
    }
    return isEnabled
  }

  /**
   * Navigate to a page with feature check
   * @param url - Target URL
   * @param feature - Feature to check
   */
  const navigateWithCheck = (
    url: string,
    feature?: 'live' | 'distribution' | 'coupon' | 'redPacket' | 'feedback'
  ) => {
    if (feature && !checkFeature(feature)) {
      return
    }
    uni.navigateTo({ url })
  }

  /**
   * Check page access on load and navigate back if not allowed
   * @param feature - Feature to check
   */
  const guardPage = (feature: 'live' | 'distribution' | 'coupon' | 'redPacket' | 'feedback') => {
    if (!checkFeature(feature)) {
      setTimeout(() => uni.navigateBack(), 1500)
      return false
    }
    return true
  }

  return {
    // State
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
    checkFeature,
    navigateWithCheck,
    guardPage,
    // Store methods
    fetchConfig: store.fetchConfig,
    isFeatureEnabled: store.isFeatureEnabled,
    isPageAccessible: store.isPageAccessible
  }
}

export default useFeatureSwitch
