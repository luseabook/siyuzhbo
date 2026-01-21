# Design Document

## Overview

本设计文档描述将现有uni-app直播电商小程序重构为微信原生小程序的技术方案。重构采用微信原生技术栈(WXML/WXSS/JavaScript)，使用MobX-miniprogram进行状态管理，同时对Go后端进行性能优化和新功能开发。

### 重构策略

**重要原则：后端先行，小程序后接**

为确保小程序重构后直接可用，采用以下策略：

1. **Phase 1: 后端优化与完善**
   - 完善缺失的API（意见反馈等）
   - 优化现有API性能（缓存、索引）
   - 确保所有API稳定可用
   - 编写API文档和测试

2. **Phase 2: 小程序重构**
   - 基于已完善的后端API进行开发
   - 直接对接生产级API
   - 无需后续修改后端

```mermaid
gantt
    title 重构时序
    dateFormat  YYYY-MM-DD
    section 后端
    API完善与优化     :a1, 2024-01-01, 14d
    API测试与文档     :a2, after a1, 7d
    section 小程序
    基础框架搭建      :b1, after a2, 7d
    核心功能开发      :b2, after b1, 21d
    直播功能开发      :b3, after b2, 14d
    测试与优化        :b4, after b3, 7d
```

### 技术栈

**小程序端：**
- 框架：微信原生小程序
- 语言：JavaScript/TypeScript
- 状态管理：MobX-miniprogram
- UI组件：Vant Weapp
- 网络请求：wx.request封装
- 直播播放：阿里云播放器SDK（非微信小程序直播组件）

**后端：**
- 框架：Go + Echo
- 数据库：PostgreSQL
- 缓存：Redis
- 实时通信：WebSocket
- 对象存储：阿里云OSS
- 直播服务：阿里云直播（推流、播放、回放）

### 直播技术方案

本系统使用阿里云直播服务，而非微信小程序原生直播组件：

1. **推流端**：主播使用OBS或阿里云推流SDK推送RTMP流到阿里云
2. **播放端**：小程序使用 `<video>` 组件播放阿里云提供的HLS/FLV播放地址
3. **回放**：阿里云自动录制并生成回放地址

```
主播端 (OBS/SDK) --> 阿里云直播服务 --> 小程序 (video组件)
                         |
                         v
                    自动录制回放
```

### 后端API完善清单

在小程序重构前，需确保以下API已完善：

| 模块 | API | 状态 | 说明 |
|------|-----|------|------|
| 意见反馈 | POST /feedbacks | 待开发 | 提交反馈 |
| 意见反馈 | GET /feedbacks | 待开发 | 反馈列表 |
| 意见反馈 | GET /feedbacks/:id | 待开发 | 反馈详情 |
| 分享追踪 | POST /user/bind-spread | 已有 | 绑定推广关系 |
| 分享追踪 | POST /share/record | 待开发 | 记录分享行为 |
| 分享追踪 | GET /user/promoter/share-stats | 待开发 | 分享统计 |
| 用户状态 | GET /live/rooms/:id/user-status | 已有 | 检查禁言/拉黑 |
| 功能开关 | GET /feature-switch | 已有 | 功能开关配置 |
| 帮助中心 | GET /help/categories | 已有 | 文章分类 |
| 帮助中心 | GET /help/articles | 已有 | 文章列表 |
| 客服配置 | GET /shop/customer-service | 待确认 | 微信客服配置 |

## Architecture

### 系统架构图

```mermaid
graph TB
    subgraph 微信小程序
        MP_Pages[页面层 Pages]
        MP_Components[组件层 Components]
        MP_Services[服务层 Services]
        MP_Store[状态管理 MobX Store]
        MP_Utils[工具层 Utils]
    end
    
    subgraph Go后端 tenant-backend
        API[API Handler层]
        Service[Service业务层]
        Repository[Repository数据层]
        WS[WebSocket服务]
    end
    
    subgraph 数据存储
        PG[(PostgreSQL)]
        Redis[(Redis Cache)]
        OSS[(阿里云OSS)]
    end
    
    subgraph 第三方服务
        WX_API[微信API]
        WX_PAY[微信支付]
        WX_CS[微信客服]
    end
    
    MP_Pages --> MP_Components
    MP_Pages --> MP_Store
    MP_Components --> MP_Store
    MP_Store --> MP_Services
    MP_Services --> MP_Utils
    MP_Services --> API
    MP_Services --> WS
    
    API --> Service
    Service --> Repository
    Repository --> PG
    Repository --> Redis
    
    MP_Services --> WX_API
    MP_Services --> WX_PAY
    MP_Services --> WX_CS
    MP_Services --> OSS
```

