import { useFeatureSwitchStore } from '../store/featureSwitch'

/**
 * Route guard for sensitive pages
 * Requirements 16.2, 16.3: Hide live and distribution features in review mode
 */

// Pages that require feature switch check
const sensitivePages: Record<string, keyof typeof featureMap> = {
  '/pages/live/list': 'live',
  '/pages/live/room': 'live',
  '/pages/live/playback': 'live',
  '/pages/live/player': 'live',
  '/pages/live/PlaybackList': 'live',
  '/pages/live/PlaybackPlayer': 'live',
  '/pages/users/promoter/index': 'distribution',
  '/pages/users/promoter/team': 'distribution',
  '/pages/users/promoter/commission': 'distribution',
  '/pages/users/promoter/withdraw': 'distribution',
  '/pages/users/promoter/poster': 'distribution',
  '/pages/users/red-packet/list': 'redPacket',
  '/pages/users/coupon/list': 'coupon',
  '/pages/users/feedback/index': 'feedback'
}

// Feature key mapping
const featureMap = {
  live: 'enable_live',
  distribution: 'enable_distribution',
  redPacket: 'enable_red_packet',
  coupon: 'enable_coupon',
  feedback: 'enable_feedback'
} as const

/**
 * Check if navigation to a page should be allowed
 * @param url - Target page URL
 * @returns true if navigation is allowed, false otherwise
 */
export function checkPageAccess(url: string): boolean {
  const featureSwitchStore = useFeatureSwitchStore()
  
  // Extract path from URL (remove query string)
  const path = url.split('?')[0]
  
  // Check if this is a sensitive page
  for (const [pagePath, featureKey] of Object.entries(sensitivePages)) {
    if (path.startsWith(pagePath)) {
      const configKey = featureMap[featureKey]
      return featureSwitchStore.config[configKey] as boolean
    }
  }
  
  // Allow access to non-sensitive pages
  return true
}

/**
 * Navigate to a page with feature switch check
 * @param url - Target page URL
 * @param options - Navigation options
 */
export function navigateToWithCheck(
  url: string, 
  options?: { 
    showToast?: boolean
    toastMessage?: string 
  }
): void {
  const { showToast = true, toastMessage = '该功能暂未开放' } = options || {}
  
  if (checkPageAccess(url)) {
    uni.navigateTo({ url })
  } else if (showToast) {
    uni.showToast({
      title: toastMessage,
      icon: 'none',
      duration: 2000
    })
  }
}

/**
 * Redirect to a page with feature switch check
 * @param url - Target page URL
 * @param options - Navigation options
 */
export function redirectToWithCheck(
  url: string,
  options?: {
    showToast?: boolean
    toastMessage?: string
  }
): void {
  const { showToast = true, toastMessage = '该功能暂未开放' } = options || {}
  
  if (checkPageAccess(url)) {
    uni.redirectTo({ url })
  } else if (showToast) {
    uni.showToast({
      title: toastMessage,
      icon: 'none',
      duration: 2000
    })
  }
}

/**
 * Setup page interceptors for uni-app
 * This intercepts navigation calls and checks feature switches
 */
export function setupRouteGuards(): void {
  // Store original navigation methods
  const originalNavigateTo = uni.navigateTo
  const originalRedirectTo = uni.redirectTo
  const originalReLaunch = uni.reLaunch
  const originalSwitchTab = uni.switchTab

  // Override navigateTo
  uni.navigateTo = function(options: UniApp.NavigateToOptions) {
    if (!checkPageAccess(options.url as string)) {
      uni.showToast({
        title: '该功能暂未开放',
        icon: 'none',
        duration: 2000
      })
      if (options.fail) {
        options.fail({ errMsg: 'navigateTo:fail feature disabled' })
      }
      return
    }
    return originalNavigateTo(options as any)
  }

  // Override redirectTo
  uni.redirectTo = function(options: UniApp.RedirectToOptions) {
    if (!checkPageAccess(options.url as string)) {
      uni.showToast({
        title: '该功能暂未开放',
        icon: 'none',
        duration: 2000
      })
      if (options.fail) {
        options.fail({ errMsg: 'redirectTo:fail feature disabled' })
      }
      return
    }
    return originalRedirectTo(options as any)
  }

  // Override reLaunch
  uni.reLaunch = function(options: UniApp.ReLaunchOptions) {
    if (!checkPageAccess(options.url as string)) {
      uni.showToast({
        title: '该功能暂未开放',
        icon: 'none',
        duration: 2000
      })
      if (options.fail) {
        options.fail({ errMsg: 'reLaunch:fail feature disabled' })
      }
      return
    }
    return originalReLaunch(options as any)
  }

  // Note: switchTab is not intercepted as tab pages should always be accessible
  // The tab bar items themselves should be conditionally rendered
}

export default {
  checkPageAccess,
  navigateToWithCheck,
  redirectToWithCheck,
  setupRouteGuards
}
