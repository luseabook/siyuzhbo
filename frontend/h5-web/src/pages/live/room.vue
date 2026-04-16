<template>
  <view class="live-room-page" :class="{ 'is-landscape': isLandscape }">
    <!-- 视频播放器区域 -->
    <view class="player-container">
      <!-- 使用阿里云播放器组件（支持 H5 和小程序） -->
      <AliPlayer
        v-if="roomInfo.play_url"
        ref="playerRef"
        :src="roomInfo.play_url"
        :poster="roomInfo.cover"
        :autoplay="true"
        :muted="isMuted"
        :controls="false"
        :is-live="true"
        object-fit="contain"
        class="video-player"
        @play="onVideoPlay"
        @error="onVideoError"
        @ready="onPlayerReady"
        @waiting="onPlayerWaiting"
      />
      
      <!-- 加载中状态 -->
      <view v-if="loading" class="loading-overlay">
        <view class="loading-spinner"></view>
        <text class="loading-text">直播加载中...</text>
      </view>
      
      <!-- 直播结束状态 -->
      <view v-if="roomInfo.status === 'ended'" class="ended-overlay">
        <image :src="roomInfo.cover || '/static/default-cover.png'" class="ended-bg" mode="aspectFill" />
        <view class="ended-content">
          <text class="ended-text">直播已结束</text>
          <view class="ended-btn" @click="goPlayback" v-if="roomInfo.enable_playback">观看回放</view>
        </view>
      </view>
      
      <!-- 顶部信息栏（升级版） -->
      <view class="top-bar">
        <view class="room-info" @click="showAnchorInfo">
          <!-- LIVE 脉冲标签 -->
          <view class="live-badge">
            <view class="live-dot"></view>
            <text class="live-text">LIVE</text>
          </view>
          <!-- 主播头像（动态渐变边框） -->
          <view class="avatar-ring">
            <image :src="roomInfo.anchor_avatar || '/static/default-avatar.png'" class="anchor-avatar" />
          </view>
          <view class="room-text">
            <text class="room-name">{{ roomInfo.name }}</text>
            <text class="viewer-count">{{ formatNumber(roomInfo.view_count) }}人在看</text>
          </view>
          <view class="follow-btn" v-if="!isFollowed" @click.stop="followAnchor">+关注</view>
          <view class="follow-btn followed" v-else>✓</view>
        </view>
        <view class="top-actions">
          <!-- 在线用户头像列 -->
          <view class="online-users" v-if="onlineUsers.length > 0">
            <image v-for="(u, idx) in onlineUsers.slice(0, 3)" :key="u.id || idx" class="online-avatar" :src="u.avatar || '/static/default-avatar.png'" />
            <text class="online-count">{{ formatNumber(roomInfo.view_count) }}</text>
          </view>
          <view class="action-icon" @click="toggleMute">{{ isMuted ? '🔇' : '🔊' }}</view>
          <view class="close-btn" @click="closeLive">✕</view>
        </view>
      </view>
      
      <!-- 跑马灯 -->
      <view class="marquee-container" v-if="roomInfo.features?.enable_marquee && roomInfo.marquee?.content">
        <view class="marquee-content" :style="marqueeStyle">{{ roomInfo.marquee.content }}</view>
      </view>
      
      <!-- 外链商品推荐弹窗 -->
      <view class="external-link-card" v-if="externalLinkProduct" @click="handleExternalLinkClick">
        <view class="external-badge">推荐</view>
        <image v-if="externalLinkProduct.image" :src="externalLinkProduct.image" class="external-image" mode="aspectFill" />
        <view class="external-info">
          <text class="external-title">{{ externalLinkProduct.title }}</text>
          <text class="external-price" v-if="externalLinkProduct.price">¥{{ externalLinkProduct.price }}</text>
          <text class="external-hint" v-else>点击复制链接</text>
        </view>
        <view class="external-btn">去看看</view>
      </view>

      <!-- 当前讲解商品弹窗 -->
      <view class="explaining-product" v-if="explainingProduct" :class="{ 'is-sold-out': explainingProduct.is_sold_out }" @click="handleBuyProduct(explainingProduct)">
        <image :src="explainingProduct.product_image" class="explaining-image" />
        <view class="explaining-info">
          <text class="explaining-name">{{ explainingProduct.product_name }}</text>
          <view class="explaining-price-row">
            <text class="explaining-price">{{ getRoomProductPriceLabel(explainingProduct) }}</text>
            <text class="explaining-sales">已售{{ explainingProduct.sales_count || 0 }}件</text>
            <text class="explaining-sold-out" v-if="explainingProduct.is_sold_out">已售罄</text>
          </view>
        </view>
        <view class="explaining-btn" :class="{ 'is-disabled': explainingProduct.is_sold_out }">{{ explainingProduct.is_sold_out ? '已售罄' : '立即购买' }}</view>
      </view>
    </view>

    <!-- 弹幕区域（升级版） -->
    <scroll-view scroll-y class="danmaku-area" :scroll-top="danmakuScrollTop" :scroll-with-animation="true">
      <view class="system-message" v-if="systemMessage"><text>{{ systemMessage }}</text></view>
      <view v-for="(item, index) in danmakuList" :key="item.id || index" class="danmaku-item-wrap">
        <!-- VIP 进场横幅 -->
        <view v-if="item.type === 'vip_enter'" class="vip-enter-banner">
          <text class="vip-enter-text">🌟 {{ item.nickname }} 进入直播间</text>
        </view>
        <!-- 订单播报 -->
        <view v-else-if="item.type === 'order'" class="order-feed">
          <text class="order-text">🛒 {{ item.nickname }} 购买了 {{ item.product_name }}</text>
        </view>
        <!-- 系统消息 -->
        <view v-else-if="item.is_official || item.type === 'system'" class="system-bubble">
          <text class="system-text">{{ item.content }}</text>
        </view>
        <!-- 进场消息 -->
        <view v-else-if="item.type === 'enter'" class="enter-message">
          <text class="enter-text">{{ item.nickname }} 进入直播间</text>
        </view>
        <!-- 普通弹幕（气泡样式） -->
        <view v-else class="danmaku-item" :class="{ 'is-self': item.is_self }">
          <image v-if="item.avatar" :src="item.avatar" class="danmaku-avatar" />
          <view class="danmaku-content-wrap">
            <view class="danmaku-meta">
              <text v-if="item.level" class="level-badge" :style="{ background: getLevelColor(item.level) }">Lv.{{ item.level }}</text>
              <text class="danmaku-nickname" :class="{ 'is-anchor': item.is_anchor }">{{ item.nickname }}</text>
              <text v-if="item.is_anchor" class="anchor-tag">主播</text>
            </view>
            <text class="danmaku-text">{{ item.content }}</text>
          </view>
        </view>
      </view>
      <view class="new-message-tip" v-if="hasNewMessage" @click="scrollToBottom"><text>有新消息 ↓</text></view>
    </scroll-view>
    
    <!-- 右侧功能按钮 -->
    <view class="side-actions">
      <!-- 连麦按钮 -->
      <RTCApplyButton
        ref="rtcApplyButtonRef"
        :room-id="roomId"
        :visible="roomInfo.status === 'live'"
        :rtc-enabled="rtcEnabled"
        @state-change="handleRTCStateChange"
        @join-success="handleRTCJoinSuccess"
        @leave="handleRTCLeave"
      />
      <!-- 观看奖励 -->
      <LiveReward
        ref="liveRewardRef"
        :room-id="roomId"
        :visible="roomInfo.status === 'live'"
        @claim-success="handleRewardClaimSuccess"
      />
      <!-- 签到 -->
      <LiveSignIn
        ref="liveSignInRef"
        :room-id="roomId"
        :visible="roomInfo.status === 'live' && (roomInfo.features?.enableSignIn || roomInfo.features?.enable_sign_in)"
        @sign-in-success="handleSignInSuccess"
      />
    </view>

    <!-- 红包雨动画 -->
    <RedPacketRain
      :active="showRedPacketRain"
      :duration="redPacketRainDuration"
      :packet-count="redPacketRainCount"
      @packet-click="handleRedPacketClick"
      @rain-end="handleRedPacketRainEnd"
    />

    <!-- 红包领取弹窗 -->
    <RedPacketPopup
      :visible="showRedPacketPopup"
      :red-packet="currentRedPacket"
      :room-id="roomId"
      @close="closeRedPacketPopup"
      @claim-success="handleRedPacketClaimSuccess"
      @claim-fail="handleRedPacketClaimFail"
    />

    <!-- 红包领取结果 -->
    <RedPacketResult
      :visible="showRedPacketResult"
      :result="redPacketClaimResult"
      @close="closeRedPacketResult"
    />

    <!-- 红包悬浮组件（定时红包倒计时） -->
    <RedPacketFloat
      :room-id="roomId"
      :red-packets="activeRedPackets"
      @claim-success="handleFloatRedPacketClaimSuccess"
      @claim-fail="handleFloatRedPacketClaimFail"
    />

    <!-- 底部操作栏 -->
    <view class="bottom-bar">
      <view class="input-area">
        <input class="danmaku-input" v-model="inputContent" placeholder="说点什么..." :disabled="isMuted || !canSendDanmaku" @confirm="sendDanmaku" />
        <view class="send-btn" @click="sendDanmaku" v-if="inputContent.trim()">发送</view>
      </view>
      <view class="action-buttons">
        <view class="action-item" @click="showProductList = true">
          <view class="action-icon-wrap"><text class="action-icon">🛒</text><view class="badge" v-if="productList.length">{{ productList.length }}</view></view>
          <text class="action-label">商品</text>
        </view>
        <view class="action-item" @click="handleLike">
          <view class="action-icon-wrap like-icon" :class="{ 'is-liked': isLiked }"><text class="action-icon">❤️</text></view>
          <text class="action-label">{{ formatNumber(roomInfo.like_count) }}</text>
        </view>
        <view class="action-item" @click="handleShare">
          <view class="action-icon-wrap"><text class="action-icon">📤</text></view>
          <text class="action-label">分享</text>
        </view>
        <view class="action-item" @click="showMoreActions = true">
          <view class="action-icon-wrap"><text class="action-icon">⋯</text></view>
          <text class="action-label">更多</text>
        </view>
      </view>
    </view>
    
    <!-- 点赞动画 -->
    <view class="like-animation-container">
      <view v-for="like in likeAnimations" :key="like.id" class="like-heart" :style="{ left: like.x + 'px', animationDelay: like.delay + 's' }">❤️</view>
    </view>
    
    <!-- 商品列表弹窗 -->
    <view class="products-modal" v-if="showProductList" @click="showProductList = false">
      <view class="products-content" @click.stop>
        <view class="products-header">
          <text class="products-title">直播间商品 ({{ productList.length }})</text>
          <view class="products-close" @click="showProductList = false">✕</view>
        </view>
        <scroll-view scroll-y class="products-scroll">
          <view v-if="!productList.length" class="products-empty"><text>暂无商品</text></view>
          <view class="product-item" v-for="(product, idx) in productList" :key="product.id" :class="{ 'is-explaining': product.is_explaining, 'is-sold-out': product.is_sold_out }" @click="goProductDetail(product)">
            <view class="product-index" :class="{ 'is-explaining': product.is_explaining }">{{ idx + 1 }}</view>
            <image :src="product.product_image" class="product-image" mode="aspectFill" />
            <view class="product-info">
              <text class="product-name">{{ product.product_name }}</text>
            <view class="product-price-row">
              <text class="product-price">{{ getRoomProductPriceLabel(product) }}</text>
              <text class="product-sales" v-if="product.sales_count">已售{{ product.sales_count }}件</text>
            </view>
            </view>
            <view class="product-action">
              <view class="explaining-tag" v-if="product.is_explaining">讲解中</view>
              <view class="sold-out-tag" v-if="product.is_sold_out">已售罄</view>
              <view class="buy-btn" :class="{ 'is-disabled': product.is_sold_out }" @click.stop="handleBuyProduct(product)">{{ product.is_sold_out ? '已售罄' : '购买' }}</view>
            </view>
          </view>
        </scroll-view>
      </view>
    </view>
    
    <!-- 更多操作弹窗 -->
    <view class="more-modal" v-if="showMoreActions" @click="showMoreActions = false">
      <view class="more-content" @click.stop>
        <view class="more-item" @click="toggleLandscape"><text class="more-icon">📱</text><text>{{ isLandscape ? '竖屏模式' : '横屏模式' }}</text></view>
        <view class="more-item" @click="toggleObjectFit"><text class="more-icon">🖼</text><text>{{ objectFit === 'contain' ? '填充画面' : '适应画面' }}</text></view>
        <view class="more-item" @click="reportRoom"><text class="more-icon">⚠️</text><text>举报</text></view>
        <view class="more-cancel" @click="showMoreActions = false">取消</view>
      </view>
    </view>
  </view>