### 小程序目录结构

```
miniprogram/
├── app.js                    # 小程序入口
├── app.json                  # 全局配置
├── app.wxss                  # 全局样式
├── sitemap.json              # 搜索配置
├── project.config.json       # 项目配置
│
├── pages/                    # 主包页面
│   ├── index/               # 首页
│   ├── category/            # 分类
│   ├── cart/                # 购物车
│   ├── user/                # 用户中心
│   └── login/               # 登录
│
├── packageLive/             # 直播分包
│   ├── pages/
│   │   ├── list/            # 直播列表
│   │   ├── room/            # 直播间
│   │   └── playback/        # 回放
│   └── components/          # 直播组件
│
├── packageGoods/            # 商品分包
│   ├── pages/
│   │   ├── list/            # 商品列表
│   │   ├── detail/          # 商品详情
│   │   └── search/          # 搜索
│   └── components/
│
├── packageOrder/            # 订单分包
│   ├── pages/
│   │   ├── confirm/         # 确认订单
│   │   ├── list/            # 订单列表
│   │   ├── detail/          # 订单详情
│   │   └── refund/          # 退款
│   └── components/
│
├── packageUser/             # 用户分包
│   ├── pages/
│   │   ├── address/         # 地址管理
│   │   ├── coupon/          # 优惠券
│   │   ├── collection/      # 收藏
│   │   ├── promoter/        # 分销
│   │   ├── profile/         # 个人资料
│   │   ├── help/            # 帮助中心
│   │   └── feedback/        # 意见反馈
│   └── components/
│
├── components/              # 公共组件
│   ├── common/              # 通用组件
│   │   ├── navbar/
│   │   ├── loading/
│   │   ├── empty/
│   │   └── skeleton/
│   ├── business/            # 业务组件
│   │   ├── product-card/
│   │   ├── sku-selector/
│   │   └── coupon-card/
│   └── diy/                 # DIY装修组件
│       ├── banner/
│       ├── product-list/
│       ├── category-nav/
│       └── notice/
│
├── services/                # API服务层
│   ├── request.js           # 请求封装
│   ├── auth.js              # 认证服务
│   ├── product.js           # 商品服务
│   ├── order.js             # 订单服务
│   ├── live.js              # 直播服务
│   ├── user.js              # 用户服务
│   └── feedback.js          # 反馈服务
│
├── store/                   # MobX状态管理
│   ├── index.js             # Store入口
│   ├── user.js              # 用户状态
│   ├── cart.js              # 购物车状态
│   ├── featureSwitch.js     # 功能开关
│   └── shop.js              # 店铺配置
│
├── utils/                   # 工具函数
│   ├── util.js              # 通用工具
│   ├── validate.js          # 验证函数
│   ├── format.js            # 格式化函数
│   ├── storage.js           # 存储封装
│   └── websocket.js         # WebSocket封装
│
├── config/                  # 配置文件
│   ├── api.js               # API地址配置
│   └── constants.js         # 常量定义
│
└── assets/                  # 静态资源
    ├── images/
    └── icons/
```

## Components and Interfaces

### 核心服务接口

#### 1. 请求服务 (services/request.js)

```javascript
// 请求配置
const config = {
  baseURL: 'https://api.example.com/api/v1',
  timeout: 30000
}

// 请求方法
function request(options) {
  return new Promise((resolve, reject) => {
    const token = wx.getStorageSync('token')
    wx.request({
      url: config.baseURL + options.url,
      method: options.method || 'GET',
      data: options.data,
      header: {
        'Content-Type': 'application/json',
        'Authorization': token ? `Bearer ${token}` : ''
      },
      timeout: config.timeout,
      success: (res) => {
        if (res.statusCode === 200) {
          resolve(res.data)
        } else if (res.statusCode === 401) {
          // Token过期，跳转登录
          wx.navigateTo({ url: '/pages/login/index' })
          reject(new Error('未登录'))
        } else {
          reject(new Error(res.data?.message || '请求失败'))
        }
      },
      fail: reject
    })
  })
}

// 导出方法
const get = (url, data) => request({ url, method: 'GET', data })
const post = (url, data) => request({ url, method: 'POST', data })
const put = (url, data) => request({ url, method: 'PUT', data })
const del = (url, data) => request({ url, method: 'DELETE', data })
```

