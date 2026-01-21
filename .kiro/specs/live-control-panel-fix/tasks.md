# Implementation Plan

## 实现原则

**重要：所有修改必须保持向后兼容，不影响现有功能运行**

- 新增接口和功能采用增量方式，不修改现有接口签名
- 数据库迁移使用 `IF NOT EXISTS` 确保幂等性
- 新增字段使用默认值，不影响现有数据
- WebSocket 消息类型新增而非修改，保持现有消息格式
- 所有修改需要先在测试环境验证

## 实现状态说明

以下任务已根据代码库现状进行评估：
- ✅ 已完成：代码已存在且功能正常
- 🔄 部分完成：基础功能存在但需要增强
- ⏳ 未开始：需要新实现

---

## 1. 数据库迁移和模型定义

- [x] 1.1 创建数据库迁移文件
  - ✅ `room_users` 表已存在（tenant-backend/pkg/database/tables.go）
  - ✅ `room_user_statuses` 表已存在（用于房间级禁言/拉黑）
  - ✅ `user_mute_records` 表已创建（全局禁言）
  - ✅ `user_ban_records` 表已创建（全局拉黑）
  - _Requirements: 8.1, 9.1, 6.1_

- [x] 1.2 创建全局禁言/拉黑表迁移文件
  - ✅ 已创建 `tenant-backend/migrations/045_global_mute_ban_tables.sql`
  - ✅ 在 public schema 中创建 `user_mute_records` 表
  - ✅ 在 public schema 中创建 `user_ban_records` 表
  - ✅ 支持禁言时效选项：10分钟、30分钟、1小时、24小时、永久
  - _Requirements: 8.1, 8.2, 9.1_

- [x] 1.3 定义Go模型结构
  - ✅ `RoomUser` 模型已存在
  - ✅ `RoomUserStatus` 模型已存在（房间级）
  - ✅ `UserMuteRecord` 结构已定义（全局）
  - ✅ `UserBanRecord` 结构已定义（全局）
  - _Requirements: 8.1, 9.1, 6.1_

## 2. WebSocket Hub 增强

- [x] 2.1 Hub基础用户连接管理
  - ✅ `GetRoomClientCount` 方法已存在
  - ✅ 用户连接/断开基础逻辑已实现
  - ✅ Client 结构已包含 UserID, Nickname, Avatar 字段
  - _Requirements: 6.1, 6.2, 1.1_

- [x] 2.2 增强Hub用户连接管理 - 数据库同步
  - ✅ 用户连接时记录到 `room_users` 表（OnUserConnect）
  - ✅ 用户断开时更新 `is_online` 状态和 `left_at` 时间（OnUserDisconnect）
  - ✅ `GetOnlineUserCount` 方法获取在线用户数
  - _Requirements: 6.1, 6.2, 1.3_

- [x]* 2.3 编写属性测试：用户连接状态同步
  - ✅ **Property 10: 用户连接状态同步**
  - ✅ 测试文件: `live_screen_property_test.go`
  - **Validates: Requirements 6.1, 6.2**

- [x] 2.4 实现全局禁言和拉黑检查
  - ✅ `CanUserConnect` 方法检查用户是否被全局拉黑
  - ✅ `CanUserSendMessage` 方法检查用户是否被全局禁言
  - ✅ `DisconnectUserFromAllRooms` 方法强制断开用户连接
  - ✅ 检查失败时优雅降级，不阻断正常流程
  - _Requirements: 8.4, 9.2, 9.3_

- [x]* 2.5 编写属性测试：禁言和拉黑检查
  - ✅ **Property 12: 禁言功能完整性**
  - ✅ **Property 13: 拉黑功能完整性**
  - ✅ 测试文件: `global_user_status_property_test.go`
  - **Validates: Requirements 8.1, 8.4, 9.1, 9.2, 9.3**

- [x] 2.6 实现新用户讲解状态同步
  - ✅ WebSocket handler 添加 `sendExplainingProductToClient` 方法
  - ✅ 用户连接成功后推送当前讲解商品信息（product_explain 消息）
  - ✅ router.go 设置 roomProductService 到 wsHandler
  - _Requirements: 5.8_

