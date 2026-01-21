import { useUserStore } from '../store/user'

/**
 * 处理推广员场景参数
 * 从小程序启动参数或分享参数中获取推广员ID
 */
export function handlePromoterScene(options: any) {
  let spid: string | null = null

  // 1. 从scene参数解析（扫码进入）
  if (options.scene) {
    try {
      const params = decodeURIComponent(options.scene)
      const match = params.match(/spid=(\d+)/)
      if (match) spid = match[1]
    } catch (e) {
      console.error('Parse scene error:', e)
    }
  }

  // 2. 从直接参数获取（分享进入）
  if (options.spid) {
    spid = options.spid
  }

  // 3. 存储推广员ID（首次绑定原则）
  if (spid) {
    const userStore = useUserStore()
    const existingSpid = userStore.promoterSpid
    if (!existingSpid) {
      userStore.setPromoterSpid(spid)
      uni.setStorageSync('promoter_bind_time', Date.now())
    }
  }

  return spid
}

/**
 * 获取分享参数
 */
export function getShareParams(path: string) {
  const userStore = useUserStore()
  const uid = userStore.userInfo?.id || 0
  return {
    path: `${path}?spid=${uid}`,
    query: `spid=${uid}`
  }
}

/**
 * 获取当前推广员ID
 */
export function getCurrentPromoterSpid(): string {
  const userStore = useUserStore()
  return userStore.promoterSpid || ''
}
