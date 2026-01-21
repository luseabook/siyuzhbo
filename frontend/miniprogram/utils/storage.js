// utils/storage.js - 存储封装

const STORAGE_KEYS = require('../config/constants').STORAGE_KEYS

/**
 * 同步获取存储
 * @param {string} key 键名
 * @param {any} defaultValue 默认值
 */
function get(key, defaultValue = null) {
  try {
    const value = wx.getStorageSync(key)
    return value !== '' ? value : defaultValue
  } catch (e) {
    console.error('Storage get error:', e)
    return defaultValue
  }
}

/**
 * 同步设置存储
 * @param {string} key 键名
 * @param {any} value 值
 */
function set(key, value) {
  try {
    wx.setStorageSync(key, value)
    return true
  } catch (e) {
    console.error('Storage set error:', e)
    return false
  }
}

/**
 * 同步删除存储
 * @param {string} key 键名
 */
function remove(key) {
  try {
    wx.removeStorageSync(key)
    return true
  } catch (e) {
    console.error('Storage remove error:', e)
    return false
  }
}

/**
 * 清空所有存储
 */
function clear() {
  try {
    wx.clearStorageSync()
    return true
  } catch (e) {
    console.error('Storage clear error:', e)
    return false
  }
}

/**
 * 获取存储信息
 */
function getInfo() {
  try {
    return wx.getStorageInfoSync()
  } catch (e) {
    console.error('Storage getInfo error:', e)
    return { keys: [], currentSize: 0, limitSize: 0 }
  }
}

/**
 * 设置带过期时间的存储
 * @param {string} key 键名
 * @param {any} value 值
 * @param {number} expireTime 过期时间(毫秒)
 */
function setWithExpire(key, value, expireTime) {
  const data = {
    value,
    expireAt: Date.now() + expireTime
  }
  return set(key, data)
}

/**
 * 获取带过期时间的存储
 * @param {string} key 键名
 * @param {any} defaultValue 默认值
 */
function getWithExpire(key, defaultValue = null) {
  const data = get(key)
  if (!data || !data.expireAt) return defaultValue
  
  if (Date.now() > data.expireAt) {
    remove(key)
    return defaultValue
  }
  
  return data.value
}

// Token相关
const token = {
  get: () => get(STORAGE_KEYS.TOKEN, ''),
  set: (value) => set(STORAGE_KEYS.TOKEN, value),
  remove: () => remove(STORAGE_KEYS.TOKEN)
}

// 用户信息相关
const userInfo = {
  get: () => get(STORAGE_KEYS.USER_INFO, null),
  set: (value) => set(STORAGE_KEYS.USER_INFO, value),
  remove: () => remove(STORAGE_KEYS.USER_INFO)
}

// 搜索历史相关
const searchHistory = {
  get: () => get(STORAGE_KEYS.SEARCH_HISTORY, []),
  set: (value) => set(STORAGE_KEYS.SEARCH_HISTORY, value),
  add: (keyword) => {
    const history = searchHistory.get()
    const index = history.indexOf(keyword)
    if (index > -1) {
      history.splice(index, 1)
    }
    history.unshift(keyword)
    // 最多保存20条
    if (history.length > 20) {
      history.pop()
    }
    searchHistory.set(history)
  },
  clear: () => set(STORAGE_KEYS.SEARCH_HISTORY, [])
}

module.exports = {
  get,
  set,
  remove,
  clear,
  getInfo,
  setWithExpire,
  getWithExpire,
  token,
  userInfo,
  searchHistory
}