</template>


<script setup lang="ts">
import { ref, computed, onUnmounted, nextTick } from 'vue'
import { onLoad, onUnload, onShow, onHide, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
import { getLiveRoomDetail, getLiveRoomExternalProduct, enterLiveRoom, leaveLiveRoom, likeLiveRoom, getLiveRoomProducts, sendComment, getRedPacketInfo, getActiveRedPackets } from '../../api'
import { buildExternalLinkWebViewRoute, isSupportedExternalLinkUrl, sanitizeExternalLinkUrl } from '../../utils/externalLink'
import { getLiveRoomProductPriceLabel, resolveLiveRoomProductNavigation } from '../../utils/liveRoomProduct'
import { getShareParams } from '../../utils/promoter'
import { useFeatureSwitchStore } from '../../store/featureSwitch'
import AliPlayer from '../../components/live/AliPlayer.vue'
import LiveReward from '../../components/live/LiveReward.vue'
import LiveSignIn from '../../components/live/LiveSignIn.vue'
import RedPacketRain from '../../components/live/RedPacketRain.vue'
import RedPacketFloat from '../../components/live/RedPacketFloat.vue'
import RedPacketPopup from '../../components/live/RedPacketPopup.vue'
import RedPacketResult from '../../components/live/RedPacketResult.vue'
import { RTCApplyButton } from '../../components/live/rtc'
import { getRTCStatus, type RTCStatusResponse } from '../../api/rtc'

// Feature switch check (Requirements 16.2: Hide live features in review mode)
const featureSwitchStore = useFeatureSwitchStore()

interface DanmakuItem { id: string; nickname: string; avatar?: string; content: string; is_self?: boolean; is_official?: boolean; is_anchor?: boolean; type?: 'chat' | 'enter' | 'vip_enter' | 'system' | 'order'; level?: number; product_name?: string }
interface RoomProduct { id: string; product_id?: string; product_type?: 'internal' | 'external'; product_name: string; product_image: string; product_price: number; external_url?: string; external_title?: string; external_image?: string; external_price?: string; sales_count?: number; is_explaining?: boolean; stock?: number; is_sold_out?: boolean }
interface ExternalLinkProduct { url: string; title: string; image?: string; price?: string }
interface LiveRoomInfo { id: string; name: string; cover?: string; status: string; play_url?: string; view_count: number; like_count: number; anchor_avatar?: string; enable_playback?: boolean; features?: { enable_marquee?: boolean; enableSignIn?: boolean; enable_sign_in?: boolean }; marquee?: { content?: string; speed?: number; color?: string }; external_product?: ExternalLinkProduct | null }

const roomId = ref('')
const roomInfo = ref<LiveRoomInfo>({ id: '', name: '', status: 'pending', view_count: 0, like_count: 0 })
const loading = ref(true)
const playerRef = ref<InstanceType<typeof AliPlayer> | null>(null)
const productList = ref<RoomProduct[]>([])
const explainingProduct = ref<RoomProduct | null>(null)
const externalLinkProduct = ref<ExternalLinkProduct | null>(null)
const danmakuList = ref<DanmakuItem[]>([])
const danmakuScrollTop = ref(0)
const inputContent = ref('')
const showProductList = ref(false)
const showMoreActions = ref(false)
const isMuted = ref(false)
const isLiked = ref(false)
const isFollowed = ref(false)
const isLandscape = ref(false)
const objectFit = ref<'contain' | 'fillCrop'>('contain')
const playerOrientation = computed(() => isLandscape.value ? 'horizontal' : 'vertical')
const hasNewMessage = ref(false)
const systemMessage = ref('')
const canSendDanmaku = ref(true)
const likeAnimations = ref<{ id: number; x: number; delay: number }[]>([])
const onlineUsers = ref<{ id: string; avatar: string; nickname?: string }[]>([])
const likeCombo = ref(0)
let likeComboTimer: ReturnType<typeof setTimeout> | null = null
const showRewardPanel = ref(false)
const showSignInPanel = ref(false)
const liveRewardRef = ref<InstanceType<typeof LiveReward> | null>(null)

// RTC (连麦) 相关状态
const rtcEnabled = ref(false)
const rtcApplyButtonRef = ref<InstanceType<typeof RTCApplyButton> | null>(null)
const liveSignInRef = ref<InstanceType<typeof LiveSignIn> | null>(null)

// 红包相关状态
const showRedPacketRain = ref(false)
const showRedPacketPopup = ref(false)
const showRedPacketResult = ref(false)
const currentRedPacket = ref<any>(null)
const redPacketClaimResult = ref<any>(null)
const redPacketRainDuration = ref(10)
const redPacketRainCount = ref(20)
const activeRedPackets = ref<any[]>([])  // 活跃红包列表（用于悬浮组件）

let redPacketPollTimer: ReturnType<typeof setInterval> | null = null

let likeAnimationId = 0
let ws: WebSocket | null = null
let wsReconnectTimer: ReturnType<typeof setTimeout> | null = null
let heartbeatTimer: ReturnType<typeof setInterval> | null = null
const wsConnected = ref(false)

const marqueeStyle = computed(() => ({ color: roomInfo.value.marquee?.color || '#ffffff', animationDuration: `${roomInfo.value.marquee?.speed || 50}s` }))

const normalizeExternalLinkProduct = (product: Partial<ExternalLinkProduct> | null | undefined): ExternalLinkProduct | null => {
  if (!product?.url || !product?.title) {
    return null
  }

  return {
    url: product.url,
    title: product.title,
    image: product.image || '',
    price: product.price || '',
  }
}

onLoad((options: any) => {
  // Check if live feature is enabled (Requirements 16.2)
  if (!featureSwitchStore.enableLive) {
    uni.showToast({ title: '该功能暂未开放', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
    return
  }
  
  roomId.value = options.room_id || options.id
  if (!roomId.value) { uni.showToast({ title: '直播间不存在', icon: 'none' }); setTimeout(() => uni.navigateBack(), 1500); return }
  initRoom()
})
onShow(() => { if (roomId.value && !wsConnected.value) connectWebSocket() })
onHide(() => { disconnectWebSocket() })
onUnload(() => { cleanup() })
onUnmounted(() => { cleanup() })

const initRoom = async () => {
  loading.value = true
  try { await Promise.all([fetchRoomInfo(), fetchProducts(), enterRoom(), fetchActiveRedPackets(), fetchRTCStatus()]); connectWebSocket(); startRedPacketPolling() }
  catch (e) { console.error('Init room error:', e); uni.showToast({ title: '加载失败', icon: 'none' }) }
  finally { loading.value = false }
}

const fetchRoomInfo = async () => {
  const res = await getLiveRoomDetail(roomId.value)
  roomInfo.value = res || {}
  externalLinkProduct.value = normalizeExternalLinkProduct(roomInfo.value.external_product)
  uni.setNavigationBarTitle({ title: roomInfo.value.name || '直播间' })
}
const fetchProducts = async () => { const res = await getLiveRoomProducts(roomId.value); productList.value = res?.list || res || []; const explaining = productList.value.find(p => p.is_explaining); if (explaining) explainingProduct.value = explaining }
const syncExternalLinkProduct = async () => {
  try {
    const res = await getLiveRoomExternalProduct(roomId.value)
    externalLinkProduct.value = normalizeExternalLinkProduct(res)
  } catch (e) {
    console.error('Sync external product error:', e)
  }
}
const fetchRTCStatus = async () => { try { const status = await getRTCStatus(roomId.value); rtcEnabled.value = status.enabled } catch (e) { console.error('Fetch RTC status error:', e); rtcEnabled.value = false } }
const enterRoom = async () => { try { await enterLiveRoom(roomId.value); addSystemMessage('欢迎来到直播间') } catch (e) { console.error('Enter room error:', e) } }
const leaveRoom = async () => { try { await leaveLiveRoom(roomId.value) } catch (e) { console.error('Leave room error:', e) } }

const connectWebSocket = () => {
  if (wsConnected.value) return
  
  // #ifdef H5
  const wsBaseUrl = (import.meta as any).env?.VITE_WS_URL || 'wss://zsh5.hezechenxiu.cn'
  // #endif
  // #ifndef H5
  const wsBaseUrl = (import.meta as any).env?.VITE_WS_URL || ''
  // #endif
  
  const wsUrl = `${wsBaseUrl}/ws/live/${roomId.value}`
  const token = uni.getStorageSync('token')
  
  try {
    // #ifdef H5
    ws = new WebSocket(`${wsUrl}?token=${token}`)
    ws.onopen = () => { wsConnected.value = true; startHeartbeat(); syncExternalLinkProduct() }
    ws.onmessage = (event) => { handleWsMessage(event.data) }
    ws.onclose = () => { wsConnected.value = false; stopHeartbeat(); scheduleReconnect() }
    ws.onerror = () => { wsConnected.value = false }
    // #endif
    
    // #ifndef H5
    // 小程序使用 uni.connectSocket
    uni.connectSocket({
      url: `${wsUrl}?token=${token}`,
      success: () => {
        console.log('WebSocket connecting...')
      },
      fail: (err) => {
        console.error('WebSocket connect fail:', err)
        wsConnected.value = false
      }
    })
    
    uni.onSocketOpen(() => {
      wsConnected.value = true
      startHeartbeat()
      syncExternalLinkProduct()
    })
    
    uni.onSocketMessage((res) => {
      handleWsMessage(res.data as string)
    })
    
    uni.onSocketClose(() => {
      wsConnected.value = false
      stopHeartbeat()
      scheduleReconnect()
    })
    
    uni.onSocketError(() => {
      wsConnected.value = false
    })
    // #endif
  } catch (e) { console.error('WebSocket connection error:', e) }
}

const disconnectWebSocket = () => { 
  if (wsReconnectTimer) { clearTimeout(wsReconnectTimer); wsReconnectTimer = null }
  stopHeartbeat()
  
  // #ifdef H5
  if (ws) { ws.close(); ws = null }
  // #endif
  
  // #ifndef H5
  uni.closeSocket()
  // #endif
  
  wsConnected.value = false 
}
const scheduleReconnect = () => { if (wsReconnectTimer) return; wsReconnectTimer = setTimeout(() => { wsReconnectTimer = null; if (roomInfo.value.status === 'live') connectWebSocket() }, 3000) }
const startHeartbeat = () => { 
  stopHeartbeat()
  heartbeatTimer = setInterval(() => { 
    if (wsConnected.value) {
      // #ifdef H5
      if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type: 'ping' }))
      // #endif
      // #ifndef H5
      uni.sendSocketMessage({ data: JSON.stringify({ type: 'ping' }) })
      // #endif
    }
  }, 30000) 
}
const stopHeartbeat = () => { if (heartbeatTimer) { clearInterval(heartbeatTimer); heartbeatTimer = null } }

