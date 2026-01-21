# Implementation Plan

## Phase 1: 后端优化与完善

- [x] 1. 后端API完善





  - [x] 1.1 实现意见反馈API


    - 创建 feedback handler、service、repository
    - 实现 POST /feedbacks（提交反馈）
    - 实现 GET /feedbacks（反馈列表）
    - 实现 GET /feedbacks/:id（反馈详情）
    - 创建 feedbacks 数据表
    - _Requirements: 29.2, 29.3, 29.4, 29.5, 29.6_

  - [x] 1.2 编写意见反馈API属性测试

    - **Property 10: Feedback Submission Round Trip**
    - **Validates: Requirements 29.2, 29.3, 29.4, 29.5**
  - [x] 1.3 实现分享追踪API


    - 实现 POST /share/record（记录分享行为）
    - 实现 GET /user/promoter/share-stats（分享统计）
    - 创建 share_records 数据表
    - _Requirements: 23.3, 23.4_

  - [x] 1.4 编写分享追踪属性测试

    - **Property 15: Share Tracking Binding**
    - **Property 16: Share Commission Attribution**
    - **Validates: Requirements 23.3, 23.4**
  - [x] 1.5 确认并完善客服配置API


    - 确认 GET /shop/customer-service 返回微信客服配置
    - 添加 corpId 和 url 字段支持
    - _Requirements: 21.3_

- [x] 2. 后端性能优化


  - [x] 2.1 实现Redis缓存层
    - 商品详情缓存（TTL 5分钟）
    - 分类列表缓存（TTL 30分钟）
    - DIY页面配置缓存（TTL 10分钟）
    - 功能开关配置缓存（TTL 5分钟）
    - _Requirements: 25.1, 25.2_
  - [x] 2.2 编写缓存一致性属性测试
    - **Property 6: Cache Read-Through Consistency**
    - **Property 7: Cache Invalidation on Modification**
    - **Validates: Requirements 25.1, 25.2, 25.3**
  - [x] 2.3 数据库查询优化
    - 检查并添加必要索引
    - 优化N+1查询问题
    - 确保常用查询响应时间<100ms
    - _Requirements: 25.5_
  - [x] 2.4 实现API限流
    - 添加请求频率限制中间件
    - 配置不同接口的限流策略
    - _Requirements: 25.4_

- [x] 3. Checkpoint - 确保后端API测试通过













  - 确保所有测试通过，如有问题请询问用户

## Phase 2: 小程序基础框架

- [x] 4. 项目初始化







  - [x] 4.1 创建微信原生小程序项目


    - 初始化项目目录结构
    - 配置 app.json（窗口、tabBar、权限）
    - 配置分包加载策略
    - _Requirements: 1.1, 1.2, 1.5_
  - [x] 4.2 集成基础依赖


    - 安装 MobX-miniprogram
    - 安装 Vant Weapp 组件库
    - 配置 npm 构建
    - _Requirements: 1.3_
  - [x] 4.3 实现请求封装


    - 创建 services/request.js
    - 实现 Token 自动携带
    - 实现错误统一处理
    - 实现请求重试机制
    - _Requirements: 1.4, 2.4, 2.5_
  - [x] 4.4 编写请求封装属性测试


    - **Property 1: Token Storage After Authentication**
    - **Validates: Requirements 2.4**



- [x] 5. 状态管理与工具






  - [x] 5.1 实现MobX Store

    - 创建 store/user.js（用户状态）
    - 创建 store/cart.js（购物车状态）
    - 创建 store/featureSwitch.js（功能开关）
    - 创建 store/shop.js（店铺配置）
    - _Requirements: 1.3, 28.1_

  - [x] 5.2 编写功能开关属性测试

    - **Property 8: Review Mode Feature Hiding**
    - **Property 9: Feature Switch Page Access Control**
    - **Validates: Requirements 28.2, 28.3, 28.4, 28.5**
  - [x] 5.3 实现工具函数


    - 创建 utils/util.js（通用工具）
    - 创建 utils/format.js（格式化）
    - 创建 utils/validate.js（验证）
    - 创建 utils/storage.js（存储封装）
    - 创建 utils/share.js（分享追踪）
    - _Requirements: 23.3_



- [x] 6. 公共组件开发





  - [x] 6.1 创建通用组件


    - navbar（自定义导航栏）
    - loading（加载状态）
    - empty（空状态）
    - skeleton（骨架屏）
    - _Requirements: 27.1_

  - [x] 6.2 创建业务组件

    - product-card（商品卡片）
    - sku-selector（SKU选择器）
    - coupon-card（优惠券卡片）
    - address-card（地址卡片）
    - _Requirements: 5.2, 7.1_



- [x] 7. Checkpoint - 确保基础框架可用



  - 确保所有测试通过，如有问题请询问用户

## Phase 3: 核心功能开发


- [x] 8. 用户认证模块





  - [x] 8.1 实现登录页面

    - 微信授权登录（wx.login）
    - 手机号获取（getPhoneNumber）
    - Token存储与管理
    - _Requirements: 2.1, 2.2, 2.3, 2.4_

  - [x] 8.2 实现登录状态管理

    - Token过期检测
    - 自动刷新或重新登录
    - 登录拦截器
    - _Requirements: 2.5, 2.6_


