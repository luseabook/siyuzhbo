# Implementation Plan: Live RTC (连麦功能)

- [x] 1. 数据库迁移和模型定义






  - [x] 1.1 创建数据库迁移文件

    - 创建 `live_rtc_sessions` 表
    - 创建 `live_rtc_participants` 表
    - 创建 `live_rtc_requests` 表
    - 添加索引
    - _Requirements: 1.1, 2.1, 3.1_
  - [x] 1.2 定义 Go 数据模型


    - 创建 `RTCSession` 结构体
    - 创建 `RTCParticipant` 结构体
    - 创建 `RTCRequest` 结构体
    - _Requirements: 1.1, 3.1_


- [x] 2. 后端 Repository 层实现




  - [x] 2.1 创建 RTCSessionRepository


    - 实现 CRUD 操作
    - 实现 `GetActiveSessionByRoomID` 方法
    - _Requirements: 1.1, 1.2_

  - [x] 2.2 创建 RTCParticipantRepository

    - 实现 CRUD 操作
    - 实现 `GetParticipantsBySessionID` 方法
    - 实现 `CountActiveParticipants` 方法
    - _Requirements: 3.5, 4.2_
  - [x] 2.3 创建 RTCRequestRepository


    - 实现 CRUD 操作
    - 实现 `GetPendingRequestsByRoomID` 方法
    - _Requirements: 3.1, 3.2, 3.3_


- [x] 3. 后端 Service 层 - 会话管理





  - [x] 3.1 创建 LiveRTCService 基础结构

    - 创建 `tenant-backend/internal/tenant/service/live_rtc_service.go`
    - 注入依赖（repositories, wsHub, rtcProvider）
    - _Requirements: 1.1_

  - [x] 3.2 实现 EnableRTC 方法

    - 验证直播间状态（必须是 live 或 pushing）
    - 创建 RTC 会话记录
    - 支持 one_to_one 和 multi 模式
    - _Requirements: 1.1, 1.3, 1.4, 1.5_

  - [x] 3.3 编写 EnableRTC 属性测试

    - **Property 1: RTC enable creates session**
    - **Property 3: Non-live room cannot enable RTC**
    - **Validates: Requirements 1.1, 1.3, 1.4, 1.5**
  - [x] 3.4 实现 DisableRTC 方法


    - 断开所有参与者连接
    - 更新会话状态为 ended
    - _Requirements: 1.2_

  - [x] 3.5 编写 DisableRTC 属性测试

    - **Property 2: RTC disable ends all connections**
    - **Validates: Requirements 1.2**

- [x] 4. 后端 Service 层 - 邀请码管理






  - [x] 4.1 实现 GenerateInviteCode 方法

    - 生成 6 位字母数字邀请码
    - 设置 10 分钟过期时间
    - 使旧邀请码失效
    - _Requirements: 2.1, 2.2, 2.4_
  - [x] 4.2 编写邀请码属性测试


    - **Property 4: Invite code format and uniqueness**
    - **Property 5: Invite code expiration**
    - **Property 7: New code invalidates old**
    - **Validates: Requirements 2.1, 2.2, 2.4**
  - [x] 4.3 实现 ValidateInviteCode 方法


    - 验证邀请码有效性
    - 检查是否过期
    - _Requirements: 2.3_
  - [x] 4.4 编写邀请码验证属性测试


    - **Property 6: Expired code rejection**
    - **Validates: Requirements 2.3**


- [x] 5. Checkpoint - 确保会话和邀请码测试通过




  - Ensure all tests pass, ask the user if questions arise.

- [x] 6. 后端 Service 层 - 申请管理





  - [x] 6.1 实现 ApplyRTC 方法


    - 创建申请记录
    - 通过 WebSocket 通知主播
    - _Requirements: 3.1_
  - [x] 6.2 编写申请属性测试


    - **Property 8: Request added to pending list**
    - **Validates: Requirements 3.1**
  - [x] 6.3 实现 ProcessRequest 方法

    - 处理 approve/reject 操作
    - approve: 生成 RTC 凭证，添加参与者
    - reject: 更新状态，通知用户
    - _Requirements: 3.2, 3.3_
  - [x] 6.4 编写申请处理属性测试


    - **Property 9: Approval generates credentials**
    - **Property 10: Rejection updates status**
    - **Validates: Requirements 3.2, 3.3**
  - [x] 6.5 实现容量检查

    - 检查当前参与者数量
    - 达到上限时拒绝新申请
    - _Requirements: 3.5_
  - [x] 6.6 编写容量限制属性测试


    - **Property 11: Capacity limit enforcement**
    - **Validates: Requirements 3.5**


