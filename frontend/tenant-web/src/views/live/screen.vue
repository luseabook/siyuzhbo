<template>
  <div class="live-screen">
    <!-- Header -->
    <div class="screen-header">
      <div class="header-left">
        <div class="stat-box">
          <span class="stat-label">在线人数</span>
          <span class="stat-value">{{ stats.onlineCount }}</span>
        </div>
        <div class="stat-box">
          <span class="stat-label">累计观看</span>
          <span class="stat-value">{{ stats.totalViews }}</span>
        </div>
      </div>
      <div class="header-center">
        <span class="room-name">{{ room.name }}</span>
        <span class="room-id">ID: {{ roomId.substring(0, 8) }}</span>
        <el-tag :type="statusTagType" size="small">{{ statusText }}</el-tag>
      </div>
      <div class="header-right">
        <span class="current-date">{{ currentDate }}</span>
        <span class="current-time">{{ currentTime }}</span>
        <el-tag :type="connectionTagType" size="small">{{ connectionStatusText }}</el-tag>
      </div>
    </div>

    <!-- Body -->
    <div class="screen-body">
      <!-- Left Panel: 设置管理 -->
      <div class="left-panel">
        <div class="panel-title">设置管理</div>
        <el-tabs v-model="userTab" class="dark-tabs">
          <el-tab-pane label="在线" name="online">
            <div class="user-list">
              <div v-for="user in onlineUsers" :key="user.id" class="user-item">
                <el-avatar :size="32" :src="user.avatar" />
                <span class="user-name">{{ user.nickname }}</span>
                <el-dropdown trigger="click">
                  <el-button size="small" text class="more-btn">
                    <el-icon><MoreFilled /></el-icon>
                  </el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item @click="muteUser(user)">禁言</el-dropdown-item>
                      <el-dropdown-item @click="blockUser(user)">拉黑</el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
              <el-empty v-if="onlineUsers.length === 0" description="暂无在线用户" :image-size="60" />
            </div>
          </el-tab-pane>
          <el-tab-pane label="离线" name="offline">
            <div class="user-list">
              <el-empty description="暂无离线用户" :image-size="60" />
            </div>
          </el-tab-pane>
          <el-tab-pane label="禁言" name="muted">
            <div class="user-list">
              <div v-for="user in mutedUserList" :key="user.id" class="user-item">
                <el-avatar :size="32" :src="user.avatar" />
                <span class="user-name">{{ user.nickname }}</span>
                <el-button size="small" type="success" text @click="unmuteUser(user)">解除</el-button>
              </div>
              <el-empty v-if="mutedUserList.length === 0" description="暂无禁言用户" :image-size="60" />
            </div>
          </el-tab-pane>
          <el-tab-pane label="黑名单" name="blocked">
            <div class="user-list">
              <div v-for="user in blockedUsers" :key="user.id" class="user-item">
                <el-avatar :size="32" :src="user.avatar" />
                <span class="user-name">{{ user.nickname }}</span>
                <el-button size="small" type="success" text @click="unblockUser(user)">解除</el-button>
              </div>
              <el-empty v-if="blockedUsers.length === 0" description="暂无黑名单用户" :image-size="60" />
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>

      <!-- Center Panel: Video + Tabs -->
      <div class="center-panel">
        <div class="video-preview">
          <!-- RTS 开关 -->
          <div class="rts-switch">
            <el-switch
              v-model="useRts"
              active-text="RTS超低延迟"
              inactive-text="FLV普通"
              size="small"
              @change="handleRtsSwitch"
            />
          </div>
          <!-- 直播播放器 -->
          <AsyncLivePlayer
            v-if="playUrl"
            :play-url="playUrl"
            :rts-url="useRts ? rtsUrl : ''"
            :is-live="room.status === 'live' || room.status === 'pushing'"
            @error="handlePlayerError"
            @playing="handlePlayerPlaying"
          />
          <!-- 未开播占位 -->
          <div v-else class="placeholder">
            <el-icon :size="64"><VideoCamera /></el-icon>
            <p>{{ room.status === 'live' || room.status === 'pushing' ? '正在获取播放地址...' : '直播未开始' }}</p>
            <p class="duration">时长: {{ duration }}</p>
            <el-button 
              v-if="room.status === 'live' || room.status === 'pushing'" 
              type="primary" 
              size="small" 
              @click="loadPlayUrl"
              :loading="loadingPlayUrl"
            >
              获取播放地址
            </el-button>
          </div>
          <!-- RTC 画中画覆盖层 -->
          <RTCPipOverlay
            :enabled="rtcEnabled"
            :participants="rtcParticipants"
          />
        </div>
        
        <el-tabs v-model="centerTab" class="dark-tabs center-tabs">
          <el-tab-pane label="场控" name="control">
            <div class="control-panel">
              <div class="control-section">
                <div class="section-title">红包管理</div>
                <AsyncRedPacketSendPanel
                  ref="redPacketPanelRef"
                  :room-id="roomId"
                  :send-message="sendMessage"
                  @red-packet-sent="handleRedPacketSent"
                />
              </div>
              
              <div class="control-section">
                <div class="section-title">机器人</div>
                <AsyncRoomRobotList
                  ref="roomRobotListRef"
                  :room-id="roomId"
                  @robot-message="handleRobotMessage"
                />
              </div>
            </div>
          </el-tab-pane>
          
          <el-tab-pane label="带货" name="products">
            <div class="products-panel">
              <!-- 固定区域：当前讲解 -->
              <div class="current-product-fixed" v-if="currentProduct">
                <div class="current-product" @click="scrollToExplainingProduct" title="点击定位到商品">
                  <span class="label">当前讲解:</span>
                  <img :src="currentProduct.product_image || '/placeholder.png'" class="mini-image" />
                  <span class="name">{{ currentProduct.product_name }}</span>
                  <span class="price">{{ getRoomProductPriceLabel(currentProduct) }}</span>
                </div>
                <!-- 热卖控制 -->
                <div class="hot-sales-control">
                  <el-popover
                    v-model:visible="hotSalesPopoverVisible"
                    placement="bottom"
                    :width="200"
                    trigger="click"
                  >
                    <template #reference>
                      <el-button 
                        :type="currentHotSales ? 'danger' : 'default'" 
                        size="small"
                        class="hot-sales-btn"
                      >
                        🔥 {{ currentHotSales ? `热卖×${currentHotSales}` : '热卖' }}
                      </el-button>
                    </template>
                    <div class="hot-sales-popover">
                      <el-input
                        v-model="hotSalesInput"
                        placeholder="输入热卖数字，如1028"
                        size="small"
                        clearable
                      />
                      <div class="hot-sales-actions">
                        <el-button size="small" @click="cancelHotSales">关闭热卖</el-button>
                        <el-button type="primary" size="small" @click="applyHotSales">应用</el-button>
                      </div>
                    </div>
                  </el-popover>
                </div>
              </div>
              <!-- 商品列表组件 -->
              <div class="product-list-wrapper">
                <AsyncRoomProductList
                  ref="roomProductListRef"
                  :room-id="roomId"
                  :sortable="true"
                  @explain-change="handleExplainChange"
                  @products-change="handleProductsChange"
                />
              </div>
              <!-- 外链商品推送 -->
              <div class="external-link-section">
                <div class="section-title" style="display:flex;justify-content:space-between;align-items:center;">
                  <span>🔗 外链商品推送</span>
                  <el-button 
                    v-if="externalLinkProduct" 
                    type="danger" 
                    size="small" 
                    @click="closeExternalLink"
                  >关闭外链</el-button>
                </div>
                <div v-if="externalLinkProduct" class="external-link-active">
                  <div class="external-link-preview">
                    <img v-if="externalLinkProduct.image" :src="externalLinkProduct.image" class="mini-image" />
                    <div class="external-link-info">
                      <span class="name">{{ externalLinkProduct.title }}</span>
                      <span class="price" v-if="externalLinkProduct.price">¥{{ externalLinkProduct.price }}</span>
                    </div>
                  </div>
                  <el-tag type="success" size="small">已推送</el-tag>
                </div>
                <div v-else class="external-link-form">
                  <el-input v-model="externalLinkForm.url" placeholder="商品链接URL" size="small" clearable style="margin-bottom: 6px;" />
                  <el-input v-model="externalLinkForm.title" placeholder="商品标题" size="small" clearable style="margin-bottom: 6px;" />
                  <el-input v-model="externalLinkForm.image" placeholder="商品图片URL（可选）" size="small" clearable style="margin-bottom: 6px;" />
                  <el-input v-model="externalLinkForm.price" placeholder="商品价格（可选）" size="small" clearable style="margin-bottom: 6px;" />
                  <el-button type="primary" size="small" :disabled="!externalLinkForm.url || !externalLinkForm.title" @click="pushExternalLink" style="width: 100%;">推送外链商品</el-button>
                </div>
              </div>
            </div>
          </el-tab-pane>
          
          <el-tab-pane name="rtc">
            <template #label>
              <el-badge :value="rtcPendingCount" :hidden="rtcPendingCount === 0" class="rtc-badge">
                连麦
              </el-badge>
            </template>
            <div class="rtc-panel">
              <div class="rtc-left">
                <AsyncRTCControlPanel
                  ref="rtcControlPanelRef"
                  :room-id="roomId"
                  :room-status="room.status || 'pending'"
                  @status-change="handleRTCStatusChange"
                  @pending-count-change="handleRTCPendingCountChange"
                />
              </div>
              <div class="rtc-right">
                <AsyncRTCRequestList
                  v-if="rtcEnabled"
                  ref="rtcRequestListRef"
                  :room-id="roomId"
                  @request-processed="handleRTCRequestProcessed"
                  @count-change="handleRTCPendingCountChange"
                />
                <AsyncRTCParticipants
                  v-if="rtcEnabled"
                  :room-id="roomId"
                  :participants="rtcParticipants"
                  :max-participants="rtcMaxParticipants"
                  @participant-kicked="handleRTCParticipantKicked"
                  @participant-muted="handleRTCParticipantMuted"
                />
              </div>
            </div>
          </el-tab-pane>
          
          <el-tab-pane label="数据" name="stats">
            <div class="stats-panel">
              <div class="stats-grid">
                <div class="stat-card">
                  <span class="stat-num">{{ stats.onlineCount }}</span>
                  <span class="stat-name">在线人数</span>
                </div>
                <div class="stat-card">
                  <span class="stat-num">{{ stats.totalViews }}</span>
                  <span class="stat-name">累计观看</span>
                </div>
                <div class="stat-card highlight">
                  <span class="stat-num">¥{{ stats.salesAmount.toFixed(2) }}</span>
                  <span class="stat-name">销售额</span>
                </div>
                <div class="stat-card">
                  <span class="stat-num">{{ stats.orderCount }}</span>
                  <span class="stat-name">订单数</span>
                </div>
                <div class="stat-card">
                  <span class="stat-num">{{ stats.likeCount }}</span>
                  <span class="stat-name">点赞数</span>
                </div>
                <div class="stat-card">
                  <span class="stat-num">{{ stats.danmakuCount }}</span>
                  <span class="stat-name">弹幕数</span>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>

      <!-- Right Panel: 互动消息 -->
      <div class="right-panel">
        <div class="message-area">
          <AsyncMessageList
            ref="messageListRef"
            :room-id="roomId"
            @message-deleted="handleMessageDeleted"
            @user-muted="handleUserMuted"
            @user-unmuted="handleUserUnmuted"
          >
            <template #extra>
              <div class="announcement-section">
                <div class="announcement-input">
                  <el-input v-model="announcementText" placeholder="发送公告..." size="small" />
                  <el-button type="warning" size="small" @click="sendAnnouncement">公告</el-button>
                </div>
                <div class="announcement-list" v-if="announcements.length > 0">
                  <div v-for="a in announcements" :key="a.id" class="announcement-item">
                    <span class="time">{{ formatTime(a.timestamp) }}</span>
                    <span class="content">{{ a.content }}</span>
                    <el-button 
                      type="danger" 
                      size="small" 
                      text 
                      class="delete-btn"
                      @click="deleteAnnouncement(a.id)"
                    >
                      <el-icon><Close /></el-icon>
                    </el-button>
                  </div>
                </div>
              </div>
            </template>
          </AsyncMessageList>
        </div>
        <div class="message-input">
          <el-input 
            v-model="danmakuText" 
            placeholder="发送消息..." 
            @keyup.enter="sendDanmaku"
          />
          <el-button type="primary" @click="sendDanmaku">发送</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, defineAsyncComponent, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { VideoCamera, MoreFilled, Close } from '@element-plus/icons-vue'
