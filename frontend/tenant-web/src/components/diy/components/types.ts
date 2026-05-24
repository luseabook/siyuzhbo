/**
 * DIY 组件类型定义文件
 * 定义所有装修组件的类型、接口和配置
 * Requirements: 1.1-1.5, 2.1-2.3, 3.1-3.4, 4.1-4.5, 5.1-5.3
 */

// ============ 组件类型枚举 ============

/**
 * 组件类型
 * 包含基础组件、商品组件、营销组件、直播组件、媒体组件、布局组件
 */
export type ComponentType =
  // 基础组件
  | 'banner'      // 轮播图
  | 'search'      // 搜索框
  | 'notice'      // 公告
  | 'title'       // 标题
  | 'richText'    // 富文本
  | 'imageAd'     // 图片广告
  // 商品组件
  | 'productList' // 商品列表
  | 'categoryNav' // 分类导航
  | 'ranking'     // 排行榜
  // 营销组件
  | 'coupon'      // 优惠券
  | 'seckill'     // 秒杀
  | 'groupBuy'    // 拼团
  | 'bargain'     // 砍价
  // 直播组件
  | 'liveEntry'   // 直播入口
  // 媒体组件
  | 'video'       // 视频
  // 布局组件
  | 'magicCube'   // 魔方
  | 'navMenu'     // 导航菜单
  | 'tabNav'      // 选项卡导航
  | 'hotspot'     // 图片热区
  | 'divider'     // 分割线
  | 'blank'       // 辅助空白
  // 互动组件
  | 'signIn'      // 签到日历
  | 'newsRoll'    // 新闻滚动条
  | 'userInfo'    // 用户信息卡
  | 'floatService' // 悬浮客服

/**
 * 组件分组类型
 */
export type ComponentGroup =
  | 'basic'      // 基础组件
  | 'product'    // 商品组件
  | 'marketing'  // 营销组件
  | 'live'       // 直播组件
  | 'media'      // 媒体组件
  | 'layout'     // 布局组件
  | 'interactive' // 互动组件

// ============ 链接配置 ============

/**
 * 链接类型
 */
export type LinkType = 'none' | 'product' | 'category' | 'page' | 'live' | 'url'

/**
 * 统一链接配置接口
 * Requirements: 5.3, 9.1-9.6
 */
export interface LinkConfig {
  /** 链接类型 */
  type: LinkType
  /** 链接值（商品ID、分类ID、页面路径、直播间ID、URL等） */
  value: string
  /** 链接标题（用于显示） */
  title?: string
}

// ============ 基础组件属性 ============

/**
 * 组件基础属性接口
 * 所有组件都应包含这些属性
 * Requirements: 5.1, 5.2
 */
export interface BaseComponentProps {
  /** 上边距 */
  marginTop?: number
  /** 下边距 */
  marginBottom?: number
  /** 左边距 */
  marginLeft?: number
  /** 右边距 */
  marginRight?: number
  /** 背景颜色 */
  backgroundColor?: string
  /** 背景图片 */
  backgroundImage?: string
  /** 扩展属性槽 */
  [key: string]: unknown
}

// ============ DIY 组件接口 ============

/**
 * DIY 组件基础接口
 */
export interface DIYComponent<T extends BaseComponentProps = BaseComponentProps> {
  /** 组件唯一标识 */
  id: string
  /** 组件类型 */
  type: ComponentType
  /** 组件名称 */
  name: string
  /** 组件属性 */
  props: T
  /** 是否隐藏 */
  isHidden?: boolean
}

/**
 * 组件配置接口（用于组件库）
 */
export interface ComponentConfig {
  /** 组件类型 */
  type: ComponentType
  /** 组件名称 */
  name: string
  /** 组件图标 */
  icon: string
  /** 组件分组 */
  group: ComponentGroup
  /** 默认属性 */
  defaultProps: BaseComponentProps
  /** 最大添加数量限制 */
  maxCount?: number
}

// ============ 轮播图组件 ============

export interface BannerImage {
  url: string
  link: LinkConfig
}

