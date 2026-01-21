# Design Document: Live RTC (连麦功能)

## Overview

直播连麦功能允许主播在直播过程中与观众进行实时音视频互动。系统支持 1v1 和多人连麦模式，主播可以通过审核申请或发送邀请码的方式邀请观众参与连麦。连麦画面将以画中画形式展示在直播画面中。

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           直播连麦架构                                   │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌─────────────┐      WebRTC/RTMP      ┌─────────────────┐             │
│  │   主播端     │ ◄──────────────────► │    媒体服务器     │             │
│  │ (tenant-web)│                       │  (SRS/阿里云RTC) │             │
│  └──────┬──────┘                       └────────┬────────┘             │
│         │                                       │                       │
│         │ WebSocket                             │ 混流/转码             │
│         │ (信令)                                ▼                       │
│         │                              ┌─────────────────┐             │
│  ┌──────┴──────┐                       │    CDN 分发      │             │
│  │  信令服务    │                       └────────┬────────┘             │
│  │ (后端 WS)   │                                │                       │
│  └──────┬──────┘                                ▼                       │
│         │                              ┌─────────────────┐             │
│         │ WebSocket                    │    观众端        │             │
│         ▼                              │   (h5-web)      │             │
│  ┌─────────────┐                       │   拉流观看       │             │
│  │  连麦观众    │                       └─────────────────┘             │
│  │  (h5-web)   │                                                       │
│  └─────────────┘                                                       │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

## Components and Interfaces

### Backend Components

#### 1. LiveRTCHandler

```go
// tenant-backend/internal/tenant/handler/live_rtc_handler.go

type LiveRTCHandler struct {
    rtcService *service.LiveRTCService
}

// ========== 主播端 API ==========

// EnableRTC 开启连麦功能
// POST /api/v1/operator/rooms/:id/rtc/enable
func (h *LiveRTCHandler) EnableRTC(c *gin.Context)

// DisableRTC 关闭连麦功能
// POST /api/v1/operator/rooms/:id/rtc/disable
func (h *LiveRTCHandler) DisableRTC(c *gin.Context)

// GenerateInviteCode 生成邀请码
// POST /api/v1/operator/rooms/:id/rtc/invite-code
func (h *LiveRTCHandler) GenerateInviteCode(c *gin.Context)

// GetRTCRequests 获取连麦申请列表
// GET /api/v1/operator/rooms/:id/rtc/requests
func (h *LiveRTCHandler) GetRTCRequests(c *gin.Context)

// ProcessRequest 处理连麦申请
// POST /api/v1/operator/rooms/:id/rtc/requests/:requestId/process
func (h *LiveRTCHandler) ProcessRequest(c *gin.Context)

// KickUser 踢出连麦用户
// POST /api/v1/operator/rooms/:id/rtc/kick
func (h *LiveRTCHandler) KickUser(c *gin.Context)

// MuteUser 静音用户
// POST /api/v1/operator/rooms/:id/rtc/mute
func (h *LiveRTCHandler) MuteUser(c *gin.Context)

// EndRTC 结束所有连麦
// POST /api/v1/operator/rooms/:id/rtc/end
func (h *LiveRTCHandler) EndRTC(c *gin.Context)

// GetRTCStatus 获取连麦状态
// GET /api/v1/operator/rooms/:id/rtc/status
func (h *LiveRTCHandler) GetRTCStatus(c *gin.Context)

// ========== 观众端 API ==========

// ApplyRTC 申请连麦
// POST /api/v1/user/live/rooms/:id/rtc/apply
func (h *LiveRTCHandler) ApplyRTC(c *gin.Context)

// JoinByCode 使用邀请码连麦
// POST /api/v1/user/live/rooms/:id/rtc/join-by-code
func (h *LiveRTCHandler) JoinByCode(c *gin.Context)

// CancelApply 取消申请
// POST /api/v1/user/live/rooms/:id/rtc/cancel
func (h *LiveRTCHandler) CancelApply(c *gin.Context)

// GetRTCToken 获取 RTC Token
// GET /api/v1/user/live/rooms/:id/rtc/token
func (h *LiveRTCHandler) GetRTCToken(c *gin.Context)

// LeaveRTC 离开连麦
// POST /api/v1/user/live/rooms/:id/rtc/leave
func (h *LiveRTCHandler) LeaveRTC(c *gin.Context)

// UpdateMedia 更新媒体状态
// POST /api/v1/user/live/rooms/:id/rtc/media
func (h *LiveRTCHandler) UpdateMedia(c *gin.Context)
```