- [x]* 2.7 编写属性测试：新用户讲解状态同步
  - ✅ **Property 9: 新用户讲解状态同步**
  - ✅ 测试文件: `product_message_property_test.go`
  - **Validates: Requirements 5.8**

## 3. 在线人数和用户列表功能

- [x] 3.1 在线人数查询基础实现
  - ✅ `GetRoomClientCount` 已实现
  - ✅ `GetRealTimeData` 已从 room_users 表查询在线人数
  - _Requirements: 1.1, 1.2_

- [x] 3.2 创建专用在线人数接口
  - ✅ 已创建 `GET /api/v1/operator/screen/:roomId/online-count` 接口
  - ✅ 优先从 WebSocket Hub 获取实时连接数
  - ✅ 回退到 room_users 表查询
  - _Requirements: 1.1, 1.2_

- [x]* 3.3 编写属性测试：在线人数一致性
  - ✅ **Property 1: 在线人数与WebSocket连接数一致性**
  - ✅ 测试文件: `live_screen_property_test.go`
  - **Validates: Requirements 1.1, 1.3**

- [x] 3.4 用户列表查询基础实现
  - ✅ `ListUsers` 接口已存在，支持 status 参数
  - ✅ 支持 online/offline/muted/banned 状态过滤
  - _Requirements: 1.3, 7.1, 7.4, 8.7, 9.4_

- [x]* 3.5 编写属性测试：离线用户列表正确性
  - ✅ **Property 11: 离线用户列表正确性**
  - ✅ 测试文件: `live_screen_property_test.go`
  - **Validates: Requirements 7.1, 7.4**

- [x] 3.6 Checkpoint - 确保所有测试通过
  - ✅ 所有属性测试通过

## 4. 销售数据显示功能

- [x] 4.1 销售数据查询基础实现
  - ✅ `GetRealTimeData` 已返回 sales_amount 和 order_count
  - ✅ `GetProductSalesStats` 已实现商品销售统计
  - _Requirements: 2.1, 2.4_

- [x] 4.2 修复销售数据计算逻辑
  - ✅ 只统计当前直播间关联的已支付订单
  - ✅ `GetRealTimeData` 中的销售金额计算正确
  - _Requirements: 2.1, 2.4_

- [x]* 4.3 编写属性测试：销售数据计算正确性
  - ✅ **Property 2: 销售数据计算正确性**
  - ✅ 测试文件: `sales_data_property_test.go`
  - **Validates: Requirements 2.1, 2.4**

- [x] 4.4 实现销售数据实时推送
  - ✅ PaymentService 添加 `SetPaymentSuccessCallback` 方法
  - ✅ 订单支付成功后通过 WebSocket 推送 `sales_update` 消息
  - ✅ 支持微信支付和汇付支付回调
  - ✅ router.go 设置支付成功回调到 dataPusher
  - _Requirements: 2.2_

## 5. 商品上架与讲解联动

- [x] 5.1 商品讲解基础功能
  - ✅ `SetExplaining` 和 `CancelExplaining` 已实现
  - ✅ WebSocket 推送 `product_explain` 和 `product_explain_end` 消息
  - _Requirements: 5.7_

- [x] 5.2 修改商品加入购物袋逻辑 - 自动讲解
  - ✅ 在 `AddToCart` 方法中增加自动开始讲解逻辑
  - ✅ 自动结束之前正在讲解的商品（单一讲解约束）
  - ✅ 保持原有返回格式不变
  - _Requirements: 5.1, 5.2_

- [x]* 5.3 编写属性测试：上车自动讲解
  - ✅ **Property 6: 上车自动讲解**
  - ✅ 测试文件: `room_product_property_test.go`
  - **Validates: Requirements 5.1, 5.2**

- [x] 5.4 修改商品移出购物袋逻辑 - 自动取消讲解
  - ✅ 在 `RemoveFromCart` 方法中增加自动取消讲解逻辑
  - ✅ 如果商品正在讲解，自动设置 is_explaining = false
  - ✅ 通过 WebSocket 推送讲解结束消息
  - _Requirements: 5.3, 5.4_

