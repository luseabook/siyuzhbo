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
        <el-button
          v-if="room.status === 'pending'"
          type="success"
          size="small"
          :loading="startLiveLoading"
          @click="handleStartLive"
        >
          开始直播
        </el-button>
        <el-button
          v-else-if="room.status === 'live' || room.status === 'pushing'"
          type="warning"
          size="small"
          :loading="endLiveLoading"
          @click="handleEndLive"
        >
          结束直播
        </el-button>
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
          <LivePlayer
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
                <RedPacketSendPanel
                  ref="redPacketPanelRef"
                  :room-id="roomId"
                  :send-message="sendWsMessage"
                  @red-packet-sent="handleRedPacketSent"
                />
              </div>
              
              <div class="control-section">
                <div class="section-title">机器人</div>
                <RoomRobotList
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
                  <span class="price">¥{{ currentProduct.product_price.toFixed(2) }}</span>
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
                <RoomProductList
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
                <RTCControlPanel
                  ref="rtcControlPanelRef"
                  :room-id="roomId"
                  :room-status="room.status || 'pending'"
                  @status-change="handleRTCStatusChange"
                  @pending-count-change="handleRTCPendingCountChange"
                />
              </div>
              <div class="rtc-right">
                <RTCRequestList
                  v-if="rtcEnabled"
                  ref="rtcRequestListRef"
                  :room-id="roomId"
                  @request-processed="handleRTCRequestProcessed"
                  @count-change="handleRTCPendingCountChange"
                />
                <RTCParticipants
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
          <MessageList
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
          </MessageList>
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
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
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
  startLive,
  endLive,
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
import RoomProductList from '@/components/live/RoomProductList.vue'
import RoomRobotList from '@/components/live/RoomRobotList.vue'
import MessageList from '@/components/live/MessageList.vue'
import RedPacketSendPanel from '@/components/live/RedPacketSendPanel.vue'
import LivePlayer from '@/components/live/LivePlayer.vue'
import RTCControlPanel from '@/components/live/rtc/RTCControlPanel.vue'
import RTCRequestList from '@/components/live/rtc/RTCRequestList.vue'
import RTCParticipants from '@/components/live/rtc/RTCParticipants.vue'
import RTCPipOverlay from '@/components/live/rtc/RTCPipOverlay.vue'
import type { RTCStatusResponse, RTCParticipant } from '@/api/rtc'

const route = useRoute()
const roomId = route.params.roomId as string

// Tabs
const userTab = ref('online')
const centerTab = ref('control')

// Room data
const room = ref<Partial<LiveRoom>>({ id: roomId, name: '加载中...' })
const startLiveLoading = ref(false)
const endLiveLoading = ref(false)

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

const normalizeRoomProduct = (product: RoomProduct | null): RoomProduct | null => {
  if (!product) return null
  return {
    ...product,
    in_cart: product.in_cart ?? false,
  }
}

// 热卖控制
const hotSalesPopoverVisible = ref(false)
const hotSalesInput = ref('')
const currentHotSales = ref('')

