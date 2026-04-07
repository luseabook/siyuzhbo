/**
 * DIY 组件默认配置文件
 * 为每种组件类型定义默认属性值和组件分组配置
 * Requirements: 1.1-1.5, 2.1-2.3, 3.1-3.4, 4.1-4.5
 */

import type {
  ComponentType,
  ComponentGroup,
  ComponentConfig,
  BaseComponentProps,
  BannerProps,
  SearchProps,
  NoticeProps,
  TitleProps,
  RichTextProps,
  ImageAdProps,
  ProductListProps,
  CategoryNavProps,
  CouponProps,
  SeckillProps,
  GroupBuyProps,
  BargainProps,
  LiveEntryProps,
  VideoProps,
  MagicCubeProps,
  NavMenuProps,
  TabNavProps,
  RankingProps,
  HotspotProps,
  SignInProps,
  NewsRollProps,
  UserInfoProps,
  FloatServiceProps,
  DividerProps,
  BlankProps,
  PageSettings,
  FooterConfig,
  LinkConfig
} from './types'

// ============ 默认链接配置 ============

export const defaultLinkConfig: LinkConfig = {
  type: 'none',
  value: '',
  title: ''
}

// ============ 默认基础属性 ============

export const defaultBaseProps: BaseComponentProps = {
  marginTop: 0,
  marginBottom: 0,
  marginLeft: 0,
  marginRight: 0,
  backgroundColor: '',
  backgroundImage: ''
}

// ============ 各组件默认属性 ============

export const defaultBannerProps: BannerProps = {
  ...defaultBaseProps,
  images: [],
  height: 200,
  autoplay: true,
  interval: 3000,
  indicatorType: 'dot',
  indicatorPosition: 'center',
  indicatorColor: '#ffffff',
  indicatorActiveColor: '#e93323',
  borderRadius: 0
}

export const defaultSearchProps: SearchProps = {
  ...defaultBaseProps,
  placeholder: '搜索商品',
  borderRadius: 20,
  backgroundColor: '#f5f5f5',
  textAlign: 'left',
  textColor: '#999999',
  iconColor: '#999999'
}

export const defaultNoticeProps: NoticeProps = {
  ...defaultBaseProps,
  notices: [{ text: '欢迎光临本店', link: { ...defaultLinkConfig } }],
  backgroundColor: '#fffbe8',
  textColor: '#de8c17',
  speed: 50,
  showIcon: true,
  iconColor: '#de8c17'
}

export const defaultTitleProps: TitleProps = {
  ...defaultBaseProps,
  text: '标题文字',
  fontSize: 16,
  fontWeight: 'bold',
  color: '#333333',
  align: 'left',
  showMore: false,
  moreText: '查看更多',
  moreLink: { ...defaultLinkConfig }
}

export const defaultRichTextProps: RichTextProps = {
  ...defaultBaseProps,
  content: '<p>请输入内容</p>',
  padding: 10
}

export const defaultImageAdProps: ImageAdProps = {
  ...defaultBaseProps,
  layout: 'single',
  images: [],
  gap: 10,
  borderRadius: 8
}

export const defaultProductListProps: ProductListProps = {
  ...defaultBaseProps,
  title: '热门商品',
  showTitle: true,
  layout: 'two',
  source: 'manual',
  productIds: [],
  categoryId: 0,
  limit: 10,
  showPrice: true,
  showOriginalPrice: false,
  showSales: true,
  showCart: true,
  cardStyle: 'shadow',
  priceColor: '#e93323',
  buttonColor: '#e93323',
  borderRadius: 8
}

export const defaultCategoryNavProps: CategoryNavProps = {
  ...defaultBaseProps,
  style: 'icon',
  columns: 5,
  rows: 1,
  categories: [],
  showName: true,
  nameColor: '#333333',
  iconSize: 44,
  gap: 10
}

// ============ 营销组件默认属性 ============

export const defaultCouponProps: CouponProps = {
  ...defaultBaseProps,
  title: '领券中心',
  showTitle: true,
  layout: 'scroll',
  source: 'auto',
  couponIds: [],
  limit: 5,
  style: 'ticket',
  themeColor: '#e93323',
  buttonText: '立即领取'
}

export const defaultSeckillProps: SeckillProps = {
  ...defaultBaseProps,
  title: '限时秒杀',
  showTitle: true,
  showCountdown: true,
  layout: 'scroll',
  source: 'current',
  activityId: undefined,
  limit: 5,
  themeColor: '#e93323',
  countdownBgColor: '#333333',
  countdownTextColor: '#ffffff'
}

