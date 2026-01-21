# Design Document - 直播中控台功能修复与优化

## Overview

本设计文档针对直播中控台存在的问题进行修复和优化，主要包括：
1. 修复在线人数和在线列表不显示的问题
2. 修复销售数据不显示的问题
3. 优化商品讲解消息推送机制
4. 实现商品切换实时更新
5. 优化商品上架与讲解状态的关联逻辑
6. 完善禁言和拉黑功能

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         前端 (Tenant Web)                                │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────────────┐  │
│  │  在线/离线列表   │  │   禁言/拉黑列表  │  │    商品管理面板         │  │
│  └────────┬────────┘  └────────┬────────┘  └───────────┬─────────────┘  │
│           │                    │                       │                │
│           └────────────────────┼───────────────────────┘                │
│                                │                                        │
│                    ┌───────────▼───────────┐                            │
│                    │   WebSocket Client    │                            │
│                    └───────────┬───────────┘                            │
└────────────────────────────────┼────────────────────────────────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │      WebSocket Hub      │
                    │  (实时连接管理中心)      │
                    └────────────┬────────────┘
                                 │
┌────────────────────────────────┼────────────────────────────────────────┐
│                         后端 (Tenant Backend)                           │
│  ┌─────────────────┐  ┌───────▼───────┐  ┌─────────────────────────┐   │
│  │ LiveScreenHandler│  │ WebSocketHandler│ │ RoomProductHandler     │   │
│  └────────┬────────┘  └───────┬───────┘  └───────────┬─────────────┘   │
│           │                   │                      │                  │
│  ┌────────▼────────┐  ┌───────▼───────┐  ┌──────────▼──────────┐      │
│  │LiveScreenService│  │   Hub Service  │  │RoomProductService   │      │
│  └────────┬────────┘  └───────┬───────┘  └──────────┬──────────┘      │
│           │                   │                      │                  │
│  ┌────────▼───────────────────▼──────────────────────▼──────────┐      │
│  │                    Repository Layer                           │      │
│  │  LiveScreenRepo │ RoomUsersRepo │ RoomUserStatusesRepo        │      │
│  └────────────────────────────┬─────────────────────────────────┘      │
└───────────────────────────────┼─────────────────────────────────────────┘
                                │
                    ┌───────────▼───────────┐
                    │      PostgreSQL       │
                    │  ┌─────────────────┐  │
                    │  │   room_users    │  │
                    │  │room_user_statuses│ │
                    │  │  room_products  │  │
                    │  │   live_rooms    │  │
                    │  └─────────────────┘  │
                    └───────────────────────┘
```

## Components and Interfaces

### 1. WebSocket Hub 增强

**文件**: `tenant-backend/pkg/websocket/hub.go`

增强Hub以支持：
- 用户连接时记录到room_users表
- 用户断开时更新在线状态
- 获取指定房间的在线用户列表
- 检查用户是否被禁言或拉黑

```go
// 新增接口
type Hub interface {
    // 获取房间在线用户列表
    GetRoomOnlineUsers(tenantID, roomID string) []*OnlineUser
    // 检查用户是否可以连接
    CanUserConnect(tenantID, roomID, userID string) (bool, string)
    // 检查用户是否可以发送消息
    CanUserSendMessage(tenantID, roomID, userID string) (bool, string)
    // 强制断开用户连接
    DisconnectUser(tenantID, roomID, userID string)
}

type OnlineUser struct {
    UserID   string
    Nickname string
    Avatar   string
    JoinedAt time.Time
}
```

### 2. LiveScreen Handler 增强

**文件**: `tenant-backend/internal/tenant/handler/live_screen_handler.go`

新增/修改接口：
- `GET /api/v1/operator/live-screen/:room_id/online-count` - 获取实时在线人数
- `GET /api/v1/operator/live-screen/:room_id/users` - 获取用户列表（支持status参数：online/offline/muted/banned）
- `POST /api/v1/operator/live-screen/:room_id/users/:user_id/mute` - 禁言用户
- `DELETE /api/v1/operator/live-screen/:room_id/users/:user_id/mute` - 解除禁言
- `POST /api/v1/operator/live-screen/:room_id/users/:user_id/ban` - 拉黑用户
- `DELETE /api/v1/operator/live-screen/:room_id/users/:user_id/ban` - 解除拉黑

### 3. RoomProduct Handler 增强

**文件**: `tenant-backend/internal/tenant/handler/room_product_handler.go`

修改逻辑：
- `RemoveFromCart` - 移出购物袋时自动取消讲解状态
- `SetExplaining` - 讲解前检查商品是否在购物袋中

### 4. WebSocket 消息类型

```go
// 消息类型定义
const (
    MsgTypeOnlineCount    = "online_count"      // 在线人数更新
    MsgTypeUserJoin       = "user_join"         // 用户加入
    MsgTypeUserLeave      = "user_leave"        // 用户离开
    MsgTypeSalesUpdate    = "sales_update"      // 销售数据更新
    MsgTypeProductExplain = "product_explain"   // 开始讲解商品
    MsgTypeProductExplainEnd = "product_explain_end" // 结束讲解
    MsgTypeProductUpdate  = "product_update"    // 商品列表更新
    MsgTypeUserMuted      = "user_muted"        // 用户被禁言
    MsgTypeUserUnmuted    = "user_unmuted"      // 用户解除禁言
    MsgTypeUserBanned     = "user_banned"       // 用户被拉黑
    MsgTypeUserUnbanned   = "user_unbanned"     // 用户解除拉黑
)
```

## Data Models

### room_users 表结构

```sql
CREATE TABLE IF NOT EXISTS {schema}.room_users (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    is_online BOOLEAN DEFAULT true,
    province VARCHAR(50),
    city VARCHAR(50),
    device_type VARCHAR(20),
    joined_at TIMESTAMP DEFAULT NOW(),
    left_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(room_id, member_id)
);