const handleWsMessage = (data: string) => {
  try {
    const msg = JSON.parse(data)
    switch (msg.type) {
      case 'danmaku': case 'comment': addDanmaku({ id: msg.id || Date.now().toString(), nickname: msg.nickname || msg.user_name, avatar: msg.avatar, content: msg.content, is_anchor: msg.is_anchor }); break
      case 'like': roomInfo.value.like_count = msg.count || (roomInfo.value.like_count + 1); showLikeAnimation(); break
      case 'enter': addSystemMessage(`${msg.nickname || '用户'} 进入直播间`); roomInfo.value.view_count = msg.view_count || (roomInfo.value.view_count + 1); break
      case 'leave': roomInfo.value.view_count = Math.max(0, msg.view_count || (roomInfo.value.view_count - 1)); break
      case 'product_explain': handleProductExplain(msg); break
      case 'product_explain_close': case 'product_explain_end': explainingProduct.value = null; break
      case 'product_update': handleProductUpdate(msg); break
      case 'sales_update': handleSalesUpdate(msg); break
      case 'mute_notice': addSystemMessage(msg.content || '您已被禁言'); canSendDanmaku.value = false; break
      case 'room_end': roomInfo.value.status = 'ended'; addSystemMessage('直播已结束'); break
      case 'system': addSystemMessage(msg.content); break
      // 红包消息处理
      case 'red_packet': case 'redpacket':
        handleRedPacketMessage(msg)
        break
      // RTC 连麦消息处理
      case 'rtc_status_change':
        rtcEnabled.value = msg.enabled
        if (!msg.enabled) addSystemMessage('主播已关闭连麦')
        break
      case 'rtc_approve':
        if (rtcApplyButtonRef.value) {
          addSystemMessage('主播已同意您的连麦申请')
        }
        break
      case 'rtc_reject':
        addSystemMessage(msg.reason || '连麦申请被拒绝')
        break
      case 'rtc_kick':
        addSystemMessage('您已被主播移出连麦')
        break
      case 'rtc_user_joined':
        addSystemMessage(`${msg.nickname || '用户'} 加入了连麦`)
        break
      case 'rtc_user_left':
        addSystemMessage(`${msg.nickname || '用户'} 离开了连麦`)
        break
    }
  } catch (e) { console.error('Parse WS message error:', e) }
}

