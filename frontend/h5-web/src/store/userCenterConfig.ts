import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getUserCenterConfig, type UserCenterConfig } from '../api/diy'

// 默认个人中心配置
const defaultConfig: UserCenterConfig = {
  header: {
    bgType: 'gradient',
    bgColor: '#ff6b35',
    gradientStart: '#ff6b35',
    gradientEnd: '#ff8c5a',
    bgImage: '',
    height: 200
  },
  order: {
    show: true,
    style: 'icon',
    items: ['pending_pay', 'pending_ship', 'shipped', 'pending_evaluate', 'after_sale']
  },
  menus: [],
  member: {
    showLevel: true,
    showPoints: true,
    showBalance: true,
    showCoupon: true,
    showCollect: true,
    showHistory: false
  }
}

export const useUserCenterConfigStore = defineStore('userCenterConfig', () => {
  const config = ref<UserCenterConfig>({ ...defaultConfig })
  const loaded = ref(false)

  // 加载配置
  const loadConfig = async () => {
    if (loaded.value) return config.value
    
    try {
      const res = await getUserCenterConfig()
      if (res?.data) {
        config.value = { ...defaultConfig, ...res.data }
      }
      loaded.value = true
    } catch (e) {
      console.error('Failed to load user center config:', e)
      loaded.value = true
    }
    
    return config.value
  }

  // 获取头部背景样式
  const getHeaderStyle = () => {
    const header = config.value.header
    if (header.bgType === 'image' && header.bgImage) {
      return {
        backgroundImage: `url(${header.bgImage})`,
        backgroundSize: 'cover',
        backgroundPosition: 'center'
      }
    } else if (header.bgType === 'gradient') {
      return {
        background: `linear-gradient(135deg, ${header.gradientStart} 0%, ${header.gradientEnd} 100%)`
      }
    } else {
      return {
        backgroundColor: header.bgColor
      }
    }
  }

  return {
    config,
    loaded,
    loadConfig,
    getHeaderStyle
  }
})
