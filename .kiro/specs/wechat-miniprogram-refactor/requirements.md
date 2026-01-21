# Requirements Document

## Introduction

本文档定义了将现有uni-app开发的直播电商小程序重构为微信原生小程序的需求规范。系统是一个SaaS直播带货平台，包含直播、商品、订单、营销活动等核心功能模块。重构目标是完全放弃H5端支持，使用微信原生技术栈(WXML/WXSS/JavaScript)重新实现所有小程序功能，同时对Go后端进行性能优化，确保不影响现有平台管理端和租户管理端的正常运行。

## Glossary

- **Miniprogram**: 微信原生小程序，使用WXML/WXSS/JavaScript开发的微信应用
- **uni-app**: 跨平台开发框架，当前H5前端使用的技术栈
- **tenant-backend**: 租户后端服务，为小程序和租户管理端提供API
- **admin-backend**: 平台管理后端服务，为平台管理端提供API
- **SaaS**: Software as a Service，多租户软件即服务架构
- **DIY Page**: 可视化装修页面，支持拖拽组件自定义页面布局
- **Live Room**: 直播间，支持实时视频直播和商品展示
- **RTC**: Real-Time Communication，实时通信技术
- **Distribution**: 分销系统，支持多级分销和佣金计算
- **Seckill**: 秒杀活动，限时限量抢购功能
- **Combination**: 拼团活动，多人成团享优惠功能
- **Redis Cache**: Redis缓存层，用于缓存热点数据提升性能
- **JWT**: JSON Web Token，用于用户身份认证

## Requirements

### Requirement 1: 小程序基础框架搭建

**User Story:** As a developer, I want to set up a native WeChat miniprogram project structure, so that I can build all features using native WeChat technologies.

#### Acceptance Criteria

1. WHEN the miniprogram project is initialized THEN the Miniprogram SHALL contain standard directory structure including pages, components, services, utils, and config directories
2. WHEN the miniprogram loads THEN the Miniprogram SHALL configure app.json with correct window settings, tabBar configuration, and permission declarations
3. WHEN the miniprogram starts THEN the Miniprogram SHALL initialize global state management using MobX-miniprogram or equivalent lightweight solution
4. WHEN API requests are made THEN the Miniprogram SHALL use a unified request wrapper that handles authentication tokens, error responses, and request retries
5. WHEN the miniprogram builds THEN the Miniprogram SHALL support subpackage loading to reduce initial load time below 2MB for main package

### Requirement 2: 用户认证与登录

**User Story:** As a user, I want to log in using my WeChat account, so that I can access personalized features and make purchases.

#### Acceptance Criteria

1. WHEN a user opens the miniprogram for the first time THEN the Miniprogram SHALL request WeChat login authorization and obtain user session
2. WHEN the user grants authorization THEN the Miniprogram SHALL call wx.login to get code and exchange it for session via tenant-backend API
3. WHEN the user needs phone number THEN the Miniprogram SHALL use getPhoneNumber button component to obtain encrypted phone data
4. WHEN authentication succeeds THEN the Miniprogram SHALL store JWT token in local storage and include it in subsequent API requests
5. WHEN the JWT token expires THEN the Miniprogram SHALL automatically refresh the token or redirect user to re-login
6. IF the user denies authorization THEN the Miniprogram SHALL display a prompt explaining required permissions and provide retry option

### Requirement 3: 首页与DIY装修页面

**User Story:** As a user, I want to see a customized homepage with banners, products, and navigation, so that I can quickly find what I'm looking for.

#### Acceptance Criteria

1. WHEN the homepage loads THEN the Miniprogram SHALL fetch DIY page configuration from tenant-backend and render components dynamically
2. WHEN rendering DIY components THEN the Miniprogram SHALL support banner carousel, product list, category navigation, image ads, notice bar, and rich text components
3. WHEN a banner is tapped THEN the Miniprogram SHALL navigate to the configured target page or external link
4. WHEN product list loads THEN the Miniprogram SHALL display product image, name, price, and sales count with lazy loading for images
5. WHEN the page scrolls THEN the Miniprogram SHALL implement pull-down refresh and infinite scroll for product lists

### Requirement 4: 商品浏览与搜索

**User Story:** As a user, I want to browse and search products by category, so that I can find items I want to purchase.

