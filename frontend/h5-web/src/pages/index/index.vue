<template>
  <view class="index-page">
    <!-- 自定义导航栏 -->
    <view class="custom-nav" :class="{ 'nav-scrolled': isScrolled }">
      <view class="status-bar" :style="{ height: statusBarHeight + 'px' }"></view>
      <view class="nav-content">
        <view class="search-bar" @click="goSearch">
          <view class="search-icon">
            <text class="iconfont">🔍</text>
          </view>
          <text class="search-placeholder">搜索商品</text>
        </view>
        <view class="nav-icons">
          <view class="nav-icon" @click="goMessage">
            <text>📩</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 加载状态 -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- 页面内容 -->
    <scroll-view
      v-else
      scroll-y
      class="page-content"
      :style="{ paddingTop: navHeight + 'px' }"
      @scroll="onScroll"
      @scrolltolower="loadMore"
    >
      <!-- 装修组件动态渲染 -->
      <template v-if="diyConfig && diyConfig.components.length > 0">
        <view v-for="comp in diyConfig.components" :key="comp.id" class="diy-component-wrapper">
          <diy-banner v-if="normalizeDiyType(comp.type) === 'banner'" :props="asBannerProps(comp.props)" />
          <diy-product-list v-else-if="normalizeDiyType(comp.type) === 'product-list'" :props="asProductListProps(comp.props)" />
          <diy-category-nav v-else-if="normalizeDiyType(comp.type) === 'category-nav'" :props="asCategoryNavProps(comp.props)" />
          <diy-image-ad v-else-if="normalizeDiyType(comp.type) === 'image-ad'" :props="asImageAdProps(comp.props)" />
          <diy-notice v-else-if="normalizeDiyType(comp.type) === 'notice'" :props="asNoticeProps(comp.props)" />
          <diy-rich-text v-else-if="normalizeDiyType(comp.type) === 'rich-text'" :props="asRichTextProps(comp.props)" />
        </view>
      </template>

      <!-- 默认首页内容 -->
      <template v-else>
        <!-- 轮播图 -->
        <view class="banner-wrapper">
          <swiper class="banner-swiper" indicator-dots indicator-color="rgba(255,255,255,0.5)" indicator-active-color="#fff" autoplay circular>
            <swiper-item v-for="item in banners" :key="item.id">
              <image :src="item.image" mode="aspectFill" class="banner-image" @click="onBannerClick(item)" />
            </swiper-item>
          </swiper>
        </view>

        <!-- 功能菜单 -->
        <view class="menu-section">
          <view class="menu-grid">
            <view class="menu-item" v-for="menu in menus" :key="menu.name" @click="onMenuClick(menu)">
              <view class="menu-icon-wrapper" :style="{ background: menu.bgColor }">
                <text class="menu-icon">{{ menu.icon }}</text>
              </view>
              <text class="menu-text">{{ menu.name }}</text>
            </view>
          </view>
        </view>

        <!-- 公告栏 -->
        <view class="notice-bar" v-if="notices.length">
          <view class="notice-icon">📢</view>
          <swiper class="notice-swiper" vertical autoplay circular :interval="3000">
            <swiper-item v-for="(notice, idx) in notices" :key="idx">
              <text class="notice-text line1">{{ notice }}</text>
            </swiper-item>
          </swiper>
        </view>

        <!-- 直播入口 -->
        <view class="section-card" v-if="showLiveFeatures && liveRooms.length">
          <view class="section-header">
            <view class="section-title">
              <view class="live-dot"></view>
              <text class="title-text">正在直播</text>
            </view>
            <view class="section-more" @click="goLiveList">
              <text>更多</text>
              <text class="more-arrow">›</text>
            </view>
          </view>
          <scroll-view scroll-x class="live-scroll" show-scrollbar="false">
            <view class="live-list">
              <view class="live-card" v-for="room in liveRooms" :key="room.id" @click="goLiveRoom(room)">
                <view class="live-cover-wrapper">
                  <image :src="room.cover" class="live-cover" mode="aspectFill" />
                  <view class="live-badge">
                    <view class="badge-dot"></view>
                    <text>直播中</text>
                  </view>
                  <view class="live-viewers">
                    <text>👁 {{ formatNumber(room.view_count) }}</text>
                  </view>
                </view>
                <view class="live-info">
                  <text class="live-name line1">{{ room.name }}</text>
                  <text class="live-anchor line1">{{ room.anchor_name || '主播' }}</text>
                </view>
              </view>
            </view>
          </scroll-view>
        </view>

        <!-- 热门推荐 -->
        <view class="section-card product-section">
          <view class="section-header">
            <view class="section-title">
              <text class="title-icon">🔥</text>
              <text class="title-text">热门推荐</text>
            </view>
          </view>
          <view class="product-grid">
            <view class="product-card" v-for="product in products" :key="product.id" @click="goProductDetail(product)">
              <view class="product-image-wrapper">
                <image :src="product.images?.[0] || product.image" class="product-image" mode="aspectFill" />
                <view class="product-tag" v-if="product.is_hot">热卖</view>
              </view>
              <view class="product-info">
                <text class="product-name line2">{{ product.name }}</text>
                <view class="product-price-row">
                  <view class="price-wrapper">
                    <text class="price-symbol">¥</text>
                    <text class="price-value">{{ formatPrice(product.price) }}</text>
                  </view>
                  <text class="original-price" v-if="product.original_price > product.price">¥{{ product.original_price }}</text>
                </view>
                <view class="product-sales">
                  <text>已售 {{ formatNumber(product.sales || 0) }}</text>
                </view>
              </view>
            </view>
          </view>
        </view>
      </template>

      <!-- 底部安全区域 -->
      <view class="safe-bottom"></view>
    </scroll-view>
    
    <!-- 悬浮菜单 -->
    <FloatingMenu />
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getProductList, getLiveRoomList } from '@/api'
import { getHomePage, type DiyConfig, type BannerProps, type ProductListProps, type CategoryNavProps, type ImageAdProps, type NoticeProps, type RichTextProps } from '@/api/diy'
import { useFeatureSwitchStore } from '@/store/featureSwitch'
import { useShopStore } from '@/store/shop'
import DiyBanner from '@/components/diy/DiyBanner.vue'
import DiyProductList from '@/components/diy/DiyProductList.vue'
import DiyCategoryNav from '@/components/diy/DiyCategoryNav.vue'
import DiyImageAd from '@/components/diy/DiyImageAd.vue'
import DiyNotice from '@/components/diy/DiyNotice.vue'
import DiyRichText from '@/components/diy/DiyRichText.vue'
import { normalizeDiyComponents, normalizeDiyType, normalizeNoticeContent } from '@/components/diy/typeCompat'
import FloatingMenu from '@/components/common/FloatingMenu.vue'

