# Implementation Plan

## 1. 功能开关Store扩展

- [x] 1.1 扩展featureSwitchStore添加新属性
  - 在 `store/featureSwitchStore.js` 中添加 enableSeckill、enableCombination、enableIntegral、enableLottery 计算属性
  - 扩展审核模式逻辑，隐藏秒杀和拼团
  - 更新 isEnabled 方法支持新功能
  - _Requirements: 13.1, 13.2, 13.3, 13.4, 14.3, 14.4_

- [x] 1.2 编写功能开关属性测试
  - **Property 5: Feature Switch Store Contains All Required Properties**
  - **Validates: Requirements 13.1, 13.2, 13.3, 13.4**

- [x] 1.3 编写审核模式扩展测试
  - **Property 4: Review Mode Hides Sensitive Features**
  - **Validates: Requirements 5.3, 6.3, 14.1, 14.2, 14.3, 14.4, 14.5**

## 2. 数据格式兼容性修复

- [x] 2.1 修改diy.js服务添加数据转换
  - 在 `services/diy.js` 中添加 transformComponent 函数，将 props 转换为 config
  - 修改 processComponents 函数调用转换逻辑
  - 确保 type 和 id 字段保持不变
  - _Requirements: 1.1, 1.2, 1.3_

- [x] 2.2 编写数据格式转换属性测试
  - **Property 1: Data Format Transformation Preserves Fields**
  - **Validates: Requirements 1.1, 1.2**

- [x] 2.3 编写配置合并属性测试
  - **Property 7: Component Config Merging**
  - **Validates: Requirements 2.3, 3.2**

## 3. 新增小程序服务

- [x] 3.1 创建秒杀服务 seckill.js
  - 创建 `services/seckill.js`
  - 实现 getSeckillActivities 获取秒杀活动列表
  - 实现 getSeckillActivityDetail 获取活动详情
  - _Requirements: 5.4_

- [x] 3.2 创建拼团服务 groupon.js
  - 创建 `services/groupon.js`
  - 实现 getGrouponActivities 获取拼团活动列表
  - 实现 getGrouponActivityDetail 获取活动详情
  - 实现 getGroupDetail 获取拼团详情
  - _Requirements: 6.4_

## 4. Checkpoint - 确保服务和Store测试通过

- [x] 4.1 Checkpoint - 验证服务和Store
  - Ensure all tests pass, ask the user if questions arise.

## 5. 更新DIY组件索引

- [x] 5.1 更新components/diy/index.js
  - 添加新组件类型映射：search, title, coupon, seckill, group-buy, live-entry, video, magic-cube, nav-menu, divider, blank
  - 添加新组件默认配置
  - 更新 validateConfig 函数支持新组件
  - _Requirements: 15.1, 15.2, 15.3_

- [x] 5.2 编写组件类型映射属性测试
  - **Property 2: Component Type Mapping Completeness**
  - **Validates: Requirements 2.1, 3.1, 15.1, 15.2, 15.3**

- [x] 5.3 编写现有组件兼容性属性测试
  - **Property 6: Existing Components Remain Functional**
  - **Validates: Requirements 17.1, 17.2, 17.3, 17.4**

## 6. 创建基础DIY组件

- [x] 6.1 创建搜索框组件 diy-search
  - 创建 `components/diy/diy-search/` 目录
  - 实现 index.js, index.json, index.wxml, index.wxss
  - 支持占位文字、背景色、圆角等配置
  - _Requirements: 2.1, 2.2, 2.3_

- [x] 6.2 创建标题组件 diy-title
  - 创建 `components/diy/diy-title/` 目录
  - 实现标题文字、字体大小、颜色、对齐方式等配置
  - 支持"查看更多"链接
  - _Requirements: 3.1, 3.2_

- [x] 6.3 创建分割线组件 diy-divider
  - 创建 `components/diy/diy-divider/` 目录
  - 支持线条样式、颜色、高度、边距配置
  - _Requirements: 11.1, 11.3_