#### 2. WebSocket服务 (utils/websocket.js)

```javascript
class WebSocketClient {
  constructor(url) {
    this.url = url
    this.socketTask = null
    this.isConnected = false
    this.reconnectTimer = null
    this.heartbeatTimer = null
    this.listeners = new Map()
  }
  
  connect(token) {
    this.socketTask = wx.connectSocket({
      url: `${this.url}?token=${token}`,
      success: () => console.log('WebSocket connecting...')
    })
    
    this.socketTask.onOpen(() => {
      this.isConnected = true
      this.startHeartbeat()
    })
    
    this.socketTask.onMessage((res) => {
      const data = JSON.parse(res.data)
      this.emit(data.type, data)
    })
    
    this.socketTask.onClose(() => {
      this.isConnected = false
      this.stopHeartbeat()
      this.scheduleReconnect()
    })
  }
  
  send(type, data) {
    if (this.isConnected) {
      this.socketTask.send({ data: JSON.stringify({ type, ...data }) })
    }
  }
  
  on(event, callback) {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, [])
    }
    this.listeners.get(event).push(callback)
  }
  
  emit(event, data) {
    const callbacks = this.listeners.get(event) || []
    callbacks.forEach(cb => cb(data))
  }
  
  startHeartbeat() {
    this.heartbeatTimer = setInterval(() => {
      this.send('ping', {})
    }, 30000)
  }
  
  stopHeartbeat() {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer)
    }
  }
  
  scheduleReconnect() {
    if (this.reconnectTimer) return
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null
      const token = wx.getStorageSync('token')
      if (token) this.connect(token)
    }, 3000)
  }
  
  close() {
    this.stopHeartbeat()
    if (this.socketTask) {
      this.socketTask.close()
    }
  }
}
```

#### 3. MobX Store (store/user.js)

```javascript
import { observable, action } from 'mobx-miniprogram'

export const userStore = observable({
  // 状态
  userInfo: null,
  isLoggedIn: false,
  token: '',
  
  // 计算属性
  get nickname() {
    return this.userInfo?.nickname || '未登录'
  },
  
  // Actions
  setUserInfo: action(function(info) {
    this.userInfo = info
    this.isLoggedIn = !!info
  }),
  
  setToken: action(function(token) {
    this.token = token
    wx.setStorageSync('token', token)
  }),
  
  logout: action(function() {
    this.userInfo = null
    this.isLoggedIn = false
    this.token = ''
    wx.removeStorageSync('token')
    wx.removeStorageSync('userInfo')
  }),
  
  // 初始化
  init: action(function() {
    const token = wx.getStorageSync('token')
    const userInfo = wx.getStorageSync('userInfo')
    if (token && userInfo) {
      this.token = token
      this.userInfo = userInfo
      this.isLoggedIn = true
    }
  })
})
```

### 页面组件接口

#### 直播间页面 (packageLive/pages/room/room.js)