- [x]* 5.5 编写属性测试：下架与讲解状态联动
  - ✅ **Property 7: 下架与讲解状态联动**
  - ✅ 测试文件: `room_product_property_test.go`
  - **Validates: Requirements 5.3, 5.4**

- [x] 5.6 修改手动讲解逻辑
  - ✅ `SetExplaining` 检查商品是否在购物袋中（in_cart=true）
  - ✅ 自动结束之前正在讲解的商品
  - ✅ 讲解商品在列表中置顶显示
  - _Requirements: 5.9, 5.2, 5.5_

- [x]* 5.7 编写属性测试：单一讲解约束和手动讲解前置条件
  - ✅ **Property 5: 单一讲解约束**
  - ✅ **Property 8: 手动讲解前置条件约束**
  - ✅ 测试文件: `room_product_property_test.go`
  - **Validates: Requirements 5.2, 5.9**

- [x] 5.8 Checkpoint - 确保所有测试通过
  - ✅ 所有属性测试通过

## 6. 商品讲解消息推送优化

- [x] 6.1 商品讲解消息基础实现
  - ✅ `product_explain` 消息已包含商品ID、名称、图片、价格
  - ✅ `product_update` 消息已实现
  - _Requirements: 3.1, 4.1, 4.2, 4.3, 4.4_

- [x] 6.2 优化商品讲解消息内容
  - ✅ 消息已包含库存状态（stock, is_sold_out）
  - ✅ 库存为0时标记"已售罄"
  - ✅ RoomProduct 模型已添加 Stock 和 IsSoldOut 字段
  - ✅ room_product_repository 已更新查询包含库存
  - _Requirements: 3.2, 5.6_

- [x]* 6.3 编写属性测试：商品讲解消息完整性
  - ✅ **Property 3: 商品讲解消息完整性**
  - ✅ 测试文件: `product_message_property_test.go`
  - **Validates: Requirements 3.1, 3.2**

- [x]* 6.4 编写属性测试：商品状态变更消息推送
  - ✅ **Property 4: 商品状态变更消息推送**
  - ✅ 测试文件: `product_message_property_test.go`
  - **Validates: Requirements 4.1, 4.2, 4.3, 4.4**

## 7. 全局禁言功能实现

- [x] 7.1 房间级禁言基础实现
  - ✅ `MuteUser` 和 `UnmuteUser` 已实现（房间级，使用 room_user_statuses 表）
  - ✅ 禁言列表查询已实现
  - _Requirements: 8.1（部分）_

- [x] 7.2 创建全局禁言Repository
  - ✅ 实现 `CreateGlobalMuteRecord` 方法（支持时效选项）
  - ✅ 实现 `GetGlobalMuteRecord` 方法
  - ✅ 实现 `DeleteGlobalMuteRecord` 方法
  - ✅ 实现 `ListGlobalMutedUsers` 方法
  - ✅ 实现 `IsUserGloballyMuted` 方法（检查是否禁言及是否过期）
  - _Requirements: 8.1, 8.6, 8.7, 8.8_

- [x] 7.3 创建全局禁言Service
  - ✅ 实现全局禁言用户逻辑（支持时效选项：10分钟、30分钟、1小时、24小时、永久）
  - ✅ 实现解除全局禁言逻辑
  - ✅ 实现禁言检查逻辑（含过期检查）
  - _Requirements: 8.1, 8.2, 8.6, 8.8_

- [x] 7.4 更新禁言Handler接口
  - ✅ `POST /api/v1/operator/screen/:roomId/users/:memberId/global-mute` 支持全局禁言和时效选项
  - ✅ `DELETE /api/v1/operator/screen/:roomId/users/:memberId/global-mute` 支持解除全局禁言
  - ✅ 添加 duration_type 参数
  - _Requirements: 8.1, 8.2, 8.8_