import { 
  useLiveWebSocket, 
  WS_MSG_TYPES,
  type RealtimeStats,
  type DanmakuData,
  type ProductUpdateData,
  type OrderCreatedData,
  type UserEventData,
} from '@/composables/useLiveWebSocket'
import {
  clearRoomExternalProduct,
  getLiveRoom,
  getPushURL,
  sendScreenMessage,
  getScreenUsers,
  muteUser as muteUserApi,
  unmuteUser as unmuteUserApi,
  setScreenProductExplaining,
  updateRoomExternalProduct,
  type LiveRoom,
  type LiveRoomExternalProduct,
  type RoomProduct,
  type ScreenRobotItem,
} from '@/api/live'
import RTCPipOverlay from '@/components/live/rtc/RTCPipOverlay.vue'
import type MessageList from '@/components/live/MessageList.vue'
import type RedPacketSendPanel from '@/components/live/RedPacketSendPanel.vue'
import type RoomRobotList from '@/components/live/RoomRobotList.vue'
import type RTCControlPanel from '@/components/live/rtc/RTCControlPanel.vue'
import type RTCRequestList from '@/components/live/rtc/RTCRequestList.vue'
import type { RTCStatusResponse, RTCParticipant } from '@/api/rtc'

const AsyncMessageList = defineAsyncComponent(() => import('@/components/live/MessageList.vue'))
const AsyncRoomProductList = defineAsyncComponent(() => import('@/components/live/RoomProductList.vue'))
const AsyncRoomRobotList = defineAsyncComponent(() => import('@/components/live/RoomRobotList.vue'))
const AsyncRedPacketSendPanel = defineAsyncComponent(() => import('@/components/live/RedPacketSendPanel.vue'))
const AsyncLivePlayer = defineAsyncComponent(() => import('@/components/live/LivePlayer.vue'))
const AsyncRTCControlPanel = defineAsyncComponent(() => import('@/components/live/rtc/RTCControlPanel.vue'))
const AsyncRTCRequestList = defineAsyncComponent(() => import('@/components/live/rtc/RTCRequestList.vue'))
const AsyncRTCParticipants = defineAsyncComponent(() => import('@/components/live/rtc/RTCParticipants.vue'))