const featureSwitchStore = useFeatureSwitchStore()
const shopStore = useShopStore()
const showLiveFeatures = computed(() => featureSwitchStore.enableLive)
const showCouponFeatures = computed(() => featureSwitchStore.enableCoupon)

// 从店铺配置获取 banners
const banners = computed(() => shopStore.banners)

// 从店铺配置获取公告
const notices = computed(() => shopStore.shopNotices)

const asBannerProps = (props: Record<string, any>) => props as BannerProps
const asProductListProps = (props: Record<string, any>) => props as ProductListProps
const asCategoryNavProps = (props: Record<string, any>) => props as CategoryNavProps
const asImageAdProps = (props: Record<string, any>) => props as ImageAdProps
// 公告：编辑器历史数据用 notices:[{text,...}]，H5 组件读 content:string[]，两种都要能渲染
const asNoticeProps = (props: Record<string, any>): NoticeProps =>
  ({ ...(props ?? {}), content: normalizeNoticeContent(props) }) as NoticeProps
const asRichTextProps = (props: Record<string, any>) => props as RichTextProps

const statusBarHeight = ref(20)
const navHeight = ref(88)
const isScrolled = ref(false)

const diyConfig = ref<DiyConfig | null>(null)
const loading = ref(true)

const menus = computed(() => {
  const baseMenus = [
    { name: '分类', icon: '📦', path: '/pages/category/index', bgColor: 'linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%)' },
    { name: '我的订单', icon: '📋', path: '/pages/order/list', bgColor: 'linear-gradient(135deg, #a8edea 0%, #fed6e3 100%)' },
    { name: '购物车', icon: '🛒', path: '/pages/cart/index', bgColor: 'linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%)' },
    { name: '我的', icon: '👤', path: '/pages/users/index', bgColor: 'linear-gradient(135deg, #d299c2 0%, #fef9d7 100%)' }
  ]
  
  if (showLiveFeatures.value) {
    baseMenus.unshift({ name: '直播', icon: '📺', path: '/pages/live/list', bgColor: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)' })
  }
  
  if (showCouponFeatures.value) {
    baseMenus.push({ name: '优惠券', icon: '🎫', path: '/pages/users/coupon/list', bgColor: 'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)' })
  }
  
  return baseMenus.slice(0, 5)
})

const liveRooms = ref<any[]>([])
const products = ref<any[]>([])

function getSystemInfo() {
  const systemInfo = uni.getSystemInfoSync()
  statusBarHeight.value = systemInfo.statusBarHeight || 20
  navHeight.value = statusBarHeight.value + 44
}

async function fetchDiyConfig() {
  try {
    const res: any = await getHomePage()
    const config = res?.data ?? res
    const rawComponents: any[] = Array.isArray(config?.components) ? config.components : []

    if (rawComponents.length === 0) {
      console.log('DIY config is empty, using default layout')
      return
    }

    // 组件 type 统一成 kebab-case 后再交给模板匹配：
    // 编辑器历史数据是 camelCase(productList)，新数据与后端默认页是 kebab-case(product-list)
    diyConfig.value = {
      page: config.page ?? { title: '首页', backgroundColor: '#f5f5f5', backgroundImage: '' },
      components: normalizeDiyComponents(rawComponents)
    }
  } catch {
    console.log('No DIY config, using default layout')
  }
}

async function fetchDefaultData() {
  try {
    const promises: Promise<any>[] = [
      getProductList({ recommend: 'hot', page_size: 10 })
    ]
    
    if (showLiveFeatures.value) {
      promises.unshift(getLiveRoomList({ status: 'live', page_size: 5 }))
    }
    
    const results = await Promise.all(promises)
    
    if (showLiveFeatures.value) {
      // results可能是数组（request.ts已提取data），也可能是对象
      const liveRes = results[0]
      const productRes = results[1]
      liveRooms.value = Array.isArray(liveRes) ? liveRes : (liveRes?.data || liveRes?.list || [])
      products.value = Array.isArray(productRes) ? productRes : (productRes?.data || productRes?.list || [])
    } else {
      const productRes = results[0]
      products.value = Array.isArray(productRes) ? productRes : (productRes?.data || productRes?.list || [])
    }
  } catch (e) {
    console.error('Fetch default data error:', e)
  }
}

async function init() {
  loading.value = true
  getSystemInfo()
  
  // 确保功能开关配置已加载
  if (!featureSwitchStore.loaded) {
    await featureSwitchStore.fetchConfig()
  }
  
  await fetchDiyConfig()
  
  if (!diyConfig.value || diyConfig.value.components.length === 0) {
    await fetchDefaultData()
  }
  
  loading.value = false
}

function formatPrice(price: number) {
  return price?.toFixed(2) || '0.00'
}

function formatNumber(num: number) {
  if (num >= 10000) {
    return (num / 10000).toFixed(1) + 'w'
  }
  return num?.toString() || '0'
}

function onScroll(e: any) {
  isScrolled.value = e.detail.scrollTop > 10
}

const goSearch = () => uni.navigateTo({ url: '/pages/goods/search' })
const goMessage = () => uni.navigateTo({ url: '/pages/users/message/list' })
const onBannerClick = (item: any) => { if (item.link) uni.navigateTo({ url: item.link }) }
const TAB_BAR_PAGES = ['/pages/index/index', '/pages/category/index', '/pages/cart/index', '/pages/user/index']
const onMenuClick = (menu: any) => {
  if (TAB_BAR_PAGES.includes(menu.path)) {
    uni.switchTab({ url: menu.path })
  } else {
    uni.navigateTo({ url: menu.path })
  }
}
const goLiveList = () => uni.navigateTo({ url: '/pages/live/list' })
const goLiveRoom = (room: any) => uni.navigateTo({ url: `/pages/live/room?room_id=${room.id}` })
const goProductDetail = (product: any) => uni.navigateTo({ url: `/pages/goods/detail?id=${product.id}` })

function loadMore() {
  // 加载更多商品
}

onMounted(init)
</script>

<style scoped>
.index-page {
  min-height: 100vh;
  background-color: #f5f5f5;
}

/* 导航栏 */
.custom-nav {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 100;
  background: linear-gradient(135deg, #e93323 0%, #ff6b35 100%);
  transition: all 0.3s ease;
}

.custom-nav.nav-scrolled {
  background: #e93323;
  box-shadow: 0 2rpx 10rpx rgba(0, 0, 0, 0.1);
}

.nav-content {
  height: 44px;
  display: flex;
  align-items: center;
  padding: 0 24rpx;
  gap: 20rpx;
}

.search-bar {
  flex: 1;
  display: flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.95);
  border-radius: 36rpx;
  padding: 14rpx 24rpx;
  gap: 12rpx;
}

.search-icon {
  font-size: 28rpx;
  color: #999;
}

.search-placeholder {
  font-size: 26rpx;
  color: #999;
}

.nav-icons {
  display: flex;
  gap: 16rpx;
}

.nav-icon {
  width: 60rpx;
  height: 60rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 50%;
  font-size: 28rpx;
}

/* 加载状态 */
.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  gap: 20rpx;
}

