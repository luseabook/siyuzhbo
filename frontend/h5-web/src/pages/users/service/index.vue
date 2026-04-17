<template>
  <view class="customer-service">
    <!-- Header -->
    <view class="header">
      <view class="header-left" @click="goBack">
        <text class="back-icon">‹</text>
      </view>
      <view class="header-title">
        <text class="title">在线客服</text>
        <text class="status" :class="sessionStatusClass">{{ sessionStatusText }}</text>
      </view>
      <view class="header-right">
        <text v-if="session && session.status === 'active'" class="close-btn" @click="handleEndChat">结束</text>
      </view>
    </view>

    <!-- Chat Messages -->
    <scroll-view
      class="chat-container"
      scroll-y
      :scroll-top="scrollTop"
      :scroll-with-animation="true"
      @scrolltoupper="loadMoreMessages"
    >
      <!-- Loading more indicator -->
      <view class="load-more" v-if="loadingMore">
        <text>加载中...</text>
      </view>
      <view class="load-more" v-else-if="!hasMore && messages.length > 0">
        <text>没有更多消息了</text>
      </view>

      <!-- Messages list -->
      <view class="messages-list">
        <view
          v-for="(msg, index) in messages"
          :key="msg.id"
          class="message-wrapper"
          :class="getMessageClass(msg)"
        >
          <!-- Time divider -->
          <view v-if="shouldShowTime(msg, index)" class="time-divider">
            <text>{{ formatMessageTime(msg.created_at) }}</text>
          </view>

          <!-- System message -->
          <view v-if="msg.sender_type === 'system'" class="system-message">
            <text>{{ msg.content }}</text>
          </view>

          <!-- User/Staff message -->
          <view v-else class="message-item">
            <!-- Avatar (left for staff, right for user) -->
            <image
              v-if="msg.sender_type === 'staff'"
              :src="msg.sender_avatar || '/static/default-avatar.png'"
              class="avatar"
              mode="aspectFill"
            />

            <view class="message-content">
              <!-- Sender name (only for staff) -->
              <text v-if="msg.sender_type === 'staff'" class="sender-name">{{ msg.sender_name || '客服' }}</text>

              <!-- Text message -->
              <view v-if="msg.message_type === 'text'" class="message-bubble">
                <text class="message-text">{{ msg.content }}</text>
              </view>

              <!-- Image message -->
              <view v-else-if="msg.message_type === 'image'" class="message-image" @click="previewImage(msg.content)">
                <image :src="msg.content" mode="widthFix" class="chat-image" />
              </view>

              <!-- Product card -->
              <view v-else-if="msg.message_type === 'product'" class="product-card" @click="goProduct(asProductCardData(msg.extra_data))">
                <image :src="asProductCardData(msg.extra_data)?.product_image" class="product-image" mode="aspectFill" />
                <view class="product-info">
                  <text class="product-name">{{ asProductCardData(msg.extra_data)?.product_name }}</text>
                  <text class="product-price">¥{{ asProductCardData(msg.extra_data)?.product_price }}</text>
                </view>
              </view>

              <!-- Order card -->
              <view v-else-if="msg.message_type === 'order'" class="order-card" @click="goOrder(asOrderCardData(msg.extra_data))">
                <view class="order-header">
                  <text class="order-label">订单</text>
                  <text class="order-no">{{ asOrderCardData(msg.extra_data)?.order_no }}</text>
                </view>
                <view class="order-content">
                  <image :src="asOrderCardData(msg.extra_data)?.product_image" class="order-image" mode="aspectFill" />
                  <view class="order-info">
                    <text class="order-product">{{ asOrderCardData(msg.extra_data)?.product_name }}</text>
                    <text class="order-amount">¥{{ asOrderCardData(msg.extra_data)?.order_amount }}</text>
                  </view>
                </view>
              </view>
            </view>

            <!-- Avatar (right for user) -->
            <image
              v-if="msg.sender_type === 'user'"
              :src="userAvatar"
              class="avatar"
              mode="aspectFill"
            />
          </view>
        </view>
      </view>

      <!-- Empty state -->
      <view v-if="messages.length === 0 && !loading" class="empty-state">
        <text class="empty-icon">💬</text>
        <text class="empty-text">有什么可以帮您的？</text>
        <text class="empty-hint">请输入您的问题，客服将尽快为您解答</text>
      </view>

      <!-- Waiting state -->
      <view v-if="session && session.status === 'waiting'" class="waiting-state">
        <view class="waiting-animation">
          <view class="dot"></view>
          <view class="dot"></view>
          <view class="dot"></view>
        </view>
        <text class="waiting-text">正在为您分配客服，请稍候...</text>
      </view>
    </scroll-view>

    <!-- Input Area -->
    <view class="input-area">
      <!-- Toolbar -->
      <view class="toolbar">
        <view class="tool-item" @click="chooseImage">
          <text class="tool-icon">📷</text>
        </view>
      </view>

      <!-- Input box -->
      <view class="input-box">
        <textarea
          v-model="inputMessage"
          class="message-input"
          placeholder="请输入您的问题..."
          :maxlength="500"
          :auto-height="true"
          :show-confirm-bar="false"
          :adjust-position="true"
          @confirm="handleSend"
          @focus="handleInputFocus"
        />
        <view
          class="send-btn"
          :class="{ active: inputMessage.trim() }"
          @click="handleSend"
        >
          <text>发送</text>
        </view>
      </view>
    </view>

    <!-- Rating Modal -->
    <view v-if="showRatingModal" class="rating-modal">
      <view class="rating-mask" @click="closeRatingModal"></view>
      <view class="rating-content">
        <view class="rating-header">
          <text class="rating-title">服务评价</text>
          <text class="rating-close" @click="closeRatingModal">✕</text>
        </view>
        <view class="rating-body">
          <text class="rating-hint">请对本次服务进行评价</text>
          <view class="rating-stars">
            <text
              v-for="star in 5"
              :key="star"
              class="star"
              :class="{ active: star <= rating }"
              @click="setRating(star)"
            >★</text>
          </view>
          <textarea
            v-model="ratingComment"
            class="rating-textarea"
            placeholder="请输入您的评价（选填）"
            :maxlength="200"
          />
        </view>
        <view class="rating-footer">
          <view class="rating-btn cancel" @click="closeRatingModal">
            <text>取消</text>
          </view>
          <view class="rating-btn confirm" @click="submitRating">
            <text>提交</text>
          </view>
        </view>
      </view>
    </view>

    <!-- Safe area -->
    <view class="safe-area-bottom"></view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useUserStore } from '../../../store/user'