const route = useRoute()
const roomId = route.params.roomId as string

// Tabs
const userTab = ref('online')
const centerTab = ref('control')

// Room data
const room = ref<Partial<LiveRoom>>({ id: roomId, name: '加载中...' })

// 播放器相关
const playUrl = ref('')
const rtsUrl = ref('')
const loadingPlayUrl = ref(false)
const useRts = ref(false) // RTS 超低延迟开关，默认关闭

// Statistics
const stats = ref({
  onlineCount: 0,
  totalViews: 0,
  salesAmount: 0,
  orderCount: 0,
  likeCount: 0,
  shareCount: 0,
  danmakuCount: 0,
})

// Users
interface UserInfo {
  id: string
  nickname: string
  avatar: string
}
const onlineUsers = ref<UserInfo[]>([])
const mutedUserList = ref<UserInfo[]>([])
const blockedUsers = ref<UserInfo[]>([])

// Products
const roomProductListRef = ref()
const products = ref<RoomProduct[]>([])
const currentProduct = ref<RoomProduct | null>(null)

// 热卖控制
const hotSalesPopoverVisible = ref(false)
const hotSalesInput = ref('')
const currentHotSales = ref('')

// Handle explain change from RoomProductList
function handleExplainChange(product: RoomProduct | null) {
  currentProduct.value = product
  // 切换商品时重置热卖状态
  currentHotSales.value = ''
  hotSalesInput.value = ''
  if (product) {
    sendMessage(WS_MSG_TYPES.PRODUCT_UPDATE, {
      product_id: product.id,
      action: 'explain',
    })
  } else {
    sendMessage(WS_MSG_TYPES.PRODUCT_UPDATE, {
      action: 'close_explain',
    })
  }
}

// 应用热卖数字
async function applyHotSales() {
  if (!currentProduct.value) return
  try {
    // 调用 HTTP API 设置讲解商品（带热卖数字）
    await setScreenProductExplaining(roomId, currentProduct.value.id, hotSalesInput.value)
    currentHotSales.value = hotSalesInput.value
    hotSalesPopoverVisible.value = false
    ElMessage.success('热卖已应用')
  } catch {
    ElMessage.error('设置热卖失败')
  }
}

// 关闭热卖
async function cancelHotSales() {
  if (!currentProduct.value) return
  try {
    // 调用 HTTP API 设置讲解商品（不带热卖数字）
    await setScreenProductExplaining(roomId, currentProduct.value.id, '')
    currentHotSales.value = ''
    hotSalesInput.value = ''
    hotSalesPopoverVisible.value = false
    ElMessage.success('热卖已关闭')
  } catch {
    ElMessage.error('关闭热卖失败')
  }
}

// ==================== 外链商品推送 ====================
interface ExternalLinkInfo {
  url: string
  title: string
  image: string
  price: string
}
const externalLinkForm = ref<ExternalLinkInfo>({ url: '', title: '', image: '', price: '' })
const externalLinkProduct = ref<ExternalLinkInfo | null>(null)

function applyExternalLinkState(product?: LiveRoomExternalProduct | null) {
  if (!product?.url || !product.title) {
    externalLinkProduct.value = null
    externalLinkForm.value = { url: '', title: '', image: '', price: '' }
    return
  }

  externalLinkProduct.value = {
    url: product.url,
    title: product.title,
    image: product.image || '',
    price: product.price || '',
  }
  externalLinkForm.value = { ...externalLinkProduct.value }
}

