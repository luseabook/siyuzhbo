import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { get, post, publicPost, put } from '../utils/request'

export interface UserInfo {
  id: string
  phone: string
  nickname: string
  avatar: string
  level?: number
  levelName?: string
  points?: number
  balance?: number
}

export const useUserStore = defineStore('user', () => {
  const getWechatAuthBaseUrl = () => {
    // #ifdef H5
    return (import.meta as any).env?.VITE_STATIC_URL || ''
    // #endif
    // #ifndef H5
    return 'https://zsh5.hezechenxiu.cn'
    // #endif
  }

  // 状态
  const token = ref<string>(uni.getStorageSync('token') || '')
  const userInfo = ref<UserInfo | null>(uni.getStorageSync('userInfo') || null)
  const promoterSpid = ref<string>(uni.getStorageSync('promoter_spid') || '')

  // 计算属性
  const isLoggedIn = computed(() => !!token.value)
  const userId = computed(() => userInfo.value?.id || '')
  const userPhone = computed(() => userInfo.value?.phone || '')
  const userNickname = computed(() => userInfo.value?.nickname || '')
  const userAvatar = computed(() => userInfo.value?.avatar || '')

  // 设置token
  const setToken = (t: string) => {
    token.value = t
    if (t) {
      uni.setStorageSync('token', t)
    } else {
      uni.removeStorageSync('token')
    }
  }

  // 设置用户信息
  const setUserInfo = (info: UserInfo | null) => {
    userInfo.value = info
    if (info) {
      uni.setStorageSync('userInfo', info)
    } else {
      uni.removeStorageSync('userInfo')
    }
  }

  // 设置推广员ID
  const setPromoterSpid = (spid: string) => {
    promoterSpid.value = spid
    if (spid) {
      uni.setStorageSync('promoter_spid', spid)
    } else {
      uni.removeStorageSync('promoter_spid')
    }
  }

  // 手机号+验证码登录
  const login = async (data: { phone: string; code: string }) => {
    const res = await post<{ token: string; user: UserInfo }>('/auth/login', data)
    if (res?.token) {
      setToken(res.token)
      setUserInfo(res.user)
    }
    return res
  }

  // 微信登录（通用）- 直接调用auth接口
  const wxLogin = async (data: { code: string; phone_code?: string; source?: string }) => {
    // auth接口在 /api/v1/auth 下，不是 /api/v1/user 或 /api/v1/public
    const url = `${getWechatAuthBaseUrl()}/api/v1/auth/wx-login`
    
    return new Promise<{ token: string; user: UserInfo }>((resolve, reject) => {
      uni.request({
        url,
        method: 'POST',
        data,
        header: { 'Content-Type': 'application/json' },
        success: (res: UniApp.RequestSuccessCallbackResult) => {
          const result = res.data as { code?: number; message?: string; data?: { token: string; user: UserInfo } }
          if (res.statusCode === 200 && (result.code === 0 || result.code === undefined)) {
            const loginData = result.data || result as unknown as { token: string; user: UserInfo }
            if (loginData?.token) {
              setToken(loginData.token)
              setUserInfo(loginData.user)
            }
            resolve(loginData)
          } else {
            reject(new Error(result.message || '登录失败'))
          }
        },
        fail: (err) => {
          reject(new Error(err.errMsg || '网络错误'))
        }
      })
    })
  }

  // 小程序登录（仅openid）
  const wxMiniProgramLogin = async (code: string) => {
    return wxLogin({ code, source: 'miniprogram' })
  }

  // 小程序手机号快捷登录
  const wxMiniProgramPhoneLogin = async (code: string, phoneCode: string) => {
    return wxLogin({ code, phone_code: phoneCode, source: 'miniprogram' })
  }

  // H5微信公众号登录
  const wxH5Login = async (code: string) => {
    return wxLogin({ code, source: 'wechat' })
  }

  // 获取用户信息
  const fetchUserInfo = async () => {
    if (!token.value) return null
    try {
      const res = await get<UserInfo>('/profile')
      if (res) {
        setUserInfo(res)
      }
      return res
    } catch (error) {
      console.error('获取用户信息失败:', error)
      return null
    }
  }

  // 更新用户信息
  const updateUserInfo = async (data: Partial<UserInfo>) => {
    const res = await put<UserInfo>('/profile', data)
    if (res) {
      setUserInfo({ ...userInfo.value, ...res } as UserInfo)
    }
    return res
  }

  // 退出登录
  const logout = () => {
    setToken('')
    setUserInfo(null)
    setPromoterSpid('')
  }

  // 检查登录状态，未登录则跳转登录页
  const checkLogin = (redirect = true): boolean => {
    if (!token.value) {
      if (redirect) {
        uni.navigateTo({ url: '/pages/login/index' })
      }
      return false
    }
    return true
  }

  return {
    // 状态
    token,
    userInfo,
    promoterSpid,
    // 计算属性
    isLoggedIn,
    userId,
    userPhone,
    userNickname,
    userAvatar,
    // 方法
    setToken,
    setUserInfo,
    setPromoterSpid,
    login,
    wxLogin,
    fetchUserInfo,
    updateUserInfo,
    logout,
    checkLogin,
    wxMiniProgramLogin,
    wxMiniProgramPhoneLogin,
    wxH5Login
  }
})
