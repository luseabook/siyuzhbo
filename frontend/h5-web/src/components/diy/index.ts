import DiyBanner from './DiyBanner.vue'
import DiyProductList from './DiyProductList.vue'
import DiyCategoryNav from './DiyCategoryNav.vue'
import DiyImageAd from './DiyImageAd.vue'
import DiySearch from './DiySearch.vue'
import DiyNotice from './DiyNotice.vue'
import DiyTitle from './DiyTitle.vue'
import DiyRichText from './DiyRichText.vue'

// 组件映射表
export const diyComponents: Record<string, any> = {
  banner: DiyBanner,
  productList: DiyProductList,
  categoryNav: DiyCategoryNav,
  imageAd: DiyImageAd,
  search: DiySearch,
  notice: DiyNotice,
  title: DiyTitle,
  richText: DiyRichText
}

// 获取组件
export function getDiyComponent(type: string) {
  return diyComponents[type] || null
}

export {
  DiyBanner,
  DiyProductList,
  DiyCategoryNav,
  DiyImageAd,
  DiySearch,
  DiyNotice,
  DiyTitle,
  DiyRichText
}