#### Acceptance Criteria

1. WHEN the category page loads THEN the Miniprogram SHALL display hierarchical category tree with icons and names
2. WHEN a category is selected THEN the Miniprogram SHALL filter and display products belonging to that category
3. WHEN the user enters search keywords THEN the Miniprogram SHALL query products matching the keywords and display results with highlighting
4. WHEN viewing product list THEN the Miniprogram SHALL support sorting by price, sales, and newest
5. WHEN the user taps a product THEN the Miniprogram SHALL navigate to product detail page showing images, specifications, description, and reviews

### Requirement 5: 商品详情页

**User Story:** As a user, I want to view detailed product information, so that I can make informed purchase decisions.

#### Acceptance Criteria

1. WHEN the product detail page loads THEN the Miniprogram SHALL display product images in swiper, price, original price, stock, and sales count
2. WHEN the product has specifications THEN the Miniprogram SHALL display SKU selector allowing user to choose size, color, or other attributes
3. WHEN a SKU is selected THEN the Miniprogram SHALL update displayed price and stock based on selected specification
4. WHEN the user taps add to cart THEN the Miniprogram SHALL add the product with selected SKU and quantity to shopping cart
5. WHEN the user taps buy now THEN the Miniprogram SHALL navigate to order confirmation page with selected product
6. WHEN the product has reviews THEN the Miniprogram SHALL display review list with user avatar, rating, content, and images

### Requirement 6: 购物车管理

**User Story:** As a user, I want to manage my shopping cart, so that I can review and modify items before checkout.

#### Acceptance Criteria

1. WHEN the cart page loads THEN the Miniprogram SHALL display all cart items with product image, name, SKU, price, and quantity
2. WHEN the user changes quantity THEN the Miniprogram SHALL update item quantity and recalculate total price
3. WHEN the user selects items THEN the Miniprogram SHALL calculate selected items total and enable checkout button
4. WHEN the user swipes left on an item THEN the Miniprogram SHALL reveal delete button to remove item from cart
5. WHEN the user taps checkout THEN the Miniprogram SHALL navigate to order confirmation with selected cart items
6. IF a cart item becomes unavailable THEN the Miniprogram SHALL mark the item as invalid and exclude it from checkout

### Requirement 7: 订单流程

**User Story:** As a user, I want to place orders and complete payment, so that I can purchase products.

#### Acceptance Criteria

1. WHEN the order confirmation page loads THEN the Miniprogram SHALL display delivery address, product list, available coupons, and order total
2. WHEN the user selects a coupon THEN the Miniprogram SHALL apply discount and recalculate order total
3. WHEN the user submits order THEN the Miniprogram SHALL create order via tenant-backend API and return order ID
4. WHEN payment is initiated THEN the Miniprogram SHALL call wx.requestPayment with WeChat Pay parameters from backend
5. WHEN payment succeeds THEN the Miniprogram SHALL navigate to payment success page and update order status
6. IF payment fails or is cancelled THEN the Miniprogram SHALL display error message and allow retry or return to order list

### Requirement 8: 订单管理

**User Story:** As a user, I want to view and manage my orders, so that I can track deliveries and handle after-sales.

#### Acceptance Criteria

1. WHEN the order list page loads THEN the Miniprogram SHALL display orders grouped by status with tabs for all, pending payment, pending shipment, shipped, and completed
2. WHEN viewing order detail THEN the Miniprogram SHALL display order items, delivery info, payment info, and order timeline
3. WHEN an order is pending payment THEN the Miniprogram SHALL display pay button and countdown timer for order expiration
4. WHEN an order is shipped THEN the Miniprogram SHALL display logistics tracking information
5. WHEN the user requests refund THEN the Miniprogram SHALL navigate to refund application page with reason selection and description input
6. WHEN an order is completed THEN the Miniprogram SHALL enable review submission for purchased products

### Requirement 9: 直播列表与进入

**User Story:** As a user, I want to browse and enter live rooms, so that I can watch live streams and shop.

#### Acceptance Criteria