export interface BannerProps extends BaseComponentProps {
  images: BannerImage[]
  height: number
  autoplay: boolean
  interval: number
  indicatorType: 'dot' | 'number' | 'none'
  indicatorPosition: 'left' | 'center' | 'right'
  indicatorColor: string
  indicatorActiveColor: string
  borderRadius: number
}

// ============ 搜索框组件 ============

export interface SearchProps extends BaseComponentProps {
  placeholder: string
  borderRadius: number
  backgroundColor: string
  textAlign: 'left' | 'center' | 'right'
  textColor: string
  iconColor: string
}

// ============ 公告组件 ============

export interface NoticeItem {
  text: string
  link: LinkConfig
}

export interface NoticeProps extends BaseComponentProps {
  notices: NoticeItem[]
  backgroundColor: string
  textColor: string
  speed: number
  showIcon: boolean
  iconColor: string
}

// ============ 标题组件 ============

export interface TitleProps extends BaseComponentProps {
  text: string
  fontSize: number
  fontWeight: 'normal' | 'bold' | '500' | '600'
  color: string
  align: 'left' | 'center' | 'right'
  showMore: boolean
  moreText: string
  moreLink: LinkConfig
}

// ============ 富文本组件 ============

export interface RichTextProps extends BaseComponentProps {
  content: string
  padding: number
}

// ============ 图片广告组件 ============

export interface ImageAdItem {
  url: string
  link: LinkConfig
}

export interface ImageAdProps extends BaseComponentProps {
  layout: 'single' | 'row2' | 'row3' | 'row4' | 'left1right2'
  images: ImageAdItem[]
  gap: number
  borderRadius: number
}

// ============ 商品列表组件 ============

export interface ProductListProps extends BaseComponentProps {
  title: string
  showTitle: boolean
  layout: 'one' | 'two' | 'three' | 'list'
  source: 'manual' | 'category' | 'new' | 'hot' | 'recommend'
  productIds: number[]
  categoryId: number
  limit: number
  showPrice: boolean
  showOriginalPrice: boolean
  showSales: boolean
  showCart: boolean
  cardStyle: 'shadow' | 'border' | 'none'
  priceColor: string
  buttonColor: string
  borderRadius: number
}

// ============ 分类导航组件 ============

export interface CategoryNavItem {
  id: number
  name: string
  icon: string
  image: string
  link: LinkConfig
}

export interface CategoryNavProps extends BaseComponentProps {
  style: 'icon' | 'image'
  columns: number
  rows: number
  categories: CategoryNavItem[]
  showName: boolean
  nameColor: string
  iconSize: number
  gap: number
}

// ============ 优惠券组件（新增） ============
// Requirements: 1.1, 1.4, 1.5

export interface CouponProps extends BaseComponentProps {
  /** 标题 */
  title: string
  /** 是否显示标题 */
  showTitle: boolean
  /** 布局方式 */
  layout: 'scroll' | 'list' | 'grid'
  /** 数据源 */
  source: 'auto' | 'manual'
  /** 手动选择的优惠券ID列表 */
  couponIds: number[]
  /** 显示数量限制 */
  limit: number
  /** 样式 */
  style: 'card' | 'ticket'
  /** 主题色 */
  themeColor: string
  /** 按钮文字 */
  buttonText: string
}

// ============ 秒杀组件（新增） ============
// Requirements: 1.2, 1.4, 1.5

export interface SeckillProps extends BaseComponentProps {
  /** 标题 */
  title: string
  /** 是否显示标题 */
  showTitle: boolean
  /** 是否显示倒计时 */
  showCountdown: boolean
  /** 布局方式 */
  layout: 'scroll' | 'list' | 'grid'
  /** 数据源 */
  source: 'current' | 'upcoming' | 'manual'
  /** 手动选择的活动ID */
  activityId?: number
  /** 显示数量限制 */
  limit: number
  /** 主题色 */
  themeColor: string
  /** 倒计时背景色 */
  countdownBgColor: string
  /** 倒计时文字色 */
  countdownTextColor: string
}

