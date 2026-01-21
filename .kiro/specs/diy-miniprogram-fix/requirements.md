# Requirements Document

## Introduction

本功能旨在修复店铺装修（DIY）功能的完整性问题。根据检查报告，主要问题集中在小程序端。

**后端实现状态（已完整）：**
- ✅ 秒杀API：seckill_handler.go + 数据库表 + /operator/seckill, /user/seckill 路由
- ✅ 拼团API：groupon_handler.go + 数据库表 + /operator/groupon, /user/groupon 路由
- ✅ 优惠券API：coupon_handler.go + 数据库表 + /operator/coupons, /user/coupons 路由
- ✅ 功能开关API：feature_switch_handler.go

**租户后台实现状态（已完整）：**
- ✅ 秒杀管理：SeckillList.vue + seckill.ts
- ✅ 拼团管理：CombinationList.vue + combination.ts
- ✅ 优惠券管理：已实现
- ✅ DIY装修：所有组件的属性编辑器和预览组件

**小程序端实现状态（需补充）：**
- ✅ 已有服务：coupon.js、live.js、promoter.js
- ❌ 缺失服务：seckill.js、groupon.js
- ✅ 已有DIY组件：banner、product-list、category-nav、image-ad、notice、rich-text
- ❌ 缺失DIY组件：search、title、coupon、seckill、group-buy、live-entry、video、magic-cube、nav-menu、divider、blank
- ⚠️ 功能开关store缺少：enableSeckill、enableCombination等属性
- ⚠️ 审核模式需扩展：隐藏秒杀、拼团（目前只隐藏直播、分销）
- ⚠️ 数据格式：后端用props，小程序用config

**本次修复原则：**
1. 不影响现有功能
2. 功能开关有效控制组件显示
3. 审核模式下隐藏敏感功能
4. 前后端数据格式兼容

## Glossary

- **DIY组件**: 店铺装修系统中的可配置组件
- **props**: 后端返回的组件属性字段名
- **config**: 小程序端期望的组件配置字段名
- **功能开关**: 控制功能是否启用的配置项
- **审核模式**: 小程序审核期间隐藏敏感功能的模式
- **featureSwitchStore**: 小程序端功能开关状态管理

## Requirements

### Requirement 1: 数据格式兼容性

**User Story:** 作为小程序用户，我希望首页能正确渲染后端配置的DIY组件，以便看到商户自定义的店铺装修效果。

#### Acceptance Criteria

1. WHEN 小程序请求DIY配置 THEN 系统 SHALL 在小程序端将后端返回的 `props` 字段转换为 `config` 字段
2. WHEN 数据格式转换时 THEN 系统 SHALL 保持组件 `type` 和 `id` 字段不变
3. WHEN 后端返回空配置 THEN 系统 SHALL 使用默认配置渲染页面

### Requirement 2: 搜索框组件

**User Story:** 作为小程序用户，我希望能看到搜索框组件，以便快速搜索商品。

#### Acceptance Criteria

1. WHEN DIY配置包含 search 类型组件 THEN 小程序 SHALL 渲染搜索框组件
2. WHEN 用户点击搜索框 THEN 小程序 SHALL 跳转到搜索页面
3. WHEN search 组件配置了占位文字和样式 THEN 小程序 SHALL 应用配置的样式

### Requirement 3: 标题组件

**User Story:** 作为小程序用户，我希望能看到标题组件，以便了解页面各区块的内容。

#### Acceptance Criteria

1. WHEN DIY配置包含 title 类型组件 THEN 小程序 SHALL 渲染标题组件
2. WHEN title 组件配置了文字和样式 THEN 小程序 SHALL 显示配置的标题文字和样式

### Requirement 4: 优惠券DIY组件

**User Story:** 作为小程序用户，我希望在首页看到优惠券组件，以便快速领取优惠券。

#### Acceptance Criteria

1. WHEN DIY配置包含 coupon 类型组件且功能开关enable_coupon为true THEN 小程序 SHALL 渲染优惠券组件
2. WHEN 功能开关enable_coupon为false THEN 小程序 SHALL 隐藏优惠券组件
3. WHEN 优惠券组件显示时 THEN 小程序 SHALL 调用已有的coupon.js服务获取优惠券列表
4. WHEN 用户点击领取按钮 THEN 小程序 SHALL 调用claimCoupon接口领取优惠券