1. WHEN the live list page loads THEN the Miniprogram SHALL display ongoing and upcoming live rooms with cover image, title, anchor name, and viewer count
2. WHEN a live room is ongoing THEN the Miniprogram SHALL display "直播中" badge with pulsing animation
3. WHEN a live room is scheduled THEN the Miniprogram SHALL display scheduled start time
4. WHEN the user taps a live room THEN the Miniprogram SHALL navigate to live room page and call enterLiveRoom API
5. WHEN entering live room THEN the Miniprogram SHALL connect to live stream using live-player component with playback URL from backend

### Requirement 10: 直播间视频播放

**User Story:** As a user, I want to watch live video smoothly, so that I can enjoy the live shopping experience.

#### Acceptance Criteria

1. WHEN the live room loads THEN the Miniprogram SHALL display video player with autoplay enabled and controls hidden
2. WHILE video is loading THEN the Miniprogram SHALL display loading spinner with "直播加载中" text
3. WHEN the user taps mute button THEN the Miniprogram SHALL toggle audio mute state
4. WHEN the user taps fullscreen THEN the Miniprogram SHALL switch between portrait and landscape modes
5. WHEN the live ends THEN the Miniprogram SHALL display end overlay with cover image and "观看回放" button if playback is available
6. IF video playback fails THEN the Miniprogram SHALL display error message and provide retry option
7. IF network connection is unstable THEN the Miniprogram SHALL attempt reconnection and display buffering indicator

### Requirement 11: 直播间弹幕与聊天

**User Story:** As a user, I want to send and view chat messages in live room, so that I can interact with anchor and other viewers.

#### Acceptance Criteria

1. WHEN entering live room THEN the Miniprogram SHALL establish WebSocket connection for real-time messaging
2. WHILE in live room THEN the Miniprogram SHALL display scrolling chat messages with user nickname, avatar, and content
3. WHEN a message is from anchor THEN the Miniprogram SHALL display "主播" badge next to nickname
4. WHEN the user types message and taps send THEN the Miniprogram SHALL submit message via WebSocket and display in chat list
5. WHEN system event occurs (user enter, product explain) THEN the Miniprogram SHALL display system message notification
6. IF WebSocket disconnects THEN the Miniprogram SHALL attempt automatic reconnection with 3-second interval
7. WHEN sending messages too frequently THEN the Miniprogram SHALL display rate limit warning and disable input temporarily
8. IF the user is muted in current room THEN the Miniprogram SHALL disable message input and display "您已被禁言" prompt
9. IF the user is globally banned by tenant THEN the Miniprogram SHALL prevent entering any live room and display "您已被拉黑，无法进入直播间" message

### Requirement 12: 直播间点赞与互动

**User Story:** As a user, I want to like and interact in live room, so that I can show support for the anchor.

#### Acceptance Criteria

1. WHEN the user taps like button THEN the Miniprogram SHALL call likeLiveRoom API and increment like count display
2. WHEN like is successful THEN the Miniprogram SHALL display floating heart animation rising from bottom
3. WHEN other users like THEN the Miniprogram SHALL receive WebSocket message and update like count with animation
4. WHEN the user taps share button THEN the Miniprogram SHALL display share prompt for WeChat sharing
5. WHEN the user taps follow button THEN the Miniprogram SHALL follow the anchor and update button state

### Requirement 13: 直播间商品展示

**User Story:** As a user, I want to view and purchase products showcased in live room, so that I can buy items the anchor recommends.

#### Acceptance Criteria

1. WHEN the user taps product button THEN the Miniprogram SHALL display product list modal with all live room products
2. WHEN viewing product list THEN the Miniprogram SHALL display product image, name, price, sales count, and index number
3. WHEN anchor explains a product THEN the Miniprogram SHALL receive WebSocket message and display explaining product card overlay
4. WHEN explaining product card is shown THEN the Miniprogram SHALL highlight the product with "讲解中" badge in product list
5. WHEN the user taps product in list or overlay THEN the Miniprogram SHALL navigate to product detail page
6. WHEN the user taps buy button on product THEN the Miniprogram SHALL add product to cart or navigate to order confirmation

### Requirement 14: 直播间红包功能

**User Story:** As a user, I want to grab red packets in live room and manage my red packet balance, so that I can get rewards while watching and use them for purchases.

#### Acceptance Criteria