// 处理商品讲解消息（含库存状态）
const handleProductExplain = (msg: any) => {
  // 更新商品列表中的讲解状态
  productList.value.forEach(p => { p.is_explaining = false })
  
  const product = productList.value.find(x => x.id === msg.room_product_id || x.product_id === msg.product_id)
  if (product) {
    product.is_explaining = true
    // 更新库存状态
    if (msg.stock !== undefined) product.stock = msg.stock
    if (msg.is_sold_out !== undefined) product.is_sold_out = msg.is_sold_out
    explainingProduct.value = { ...product }
    addSystemMessage(`主播正在讲解: ${product.product_name}`)
  } else if (msg.room_product_id || msg.product_id) {
    // 商品不在列表中，使用消息中的数据
    explainingProduct.value = {
      id: msg.room_product_id || msg.id || '',
      product_id: msg.product_id,
      product_type: msg.product_type || 'internal',
      product_name: msg.product_name || '',
      product_image: msg.product_image || '',
      product_price: msg.product_price || 0,
      external_url: msg.external_url || '',
      external_title: msg.external_title || '',
      external_image: msg.external_image || '',
      external_price: msg.external_price || '',
      sales_count: msg.sales_count || 0,
      is_explaining: true,
      stock: msg.stock,
      is_sold_out: msg.is_sold_out
    }
    if (msg.product_name) addSystemMessage(`主播正在讲解: ${msg.product_name}`)
  }
}

// 处理商品更新消息（库存变化、售罄等）
const handleProductUpdate = (msg: any) => {
  if (msg.action === 'external_link') {
    externalLinkProduct.value = normalizeExternalLinkProduct({
      url: msg.external_url,
      title: msg.external_title,
      image: msg.external_image,
      price: msg.external_price
    })
    if (msg.external_title) addSystemMessage(`推荐外部商品: ${msg.external_title}`)
    return
  }
  if (msg.action === 'close_external_link') {
    externalLinkProduct.value = null
    return
  }
  
  const product = productList.value.find(x => x.product_id === msg.product_id)
  if (product) {
    if (msg.stock !== undefined) product.stock = msg.stock
    if (msg.is_sold_out !== undefined) product.is_sold_out = msg.is_sold_out
    if (msg.sales_count !== undefined) product.sales_count = msg.sales_count
    
    // 如果是当前讲解商品，同步更新
    if (explainingProduct.value?.product_id === msg.product_id) {
      explainingProduct.value = { ...product }
    }
    
    // 售罄提示
    if (msg.is_sold_out) {
      addSystemMessage(`${product.product_name} 已售罄`)
    }
  }
}

// 处理销售数据更新消息
const handleSalesUpdate = (msg: any) => {
  // 更新商品销量
  if (msg.product_id) {
    const product = productList.value.find(x => x.product_id === msg.product_id)
    if (product && msg.sales_count !== undefined) {
      product.sales_count = msg.sales_count
      // 同步更新讲解商品
      if (explainingProduct.value?.product_id === msg.product_id) {
        explainingProduct.value = { ...product }
      }
    }
  }
}