import {
  createSession,
  getCurrentSession,
  getSessionMessages,
  sendMessage,
  closeSession,
  rateSession,
  formatMessageTime,
  type ServiceSession,
  type ChatMessage,
  type ProductCardData,
  type OrderCardData
} from '../../../api/customerService'

// Store
const userStore = useUserStore()
const userAvatar = computed(() => userStore.userInfo?.avatar || '/static/default-avatar.png')

// State
const session = ref<ServiceSession | null>(null)
const messages = ref<ChatMessage[]>([])
const inputMessage = ref('')
const loading = ref(false)
const loadingMore = ref(false)
const hasMore = ref(true)
const scrollTop = ref(0)
const currentPage = ref(1)
const pageSize = 20

// Rating modal
const showRatingModal = ref(false)
const rating = ref(5)
const ratingComment = ref('')

const asProductCardData = (data: unknown): ProductCardData | undefined => {
  if (data && typeof data === 'object' && 'product_id' in data) {
    return data as ProductCardData
  }
  return undefined
}

const asOrderCardData = (data: unknown): OrderCardData | undefined => {
  if (data && typeof data === 'object' && 'order_id' in data) {
    return data as OrderCardData
  }
  return undefined
}

// Polling
let pollingTimer: ReturnType<typeof setInterval> | null = null

