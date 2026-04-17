import request from './request'

// 装修页面类型
export interface DiyPage {
  id: string
  name: string
  type: 'home' | 'category' | 'user_center' | 'custom'
  config: DiyConfig
  is_published: boolean
  is_home: boolean
  created_at: string
  updated_at: string
}

// 装修配置
export interface DiyConfig {
  page: PageConfig
  components: DiyComponent[]
  footer?: Record<string, any>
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
  isHidden?: boolean
}

// 轮播图组件属性
export interface BannerProps {
  images: BannerImage[]
  height: number
  borderRadius?: number
  autoplay: boolean
  interval: number
  indicatorType: 'dot' | 'number' | 'none'
  indicatorPosition?: 'left' | 'center' | 'right'
  indicatorColor?: string
  indicatorActiveColor?: string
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

// 列表响应类型
export interface DiyPageListResponse {
  total: number
  page: number
  per_page: number
  data: DiyPage[]
}

// API 接口
export function getDiyPageList(params?: { type?: string; page?: number; per_page?: number }) {
  return request.get<DiyPageListResponse>('/operator/diy/pages', { params })
}

export function getDiyPage(id: string) {
  return request.get<DiyPage>(`/operator/diy/pages/${id}`)
}

export function createDiyPage(data: Partial<DiyPage>) {
  return request.post<DiyPage>('/operator/diy/pages', data)
}

export function updateDiyPage(id: string, data: Partial<DiyPage>) {
  return request.put<DiyPage>(`/operator/diy/pages/${id}`, data)
}

export function deleteDiyPage(id: string) {
  return request.delete(`/operator/diy/pages/${id}`)
}

export function copyDiyPage(id: string) {
  return request.post<DiyPage>(`/operator/diy/pages/${id}/copy`)
}

export function publishDiyPage(id: string) {
  return request.post<DiyPage>(`/operator/diy/pages/${id}/publish`)
}

export function getHomePage() {
  return request.get<DiyPage>('/operator/diy/home')
}

export function setHomePage(id: string) {
  return request.post<DiyPage>(`/operator/diy/pages/${id}/set-home`)
}

// 获取预览页面配置（公开接口，用于预览）
export function getPreviewPage(id: string) {
  return request.get<DiyPage>(`/public/diy/pages/${id}`)
}

// ============ 主题风格配置 ============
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

export function getThemeConfig() {
  return request.get<ThemeConfig>('/operator/diy/theme')
}

export function saveThemeConfig(data: ThemeConfig) {
  return request.post('/operator/diy/theme', data)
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

export function getFloatingMenuConfig() {
  return request.get<FloatingMenuConfig>('/operator/diy/floating-menu')
}

export function saveFloatingMenuConfig(data: FloatingMenuConfig) {
  return request.post('/operator/diy/floating-menu', data)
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

export function getUserCenterConfig() {
  return request.get<UserCenterConfig>('/operator/diy/user-center')
}

export function saveUserCenterConfig(data: UserCenterConfig) {
  return request.post('/operator/diy/user-center', data)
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

export function getCategoryConfig() {
  return request.get<CategoryConfig>('/operator/diy/category')
}

export function saveCategoryConfig(data: CategoryConfig) {
  return request.post('/operator/diy/category', data)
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

export function getProductDetailConfig() {
  return request.get<ProductDetailConfig>('/operator/diy/product-detail')
}

export function saveProductDetailConfig(data: ProductDetailConfig) {
  return request.post('/operator/diy/product-detail', data)
}

// ============ 模板管理 ============

export interface DiyTemplate {
  id: string
  name: string
  category: string
  thumbnail: string
  config: DiyConfig | null
  is_system: boolean
  created_at: string
  updated_at: string
}

export interface DiyTemplateListResponse {
  total: number
  page: number
  per_page: number
  data: DiyTemplate[]
}

export interface CreateTemplateRequest {
  name: string
  category: string
  thumbnail?: string
  config?: DiyConfig
}

export interface SaveAsTemplateRequest {
  name: string
  category: string
  thumbnail?: string
}

export interface ApplyTemplateRequest {
  template_id: string
}

// 获取模板列表
export function getTemplateList(params?: { category?: string; page?: number; per_page?: number }) {
  return request.get<DiyTemplateListResponse>('/operator/diy/templates', { params })
}

// 获取模板详情
export function getTemplate(id: string) {
  return request.get<DiyTemplate>(`/operator/diy/templates/${id}`)
}

// 创建模板
export function createTemplate(data: CreateTemplateRequest) {
  return request.post<DiyTemplate>('/operator/diy/templates', data)
}

// 删除模板
export function deleteTemplate(id: string) {
  return request.delete(`/operator/diy/templates/${id}`)
}

// 应用模板到页面
export function applyTemplate(pageId: string, templateId: string) {
  return request.post<DiyPage>(`/operator/diy/pages/${pageId}/apply-template`, { template_id: templateId })
}

// 将页面保存为模板
export function savePageAsTemplate(pageId: string, data: SaveAsTemplateRequest) {
  return request.post<DiyTemplate>(`/operator/diy/pages/${pageId}/save-as-template`, data)
}