1. WHEN anchor sends red packet THEN the Miniprogram SHALL receive WebSocket message and display red packet rain animation
2. WHILE red packet rain is active THEN the Miniprogram SHALL display falling red packet icons for configured duration
3. WHEN the user taps red packet during rain THEN the Miniprogram SHALL display red packet claim popup
4. WHEN the user claims red packet THEN the Miniprogram SHALL call API and display claim result with amount
5. WHEN red packet is claimed successfully THEN the Miniprogram SHALL display congratulation message in chat
6. IF red packet is depleted THEN the Miniprogram SHALL display "红包已被抢完" message
7. WHEN timed red packets are active THEN the Miniprogram SHALL display floating red packet icon with countdown
8. WHEN viewing my red packets in user center THEN the Miniprogram SHALL display available balance and claim history
9. WHEN checking out THEN the Miniprogram SHALL allow applying red packet balance as payment deduction

### Requirement 15: 直播间连麦功能

**User Story:** As a user, I want to apply for video call with anchor, so that I can interact face-to-face during live stream.

#### Acceptance Criteria

1. WHEN RTC is enabled for live room THEN the Miniprogram SHALL display connect button in side actions
2. WHEN the user taps connect button THEN the Miniprogram SHALL submit RTC application request
3. WHEN anchor approves application THEN the Miniprogram SHALL receive WebSocket message and join RTC channel
4. WHILE in RTC session THEN the Miniprogram SHALL display user's video feed alongside live stream
5. WHEN the user or anchor ends RTC THEN the Miniprogram SHALL leave RTC channel and restore normal view
6. IF RTC application is rejected THEN the Miniprogram SHALL display rejection message
7. WHEN another user joins RTC THEN the Miniprogram SHALL display system message notification

### Requirement 16: 直播间观看奖励与签到

**User Story:** As a user, I want to earn rewards for watching live stream, so that I am incentivized to stay longer.

#### Acceptance Criteria

1. WHEN watch reward feature is enabled THEN the Miniprogram SHALL display reward button in side actions
2. WHEN watch duration reaches reward threshold THEN the Miniprogram SHALL enable reward claim button
3. WHEN the user claims watch reward THEN the Miniprogram SHALL call API and display earned points or amount
4. WHEN sign-in feature is enabled THEN the Miniprogram SHALL display sign-in button in side actions
5. WHEN the user taps sign-in THEN the Miniprogram SHALL call API and display sign-in success with reward

### Requirement 17: 直播间跑马灯

**User Story:** As a user, I want to see scrolling announcements in live room, so that I am informed of important messages.

#### Acceptance Criteria

1. WHEN marquee feature is enabled THEN the Miniprogram SHALL display scrolling text banner at top of video
2. WHEN marquee content is configured THEN the Miniprogram SHALL animate text scrolling from right to left
3. WHEN marquee has custom color THEN the Miniprogram SHALL apply configured text color
4. WHEN marquee has custom speed THEN the Miniprogram SHALL adjust animation duration accordingly

### Requirement 18: 直播回放

**User Story:** As a user, I want to watch live stream replays, so that I can view missed broadcasts and purchase products.

#### Acceptance Criteria

1. WHEN the playback list page loads THEN the Miniprogram SHALL display available replays with thumbnail, title, duration, and view count
2. WHEN playing a replay THEN the Miniprogram SHALL use video component with playback controls including progress bar, play/pause, and fullscreen
3. WHILE watching replay THEN the Miniprogram SHALL display synchronized product showcases at original timestamps
4. WHEN the user seeks to a position THEN the Miniprogram SHALL update video position and load corresponding product showcase

### Requirement 19: 用户中心

**User Story:** As a user, I want to manage my profile and access account features, so that I can personalize my experience.

#### Acceptance Criteria

1. WHEN the user center page loads THEN the Miniprogram SHALL display user avatar, nickname, membership level, and quick access menu
2. WHEN the user taps address management THEN the Miniprogram SHALL navigate to address list with add, edit, and delete capabilities
3. WHEN the user taps my coupons THEN the Miniprogram SHALL display available, used, and expired coupons
4. WHEN the user taps my collections THEN the Miniprogram SHALL display favorited products with quick navigation to detail
5. WHEN the user taps customer service THEN the Miniprogram SHALL navigate to online customer service chat page
6. WHEN the user taps help center THEN the Miniprogram SHALL navigate to help articles list page