- [x] 9. 首页与DIY装修




  - [x] 9.1 实现DIY组件


    - diy-banner（轮播图）
    - diy-product-list（商品列表）
    - diy-category-nav（分类导航）
    - diy-image-ad（图片广告）
    - diy-notice（公告栏）
    - diy-rich-text（富文本）
    - _Requirements: 3.2_
  - [x] 9.2 编写DIY组件属性测试


    - **Property 11: DIY Component Rendering**
    - **Validates: Requirements 3.2**
  - [x] 9.3 实现首页


    - 获取DIY配置并渲染
    - 下拉刷新
    - 无限滚动加载
    - _Requirements: 3.1, 3.3, 3.4, 3.5_

- [x] 10. 商品模块





  - [x] 10.1 实现分类页面


    - 分类树展示
    - 分类筛选商品
    - _Requirements: 4.1, 4.2_
  - [x] 10.2 实现商品列表页


    - 商品列表展示
    - 排序功能（价格、销量、最新）
    - 搜索功能
    - _Requirements: 4.3, 4.4, 4.5_
  - [x] 10.3 实现商品详情页


    - 商品信息展示
    - SKU选择器
    - 加入购物车
    - 立即购买
    - 商品评价
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6_

- [x] 11. 购物车模块






  - [x] 11.1 实现购物车页面

    - 购物车列表展示
    - 数量修改
    - 商品选择
    - 滑动删除
    - 失效商品处理
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.6_
  - [ ]* 11.2 编写购物车属性测试
    - **Property 2: Cart Total Calculation**
    - **Property 3: Unavailable Item Exclusion**
    - **Validates: Requirements 6.2, 6.3, 6.6**

  - [x] 11.3 实现结算跳转

    - 选中商品结算
    - 跳转订单确认页
    - _Requirements: 6.5_

- [x] 12. 订单模块





  - [x] 12.1 实现订单确认页


    - 地址选择
    - 商品列表
    - 优惠券选择
    - 订单金额计算
    - _Requirements: 7.1, 7.2_
  - [x] 12.2 实现支付流程


    - 创建订单
    - 调用微信支付
    - 支付结果处理
    - _Requirements: 7.3, 7.4, 7.5, 7.6_
  - [x] 12.3 实现订单列表页


    - 订单状态Tab
    - 订单列表展示
    - 订单操作（支付、取消）
    - _Requirements: 8.1, 8.3_
  - [x] 12.4 实现订单详情页


    - 订单信息展示
    - 物流跟踪
    - 退款申请
    - 评价功能
    - _Requirements: 8.2, 8.4, 8.5, 8.6_

- [x] 13. Checkpoint - 确保核心功能可用





  - 确保所有测试通过，如有问题请询问用户

## Phase 4: 直播功能开发

- [x] 14. 直播列表与进入





  - [x] 14.1 实现直播列表页


    - 直播间列表展示
    - 直播状态标识
    - 预约提醒
    - _Requirements: 9.1, 9.2, 9.3_
  - [x] 14.2 实现进入直播间


    - 用户状态检查（禁言/拉黑）
    - 进入直播间API调用
    - _Requirements: 9.4, 9.5, 11.8, 11.9_
  - [ ]* 14.3 编写用户状态属性测试
    - **Property 4: Muted User Message Restriction**
    - **Property 5: Banned User Room Access Restriction**
    - **Validates: Requirements 11.8, 11.9**

- [x] 15. 直播间核心功能





  - [x] 15.1 实现视频播放


    - 阿里云播放器集成
    - 播放控制（静音、全屏）
    - 加载状态
    - 错误处理
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7_
  - [x] 15.2 实现WebSocket通信

    - WebSocket连接管理
    - 心跳保活
    - 自动重连
    - 消息处理
    - _Requirements: 11.1, 11.6_
  - [x] 15.3 实现弹幕聊天

    - 弹幕列表展示
    - 发送弹幕
    - 系统消息
    - 发送频率限制
    - 禁言状态处理
    - _Requirements: 11.2, 11.3, 11.4, 11.5, 11.7, 11.8_
  - [x] 15.4 实现点赞互动

    - 点赞功能
    - 点赞动画
    - 分享功能
    - 关注主播
    - _Requirements: 12.1, 12.2, 12.3, 12.4, 12.5_


- [x] 16. 直播间商品与营销




  - [x] 16.1 实现商品展示


    - 商品列表弹窗
    - 讲解中商品卡片
    - 商品购买跳转
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5, 13.6_
  - [x] 16.2 实现红包功能

    - 红包雨动画
    - 红包领取弹窗
    - 悬浮红包倒计时
    - _Requirements: 14.1, 14.2, 14.3, 14.4, 14.5, 14.6, 14.7_
  - [x] 16.3 实现观看奖励与签到

    - 观看奖励领取
    - 签到功能
    - _Requirements: 16.1, 16.2, 16.3, 16.4, 16.5_
  - [x] 16.4 实现跑马灯


    - 跑马灯展示
    - 自定义样式
    - _Requirements: 17.1, 17.2, 17.3, 17.4_