#### 2. LiveRTCService

```go
// tenant-backend/internal/tenant/service/live_rtc_service.go

type LiveRTCService struct {
    sessionRepo     repository.RTCSessionRepository
    participantRepo repository.RTCParticipantRepository
    requestRepo     repository.RTCRequestRepository
    roomRepo        repository.LiveRoomRepository
    wsHub           *websocket.Hub
    rtcProvider     rtc.Provider // 阿里云 RTC 或 SRS
}

func (s *LiveRTCService) EnableRTC(ctx context.Context, roomID string, req *EnableRTCRequest) (*RTCSession, error)
func (s *LiveRTCService) DisableRTC(ctx context.Context, roomID string) error
func (s *LiveRTCService) GenerateInviteCode(ctx context.Context, roomID string) (*InviteCodeResponse, error)
func (s *LiveRTCService) ProcessRequest(ctx context.Context, roomID, requestID string, action string) error
func (s *LiveRTCService) KickUser(ctx context.Context, roomID, userID string) error
func (s *LiveRTCService) MuteUser(ctx context.Context, roomID, userID string, mute bool) error
func (s *LiveRTCService) ApplyRTC(ctx context.Context, roomID, userID string) (*RTCRequest, error)
func (s *LiveRTCService) JoinByCode(ctx context.Context, roomID, userID, code string) (*RTCTokenResponse, error)
func (s *LiveRTCService) GenerateRTCToken(ctx context.Context, roomID, userID string) (*RTCTokenResponse, error)
```

#### 3. WebSocket Message Types

```go
// tenant-backend/internal/tenant/websocket/rtc_messages.go

const (
    // 主播端发送
    MsgTypeRTCInvite       = "rtc_invite"        // 邀请连麦
    MsgTypeRTCApprove      = "rtc_approve"       // 同意连麦
    MsgTypeRTCReject       = "rtc_reject"        // 拒绝连麦
    MsgTypeRTCKick         = "rtc_kick"          // 踢出连麦
    MsgTypeRTCEnd          = "rtc_end"           // 结束连麦
    
    // 观众端发送
    MsgTypeRTCApply        = "rtc_apply"         // 申请连麦
    MsgTypeRTCCancel       = "rtc_cancel"        // 取消申请
    MsgTypeRTCLeave        = "rtc_leave"         // 离开连麦
    MsgTypeRTCMediaControl = "rtc_media_control" // 媒体控制
    
    // 服务端广播
    MsgTypeRTCUserJoined   = "rtc_user_joined"   // 用户加入连麦
    MsgTypeRTCUserLeft     = "rtc_user_left"     // 用户离开连麦
    MsgTypeRTCStatusChange = "rtc_status_change" // 连麦状态变化
    MsgTypeRTCNewRequest   = "rtc_new_request"   // 新连麦申请
)
```

### Frontend Components

#### 1. 主播端组件 (tenant-web)

```
frontend/tenant-web/src/
├── views/live/
│   └── screen.vue                    # 修改：添加连麦 Tab 和画中画
├── components/live/
│   └── rtc/
│       ├── RTCControlPanel.vue       # 连麦控制面板
│       ├── RTCRequestList.vue        # 连麦申请列表
│       ├── RTCParticipants.vue       # 当前连麦用户
│       └── RTCPipOverlay.vue         # 画中画覆盖层
├── composables/
│   └── useRTCEngine.ts               # RTC 引擎封装
├── api/
│   └── rtc.ts                        # RTC API
└── stores/
    └── rtc.ts                        # RTC 状态管理
```

#### 2. 观众端组件 (h5-web)

```
frontend/h5-web/src/
├── pages/live/
│   └── room.vue                      # 修改：添加连麦按钮和状态
├── components/live/
│   └── rtc/
│       ├── RTCApplyButton.vue        # 申请连麦按钮
│       ├── RTCGuestView.vue          # 连麦嘉宾视图
│       └── RTCLocalPreview.vue       # 本地预览
└── composables/
    └── useRTCGuest.ts                # 观众端 RTC 封装
```

## Data Models

### Database Tables