async function pushExternalLink() {
  const { url, title, image, price } = externalLinkForm.value
  if (!url || !title) {
    ElMessage.warning('请填写商品链接和标题')
    return
  }

  const payload: LiveRoomExternalProduct = { url, title, image, price }
  await updateRoomExternalProduct(roomId, payload)

  // 通过 WebSocket 推送外链商品卡片
  const sent = sendMessage(WS_MSG_TYPES.PRODUCT_UPDATE, {
    action: 'external_link',
    external_url: url,
    external_title: title,
    external_image: image,
    external_price: price,
  })
  applyExternalLinkState(payload)
  if (!sent) {
    ElMessage.warning('外链商品已保存，实时推送失败，观众将在下次同步时看到最新状态')
    return
  }

  ElMessage.success('外链商品已推送')
}

async function closeExternalLink() {
  await clearRoomExternalProduct(roomId)

  const sent = sendMessage(WS_MSG_TYPES.PRODUCT_UPDATE, {
    action: 'close_external_link',
  })
  applyExternalLinkState(null)
  if (!sent) {
    ElMessage.warning('外链商品已清除，实时推送失败，观众将在下次同步时移除该卡片')
    return
  }

  ElMessage.success('外链已关闭')
}

// Handle products change from RoomProductList
function handleProductsChange(newProducts: RoomProduct[]) {
  products.value = newProducts
}

// Scroll to explaining product in list
function scrollToExplainingProduct() {
  if (currentProduct.value && roomProductListRef.value) {
    roomProductListRef.value.scrollToProduct(currentProduct.value.id)
  }
}

// Robots
const roomRobotListRef = ref<InstanceType<typeof RoomRobotList> | null>(null)

// Red Packet
const redPacketPanelRef = ref<InstanceType<typeof RedPacketSendPanel> | null>(null)

// RTC (连麦)
const rtcControlPanelRef = ref<InstanceType<typeof RTCControlPanel> | null>(null)
const rtcRequestListRef = ref<InstanceType<typeof RTCRequestList> | null>(null)
const rtcPendingCount = ref(0)
const rtcParticipants = ref<RTCParticipant[]>([])
const rtcMaxParticipants = ref(2)
const rtcEnabled = ref(false)

// Danmakus / Messages
const danmakuText = ref('')
const messageListRef = ref<InstanceType<typeof MessageList> | null>(null)
const mutedUsers = ref<Set<string>>(new Set())

// Announcements
interface Announcement {
  id: string
  content: string
  timestamp: string
}
const announcements = ref<Announcement[]>([])
const announcementText = ref('')

// Time display
const duration = ref('00:00:00')
const currentTime = ref('')
const currentDate = ref('')
let timeTimer: ReturnType<typeof setInterval> | null = null
let durationTimer: ReturnType<typeof setInterval> | null = null
let startTime: Date | null = null

// WebSocket connection
const {
  connectionState,
  reconnectAttempts,
  sendMessage,
  on,
} = useLiveWebSocket({
  roomId,
  autoConnect: true,
  reconnect: true,
  maxReconnectAttempts: 10,
  onConnect: () => {
    ElMessage.success('已连接到直播间')
  },
  onDisconnect: () => {
    if (reconnectAttempts.value === 0) {
      ElMessage.warning('与直播间断开连接')
    }
  },
  onReconnecting: (attempt) => {
    ElMessage.info(`正在重连... (${attempt})`)
  },
  onError: () => {
    ElMessage.error('WebSocket连接错误')
  },
})

// Computed
const statusTagType = computed(() => {
  switch (room.value.status) {
    case 'live': return 'success'
    case 'pushing': return 'warning'
    case 'pending': return 'info'
    case 'ended': return 'danger'
    default: return 'info'
  }
})

const statusText = computed(() => {
  switch (room.value.status) {
    case 'live': return '直播中'
    case 'pushing': return '推流中'
    case 'pending': return '未开始'
    case 'ended': return '已结束'
    default: return '未知'
  }
})

const connectionTagType = computed(() => {
  switch (connectionState.value) {
    case 'connected': return 'success'
    case 'connecting':
    case 'reconnecting': return 'warning'
    case 'disconnected': return 'danger'
    default: return 'info'
  }
})

const connectionStatusText = computed(() => {
  switch (connectionState.value) {
    case 'connected': return '已连接'
    case 'connecting': return '连接中'
    case 'reconnecting': return `重连中(${reconnectAttempts.value})`
    case 'disconnected': return '未连接'
    default: return '未知'
  }
})

// User management
async function muteUser(user: UserInfo) {
  try {
    await muteUserApi(roomId, user.id)
    mutedUsers.value.add(user.id)
    mutedUserList.value.push(user)
    onlineUsers.value = onlineUsers.value.filter(u => u.id !== user.id)
    ElMessage.success(`已禁言 ${user.nickname}`)
  } catch {
    ElMessage.error('禁言失败')
  }
}

async function unmuteUser(user: UserInfo) {
  try {
    await unmuteUserApi(roomId, user.id)
    mutedUsers.value.delete(user.id)
    mutedUserList.value = mutedUserList.value.filter(u => u.id !== user.id)
    ElMessage.success(`已解除禁言 ${user.nickname}`)
  } catch {
    ElMessage.error('解除禁言失败')
  }
}

function blockUser(user: UserInfo) {
  blockedUsers.value.push(user)
  onlineUsers.value = onlineUsers.value.filter(u => u.id !== user.id)
  ElMessage.success(`已拉黑 ${user.nickname}`)
}

function unblockUser(user: UserInfo) {
  blockedUsers.value = blockedUsers.value.filter(u => u.id !== user.id)
  ElMessage.success(`已解除拉黑 ${user.nickname}`)
}