// Handle explain change from RoomProductList
function handleExplainChange(product: RoomProduct | null) {
  currentProduct.value = normalizeRoomProduct(product)
  // 切换商品时重置热卖状态
  currentHotSales.value = ''
  hotSalesInput.value = ''
  if (product) {
    sendMessage(WS_MSG_TYPES.PRODUCT_UPDATE, {
      product_id: product.product_id,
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
    await setScreenProductExplaining(roomId, currentProduct.value.product_id, hotSalesInput.value)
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
    await setScreenProductExplaining(roomId, currentProduct.value.product_id, '')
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

const sendWsMessage = (type: string, data: unknown) => sendMessage(type as any, data as any)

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
          const nextProduct = normalizeRoomProduct(data.product as RoomProduct)
          if (nextProduct) {
            products.value.push(nextProduct)
          }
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
          currentProduct.value = normalizeRoomProduct(data.product as RoomProduct)
        }
        break
      case 'close_explain':
        currentProduct.value = null
        break
      case 'update':
        if (data.product) {
          const index = products.value.findIndex(p => p.id === data.product_id)
          if (index !== -1) {
            const nextProduct = normalizeRoomProduct(data.product as RoomProduct)
            if (nextProduct) {
              products.value[index] = nextProduct
            }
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

async function handleStartLive() {
  try {
    await ElMessageBox.confirm('确定要开始直播吗？开播后用户即可在小程序看到该直播间。', '提示', {
      confirmButtonText: '开始直播',
      cancelButtonText: '取消',
      type: 'info',
    })
    startLiveLoading.value = true
    await startLive(roomId)
    ElMessage.success('直播已开始')
    await loadRoomData()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('开始直播失败')
      console.error('Failed to start live:', error)
    }
  } finally {
    startLiveLoading.value = false
  }
}

async function handleEndLive() {
  try {
    await ElMessageBox.confirm('确定要结束直播吗？这将强制断开推流连接，结束后无法恢复。', '提示', {
      confirmButtonText: '结束直播',
      cancelButtonText: '取消',
      type: 'warning',
    })
    endLiveLoading.value = true
    await endLive(roomId)
    ElMessage.success('直播已结束')
    await loadRoomData()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('结束直播失败')
      console.error('Failed to end live:', error)
    }
  } finally {
    endLiveLoading.value = false
  }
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
  background: var(--el-bg-color-page);
  color: var(--el-text-color-primary);
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  transition: background 0.4s cubic-bezier(0.16, 1, 0.3, 1);
}

/* Header */
.screen-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  background: #ffffff;
  border-bottom: 1px solid var(--el-border-color-light);
  flex-shrink: 0;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.01);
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
  padding: 6px 20px;
  background: #ffffff;
  border: 1px solid var(--el-border-color-light);
  border-radius: 8px;
  box-shadow: var(--el-box-shadow-light);
  transition: all 0.35s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover {
    transform: translateY(-1px);
    box-shadow: 0 8px 16px rgba(0, 0, 0, 0.02);
  }
}

.stat-label {
  font-size: 11px;
  color: var(--el-text-color-secondary);
  font-weight: 500;
  letter-spacing: 0.5px;
}

.stat-value {
  font-size: 16px;
  font-weight: 700;
  color: #111111;
}

.room-name {
  font-size: 15px;
  font-weight: 700;
  color: #111111;
}

.room-id {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.current-date {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.current-time {
  font-size: 15px;
  font-weight: 600;
  color: #111111;
}

/* Body */
.screen-body {
  flex: 1;
  display: flex;
  gap: 16px;
  padding: 16px;
  overflow: hidden;
  min-height: 0;
}

/* Panels Common */
.left-panel, .right-panel {
  display: flex;
  flex-direction: column;
  background: #ffffff;
  border: 1px solid var(--el-border-color-light);
  border-radius: 10px;
  overflow: hidden;
  flex-shrink: 0;
  box-shadow: var(--el-box-shadow-light);
  transition: box-shadow 0.4s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover {
    box-shadow: 0 16px 32px rgba(0, 0, 0, 0.03);
  }
}

/* Left Panel */
.left-panel {
  width: 280px;
}

.panel-title {
  padding: 14px 18px;
  font-size: 13px;
  font-weight: 700;
  color: #111111;
  border-bottom: 1px solid var(--el-border-color-light);
  flex-shrink: 0;
  letter-spacing: 0.5px;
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
  background: var(--el-bg-color-page);
  border-bottom: 1px solid var(--el-border-color-light);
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
  color: var(--el-text-color-secondary);
  padding: 0;
  height: 40px;
  line-height: 40px;
  font-size: 13px;
  font-weight: 500;
  flex: 1;
  text-align: center;
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover, &.is-active {
    color: #111111 !important;
  }
}

.left-panel :deep(.el-tabs__item.is-active) {
  color: #111111;
  font-weight: 600;
}

.left-panel :deep(.el-tabs__active-bar) {
  background-color: #111111;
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
  padding: 8px 12px;
  border-radius: 6px;
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover {
    background: var(--el-border-color-lighter);
    transform: translateX(2px);
  }
}

.user-name {
  flex: 1;
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.more-btn {
  color: var(--el-text-color-placeholder);
  
  &:hover {
    color: #111111;
  }
}

/* Center Panel */
.center-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
  min-height: 0;
}

.video-preview {
  flex: 1;
  min-height: 200px;
  background: #090d14; /* Deep Obsidian dark preview screen for premium look */
  border: 1px solid #1f242e;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
  box-shadow: inset 0 20px 40px rgba(0,0,0,0.4);
}

.rts-switch {
  position: absolute;
  top: 14px;
  right: 14px;
  z-index: 20;
  background: rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(8px);
  padding: 6px 12px;
  border-radius: 20px;
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.rts-switch :deep(.el-switch__label) {
  color: #a0a0a0;
  font-size: 11px;
}

.rts-switch :deep(.el-switch__label.is-active) {
  color: #ffffff;
}

.video-preview .placeholder {
  text-align: center;
  color: #4c566a;
}

.video-preview .placeholder p {
  margin: 10px 0 0;
  font-size: 13px;
  font-weight: 500;
  letter-spacing: 0.5px;
}

.video-preview .duration {
  font-size: 13px;
  color: var(--accent-color);
  font-weight: 600;
}

.center-tabs {
  background: #ffffff;
  border: 1px solid var(--el-border-color-light);
  border-radius: 10px;
  overflow: hidden;
  flex-shrink: 0;
  max-height: 320px;
  display: flex;
  flex-direction: column;
  box-shadow: var(--el-box-shadow-light);
}

.center-tabs :deep(.el-tabs__header) {
  margin: 0;
  background: var(--el-bg-color-page);
  border-bottom: 1px solid var(--el-border-color-light);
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
  color: var(--el-text-color-secondary);
  padding: 0 40px;
  height: 42px;
  line-height: 42px;
  font-size: 13px;
  font-weight: 500;
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover, &.is-active {
    color: #111111 !important;
  }
}

.center-tabs :deep(.el-tabs__item.is-active) {
  color: #111111;
  font-weight: 600;
}

.center-tabs :deep(.el-tabs__active-bar) {
  background-color: #111111;
}

.center-tabs :deep(.el-tabs__content) {
  flex: 1;
  overflow: hidden;
  padding: 0;
}

/* Control Panel */
.control-panel {
  padding: 16px;
  display: flex;
  flex-direction: row;
  gap: 16px;
  height: 260px;
  overflow: hidden;
}

.control-section {
  flex: 1;
  background: var(--el-bg-color-page);
  border: 1px solid var(--el-border-color-light);
  border-radius: 8px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
  transition: transform 0.35s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover {
    transform: translateY(-1px);
  }
}

.control-section :deep(.red-packet-panel),
.control-section :deep(.robot-list) {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
}

.section-title {
  font-size: 12px;
  font-weight: 700;
  margin-bottom: 12px;
  color: #111111;
  flex-shrink: 0;
  letter-spacing: 0.5px;
  text-transform: uppercase;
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
  padding: 8px 10px;
  background: #ffffff;
  border: 1px solid var(--el-border-color-light);
  border-radius: 6px;
  margin-bottom: 6px;
  font-size: 12px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover {
    border-color: #111111;
  }
}

.announcement-item .time {
  color: var(--el-text-color-placeholder);
  margin-right: 8px;
}

/* Products Panel */
.products-panel {
  display: flex;
  flex-direction: column;
  height: 260px;
  padding: 0 16px 16px;
}

.current-product-fixed {
  flex-shrink: 0;
  padding-top: 14px;
  display: flex;
  align-items: center;
  gap: 12px;
}

.current-product {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: #111111; /* Changed from green to high-end charcoal black */
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.35s cubic-bezier(0.16, 1, 0.3, 1);
  flex: 1;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);

  &:hover {
    background: #2d2d2d;
    transform: translateY(-2px);
    box-shadow: 0 12px 30px rgba(0, 0, 0, 0.16);
  }

  &:active {
    transform: translateY(0);
  }
}

.current-product .label {
  font-size: 11px;
  color: rgba(255, 255, 255, 0.6);
  font-weight: 500;
  text-transform: uppercase;
}

.current-product .mini-image {
  width: 38px;
  height: 38px;
  object-fit: cover;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.current-product .name {
  flex: 1;
  font-size: 13px;
  font-weight: 600;
  color: #ffffff;
}

.current-product .price {
  font-weight: 700;
  color: var(--accent-gold); /* Champagne gold highlight */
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
  padding: 20px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}

.stat-card {
  background: #ffffff;
  border: 1px solid var(--el-border-color-light);
  border-radius: 10px;
  padding: 20px;
  text-align: center;
  box-shadow: var(--el-box-shadow-light);
  transition: all 0.35s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 16px 32px rgba(0, 0, 0, 0.03);
  }
}

.stat-card.highlight {
  background: #111111; /* Changed to premium black */
  border-color: #111111;
}

.stat-num {
  display: block;
  font-size: 26px;
  font-weight: 700;
  color: #111111;
}

.stat-card.highlight .stat-num {
  color: #ffffff;
}

.stat-name {
  display: block;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-top: 6px;
  font-weight: 500;
}

.stat-card.highlight .stat-name {
  color: rgba(255, 255, 255, 0.7);
}

/* Right Panel */
.right-panel {
  width: 320px;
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
  background: var(--el-bg-color-page);
  border-bottom: 1px solid var(--el-border-color-light);
  flex-shrink: 0;
  color: #111111;
  font-weight: 700;
}

.message-area :deep(.message-content) {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}

/* Announcement Section in Right Panel */
.announcement-section {
  padding: 10px 12px;
  background: var(--el-bg-color-page);
  border-top: 1px solid var(--el-border-color-light);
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
  padding: 6px 10px;
  background: #ffffff;
  border: 1px solid var(--el-border-color-light);
  border-radius: 6px;
  margin-bottom: 4px;
  font-size: 11px;
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);

  &:hover {
    border-color: #111111;
  }
}

.announcement-section .announcement-item .time {
  color: var(--el-text-color-placeholder);
  margin-right: 6px;
}

.announcement-section .announcement-item .content {
  flex: 1;
  color: var(--el-text-color-regular);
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
  border-top: 1px solid var(--el-border-color-light);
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
  background: #ffffff;
  border: 1px solid var(--el-border-color-light);
  margin-bottom: 6px;
  border-radius: 6px;
}

/* Element Plus Light Overrides in screen */
:deep(.el-input__wrapper) {
  background: #ffffff !important;
  border: 1px solid var(--el-border-color) !important;
  box-shadow: none !important;
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1) !important;

  &:hover {
    border-color: var(--el-text-color-secondary) !important;
  }
  
  &.is-focus {
    border-color: var(--accent-color) !important;
    box-shadow: 0 0 0 3px var(--accent-color-light) !important;
  }
}

:deep(.el-input__inner) {
  color: #111111 !important;
}

:deep(.el-button--primary) {
  background: #111111 !important;
  border-color: #111111 !important;
  color: #ffffff !important;
}

:deep(.el-button--primary:hover) {
  background: #2d2d2d !important;
  border-color: #2d2d2d !important;
}

:deep(.el-empty__description p) {
  color: var(--el-text-color-placeholder) !important;
}

:deep(.el-avatar) {
  background: var(--el-border-color-light) !important;
  border: 1px solid var(--el-border-color-light) !important;
}

/* Scrollbar */
::-webkit-scrollbar {
  width: 5px;
}

::-webkit-scrollbar-track {
  background: transparent;
}

::-webkit-scrollbar-thumb {
  background: var(--el-border-color);
  border-radius: 3px;
}

::-webkit-scrollbar-thumb:hover {
  background: var(--el-text-color-placeholder);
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
  background: #ffffff;
  border: 1px solid var(--el-border-color-light);
  border-radius: 8px;
  overflow: hidden;
  box-shadow: var(--el-box-shadow-light);
}

/* RTC Badge */
.rtc-badge :deep(.el-badge__content) {
  background-color: var(--accent-color);
}

/* External Link Section */
.external-link-section {
  margin-top: 12px;
  padding: 14px;
  background: #ffffff;
  border-radius: 8px;
  border: 1px solid var(--el-border-color-light);
  box-shadow: var(--el-box-shadow-light);
}

.external-link-section .section-title {
  font-size: 12px;
  color: #111111;
  margin-bottom: 12px;
  font-weight: 700;
}

.external-link-form :deep(.el-input__wrapper) {
  background: #ffffff;
  border: 1px solid var(--el-border-color);
}

.external-link-form :deep(.el-input__inner) {
  color: #111111;
}

.external-link-active {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.external-link-preview {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1;
  min-width: 0;
}

.external-link-preview .mini-image {
  width: 38px;
  height: 38px;
  border-radius: 6px;
  object-fit: cover;
  flex-shrink: 0;
  border: 1px solid var(--el-border-color-light);
}

.external-link-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.external-link-info .name {
  color: #111111;
  font-size: 13px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.external-link-info .price {
  color: var(--accent-gold);
  font-size: 13px;
  font-weight: 600;
}
</style>