### Requirement 20: 个人资料编辑

**User Story:** As a user, I want to edit my profile information, so that I can keep my account details up to date.

#### Acceptance Criteria

1. WHEN the profile edit page loads THEN the Miniprogram SHALL display current avatar, nickname, gender, and phone number
2. WHEN the user taps avatar THEN the Miniprogram SHALL use wx.chooseAvatar (WeChat) or wx.chooseImage to select new avatar
3. WHEN avatar is selected THEN the Miniprogram SHALL upload image to OSS and update avatar URL
4. WHEN the user edits nickname THEN the Miniprogram SHALL use type="nickname" input for WeChat auto-fill support
5. WHEN the user selects gender THEN the Miniprogram SHALL display picker with options: 保密, 男, 女
6. WHEN the user taps save THEN the Miniprogram SHALL validate inputs and call updateUserInfo API
7. IF profile update succeeds THEN the Miniprogram SHALL display success message and navigate back

### Requirement 21: 在线客服

**User Story:** As a user, I want to contact customer service, so that I can get help with my questions and issues.

#### Acceptance Criteria

1. WHEN enable_customer_service is true THEN the Miniprogram SHALL display customer service entry in user center
2. WHEN the user taps customer service THEN the Miniprogram SHALL call wx.openCustomerServiceChat API
3. WHEN calling wx.openCustomerServiceChat THEN the Miniprogram SHALL pass configured corpId and url from shop settings
4. IF wx.openCustomerServiceChat fails THEN the Miniprogram SHALL display error message with fallback contact information
5. WHEN shop settings lack customer service config THEN the Miniprogram SHALL display "客服功能未配置" message

### Requirement 22: 帮助中心

**User Story:** As a user, I want to browse help articles, so that I can find answers to common questions.

#### Acceptance Criteria

1. WHEN the help center page loads THEN the Miniprogram SHALL display search bar and category tabs
2. WHEN the user searches keywords THEN the Miniprogram SHALL filter articles matching the search term
3. WHEN the user selects category THEN the Miniprogram SHALL display articles in that category
4. WHEN viewing article list THEN the Miniprogram SHALL display title, summary, category tag, and view count
5. WHEN the user taps article THEN the Miniprogram SHALL navigate to article detail page with full content
6. WHEN the user taps user agreement THEN the Miniprogram SHALL display user agreement content
7. WHEN the user taps privacy policy THEN the Miniprogram SHALL display privacy policy content

### Requirement 23: 分销推广

**User Story:** As a promoter, I want to share products and earn commissions, so that I can benefit from promoting the platform.

#### Acceptance Criteria

1. WHEN the promoter center loads THEN the Miniprogram SHALL display total earnings, pending commission, and withdrawal history
2. WHEN viewing team members THEN the Miniprogram SHALL display direct and indirect referrals with their contribution stats
3. WHEN the user shares a product THEN the Miniprogram SHALL generate share image or link with promoter's referral code
4. WHEN a referred user makes purchase THEN the Miniprogram SHALL calculate and record commission based on distribution policy
5. WHEN the promoter requests withdrawal THEN the Miniprogram SHALL validate minimum amount and submit withdrawal request

### Requirement 24: 优惠券系统

**User Story:** As a user, I want to collect and use coupons, so that I can save money on purchases.

#### Acceptance Criteria

1. WHEN the coupon center loads THEN the Miniprogram SHALL display available coupons for claiming with usage conditions
2. WHEN the user claims a coupon THEN the Miniprogram SHALL add coupon to user's account and update claimed status
3. WHEN checking out THEN the Miniprogram SHALL display applicable coupons based on order amount and product categories
4. WHEN a coupon is applied THEN the Miniprogram SHALL calculate discount and update order total
5. IF coupon conditions are not met THEN the Miniprogram SHALL display reason and disable coupon selection

### Requirement 25: 后端API性能优化

**User Story:** As a system administrator, I want optimized backend performance, so that users experience fast response times.

#### Acceptance Criteria

