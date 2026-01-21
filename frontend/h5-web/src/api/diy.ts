import { publicGet } from '../utils/request'

// 装修页面类型
export interface DiyPage {
  id: number
  name: string
  type: 'home' | 'custom'
  config: DiyConfig
  is_published: boolean
  created_at: string
  updated_at: string
}

// 装修配置
export interface DiyConfig {
  page: PageConfig
  components: DiyComponent[]
}

// 页面配置
export interface PageConfig {
  title: string
  backgroundColor: string
  backgroundImage: string
}

// 装修组件基础类型
export interface DiyComponent {
  id: string
  type: string
  name: string
  props: Record<string, any>
}

// 轮播图组件属性
export interface BannerProps {
  images: BannerImage[]
  height: number
  autoplay: boolean
  interval: number
  indicatorType: 'dot' | 'number' | 'none'
}

export interface BannerImage {
  url: string
  link: string
  linkType: 'product' | 'category' | 'page' | 'url' | 'none'
  linkValue: string
}

// 商品列表组件属性
export interface ProductListProps {
  title: string
  showTitle: boolean
  layout: 'one' | 'two' | 'three'
  source: 'manual' | 'category' | 'new' | 'hot'
  productIds: number[]
  categoryId: number
  limit: number
  showPrice: boolean
  showSales: boolean
}

// 分类导航组件属性
export interface CategoryNavProps {
  style: 'icon' | 'image'
  columns: number
  categories: CategoryNavItem[]
}

export interface CategoryNavItem {
  id: number
  name: string
  icon: string
  image: string
  link: string
}

// 图文广告组件属性
export interface ImageAdProps {
  layout: 'single' | 'row2' | 'row3' | 'row4' | 'left1right2'
  images: ImageAdItem[]
  gap: number
  borderRadius: number
}

export interface ImageAdItem {
  url: string
  link: string
  linkType: 'product' | 'category' | 'page' | 'url' | 'none'
  linkValue: string
}

// 搜索组件属性
export interface SearchProps {
  placeholder: string
  borderRadius: number
  backgroundColor: string
  textAlign: 'left' | 'center'
}

// 公告组件属性
export interface NoticeProps {
  content: string[]
  speed: number
  backgroundColor: string
  textColor: string
}

// 标题组件属性
export interface TitleProps {
  title: string
  subtitle: string
  align: 'left' | 'center' | 'right'
  showMore: boolean
  moreLink: string
}

// 富文本组件属性
export interface RichTextProps {
  content: string
}

// ============ 主题配置 ============
export interface ThemeConfig {
  primaryColor: string
  gradientColor: string
  navStyle: 'solid' | 'gradient' | 'transparent'
  navBgColor: string
  navTextColor: 'white' | 'black'
  tabBarActiveColor: string
  tabBarInactiveColor: string
  pageBgColor: string
  cardRadius: number
  buttonRadius: number
  buttonStyle: 'solid' | 'outline' | 'gradient'
}

// ============ 个人中心配置 ============
export interface UserCenterConfig {
  header: {
    bgType: 'color' | 'gradient' | 'image'
    bgColor: string
    gradientStart: string
    gradientEnd: string
    bgImage: string
    height: number
  }
  order: {
    show: boolean
    style: 'icon' | 'card'
    items: string[]
  }
  menus: Array<{
    icon: string
    name: string
    link: string
  }>
  member: {
    showLevel: boolean
    showPoints: boolean
    showBalance: boolean
    showCoupon: boolean
    showCollect: boolean
    showHistory: boolean
  }
}

// ============ 商品分类配置 ============
export interface CategoryConfig {
  style: 'left-right' | 'top-bottom' | 'grid'
  leftWidth: number
  leftBgColor: string
  activeStyle: 'line' | 'bg' | 'bold'
  topStyle: 'scroll' | 'fixed'
  topCount: number
  gridColumns: number
  showIcon: boolean
  iconShape: 'circle' | 'square' | 'rounded'
  iconSize: number
  productLayout: 'two' | 'three' | 'list'
  showSales: boolean
  showCart: boolean
}

// ============ 商品详情配置 ============
export interface ProductDetailConfig {
  bannerStyle: 'normal' | 'fullscreen'
  bannerHeight: number
  indicatorStyle: 'dot' | 'number' | 'none'
  priceStyle: 'normal' | 'highlight' | 'gradient'
  showOriginalPrice: boolean
  showSales: boolean
  showStock: boolean
  showCoupon: boolean
  showPromotion: boolean
  showVipPrice: boolean
  showPoints: boolean
  showShareEarn: boolean
  showServiceTags: boolean
  serviceTags: string[]
  showShopInfo: boolean
  footer: {
    showService: boolean
    showCollect: boolean
    showCart: boolean
    buttonStyle: 'round' | 'square'
    cartColor: string
    buyColor: string
  }
}

// ============ 悬浮菜单配置 ============
export interface FloatingMenuItem {
  icon: string
  name: string
  linkType: 'page' | 'service' | 'phone' | 'url'
  linkValue: string
}

export interface FloatingMenuConfig {
  enabled: boolean
  position: 'right-bottom' | 'left-bottom' | 'right-center'
  style: 'circle' | 'square'
  mainIcon: string
  mainColor: string
  menuItems: FloatingMenuItem[]
}

// API 接口 (公开接口，不需要登录)
export function getHomePage() {
  return publicGet<DiyPage>('/diy/home')
}

export function getDiyPage(id: number) {
  return publicGet<DiyPage>(`/diy/pages/${id}`)
}

// 获取主题配置
export function getThemeConfig() {
  return publicGet<{ data: ThemeConfig }>('/diy/theme')
}

// 获取个人中心配置
export function getUserCenterConfig() {
  return publicGet<{ data: UserCenterConfig }>('/diy/user-center')
}

// 获取商品分类配置
export function getCategoryConfig() {
  return publicGet<{ data: CategoryConfig }>('/diy/category')
}

// 获取商品详情配置
export function getProductDetailConfig() {
  return publicGet<{ data: ProductDetailConfig }>('/diy/product-detail')
}

// 获取悬浮菜单配置
export function getFloatingMenuConfig() {
  return publicGet<{ data: FloatingMenuConfig }>('/diy/floating-menu')
}