- [x] 6.4 创建空白组件 diy-blank
  - 创建 `components/diy/diy-blank/` 目录
  - 支持高度、背景色配置
  - _Requirements: 11.2, 11.3_

## 7. 创建营销DIY组件

- [x] 7.1 创建优惠券组件 diy-coupon
  - 创建 `components/diy/diy-coupon/` 目录
  - 调用 coupon.js 服务获取可领取优惠券
  - 支持标题、数量限制、样式配置
  - 实现领取功能
  - _Requirements: 4.1, 4.2, 4.3, 4.4_

- [x] 7.2 创建秒杀组件 diy-seckill
  - 创建 `components/diy/diy-seckill/` 目录
  - 调用 seckill.js 服务获取秒杀活动
  - 支持倒计时显示
  - 支持滚动/网格布局
  - _Requirements: 5.1, 5.2, 5.5, 5.6_

- [x] 7.3 创建拼团组件 diy-group-buy
  - 创建 `components/diy/diy-group-buy/` 目录
  - 调用 groupon.js 服务获取拼团活动
  - 显示拼团价格和参团人数
  - _Requirements: 6.1, 6.2, 6.5, 6.6_

- [x] 7.4 创建直播入口组件 diy-live-entry
  - 创建 `components/diy/diy-live-entry/` 目录
  - 调用 live.js 服务获取直播间列表
  - 显示直播状态标识
  - _Requirements: 7.1, 7.2, 7.4, 7.5_

## 8. 创建媒体DIY组件

- [x] 8.1 创建视频组件 diy-video
  - 创建 `components/diy/diy-video/` 目录
  - 使用小程序 video 组件
  - 支持自动播放、循环、静音等配置
  - _Requirements: 8.1, 8.2, 8.3_

- [x] 8.2 创建魔方组件 diy-magic-cube
  - 创建 `components/diy/diy-magic-cube/` 目录
  - 支持多种布局模式（1x2, 2x2, 1x3, 3x3）
  - 支持图片点击跳转
  - _Requirements: 9.1, 9.2, 9.3_

- [x] 8.3 创建导航菜单组件 diy-nav-menu
  - 创建 `components/diy/diy-nav-menu/` 目录
  - 支持多行多列布局
  - 支持图标和文字显示
  - _Requirements: 10.1, 10.2, 10.3_

## 9. Checkpoint - 确保组件创建完成

- [x] 9.1 Checkpoint - 验证组件创建
  - Ensure all tests pass, ask the user if questions arise.

## 10. 功能开关过滤集成

- [x] 10.1 修改首页集成功能开关过滤
  - 修改 `pages/index/index.js` 的 processComponents 方法
  - 根据功能开关过滤需要隐藏的组件
  - 确保审核模式下隐藏秒杀、拼团、直播组件
  - _Requirements: 12.3, 12.4, 14.1, 14.3, 14.4_

- [x] 10.2 编写功能开关过滤属性测试
  - **Property 3: Feature Switch Controls Component Visibility**
  - **Validates: Requirements 4.1, 4.2, 5.1, 5.2, 6.1, 6.2, 7.1, 7.2, 12.3, 12.4**

## 11. 注册新组件到app.json

- [x] 11.1 更新app.json注册全局组件
  - 在 `app.json` 的 usingComponents 中注册所有新DIY组件
  - 确保组件路径正确
  - _Requirements: 15.1_

## 12. 清理砍价组件引用

- [x] 12.1 移除砍价组件相关代码
  - 检查并移除 tenant-web 中 bargain 组件相关引用
  - 从组件列表配置中移除 bargain 选项
  - _Requirements: 16.1, 16.2, 16.3_

## 13. Final Checkpoint - 确保所有测试通过

- [x] 13.1 Final Checkpoint - 最终验证
  - Ensure all tests pass, ask the user if questions arise.
