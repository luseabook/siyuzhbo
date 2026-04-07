/**
 * DIY 行业模版预设
 *
 * 每套模版包含完整的组件配置和页面设置，
 * 用户可一键应用到编辑器中快速搭建页面。
 */
import type { DiyComponent, PageConfig } from '@/api/diy'

export interface DiyTemplate {
  /** 模版ID */
  id: string
  /** 模版名称 */
  name: string
  /** 模版描述 */
  description: string
  /** 所属行业 */
  industry: string
  /** 标签 */
  tags: string[]
  /** 封面色（渐变） */
  coverGradient: [string, string]
  /** 封面图标 emoji */
  coverEmoji: string
  /** 页面配置 */
  pageConfig: PageConfig
  /** 组件列表 */
  components: DiyComponent[]
}

export type IndustryCategory = {
  name: string
  label: string
  icon: string
}

// ============ 行业分类 ============

export const industryCategories: IndustryCategory[] = [
  { name: 'all', label: '全部', icon: '📋' },
  { name: 'general', label: '综合电商', icon: '🛒' },
  { name: 'food', label: '食品生鲜', icon: '🍊' },
  { name: 'beauty', label: '美妆个护', icon: '💄' },
  { name: 'mother', label: '母婴亲子', icon: '👶' },
  { name: 'lifestyle', label: '生活家居', icon: '🏠' },
  { name: 'digital', label: '数码科技', icon: '📱' }
]

// ============ 辅助函数 ============

let idCounter = 1000

function makeId(): string {
  return `tpl_${Date.now()}_${idCounter++}`
}

function comp(type: string, name: string, props: Record<string, any>): DiyComponent {
  return { id: makeId(), type, name, props }
}

// ============ 模版列表 ============

