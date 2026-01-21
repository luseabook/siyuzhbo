# Requirements Document

## Introduction

本文档定义了直播间中控台功能修复和优化的需求。当前系统存在以下问题：
1. 在线人数不显示 - 中控台在线人数和在线列表都没有显示
2. 销售数据不显示 - 中控端卖了多少钱，数据里面不显示
3. 商品讲解弹窗问题 - 弹讲解的时候，有很多粉丝弹不出来
4. 商品切换需要刷新 - 换商品的时候，需要刷新或退出重进才能看到
5. 商品上架与讲解逻辑问题 - 商品下架后仍在讲解状态，上架和讲解的关系逻辑需要优化

## Glossary

- **Live_Control_Panel**: 直播中控台，主播和运营人员用于管理直播间的后台界面
- **Online_Count**: 在线人数，当前正在观看直播的用户数量
- **Online_List**: 在线列表，当前在线用户的详细列表
- **Sales_Amount**: 销售金额，直播间内产生的订单总金额
- **Product_Explaining**: 商品讲解状态，标识当前正在讲解的商品
- **Product_Online_Status**: 商品上架状态，标识商品是否在直播间购物袋中可见
- **WebSocket_Hub**: WebSocket连接管理中心，负责实时消息推送
- **Room_Users**: 直播间用户表，记录进入直播间的用户信息
- **User_Mute_Records**: 用户禁言记录表，记录全局禁言状态和时效
- **User_Ban_Records**: 用户拉黑记录表，记录全局拉黑状态
- **Mute_Status**: 禁言状态，被禁言用户无法在任何直播间发送弹幕消息
- **Ban_Status**: 拉黑状态，被拉黑用户无法进入任何直播间

## Requirements

### Requirement 1

**User Story:** As a 直播运营人员, I want to 在中控台看到实时在线人数和在线用户列表, so that I can 了解直播间的人气情况并与观众互动。

#### Acceptance Criteria

1. WHEN 运营人员打开直播中控台 THEN Live_Control_Panel SHALL 显示当前在线人数，数值从WebSocket_Hub获取实时连接数
2. WHEN 用户进入或离开直播间 THEN Live_Control_Panel SHALL 在3秒内更新在线人数显示
3. WHEN 运营人员点击在线人数区域 THEN Live_Control_Panel SHALL 展示在线用户列表，包含用户昵称和头像
4. WHEN Room_Users表中没有用户记录 THEN Live_Control_Panel SHALL 显示在线人数为0，在线列表显示空状态提示

### Requirement 2

**User Story:** As a 直播运营人员, I want to 在中控台看到实时销售数据, so that I can 了解直播带货的效果。

#### Acceptance Criteria

1. WHEN 运营人员打开直播中控台 THEN Live_Control_Panel SHALL 显示当前直播间的销售金额和订单数量
2. WHEN 直播间产生新订单 THEN Live_Control_Panel SHALL 在3秒内更新销售金额和订单数量
3. WHEN 直播间没有订单 THEN Live_Control_Panel SHALL 显示销售金额为0.00元，订单数量为0
4. WHEN 查询销售数据 THEN Live_Control_Panel SHALL 只统计当前直播间关联的已支付订单

### Requirement 3

**User Story:** As a 直播观众, I want to 在主播讲解商品时看到商品弹窗, so that I can 快速了解商品信息并购买。

#### Acceptance Criteria

1. WHEN 主播开始讲解商品 THEN Live_Control_Panel SHALL 通过WebSocket向所有在线用户推送商品讲解消息
2. WHEN 用户收到商品讲解消息 THEN 用户端 SHALL 显示商品弹窗，包含商品名称、图片、价格信息
3. WHEN WebSocket连接断开 THEN 用户端 SHALL 自动重连并同步当前讲解商品状态
4. WHEN 商品讲解消息推送失败 THEN Live_Control_Panel SHALL 记录失败日志并重试推送

### Requirement 4

**User Story:** As a 直播观众, I want to 在主播切换商品时自动看到新商品, so that I can 无需手动刷新页面。

#### Acceptance Criteria

1. WHEN 主播切换讲解商品 THEN Live_Control_Panel SHALL 通过WebSocket推送商品切换消息
2. WHEN 用户收到商品切换消息 THEN 用户端 SHALL 自动更新商品列表和当前讲解商品显示
3. WHEN 主播将商品加入购物袋 THEN Live_Control_Panel SHALL 通过WebSocket推送商品列表更新消息
4. WHEN 主播将商品移出购物袋 THEN Live_Control_Panel SHALL 通过WebSocket推送商品列表更新消息

### Requirement 5

**User Story:** As a 直播运营人员, I want to 商品上架与讲解状态联动管理, so that I can 像抖音/快手一样流畅地管理直播间商品。

#### Acceptance Criteria