### Requirement 5: 秒杀DIY组件及服务

**User Story:** 作为小程序用户，我希望能看到秒杀组件，以便参与限时秒杀活动。

#### Acceptance Criteria

1. WHEN DIY配置包含 seckill 类型组件且功能开关enable_seckill为true THEN 小程序 SHALL 渲染秒杀组件
2. WHEN 功能开关enable_seckill为false THEN 小程序 SHALL 隐藏秒杀组件
3. WHEN 审核模式开启 THEN 小程序 SHALL 隐藏秒杀组件
4. WHEN 秒杀组件显示时 THEN 小程序 SHALL 创建seckill.js服务调用后端/user/seckill/activities接口
5. WHEN 秒杀组件显示时 THEN 小程序 SHALL 显示秒杀商品列表和倒计时
6. WHEN 用户点击秒杀商品 THEN 小程序 SHALL 跳转到商品详情页

### Requirement 6: 拼团DIY组件及服务

**User Story:** 作为小程序用户，我希望能看到拼团组件，以便参与拼团活动。

#### Acceptance Criteria

1. WHEN DIY配置包含 group-buy 类型组件且功能开关enable_combination为true THEN 小程序 SHALL 渲染拼团组件
2. WHEN 功能开关enable_combination为false THEN 小程序 SHALL 隐藏拼团组件
3. WHEN 审核模式开启 THEN 小程序 SHALL 隐藏拼团组件
4. WHEN 拼团组件显示时 THEN 小程序 SHALL 创建groupon.js服务调用后端/user/groupon/activities接口
5. WHEN 拼团组件显示时 THEN 小程序 SHALL 显示拼团商品和参团信息
6. WHEN 用户点击拼团商品 THEN 小程序 SHALL 跳转到商品详情页

### Requirement 7: 直播入口DIY组件

**User Story:** 作为小程序用户，我希望能看到直播入口组件，以便快速进入直播间。

#### Acceptance Criteria

1. WHEN DIY配置包含 live-entry 类型组件且功能开关enable_live为true THEN 小程序 SHALL 渲染直播入口组件
2. WHEN 功能开关enable_live为false THEN 小程序 SHALL 隐藏直播入口组件
3. WHEN 审核模式开启 THEN 小程序 SHALL 隐藏直播入口组件（审核模式已实现此逻辑）
4. WHEN 直播入口组件显示时 THEN 小程序 SHALL 调用已有的live.js服务获取直播间列表
5. WHEN 用户点击直播入口 THEN 小程序 SHALL 跳转到直播间列表页面

### Requirement 8: 视频组件

**User Story:** 作为小程序用户，我希望能看到视频组件，以便观看商户发布的视频内容。

#### Acceptance Criteria

1. WHEN DIY配置包含 video 类型组件 THEN 小程序 SHALL 渲染视频组件
2. WHEN video 组件配置了视频源 THEN 小程序 SHALL 加载并显示视频
3. WHEN 用户点击播放 THEN 小程序 SHALL 播放视频内容

### Requirement 9: 魔方组件

**User Story:** 作为小程序用户，我希望能看到魔方组件，以便通过多样化的图片布局浏览内容。

#### Acceptance Criteria

1. WHEN DIY配置包含 magic-cube 类型组件 THEN 小程序 SHALL 渲染魔方组件
2. WHEN magic-cube 组件配置了布局模式 THEN 小程序 SHALL 按配置的行列数显示图片
3. WHEN 用户点击魔方中的图片 THEN 小程序 SHALL 跳转到配置的链接地址

### Requirement 10: 导航菜单组件

**User Story:** 作为小程序用户，我希望能看到导航菜单组件，以便快速访问常用功能。

#### Acceptance Criteria

1. WHEN DIY配置包含 nav-menu 类型组件 THEN 小程序 SHALL 渲染导航菜单组件
2. WHEN nav-menu 组件配置了菜单项 THEN 小程序 SHALL 显示图标和文字
3. WHEN 用户点击菜单项 THEN 小程序 SHALL 跳转到配置的页面

### Requirement 11: 分割线和空白组件