// 处理红包消息
const handleRedPacketMessage = async (msg: any) => {
  const action = msg.action || msg.sub_type
  switch (action) {
    case 'send':
      // 红包发放，显示红包雨
      addSystemMessage('🧧 主播发红包啦！快来抢！')
      redPacketRainDuration.value = msg.duration || 10
      redPacketRainCount.value = msg.count || 20
      showRedPacketRain.value = true
      // 刷新活跃红包列表（用于悬浮组件）
      fetchActiveRedPackets()
      // 获取红包信息
      if (msg.red_packet_id) {
        try {
          const info = await getRedPacketInfo(msg.red_packet_id)
          currentRedPacket.value = info
        } catch (e) {
          currentRedPacket.value = {
            id: msg.red_packet_id,
            name: msg.name || '直播红包',
            type: msg.packet_type || 'random',
            reward_type: msg.reward_type || 'cash',
            total_amount: msg.total_amount,
            total_count: msg.total_count,
            sender_name: msg.sender_name || '主播'
          }
        }
      }
      break
    case 'claim':
      // 有人领取红包
      if (msg.claimer_name) {
        addSystemMessage(`🧧 ${msg.claimer_name} 抢到了 ${msg.amount}${msg.reward_type === 'points' ? '积分' : '元'}`)
      }
      // 刷新活跃红包列表
      fetchActiveRedPackets()
      break
    case 'finish':
      // 红包已抢完
      addSystemMessage('🧧 红包已被抢完')
      showRedPacketRain.value = false
      // 刷新活跃红包列表
      fetchActiveRedPackets()
      break
  }
}

// 红包雨点击处理
const handleRedPacketClick = () => {
  if (currentRedPacket.value) {
    showRedPacketPopup.value = true
  }
}

// 红包雨结束
const handleRedPacketRainEnd = () => {
  showRedPacketRain.value = false
}

// 红包领取成功
const handleRedPacketClaimSuccess = (result: any) => {
  showRedPacketPopup.value = false
  redPacketClaimResult.value = { ...result, success: true, reward_type: currentRedPacket.value?.reward_type }
  showRedPacketResult.value = true
  addSystemMessage(`🎉 恭喜获得 ${result.amount}${currentRedPacket.value?.reward_type === 'points' ? '积分' : '元'}`)
}

// 红包领取失败
const handleRedPacketClaimFail = (result: any) => {
  showRedPacketPopup.value = false
  redPacketClaimResult.value = { ...result, success: false }
  showRedPacketResult.value = true
}

// 关闭红包弹窗
const closeRedPacketPopup = () => {
  showRedPacketPopup.value = false
}

// 获取活跃红包列表
const fetchActiveRedPackets = async () => {
  // 检查是否已登录
  const token = uni.getStorageSync('token')
  if (!token) {
    activeRedPackets.value = []
    return
  }
  
  try {
    const res = await getActiveRedPackets(roomId.value)
    activeRedPackets.value = res?.data || []
  } catch (e) {
    console.error('Fetch active red packets error:', e)
    activeRedPackets.value = []
  }
}

// 定时轮询活跃红包（每10秒）
const startRedPacketPolling = () => {
  stopRedPacketPolling()
  redPacketPollTimer = setInterval(() => {
    if (roomInfo.value.status === 'live') {
      fetchActiveRedPackets()
    }
  }, 10000)
}

const stopRedPacketPolling = () => {
  if (redPacketPollTimer) {
    clearInterval(redPacketPollTimer)
    redPacketPollTimer = null
  }
}

// 悬浮红包领取成功
const handleFloatRedPacketClaimSuccess = (result: any) => {
  addSystemMessage(`🎉 恭喜获得 ${result.amount}${result.cashout_type === 'balance' ? '元' : '积分'}`)
  // 刷新活跃红包列表
  fetchActiveRedPackets()
}

// 悬浮红包领取失败
const handleFloatRedPacketClaimFail = (result: any) => {
  if (result?.message) {
    uni.showToast({ title: result.message, icon: 'none' })
  }
}

// 关闭红包结果
const closeRedPacketResult = () => {
  showRedPacketResult.value = false
  redPacketClaimResult.value = null
}

// 等级徽章颜色
const getLevelColor = (level: number): string => {
  const colors: Record<number, string> = {
    1: 'linear-gradient(135deg, #a5b4fc, #818cf8)',
    2: 'linear-gradient(135deg, #6ee7b7, #34d399)',
    3: 'linear-gradient(135deg, #fbbf24, #f59e0b)',
    4: 'linear-gradient(135deg, #fb923c, #f97316)',
    5: 'linear-gradient(135deg, #f87171, #ef4444)',
  }
  return colors[Math.min(level, 5)] || colors[1]
}

const addDanmaku = (item: DanmakuItem) => { danmakuList.value.push(item); if (danmakuList.value.length > 100) danmakuList.value = danmakuList.value.slice(-100); nextTick(() => { danmakuScrollTop.value = 99999 }) }
const addSystemMessage = (content: string) => { systemMessage.value = content; setTimeout(() => { if (systemMessage.value === content) systemMessage.value = '' }, 3000) }
const sendDanmaku = async () => {
  const content = inputContent.value.trim(); if (!content) return
  if (!canSendDanmaku.value) { uni.showToast({ title: '发送太频繁', icon: 'none' }); return }
  try { canSendDanmaku.value = false; await sendComment(roomId.value, { content }); const userInfo = uni.getStorageSync('userInfo') || {}; addDanmaku({ id: Date.now().toString(), nickname: userInfo.nickname || '我', avatar: userInfo.avatar, content, is_self: true }); inputContent.value = ''; setTimeout(() => { canSendDanmaku.value = true }, 1000) }
  catch (e) { console.error('Send danmaku error:', e); uni.showToast({ title: '发送失败', icon: 'none' }); canSendDanmaku.value = true }
}
const scrollToBottom = () => { danmakuScrollTop.value = 99999; hasNewMessage.value = false }

const handleLike = async () => { try { await likeLiveRoom(roomId.value); roomInfo.value.like_count = (roomInfo.value.like_count || 0) + 1; isLiked.value = true; showLikeAnimation() } catch (e) { console.error('Like error:', e) } }
const showLikeAnimation = () => { const id = ++likeAnimationId; likeAnimations.value.push({ id, x: Math.random() * 60 + 20, delay: Math.random() * 0.3 }); setTimeout(() => { likeAnimations.value = likeAnimations.value.filter(l => l.id !== id) }, 2000) }
const handleShare = () => { uni.showToast({ title: '请点击右上角分享', icon: 'none' }) }