1. WHEN 运营人员将商品加入购物袋（上车） THEN Live_Control_Panel SHALL 自动开始讲解该商品
2. WHEN 运营人员开始讲解新商品 THEN Live_Control_Panel SHALL 自动结束当前正在讲解的商品（同一时间只能讲解一个商品）
3. WHEN 运营人员将商品移出购物袋（下车） THEN Live_Control_Panel SHALL 自动取消该商品的讲解状态
4. WHEN 商品被移出购物袋且正在讲解 THEN Live_Control_Panel SHALL 通过WebSocket推送讲解结束消息
5. WHEN 商品开始讲解 THEN Live_Control_Panel SHALL 在购物袋列表中将该商品置顶显示
6. WHEN 商品库存为0且正在讲解 THEN Live_Control_Panel SHALL 在商品信息中标记"已售罄"状态，用户端显示售罄但禁止购买
7. WHEN 商品讲解状态变更 THEN Live_Control_Panel SHALL 同步更新数据库中的is_explaining字段并通过WebSocket实时推送
8. WHEN 新用户进入直播间 THEN 系统 SHALL 立即推送当前正在讲解的商品信息，确保新用户能看到讲解弹窗
9. WHEN 运营人员手动点击讲解按钮 THEN Live_Control_Panel SHALL 切换到讲解该商品（商品必须已在购物袋中）

### Requirement 6

**User Story:** As a 系统管理员, I want to 在线人数数据准确可靠, so that I can 提供准确的运营数据支持。

#### Acceptance Criteria

1. WHEN 用户通过WebSocket连接直播间 THEN WebSocket_Hub SHALL 记录用户连接信息到Room_Users表
2. WHEN 用户WebSocket连接断开 THEN WebSocket_Hub SHALL 更新Room_Users表中用户的在线状态
3. WHEN 查询在线人数 THEN Live_Control_Panel SHALL 优先从WebSocket_Hub获取实时连接数
4. WHEN WebSocket_Hub数据不可用 THEN Live_Control_Panel SHALL 从Room_Users表查询is_online为true的记录数

### Requirement 7

**User Story:** As a 直播运营人员, I want to 在中控台查看和管理离线用户列表, so that I can 了解曾经进入直播间的用户情况。

#### Acceptance Criteria

1. WHEN 运营人员点击离线列表标签 THEN Live_Control_Panel SHALL 显示所有is_online为false的用户列表
2. WHEN 用户从在线变为离线 THEN Live_Control_Panel SHALL 在3秒内更新离线列表
3. WHEN 离线列表为空 THEN Live_Control_Panel SHALL 显示空状态提示信息
4. WHEN 查询离线用户 THEN Live_Control_Panel SHALL 显示用户昵称、头像和最后在线时间

### Requirement 8

**User Story:** As a 直播运营人员, I want to 禁言违规用户, so that I can 维护直播间秩序。

#### Acceptance Criteria

1. WHEN 运营人员对用户执行禁言操作 THEN Live_Control_Panel SHALL 在User_Mute_Records表中记录禁言状态，禁言范围为全局（所有直播间）
2. WHEN 运营人员执行禁言操作 THEN Live_Control_Panel SHALL 提供禁言时效选项：10分钟、30分钟、1小时、24小时、永久
3. WHEN 用户被禁言 THEN Live_Control_Panel SHALL 通过WebSocket通知该用户禁言状态和剩余时间
4. WHEN 被禁言用户尝试发送弹幕 THEN 系统 SHALL 拒绝消息发送并返回禁言提示及剩余时间
5. WHEN 被禁言用户进入直播间 THEN 系统 SHALL 允许观看直播和查看商品，仅禁止发送弹幕
6. WHEN 禁言时效到期 THEN 系统 SHALL 自动解除禁言状态并通知用户
7. WHEN 运营人员点击禁言列表标签 THEN Live_Control_Panel SHALL 显示所有被禁言用户列表，包含禁言时间和剩余时长
8. WHEN 运营人员对禁言用户执行解除禁言操作 THEN Live_Control_Panel SHALL 更新User_Mute_Records表并通知用户

### Requirement 9

**User Story:** As a 直播运营人员, I want to 拉黑恶意用户, so that I can 阻止恶意用户进入任何直播间。

#### Acceptance Criteria

1. WHEN 运营人员对用户执行拉黑操作 THEN Live_Control_Panel SHALL 在User_Ban_Records表中记录拉黑状态，拉黑范围为全局（所有直播间）
2. WHEN 用户被拉黑且当前在直播间内 THEN Live_Control_Panel SHALL 立即强制断开该用户的WebSocket连接并踢出直播间
3. WHEN 被拉黑用户尝试进入任何直播间 THEN 系统 SHALL 拒绝连接并显示提示："多次尝试连接失败"
4. WHEN 运营人员点击拉黑列表标签 THEN Live_Control_Panel SHALL 显示所有被拉黑用户列表，包含拉黑时间
5. WHEN 运营人员对拉黑用户执行解除拉黑操作 THEN Live_Control_Panel SHALL 更新User_Ban_Records表允许用户重新进入直播间