// ============ 拼团组件（新增） ============
// Requirements: 1.3, 1.4, 1.5

export interface GroupBuyProps extends BaseComponentProps {
  /** 标题 */
  title: string
  /** 是否显示标题 */
  showTitle: boolean
  /** 布局方式 */
  layout: 'scroll' | 'list' | 'grid'
  /** 是否显示参与人数 */
  showParticipants: boolean
  /** 数据源 */
  source: 'hot' | 'new' | 'manual'
  /** 手动选择的商品ID列表 */
  productIds: number[]
  /** 显示数量限制 */
  limit: number
  /** 主题色 */
  themeColor: string
  /** 按钮文字 */
  buttonText: string
}

// ============ 砍价组件（新增） ============

export interface BargainProps extends BaseComponentProps {
  /** 标题 */
  title: string
  /** 是否显示标题 */
  showTitle: boolean
  /** 布局方式 */
  layout: 'scroll' | 'list' | 'grid'
  /** 是否显示进度 */
  showProgress: boolean
  /** 数据源 */
  source: 'hot' | 'new' | 'manual'
  /** 手动选择的商品ID列表 */
  productIds: number[]
  /** 显示数量限制 */
  limit: number
  /** 主题色 */
  themeColor: string
}

// ============ 直播入口组件（新增） ============
// Requirements: 2.1, 2.2, 2.3

export interface LiveEntryProps extends BaseComponentProps {
  /** 标题 */
  title: string
  /** 是否显示标题 */
  showTitle: boolean
  /** 布局方式 */
  layout: 'card' | 'list' | 'float'
  /** 数据源（直播状态筛选） */
  source: 'live' | 'upcoming' | 'replay' | 'all'
  /** 显示数量限制 */
  limit: number
  /** 是否显示状态标签 */
  showStatus: boolean
  /** 是否显示观看人数 */
  showViewers: boolean
  /** 主题色 */
  themeColor: string
  /** 悬浮按钮位置（仅 float 布局） */
  floatPosition: 'left-bottom' | 'right-bottom' | 'left-top' | 'right-top'
}

// ============ 视频组件（新增） ============
// Requirements: 3.1, 3.2, 3.3, 3.4

export interface VideoProps extends BaseComponentProps {
  /** 视频URL */
  videoUrl: string
  /** 封面图 */
  coverImage: string
  /** 是否自动播放 */
  autoplay: boolean
  /** 是否循环播放 */
  loop: boolean
  /** 是否静音 */
  muted: boolean
  /** 宽高比 */
  aspectRatio: '16:9' | '4:3' | '1:1' | '9:16'
  /** 圆角 */
  borderRadius: number
  /** 是否显示控制条 */
  showControls: boolean
  /** 是否显示播放按钮 */
  showPlayButton: boolean
}

// ============ 魔方组件（新增） ============
// Requirements: 4.1, 4.2

export interface MagicCubeItem {
  /** 图片URL */
  image: string
  /** 链接配置 */
  link: LinkConfig
  /** 列跨度（自定义布局） */
  colspan?: number
  /** 行跨度（自定义布局） */
  rowspan?: number
}

export interface MagicCubeProps extends BaseComponentProps {
  /** 布局类型 */
  layout: 'row2' | 'row3' | 'row4' | 'left1right2' | 'top1bottom2' | 'left2right1' | 'custom'
  /** 间距 */
  gap: number
  /** 圆角 */
  borderRadius: number
  /** 格子项 */
  items: MagicCubeItem[]
  /** 自定义布局行数 */
  customRows?: number
  /** 自定义布局列数 */
  customCols?: number
}

// ============ 导航菜单组件（新增） ============
// Requirements: 4.3

export interface NavMenuItem {
  /** 图标 */
  icon: string
  /** 文字 */
  text: string
  /** 链接配置 */
  link: LinkConfig
  /** 图标颜色 */
  iconColor?: string
}