// Computed
const sessionStatusClass = computed(() => {
  if (!session.value) return ''
  return session.value.status
})

const sessionStatusText = computed(() => {
  if (!session.value) return ''
  const statusMap: Record<string, string> = {
    waiting: '等待接入',
    active: '服务中',
    closed: '已结束'
  }
  return statusMap[session.value.status] || ''
})

// Methods
function goBack() {
  uni.navigateBack()
}

function getMessageClass(msg: ChatMessage): string {
  if (msg.sender_type === 'system') return 'system'
  if (msg.sender_type === 'user') return 'user'
  return 'staff'
}

function shouldShowTime(msg: ChatMessage, index: number): boolean {
  if (index === 0) return true
  const prevMsg = messages.value[index - 1]
  const prevTime = new Date(prevMsg.created_at).getTime()
  const currTime = new Date(msg.created_at).getTime()
  // Show time if more than 5 minutes apart
  return currTime - prevTime > 5 * 60 * 1000
}

// Initialize session
async function initSession() {
  loading.value = true
  try {
    // Try to get existing session first
    let existingSession = await getCurrentSession()
    if (existingSession && existingSession.status !== 'closed') {
      session.value = existingSession
    } else {
      // Create new session
      session.value = await createSession('h5')
    }
    
    if (session.value) {
      await loadMessages()
      startPolling()
    }
  } catch (error) {
    console.error('Failed to init session:', error)
    uni.showToast({ title: '连接客服失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

// Load messages
async function loadMessages(loadMore = false) {
  if (!session.value) return
  
  if (loadMore) {
    if (!hasMore.value || loadingMore.value) return
    loadingMore.value = true
    currentPage.value++
  }

  try {
    const res = await getSessionMessages(session.value.id, {
      page: currentPage.value,
      per_page: pageSize
    })
    
    const newMessages = res.data || []
    
    if (loadMore) {
      // Prepend older messages
      messages.value = [...newMessages.reverse(), ...messages.value]
    } else {
      // Initial load - reverse to show oldest first
      messages.value = newMessages.reverse()
      await nextTick()
      scrollToBottom()
    }
    
    hasMore.value = newMessages.length >= pageSize
  } catch (error) {
    console.error('Failed to load messages:', error)
  } finally {
    loadingMore.value = false
  }
}

// Load more messages (scroll to top)
function loadMoreMessages() {
  loadMessages(true)
}

// Scroll to bottom
function scrollToBottom() {
  nextTick(() => {
    // Use a large number to scroll to bottom
    scrollTop.value = 99999
  })
}

// Send message
async function handleSend() {
  const content = inputMessage.value.trim()
  if (!content || !session.value) return

  // Clear input immediately for better UX
  inputMessage.value = ''

  try {
    const msg = await sendMessage(session.value.id, {
      message_type: 'text',
      content
    })
    messages.value.push(msg)
    await nextTick()
    scrollToBottom()
  } catch (error) {
    console.error('Failed to send message:', error)
    uni.showToast({ title: '发送失败', icon: 'none' })
    // Restore input on failure
    inputMessage.value = content
  }
}

// Choose and send image
function chooseImage() {
  uni.chooseImage({
    count: 1,
    sizeType: ['compressed'],
    sourceType: ['album', 'camera'],
    success: async (res) => {
      const tempFilePath = res.tempFilePaths[0]
      await uploadAndSendImage(tempFilePath)
    }
  })
}

// Upload image and send
async function uploadAndSendImage(filePath: string) {
  if (!session.value) return

  uni.showLoading({ title: '发送中...' })

  try {
    // In production, upload to OSS first
    // For now, simulate with local path
    const imageUrl = await uploadImage(filePath)
    
    const msg = await sendMessage(session.value.id, {
      message_type: 'image',
      content: imageUrl
    })
    messages.value.push(msg)
    await nextTick()
    scrollToBottom()
  } catch (error) {
    console.error('Failed to send image:', error)
    uni.showToast({ title: '图片发送失败', icon: 'none' })
  } finally {
    uni.hideLoading()
  }
}

// Upload image to server
function uploadImage(filePath: string): Promise<string> {
  return new Promise((resolve, reject) => {
    // In production, replace with actual upload logic
    // Example:
    // uni.uploadFile({
    //   url: 'YOUR_UPLOAD_API',
    //   filePath: filePath,
    //   name: 'file',
    //   success: (res) => {
    //     const data = JSON.parse(res.data)
    //     resolve(data.url)
    //   },
    //   fail: reject
    // })
    
    // For demo, just use the local path
    setTimeout(() => {
      resolve(filePath)
    }, 500)
  })
}

// Preview image
function previewImage(url: string) {
  uni.previewImage({
    current: url,
    urls: messages.value
      .filter(m => m.message_type === 'image')
      .map(m => m.content)
  })
}

// Go to product detail
function goProduct(data: ProductCardData | null | undefined) {
  if (!data) return
  uni.navigateTo({
    url: `/pages/goods/detail?id=${data.product_id}`
  })
}

// Go to order detail
function goOrder(data: OrderCardData | null | undefined) {
  if (!data) return
  uni.navigateTo({
    url: `/pages/order/detail?id=${data.order_id}`
  })
}

// Handle input focus
function handleInputFocus() {
  setTimeout(() => {
    scrollToBottom()
  }, 300)
}

// End chat
function handleEndChat() {
  uni.showModal({
    title: '提示',
    content: '确定要结束本次对话吗？',
    success: async (res) => {
      if (res.confirm && session.value) {
        try {
          await closeSession(session.value.id)
          session.value.status = 'closed'
          stopPolling()
          showRatingModal.value = true
        } catch (error) {
          console.error('Failed to close session:', error)
          uni.showToast({ title: '操作失败', icon: 'none' })
        }
      }
    }
  })
}

// Rating methods
function setRating(value: number) {
  rating.value = value
}

function closeRatingModal() {
  showRatingModal.value = false
  goBack()
}

async function submitRating() {
  if (!session.value) return
  
  try {
    await rateSession(session.value.id, rating.value, ratingComment.value || undefined)
    uni.showToast({ title: '感谢您的评价', icon: 'success' })
    showRatingModal.value = false
    setTimeout(() => {
      goBack()
    }, 1500)
  } catch (error) {
    console.error('Failed to submit rating:', error)
    uni.showToast({ title: '评价提交失败', icon: 'none' })
  }
}

// Polling for new messages
function startPolling() {
  stopPolling()
  pollingTimer = setInterval(async () => {
    if (!session.value || session.value.status === 'closed') {
      stopPolling()
      return
    }
    
    try {
      // Refresh session status
      const currentSession = await getCurrentSession()
      if (currentSession) {
        session.value = currentSession
      }
      
      // Load new messages
      const res = await getSessionMessages(session.value!.id, {
        page: 1,
        per_page: pageSize
      })
      
      const newMessages = res.data || []
      if (newMessages.length > 0) {
        // Find new messages
        const existingIds = new Set(messages.value.map(m => m.id))
        const actualNewMessages = newMessages.filter(m => !existingIds.has(m.id))
        
        if (actualNewMessages.length > 0) {
          messages.value.push(...actualNewMessages.reverse())
          await nextTick()
          scrollToBottom()
        }
      }
    } catch (error) {
      console.error('Polling error:', error)
    }
  }, 5000) // Poll every 5 seconds
}

function stopPolling() {
  if (pollingTimer) {
    clearInterval(pollingTimer)
    pollingTimer = null
  }
}

// Lifecycle
onMounted(() => {
  if (!userStore.isLoggedIn) {
    uni.showToast({ title: '请先登录', icon: 'none' })
    setTimeout(() => {
      uni.navigateTo({ url: '/pages/login/index' })
    }, 1500)
    return
  }
  initSession()
})

onUnmounted(() => {
  stopPolling()
})
</script>


<style scoped>
.customer-service {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #f5f5f5;
}

/* Header */
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24rpx;
  height: 88rpx;
  background: #fff;
  border-bottom: 1rpx solid #eee;
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 100;
}

.header-left {
  width: 80rpx;
  display: flex;
  align-items: center;
}

.back-icon {
  font-size: 48rpx;
  color: #333;
  font-weight: 300;
}

.header-title {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.header-title .title {
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
}

.header-title .status {
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}

.header-title .status.waiting {
  color: #faad14;
}

.header-title .status.active {
  color: #52c41a;
}

.header-title .status.closed {
  color: #999;
}

.header-right {
  width: 80rpx;
  display: flex;
  justify-content: flex-end;
}

.close-btn {
  font-size: 28rpx;
  color: #ff6b35;
}

/* Chat Container */
.chat-container {
  flex: 1;
  margin-top: 88rpx;
  padding: 20rpx 24rpx;
  padding-bottom: 200rpx;
}

.load-more {
  text-align: center;
  padding: 20rpx;
}

.load-more text {
  font-size: 24rpx;
  color: #999;
}

/* Messages List */
.messages-list {
  display: flex;
  flex-direction: column;
}

/* Time Divider */
.time-divider {
  text-align: center;
  padding: 20rpx 0;
}

.time-divider text {
  font-size: 22rpx;
  color: #999;
  background: #f5f5f5;
  padding: 8rpx 20rpx;
  border-radius: 20rpx;
}

/* System Message */
.system-message {
  text-align: center;
  padding: 16rpx 0;
}

.system-message text {
  font-size: 24rpx;
  color: #999;
  background: rgba(0, 0, 0, 0.05);
  padding: 8rpx 24rpx;
  border-radius: 20rpx;
}

/* Message Item */
.message-wrapper {
  margin-bottom: 24rpx;
}

.message-wrapper.system {
  display: flex;
  justify-content: center;
}

.message-item {
  display: flex;
  align-items: flex-start;
}

.message-wrapper.user .message-item {
  flex-direction: row-reverse;
}

.avatar {
  width: 72rpx;
  height: 72rpx;
  border-radius: 50%;
  flex-shrink: 0;
}

.message-content {
  max-width: 70%;
  margin: 0 16rpx;
}

.sender-name {
  font-size: 22rpx;
  color: #999;
  margin-bottom: 8rpx;
  display: block;
}

/* Message Bubble */
.message-bubble {
  background: #fff;
  padding: 20rpx 24rpx;
  border-radius: 16rpx;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.05);
}

.message-wrapper.user .message-bubble {
  background: #ff6b35;
}

.message-text {
  font-size: 28rpx;
  color: #333;
  line-height: 1.6;
  word-break: break-all;
}

.message-wrapper.user .message-text {
  color: #fff;
}

/* Image Message */
.message-image {
  max-width: 400rpx;
  border-radius: 16rpx;
  overflow: hidden;
}

.chat-image {
  width: 100%;
  display: block;
}

/* Product Card */
.product-card {
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
  width: 400rpx;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.05);
}

.product-image {
  width: 100%;
  height: 200rpx;
}

.product-info {
  padding: 16rpx;
}

.product-name {
  font-size: 26rpx;
  color: #333;
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-price {
  font-size: 28rpx;
  color: #ff6b35;
  font-weight: 600;
  margin-top: 8rpx;
  display: block;
}

/* Order Card */
.order-card {
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
  width: 400rpx;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.05);
}

.order-header {
  display: flex;
  align-items: center;
  padding: 16rpx;
  background: #f8f8f8;
  border-bottom: 1rpx solid #eee;
}

.order-label {
  font-size: 22rpx;
  color: #999;
  margin-right: 8rpx;
}

.order-no {
  font-size: 24rpx;
  color: #666;
}

.order-content {
  display: flex;
  padding: 16rpx;
}

.order-image {
  width: 120rpx;
  height: 120rpx;
  border-radius: 8rpx;
  flex-shrink: 0;
}

.order-info {
  flex: 1;
  margin-left: 16rpx;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.order-product {
  font-size: 26rpx;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.order-amount {
  font-size: 28rpx;
  color: #ff6b35;
  font-weight: 600;
}

/* Empty State */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 100rpx 40rpx;
}

.empty-icon {
  font-size: 100rpx;
  margin-bottom: 24rpx;
}

.empty-text {
  font-size: 32rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 16rpx;
}

.empty-hint {
  font-size: 26rpx;
  color: #999;
  text-align: center;
}

/* Waiting State */
.waiting-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 40rpx;
  background: #fff;
  border-radius: 16rpx;
  margin: 20rpx 0;
}

.waiting-animation {
  display: flex;
  gap: 12rpx;
  margin-bottom: 20rpx;
}

.waiting-animation .dot {
  width: 16rpx;
  height: 16rpx;
  background: #ff6b35;
  border-radius: 50%;
  animation: bounce 1.4s infinite ease-in-out both;
}

.waiting-animation .dot:nth-child(1) {
  animation-delay: -0.32s;
}

.waiting-animation .dot:nth-child(2) {
  animation-delay: -0.16s;
}

@keyframes bounce {
  0%, 80%, 100% {
    transform: scale(0);
  }
  40% {
    transform: scale(1);
  }
}

.waiting-text {
  font-size: 26rpx;
  color: #666;
}

/* Input Area */
.input-area {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: #fff;
  border-top: 1rpx solid #eee;
  padding-bottom: env(safe-area-inset-bottom);
}

.toolbar {
  display: flex;
  padding: 16rpx 24rpx;
  border-bottom: 1rpx solid #f5f5f5;
}

.tool-item {
  padding: 8rpx 16rpx;
}

.tool-icon {
  font-size: 40rpx;
}

.input-box {
  display: flex;
  align-items: flex-end;
  padding: 16rpx 24rpx;
  gap: 16rpx;
}

.message-input {
  flex: 1;
  min-height: 72rpx;
  max-height: 200rpx;
  background: #f5f5f5;
  border-radius: 36rpx;
  padding: 16rpx 24rpx;
  font-size: 28rpx;
  line-height: 1.5;
}

.send-btn {
  width: 120rpx;
  height: 72rpx;
  background: #ccc;
  border-radius: 36rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.send-btn.active {
  background: linear-gradient(135deg, #ff6b35 0%, #ff8f5a 100%);
}

.send-btn text {
  font-size: 28rpx;
  color: #fff;
}

/* Rating Modal */
.rating-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
}

.rating-mask {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
}

.rating-content {
  position: relative;
  width: 600rpx;
  background: #fff;
  border-radius: 24rpx;
  overflow: hidden;
}

.rating-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx;
  border-bottom: 1rpx solid #eee;
}

.rating-title {
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
}

.rating-close {
  font-size: 36rpx;
  color: #999;
}

.rating-body {
  padding: 32rpx;
}

.rating-hint {
  font-size: 28rpx;
  color: #666;
  text-align: center;
  display: block;
  margin-bottom: 32rpx;
}

.rating-stars {
  display: flex;
  justify-content: center;
  gap: 24rpx;
  margin-bottom: 32rpx;
}

.star {
  font-size: 60rpx;
  color: #ddd;
}

.star.active {
  color: #faad14;
}

.rating-textarea {
  width: 100%;
  height: 160rpx;
  background: #f5f5f5;
  border-radius: 12rpx;
  padding: 20rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}

.rating-footer {
  display: flex;
  border-top: 1rpx solid #eee;
}

.rating-btn {
  flex: 1;
  height: 96rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.rating-btn.cancel {
  border-right: 1rpx solid #eee;
}

.rating-btn.cancel text {
  font-size: 30rpx;
  color: #666;
}

.rating-btn.confirm text {
  font-size: 30rpx;
  color: #ff6b35;
  font-weight: 500;
}

/* Safe Area */
.safe-area-bottom {
  height: env(safe-area-inset-bottom);
}
</style>