**User Story:** 作为小程序用户，我希望能看到分割线和空白组件，以便页面布局更加清晰美观。

#### Acceptance Criteria

1. WHEN DIY配置包含 divider 类型组件 THEN 小程序 SHALL 渲染分割线组件
2. WHEN DIY配置包含 blank 类型组件 THEN 小程序 SHALL 渲染指定高度的空白区域
3. WHEN 组件配置了样式属性 THEN 小程序 SHALL 应用配置的颜色、高度等样式

### Requirement 12: 功能开关完整性

**User Story:** 作为商户，我希望功能开关能有效控制小程序端组件的显示，以便灵活管理店铺功能。

#### Acceptance Criteria

1. WHEN 小程序加载时 THEN 系统 SHALL 从后端获取完整的功能开关配置
2. WHEN 功能开关配置变更 THEN 小程序 SHALL 在下次加载时应用新配置
3. WHEN 渲染DIY组件时 THEN 小程序 SHALL 根据功能开关决定是否显示组件
4. WHEN 功能开关关闭某功能 THEN 小程序 SHALL 隐藏该功能相关的所有入口

### Requirement 13: 小程序功能开关同步

**User Story:** 作为开发者，我希望小程序端功能开关store能同步后端所有开关项，以便正确控制功能显示。

#### Acceptance Criteria

1. WHEN 后端功能开关包含enable_seckill THEN 小程序featureSwitchStore SHALL 包含对应的enableSeckill属性
2. WHEN 后端功能开关包含enable_combination THEN 小程序featureSwitchStore SHALL 包含对应的enableCombination属性
3. WHEN 后端功能开关包含enable_integral THEN 小程序featureSwitchStore SHALL 包含对应的enableIntegral属性
4. WHEN 审核模式开启 THEN 小程序 SHALL 隐藏秒杀和拼团组件（与直播、分销同样处理）

### Requirement 14: 审核模式扩展

**User Story:** 作为商户，我希望审核模式能隐藏所有营销敏感功能，以便顺利通过小程序审核。

#### Acceptance Criteria

1. WHEN 审核模式开启 THEN 小程序 SHALL 隐藏直播入口组件
2. WHEN 审核模式开启 THEN 小程序 SHALL 隐藏分销相关入口
3. WHEN 审核模式开启 THEN 小程序 SHALL 隐藏秒杀组件
4. WHEN 审核模式开启 THEN 小程序 SHALL 隐藏拼团组件
5. WHEN 审核模式关闭 THEN 小程序 SHALL 根据各功能开关独立控制显示

### Requirement 15: DIY组件索引更新

**User Story:** 作为开发者，我希望DIY组件索引文件包含所有组件类型，以便正确映射和渲染组件。

#### Acceptance Criteria

1. WHEN 新增DIY组件 THEN 系统 SHALL 在components/diy/index.js中注册组件类型映射
2. WHEN 新增DIY组件 THEN 系统 SHALL 在index.js中添加组件默认配置
3. WHEN 渲染DIY组件 THEN 系统 SHALL 能通过类型名找到对应的组件

### Requirement 16: 移除砍价组件引用

**User Story:** 作为开发者，我希望移除未实现的砍价组件相关代码，以便保持代码整洁。

#### Acceptance Criteria

1. WHEN 清理代码时 THEN 系统 SHALL 移除 tenant-web 中 bargain 组件相关的引用
2. WHEN 清理代码时 THEN 系统 SHALL 从组件列表配置中移除 bargain 选项
3. WHEN 清理完成后 THEN 系统 SHALL 确保不影响其他组件的正常运行

### Requirement 17: 不影响现有功能

**User Story:** 作为用户，我希望本次修改不影响现有功能的正常使用。

#### Acceptance Criteria

1. WHEN 修改DIY组件代码 THEN 系统 SHALL 保持现有6个组件（banner、product-list、category-nav、image-ad、notice、rich-text）正常工作
2. WHEN 修改功能开关代码 THEN 系统 SHALL 保持现有功能开关逻辑不变
3. WHEN 新增组件 THEN 系统 SHALL 使用独立文件，不修改现有组件代码
4. WHEN 新增服务 THEN 系统 SHALL 使用独立文件，不修改现有服务代码