export interface NavMenuProps extends BaseComponentProps {
  /** 菜单项 */
  items: NavMenuItem[]
  /** 列数 */
  columns: number
  /** 行数 */
  rows: number
  /** 图标大小 */
  iconSize: number
  /** 文字大小 */
  textSize: number
  /** 文字颜色 */
  textColor: string
  /** 间距 */
  gap: number
  /** 是否显示文字 */
  showText: boolean
}

// ============ 分割线组件（新增） ============
// Requirements: 4.4

export interface DividerProps extends BaseComponentProps {
  /** 分割线样式 */
  style: 'solid' | 'dashed' | 'dotted'
  /** 分割线颜色 */
  color: string
  /** 分割线粗细 */
  thickness: number
  /** 左右边距 */
  paddingHorizontal: number
}

// ============ 辅助空白组件 ============

export interface BlankProps extends BaseComponentProps {
  /** 空白高度 */
  height: number
}

// ============ 选项卡导航组件 ============

export interface TabNavItem {
  /** 标签名称 */
  title: string
  /** 数据源类型 */
  source: 'category' | 'hot' | 'new' | 'recommend' | 'manual'
  /** 分类ID (source=category时) */
  categoryId?: number
  /** 手动商品ID列表 (source=manual时) */
  productIds?: number[]
  /** 显示数量 */
  limit: number
}

export interface TabNavProps extends BaseComponentProps {
  /** 选项卡项列表 */
  tabs: TabNavItem[]
  /** 选项卡样式 */
  tabStyle: 'line' | 'card' | 'pill'
  /** 选中颜色 */
  activeColor: string
  /** 未选中颜色 */
  inactiveColor: string
  /** 商品布局 */
  productLayout: 'two' | 'three' | 'list'
  /** 显示价格 */
  showPrice: boolean
  /** 显示购物车 */
  showCart: boolean
  /** 价格颜色 */
  priceColor: string
}

// ============ 排行榜组件 ============

export interface RankingProps extends BaseComponentProps {
  /** 标题 */
  title: string
  /** 排行榜类型 */
  rankType: 'hot' | 'new' | 'price' | 'rating'
  /** 显示数量 */
  limit: number
  /** 是否显示排名标签 */
  showBadge: boolean
  /** 主题色 */
  themeColor: string
  /** 是否显示序号 */
  showIndex: boolean
  /** 显示价格 */
  showPrice: boolean
  /** 卡片风格 */
  cardStyle: 'shadow' | 'border' | 'none'
}

// ============ 图片热区组件 ============

export interface HotspotArea {
  /** 区域左偏移 (百分比 0-100) */
  left: number
  /** 区域上偏移 (百分比 0-100) */
  top: number
  /** 区域宽度 (百分比 0-100) */
  width: number
  /** 区域高度 (百分比 0-100) */
  height: number
  /** 链接配置 */
  link: LinkConfig
  /** 提示文字 */
  tooltip?: string
}

export interface HotspotProps extends BaseComponentProps {
  /** 底图URL */
  image: string
  /** 热区列表 */
  areas: HotspotArea[]
  /** 底图高度 */
  imageHeight: number
  /** 圆角 */
  borderRadius: number
}

// ============ 签到日历组件 ============

export interface SignInProps extends BaseComponentProps {
  /** 标题 */
  title: string
  /** 主题色 */
  themeColor: string
  /** 已签到天数（预览用） */
  signedDays: number
  /** 连签奖励天数 */
  rewardDays: number[]
  /** 显示积分 */
  showPoints: boolean
}

// ============ 新闻滚动条组件 ============

export interface NewsRollItem {
  text: string
  link: LinkConfig
}

export interface NewsRollProps extends BaseComponentProps {
  /** 滚动文字列表 */
  items: NewsRollItem[]
  /** 滚动速度 (ms) */
  speed: number
  /** 背景色 */
  bgColor: string
  /** 文字色 */
  textColor: string
  /** 显示图标 */
  showIcon: boolean
  /** 滚动类型 */
  rollType: 'buying' | 'custom'
}

// ============ 用户信息卡组件 ============