CREATE INDEX idx_room_users_room_online ON {schema}.room_users(room_id, is_online);
```

### room_user_statuses 表结构（已废弃，改用全局表）

### user_mute_records 表结构（全局禁言）

```sql
CREATE TABLE IF NOT EXISTS public.user_mute_records (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    duration_type VARCHAR(20) NOT NULL, -- '10min', '30min', '1hour', '24hour', 'permanent'
    muted_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP, -- NULL表示永久禁言
    reason VARCHAR(500),
    operator_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, member_id)
);

CREATE INDEX idx_user_mute_records_tenant ON public.user_mute_records(tenant_id);
CREATE INDEX idx_user_mute_records_expires ON public.user_mute_records(expires_at);
```

### user_ban_records 表结构（全局拉黑）

```sql
CREATE TABLE IF NOT EXISTS public.user_ban_records (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    banned_at TIMESTAMP DEFAULT NOW(),
    reason VARCHAR(500),
    operator_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, member_id)
);

CREATE INDEX idx_user_ban_records_tenant ON public.user_ban_records(tenant_id);
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 在线人数与WebSocket连接数一致性
*For any* 直播间，查询返回的在线人数应等于WebSocket Hub中该房间的实际连接数
**Validates: Requirements 1.1, 1.3**

### Property 2: 销售数据计算正确性
*For any* 直播间和订单集合，返回的销售金额应等于该直播间所有已支付订单的金额总和，订单数量应等于已支付订单的数量
**Validates: Requirements 2.1, 2.4**

### Property 3: 商品讲解消息完整性
*For any* 商品讲解操作，推送的消息应包含商品ID、名称、图片、价格等必要字段，且所有在线用户都应收到该消息
**Validates: Requirements 3.1, 3.2**

### Property 4: 商品状态变更消息推送
*For any* 商品状态变更（加入购物袋、移出购物袋、开始讲解、结束讲解），系统应通过WebSocket推送相应的更新消息
**Validates: Requirements 4.1, 4.2, 4.3, 4.4**

### Property 5: 单一讲解约束
*For any* 直播间，在任意时刻最多只有一个商品处于讲解状态（is_explaining=true）
**Validates: Requirements 5.2**

### Property 6: 上车自动讲解
*For any* 商品加入购物袋操作，该商品应自动开始讲解（is_explaining=true），同时之前讲解的商品应结束讲解
**Validates: Requirements 5.1, 5.2**

### Property 7: 下架与讲解状态联动
*For any* 商品移出购物袋操作，如果该商品正在讲解，其is_explaining字段应自动变为false
**Validates: Requirements 5.3, 5.4**

### Property 8: 手动讲解前置条件约束
*For any* 手动讲解操作，如果商品不在购物袋中（in_cart=false），操作应被拒绝并返回错误
**Validates: Requirements 5.9**

### Property 9: 新用户讲解状态同步
*For any* 新用户进入直播间，如果当前有商品正在讲解，用户应立即收到该商品的讲解消息
**Validates: Requirements 5.8**

### Property 10: 用户连接状态同步
*For any* WebSocket连接建立，room_users表应有对应记录且is_online=true；连接断开后，is_online应变为false
**Validates: Requirements 6.1, 6.2**

### Property 11: 离线用户列表正确性
*For any* 离线用户列表查询，返回的用户应全部满足is_online=false，且包含昵称、头像、最后在线时间字段
**Validates: Requirements 7.1, 7.4**

### Property 12: 禁言功能完整性
*For any* 禁言操作，user_mute_records表应有对应记录；被禁言用户在任何直播间发送消息应被拒绝；禁言到期后记录应自动失效；解除禁言后记录应被删除
**Validates: Requirements 8.1, 8.4, 8.6, 8.8**

### Property 13: 拉黑功能完整性
*For any* 拉黑操作，user_ban_records表应有对应记录；被拉黑用户尝试连接任何直播间应被拒绝；当前在线的被拉黑用户应被立即踢出；解除拉黑后记录应被删除
**Validates: Requirements 9.1, 9.2, 9.3, 9.5**

## Error Handling

### WebSocket 连接错误
- 连接失败时返回具体错误原因（被拉黑、房间不存在等）
- 客户端应实现自动重连机制，指数退避策略

### 数据库操作错误
- 所有数据库操作使用事务保证一致性
- 失败时记录详细日志并返回友好错误信息

### 并发操作处理
- 使用数据库锁或Redis分布式锁处理并发讲解切换
- 确保同一时间只有一个商品处于讲解状态

## Testing Strategy

### 单元测试
- 测试框架：Go testing + testify
- 覆盖所有Service层方法
- Mock数据库和WebSocket Hub

### 属性测试
- 测试框架：gopter (Go Property Testing)
- 配置每个属性测试运行100次迭代
- 重点测试：
  - 单一讲解约束
  - 讲解前置条件约束
  - 下架与讲解状态联动
  - 禁言/拉黑功能完整性

### 集成测试
- 测试WebSocket消息推送的完整流程
- 测试数据库状态与WebSocket状态的一致性

