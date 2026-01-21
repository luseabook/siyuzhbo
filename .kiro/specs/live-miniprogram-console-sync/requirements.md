# Requirements Document

## Introduction

本文档定义了修复小程序直播间与租户中控台之间实时通信问题的需求规范。当前系统存在以下问题：
1. 中控台发送红包，直播间不触发红包雨动画
2. 直播间弹幕发送后，中控台看不到
3. 中控台商品讲解，直播间没有商品卡片弹窗
4. 直播间商品详情页提示"资源不存在"
5. 中控台公告消息直播间不显示
6. 中控台机器人消息直播间不显示
7. 用户进入/离开直播间消息不同步
8. 点赞数据不同步
9. 禁言/拉黑状态不同步

目标是确保小程序直播间与租户中控台之间的WebSocket消息能够正确双向同步，完成整个直播和购物的流程。

## Glossary

- **WebSocket Hub**: 后端WebSocket消息中心，负责管理所有客户端连接和消息广播
- **Danmaku**: 弹幕消息，用户在直播间发送的实时聊天消息
- **Red Packet**: 红包，主播在直播间发放的现金奖励
- **Product Explain**: 商品讲解，主播在直播间讲解某个商品时的状态
- **Announcement**: 公告消息，运营在中控台发送的全局通知
- **Robot Message**: 机器人消息，自动发送的模拟用户消息
- **tenant-backend**: 租户后端服务，为小程序和租户管理端提供API和WebSocket服务
- **tenant-web**: 租户中控台前端，用于管理直播间、发送红包、商品讲解等
- **miniprogram**: 微信小程序，用户观看直播、购买商品的客户端
- **room_product**: 直播间商品关联表，包含room_id和product_id的映射

## Requirements

### Requirement 1: WebSocket消息双向同步

**User Story:** As a live room operator, I want messages sent from the control panel to be received by miniprogram viewers, so that I can interact with viewers in real-time.

#### Acceptance Criteria

1. WHEN the control panel sends a red packet THEN the WebSocket Hub SHALL broadcast a "red_packet" message to all connected miniprogram clients in the same room
2. WHEN a miniprogram user sends a danmaku message THEN the WebSocket Hub SHALL broadcast the message to both the control panel and other miniprogram clients
3. WHEN the control panel starts product explaining THEN the WebSocket Hub SHALL broadcast a "product_explain" message with product details to all miniprogram clients
4. WHEN the control panel stops product explaining THEN the WebSocket Hub SHALL broadcast a "product_explain_end" message to all miniprogram clients
5. WHEN a WebSocket message is received THEN the client SHALL parse the message type and trigger the corresponding handler

### Requirement 2: 红包消息处理

**User Story:** As a viewer, I want to see red packet rain animation when the anchor sends a red packet, so that I can participate in grabbing red packets.

#### Acceptance Criteria

1. WHEN the backend sends a red packet THEN the backend SHALL broadcast a WebSocket message with type "red_packet" containing packet id, name, total_amount, total_num, and type
2. WHEN the miniprogram receives a "red_packet" message THEN the miniprogram SHALL display red packet rain animation
3. WHEN the user taps a red packet during rain THEN the miniprogram SHALL call the claim API and display the result
4. IF the red packet is depleted THEN the miniprogram SHALL display "红包已被抢完" message

### Requirement 3: 弹幕消息同步

**User Story:** As a control panel operator, I want to see all danmaku messages from viewers, so that I can monitor and moderate the chat.

#### Acceptance Criteria

1. WHEN a miniprogram user sends a danmaku THEN the WebSocket client SHALL send a message with type "danmaku" containing content, user_id, nickname, and avatar
2. WHEN the WebSocket Hub receives a danmaku message THEN the Hub SHALL broadcast it to all clients in the room including the control panel
3. WHEN the control panel receives a danmaku message THEN the control panel SHALL display it in the message list with user info
4. WHEN the control panel sends a message THEN the miniprogram clients SHALL receive and display it with "主播" badge

### Requirement 4: 商品讲解同步

**User Story:** As a viewer, I want to see the product card popup when the anchor explains a product, so that I can quickly view and purchase the product.

#### Acceptance Criteria

