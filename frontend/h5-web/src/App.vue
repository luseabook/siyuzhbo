<script setup lang="ts">
import { onLaunch, onShow, onHide } from '@dcloudio/uni-app'
import { useUserStore } from './store/user'
import { useFeatureSwitchStore } from './store/featureSwitch'
import { useShopStore } from './store/shop'
import { useThemeStore } from './store/theme'
import { handlePromoterScene } from './utils/promoter'
import { setupRouteGuards } from './utils/routeGuard'

onLaunch(async (options: any) => {
  console.log('App Launch', options)
  
  // 获取功能开关配置 (Requirements 16.6)
  const featureSwitchStore = useFeatureSwitchStore()
  try {
    await featureSwitchStore.fetchConfig()
    console.log('Feature switch config loaded:', featureSwitchStore.config)
  } catch (error) {
    console.error('Failed to load feature switch config:', error)
  }
  
  // 获取店铺配置
  const shopStore = useShopStore()
  try {
    await shopStore.fetchConfig()
    console.log('Shop config loaded:', shopStore.config)
    // 设置小程序标题
    if (shopStore.config.shop_name) {
      uni.setNavigationBarTitle({ title: shopStore.config.shop_name })
    }
  } catch (error) {
    console.error('Failed to load shop config:', error)
  }
  
  // 获取主题配置
  const themeStore = useThemeStore()
  try {
    await themeStore.loadTheme()
    console.log('Theme config loaded:', themeStore.theme)
  } catch (error) {
    console.error('Failed to load theme config:', error)
  }
  
  // 设置路由守卫拦截敏感页面 (Requirements 16.2, 16.3)
  setupRouteGuards()
  
  // 处理推广员场景
  handlePromoterScene(options)
})

onShow((options: any) => {
  console.log('App Show', options)
})

onHide(() => {
  console.log('App Hide')
})
</script>

<style>
page {
  background-color: var(--page-bg, #f5f5f5);
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
}
</style>