// Register WebSocket message handlers
function setupMessageHandlers() {
  // Real-time statistics
  on<RealtimeStats>(WS_MSG_TYPES.REALTIME_DATA, (data) => {
    stats.value = {
      onlineCount: data.online_count,
      totalViews: data.total_views,
      salesAmount: data.sales_amount,
      orderCount: data.order_count,
      likeCount: data.like_count,
      shareCount: data.share_count,
      danmakuCount: data.danmaku_count,
    }
  })

  // Danmaku messages
  on<DanmakuData>(WS_MSG_TYPES.DANMAKU, (data) => {
    if (messageListRef.value) {
      messageListRef.value.addMessage({
        id: data.id,
        room_id: roomId,
        member_id: data.user_id,
        nickname: data.nickname,
        avatar: data.avatar,
        content: data.content,
        is_official: false,
        is_pinned: false,
        created_at: data.created_at,
      })
    }
  })

  // Robot messages
  on<DanmakuData>(WS_MSG_TYPES.ROBOT_MESSAGE, (data) => {
    if (messageListRef.value) {
      messageListRef.value.addMessage({
        id: data.id,
        room_id: roomId,
        member_id: data.user_id,
        nickname: data.nickname,
        avatar: data.avatar,
        content: data.content,
        is_official: false,
        is_pinned: false,
        created_at: data.created_at,
      })
    }
  })

  // Product updates
  on<ProductUpdateData>(WS_MSG_TYPES.PRODUCT_UPDATE, (data) => {
    switch (data.action) {
      case 'add':
        if (data.product) {
          products.value.push(data.product)
        }
        break
      case 'remove':
        products.value = products.value.filter(p => p.id !== data.product_id)
        if (currentProduct.value?.id === data.product_id) {
          currentProduct.value = null
        }
        break
      case 'explain':
        if (data.product) {
          currentProduct.value = data.product
        }
        break
      case 'close_explain':
        currentProduct.value = null
        break
      case 'update':
        if (data.product) {
          const index = products.value.findIndex(p => p.id === data.product_id)
          if (index !== -1) {
            products.value[index] = data.product
          }
        }
        break
    }
  })

  // Order created
  on<OrderCreatedData>(WS_MSG_TYPES.ORDER_CREATED, (data) => {
    ElMessage.success(`${data.user_nickname} 下单了 ${data.product_name} x${data.quantity}`)
  })

  // User join
  on<UserEventData>(WS_MSG_TYPES.USER_JOIN, (data) => {
    // Add to online users
    if (!onlineUsers.value.find(u => u.id === data.user_id)) {
      onlineUsers.value.push({
        id: data.user_id,
        nickname: data.nickname,
        avatar: data.avatar || '',
      })
    }
    
    if (messageListRef.value) {
      messageListRef.value.addMessage({
        id: `join-${Date.now()}`,
        room_id: roomId,
        member_id: data.user_id,
        nickname: '系统',
        avatar: '',
        content: `${data.nickname} 进入直播间`,
        is_official: true,
        is_pinned: false,
        created_at: data.timestamp,
      })
    }
  })

  // Announcement
  on<{ content: string; timestamp: string }>(WS_MSG_TYPES.ANNOUNCEMENT, (data) => {
    announcements.value.unshift({
      id: `ann-${Date.now()}`,
      content: data.content,
      timestamp: data.timestamp,
    })
  })

  // Red packet events
  on<{
    action: 'send' | 'claim' | 'finish'
    red_packet_id: string
    red_packet_name: string
    total_amount?: number
    total_num?: number
    remain_num?: number
    claimer_name?: string
    claim_amount?: number
  }>(WS_MSG_TYPES.RED_PACKET, (data) => {
    switch (data.action) {
      case 'claim':
        if (messageListRef.value && data.claimer_name) {
          messageListRef.value.addMessage({
            id: `red-packet-claim-${Date.now()}`,
            room_id: roomId,
            member_id: 'system',
            nickname: '系统',
            avatar: '',
            content: `🧧 ${data.claimer_name} 领取了红包 ¥${data.claim_amount?.toFixed(2) || '0.00'}`,
            is_official: true,
            is_pinned: false,
            created_at: new Date().toISOString(),
          })
        }
        redPacketPanelRef.value?.refresh()
        break
      case 'finish':
        if (messageListRef.value) {
          messageListRef.value.addMessage({
            id: `red-packet-finish-${Date.now()}`,
            room_id: roomId,
            member_id: 'system',
            nickname: '系统',
            avatar: '',
            content: `🧧 红包"${data.red_packet_name}"已被抢完`,
            is_official: true,
            is_pinned: false,
            created_at: new Date().toISOString(),
          })
        }
        redPacketPanelRef.value?.refresh()
        break
    }
  })
}

// Handle message deleted from MessageList
function handleMessageDeleted(id: string) {
  sendMessage(WS_MSG_TYPES.DANMAKU, {
    action: 'delete',
    message_id: id,
  })
}

// Handle user muted from MessageList
function handleUserMuted(user: { id: string; nickname: string; avatar: string }) {
  mutedUsers.value.add(user.id)
  // 添加到禁言列表（如果不存在）
  if (!mutedUserList.value.find(u => u.id === user.id)) {
    mutedUserList.value.push(user)
  }
}

// Handle user unmuted from MessageList
function handleUserUnmuted(memberId: string) {
  mutedUsers.value.delete(memberId)
  mutedUserList.value = mutedUserList.value.filter(u => u.id !== memberId)
}