```javascript
Page({
  data: {
    roomId: '',
    roomInfo: {},
    loading: true,
    isMuted: false,
    isLiked: false,
    danmakuList: [],
    productList: [],
    explainingProduct: null,
    showProductList: false,
    // 红包相关
    showRedPacketRain: false,
    activeRedPackets: [],
    // RTC相关
    rtcEnabled: false,
    // 用户状态
    isMutedByAnchor: false,
    isBanned: false
  },
  
  // WebSocket实例
  ws: null,
  
  onLoad(options) {
    this.setData({ roomId: options.room_id || options.id })
    this.checkUserStatus()
  },
  
  async checkUserStatus() {
    // 检查用户是否被拉黑
    const status = await liveService.checkUserStatus(this.data.roomId)
    if (status.is_banned) {
      wx.showToast({ title: '您已被拉黑，无法进入直播间', icon: 'none' })
      setTimeout(() => wx.navigateBack(), 1500)
      return
    }
    this.setData({ isMutedByAnchor: status.is_muted })
    this.initRoom()
  },
  
  async initRoom() {
    try {
      const [roomInfo, products] = await Promise.all([
        liveService.getRoomDetail(this.data.roomId),
        liveService.getRoomProducts(this.data.roomId)
      ])
      this.setData({ roomInfo, productList: products, loading: false })
      this.connectWebSocket()
      await liveService.enterRoom(this.data.roomId)
    } catch (e) {
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },
  
  connectWebSocket() {
    const token = wx.getStorageSync('token')
    this.ws = new WebSocketClient(`wss://api.example.com/ws/live/${this.data.roomId}`)
    this.ws.connect(token)
    
    this.ws.on('danmaku', (msg) => this.addDanmaku(msg))
    this.ws.on('like', (msg) => this.handleLike(msg))
    this.ws.on('product_explain', (msg) => this.handleProductExplain(msg))
    this.ws.on('red_packet', (msg) => this.handleRedPacket(msg))
    this.ws.on('room_end', () => this.handleRoomEnd())
    this.ws.on('user_muted', () => this.setData({ isMutedByAnchor: true }))
  },
  
  // ... 其他方法
})
```

## Data Models

### 小程序端数据模型

#### 用户信息
```typescript
interface UserInfo {
  id: string
  nickname: string
  avatar: string
  phone: string
  gender: number  // 0-保密 1-男 2-女
  level: number
  is_promoter: boolean
  promoter_level: number
}
```

#### 商品信息
```typescript
interface Product {
  id: string
  name: string
  image: string
  images: string[]
  price: number
  original_price: number
  stock: number
  sales: number
  category_id: string
  description: string
  specs: ProductSpec[]
  skus: ProductSku[]
}

interface ProductSpec {
  name: string
  values: string[]
}

interface ProductSku {
  id: string
  spec_values: string[]
  price: number
  stock: number
  image: string
}
```

#### 订单信息
```typescript
interface Order {
  id: string
  order_no: string
  status: OrderStatus
  total_amount: number
  pay_amount: number
  freight_amount: number
  discount_amount: number
  items: OrderItem[]
  address: Address
  created_at: string
  paid_at: string
  shipped_at: string
  completed_at: string
}

type OrderStatus = 'pending_payment' | 'pending_shipment' | 'shipped' | 'completed' | 'cancelled' | 'refunding'
```

#### 直播间信息
```typescript
interface LiveRoom {
  id: string
  name: string
  cover: string
  status: 'pending' | 'live' | 'ended'
  play_url: string
  anchor_id: string
  anchor_name: string
  anchor_avatar: string
  view_count: number
  like_count: number
  enable_playback: boolean
  features: {
    enable_marquee: boolean
    enable_sign_in: boolean
    enable_rtc: boolean
  }
  marquee: {
    content: string
    speed: number
    color: string
  }
}
```

#### 意见反馈
```typescript
interface Feedback {
  id: string
  type: 'suggestion' | 'bug' | 'complaint' | 'other'
  content: string
  images: string[]
  contact: string
  status: 'pending' | 'processing' | 'replied' | 'closed'
  reply_content: string
  replied_at: string
  created_at: string
}
```

#### 分销推广
```typescript
// 推广员信息
interface PromoterInfo {
  id: string
  user_id: string
  level: number
  level_name: string
  status: 'pending' | 'approved' | 'rejected'
  total_commission: number      // 累计佣金
  pending_commission: number    // 待结算佣金
  available_commission: number  // 可提现佣金
  withdrawn_commission: number  // 已提现佣金
  team_count: number           // 团队人数
  direct_count: number         // 直推人数
  indirect_count: number       // 间推人数
  invite_code: string          // 邀请码
  created_at: string
}

// 佣金记录
interface CommissionRecord {
  id: string
  order_id: string
  order_no: string
  product_name: string
  order_amount: number
  commission_rate: number
  commission_amount: number
  from_user_id: string
  from_user_name: string
  level: number                // 1-直推 2-间推
  status: 'pending' | 'settled' | 'cancelled'
  settled_at: string
  created_at: string
}

// 团队成员
interface TeamMember {
  id: string
  user_id: string
  nickname: string
  avatar: string
  phone: string
  level: number                // 1-直推 2-间推
  order_count: number
  order_amount: number
  commission_amount: number
  joined_at: string
}

