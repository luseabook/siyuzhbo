import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getShopConfig } from '../api'
import { getImageUrl } from '../utils/image'

export interface BannerItem {
  id: string
  image: string
  link: string
}

export interface ShopSettings {
  banners?: BannerItem[]
}

export interface ShopConfig {
  shop_name: string
  shop_logo: string
  shop_description: string
  shop_slogan: string           // 店铺标语/副标题
  shop_notices: string[]        // 店铺公告列表
  contact_phone: string
  contact_email: string
  contact_address: string
  business_hours: string
  settings?: ShopSettings
}

const defaultConfig: ShopConfig = {
  shop_name: '商城',
  shop_logo: '/static/logo.png',
  shop_description: '',
  shop_slogan: '精选好物 品质购物',
  shop_notices: [
    '欢迎来到商城，精选好物等你来！',
    '新用户专享优惠，首单立减10元'
  ],
  contact_phone: '',
  contact_email: '',
  contact_address: '',
  business_hours: '',
  settings: {}
}

const defaultBanners: BannerItem[] = [
  { id: '1', image: '/static/banner/banner1.png', link: '' },
  { id: '2', image: '/static/banner/banner2.png', link: '' },
  { id: '3', image: '/static/banner/banner3.png', link: '' }
]

export const useShopStore = defineStore('shop', () => {
  const config = ref<ShopConfig>({ ...defaultConfig })
  const loaded = ref(false)
  const loading = ref(false)

  // 获取 banners，优先使用配置的，否则使用默认
  const banners = computed(() => {
    const configBanners = config.value.settings?.banners
    if (configBanners && configBanners.length > 0) {
      // 处理图片 URL，添加域名前缀
      return configBanners
        .filter(b => b.image)
        .map(b => ({
          ...b,
          image: getImageUrl(b.image)
        }))
    }
    return defaultBanners
  })

  // 店铺 Logo（处理 URL）
  const shopLogo = computed(() => getImageUrl(config.value.shop_logo) || '/static/logo.png')

  // 店铺名称
  const shopName = computed(() => config.value.shop_name || '商城')

  // 店铺标语
  const shopSlogan = computed(() => config.value.shop_slogan || '精选好物 品质购物')

  // 店铺公告
  const shopNotices = computed(() => {
    if (config.value.shop_notices && config.value.shop_notices.length > 0) {
      return config.value.shop_notices
    }
    return defaultConfig.shop_notices
  })

  const fetchConfig = async () => {
    if (loading.value || loaded.value) return config.value
    
    loading.value = true
    try {
      const res = await getShopConfig() as ShopConfig | null
      if (res) {
        // 处理 settings，可能是字符串或对象
        let settings = res.settings as ShopSettings | string | undefined
        if (typeof settings === 'string') {
          try {
            settings = JSON.parse(settings) as ShopSettings
          } catch {
            settings = {}
          }
        }
        config.value = { ...defaultConfig, ...res, settings: settings || {} }
      }
      loaded.value = true
    } catch (e) {
      console.log('使用默认店铺配置')
    } finally {
      loading.value = false
    }
    return config.value
  }

  return {
    config,
    loaded,
    loading,
    banners,
    shopName,
    shopLogo,
    shopSlogan,
    shopNotices,
    fetchConfig
  }
})