// Format time
function formatTime(timestamp: string): string {
  const date = new Date(timestamp)
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

// Update duration
function updateDuration() {
  if (!startTime) return
  const now = new Date()
  const diff = Math.floor((now.getTime() - startTime.getTime()) / 1000)
  const hours = Math.floor(diff / 3600).toString().padStart(2, '0')
  const minutes = Math.floor((diff % 3600) / 60).toString().padStart(2, '0')
  const seconds = (diff % 60).toString().padStart(2, '0')
  duration.value = `${hours}:${minutes}:${seconds}`
}

// Handle robot message from RoomRobotList
// 注意：后端已经通过WebSocket广播了机器人消息，这里只是中控台本地显示
function handleRobotMessage(data: { robot: ScreenRobotItem; content: string }) {
  if (messageListRef.value) {
    messageListRef.value.addMessage({
      id: `robot-${Date.now()}`,
      room_id: roomId,
      member_id: data.robot.robot_id,
      nickname: data.robot.nickname,
      avatar: data.robot.avatar,
      content: data.content,
      is_official: false,
      is_pinned: false,
      created_at: new Date().toISOString(),
    })
  }
}

// Handle red packet sent from RedPacketSendPanel
function handleRedPacketSent(packet: { name: string; total_amount: number; total_num: number }) {
  if (messageListRef.value) {
    messageListRef.value.addMessage({
      id: `red-packet-${Date.now()}`,
      room_id: roomId,
      member_id: 'system',
      nickname: '系统',
      avatar: '',
      content: `🧧 红包来啦！${packet.name}，共${packet.total_num}个，总金额¥${packet.total_amount.toFixed(2)}`,
      is_official: true,
      is_pinned: false,
      created_at: new Date().toISOString(),
    })
  }
  ElMessage.success('红包已发放到直播间')
}

// RTC Event Handlers
function handleRTCStatusChange(status: RTCStatusResponse) {
  rtcEnabled.value = status.enabled
  rtcParticipants.value = status.participants || []
  rtcPendingCount.value = status.pending_count || 0
  if (status.session_type === 'multi') {
    rtcMaxParticipants.value = 6
  } else {
    rtcMaxParticipants.value = 2
  }
}

function handleRTCPendingCountChange(count: number) {
  rtcPendingCount.value = count
}

function handleRTCRequestProcessed() {
  // Refresh RTC status after request is processed
  rtcControlPanelRef.value?.refresh()
}

function handleRTCParticipantKicked(participant: RTCParticipant) {
  rtcParticipants.value = rtcParticipants.value.filter(p => p.user_id !== participant.user_id)
}

function handleRTCParticipantMuted(participant: RTCParticipant, muted: boolean) {
  const index = rtcParticipants.value.findIndex(p => p.user_id === participant.user_id)
  if (index !== -1) {
    rtcParticipants.value[index].audio_enabled = !muted
  }
}

function sendDanmaku() {
  if (!danmakuText.value.trim()) return
  
  const content = danmakuText.value
  danmakuText.value = ''
  
  // Send via HTTP API to save to database (后端会自动广播到WebSocket)
  sendScreenMessage(roomId, { content, message_type: 'danmaku', nickname: '运营' })
    .then((res) => {
      // 本地添加消息到列表（后端已广播，小程序会收到，这里只是中控台本地显示）
      if (messageListRef.value) {
        messageListRef.value.addMessage({
          id: res.id,
          room_id: roomId,
          member_id: 'operator',
          nickname: '运营',
          avatar: '',
          content: res.content,
          is_official: true,
          is_pinned: false,
          created_at: res.sent_at,
        })
      }
      // 注意：不再通过WebSocket发送，后端HTTP API已经广播了
    })
    .catch(() => {
      ElMessage.error('发送失败')
      danmakuText.value = content // Restore content on error
    })
}

function sendAnnouncement() {
  if (!announcementText.value.trim()) return
  
  sendMessage(WS_MSG_TYPES.ANNOUNCEMENT, {
    content: announcementText.value,
  })
  
  announcements.value.unshift({
    id: `ann-${Date.now()}`,
    content: announcementText.value,
    timestamp: new Date().toISOString(),
  })
  
  announcementText.value = ''
  ElMessage.success('公告已发送')
}

function deleteAnnouncement(id: string) {
  announcements.value = announcements.value.filter(a => a.id !== id)
}

// Load room data
async function loadRoomData() {
  try {
    const data = await getLiveRoom(roomId)
    room.value = data
    // 根据直播间设置初始化 RTS 开关
    useRts.value = data.use_rts || false
    document.title = `${data.name} - 直播中控`
    if (data.started_at) {
      startTime = new Date(data.started_at)
    }
    // 如果直播中，自动获取播放地址
    if (data.status === 'live' || data.status === 'pushing') {
      loadPlayUrl()
    }
    applyExternalLinkState(data.external_product || null)
  } catch {
    ElMessage.error('加载直播间信息失败')
  }
}

// Load muted users list
async function loadMutedUsers() {
  try {
    const res = await getScreenUsers(roomId, { status: 'muted', per_page: 100 })
    const users = res.data || []
    mutedUserList.value = users.map(u => ({
      id: u.id,
      nickname: u.nickname,
      avatar: u.avatar,
    }))
    // Also update mutedUsers set
    mutedUsers.value = new Set(users.map(u => u.id))
  } catch (err) {
    console.error('加载禁言用户列表失败:', err)
  }
}

// 获取播放地址
async function loadPlayUrl() {
  if (loadingPlayUrl.value) return
  loadingPlayUrl.value = true
  try {
    const data = await getPushURL(roomId)
    if (data.play_url) {
      playUrl.value = data.play_url
    }
    // 优先使用 RTS 超低延时播放
    if (data.rts_url) {
      rtsUrl.value = data.rts_url
    }
  } catch (err) {
    console.error('获取播放地址失败:', err)
    // 不显示错误，因为可能还没开播
  } finally {
    loadingPlayUrl.value = false
  }
}

// 播放器错误处理
function handlePlayerError(error: Error) {
  console.error('播放器错误:', error)
}

// 播放器开始播放
function handlePlayerPlaying() {
  console.log('直播画面加载成功')
}

// RTS 开关切换
function handleRtsSwitch(val: boolean) {
  console.log('RTS模式:', val ? '开启' : '关闭')
}

// 监听直播状态变化，自动获取播放地址
watch(() => room.value.status, (newStatus) => {
  if (newStatus === 'live' || newStatus === 'pushing') {
    if (!playUrl.value) {
      loadPlayUrl()
    }
  } else {
    playUrl.value = ''
    rtsUrl.value = ''
  }
})

function getRoomProductPriceLabel(product: RoomProduct) {
  if (product.product_type === 'external') {
    if (product.external_price) {
      return `¥${product.external_price}`
    }
    return '外链商品'
  }

  return `¥${product.product_price.toFixed(2)}`
}

// Initialize
onMounted(() => {
  loadRoomData()
  loadMutedUsers()
  setupMessageHandlers()
  
  timeTimer = setInterval(() => {
    const now = new Date()
    currentTime.value = now.toLocaleTimeString('zh-CN')
    currentDate.value = now.toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit', weekday: 'short' })
  }, 1000)
  
  durationTimer = setInterval(updateDuration, 1000)
})

onUnmounted(() => {
  if (timeTimer) clearInterval(timeTimer)
  if (durationTimer) clearInterval(durationTimer)
})
</script>

<style scoped>
.live-screen {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #0d1117;
  color: #e6edf3;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* Header */
.screen-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  background: #161b22;
  border-bottom: 1px solid #30363d;
  flex-shrink: 0;
}

.header-left,
.header-right {
  display: flex;
  align-items: center;
  gap: 20px;
}

.header-center {
  display: flex;
  align-items: center;
  gap: 12px;
}

.stat-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 4px 16px;
  background: #21262d;
  border-radius: 6px;
}