1. WHEN hot data is requested THEN the tenant-backend SHALL check Redis cache before querying database
2. WHEN cache miss occurs THEN the tenant-backend SHALL query database and store result in Redis with appropriate TTL
3. WHEN data is modified THEN the tenant-backend SHALL invalidate related cache entries to maintain consistency
4. WHEN API receives excessive requests THEN the tenant-backend SHALL apply rate limiting to prevent abuse
5. WHEN database queries execute THEN the tenant-backend SHALL use optimized queries with proper indexes to complete within 100ms for common operations

### Requirement 26: 系统隔离与兼容性

**User Story:** As a platform operator, I want the miniprogram refactor to not affect existing admin systems, so that business operations continue uninterrupted.

#### Acceptance Criteria

1. WHEN miniprogram APIs are modified THEN the tenant-backend SHALL maintain backward compatibility for existing admin-web and tenant-web clients
2. WHEN new API versions are needed THEN the tenant-backend SHALL use versioned endpoints (e.g., /api/v2) without removing v1 endpoints
3. WHEN database schema changes THEN the tenant-backend SHALL use migrations that preserve existing data and functionality
4. WHEN deploying updates THEN the Miniprogram SHALL be deployable independently without requiring backend redeployment
5. WHEN testing changes THEN the development team SHALL verify admin-backend and tenant-backend web interfaces remain functional

### Requirement 27: 小程序性能优化

**User Story:** As a user, I want the miniprogram to load quickly and respond smoothly, so that I have a pleasant shopping experience.

#### Acceptance Criteria

1. WHEN the miniprogram launches THEN the Miniprogram SHALL display first meaningful content within 2 seconds on 4G network
2. WHEN images load THEN the Miniprogram SHALL use lazy loading and appropriate compression to reduce bandwidth
3. WHEN setData is called THEN the Miniprogram SHALL minimize data payload and batch updates to maintain 60fps rendering
4. WHEN navigating between pages THEN the Miniprogram SHALL preload critical data to reduce perceived latency
5. WHEN the miniprogram is built THEN the Miniprogram SHALL keep main package under 2MB and total size under 20MB using subpackages

### Requirement 28: 功能开关与审核模式

**User Story:** As a platform operator, I want to control feature visibility for app store review, so that the miniprogram can pass review without showing sensitive features.

#### Acceptance Criteria

1. WHEN the miniprogram launches THEN the Miniprogram SHALL fetch feature switch configuration from tenant-backend public API
2. WHEN review_mode is enabled THEN the Miniprogram SHALL automatically hide live streaming and distribution features
3. WHEN enable_live is false or review_mode is true THEN the Miniprogram SHALL hide live list entry, live room pages, and playback pages
4. WHEN enable_distribution is false or review_mode is true THEN the Miniprogram SHALL hide promoter center, team, commission, and withdrawal pages
5. WHEN the user attempts to access hidden feature page THEN the Miniprogram SHALL display "该功能暂未开放" message and navigate back
6. WHEN feature switch config changes on server THEN the Miniprogram SHALL reflect changes on next app launch or page refresh
7. WHEN enable_coupon is false THEN the Miniprogram SHALL hide coupon center and my coupons pages
8. WHEN enable_red_packet is false THEN the Miniprogram SHALL hide red packet related features in live room and user center
9. WHEN enable_feedback is false THEN the Miniprogram SHALL hide feedback submission and list pages

### Requirement 29: 意见反馈

**User Story:** As a user, I want to submit feedback and suggestions, so that I can report issues and help improve the platform.

#### Acceptance Criteria

1. WHEN the feedback page loads THEN the Miniprogram SHALL display feedback form with type selection (建议/Bug反馈/投诉/其他), content input, and image upload
2. WHEN the user submits feedback THEN the Miniprogram SHALL upload images to OSS and call tenant-backend POST /feedbacks API
3. WHEN tenant-backend receives feedback THEN the tenant-backend SHALL create feedback record with user info, type, content, images, and pending status
4. WHEN viewing my feedback list THEN the Miniprogram SHALL call GET /feedbacks API and display submitted feedback with status (待处理/处理中/已回复/已关闭)
5. WHEN viewing feedback detail THEN the Miniprogram SHALL display original content and reply content if available
6. WHEN feedback receives reply from admin THEN the tenant-backend SHALL update feedback status to replied and store reply content
7. WHEN enable_feedback is false THEN the Miniprogram SHALL hide feedback entry in user center