export const defaultGroupBuyProps: GroupBuyProps = {
  ...defaultBaseProps,
  title: '拼团专区',
  showTitle: true,
  layout: 'scroll',
  showParticipants: true,
  source: 'hot',
  productIds: [],
  limit: 5,
  themeColor: '#ff6b00',
  buttonText: '去拼团'
}

export const defaultBargainProps: BargainProps = {
  ...defaultBaseProps,
  title: '砍价专区',
  showTitle: true,
  layout: 'scroll',
  showProgress: true,
  source: 'hot',
  productIds: [],
  limit: 5,
  themeColor: '#ff4d4f'
}

// ============ 直播组件默认属性 ============

export const defaultLiveEntryProps: LiveEntryProps = {
  ...defaultBaseProps,
  title: '直播间',
  showTitle: true,
  layout: 'card',
  source: 'live',
  limit: 4,
  showStatus: true,
  showViewers: true,
  themeColor: '#e93323',
  floatPosition: 'right-bottom'
}

// ============ 媒体组件默认属性 ============

export const defaultVideoProps: VideoProps = {
  ...defaultBaseProps,
  videoUrl: '',
  coverImage: '',
  autoplay: false,
  loop: false,
  muted: true,
  aspectRatio: '16:9',
  borderRadius: 8,
  showControls: true,
  showPlayButton: true
}

// ============ 布局组件默认属性 ============

export const defaultMagicCubeProps: MagicCubeProps = {
  ...defaultBaseProps,
  layout: 'row2',
  gap: 4,
  borderRadius: 0,
  items: [],
  customRows: 2,
  customCols: 2
}

export const defaultNavMenuProps: NavMenuProps = {
  ...defaultBaseProps,
  items: [],
  columns: 4,
  rows: 1,
  iconSize: 40,
  textSize: 12,
  textColor: '#333333',
  gap: 10,
  showText: true
}

export const defaultDividerProps: DividerProps = {
  ...defaultBaseProps,
  style: 'solid',
  color: '#eeeeee',
  thickness: 1,
  paddingHorizontal: 15
}

export const defaultBlankProps: BlankProps = {
  ...defaultBaseProps,
  height: 20
}

// ============ 选项卡导航默认属性 ============

export const defaultTabNavProps: TabNavProps = {
  ...defaultBaseProps,
  tabs: [
    { title: '热销', source: 'hot', limit: 6 },
    { title: '新品', source: 'new', limit: 6 },
    { title: '推荐', source: 'recommend', limit: 6 }
  ],
  tabStyle: 'line',
  activeColor: '#e93323',
  inactiveColor: '#666666',
  productLayout: 'two',
  showPrice: true,
  showCart: true,
  priceColor: '#e93323'
}

// ============ 排行榜默认属性 ============

export const defaultRankingProps: RankingProps = {
  ...defaultBaseProps,
  title: '热销排行榜',
  rankType: 'hot',
  limit: 5,
  showBadge: true,
  themeColor: '#e93323',
  showIndex: true,
  showPrice: true,
  cardStyle: 'shadow'
}

// ============ 图片热区默认属性 ============

export const defaultHotspotProps: HotspotProps = {
  ...defaultBaseProps,
  image: '',
  areas: [],
  imageHeight: 200,
  borderRadius: 0
}

// ============ 签到日历默认属性 ============

export const defaultSignInProps: SignInProps = {
  ...defaultBaseProps,
  title: '每日签到',
  themeColor: '#e93323',
  signedDays: 3,
  rewardDays: [3, 7, 15, 30],
  showPoints: true
}

// ============ 新闻滚动条默认属性 ============

export const defaultNewsRollProps: NewsRollProps = {
  ...defaultBaseProps,
  items: [
    { text: '用户***8 刚刚购买了商品', link: { type: 'none', value: '' } },
    { text: '用户***2 刚刚购买了商品', link: { type: 'none', value: '' } },
    { text: '用户***5 刚刚购买了商品', link: { type: 'none', value: '' } }
  ],
  speed: 3000,
  bgColor: '#FFF9E6',
  textColor: '#666',
  showIcon: true,
  rollType: 'buying'
}

// ============ 用户信息卡默认属性 ============

export const defaultUserInfoProps: UserInfoProps = {
  ...defaultBaseProps,
  bgType: 'gradient',
  bgColor: '#e93323',
  gradientStart: '#e93323',
  gradientEnd: '#ff6b4a',
  bgImage: '',
  showLevel: true,
  showPoints: true,
  showBalance: true,
  showCoupon: true
}

// ============ 悬浮客服默认属性 ============

