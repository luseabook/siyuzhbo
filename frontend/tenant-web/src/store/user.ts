import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface UserInfo {
  id: string
  name: string
  phone: string
  email?: string
  avatar?: string
  role: string
  tenantId?: string
}

export const useUserStore = defineStore('user', () => {
  const token = ref<string>('')
  const userInfo = ref<UserInfo | null>(null)

  const operatorName = computed(() => userInfo.value?.name || '')

  function setToken(newToken: string) {
    token.value = newToken
    localStorage.setItem('tenant_token', newToken)
  }

  function setUserInfo(info: Partial<UserInfo>) {
    userInfo.value = { ...userInfo.value, ...info } as UserInfo
    localStorage.setItem('tenant_user', JSON.stringify(userInfo.value))
  }

  function logout() {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('tenant_token')
    localStorage.removeItem('tenant_user')
  }

  function initToken() {
    const savedToken = localStorage.getItem('tenant_token')
    if (savedToken) {
      token.value = savedToken
    }
    const savedUser = localStorage.getItem('tenant_user')
    if (savedUser) {
      try {
        userInfo.value = JSON.parse(savedUser)
      } catch (e) {
        // ignore
      }
    }
  }

  return { token, userInfo, operatorName, setToken, setUserInfo, logout, initToken }
})