.stat-label {
  font-size: 12px;
  color: #8b949e;
}

.stat-value {
  font-size: 18px;
  font-weight: 600;
  color: #58a6ff;
}

.room-name {
  font-size: 16px;
  font-weight: 600;
}

.room-id {
  font-size: 12px;
  color: #8b949e;
}

.current-date {
  font-size: 13px;
  color: #8b949e;
}

.current-time {
  font-size: 16px;
  font-weight: 500;
}

/* Body */
.screen-body {
  flex: 1;
  display: flex;
  gap: 12px;
  padding: 12px;
  overflow: hidden;
  min-height: 0;
}

/* Left Panel */
.left-panel {
  width: 280px;
  display: flex;
  flex-direction: column;
  background: #161b22;
  border-radius: 8px;
  overflow: hidden;
  flex-shrink: 0;
}

.panel-title {
  padding: 12px 16px;
  font-size: 14px;
  font-weight: 600;
  border-bottom: 1px solid #30363d;
  flex-shrink: 0;
}

.left-panel :deep(.el-tabs) {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.left-panel :deep(.el-tabs__header) {
  margin: 0;
  background: #21262d;
  flex-shrink: 0;
}

.left-panel :deep(.el-tabs__nav-wrap) {
  display: flex;
  justify-content: center;
}

.left-panel :deep(.el-tabs__nav-wrap::after) {
  display: none;
}

.left-panel :deep(.el-tabs__nav-scroll) {
  display: flex;
  width: 100%;
}

.left-panel :deep(.el-tabs__nav) {
  display: flex;
  width: 100%;
}

.left-panel :deep(.el-tabs__item) {
  color: #8b949e;
  padding: 0;
  height: 36px;
  line-height: 36px;
  font-size: 13px;
  flex: 1;
  text-align: center;
}

.left-panel :deep(.el-tabs__item.is-active) {
  color: #58a6ff;
}

.left-panel :deep(.el-tabs__active-bar) {
  background-color: #58a6ff;
}

.left-panel :deep(.el-tabs__content) {
  flex: 1;
  overflow: hidden;
  padding: 0;
  min-height: 0;
}

.left-panel :deep(.el-tab-pane) {
  height: 100%;
  overflow: hidden;
}

.user-list {
  height: 100%;
  overflow-y: auto;
  padding: 8px;
}

.user-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px;
  border-radius: 6px;
  transition: background 0.2s;
}

.user-item:hover {
  background: #21262d;
}

.user-name {
  flex: 1;
  font-size: 13px;
}

.more-btn {
  color: #8b949e;
}

/* Center Panel */
.center-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
  min-height: 0;
}

.video-preview {
  flex: 1;
  min-height: 200px;
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.rts-switch {
  position: absolute;
  top: 10px;
  right: 10px;
  z-index: 20;
  background: rgba(0, 0, 0, 0.6);
  padding: 4px 8px;
  border-radius: 4px;
}

.rts-switch :deep(.el-switch__label) {
  color: #8b949e;
}

.rts-switch :deep(.el-switch__label.is-active) {
  color: #58a6ff;
}

.video-preview .placeholder {
  text-align: center;
  color: #484f58;
}

.video-preview .placeholder p {
  margin: 8px 0 0;
}

.video-preview .duration {
  font-size: 14px;
  color: #58a6ff;
}

.center-tabs {
  background: #161b22;
  border-radius: 8px;
  overflow: hidden;
  flex-shrink: 0;
  max-height: 320px;
  display: flex;
  flex-direction: column;
}

.center-tabs :deep(.el-tabs__header) {
  margin: 0;
  background: #21262d;
  flex-shrink: 0;
}

.center-tabs :deep(.el-tabs__nav-wrap) {
  display: flex;
  justify-content: center;
}

.center-tabs :deep(.el-tabs__nav-wrap::after) {
  display: none;
}

.center-tabs :deep(.el-tabs__nav-scroll) {
  display: flex;
  width: 100%;
}

.center-tabs :deep(.el-tabs__nav) {
  display: flex;
  width: 100%;
  justify-content: center;
}

.center-tabs :deep(.el-tabs__item) {
  color: #8b949e;
  padding: 0 40px;
  height: 40px;
  line-height: 40px;
}

.center-tabs :deep(.el-tabs__item.is-active) {
  color: #58a6ff;
}

.center-tabs :deep(.el-tabs__active-bar) {
  background-color: #58a6ff;
}

.center-tabs :deep(.el-tabs__content) {
  flex: 1;
  overflow: hidden;
  padding: 0;
}

/* Control Panel */
.control-panel {
  padding: 12px;
  display: flex;
  flex-direction: row;
  gap: 12px;
  height: 260px;
  overflow: hidden;
}

.control-section {
  flex: 1;
  background: #21262d;
  border-radius: 6px;
  padding: 12px;
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}

.control-section :deep(.red-packet-panel),
.control-section :deep(.robot-list) {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
}

.section-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 10px;
  color: #8b949e;
  flex-shrink: 0;
}

.announcement-input {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}

.announcement-list {
  max-height: 80px;
  overflow-y: auto;
}

.announcement-item {
  padding: 6px 8px;
  background: #0d1117;
  border-radius: 4px;
  margin-bottom: 6px;
  font-size: 12px;
}

.announcement-item .time {
  color: #8b949e;
  margin-right: 8px;
}

/* Products Panel */
.products-panel {
  display: flex;
  flex-direction: column;
  height: 260px;
  padding: 0 12px 12px;
}