export const defaultFloatServiceProps: FloatServiceProps = {
  ...defaultBaseProps,
  position: 'right-bottom',
  themeColor: '#1890ff',
  serviceType: 'chat',
  serviceValue: '',
  buttonText: '客服',
  showText: true
}

// ============ 页面设置默认值 ============

export const defaultPageSettings: PageSettings = {
  title: '首页',
  backgroundColor: '#f5f5f5',
  backgroundImage: '',
  backgroundMode: 'cover'
}

// ============ 底部导航默认配置 ============

export const defaultFooterConfig: FooterConfig = {
  enabled: true,
  style: 'default',
  backgroundColor: '#ffffff',
  activeColor: '#e93323',
  inactiveColor: '#999999',
  items: [
    { icon: 'home', activeIcon: 'home-fill', text: '首页', link: '/pages/index/index' },
    { icon: 'category', activeIcon: 'category-fill', text: '分类', link: '/pages/category/index' },
    { icon: 'cart', activeIcon: 'cart-fill', text: '购物车', link: '/pages/cart/index' },
    { icon: 'user', activeIcon: 'user-fill', text: '我的', link: '/pages/user/index' }
  ]
}

// ============ 组件默认属性映射 ============

export const componentDefaultProps: Record<ComponentType, BaseComponentProps> = {
  banner: defaultBannerProps,
  search: defaultSearchProps,
  notice: defaultNoticeProps,
  title: defaultTitleProps,
  richText: defaultRichTextProps,
  imageAd: defaultImageAdProps,
  productList: defaultProductListProps,
  categoryNav: defaultCategoryNavProps,
  ranking: defaultRankingProps,
  coupon: defaultCouponProps,
  seckill: defaultSeckillProps,
  groupBuy: defaultGroupBuyProps,
  bargain: defaultBargainProps,
  liveEntry: defaultLiveEntryProps,
  video: defaultVideoProps,
  magicCube: defaultMagicCubeProps,
  navMenu: defaultNavMenuProps,
  tabNav: defaultTabNavProps,
  hotspot: defaultHotspotProps,
  signIn: defaultSignInProps,
  newsRoll: defaultNewsRollProps,
  userInfo: defaultUserInfoProps,
  floatService: defaultFloatServiceProps,
  divider: defaultDividerProps,
  blank: defaultBlankProps
}

// ============ 组件分组配置 ============

export interface ComponentGroupConfig {
  name: string
  label: string
  icon: string
  components: ComponentType[]
}

export const componentGroups: ComponentGroupConfig[] = [
  {
    name: 'basic',
    label: '基础组件',
    icon: 'Grid',
    components: ['banner', 'search', 'notice', 'title', 'richText', 'imageAd']
  },
  {
    name: 'product',
    label: '商品组件',
    icon: 'Goods',
    components: ['productList', 'categoryNav', 'ranking']
  },
  {
    name: 'marketing',
    label: '营销组件',
    icon: 'Present',
    components: ['coupon', 'seckill', 'groupBuy', 'bargain']
  },
  {
    name: 'live',
    label: '直播组件',
    icon: 'VideoCamera',
    components: ['liveEntry']
  },
  {
    name: 'media',
    label: '媒体组件',
    icon: 'Film',
    components: ['video']
  },
  {
    name: 'layout',
    label: '布局组件',
    icon: 'Menu',
    components: ['magicCube', 'navMenu', 'tabNav', 'hotspot', 'divider', 'blank']
  },
  {
    name: 'interactive',
    label: '互动组件',
    icon: 'UserFilled',
    components: ['signIn', 'newsRoll', 'userInfo', 'floatService']
  }
]

// ============ 组件配置列表 ============