.loading-spinner {
  width: 60rpx;
  height: 60rpx;
  border: 4rpx solid #f0f0f0;
  border-top-color: #e93323;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-text {
  font-size: 28rpx;
  color: #999;
}

/* 页面内容 */
.page-content {
  height: 100vh;
  box-sizing: border-box;
}

/* 轮播图 */
.banner-wrapper {
  padding: 20rpx;
}

.banner-swiper {
  height: 320rpx;
  border-radius: 20rpx;
  overflow: hidden;
}

.banner-image {
  width: 100%;
  height: 100%;
}

/* 功能菜单 */
.menu-section {
  background: #fff;
  margin: 0 20rpx 20rpx;
  border-radius: 20rpx;
  padding: 30rpx 20rpx;
}

.menu-grid {
  display: flex;
  justify-content: space-around;
}

.menu-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12rpx;
}

.menu-icon-wrapper {
  width: 96rpx;
  height: 96rpx;
  border-radius: 24rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.menu-icon {
  font-size: 44rpx;
}

.menu-text {
  font-size: 24rpx;
  color: #333;
}

/* 公告栏 */
.notice-bar {
  display: flex;
  align-items: center;
  background: #fffbe6;
  margin: 0 20rpx 20rpx;
  border-radius: 12rpx;
  padding: 16rpx 20rpx;
  gap: 12rpx;
}

.notice-icon {
  font-size: 32rpx;
}

.notice-swiper {
  flex: 1;
  height: 36rpx;
}

.notice-text {
  font-size: 26rpx;
  color: #666;
  line-height: 36rpx;
}

/* 区块卡片 */
.section-card {
  background: #fff;
  margin: 0 20rpx 20rpx;
  border-radius: 20rpx;
  padding: 24rpx;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20rpx;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8rpx;
}

.title-icon {
  font-size: 32rpx;
}

.title-text {
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
}

.live-dot {
  width: 16rpx;
  height: 16rpx;
  background: #e93323;
  border-radius: 50%;
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.5; transform: scale(1.2); }
}