const closeLive = () => { leaveRoom(); uni.navigateBack() }
const goPlayback = () => { uni.navigateTo({ url: `/pages/live/playback?room_id=${roomId.value}` }) }
const goProductDetail = (product: RoomProduct) => {
  showProductList.value = false
  const target = resolveLiveRoomProductNavigation(product)
  if (!target) {
    uni.showToast({ title: '商品链接无效', icon: 'none' })
    return
  }
  if (target.kind === 'internal') {
    uni.navigateTo({ url: target.url })
    return
  }
  openExternalProduct(target.url)
}
const handleBuyProduct = (product: RoomProduct) => {
  if (product.is_sold_out) {
    uni.showToast({ title: '该商品已售罄', icon: 'none' })
    return
  }
  goProductDetail(product)
}
const openExternalProduct = (targetUrl: string) => {
  let handled = false

  // #ifdef H5
  window.location.href = targetUrl
  handled = true
  // #endif

  // #ifdef MP-WEIXIN
  uni.navigateTo({
    url: buildExternalLinkWebViewRoute(targetUrl),
    fail: (error) => {
      console.error('Open external link web-view error:', error)
      copyExternalLink(targetUrl)
    }
  })
  handled = true
  // #endif

  if (!handled) {
    copyExternalLink(targetUrl)
  }
}
const copyExternalLink = (url: string, title = '链接已复制，请在浏览器中打开') => {
  uni.setClipboardData({
    data: url,
    success: () => {
      uni.showToast({
        title,
        icon: 'none',
        duration: 3000
      })
    }
  })
}
const handleExternalLinkClick = () => {
  const targetUrl = sanitizeExternalLinkUrl(externalLinkProduct.value?.url || '')
  if (!targetUrl) return
  if (!isSupportedExternalLinkUrl(targetUrl)) {
    copyExternalLink(targetUrl, '链接格式不支持，已复制到剪贴板')
    return
  }
  openExternalProduct(targetUrl)
}
const showAnchorInfo = () => {}
const followAnchor = () => { isFollowed.value = true; uni.showToast({ title: '关注成功', icon: 'success' }) }
const toggleMute = () => { 
  isMuted.value = !isMuted.value
  playerRef.value?.setMuted(isMuted.value)
}
const toggleLandscape = () => { isLandscape.value = !isLandscape.value; showMoreActions.value = false }
const toggleObjectFit = () => { objectFit.value = objectFit.value === 'contain' ? 'fillCrop' : 'contain'; showMoreActions.value = false }
const reportRoom = () => { showMoreActions.value = false; uni.showModal({ title: '举报直播间', content: '确定要举报该直播间吗？', success: (res) => { if (res.confirm) uni.showToast({ title: '举报已提交', icon: 'success' }) } }) }

// Reward and Sign-in handlers
const handleRewardClaimSuccess = (reward: any) => { addSystemMessage(`恭喜获得${reward.amount}${reward.type === 'points' ? '积分' : '元'}奖励`) }
const handleSignInSuccess = (reward: number) => { addSystemMessage(`签到成功，获得${reward}积分`) }

// RTC handlers
const handleRTCStateChange = (state: string) => { 
  if (state === 'connected') addSystemMessage('您已加入连麦')
  else if (state === 'idle') { /* 已退出连麦 */ }
}
const handleRTCJoinSuccess = (tokenInfo: any) => { addSystemMessage('连麦连接成功') }
const handleRTCLeave = () => { addSystemMessage('您已退出连麦') }

const onVideoPlay = () => { loading.value = false }
const onVideoError = (e: any) => { console.error('Video error:', e); loading.value = false; uni.showToast({ title: '视频加载失败', icon: 'none' }) }
const onPlayerReady = () => { loading.value = false }
const onPlayerWaiting = () => { loading.value = true }

const formatNumber = (num: number) => { if (!num) return '0'; if (num >= 10000) return (num / 10000).toFixed(1) + 'w'; return num.toString() }
const cleanup = () => { disconnectWebSocket(); stopRedPacketPolling(); leaveRoom() }

onShareAppMessage(() => { const shareParams = getShareParams(`/pages/live/room?room_id=${roomId.value}`); return { title: roomInfo.value.name || '精彩直播', path: shareParams.path, imageUrl: roomInfo.value.cover } })
onShareTimeline(() => { const shareParams = getShareParams(`/pages/live/room?room_id=${roomId.value}`); return { title: roomInfo.value.name || '精彩直播', query: shareParams.query, imageUrl: roomInfo.value.cover } })
</script>