// 提现记录
interface WithdrawRecord {
  id: string
  amount: number
  status: 'pending' | 'approved' | 'rejected' | 'completed'
  reject_reason: string
  completed_at: string
  created_at: string
}

// 分销配置
interface DistributionConfig {
  enabled: boolean
  min_withdraw_amount: number  // 最低提现金额
  commission_rate_level1: number  // 一级佣金比例
  commission_rate_level2: number  // 二级佣金比例
  auto_become_promoter: boolean   // 是否自动成为推广员
  need_apply: boolean             // 是否需要申请
}
```

### 后端新增API

#### 意见反馈API

```go
// POST /api/v1/feedbacks - 提交反馈
type CreateFeedbackRequest struct {
    Type    string   `json:"type" validate:"required,oneof=suggestion bug complaint other"`
    Content string   `json:"content" validate:"required,max=1000"`
    Images  []string `json:"images" validate:"max=9"`
    Contact string   `json:"contact" validate:"max=50"`
}

// GET /api/v1/feedbacks - 获取反馈列表
type FeedbackListResponse struct {
    Total   int64      `json:"total"`
    Page    int        `json:"page"`
    PerPage int        `json:"per_page"`
    Data    []Feedback `json:"data"`
}

// GET /api/v1/feedbacks/:id - 获取反馈详情
```

#### 分销推广API（已有后端实现，小程序端对接）

```go
// GET /api/v1/user/promoter/info - 获取推广员信息
type PromoterInfoResponse struct {
    ID                  string  `json:"id"`
    Level               int     `json:"level"`
    LevelName           string  `json:"level_name"`
    Status              string  `json:"status"`
    TotalCommission     float64 `json:"total_commission"`
    PendingCommission   float64 `json:"pending_commission"`
    AvailableCommission float64 `json:"available_commission"`
    WithdrawnCommission float64 `json:"withdrawn_commission"`
    TeamCount           int     `json:"team_count"`
    DirectCount         int     `json:"direct_count"`
    IndirectCount       int     `json:"indirect_count"`
    InviteCode          string  `json:"invite_code"`
}

// POST /api/v1/user/promoter/apply - 申请成为推广员
type ApplyPromoterRequest struct {
    Name       string `json:"name" validate:"required"`
    Phone      string `json:"phone" validate:"required"`
    InviteCode string `json:"invite_code"`
}

// GET /api/v1/user/promoter/commissions - 佣金列表
type CommissionListResponse struct {
    Total   int64              `json:"total"`
    Page    int                `json:"page"`
    PerPage int                `json:"per_page"`
    Data    []CommissionRecord `json:"data"`
}

// GET /api/v1/user/promoter/team - 团队列表
type TeamListResponse struct {
    Total   int64        `json:"total"`
    Page    int          `json:"page"`
    PerPage int          `json:"per_page"`
    Data    []TeamMember `json:"data"`
}

// POST /api/v1/user/promoter/withdraw - 申请提现
type WithdrawRequest struct {
    Amount float64 `json:"amount" validate:"required,gt=0"`
}

// GET /api/v1/user/promoter/withdraws - 提现记录
type WithdrawListResponse struct {
    Total   int64            `json:"total"`
    Page    int              `json:"page"`
    PerPage int              `json:"per_page"`
    Data    []WithdrawRecord `json:"data"`
}

// GET /api/v1/user/promoter/poster - 生成推广海报
type PosterResponse struct {
    URL string `json:"url"`
}

// GET /api/v1/distribution/config - 获取分销配置
type DistributionConfigResponse struct {
    Enabled             bool    `json:"enabled"`
    MinWithdrawAmount   float64 `json:"min_withdraw_amount"`
    CommissionRateL1    float64 `json:"commission_rate_level1"`
    CommissionRateL2    float64 `json:"commission_rate_level2"`
    AutoBecomePromoter  bool    `json:"auto_become_promoter"`
    NeedApply           bool    `json:"need_apply"`
}
```

### 分享追踪机制

分享追踪用于记录用户通过分享链接进入小程序的来源，支持分销佣金计算和数据统计。

#### 分享参数设计

```javascript
// 分享时携带推广员ID
onShareAppMessage() {
  const promoterId = userStore.promoterId || ''
  return {
    title: '商品标题',
    path: `/pages/goods/detail?id=${productId}&spread_id=${promoterId}`,
    imageUrl: productImage
  }
}