export const componentConfigs: ComponentConfig[] = [
  // 基础组件
  {
    type: 'banner',
    name: '轮播图',
    icon: 'Picture',
    group: 'basic',
    defaultProps: defaultBannerProps,
    maxCount: 5
  },
  {
    type: 'search',
    name: '搜索框',
    icon: 'Search',
    group: 'basic',
    defaultProps: defaultSearchProps,
    maxCount: 1
  },
  {
    type: 'notice',
    name: '公告',
    icon: 'Bell',
    group: 'basic',
    defaultProps: defaultNoticeProps,
    maxCount: 3
  },
  {
    type: 'title',
    name: '标题',
    icon: 'Document',
    group: 'basic',
    defaultProps: defaultTitleProps
  },
  {
    type: 'richText',
    name: '富文本',
    icon: 'EditPen',
    group: 'basic',
    defaultProps: defaultRichTextProps
  },
  {
    type: 'imageAd',
    name: '图片广告',
    icon: 'PictureFilled',
    group: 'basic',
    defaultProps: defaultImageAdProps
  },
  // 商品组件
  {
    type: 'productList',
    name: '商品列表',
    icon: 'Goods',
    group: 'product',
    defaultProps: defaultProductListProps
  },
  {
    type: 'categoryNav',
    name: '分类导航',
    icon: 'Grid',
    group: 'product',
    defaultProps: defaultCategoryNavProps
  },
  // 营销组件
  {
    type: 'coupon',
    name: '优惠券',
    icon: 'Ticket',
    group: 'marketing',
    defaultProps: defaultCouponProps
  },
  {
    type: 'seckill',
    name: '秒杀',
    icon: 'Timer',
    group: 'marketing',
    defaultProps: defaultSeckillProps,
    maxCount: 3
  },
  {
    type: 'groupBuy',
    name: '拼团',
    icon: 'UserFilled',
    group: 'marketing',
    defaultProps: defaultGroupBuyProps,
    maxCount: 3
  },
  {
    type: 'bargain',
    name: '砍价',
    icon: 'Scissor',
    group: 'marketing',
    defaultProps: defaultBargainProps,
    maxCount: 3
  },
  // 直播组件
  {
    type: 'liveEntry',
    name: '直播入口',
    icon: 'VideoCamera',
    group: 'live',
    defaultProps: defaultLiveEntryProps,
    maxCount: 3
  },
  // 媒体组件
  {
    type: 'video',
    name: '视频',
    icon: 'Film',
    group: 'media',
    defaultProps: defaultVideoProps
  },
  // 布局组件
  {
    type: 'magicCube',
    name: '魔方',
    icon: 'Grid',
    group: 'layout',
    defaultProps: defaultMagicCubeProps
  },
  {
    type: 'navMenu',
    name: '导航菜单',
    icon: 'Menu',
    group: 'layout',
    defaultProps: defaultNavMenuProps
  },
  {
    type: 'divider',
    name: '分割线',
    icon: 'Minus',
    group: 'layout',
    defaultProps: defaultDividerProps
  },
  {
    type: 'blank',
    name: '辅助空白',
    icon: 'FullScreen',
    group: 'layout',
    defaultProps: defaultBlankProps
  },
  // 新增 P0 组件
  {
    type: 'ranking',
    name: '排行榜',
    icon: 'Goods',
    group: 'product',
    defaultProps: defaultRankingProps,
    maxCount: 3
  },
  {
    type: 'tabNav',
    name: '选项卡',
    icon: 'Menu',
    group: 'layout',
    defaultProps: defaultTabNavProps,
    maxCount: 5
  },
  {
    type: 'hotspot',
    name: '图片热区',
    icon: 'PictureFilled',
    group: 'layout',
    defaultProps: defaultHotspotProps
  },
  // 互动组件（P1）
  {
    type: 'signIn',
    name: '签到日历',
    icon: 'Ticket',
    group: 'interactive',
    defaultProps: defaultSignInProps,
    maxCount: 1
  },
  {
    type: 'newsRoll',
    name: '滚动播报',
    icon: 'Bell',
    group: 'interactive',
    defaultProps: defaultNewsRollProps
  },
  {
    type: 'userInfo',
    name: '用户信息卡',
    icon: 'UserFilled',
    group: 'interactive',
    defaultProps: defaultUserInfoProps,
    maxCount: 1
  },
  {
    type: 'floatService',
    name: '悬浮客服',
    icon: 'ChatDotRound',
    group: 'interactive',
    defaultProps: defaultFloatServiceProps,
    maxCount: 1
  }
]

// ============ 辅助函数 ============

/**
 * 根据组件类型获取默认属性
 */
export function getDefaultProps(type: ComponentType): BaseComponentProps {
  return { ...componentDefaultProps[type] }
}

/**
 * 根据组件类型获取组件配置
 */
export function getComponentConfig(type: ComponentType): ComponentConfig | undefined {
  return componentConfigs.find(c => c.type === type)
}

/**
 * 根据分组获取组件列表
 */
export function getComponentsByGroup(group: ComponentGroup): ComponentConfig[] {
  return componentConfigs.filter(c => c.group === group)
}

/**
 * 生成唯一组件ID
 */
export function generateComponentId(): string {
  return `comp_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
}

/**
 * 创建新组件实例
 */
export function createComponent(type: ComponentType): {
  id: string
  type: ComponentType
  name: string
  props: BaseComponentProps
  isHidden: boolean
} {
  const config = getComponentConfig(type)
  return {
    id: generateComponentId(),
    type,
    name: config?.name || type,
    props: getDefaultProps(type),
    isHidden: false
  }
}