- [x] 7. 后端 Service 层 - 参与者管理




  - [x] 7.1 实现 KickUser 方法


    - 更新参与者状态为 disconnected
    - 通过 WebSocket 通知被踢用户
    - _Requirements: 4.2_

  - [x] 7.2 编写踢出属性测试

    - **Property 13: Kick removes participant**
    - **Validates: Requirements 4.2**
  - [x] 7.3 实现 MuteUser 方法

    - 更新参与者 audio_enabled 状态
    - 广播状态变化
    - _Requirements: 4.1_

  - [x] 7.4 编写静音属性测试

    - **Property 12: Mute updates audio status**
    - **Validates: Requirements 4.1**
  - [x] 7.5 实现 EndRTC 方法

    - 断开所有参与者
    - 关闭会话
    - _Requirements: 4.3_

  - [x] 7.6 编写结束连麦属性测试

    - **Property 14: End RTC disconnects all**
    - **Validates: Requirements 4.3**

- [x] 8. 后端 Service 层 - 观众端功能






  - [x] 8.1 实现 JoinByCode 方法

    - 验证邀请码
    - 检查容量
    - 添加参与者
    - 生成 RTC Token
    - _Requirements: 6.1, 6.2, 6.3_

  - [x] 8.2 编写邀请码加入属性测试

    - **Property 15: Valid code allows immediate join**
    - **Property 16: Invalid code rejection**
    - **Property 17: Full session rejects join**
    - **Validates: Requirements 6.1, 6.2, 6.3**

  - [x] 8.3 实现 UpdateMedia 方法

    - 更新 video_enabled/audio_enabled
    - 广播状态变化
    - _Requirements: 7.1, 7.2_

  - [x] 8.4 编写媒体控制属性测试

    - **Property 18: Media toggle updates status**
    - **Validates: Requirements 7.1, 7.2**
  - [x] 8.5 实现 LeaveRTC 方法


    - 更新参与者状态
    - 广播用户离开
    - _Requirements: 7.3_
  - [x] 8.6 编写离开属性测试


    - **Property 19: Leave removes participant**
    - **Validates: Requirements 7.3**


- [x] 9. Checkpoint - 确保 Service 层测试通过




  - Ensure all tests pass, ask the user if questions arise.



- [x] 10. 后端 Handler 层实现

  - [x] 10.1 创建 LiveRTCHandler - 主播端接口


    - 实现 EnableRTC (POST /api/v1/operator/rooms/:id/rtc/enable)
    - 实现 DisableRTC (POST /api/v1/operator/rooms/:id/rtc/disable)
    - 实现 GenerateInviteCode (POST /api/v1/operator/rooms/:id/rtc/invite-code)
    - 实现 GetRTCRequests (GET /api/v1/operator/rooms/:id/rtc/requests)
    - 实现 ProcessRequest (POST /api/v1/operator/rooms/:id/rtc/requests/:requestId/process)
    - 实现 KickUser (POST /api/v1/operator/rooms/:id/rtc/kick)
    - 实现 MuteUser (POST /api/v1/operator/rooms/:id/rtc/mute)
    - 实现 EndRTC (POST /api/v1/operator/rooms/:id/rtc/end)
    - 实现 GetRTCStatus (GET /api/v1/operator/rooms/:id/rtc/status)
    - _Requirements: 1.1, 2.1, 3.1, 4.1, 4.2, 4.3_

  - [x] 10.2 创建 LiveRTCHandler - 观众端接口
    - 实现 ApplyRTC (POST /api/v1/user/live/rooms/:id/rtc/apply)
    - 实现 JoinByCode (POST /api/v1/user/live/rooms/:id/rtc/join-by-code)
    - 实现 CancelApply (POST /api/v1/user/live/rooms/:id/rtc/cancel)
    - 实现 GetRTCToken (GET /api/v1/user/live/rooms/:id/rtc/token)
    - 实现 LeaveRTC (POST /api/v1/user/live/rooms/:id/rtc/leave)
    - 实现 UpdateMedia (POST /api/v1/user/live/rooms/:id/rtc/media)

    - _Requirements: 5.1, 6.1, 7.1, 7.2, 7.3_
  - [x] 10.3 注册路由


    - 添加主播端路由组
    - 添加观众端路由组
    - _Requirements: 1.1_