// 分享到朋友圈
onShareTimeline() {
  const promoterId = userStore.promoterId || ''
  return {
    title: '商品标题',
    query: `id=${productId}&spread_id=${promoterId}`,
    imageUrl: productImage
  }
}
```

#### 分享追踪流程

```mermaid
sequenceDiagram
    participant A as 推广员A
    participant B as 新用户B
    participant MP as 小程序
    participant API as 后端API
    
    A->>MP: 分享商品(携带spread_id)
    B->>MP: 点击分享链接进入
    MP->>MP: 解析spread_id参数
    MP->>API: 登录/注册(携带spread_id)
    API->>API: 绑定推广关系
    B->>MP: 下单购买
    MP->>API: 创建订单(携带spread_id)
    API->>API: 计算并记录佣金
```

#### 分享追踪数据模型

```typescript
// 分享记录
interface ShareRecord {
  id: string
  promoter_id: string      // 推广员ID
  share_type: 'product' | 'live' | 'page'  // 分享类型
  target_id: string        // 目标ID（商品ID/直播间ID等）
  share_channel: 'friend' | 'timeline' | 'qrcode'  // 分享渠道
  click_count: number      // 点击次数
  order_count: number      // 产生订单数
  order_amount: number     // 订单金额
  commission_amount: number // 产生佣金
  created_at: string
}

// 推广关系
interface SpreadRelation {
  id: string
  user_id: string          // 被推广用户ID
  spread_id: string        // 推广员ID
  spread_level: number     // 推广层级 1-直推 2-间推
  bind_time: string        // 绑定时间
  source: 'share' | 'qrcode' | 'invite_code'  // 来源
}
```

#### 分享追踪API

```go
// POST /api/v1/user/bind-spread - 绑定推广关系
type BindSpreadRequest struct {
    SpreadID string `json:"spread_id" validate:"required"`
    Source   string `json:"source" validate:"required,oneof=share qrcode invite_code"`
}

// GET /api/v1/user/promoter/share-stats - 分享统计
type ShareStatsResponse struct {
    TotalShares     int     `json:"total_shares"`
    TotalClicks     int     `json:"total_clicks"`
    TotalOrders     int     `json:"total_orders"`
    TotalAmount     float64 `json:"total_amount"`
    TotalCommission float64 `json:"total_commission"`
}

// POST /api/v1/share/record - 记录分享行为
type RecordShareRequest struct {
    ShareType    string `json:"share_type" validate:"required"`
    TargetID     string `json:"target_id" validate:"required"`
    ShareChannel string `json:"share_channel" validate:"required"`
}
```

#### 小程序端分享工具 (utils/share.js)

```javascript
// 获取分享参数
function getShareParams(path) {
  const promoterId = getApp().globalData.promoterId || ''
  
  if (!promoterId) {
    return { path, query: '' }
  }
  
  // 解析现有参数
  const [basePath, queryString] = path.split('?')
  const params = new URLSearchParams(queryString || '')
  params.set('spread_id', promoterId)
  
  return {
    path: `${basePath}?${params.toString()}`,
    query: params.toString()
  }
}

// 解析分享参数并绑定关系
async function handleShareParams(options) {
  const spreadId = options.spread_id || options.spreadId
  
  if (spreadId && spreadId !== getApp().globalData.userId) {
    // 存储到本地，登录后绑定
    wx.setStorageSync('pending_spread_id', spreadId)
    
    // 如果已登录，立即绑定
    if (getApp().globalData.isLoggedIn) {
      await bindSpreadRelation(spreadId, 'share')
    }
  }
}

// 绑定推广关系
async function bindSpreadRelation(spreadId, source) {
  try {
    await post('/user/bind-spread', { spread_id: spreadId, source })
    wx.removeStorageSync('pending_spread_id')
  } catch (e) {
    console.error('Bind spread failed:', e)
  }
}

