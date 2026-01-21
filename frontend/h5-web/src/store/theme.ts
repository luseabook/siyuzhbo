import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getThemeConfig, type ThemeConfig } from '../api/diy'

// 默认主题配置
const defaultTheme: ThemeConfig = {
  primaryColor: '#e93323',
  gradientColor: '#ff6b35',
  navStyle: 'solid',
  navBgColor: '#ffffff',
  navTextColor: 'black',
  tabBarActiveColor: '#e93323',
  tabBarInactiveColor: '#999999',
  pageBgColor: '#f5f5f5',
  cardRadius: 8,
  buttonRadius: 20,
  buttonStyle: 'solid'
}

export const useThemeStore = defineStore('theme', () => {
  const theme = ref<ThemeConfig>({ ...defaultTheme })
  const loaded = ref(false)

  // 加载主题配置
  const loadTheme = async () => {
    if (loaded.value) return
    
    try {
      const res = await getThemeConfig()
      if (res?.data) {
        theme.value = { ...defaultTheme, ...res.data }
      }
      loaded.value = true
      
      // 应用主题到 CSS 变量
      applyTheme()
    } catch (e) {
      console.error('Failed to load theme config:', e)
      loaded.value = true
    }
  }

  // 应用主题到 CSS 变量
  const applyTheme = () => {
    // #ifdef H5
    // 只在 H5 环境下操作 DOM
    if (typeof document !== 'undefined' && document.documentElement) {
      const root = document.documentElement
      root.style.setProperty('--view-theme', theme.value.primaryColor)
      root.style.setProperty('--view-gradient', theme.value.gradientColor)
      root.style.setProperty('--primary-theme-light', hexToRgba(theme.value.primaryColor, 0.1))
      root.style.setProperty('--primary-theme-con', theme.value.primaryColor)
      root.style.setProperty('--tab-bar-active', theme.value.tabBarActiveColor)
      root.style.setProperty('--tab-bar-inactive', theme.value.tabBarInactiveColor)
      root.style.setProperty('--page-bg', theme.value.pageBgColor)
      root.style.setProperty('--card-radius', `${theme.value.cardRadius}px`)
      root.style.setProperty('--button-radius', `${theme.value.buttonRadius}px`)
    }
    // #endif
    // 小程序环境下主题通过 CSS 变量在 App.vue 中设置
  }

  return {
    theme,
    loaded,
    loadTheme,
    applyTheme
  }
})

// 辅助函数：hex 转 rgba
function hexToRgba(hex: string, alpha: number): string {
  const r = parseInt(hex.slice(1, 3), 16)
  const g = parseInt(hex.slice(3, 5), 16)
  const b = parseInt(hex.slice(5, 7), 16)
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}
