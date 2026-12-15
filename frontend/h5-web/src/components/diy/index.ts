import DiyBanner from './DiyBanner.vue'
import DiyProductList from './DiyProductList.vue'
import DiyCategoryNav from './DiyCategoryNav.vue'
import DiyImageAd from './DiyImageAd.vue'
import DiySearch from './DiySearch.vue'
import DiyNotice from './DiyNotice.vue'
import DiyTitle from './DiyTitle.vue'
import DiyRichText from './DiyRichText.vue'
import { normalizeDiyType } from './typeCompat'

// 组件映射表：key 统一为 kebab-case，与后端默认页、小程序、页面模板的判断保持一致
export const diyComponents: Record<string, any> = {
  banner: DiyBanner,
  'product-list': DiyProductList,
  'category-nav': DiyCategoryNav,
  'image-ad': DiyImageAd,
  search: DiySearch,
  notice: DiyNotice,
  title: DiyTitle,
  'rich-text': DiyRichText
}

// 获取组件（兼容 camelCase 与 kebab-case 两种历史写法）
export function getDiyComponent(type: string) {
  return diyComponents[normalizeDiyType(type)] || null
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
