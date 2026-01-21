import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getProductDetailConfig, type ProductDetailConfig } from '../api/diy'

// 默认商品详情配置
const defaultConfig: ProductDetailConfig = {
  bannerStyle: 'normal',
  bannerHeight: 750,
  indicatorStyle: 'number',
  priceStyle: 'normal',
  showOriginalPrice: true,
  showSales: true,
  showStock: false,
  showCoupon: true,
  showPromotion: true,
  showVipPrice: false,
  showPoints: false,
  showShareEarn: false,
  showServiceTags: true,
  serviceTags: ['正品保证', '7天退换', '极速发货'],
  showShopInfo: false,
  footer: {
    showService: true,
    showCollect: true,
    showCart: true,
    buttonStyle: 'round',
    cartColor: '#ff7a45',
    buyColor: '#ff4d4f'
  }
}

export const useProductDetailConfigStore = defineStore('productDetailConfig', () => {
  const config = ref<ProductDetailConfig>({ ...defaultConfig })
  const loaded = ref(false)

  // 加载配置
  const loadConfig = async () => {
    if (loaded.value) return config.value
    
    try {
      const res = await getProductDetailConfig()
      if (res?.data) {
        config.value = { ...defaultConfig, ...res.data }
      }
      loaded.value = true
    } catch (e) {
      console.error('Failed to load product detail config:', e)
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