- [x] 17. 直播回放





  - [x] 17.1 实现回放列表页

    - 回放列表展示
    - _Requirements: 18.1_

  - [x] 17.2 实现回放播放页

    - 视频播放控制
    - 商品时间轴同步
    - _Requirements: 18.2, 18.3, 18.4_

- [x] 18. 连麦功能（可选）




  - [ ]* 18.1 实现RTC连麦
    - 连麦申请
    - 连麦加入/退出
    - 视频展示
    - _Requirements: 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7_

- [x] 19. Checkpoint - 确保直播功能可用





  - 确保所有测试通过，如有问题请询问用户

## Phase 5: 用户中心功能

- [x] 20. 用户中心主页






  - [x] 20.1 实现用户中心页面

    - 用户信息展示
    - 快捷入口菜单
    - 订单统计
    - _Requirements: 19.1_


- [x] 21. 个人资料





  - [x] 21.1 实现个人资料编辑

    - 头像修改（wx.chooseAvatar）
    - 昵称修改（type="nickname"）
    - 性别修改
    - _Requirements: 20.1, 20.2, 20.3, 20.4, 20.5, 20.6, 20.7_

- [x] 22. 地址管理






  - [x] 22.1 实现地址列表

    - 地址列表展示
    - 新增/编辑/删除地址
    - 设置默认地址
    - _Requirements: 19.2_


- [x] 23. 优惠券





  - [x] 23.1 实现优惠券功能

    - 我的优惠券列表
    - 领券中心
    - 优惠券使用
    - _Requirements: 24.1, 24.2, 24.3, 24.4, 24.5_

- [x] 24. 收藏






  - [x] 24.1 实现收藏列表

    - 收藏商品展示
    - 取消收藏
    - 跳转商品详情
    - _Requirements: 19.4_

- [x] 25. 分销推广





  - [x] 25.1 实现推广中心


    - 推广员信息展示
    - 佣金统计
    - 申请成为推广员
    - _Requirements: 23.1_

  - [x] 25.2 实现团队管理

    - 团队成员列表
    - 直推/间推筛选
    - _Requirements: 23.2_

  - [x] 25.3 实现佣金明细

    - 佣金记录列表
    - 佣金状态筛选
    - _Requirements: 23.4_

  - [x] 25.4 实现提现功能

    - 提现申请
    - 提现记录
    - _Requirements: 23.5_
  - [ ]* 25.5 编写分销属性测试
    - **Property 12: Commission Calculation Consistency**
    - **Property 13: Withdrawal Amount Validation**
    - **Property 14: Promoter Referral Code Uniqueness**
    - **Validates: Requirements 23.4, 23.5, 23.3**

  - [x] 25.6 实现分享功能

    - 生成分享链接/海报
    - 分享追踪参数
    - _Requirements: 23.3_


- [x] 26. 红包管理





  - [x] 26.1 实现红包列表

    - 红包余额展示
    - 领取记录
    - _Requirements: 14.8_


- [x] 27. 帮助中心





  - [x] 27.1 实现帮助中心

    - 文章分类
    - 文章列表
    - 文章详情
    - 用户协议/隐私政策
    - _Requirements: 22.1, 22.2, 22.3, 22.4, 22.5, 22.6, 22.7_


- [x] 28. 在线客服





  - [x] 28.1 实现客服入口

    - 调用 wx.openCustomerServiceChat
    - 配置获取与错误处理
    - _Requirements: 21.1, 21.2, 21.3, 21.4, 21.5_


- [x] 29. 意见反馈





  - [x] 29.1 实现反馈提交

    - 反馈表单
    - 图片上传
    - _Requirements: 29.1, 29.2_

  - [x] 29.2 实现反馈列表

    - 我的反馈列表
    - 反馈详情与回复
    - _Requirements: 29.3, 29.4, 29.5_


- [x] 30. Checkpoint - 确保用户中心功能可用




  - 确保所有测试通过，如有问题请询问用户

## Phase 6: 系统优化与测试

- [x] 31. 功能开关集成






  - [x] 31.1 实现功能开关

    - 启动时获取配置
    - 页面访问控制
    - 功能入口隐藏
    - _Requirements: 28.1, 28.2, 28.3, 28.4, 28.5, 28.6, 28.7, 28.8, 28.9_

- [x] 32. 性能优化






  - [x] 32.1 小程序性能优化

    - 分包加载优化
    - 图片懒加载
    - setData优化
    - 预加载策略
    - _Requirements: 27.1, 27.2, 27.3, 27.4, 27.5_

- [x] 33. 最终测试





  - [x] 33.1 集成测试



    - 全流程测试
    - 兼容性测试
    - 性能测试
  - [x] 33.2 回归测试



    - 确保管理端功能正常
    - API兼容性验证
    - _Requirements: 26.5_

- [x] 34. Final Checkpoint - 确保所有功能可用





  - 确保所有测试通过，如有问题请询问用户