.current-product-fixed {
  flex-shrink: 0;
  padding-top: 12px;
  display: flex;
  align-items: center;
  gap: 10px;
}

.current-product {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  background: #238636;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.2s;
  flex: 1;
}

.current-product:hover {
  background: #2ea043;
}

.current-product .label {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.8);
}

.current-product .mini-image {
  width: 36px;
  height: 36px;
  object-fit: cover;
  border-radius: 4px;
}

.current-product .name {
  flex: 1;
  font-size: 13px;
}

.current-product .price {
  font-weight: 600;
  color: #fff;
}

/* 热卖控制 */
.hot-sales-control {
  flex-shrink: 0;
}

.hot-sales-btn {
  font-weight: 600;
}

.hot-sales-popover {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.hot-sales-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.product-list-wrapper {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

/* Stats Panel */
.stats-panel {
  padding: 16px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
}

.stat-card {
  background: #21262d;
  border-radius: 8px;
  padding: 16px;
  text-align: center;
}

.stat-card.highlight {
  background: linear-gradient(135deg, #238636 0%, #2ea043 100%);
}

.stat-num {
  display: block;
  font-size: 24px;
  font-weight: 700;
  color: #58a6ff;
}

.stat-card.highlight .stat-num {
  color: #fff;
}

.stat-name {
  display: block;
  font-size: 12px;
  color: #8b949e;
  margin-top: 4px;
}

.stat-card.highlight .stat-name {
  color: rgba(255, 255, 255, 0.8);
}

/* Right Panel */
.right-panel {
  width: 320px;
  display: flex;
  flex-direction: column;
  background: #161b22;
  border-radius: 8px;
  overflow: hidden;
  flex-shrink: 0;
}

.message-area {
  flex: 1;
  overflow: hidden;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

/* Override MessageList styles */
.message-area :deep(.message-list) {
  background: transparent;
  border-radius: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.message-area :deep(.message-header) {
  background: #21262d;
  border-bottom: 1px solid #30363d;
  flex-shrink: 0;
}

.message-area :deep(.message-content) {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}

/* Announcement Section in Right Panel */
.announcement-section {
  padding: 8px 10px;
  background: #21262d;
  flex-shrink: 0;
}

.announcement-section .announcement-input {
  display: flex;
  gap: 6px;
}

.announcement-section .announcement-list {
  max-height: 50px;
  overflow-y: auto;
  margin-top: 6px;
}

.announcement-section .announcement-item {
  display: flex;
  align-items: center;
  padding: 3px 6px;
  background: #0d1117;
  border-radius: 3px;
  margin-bottom: 3px;
  font-size: 11px;
}

.announcement-section .announcement-item .time {
  color: #8b949e;
  margin-right: 6px;
}

.announcement-section .announcement-item .content {
  flex: 1;
}

.announcement-section .announcement-item .delete-btn {
  padding: 0 4px;
  opacity: 0;
  transition: opacity 0.2s;
}

.announcement-section .announcement-item:hover .delete-btn {
  opacity: 1;
}

.message-input {
  display: flex;
  gap: 8px;
  padding: 12px;
  flex-shrink: 0;
  border-top: 1px solid #30363d;
}

.message-input .el-input {
  flex: 1;
}

/* Override child component styles */
.control-section :deep(.red-packet-send-panel) {
  background: transparent;
  border: none;
}

.control-section :deep(.red-packet-send-panel .el-card__header) {
  display: none;
}

.control-section :deep(.red-packet-send-panel .el-card__body) {
  padding: 0;
}

.control-section :deep(.room-robot-list) {
  height: auto;
}

.control-section :deep(.room-robot-list .list-header) {
  border-bottom: none;
  padding: 0 0 10px 0;
}

.control-section :deep(.room-robot-list .robot-list) {
  padding: 0;
}

.control-section :deep(.room-robot-list .robot-item) {
  background: #0d1117;
  margin-bottom: 6px;
}

/* Element Plus Dark Overrides */
:deep(.el-input__wrapper) {
  background: #0d1117;
  border: 1px solid #30363d;
  box-shadow: none;
}

:deep(.el-input__inner) {
  color: #e6edf3;
}

:deep(.el-button--primary) {
  background: #238636;
  border-color: #238636;
}

:deep(.el-button--primary:hover) {
  background: #2ea043;
  border-color: #2ea043;
}

:deep(.el-empty__description p) {
  color: #8b949e;
}

:deep(.el-avatar) {
  background: #30363d;
}

/* Scrollbar */
::-webkit-scrollbar {
  width: 6px;
}

::-webkit-scrollbar-track {
  background: transparent;
}

::-webkit-scrollbar-thumb {
  background: #30363d;
  border-radius: 3px;
}

::-webkit-scrollbar-thumb:hover {
  background: #484f58;
}

/* RTC Panel */
.rtc-panel {
  display: flex;
  gap: 12px;
  padding: 12px;
  height: 260px;
  overflow: hidden;
}

.rtc-left {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
}

.rtc-right {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow: hidden;
}

.rtc-right > * {
  flex: 1;
  min-height: 0;
  background: #21262d;
  border-radius: 6px;
  overflow: hidden;
}

/* RTC Badge */
.rtc-badge :deep(.el-badge__content) {
  background-color: #f56c6c;
}

/* External Link Section */
.external-link-section {
  margin-top: 12px;
  padding: 12px;
  background: #21262d;
  border-radius: 6px;
  border: 1px solid #30363d;
}

.external-link-section .section-title {
  font-size: 13px;
  color: #c9d1d9;
  margin-bottom: 10px;
  font-weight: 500;
}

.external-link-form :deep(.el-input__wrapper) {
  background: #161b22;
  box-shadow: none;
  border: 1px solid #30363d;
}

.external-link-form :deep(.el-input__inner) {
  color: #c9d1d9;
}

.external-link-active {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.external-link-preview {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
}

.external-link-preview .mini-image {
  width: 36px;
  height: 36px;
  border-radius: 4px;
  object-fit: cover;
  flex-shrink: 0;
}

.external-link-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.external-link-info .name {
  color: #c9d1d9;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.external-link-info .price {
  color: #ff9800;
  font-size: 13px;
  font-weight: 500;
}
</style>