// 登录后检查待绑定的推广关系
async function checkPendingSpread() {
  const spreadId = wx.getStorageSync('pending_spread_id')
  if (spreadId) {
    await bindSpreadRelation(spreadId, 'share')
  }
}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Token Storage After Authentication
*For any* successful authentication response containing a valid JWT token, storing the token and then retrieving it from storage should return the same token value.
**Validates: Requirements 2.4**

### Property 2: Cart Total Calculation
*For any* shopping cart with items, the total price should equal the sum of (item price × quantity) for all selected items.
**Validates: Requirements 6.2, 6.3**

### Property 3: Unavailable Item Exclusion
*For any* cart containing unavailable items, the checkout total should exclude all unavailable items and only include available selected items.
**Validates: Requirements 6.6**

### Property 4: Muted User Message Restriction
*For any* user who is muted in a live room, attempting to send a message should be rejected and the message should not appear in the chat list.
**Validates: Requirements 11.8**

### Property 5: Banned User Room Access Restriction
*For any* user who is globally banned by tenant, attempting to enter any live room should be rejected with appropriate error message.
**Validates: Requirements 11.9**

### Property 6: Cache Read-Through Consistency
*For any* data request, if the data exists in cache, the returned value should be identical to what would be returned from database query.
**Validates: Requirements 25.1, 25.2**

### Property 7: Cache Invalidation on Modification
*For any* data modification operation, the corresponding cache entry should be invalidated, and subsequent reads should return the updated value.
**Validates: Requirements 25.3**

### Property 8: Review Mode Feature Hiding
*For any* feature switch configuration with review_mode=true, the live streaming and distribution features should be hidden regardless of their individual enable flags.
**Validates: Requirements 28.2, 28.3, 28.4**

### Property 9: Feature Switch Page Access Control
*For any* disabled feature (enable_xxx=false), attempting to access related pages should display "该功能暂未开放" message and navigate back.
**Validates: Requirements 28.5, 28.7, 28.8, 28.9**

### Property 10: Feedback Submission Round Trip
*For any* valid feedback submission, creating the feedback and then retrieving it by ID should return the same content, type, and images.
**Validates: Requirements 29.2, 29.3, 29.4, 29.5**

### Property 11: DIY Component Rendering
*For any* valid DIY page configuration, all configured components should be rendered in the correct order with their specified properties.
**Validates: Requirements 3.2**

### Property 12: Commission Calculation Consistency
*For any* order with a valid promoter referral, the commission amount should equal order_amount × commission_rate for the corresponding level (direct or indirect).
**Validates: Requirements 23.4**

### Property 13: Withdrawal Amount Validation
*For any* withdrawal request, the requested amount should not exceed the available commission balance and should meet the minimum withdrawal threshold.
**Validates: Requirements 23.5**

### Property 14: Promoter Referral Code Uniqueness
*For any* promoter, the generated invite code should be unique across all promoters in the tenant.
**Validates: Requirements 23.3**

### Property 15: Share Tracking Binding
*For any* user entering via share link with spread_id, if the user is not already bound to a promoter, the spread relation should be created with the correct spread_id and level.
**Validates: Requirements 23.3, 23.4**

### Property 16: Share Commission Attribution
*For any* order placed by a user with a bound spread relation, the commission should be attributed to the correct promoter(s) based on the spread level (direct/indirect).
**Validates: Requirements 23.4**



## Error Handling

### 小程序端错误处理

#### 网络请求错误
```javascript
// services/request.js
function handleError(error, options) {
  const { showError = true } = options
  
  if (error.statusCode === 401) {
    // Token过期，清除登录状态并跳转
    userStore.logout()
    wx.navigateTo({ url: '/pages/login/index' })
    return
  }
  
  if (error.statusCode === 403) {
    // 权限不足
    if (showError) {
      wx.showToast({ title: '权限不足', icon: 'none' })
    }
    return
  }
  
  if (error.statusCode === 404) {
    // 资源不存在
    if (showError) {
      wx.showToast({ title: '资源不存在', icon: 'none' })
    }
    return
  }
  
  if (error.statusCode >= 500) {
    // 服务器错误
    if (showError) {
      wx.showToast({ title: '服务器繁忙，请稍后重试', icon: 'none' })
    }
    return
  }
  
  // 网络错误
  if (error.errMsg?.includes('timeout')) {
    if (showError) {
      wx.showToast({ title: '网络超时，请检查网络', icon: 'none' })
    }
    return
  }
  
  // 其他错误
  if (showError) {
    wx.showToast({ title: error.message || '请求失败', icon: 'none' })
  }
}
```