```sql
-- 连麦会话表
CREATE TABLE live_rtc_sessions (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    room_id VARCHAR(36) NOT NULL,
    
    -- 会话信息
    session_type ENUM('one_to_one', 'multi') DEFAULT 'one_to_one',
    max_participants INT DEFAULT 2,
    status ENUM('waiting', 'active', 'ended') DEFAULT 'waiting',
    
    -- 主播信息
    anchor_user_id VARCHAR(36) NOT NULL,
    anchor_stream_id VARCHAR(100),
    
    -- 邀请码
    invite_code VARCHAR(20),
    invite_code_expires_at TIMESTAMP,
    
    started_at TIMESTAMP,
    ended_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_room_status (room_id, status),
    INDEX idx_invite_code (invite_code)
);

-- 连麦参与者表
CREATE TABLE live_rtc_participants (
    id VARCHAR(36) PRIMARY KEY,
    session_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    
    role ENUM('anchor', 'guest') NOT NULL,
    stream_id VARCHAR(100),
    
    status ENUM('invited', 'requesting', 'connected', 'disconnected') DEFAULT 'invited',
    
    video_enabled BOOLEAN DEFAULT TRUE,
    audio_enabled BOOLEAN DEFAULT TRUE,
    
    joined_at TIMESTAMP,
    left_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_session (session_id),
    INDEX idx_user (user_id)
);

-- 连麦申请表
CREATE TABLE live_rtc_requests (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    room_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    
    request_type ENUM('apply', 'invite') NOT NULL,
    invite_code VARCHAR(20),
    
    status ENUM('pending', 'approved', 'rejected', 'cancelled', 'expired') DEFAULT 'pending',
    
    processed_by VARCHAR(36),
    processed_at TIMESTAMP,
    reject_reason VARCHAR(200),
    
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_room_status (room_id, status),
    INDEX idx_user (user_id)
);
```

### API Request/Response Models