<style scoped>
.live-room-page { height: 100vh; display: flex; flex-direction: column; background: #000; position: relative; overflow: hidden; }
.live-room-page.is-landscape { flex-direction: row; }
.player-container { flex: 1; position: relative; background: #000; }
.video-player { width: 100%; height: 100%; object-fit: contain; }
.loading-overlay { position: absolute; top: 0; left: 0; right: 0; bottom: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; background: rgba(0, 0, 0, 0.8); z-index: 10; }
.loading-spinner { width: 60rpx; height: 60rpx; border: 4rpx solid rgba(255, 255, 255, 0.3); border-top-color: #fff; border-radius: 50%; animation: spin 1s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
.loading-text { color: #fff; font-size: 28rpx; margin-top: 20rpx; }
.ended-overlay { position: absolute; top: 0; left: 0; right: 0; bottom: 0; display: flex; align-items: center; justify-content: center; z-index: 10; }
.ended-bg { position: absolute; width: 100%; height: 100%; filter: blur(20rpx); opacity: 0.5; }
.ended-content { position: relative; z-index: 1; text-align: center; }
.ended-text { color: #fff; font-size: 36rpx; display: block; margin-bottom: 30rpx; }
.ended-btn { background: linear-gradient(135deg, #ff4d4f, #ff7875); color: #fff; padding: 20rpx 60rpx; border-radius: 40rpx; font-size: 28rpx; }
.top-bar { position: absolute; top: 0; left: 0; right: 0; display: flex; justify-content: space-between; align-items: flex-start; padding: 60rpx 20rpx 20rpx; background: linear-gradient(to bottom, rgba(0, 0, 0, 0.6), transparent); z-index: 5; }
.room-info { display: flex; align-items: center; background: rgba(0, 0, 0, 0.45); backdrop-filter: blur(10px); -webkit-backdrop-filter: blur(10px); border-radius: 40rpx; padding: 8rpx 16rpx 8rpx 8rpx; }
/* LIVE 脉冲标签 */
.live-badge { display: flex; align-items: center; background: linear-gradient(135deg, #ff4757, #ff6348); border-radius: 8rpx; padding: 4rpx 10rpx; margin-right: 8rpx; }
.live-dot { width: 12rpx; height: 12rpx; background: #fff; border-radius: 50%; margin-right: 6rpx; animation: livePulse 1.5s ease-in-out infinite; }
@keyframes livePulse { 0%, 100% { opacity: 1; transform: scale(1); } 50% { opacity: 0.4; transform: scale(0.7); } }
.live-text { color: #fff; font-size: 20rpx; font-weight: bold; letter-spacing: 2rpx; }
/* 主播头像动态渐变边框 */
.avatar-ring { width: 72rpx; height: 72rpx; border-radius: 50%; padding: 4rpx; background: linear-gradient(135deg, #ff4757, #ffa502, #ff6348, #ff4757); background-size: 300% 300%; animation: avatarRingRotate 3s ease infinite; }
@keyframes avatarRingRotate { 0% { background-position: 0% 50%; } 50% { background-position: 100% 50%; } 100% { background-position: 0% 50%; } }
.anchor-avatar { width: 100%; height: 100%; border-radius: 50%; border: 2rpx solid #000; }
.room-text { display: flex; flex-direction: column; margin-left: 12rpx; margin-right: 16rpx; max-width: 160rpx; }
.room-name { color: #fff; font-size: 26rpx; font-weight: 500; max-width: 160rpx; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.viewer-count { color: rgba(255, 255, 255, 0.75); font-size: 22rpx; }
.follow-btn { background: linear-gradient(135deg, #ff4757, #ff6348); color: #fff; font-size: 22rpx; padding: 8rpx 20rpx; border-radius: 20rpx; font-weight: 500; }
.follow-btn.followed { background: rgba(255, 255, 255, 0.2); padding: 8rpx 14rpx; }
.top-actions { display: flex; align-items: center; }
/* 在线用户头像列 */
.online-users { display: flex; align-items: center; background: rgba(0, 0, 0, 0.4); backdrop-filter: blur(10px); -webkit-backdrop-filter: blur(10px); border-radius: 30rpx; padding: 6rpx 12rpx 6rpx 6rpx; margin-right: 12rpx; }
.online-avatar { width: 44rpx; height: 44rpx; border-radius: 50%; border: 2rpx solid rgba(255, 255, 255, 0.5); margin-left: -12rpx; }
.online-avatar:first-child { margin-left: 0; }
.online-count { color: rgba(255, 255, 255, 0.9); font-size: 22rpx; margin-left: 8rpx; font-weight: 500; }
.action-icon { font-size: 36rpx; margin-left: 20rpx; color: #fff; }
.close-btn { color: #fff; font-size: 40rpx; padding: 10rpx 16rpx; background: rgba(0, 0, 0, 0.4); backdrop-filter: blur(10px); -webkit-backdrop-filter: blur(10px); border-radius: 50%; margin-left: 16rpx; }
.marquee-container { position: absolute; top: 140rpx; left: 0; right: 0; overflow: hidden; z-index: 4; }
.marquee-content { white-space: nowrap; font-size: 24rpx; padding: 8rpx 20rpx; background: rgba(0, 0, 0, 0.5); animation: marquee 20s linear infinite; }
@keyframes marquee { 0% { transform: translateX(100%); } 100% { transform: translateX(-100%); } }

/* 外链商品推流卡片 */
.external-link-card { position: absolute; bottom: 330rpx; left: 24rpx; right: 24rpx; background: rgba(255, 255, 255, 0.95); border-radius: 20rpx; display: flex; align-items: center; padding: 20rpx; z-index: 5; box-shadow: 0 8rpx 32rpx rgba(0, 0, 0, 0.15); backdrop-filter: blur(10px); animation: popIn 0.3s cubic-bezier(0.18, 0.89, 0.32, 1.28); }
.external-badge { position: absolute; top: -14rpx; left: -14rpx; background: linear-gradient(135deg, #FF6B6B, #FF4757); color: #fff; font-size: 20rpx; font-weight: bold; padding: 4rpx 16rpx; border-radius: 20rpx 0 20rpx 0; box-shadow: 2rpx 4rpx 12rpx rgba(255, 71, 87, 0.4); z-index: 2; border: 2rpx solid #fff; }
.external-image { width: 100rpx; height: 100rpx; border-radius: 12rpx; flex-shrink: 0; background: rgba(0,0,0,0.02); border: 1rpx solid rgba(0,0,0,0.05); }
.external-info { flex: 1; margin-left: 16rpx; margin-right: 12rpx; min-width: 0; display: flex; flex-direction: column; justify-content: center; }
.external-title { font-size: 28rpx; color: #1a1a1a; font-weight: 600; line-height: 1.4; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.external-price { font-size: 32rpx; color: #FF4757; font-weight: bold; margin-top: 6rpx; }
.external-hint { font-size: 22rpx; color: #7f8c8d; margin-top: 6rpx; }
.external-btn { background: #FF4757; color: #fff; height: 56rpx; line-height: 56rpx; padding: 0 28rpx; border-radius: 28rpx; font-size: 24rpx; font-weight: 600; flex-shrink: 0; box-shadow: 0 4rpx 12rpx rgba(255, 71, 87, 0.3); }

@keyframes popIn { from { opacity: 0; transform: translateY(20rpx) scale(0.95); } to { opacity: 1; transform: translateY(0) scale(1); } }

.explaining-product { position: absolute; bottom: 200rpx; left: 24rpx; right: 24rpx; background: rgba(255, 255, 255, 0.98); border-radius: 20rpx; display: flex; align-items: center; padding: 20rpx; z-index: 5; box-shadow: 0 8rpx 32rpx rgba(0, 0, 0, 0.15); backdrop-filter: blur(10px); }
.explaining-image { width: 100rpx; height: 100rpx; border-radius: 12rpx; flex-shrink: 0; }
.explaining-info { flex: 1; margin-left: 16rpx; margin-right: 12rpx; overflow: hidden; min-width: 0; }
.explaining-name { font-size: 26rpx; color: #333; display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 500; }
.explaining-price-row { display: flex; align-items: center; margin-top: 8rpx; }
.explaining-price { font-size: 30rpx; color: #ff4d4f; font-weight: bold; }
.explaining-sales { font-size: 20rpx; color: #999; margin-left: 12rpx; }
.explaining-sold-out { font-size: 20rpx; color: #ff4d4f; margin-left: 12rpx; font-weight: 500; }
.explaining-btn { background: linear-gradient(135deg, #ff4d4f, #ff7875); color: #fff; padding: 14rpx 24rpx; border-radius: 24rpx; font-size: 24rpx; flex-shrink: 0; font-weight: 500; }
.explaining-btn.is-disabled { background: #ccc; }
.explaining-product.is-sold-out .explaining-image { opacity: 0.6; }
/* 弹幕区域（升级版） */
.danmaku-area { position: absolute; bottom: 140rpx; left: 0; width: 72%; height: 400rpx; padding: 0 20rpx; z-index: 3; }
.system-message { background: rgba(255, 193, 7, 0.9); color: #333; font-size: 24rpx; padding: 8rpx 20rpx; border-radius: 20rpx; margin-bottom: 12rpx; display: inline-block; }
.danmaku-item-wrap { margin-bottom: 10rpx; animation: fadeIn 0.35s ease-out; }
.danmaku-item { display: flex; align-items: flex-start; }
@keyframes fadeIn { from { opacity: 0; transform: translateX(-30rpx); } to { opacity: 1; transform: translateX(0); } }
.danmaku-avatar { width: 48rpx; height: 48rpx; border-radius: 50%; margin-right: 10rpx; flex-shrink: 0; border: 1rpx solid rgba(255,255,255,0.3); }
.danmaku-content-wrap { background: rgba(0, 0, 0, 0.45); backdrop-filter: blur(4px); -webkit-backdrop-filter: blur(4px); border-radius: 16rpx; padding: 10rpx 16rpx; max-width: 90%; }
.danmaku-item.is-self .danmaku-content-wrap { background: rgba(255, 77, 79, 0.6); }
.danmaku-meta { display: flex; align-items: center; margin-bottom: 4rpx; }
.level-badge { padding: 2rpx 10rpx; border-radius: 8rpx; color: #fff; font-size: 18rpx; font-weight: 600; margin-right: 8rpx; flex-shrink: 0; }
.danmaku-nickname { color: #74b9ff; font-size: 22rpx; margin-right: 6rpx; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 200rpx; }
.danmaku-nickname.is-anchor { color: #ff6b6b; font-weight: bold; }
.anchor-tag { background: #ff4757; color: #fff; font-size: 18rpx; padding: 2rpx 8rpx; border-radius: 6rpx; margin-left: 4rpx; flex-shrink: 0; }
.danmaku-text { color: #fff; font-size: 26rpx; word-break: break-all; line-height: 1.5; }
/* VIP 进场横幅 */
.vip-enter-banner { background: linear-gradient(135deg, rgba(255,215,0,0.25), rgba(255,107,107,0.25)); border: 1rpx solid rgba(255,215,0,0.4); border-radius: 12rpx; padding: 12rpx 24rpx; animation: vipSlideIn 0.6s ease-out; }
.vip-enter-text { color: #ffd700; font-size: 26rpx; font-weight: bold; }
@keyframes vipSlideIn { from { opacity: 0; transform: translateX(-100rpx) scale(0.9); } to { opacity: 1; transform: translateX(0) scale(1); } }
/* 系统消息气泡 */
.system-bubble { display: inline-block; background: rgba(255,193,7,0.15); border: 1rpx solid rgba(255,193,7,0.3); border-radius: 12rpx; padding: 8rpx 16rpx; }
.system-text { color: #ffc107; font-size: 24rpx; }
/* 进场消息 */
.enter-message { padding: 4rpx 0; }
.enter-text { color: rgba(255,255,255,0.55); font-size: 22rpx; }
/* 订单播报 */
.order-feed { display: inline-block; background: linear-gradient(135deg, rgba(46,213,115,0.2), rgba(0,206,209,0.15)); border: 1rpx solid rgba(46,213,115,0.3); border-radius: 12rpx; padding: 8rpx 16rpx; }
.order-text { color: #2ed573; font-size: 24rpx; }
.new-message-tip { position: fixed; bottom: 160rpx; left: 50%; transform: translateX(-50%); background: rgba(255, 77, 79, 0.9); color: #fff; font-size: 24rpx; padding: 10rpx 24rpx; border-radius: 24rpx; z-index: 10; }
/* 底部操作栏（升级版） */
.bottom-bar { position: absolute; bottom: 0; left: 0; right: 0; display: flex; align-items: center; padding: 16rpx 20rpx; padding-bottom: calc(16rpx + env(safe-area-inset-bottom)); background: linear-gradient(to top, rgba(0, 0, 0, 0.8), rgba(0,0,0,0.2), transparent); z-index: 5; }
.input-area { flex: 1; display: flex; align-items: center; background: rgba(255, 255, 255, 0.2); backdrop-filter: blur(6px); -webkit-backdrop-filter: blur(6px); border-radius: 32rpx; padding: 0 16rpx; margin-right: 16rpx; }
.danmaku-input { flex: 1; height: 64rpx; color: #fff; font-size: 26rpx; }
.send-btn { color: #ff4d4f; font-size: 26rpx; padding: 8rpx 16rpx; }
.action-buttons { display: flex; align-items: center; }
.action-item { display: flex; flex-direction: column; align-items: center; margin-left: 20rpx; }
.action-icon-wrap { position: relative; width: 64rpx; height: 64rpx; display: flex; align-items: center; justify-content: center; background: rgba(255, 255, 255, 0.2); backdrop-filter: blur(6px); -webkit-backdrop-filter: blur(6px); border-radius: 50%; transition: transform 0.15s ease; }
.action-icon-wrap:active { transform: scale(0.9); }
.action-icon-wrap .action-icon { font-size: 32rpx; margin: 0; }
.action-icon-wrap.like-icon.is-liked { animation: heartBeat 0.3s ease; }
@keyframes heartBeat { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.2); } }
.badge { position: absolute; top: -8rpx; right: -8rpx; background: #ff4d4f; color: #fff; font-size: 20rpx; min-width: 32rpx; height: 32rpx; line-height: 32rpx; text-align: center; border-radius: 16rpx; padding: 0 8rpx; }
.action-label { color: rgba(255, 255, 255, 0.8); font-size: 20rpx; margin-top: 4rpx; }
.side-actions { position: absolute; right: 20rpx; bottom: 320rpx; display: flex; flex-direction: column; gap: 16rpx; z-index: 6; }
.like-animation-container { position: absolute; bottom: 200rpx; right: 20rpx; width: 100rpx; height: 400rpx; pointer-events: none; z-index: 10; }
.like-heart { position: absolute; bottom: 0; font-size: 48rpx; animation: floatUp 2s ease-out forwards; }
@keyframes floatUp { 0% { opacity: 1; transform: translateY(0) scale(1); } 50% { opacity: 0.8; transform: translateY(-200rpx) scale(1.2); } 100% { opacity: 0; transform: translateY(-400rpx) scale(0.8); } }
.products-modal { position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0, 0, 0, 0.5); display: flex; align-items: flex-end; z-index: 100; }
.products-content { background: #fff; width: 100%; max-height: 70vh; border-radius: 24rpx 24rpx 0 0; display: flex; flex-direction: column; box-sizing: border-box; overflow: hidden; }
.products-header { display: flex; justify-content: space-between; align-items: center; padding: 24rpx; border-bottom: 1rpx solid #eee; box-sizing: border-box; }
.products-title { font-size: 32rpx; font-weight: 500; color: #333; }
.products-close { font-size: 36rpx; color: #999; padding: 10rpx; }
.products-scroll { flex: 1; max-height: calc(70vh - 100rpx); overflow-x: hidden; box-sizing: border-box; }
.products-empty { display: flex; align-items: center; justify-content: center; height: 300rpx; color: #999; font-size: 28rpx; }
.product-item { display: flex; align-items: center; padding: 20rpx 24rpx; border-bottom: 1rpx solid #f5f5f5; box-sizing: border-box; }
.product-item.is-explaining { background: #fff8f0; }
.product-index { width: 40rpx; height: 40rpx; background: #f5f5f5; border-radius: 8rpx; display: flex; align-items: center; justify-content: center; font-size: 24rpx; color: #666; margin-right: 16rpx; }
.product-index.is-explaining { background: #ff4d4f; color: #fff; }
.product-image { width: 140rpx; height: 140rpx; border-radius: 12rpx; flex-shrink: 0; }
.product-info { flex: 1; margin-left: 20rpx; overflow: hidden; }
.product-name { font-size: 28rpx; color: #333; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; line-height: 1.4; }
.product-price-row { display: flex; align-items: center; margin-top: 12rpx; }
.product-price { font-size: 32rpx; color: #ff4d4f; font-weight: bold; }
.product-sales { font-size: 22rpx; color: #999; margin-left: 16rpx; }
.product-action { display: flex; flex-direction: column; align-items: center; margin-left: 16rpx; }
.explaining-tag { background: #ff4d4f; color: #fff; font-size: 20rpx; padding: 4rpx 12rpx; border-radius: 12rpx; margin-bottom: 12rpx; }
.sold-out-tag { background: #999; color: #fff; font-size: 20rpx; padding: 4rpx 12rpx; border-radius: 12rpx; margin-bottom: 12rpx; }
.buy-btn { background: linear-gradient(135deg, #ff4d4f, #ff7875); color: #fff; padding: 12rpx 28rpx; border-radius: 28rpx; font-size: 26rpx; }
.buy-btn.is-disabled { background: #ccc; color: #fff; }
.product-item.is-sold-out .product-image { opacity: 0.6; }
.product-item.is-sold-out .product-name { color: #999; }
.more-modal { position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0, 0, 0, 0.5); display: flex; align-items: flex-end; z-index: 100; }
.more-content { background: #fff; width: 100%; border-radius: 24rpx 24rpx 0 0; padding-bottom: env(safe-area-inset-bottom); }
.more-item { display: flex; align-items: center; padding: 30rpx; border-bottom: 1rpx solid #f5f5f5; font-size: 30rpx; color: #333; }
.more-icon { font-size: 40rpx; margin-right: 20rpx; }
.more-cancel { text-align: center; padding: 30rpx; font-size: 30rpx; color: #999; background: #f5f5f5; }
</style>
