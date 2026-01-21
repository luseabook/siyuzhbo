/**
 * 缓存管理工具
 */

const CACHE_PREFIX = 'live_shop_'

export interface CacheOptions {
  expire?: number // 过期时间（秒）
}

interface CacheData<T> {
  data: T
  expire: number | null
  createTime: number
}

/**
 * 设置缓存
 */
export function setCache<T>(key: string, data: T, options?: CacheOptions): void {
  const cacheKey = CACHE_PREFIX + key
  const cacheData: CacheData<T> = {
    data,
    expire: options?.expire ? Date.now() + options.expire * 1000 : null,
    createTime: Date.now()
  }
  try {
    uni.setStorageSync(cacheKey, JSON.stringify(cacheData))
  } catch (e) {
    console.error('Cache set error:', e)
  }
}

/**
 * 获取缓存
 */
export function getCache<T>(key: string): T | null {
  const cacheKey = CACHE_PREFIX + key
  try {
    const value = uni.getStorageSync(cacheKey)
    if (!value) return null
    
    const cacheData: CacheData<T> = JSON.parse(value)
    
    // 检查是否过期
    if (cacheData.expire && Date.now() > cacheData.expire) {
      removeCache(key)
      return null
    }
    
    return cacheData.data
  } catch (e) {
    console.error('Cache get error:', e)
    return null
  }
}

/**
 * 移除缓存
 */
export function removeCache(key: string): void {
  const cacheKey = CACHE_PREFIX + key
  try {
    uni.removeStorageSync(cacheKey)
  } catch (e) {
    console.error('Cache remove error:', e)
  }
}

/**
 * 清空所有缓存
 */
export function clearCache(): void {
  try {
    const res = uni.getStorageInfoSync()
    res.keys.forEach(key => {
      if (key.startsWith(CACHE_PREFIX)) {
        uni.removeStorageSync(key)
      }
    })
  } catch (e) {
    console.error('Cache clear error:', e)
  }
}

/**
 * 搜索历史管理
 */
const SEARCH_HISTORY_KEY = 'search_history'
const MAX_SEARCH_HISTORY = 10

export function getSearchHistory(): string[] {
  return getCache<string[]>(SEARCH_HISTORY_KEY) || []
}

export function addSearchHistory(keyword: string): void {
  const history = getSearchHistory()
  const index = history.indexOf(keyword)
  if (index > -1) {
    history.splice(index, 1)
  }
  history.unshift(keyword)
  if (history.length > MAX_SEARCH_HISTORY) {
    history.pop()
  }
  setCache(SEARCH_HISTORY_KEY, history)
}

export function clearSearchHistory(): void {
  removeCache(SEARCH_HISTORY_KEY)
}

export default {
  setCache,
  getCache,
  removeCache,
  clearCache,
  getSearchHistory,
  addSearchHistory,
  clearSearchHistory
}