```go
// 开启连麦请求
type EnableRTCRequest struct {
    SessionType     string `json:"session_type" binding:"required,oneof=one_to_one multi"`
    MaxParticipants int    `json:"max_participants" binding:"omitempty,min=2,max=6"`
}

// 邀请码响应
type InviteCodeResponse struct {
    InviteCode string    `json:"invite_code"`
    ExpiresAt  time.Time `json:"expires_at"`
    QRCodeURL  string    `json:"qr_code_url"`
}

// 连麦状态响应
type RTCStatusResponse struct {
    Enabled      bool              `json:"enabled"`
    SessionType  string            `json:"session_type"`
    Status       string            `json:"status"`
    Participants []*RTCParticipant `json:"participants"`
    PendingCount int               `json:"pending_count"`
    InviteCode   string            `json:"invite_code,omitempty"`
}

// 连麦参与者
type RTCParticipant struct {
    UserID       string `json:"user_id"`
    Nickname     string `json:"nickname"`
    Avatar       string `json:"avatar"`
    Role         string `json:"role"`
    StreamID     string `json:"stream_id"`
    VideoEnabled bool   `json:"video_enabled"`
    AudioEnabled bool   `json:"audio_enabled"`
    JoinedAt     string `json:"joined_at"`
}

// RTC Token 响应
type RTCTokenResponse struct {
    Token     string `json:"token"`
    ChannelID string `json:"channel_id"`
    UserID    string `json:"user_id"`
    AppID     string `json:"app_id"`
    ExpiresAt int64  `json:"expires_at"`
}

// 处理申请请求
type ProcessRequestRequest struct {
    Action       string `json:"action" binding:"required,oneof=approve reject"`
    RejectReason string `json:"reject_reason"`
}

// 媒体控制请求
type MediaControlRequest struct {
    VideoEnabled *bool `json:"video_enabled"`
    AudioEnabled *bool `json:"audio_enabled"`
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: RTC enable creates session
*For any* live room in 'live' or 'pushing' status, enabling RTC SHALL create a new session record with the specified session_type and max_participants.
**Validates: Requirements 1.1, 1.3, 1.4**

### Property 2: RTC disable ends all connections
*For any* active RTC session, disabling RTC SHALL set all participant statuses to 'disconnected' and session status to 'ended'.
**Validates: Requirements 1.2**

### Property 3: Non-live room cannot enable RTC
*For any* room not in 'live' or 'pushing' status, attempting to enable RTC SHALL return an error.
**Validates: Requirements 1.5**

### Property 4: Invite code format and uniqueness
*For any* generated invite code, the code SHALL be exactly 6 alphanumeric characters and unique within active sessions.
**Validates: Requirements 2.1**

### Property 5: Invite code expiration
*For any* invite code, the expires_at timestamp SHALL be set to 10 minutes after generation.
**Validates: Requirements 2.2**

### Property 6: Expired code rejection
*For any* invite code where current_time > expires_at, attempting to use the code SHALL return an error.
**Validates: Requirements 2.3**

### Property 7: New code invalidates old
*For any* session with an existing invite code, generating a new code SHALL invalidate the previous code.
**Validates: Requirements 2.4**

### Property 8: Request added to pending list
*For any* RTC apply request, a new request record SHALL be created with status 'pending'.
**Validates: Requirements 3.1**

### Property 9: Approval generates credentials
*For any* approved request, the system SHALL generate valid RTC credentials and update participant status to 'connected'.
**Validates: Requirements 3.2**

### Property 10: Rejection updates status
*For any* rejected request, the request status SHALL be updated to 'rejected'.
**Validates: Requirements 3.3**

### Property 11: Capacity limit enforcement
*For any* session at max_participants capacity, new approvals SHALL be rejected with a capacity error.
**Validates: Requirements 3.5**

### Property 12: Mute updates audio status
*For any* mute operation on a participant, the participant's audio_enabled field SHALL be set to false.
**Validates: Requirements 4.1**

### Property 13: Kick removes participant
*For any* kick operation, the participant's status SHALL be set to 'disconnected' and left_at SHALL be set.
**Validates: Requirements 4.2**

### Property 14: End RTC disconnects all
*For any* end RTC operation, all participants SHALL have status 'disconnected' and the session status SHALL be 'ended'.
**Validates: Requirements 4.3**

### Property 15: Valid code allows immediate join
*For any* valid, non-expired invite code with available capacity, the user SHALL be added as a participant.
**Validates: Requirements 6.1**

### Property 16: Invalid code rejection
*For any* invalid or expired invite code, the join attempt SHALL return an error.
**Validates: Requirements 6.2**

### Property 17: Full session rejects join
*For any* session at capacity, join attempts (including by code) SHALL be rejected.
**Validates: Requirements 6.3**

### Property 18: Media toggle updates status
*For any* media toggle operation, the participant's video_enabled or audio_enabled field SHALL be updated accordingly.
**Validates: Requirements 7.1, 7.2**

### Property 19: Leave removes participant
*For any* leave operation, the participant's status SHALL be 'disconnected' and removed from active list.
**Validates: Requirements 7.3**

## Error Handling

| Error Scenario | HTTP Status | Error Code | Message |
|---------------|-------------|------------|---------|
| Room not live | 400 | ROOM_NOT_LIVE | 直播间未开播，无法开启连麦 |
| RTC already enabled | 400 | RTC_ALREADY_ENABLED | 连麦功能已开启 |
| RTC not enabled | 400 | RTC_NOT_ENABLED | 连麦功能未开启 |
| Invalid session type | 400 | INVALID_SESSION_TYPE | 无效的连麦模式 |
| Max participants exceeded | 400 | MAX_PARTICIPANTS_EXCEEDED | 连麦人数已达上限 |
| Invalid invite code | 400 | INVALID_INVITE_CODE | 邀请码无效 |
| Invite code expired | 400 | INVITE_CODE_EXPIRED | 邀请码已过期 |
| Request not found | 404 | REQUEST_NOT_FOUND | 连麦申请不存在 |
| User not in session | 400 | USER_NOT_IN_SESSION | 用户不在连麦中 |
| Already in RTC | 400 | ALREADY_IN_RTC | 用户已在连麦中 |

## Testing Strategy

### Unit Tests
- Test invite code generation (format, uniqueness)
- Test expiration time calculation
- Test capacity checking logic
- Test status transitions

### Property-Based Tests
使用 Go 的 `testing/quick` 或 `gopter` 库进行属性测试：

1. **Property 4**: 生成多个邀请码，验证格式和唯一性
2. **Property 5**: 验证过期时间计算
3. **Property 11, 17**: 生成随机参与者数量，验证容量限制
4. **Property 12, 13, 18, 19**: 验证状态转换正确性

### Integration Tests
- Test complete RTC flow: enable -> apply -> approve -> join -> leave -> end
- Test WebSocket message delivery
- Test concurrent request handling