#### WebSocket错误处理
```javascript
// utils/websocket.js
class WebSocketClient {
  handleError(error) {
    console.error('WebSocket error:', error)
    this.isConnected = false
    this.scheduleReconnect()
  }
  
  scheduleReconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('Max reconnect attempts reached')
      this.emit('max_reconnect', {})
      return
    }
    
    this.reconnectAttempts++
    const delay = Math.min(1000 * Math.pow(2, this.reconnectAttempts), 30000)
    
    this.reconnectTimer = setTimeout(() => {
      this.connect()
    }, delay)
  }
}
```

### 后端错误处理

#### 统一错误响应格式
```go
type ErrorResponse struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details any    `json:"details,omitempty"`
}

// 错误码定义
const (
    ErrCodeInvalidRequest   = "INVALID_REQUEST"
    ErrCodeUnauthorized     = "UNAUTHORIZED"
    ErrCodeForbidden        = "FORBIDDEN"
    ErrCodeNotFound         = "NOT_FOUND"
    ErrCodeConflict         = "CONFLICT"
    ErrCodeInternalError    = "INTERNAL_ERROR"
    ErrCodeUserMuted        = "USER_MUTED"
    ErrCodeUserBanned       = "USER_BANNED"
    ErrCodeFeatureDisabled  = "FEATURE_DISABLED"
)
```

## Testing Strategy

### 单元测试

#### 小程序端
- 使用 miniprogram-simulate 进行组件测试
- 测试工具函数（格式化、验证等）
- 测试 Store 的 action 和计算属性

#### 后端
- 使用 Go 标准测试框架
- 测试 Service 层业务逻辑
- 测试 Repository 层数据操作
- 使用 testcontainers 进行集成测试

### 属性测试

使用 gopter (Go) 进行属性测试，验证核心业务逻辑：

```go
// 示例：购物车总价计算属性测试
func TestCartTotalCalculation(t *testing.T) {
    properties := gopter.NewProperties(gopter.DefaultTestParameters())
    
    properties.Property("cart total equals sum of selected items", prop.ForAll(
        func(items []CartItem) bool {
            cart := NewCart(items)
            expectedTotal := decimal.Zero
            for _, item := range items {
                if item.Selected && item.Available {
                    expectedTotal = expectedTotal.Add(item.Price.Mul(decimal.NewFromInt(int64(item.Quantity))))
                }
            }
            return cart.CalculateTotal().Equal(expectedTotal)
        },
        genCartItems(),
    ))
    
    properties.TestingRun(t)
}
```

### 集成测试

- API 端到端测试
- WebSocket 连接测试
- 缓存一致性测试
- 功能开关测试

### 测试覆盖要求

- 单元测试覆盖率 > 70%
- 核心业务逻辑 100% 覆盖
- 所有属性测试运行 100 次迭代

## Performance Considerations

### 小程序性能优化

1. **分包加载**
   - 主包 < 2MB
   - 按功能模块分包
   - 预加载关键分包

2. **setData 优化**
   - 最小化数据更新
   - 批量更新
   - 避免深层嵌套数据

3. **图片优化**
   - 使用 CDN
   - 懒加载
   - 适当压缩

4. **列表优化**
   - 虚拟列表
   - 分页加载
   - 骨架屏

### 后端性能优化

1. **Redis 缓存**
   - 热点数据缓存
   - 合理设置 TTL
   - 缓存预热

2. **数据库优化**
   - 索引优化
   - 查询优化
   - 连接池配置

3. **API 优化**
   - 响应压缩
   - 分页限制
   - 限流保护

## Security Considerations

### 小程序端安全

1. **数据存储**
   - 敏感数据不存本地
   - Token 安全存储
   - 定期清理缓存

2. **网络安全**
   - HTTPS 通信
   - 请求签名
   - 防重放攻击

### 后端安全

1. **认证授权**
   - JWT Token 验证
   - 权限检查
   - 租户隔离

2. **输入验证**
   - 参数校验
   - SQL 注入防护
   - XSS 防护

3. **限流保护**
   - API 限流
   - 防刷机制
   - 黑名单
