import axios, { AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/store/user'

// API response type
interface ApiResponse<T = any> {
  code: number
  message?: string
  data?: T
}

const request = axios.create({
  baseURL: '/api/v1/operator',
  timeout: 10000,
})

request.interceptors.request.use(
  (config) => {
    const userStore = useUserStore()
    if (userStore.token) {
      config.headers.Authorization = `Bearer ${userStore.token}`
    }
    // Add tenant ID header for multi-tenant support
    // Use configured tenant ID or default to dev-tenant-001
    config.headers['X-Tenant-ID'] = userStore.userInfo?.tenantId || 'dev-tenant-001'
    return config
  },
  (error) => Promise.reject(error)
)

request.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>): any => response.data,
  (error) => {
    const message = error.response?.data?.message || 'Request failed'
    // Don't show error message for 401 in development (mock login)
    if (error.response?.status !== 401) {
      ElMessage.error(message)
    }
    // In development, don't redirect to login on 401
    // This allows testing with mock data
    if (error.response?.status === 401 && import.meta.env.PROD) {
      const userStore = useUserStore()
      userStore.logout()
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default request