.section-more {
  display: flex;
  align-items: center;
  font-size: 26rpx;
  color: #999;
}

.more-arrow {
  font-size: 32rpx;
  margin-left: 4rpx;
}

/* 直播列表 */
.live-scroll {
  white-space: nowrap;
  margin: 0 -24rpx;
  padding: 0 24rpx;
}

.live-list {
  display: inline-flex;
  gap: 20rpx;
}

.live-card {
  width: 240rpx;
  display: inline-block;
}

.live-cover-wrapper {
  position: relative;
  width: 240rpx;
  height: 320rpx;
  border-radius: 16rpx;
  overflow: hidden;
}

.live-cover {
  width: 100%;
  height: 100%;
}

.live-badge {
  position: absolute;
  top: 12rpx;
  left: 12rpx;
  display: flex;
  align-items: center;
  gap: 6rpx;
  background: rgba(233, 51, 35, 0.9);
  color: #fff;
  font-size: 20rpx;
  padding: 6rpx 12rpx;
  border-radius: 20rpx;
}

.badge-dot {
  width: 10rpx;
  height: 10rpx;
  background: #fff;
  border-radius: 50%;
  animation: blink 1s infinite;
}

@keyframes blink {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.3; }
}

.live-viewers {
  position: absolute;
  bottom: 12rpx;
  right: 12rpx;
  background: rgba(0, 0, 0, 0.5);
  color: #fff;
  font-size: 20rpx;
  padding: 4rpx 12rpx;
  border-radius: 16rpx;
}