- [x] 7.5 集成全局禁言检查到消息发送流程
  - ✅ CommentService.CanUserComment 已集成全局禁言检查
  - ✅ 发送弹幕前检查用户是否被全局禁言
  - ✅ 返回禁言提示和剩余时间
  - _Requirements: 8.4_

- [x]* 7.6 编写属性测试：禁言功能完整性
  - ✅ **Property 12: 禁言功能完整性**
  - ✅ 测试文件: `global_user_status_property_test.go`
  - **Validates: Requirements 8.1, 8.4, 8.6, 8.8**

## 8. 全局拉黑功能实现

- [x] 8.1 房间级拉黑基础实现
  - ✅ `BanUser` 和 `UnbanUser` 已在 CommentHandler 实现（房间级）
  - _Requirements: 9.1（部分）_

- [x] 8.2 创建全局拉黑Repository
  - ✅ 实现 `CreateGlobalBanRecord` 方法
  - ✅ 实现 `GetGlobalBanRecord` 方法
  - ✅ 实现 `DeleteGlobalBanRecord` 方法
  - ✅ 实现 `ListGlobalBannedUsers` 方法
  - ✅ 实现 `IsUserGloballyBanned` 方法
  - _Requirements: 9.1, 9.4, 9.5_

- [x] 8.3 创建全局拉黑Service
  - ✅ 实现全局拉黑用户逻辑（含踢出所有在线直播间）
  - ✅ 实现解除全局拉黑逻辑
  - ✅ 实现拉黑检查逻辑
  - _Requirements: 9.1, 9.2, 9.5_

- [x] 8.4 创建全局拉黑Handler接口
  - ✅ `POST /api/v1/operator/screen/:roomId/users/:memberId/global-ban` - 全局拉黑用户
  - ✅ `DELETE /api/v1/operator/screen/:roomId/users/:memberId/global-ban` - 解除全局拉黑
  - _Requirements: 9.1, 9.5_

- [x] 8.5 集成全局拉黑检查到WebSocket连接流程
  - ✅ WebSocket Hub 已设置 UserStatusChecker
  - ✅ CommentService.CanUserEnterRoom 已集成全局拉黑检查
  - ✅ 连接前检查用户是否被全局拉黑
  - ✅ 被拉黑用户返回"多次尝试连接失败"提示
  - _Requirements: 9.3_

- [x]* 8.6 编写属性测试：拉黑功能完整性
  - ✅ **Property 13: 拉黑功能完整性**
  - ✅ 测试文件: `global_user_status_property_test.go`
  - **Validates: Requirements 9.1, 9.2, 9.3, 9.5**

- [x] 8.7 Checkpoint - 确保所有测试通过
  - ✅ 所有属性测试通过

## 9. 前端集成（Tenant Web）

- [x] 9.1 中控台基础界面
  - ✅ `frontend/tenant-web/src/views/live/screen.vue` 已存在
  - ✅ 基础布局和组件已实现
  - _Requirements: 1.1, 2.1_

- [x] 9.2 更新中控台在线人数显示
  - ✅ 已添加 `getOnlineCount` API 函数
  - ✅ 前端已有在线人数显示组件
  - _Requirements: 1.1, 1.3_

- [x] 9.3 更新中控台销售数据显示
  - ✅ 销售金额和订单数量已正确显示
  - ✅ WebSocket 实时数据更新已实现
  - _Requirements: 2.1, 2.2_

- [x] 9.4 更新用户列表标签页
  - ✅ 在线/离线/禁言/拉黑四个标签页已实现
  - ✅ 用户列表和操作按钮已实现
  - _Requirements: 1.3, 7.1, 8.7, 9.4_

- [x] 9.5 实现全局禁言操作界面
  - ✅ 已添加 `globalMuteUser`, `globalUnmuteUser`, `listGlobalMutedUsers` API 函数
  - ✅ 支持禁言时效选择（10分钟、30分钟、1小时、24小时、永久）
  - ✅ 后端 API 已完成
  - _Requirements: 8.2, 8.7, 8.8_

