<template>
  <view class="product-detail">
    <!-- 加载状态 -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- 商品内容 -->
    <template v-else-if="product.id">
      <!-- 商品图片轮播 -->
      <view class="swiper-container" :class="{ 'fullscreen': detailConfig.bannerStyle === 'fullscreen' }">
        <swiper 
          class="product-swiper" 
          :style="{ height: detailConfig.bannerHeight + 'rpx' }"
          :indicator-dots="detailConfig.indicatorStyle === 'dot'"
          indicator-color="rgba(255,255,255,0.5)"
          indicator-active-color="#fff"
          autoplay 
          circular
          :current="currentImageIndex"
          @change="onSwiperChange"
        >
          <swiper-item v-for="(img, idx) in product.images" :key="idx">
            <image 
              :src="img" 
              mode="aspectFill" 
              class="product-image" 
              @click="previewImage(idx)" 
            />
          </swiper-item>
        </swiper>
        <view v-if="detailConfig.indicatorStyle === 'number'" class="swiper-indicator">
          {{ currentImageIndex + 1 }}/{{ product.images?.length || 0 }}
        </view>
      </view>

      <!-- 商品基本信息 -->
      <view class="product-info-card">
        <view class="price-section">
          <view class="price-row" :class="{ 'price-highlight': detailConfig.priceStyle === 'highlight', 'price-gradient': detailConfig.priceStyle === 'gradient' }">
            <text class="currency">¥</text>
            <text class="current-price">{{ displayPrice }}</text>
            <text v-if="detailConfig.showOriginalPrice && product.original_price > product.price" class="original-price">
              ¥{{ product.original_price }}
            </text>
          </view>
          <view class="sales-info">
            <text v-if="detailConfig.showSales" class="sales">已售{{ totalSales }}件</text>
            <text v-if="detailConfig.showStock" class="stock">库存{{ product.stock || 0 }}</text>
          </view>
        </view>
        <view v-if="promotionTags.length || promotionDisplayTags.length" class="promotion-tags">
          <view v-for="tag in promotionTags" :key="tag" class="promotion-tag">{{ tag }}</view>
          <view v-for="tag in promotionDisplayTags" :key="tag" class="promotion-tag promo">{{ tag }}</view>
        </view>
        <view class="product-name">{{ product.name }}</view>
        <view v-if="product.tags?.length" class="product-tags">
          <view v-for="tag in product.tags" :key="tag" class="tag-item">{{ tag }}</view>
        </view>
        <view v-if="product.brief" class="product-brief">{{ product.brief }}</view>
      </view>

      <!-- 促销活动详情 -->
      <PromotionList 
        v-if="detailConfig.showPromotion && productPromotions.length > 0" 
        :promotions="productPromotions" 
        class="promotion-section"
      />

      <!-- 规格选择入口 -->
      <view class="spec-entry" @click="openSkuSelector('both')">
        <text class="entry-label">选择</text>
        <view class="entry-content">
          <text class="entry-value">{{ selectedSpecText || '请选择规格数量' }}</text>
          <text class="entry-arrow">></text>
        </view>
      </view>

      <!-- 配送信息 -->
      <view class="delivery-info">
        <view class="info-item">
          <text class="info-label">配送</text>
          <text class="info-value">{{ deliveryInfo }}</text>
        </view>
        <view class="info-item" v-if="detailConfig.showServiceTags">
          <text class="info-label">服务</text>
          <view class="service-tags">
            <text v-for="tag in detailConfig.serviceTags" :key="tag" class="service-tag">{{ tag }}</text>
          </view>
        </view>
      </view>

      <!-- 商品详情 -->
      <view class="detail-section">
        <view class="section-header">
          <text class="section-title">商品详情</text>
        </view>
        <view class="detail-content">
          <view v-if="product.params?.length" class="params-table">
            <view v-for="param in product.params" :key="param.name" class="param-row">
              <text class="param-name">{{ param.name }}</text>
              <text class="param-value">{{ param.value }}</text>
            </view>
          </view>
          <rich-text :nodes="product.description" class="rich-content" />
        </view>
      </view>

      <view class="bottom-placeholder"></view>
    </template>

    <!-- 空状态 -->
    <view v-else class="empty-container">
      <text class="empty-text">商品不存在或已下架</text>
      <view class="back-btn" @click="goBack">返回</view>
    </view>

    <!-- 底部操作栏 -->
    <view class="bottom-bar" v-if="product.id">
      <view class="action-icons">
        <view class="icon-item" @click="goHome">
          <text class="icon">🏠</text>
          <text class="icon-text">首页</text>
        </view>
        <view v-if="detailConfig.footer.showCart" class="icon-item" @click="goCart">
          <view class="cart-badge" v-if="cartCount > 0">{{ cartCount > 99 ? '99+' : cartCount }}</view>
          <text class="icon">🛒</text>
          <text class="icon-text">购物车</text>
        </view>
        <view v-if="detailConfig.footer.showCollect" class="icon-item" @click="toggleCollect">
          <text class="icon">{{ isCollected ? '❤️' : '🤍' }}</text>
          <text class="icon-text">{{ isCollected ? '已收藏' : '收藏' }}</text>
        </view>
      </view>
      <view class="action-buttons">
        <view 
          class="btn add-cart-btn" 
          :class="{ 'btn-square': detailConfig.footer.buttonStyle === 'square' }"
          :style="{ background: `linear-gradient(135deg, ${detailConfig.footer.cartColor}, ${detailConfig.footer.cartColor})` }"
          @click="openSkuSelector('cart')"
        >加入购物车</view>
        <view 
          class="btn buy-btn" 
          :class="{ 'btn-square': detailConfig.footer.buttonStyle === 'square' }"
          :style="{ background: `linear-gradient(135deg, ${detailConfig.footer.buyColor}, ${detailConfig.footer.buyColor})` }"
          @click="openSkuSelector('buy')"
        >立即购买</view>
      </view>
    </view>

    <!-- SKU选择器 -->
    <SkuSelector
      :show="showSkuSelector"
      :product="skuProduct"
      :mode="skuMode"
      :default-specs="selectedSpecs"
      :default-quantity="quantity"
      @close="closeSkuSelector"
      @add-cart="handleAddCart"
      @buy-now="handleBuyNow"
      @change="handleSkuChange"
    />
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { onLoad, onShow, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
import SkuSelector from '../../components/business/SkuSelector.vue'
import PromotionList from '../../components/business/PromotionList.vue'
import { getProductDetail, addToCart as addToCartApi, getCartCount, addCollection, removeCollection } from '../../api'
import { getPromotionsForProducts, type Promotion } from '../../api/promotion'
import { getShareParams } from '../../utils/promoter'
import { useProductDetailConfigStore } from '../../store/productDetailConfig'

const productDetailConfigStore = useProductDetailConfigStore()
const detailConfig = computed(() => productDetailConfigStore.config)

const productId = ref('')
const product = ref<any>({})
const loading = ref(true)
const currentImageIndex = ref(0)
const showSkuSelector = ref(false)
const skuMode = ref<'cart' | 'buy' | 'both'>('both')
const selectedSpecs = ref<Record<string, string>>({})
const quantity = ref(1)
const currentSku = ref<any>(null)
const isCollected = ref(false)
const collectionId = ref('')
const cartCount = ref(0)
const productPromotions = ref<Promotion[]>([])

const totalSales = computed(() => (product.value.sales || 0) + (product.value.virtual_sales || 0))
const showIndicatorDots = computed(() => (product.value.images?.length || 0) > 1)

const displayPrice = computed(() => {
  if (currentSku.value) return currentSku.value.price?.toFixed(2)
  const skus = product.value.skus || []
  if (skus.length > 1) {
    const prices = skus.map((s: any) => s.price)
    const min = Math.min(...prices)
    const max = Math.max(...prices)
    if (min === max) return min.toFixed(2)
    return `${min.toFixed(2)} - ${max.toFixed(2)}`
  }
  return (product.value.price || 0).toFixed(2)
})

const selectedSpecText = computed(() => {
  const values = Object.values(selectedSpecs.value).filter(Boolean)
  if (values.length && quantity.value > 0) return `${values.join(' / ')}，${quantity.value}件`
  return ''
})

const promotionTags = computed(() => {
  const tags: string[] = []
  if (product.value.is_new) tags.push('新品')
  if (product.value.is_hot) tags.push('热卖')
  if (product.value.is_recommend) tags.push('推荐')
  return tags
})

// Computed promotion display tags from active promotions
const promotionDisplayTags = computed(() => {
  return productPromotions.value.map(p => {
    if (!p.rules || p.rules.length === 0) return p.name
    const rule = p.rules[0]
    switch (p.type) {
      case 'full_reduce':
        return `满${rule.condition_value}减${rule.discount_value}`
      case 'full_discount':
        return `满${rule.condition_value}打${(rule.discount_value * 10).toFixed(1)}折`
      case 'full_gift':
        return `满${rule.condition_value}赠`
      default:
        return p.name
    }
  })
})

const deliveryInfo = computed(() => product.value.delivery_info || '全国包邮')

const skuProduct = computed(() => {
  if (!product.value.id) return null
  return {
    id: product.value.id,
    name: product.value.name,
    image: product.value.images?.[0] || product.value.image,
    images: product.value.images,
    price: product.value.price,
    originalPrice: product.value.original_price,
    stock: product.value.stock,
    specs: product.value.specs || [],
    skus: (product.value.skus || []).map((sku: any) => ({
      id: sku.id, specs: sku.specs || {}, price: sku.price, stock: sku.stock, image: sku.image
    }))
  }
})

onLoad((options: any) => {
  // 处理小程序码扫码进入的情况，参数在scene中
  if (options.scene) {
    const scene = decodeURIComponent(options.scene)
    // scene格式: id=xxx 或 id=xxx&promoter_id=xxx
    const params = new URLSearchParams(scene)
    productId.value = params.get('id') || ''
    const promoterId = params.get('promoter_id')
    if (promoterId) uni.setStorageSync('promoter_id', promoterId)
  } else {
    // 普通跳转，参数直接在options中
    productId.value = options.id
    if (options.promoter_id) uni.setStorageSync('promoter_id', options.promoter_id)
  }
})

onShow(() => {
  if (productId.value) { fetchProduct(); fetchCartCount(); productDetailConfigStore.loadConfig() }
})

async function fetchProduct() {
  loading.value = true
  try {
    const res = await getProductDetail(productId.value)
    product.value = res || {}
    if (product.value.specs?.length) {
      product.value.specs.forEach((spec: any) => {
        if (spec.values?.length) selectedSpecs.value[spec.name] = spec.values[0]
      })
      updateCurrentSku()
    }
  } catch (e) {
    console.error('获取商品详情失败:', e)
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally { loading.value = false }
}

async function fetchCartCount() {
  try {
    const res = await getCartCount()
    cartCount.value = res?.count || 0
  } catch (e) { console.error(e) }
}

async function fetchPromotions() {
  try {
    const productIds = [productId.value]
    const categoryIds = product.value.category_id ? [product.value.category_id] : []
    productPromotions.value = await getPromotionsForProducts(productIds, categoryIds)
  } catch (e) {
    console.error('获取促销活动失败:', e)
    productPromotions.value = []
  }
}

function updateCurrentSku() {
  if (!product.value.skus?.length) { currentSku.value = null; return }
  currentSku.value = product.value.skus.find((sku: any) => 
    Object.entries(selectedSpecs.value).every(([key, value]) => sku.specs?.[key] === value)
  ) || null
}

function onSwiperChange(e: any) { currentImageIndex.value = e.detail.current }
function previewImage(index: number) { uni.previewImage({ urls: product.value.images || [], current: index }) }
function openSkuSelector(mode: 'cart' | 'buy' | 'both') { skuMode.value = mode; showSkuSelector.value = true }
function closeSkuSelector() { showSkuSelector.value = false }
function handleSkuChange(data: any) { selectedSpecs.value = data.specs; quantity.value = data.quantity; currentSku.value = data.sku }

async function handleAddCart(data: any) {
  try {
    uni.showLoading({ title: '加入中...' })
    await addToCartApi({ product_id: data.productId, sku_id: data.skuId, quantity: data.quantity })
    uni.hideLoading()
    uni.showToast({ title: '已加入购物车', icon: 'success' })
    closeSkuSelector()
    fetchCartCount()
  } catch (e: any) {
    uni.hideLoading()
    uni.showToast({ title: e.message || '加入失败', icon: 'none' })
  }
}

function handleBuyNow(data: any) {
  closeSkuSelector()
  uni.navigateTo({ url: `/pages/order/confirm?product_id=${data.productId}&sku_id=${data.skuId || ''}&quantity=${data.quantity}` })
}

function goHome() { uni.switchTab({ url: '/pages/index/index' }) }
function goCart() { uni.switchTab({ url: '/pages/cart/index' }) }

async function toggleCollect() {
  try {
    if (isCollected.value && collectionId.value) {
      await removeCollection(collectionId.value)
      isCollected.value = false; collectionId.value = ''
      uni.showToast({ title: '已取消收藏', icon: 'none' })
    } else {
      const res = await addCollection(productId.value)
      isCollected.value = true; collectionId.value = res?.id || ''
      uni.showToast({ title: '收藏成功', icon: 'success' })
    }
  } catch (e: any) { uni.showToast({ title: e.message || '操作失败', icon: 'none' }) }
}

function goBack() { uni.navigateBack({ fail: () => uni.switchTab({ url: '/pages/index/index' }) }) }

onShareAppMessage(() => {
  const shareParams = getShareParams(`/pages/goods/detail?id=${productId.value}`)
  return { title: product.value.name || '精选好物', path: shareParams.path, imageUrl: product.value.images?.[0] }
})

onShareTimeline(() => {
  const shareParams = getShareParams(`/pages/goods/detail?id=${productId.value}`)
  return { title: product.value.name || '精选好物', query: shareParams.query, imageUrl: product.value.images?.[0] }
})
</script>


<style scoped lang="scss">
.product-detail {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: env(safe-area-inset-bottom);
}

.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 60vh;
}

.loading-spinner {
  width: 60rpx;
  height: 60rpx;
  border: 4rpx solid #f0f0f0;
  border-top-color: #ff6b35;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-text {
  margin-top: 20rpx;
  font-size: 28rpx;
  color: #999;
}

.swiper-container {
  position: relative;
}

.product-swiper {
  height: 750rpx;
  background: #fff;
}

.swiper-container.fullscreen .product-swiper {
  height: 100vh;
}

.product-image {
  width: 100%;
  height: 100%;
}

.swiper-indicator {
  position: absolute;
  right: 24rpx;
  bottom: 24rpx;
  background: rgba(0, 0, 0, 0.4);
  color: #fff;
  font-size: 24rpx;
  padding: 8rpx 16rpx;
  border-radius: 20rpx;
}

.product-info-card {
  background: #fff;
  padding: 24rpx;
}

.price-section {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
}

.price-row {
  display: flex;
  align-items: baseline;
}

.price-row.price-highlight .current-price {
  font-size: 60rpx;
  color: #ff4d4f;
}

.price-row.price-gradient .current-price {
  background: linear-gradient(135deg, #ff4d4f, #ff7a45);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  font-size: 56rpx;
}

.currency {
  font-size: 28rpx;
  color: #ff4d4f;
  font-weight: 500;
}

.current-price {
  font-size: 52rpx;
  color: #ff4d4f;
  font-weight: 600;
  line-height: 1;
}

.original-price {
  font-size: 26rpx;
  color: #999;
  text-decoration: line-through;
  margin-left: 16rpx;
}

.sales-info .sales {
  font-size: 24rpx;
  color: #999;
}

.sales-info .stock {
  font-size: 24rpx;
  color: #999;
  margin-left: 16rpx;
}

.promotion-tags {
  display: flex;
  gap: 12rpx;
  margin-top: 16rpx;
}

.promotion-tag {
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  color: #fff;
  font-size: 22rpx;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
}

.promotion-tag.promo {
  background: linear-gradient(135deg, #ff4d4f, #ff7a45);
}

.promotion-section {
  margin-top: 20rpx;
}

.product-name {
  font-size: 32rpx;
  color: #333;
  font-weight: 500;
  line-height: 1.5;
  margin-top: 16rpx;
}

.product-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 12rpx;
  margin-top: 16rpx;
}

.tag-item {
  background: #fff5f0;
  color: #ff6b35;
  font-size: 22rpx;
  padding: 6rpx 16rpx;
  border-radius: 4rpx;
  border: 1rpx solid #ffe0d0;
}

.product-brief {
  font-size: 26rpx;
  color: #666;
  margin-top: 12rpx;
  line-height: 1.6;
}

.spec-entry {
  background: #fff;
  margin-top: 20rpx;
  padding: 28rpx 24rpx;
  display: flex;
  align-items: center;
}

.entry-label {
  font-size: 28rpx;
  color: #999;
  width: 80rpx;
}

.entry-content {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.entry-value {
  font-size: 28rpx;
  color: #333;
}

.entry-arrow {
  font-size: 28rpx;
  color: #ccc;
}

.delivery-info {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx;
}

.info-item {
  display: flex;
  align-items: flex-start;
  padding: 12rpx 0;
}

.info-item:not(:last-child) {
  border-bottom: 1rpx solid #f5f5f5;
}

.info-label {
  font-size: 26rpx;
  color: #999;
  width: 80rpx;
}

.info-value {
  font-size: 26rpx;
  color: #333;
  flex: 1;
}

.service-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.service-tag {
  font-size: 24rpx;
  color: #666;
}

.service-tag::before {
  content: '✓';
  color: #52c41a;
  margin-right: 6rpx;
}

.detail-section {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20rpx;
}

.section-title {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
}

.detail-content {
  margin-top: 20rpx;
}

.params-table {
  background: #f9f9f9;
  border-radius: 12rpx;
  padding: 20rpx;
  margin-bottom: 24rpx;
}

.param-row {
  display: flex;
  padding: 12rpx 0;
}

.param-row:not(:last-child) {
  border-bottom: 1rpx solid #f0f0f0;
}

.param-name {
  font-size: 26rpx;
  color: #999;
  width: 160rpx;
}

.param-value {
  font-size: 26rpx;
  color: #333;
  flex: 1;
}

.rich-content {
  font-size: 28rpx;
  line-height: 1.8;
}

.bottom-placeholder {
  height: 140rpx;
}

.bottom-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: #fff;
  display: flex;
  align-items: center;
  padding: 16rpx 24rpx;
  padding-bottom: calc(16rpx + env(safe-area-inset-bottom));
  border-top: 1rpx solid #f0f0f0;
  z-index: 100;
}

.action-icons {
  display: flex;
}

.icon-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 0 24rpx;
  position: relative;
}

.cart-badge {
  position: absolute;
  top: -8rpx;
  right: 8rpx;
  background: #ff4d4f;
  color: #fff;
  font-size: 20rpx;
  min-width: 32rpx;
  height: 32rpx;
  line-height: 32rpx;
  text-align: center;
  border-radius: 16rpx;
  padding: 0 8rpx;
}

.icon {
  font-size: 44rpx;
}

.icon-text {
  font-size: 20rpx;
  color: #666;
  margin-top: 4rpx;
}

.action-buttons {
  flex: 1;
  display: flex;
  margin-left: 24rpx;
}

.btn {
  flex: 1;
  height: 80rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
  font-weight: 500;
}

.add-cart-btn {
  background: linear-gradient(135deg, #ffa940, #ff7a45);
  color: #fff;
  border-radius: 40rpx 0 0 40rpx;
}

.add-cart-btn.btn-square {
  border-radius: 8rpx 0 0 8rpx;
}

.buy-btn {
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  color: #fff;
  border-radius: 0 40rpx 40rpx 0;
}

.buy-btn.btn-square {
  border-radius: 0 8rpx 8rpx 0;
}

.empty-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 60vh;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
  margin-bottom: 32rpx;
}

.back-btn {
  background: #ff6b35;
  color: #fff;
  font-size: 28rpx;
  padding: 20rpx 60rpx;
  border-radius: 40rpx;
}
</style>