.live-info {
  padding: 12rpx 0;
}

.live-name {
  font-size: 26rpx;
  color: #333;
  display: block;
}

.live-anchor {
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
  display: block;
}

/* 商品区块 */
.product-section {
  padding-bottom: 10rpx;
}

.product-grid {
  display: flex;
  flex-wrap: wrap;
  margin: 0 -10rpx;
}

.product-card {
  width: calc(50% - 20rpx);
  margin: 10rpx;
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.04);
}

.product-image-wrapper {
  position: relative;
  width: 100%;
  height: 320rpx;
}

.product-image {
  width: 100%;
  height: 100%;
}

.product-tag {
  position: absolute;
  top: 0;
  left: 0;
  background: linear-gradient(135deg, #e93323 0%, #ff6b35 100%);
  color: #fff;
  font-size: 20rpx;
  padding: 6rpx 16rpx;
  border-radius: 0 0 16rpx 0;
}

.product-info {
  padding: 16rpx;
}

.product-name {
  font-size: 26rpx;
  color: #333;
  line-height: 1.4;
  height: 72rpx;
}

.product-price-row {
  display: flex;
  align-items: baseline;
  margin-top: 12rpx;
  gap: 8rpx;
}

.price-wrapper {
  display: flex;
  align-items: baseline;
  color: #e93323;
}

.price-symbol {
  font-size: 24rpx;
  font-weight: 600;
}

.price-value {
  font-size: 36rpx;
  font-weight: 700;
}

.original-price {
  font-size: 22rpx;
  color: #999;
  text-decoration: line-through;
}

.product-sales {
  font-size: 22rpx;
  color: #999;
  margin-top: 8rpx;
}

/* 底部安全区域 */
.safe-bottom {
  height: 120rpx;
  padding-bottom: env(safe-area-inset-bottom);
}

/* 文本截断 */
.line1 {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.line2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