export interface UserInfoProps extends BaseComponentProps {
  /** 背景类型 */
  bgType: 'color' | 'gradient' | 'image'
  /** 背景色 */
  bgColor: string
  /** 渐变起始色 */
  gradientStart: string
  /** 渐变结束色 */
  gradientEnd: string
  /** 背景图 */
  bgImage: string
  /** 显示等级 */
  showLevel: boolean
  /** 显示积分 */
  showPoints: boolean
  /** 显示余额 */
  showBalance: boolean
  /** 显示优惠券 */
  showCoupon: boolean
}

// ============ 悬浮客服组件 ============

export interface FloatServiceProps extends BaseComponentProps {
  /** 位置 */
  position: 'right-bottom' | 'left-bottom'
  /** 主颜色 */
  themeColor: string
  /** 客服类型 */
  serviceType: 'wechat' | 'phone' | 'chat'
  /** 客服值（微信号/手机号/聊天链接） */
  serviceValue: string
  /** 按钮文字 */
  buttonText: string
  /** 显示文字 */
  showText: boolean
}

// ============ 页面设置 ============

export interface PageSettings {
  /** 页面标题 */
  title: string
  /** 背景颜色 */
  backgroundColor: string
  /** 背景图片 */
  backgroundImage: string
  /** 背景模式 */
  backgroundMode: 'cover' | 'contain' | 'repeat'
}

// ============ 底部导航配置 ============

export interface FooterItem {
  /** 图标 */
  icon: string
  /** 选中图标 */
  activeIcon: string
  /** 文字 */
  text: string
  /** 链接路径 */
  link: string
}

export interface FooterConfig {
  /** 是否启用 */
  enabled: boolean
  /** 样式 */
  style: 'default' | 'custom'
  /** 背景颜色 */
  backgroundColor: string
  /** 选中颜色 */
  activeColor: string
  /** 未选中颜色 */
  inactiveColor: string
  /** 菜单项 */
  items: FooterItem[]
}

// ============ 完整页面配置 ============

export interface DiyPageConfig {
  /** 页面设置 */
  page: PageSettings
  /** 组件列表 */
  components: DIYComponent[]
  /** 底部导航配置 */
  footer: FooterConfig
}

// ============ 组件属性联合类型 ============

export type ComponentProps =
  | BannerProps
  | SearchProps
  | NoticeProps
  | TitleProps
  | RichTextProps
  | ImageAdProps
  | ProductListProps
  | CategoryNavProps
  | CouponProps
  | SeckillProps
  | GroupBuyProps
  | BargainProps
  | LiveEntryProps
  | VideoProps
  | MagicCubeProps
  | NavMenuProps
  | DividerProps
  | BlankProps

// ============ 类型守卫函数 ============

/**
 * 检查属性是否包含基础属性
 */
export function hasBaseProps(props: unknown): props is BaseComponentProps {
  if (typeof props !== 'object' || props === null) {
    return false
  }
  // 基础属性都是可选的，所以只需要检查是否是对象
  return true
}

/**
 * 检查组件类型是否有效
 */
export function isValidComponentType(type: string): type is ComponentType {
  const validTypes: ComponentType[] = [
    'banner', 'search', 'notice', 'title', 'richText', 'imageAd',
    'productList', 'categoryNav', 'ranking',
    'coupon', 'seckill', 'groupBuy', 'bargain',
    'liveEntry',
    'video',
    'magicCube', 'navMenu', 'tabNav', 'hotspot', 'divider', 'blank',
    'signIn', 'newsRoll', 'userInfo', 'floatService'
  ]
  return validTypes.includes(type as ComponentType)
}

/**
 * 检查链接配置是否有效
 */
export function isValidLinkConfig(link: unknown): link is LinkConfig {
  if (typeof link !== 'object' || link === null) {
    return false
  }
  const linkObj = link as Record<string, unknown>
  const validTypes: LinkType[] = ['none', 'product', 'category', 'page', 'live', 'url']
  return (
    typeof linkObj.type === 'string' &&
    validTypes.includes(linkObj.type as LinkType) &&
    typeof linkObj.value === 'string'
  )
}