- [x] 9.6 实现全局拉黑操作界面
  - ✅ 已添加 `globalBanUser`, `globalUnbanUser`, `listGlobalBannedUsers` API 函数
  - ✅ 后端 API 已完成
  - _Requirements: 9.1, 9.4, 9.5_

- [x] 9.7 优化商品讲解交互
  - ✅ 上车时自动开始讲解（后端已实现）
  - ✅ 下车时自动结束讲解（后端已实现）
  - ✅ 讲解商品置顶显示（后端已实现）
  - ✅ 商品讲解消息包含库存状态
  - _Requirements: 5.1, 5.3, 5.5_

## 10. 前端集成（H5/小程序）

- [x] 10.1 优化WebSocket消息处理
  - ✅ 处理商品讲解消息显示弹窗（含库存状态）
  - ✅ 处理商品列表更新消息（product_update）
  - ✅ 处理销售数据更新消息（sales_update）
  - ✅ 处理禁言通知消息（mute_notice）
  - _Requirements: 3.2, 4.2, 8.3_

- [x] 10.2 实现新用户讲解状态同步
  - ✅ 进入直播间后接收当前讲解商品（后端已实现推送）
  - ✅ 显示讲解弹窗（handleProductExplain 函数）
  - _Requirements: 5.8_

- [x] 10.3 实现售罄商品处理
  - ✅ 商品列表显示售罄标签（sold-out-tag）
  - ✅ 讲解弹窗显示售罄状态
  - ✅ 售罄商品禁止购买操作（handleBuyProduct 检查）
  - ✅ RoomProduct 接口添加 stock 和 is_sold_out 字段
  - _Requirements: 5.6_

- [x] 10.4 Final Checkpoint - 确保所有测试通过
  - ✅ H5/小程序前端集成完成

---

## 实现总结

### 已完成的核心功能
1. ✅ 数据库迁移和模型定义（全局禁言/拉黑表）
2. ✅ WebSocket Hub 用户连接管理和状态同步
3. ✅ 在线人数和用户列表功能
4. ✅ 销售数据显示和实时推送
5. ✅ 商品上架与讲解联动（上车自动讲解、下车自动取消）
6. ✅ 商品讲解消息推送（含库存状态）
7. ✅ 全局禁言功能（Repository、Service、Handler）
8. ✅ 全局拉黑功能（Repository、Service、Handler）
9. ✅ 前端 API 集成（Tenant Web）
10. ✅ H5/小程序前端集成

### 已完成的属性测试
所有属性测试已实现并通过验证：

| 属性 | 测试文件 | 验证需求 |
|------|---------|---------|
| Property 1: 在线人数一致性 | `live_screen_property_test.go` | 1.1, 1.3 |
| Property 2: 销售数据计算正确性 | `sales_data_property_test.go` | 2.1, 2.4 |
| Property 3: 商品讲解消息完整性 | `product_message_property_test.go` | 3.1, 3.2 |
| Property 4: 商品状态变更消息推送 | `product_message_property_test.go` | 4.1-4.4 |
| Property 5: 单一讲解约束 | `room_product_property_test.go` | 5.2 |
| Property 6: 上车自动讲解 | `room_product_property_test.go` | 5.1, 5.2 |
| Property 7: 下架与讲解状态联动 | `room_product_property_test.go` | 5.3, 5.4 |
| Property 8: 手动讲解前置条件约束 | `room_product_property_test.go` | 5.9 |
| Property 9: 新用户讲解状态同步 | `product_message_property_test.go` | 5.8 |
| Property 10: 用户连接状态同步 | `live_screen_property_test.go` | 6.1, 6.2 |
| Property 11: 离线用户列表正确性 | `live_screen_property_test.go` | 7.1, 7.4 |
| Property 12: 禁言功能完整性 | `global_user_status_property_test.go` | 8.1, 8.4, 8.6, 8.8 |
| Property 13: 拉黑功能完整性 | `global_user_status_property_test.go` | 9.1-9.3, 9.5 |

测试框架：gopter (Go Property Testing)
每个属性测试运行 100 次迭代