export const presetTemplates: DiyTemplate[] = [
  // ===== 1. 综合电商首页 =====
  {
    id: 'tpl_general_01',
    name: '综合电商旗舰版',
    description: '适用于多品类综合商城，涵盖搜索、轮播、分类导航、热销排行、秒杀等全功能布局',
    industry: 'general',
    tags: ['推荐', '高转化'],
    coverGradient: ['#667eea', '#764ba2'],
    coverEmoji: '🛒',
    pageConfig: { title: '综合商城首页', backgroundColor: '#f5f5f5', backgroundImage: '' },
    components: [
      comp('search', '搜索栏', { placeholder: '搜索您想要的商品', style: 'round', backgroundColor: '#fff' }),
      comp('banner', '轮播图', { images: [], autoplay: true, interval: 3000, height: 200, borderRadius: 10 }),
      comp('notice', '公告', { content: '欢迎光临本店，全场满200减30！', speed: 50, backgroundColor: '#FFF9E6', textColor: '#e93323' }),
      comp('categoryNav', '分类导航', { categories: [], columns: 5, style: 'circle', showName: true }),
      comp('navMenu', '图标导航', { menus: [], columns: 4, style: 'grid', iconSize: 40 }),
      comp('seckill', '秒杀', { title: '限时秒杀', style: 'horizontal', showCountdown: true }),
      comp('ranking', '热销排行', { title: '热销排行榜', rankType: 'hot', limit: 5, showBadge: true, themeColor: '#e93323', showIndex: true, showPrice: true, cardStyle: 'shadow' }),
      comp('tabNav', '选项卡', { tabs: [{ title: '热销', source: 'hot', limit: 6 }, { title: '新品', source: 'new', limit: 6 }, { title: '推荐', source: 'recommend', limit: 6 }], tabStyle: 'line', activeColor: '#e93323', inactiveColor: '#666', productLayout: 'two', showPrice: true, showCart: true, priceColor: '#e93323' }),
      comp('coupon', '优惠券', { title: '领券中心', showTitle: true, layout: 'scroll', style: 'default' })
    ]
  },

  // ===== 2. 食品生鲜 =====
  {
    id: 'tpl_food_01',
    name: '食品生鲜精选',
    description: '绿色清新风格，突出新鲜、时令和限时特价，适合水果蔬菜、海鲜肉类店铺',
    industry: 'food',
    tags: ['清新', '绿色'],
    coverGradient: ['#11998e', '#38ef7d'],
    coverEmoji: '🍊',
    pageConfig: { title: '生鲜到家', backgroundColor: '#f0f8f0', backgroundImage: '' },
    components: [
      comp('search', '搜索栏', { placeholder: '搜索水果蔬菜', style: 'round', backgroundColor: '#e8f5e9' }),
      comp('banner', '轮播图', { images: [], autoplay: true, interval: 4000, height: 180, borderRadius: 12 }),
      comp('newsRoll', '新鲜播报', { items: [{ text: '今日新到：智利车厘子 JJ级', link: { type: 'none', value: '' } }, { text: '限时抢购：阳光玫瑰葡萄 ¥19.9/斤', link: { type: 'none', value: '' } }], speed: 3000, bgColor: '#e8f5e9', textColor: '#2e7d32', showIcon: true, rollType: 'custom' }),
      comp('categoryNav', '分类导航', { categories: [], columns: 5, style: 'square', showName: true }),
      comp('seckill', '限时特价', { title: '限时秒杀', style: 'horizontal', showCountdown: true }),
      comp('productList', '今日推荐', { title: '每日精选', source: 'recommend', layout: 'two', limit: 6, showPrice: true, showCart: true, priceColor: '#2e7d32' }),
      comp('productList', '时令水果', { title: '应季水果', source: 'category', layout: 'scroll', limit: 8, showPrice: true, showCart: true, priceColor: '#2e7d32' })
    ]
  },

  // ===== 3. 美妆个护 =====
  {
    id: 'tpl_beauty_01',
    name: '美妆个护旗舰',
    description: '高端精致风格，玫瑰金配色，突出品牌形象和新品首发，适合化妆品护肤品店铺',
    industry: 'beauty',
    tags: ['高端', '时尚'],
    coverGradient: ['#f093fb', '#f5576c'],
    coverEmoji: '💄',
    pageConfig: { title: '美妆旗舰店', backgroundColor: '#fef5f7', backgroundImage: '' },
    components: [
      comp('search', '搜索栏', { placeholder: '搜索美妆好物', style: 'round', backgroundColor: '#fff0f3' }),
      comp('banner', '轮播图', { images: [], autoplay: true, interval: 4000, height: 220, borderRadius: 0 }),
      comp('navMenu', '功能导航', { menus: [], columns: 4, style: 'grid', iconSize: 36 }),
      comp('imageAd', '广告位', { images: [], layout: 'row2', gap: 8, borderRadius: 8 }),
      comp('coupon', '领券中心', { title: '新人专享券', showTitle: true, layout: 'scroll', style: 'gradient' }),
      comp('ranking', '人气排行', { title: '人气TOP榜', rankType: 'hot', limit: 5, showBadge: true, themeColor: '#f5576c', showIndex: true, showPrice: true, cardStyle: 'shadow' }),
      comp('tabNav', '商品推荐', { tabs: [{ title: '新品', source: 'new', limit: 8 }, { title: '热卖', source: 'hot', limit: 8 }, { title: '折扣', source: 'recommend', limit: 8 }], tabStyle: 'pill', activeColor: '#f5576c', inactiveColor: '#999', productLayout: 'two', showPrice: true, showCart: true, priceColor: '#f5576c' })
    ]
  },

  // ===== 4. 母婴亲子 =====
  {
    id: 'tpl_mother_01',
    name: '母婴亲子乐园',
    description: '温馨可爱风格，柔和暖色调，适合婴幼儿用品、奶粉玩具、孕妈用品店铺',
    industry: 'mother',
    tags: ['温馨', '可爱'],
    coverGradient: ['#ffecd2', '#fcb69f'],
    coverEmoji: '👶',
    pageConfig: { title: '宝宝商城', backgroundColor: '#fff8f0', backgroundImage: '' },
    components: [
      comp('search', '搜索栏', { placeholder: '搜索母婴好物', style: 'round', backgroundColor: '#fff3e0' }),
      comp('banner', '轮播图', { images: [], autoplay: true, interval: 4000, height: 180, borderRadius: 12 }),
      comp('notice', '温馨提示', { content: '新用户专享：首单满99减20，奶粉满2罐包邮！', speed: 40, backgroundColor: '#fff3e0', textColor: '#e65100' }),
      comp('categoryNav', '分类导航', { categories: [], columns: 5, style: 'circle', showName: true }),
      comp('signIn', '签到有礼', { title: '每日签到领积分', themeColor: '#ff9800', signedDays: 3, rewardDays: [3, 7, 15], showPoints: true }),
      comp('productList', '爆款推荐', { title: '妈妈们都在买', source: 'hot', layout: 'two', limit: 6, showPrice: true, showCart: true, priceColor: '#e65100' }),
      comp('coupon', '优惠券', { title: '新妈专享券', showTitle: true, layout: 'scroll', style: 'default' })
    ]
  },

  // ===== 5. 生活家居 =====
  {
    id: 'tpl_lifestyle_01',
    name: '生活家居馆',
    description: '简约日系风格，突出品质生活理念，适合家具家电、日用百货、生活好物店铺',
    industry: 'lifestyle',
    tags: ['简约', '品质'],
    coverGradient: ['#a8caba', '#5d4157'],
    coverEmoji: '🏠',
    pageConfig: { title: '品质生活馆', backgroundColor: '#f7f7f5', backgroundImage: '' },
    components: [
      comp('search', '搜索栏', { placeholder: '搜索家居好物', style: 'round', backgroundColor: '#f5f0eb' }),
      comp('banner', '轮播图', { images: [], autoplay: true, interval: 5000, height: 200, borderRadius: 8 }),
      comp('categoryNav', '分类导航', { categories: [], columns: 5, style: 'square', showName: true }),
      comp('magicCube', '专题入口', { layout: '2-2', images: [], gap: 6, borderRadius: 6 }),
      comp('tabNav', '精选好物', { tabs: [{ title: '客厅', source: 'category', limit: 6 }, { title: '卧室', source: 'category', limit: 6 }, { title: '厨房', source: 'category', limit: 6 }], tabStyle: 'card', activeColor: '#5d4157', inactiveColor: '#999', productLayout: 'two', showPrice: true, showCart: true, priceColor: '#5d4157' }),
      comp('productList', '新品上新', { title: '新品推荐', source: 'new', layout: 'three', limit: 9, showPrice: true, showCart: true, priceColor: '#5d4157' })
    ]
  },

  // ===== 6. 数码科技 =====
  {
    id: 'tpl_digital_01',
    name: '数码科技前沿',
    description: '暗色系科技风，适合手机电脑、智能设备、数码配件店铺',
    industry: 'digital',
    tags: ['科技', '酷炫'],
    coverGradient: ['#0f0c29', '#302b63'],
    coverEmoji: '📱',
    pageConfig: { title: '数码旗舰店', backgroundColor: '#f0f2f5', backgroundImage: '' },
    components: [
      comp('search', '搜索栏', { placeholder: '搜索数码好物', style: 'round', backgroundColor: '#e3e8ef' }),
      comp('banner', '轮播图', { images: [], autoplay: true, interval: 3500, height: 200, borderRadius: 0 }),
      comp('navMenu', '功能入口', { menus: [], columns: 5, style: 'grid', iconSize: 36 }),
      comp('imageAd', '活动广告', { images: [], layout: 'single', gap: 0, borderRadius: 8 }),
      comp('seckill', '限时秒杀', { title: '限时秒杀', style: 'horizontal', showCountdown: true }),
      comp('ranking', '销量排行', { title: '销量TOP榜', rankType: 'hot', limit: 5, showBadge: true, themeColor: '#1e88e5', showIndex: true, showPrice: true, cardStyle: 'shadow' }),
      comp('productList', '新品首发', { title: '新品首发', source: 'new', layout: 'two', limit: 6, showPrice: true, showCart: true, priceColor: '#1e88e5' })
    ]
  },

  // ===== 7. 直播带货专用 =====
  {
    id: 'tpl_live_01',
    name: '直播带货页',
    description: '红色喜庆风格，突出直播入口和秒杀，适合直播电商场景',
    industry: 'general',
    tags: ['直播', '带货'],
    coverGradient: ['#eb3349', '#f45c43'],
    coverEmoji: '🎬',
    pageConfig: { title: '直播商城', backgroundColor: '#fff5f5', backgroundImage: '' },
    components: [
      comp('search', '搜索栏', { placeholder: '搜索直播好物', style: 'round', backgroundColor: '#fff0f0' }),
      comp('banner', '轮播图', { images: [], autoplay: true, interval: 3000, height: 200, borderRadius: 10 }),
      comp('liveEntry', '直播入口', { title: '正在直播', showStatus: true, layout: 'scroll' }),
      comp('newsRoll', '购买播报', { items: [{ text: '用户***8 刚刚购买了直播推荐商品', link: { type: 'none', value: '' } }, { text: '用户***3 在直播间下单了爆款', link: { type: 'none', value: '' } }], speed: 2500, bgColor: '#fff0f0', textColor: '#e53935', showIcon: true, rollType: 'buying' }),
      comp('seckill', '直播秒杀', { title: '直播专属秒杀', style: 'horizontal', showCountdown: true }),
      comp('coupon', '粉丝专享券', { title: '粉丝专享', showTitle: true, layout: 'scroll', style: 'default' }),
      comp('productList', '主播推荐', { title: '主播推荐好物', source: 'recommend', layout: 'two', limit: 8, showPrice: true, showCart: true, priceColor: '#e53935' })
    ]
  },

  // ===== 8. 极简空白 =====
  {
    id: 'tpl_blank_01',
    name: '极简空白页',
    description: '空白页面模版，仅包含搜索栏，适合从零开始自由搭建',
    industry: 'general',
    tags: ['空白', '自由'],
    coverGradient: ['#bdc3c7', '#2c3e50'],
    coverEmoji: '📝',
    pageConfig: { title: '自定义页面', backgroundColor: '#f5f5f5', backgroundImage: '' },
    components: [
      comp('search', '搜索栏', { placeholder: '搜索商品', style: 'round', backgroundColor: '#fff' })
    ]
  }
]

/**
 * 根据行业筛选模版
 */
export function filterTemplates(industry: string): DiyTemplate[] {
  if (industry === 'all') return presetTemplates
  return presetTemplates.filter(t => t.industry === industry)
}

/**
 * 应用模版到编辑器（深拷贝，确保每次应用生成独立ID）
 */
export function applyTemplate(template: DiyTemplate): {
  pageConfig: PageConfig
  components: DiyComponent[]
} {
  const components = template.components.map(c => ({
    ...c,
    id: `${c.type}_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`,
    props: { ...c.props }
  }))
  return {
    pageConfig: { ...template.pageConfig },
    components
  }
}
