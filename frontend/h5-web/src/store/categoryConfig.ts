import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getCategoryConfig, type CategoryConfig } from '../api/diy'

// 默认分类配置
const defaultConfig: CategoryConfig = {
  style: 'left-right',
  leftWidth: 180,
  leftBgColor: '#ffffff',
  activeStyle: 'line',
  topStyle: 'scroll',
  topCount: 5,
  gridColumns: 4,
  showIcon: true,
  iconShape: 'circle',
  iconSize: 60,
  productLayout: 'two',
  showSales: true,
  showCart: false
}

export const useCategoryConfigStore = defineStore('categoryConfig', () => {
  const config = ref<CategoryConfig>({ ...defaultConfig })
  const loaded = ref(false)

  // 加载配置
  const loadConfig = async () => {
    if (loaded.value) return config.value
    
    try {
      const res = await getCategoryConfig()
      if (res?.data) {
        config.value = { ...defaultConfig, ...res.data }
      }
      loaded.value = true
    } catch (e) {
      console.error('Failed to load category config:', e)
      loaded.value = true
    }
    
    return config.value
  }

  return {
    config,
    loaded,
    loadConfig
  }
})