1. WHEN the control panel starts explaining a product THEN the backend SHALL broadcast a "product_explain" message containing product_id, product_name, product_image, and price
2. WHEN the miniprogram receives a "product_explain" message THEN the miniprogram SHALL display the explaining product card overlay
3. WHEN the miniprogram receives a "product_explain" message THEN the miniprogram SHALL highlight the product with "讲解中" badge in the product list
4. WHEN the control panel stops explaining THEN the backend SHALL broadcast a "product_explain_end" message
5. WHEN the miniprogram receives a "product_explain_end" message THEN the miniprogram SHALL hide the product card overlay and remove the "讲解中" badge

### Requirement 5: 商品详情页访问

**User Story:** As a viewer, I want to view product details from the live room, so that I can make informed purchase decisions.

#### Acceptance Criteria

1. WHEN the user taps a product in the live room THEN the miniprogram SHALL navigate to the product detail page with the correct product_id (not room_product.id)
2. WHEN the product detail page loads THEN the miniprogram SHALL call the product detail API with the product_id
3. IF the product exists THEN the miniprogram SHALL display the product information
4. IF the product does not exist THEN the miniprogram SHALL display a user-friendly error message and provide navigation back

### Requirement 6: WebSocket连接稳定性

**User Story:** As a viewer, I want the WebSocket connection to be stable and auto-reconnect, so that I don't miss any messages.

#### Acceptance Criteria

1. WHEN the WebSocket connection is established THEN the client SHALL start heartbeat ping every 30 seconds
2. WHEN the server receives a ping THEN the server SHALL respond with a pong message
3. IF the WebSocket connection is lost THEN the client SHALL attempt to reconnect with exponential backoff
4. WHEN reconnection succeeds THEN the client SHALL resume receiving messages without user intervention

### Requirement 7: 公告消息同步

**User Story:** As a viewer, I want to see announcements from the operator, so that I am informed of important messages.

#### Acceptance Criteria

1. WHEN the control panel sends an announcement THEN the WebSocket Hub SHALL broadcast an "announcement" message to all miniprogram clients
2. WHEN the miniprogram receives an "announcement" message THEN the miniprogram SHALL display the announcement prominently in the chat area
3. WHEN displaying an announcement THEN the miniprogram SHALL use a distinct visual style to differentiate from regular messages

### Requirement 8: 机器人消息同步

**User Story:** As a viewer, I want to see robot messages that simulate user activity, so that the live room feels more active.

#### Acceptance Criteria

1. WHEN the control panel triggers a robot message THEN the WebSocket Hub SHALL broadcast a "robot_message" or "danmaku" message with robot info
2. WHEN the miniprogram receives a robot message THEN the miniprogram SHALL display it as a regular user message
3. WHEN displaying robot messages THEN the miniprogram SHALL NOT distinguish them from real user messages

### Requirement 9: 用户进入/离开消息

**User Story:** As a viewer, I want to see when other users enter the live room, so that I feel part of a community.

#### Acceptance Criteria

1. WHEN a user enters the live room THEN the WebSocket Hub SHALL broadcast a "user_enter" message with user nickname
2. WHEN the miniprogram receives a "user_enter" message THEN the miniprogram SHALL display an entry notification
3. WHEN the control panel receives a "user_enter" message THEN the control panel SHALL update the online user list

### Requirement 10: 点赞数据同步

**User Story:** As a viewer, I want to see the like count update in real-time, so that I can see the engagement level.

#### Acceptance Criteria

1. WHEN a user likes the live room THEN the WebSocket Hub SHALL broadcast a "like" message with updated like count
2. WHEN the miniprogram receives a "like" message THEN the miniprogram SHALL update the like count display and show animation
3. WHEN the control panel receives a "like" message THEN the control panel SHALL update the statistics display

### Requirement 11: 禁言/拉黑状态同步

**User Story:** As a viewer who is muted, I want to be notified immediately, so that I understand why I cannot send messages.

#### Acceptance Criteria

1. WHEN the control panel mutes a user THEN the WebSocket Hub SHALL send a "user_muted" message to that specific user
2. WHEN the miniprogram receives a "user_muted" message THEN the miniprogram SHALL disable the message input and display "您已被禁言"
3. WHEN the control panel unmutes a user THEN the WebSocket Hub SHALL send a "user_unmuted" message to that user
4. WHEN the miniprogram receives a "user_unmuted" message THEN the miniprogram SHALL enable the message input