- [x] 11. WebSocket 信令实现




  - [x] 11.1 定义 RTC 消息类型


    - 创建 `tenant-backend/internal/tenant/websocket/rtc_messages.go`
    - 定义所有 RTC 相关消息类型常量
    - _Requirements: 9.4_
  - [x] 11.2 实现 RTC 消息处理器


    - 处理 rtc_apply 消息
    - 处理 rtc_cancel 消息
    - 处理 rtc_leave 消息
    - 处理 rtc_media_control 消息
    - _Requirements: 3.1, 7.1, 7.2, 7.3_
  - [x] 11.3 实现 RTC 消息广播


    - 广播 rtc_user_joined
    - 广播 rtc_user_left
    - 广播 rtc_status_change
    - 广播 rtc_new_request
    - _Requirements: 3.1, 4.4, 8.3_


- [x] 12. Checkpoint - 确保后端测试通过




  - Ensure all tests pass, ask the user if questions arise.


- [x] 13. 前端 API 层实现




  - [x] 13.1 创建 RTC API 模块


    - 创建 `frontend/tenant-web/src/api/rtc.ts`
    - 实现所有主播端 API 函数
    - _Requirements: 1.1, 2.1, 3.1, 4.1_

  - [x] 13.2 创建观众端 RTC API

    - 创建 `frontend/h5-web/src/api/rtc.ts`
    - 实现所有观众端 API 函数
    - _Requirements: 5.1, 6.1, 7.1_


- [x] 14. 前端主播端组件实现




  - [x] 14.1 创建 RTCControlPanel 组件


    - 创建 `frontend/tenant-web/src/components/live/rtc/RTCControlPanel.vue`
    - 实现连麦开关
    - 实现连麦模式选择
    - 实现邀请码生成和显示
    - _Requirements: 1.1, 1.3, 2.1_
  - [x] 14.2 创建 RTCRequestList 组件


    - 创建 `frontend/tenant-web/src/components/live/rtc/RTCRequestList.vue`
    - 显示待处理申请列表
    - 实现同意/拒绝按钮
    - _Requirements: 3.1, 3.2, 3.3_
  - [x] 14.3 创建 RTCParticipants 组件


    - 创建 `frontend/tenant-web/src/components/live/rtc/RTCParticipants.vue`
    - 显示当前连麦用户
    - 实现静音/踢出按钮
    - _Requirements: 4.1, 4.2_
  - [x] 14.4 修改 screen.vue 添加连麦 Tab


    - 在 center-tabs 中添加「连麦」Tab
    - 引入 RTCControlPanel 组件
    - 添加连麦申请数量 Badge
    - _Requirements: 1.1, 3.1_
  - [x] 14.5 实现画中画覆盖层


    - 在 video-preview 区域添加连麦状态指示
    - 添加连麦用户画中画容器
    - 实现画中画控制按钮
    - _Requirements: 8.1, 8.2, 8.4_


- [x] 15. 前端观众端组件实现

  - [x] 15.1 创建 RTCApplyButton 组件
    - 创建 `frontend/h5-web/src/components/live/rtc/RTCApplyButton.vue`
    - 实现申请连麦按钮
    - 实现申请中状态
    - 实现连麦中状态
    - _Requirements: 5.1, 5.3_
  - [x] 15.2 创建申请连麦弹窗
    - 实现本地预览
    - 实现邀请码输入
    - 实现摄像头/麦克风控制
    - _Requirements: 5.1, 5.2, 6.1_
  - [x] 15.3 创建等待审核弹窗
    - 显示等待状态
    - 实现取消申请按钮
    - _Requirements: 5.3_
  - [x] 15.4 修改直播间页面

    - 在 room.vue 中添加 RTCApplyButton
    - 处理连麦状态变化
    - _Requirements: 5.1_

- [x] 16. RTC 引擎封装






  - [x] 16.1 创建 useRTCEngine composable

    - 创建 `frontend/tenant-web/src/composables/useRTCEngine.ts`
    - 封装 WebRTC 或阿里云 RTC SDK
    - 实现本地流管理
    - 实现远端流订阅
    - _Requirements: 5.4, 8.1_

  - [x] 16.2 创建 useRTCGuest composable

    - 创建 `frontend/h5-web/src/composables/useRTCGuest.ts`
    - 封装观众端 RTC 逻辑
    - _Requirements: 5.4, 7.1, 7.2_

- [x] 17. WebSocket 消息处理






  - [x] 17.1 主播端 WebSocket 处理

    - 监听 rtc_new_request 消息
    - 监听 rtc_user_joined 消息
    - 监听 rtc_user_left 消息
    - _Requirements: 3.1, 4.4_

  - [x] 17.2 观众端 WebSocket 处理

    - 监听 rtc_approve 消息
    - 监听 rtc_reject 消息
    - 监听 rtc_kick 消息
    - _Requirements: 3.2, 3.3, 4.2_


- [x] 18. Final Checkpoint - 确保所有测试通过




  - Ensure all tests pass, ask the user if questions arise.
