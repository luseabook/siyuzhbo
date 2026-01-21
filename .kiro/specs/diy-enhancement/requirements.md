# Requirements Document

## Introduction

本文档定义了店铺装修（DIY）功能增强的需求规格。当前系统已实现基础的装修功能，包含8种组件类型（轮播图、搜索框、公告、商品列表、分类导航、图片广告、富文本、标题）。与 CRMEB PRO 相比，需要补充更多组件类型、丰富组件属性配置、支持多页面管理、预设模板功能以及撤销/重做操作历史。

此外，当前系统的 UI 设计相对简单，需要参考 CRMEB PRO 的设计风格进行优化，包括：
- 更精致的组件库面板设计（分组折叠、图标美化）
- 更直观的手机预览区域（带状态栏、底部导航）
- 更丰富的右侧属性配置面板
- 拖拽交互的视觉反馈优化

## Glossary

- **DIY Editor（装修编辑器）**: 可视化页面编辑器，支持拖拽组件、实时预览、属性配置
- **Component（组件）**: 页面的基本构建单元，如轮播图、商品列表等
- **Component Props（组件属性）**: 组件的可配置参数，如颜色、尺寸、数据源等
- **Page Type（页面类型）**: 装修页面的分类，包括首页、分类页、个人中心、自定义页面等
- **Template（模板）**: 预设的页面配置，可一键应用到当前页面
- **Operation History（操作历史）**: 记录用户编辑操作，支持撤销和重做
- **Link Selector（链接选择器）**: 统一的链接配置组件，支持选择商品、分类、页面、外部链接等

## Requirements

### Requirement 1: 营销组件扩展

**User Story:** As a 店铺运营者, I want to 在装修页面中添加优惠券、秒杀、拼团等营销组件, so that I can 更好地展示促销活动吸引用户购买。

#### Acceptance Criteria

1. WHEN 用户拖拽优惠券组件到画布 THEN DIY Editor SHALL 创建优惠券组件并显示可领取的优惠券列表
2. WHEN 用户拖拽秒杀组件到画布 THEN DIY Editor SHALL 创建秒杀组件并显示进行中或即将开始的秒杀活动
3. WHEN 用户拖拽拼团组件到画布 THEN DIY Editor SHALL 创建拼团组件并显示当前拼团商品列表
4. WHEN 用户配置营销组件的数据源 THEN DIY Editor SHALL 支持选择特定活动或自动获取最新活动
5. WHEN 用户配置营销组件的展示样式 THEN DIY Editor SHALL 提供列表、网格、轮播等多种布局选项

### Requirement 2: 直播入口组件

**User Story:** As a 店铺运营者, I want to 在装修页面中添加直播入口组件, so that I can 引导用户进入直播间观看和购买。

#### Acceptance Criteria

1. WHEN 用户拖拽直播入口组件到画布 THEN DIY Editor SHALL 创建直播入口组件并显示直播间列表或入口
2. WHEN 用户配置直播入口组件 THEN DIY Editor SHALL 支持选择展示正在直播、预告、回放等不同状态的直播
3. WHEN 用户配置直播入口样式 THEN DIY Editor SHALL 提供卡片、列表、悬浮按钮等多种展示形式
4. WHEN 直播状态发生变化 THEN 直播入口组件 SHALL 自动更新显示状态（如从预告变为直播中）

### Requirement 3: 视频组件

**User Story:** As a 店铺运营者, I want to 在装修页面中添加视频组件, so that I can 通过视频内容展示商品和品牌故事。

#### Acceptance Criteria

1. WHEN 用户拖拽视频组件到画布 THEN DIY Editor SHALL 创建视频组件并提供视频配置界面
2. WHEN 用户配置视频组件 THEN DIY Editor SHALL 支持上传本地视频或输入视频URL
3. WHEN 用户配置视频播放属性 THEN DIY Editor SHALL 提供自动播放、循环播放、静音、封面图等配置选项
4. WHEN 用户配置视频尺寸 THEN DIY Editor SHALL 支持设置视频宽高比（16:9、4:3、1:1等）和圆角

### Requirement 4: 更多基础组件

**User Story:** As a 店铺运营者, I want to 使用更多基础组件如魔方、导航、分割线等, so that I can 创建更丰富多样的页面布局。

#### Acceptance Criteria

1. WHEN 用户拖拽魔方组件到画布 THEN DIY Editor SHALL 创建魔方组件并支持自定义网格布局
2. WHEN 用户配置魔方组件 THEN DIY Editor SHALL 支持设置行数、列数、每个格子的图片和链接
3. WHEN 用户拖拽导航组件到画布 THEN DIY Editor SHALL 创建导航组件并支持图标+文字的导航菜单
4. WHEN 用户拖拽分割线组件到画布 THEN DIY Editor SHALL 创建分割线组件并支持设置样式、颜色、间距
5. WHEN 用户拖拽辅助空白组件到画布 THEN DIY Editor SHALL 创建空白占位组件并支持设置高度

### Requirement 5: 组件属性增强

**User Story:** As a 店铺运营者, I want to 对每个组件进行更细致的属性配置, so that I can 精确控制组件的外观和行为。

#### Acceptance Criteria

1. WHEN 用户编辑任意组件 THEN DIY Editor SHALL 提供组件边距（上下左右）配置选项
2. WHEN 用户编辑任意组件 THEN DIY Editor SHALL 提供组件背景色和背景图配置选项
3. WHEN 用户编辑包含链接的组件 THEN DIY Editor SHALL 提供统一的链接选择器支持多种链接类型
4. WHEN 用户编辑轮播图组件 THEN DIY Editor SHALL 提供指示器样式、位置、颜色等配置选项
5. WHEN 用户编辑商品列表组件 THEN DIY Editor SHALL 提供商品卡片样式、价格显示格式、按钮样式等配置选项

### Requirement 6: 多页面管理

**User Story:** As a 店铺运营者, I want to 管理多个装修页面包括首页、分类页、个人中心等, so that I can 统一管理店铺的所有可装修页面。

#### Acceptance Criteria

1. WHEN 用户进入装修管理 THEN DIY Editor SHALL 显示所有可装修页面的列表（首页、分类页、个人中心、自定义页面）
2. WHEN 用户选择编辑特定页面类型 THEN DIY Editor SHALL 加载该页面类型对应的配置和组件
3. WHEN 用户创建自定义页面 THEN DIY Editor SHALL 生成唯一的页面标识并支持设置页面名称
4. WHEN 用户删除自定义页面 THEN DIY Editor SHALL 确认删除并移除页面配置（系统页面不可删除）
5. WHEN 用户复制现有页面 THEN DIY Editor SHALL 创建页面副本并允许用户修改

### Requirement 7: 预设模板功能

**User Story:** As a 店铺运营者, I want to 从预设模板中选择并一键应用到当前页面, so that I can 快速创建专业的页面设计。

#### Acceptance Criteria

1. WHEN 用户打开模板库 THEN DIY Editor SHALL 显示按行业或风格分类的预设模板列表
2. WHEN 用户预览模板 THEN DIY Editor SHALL 显示模板的完整预览效果
3. WHEN 用户应用模板 THEN DIY Editor SHALL 将模板配置应用到当前页面并替换现有内容
4. WHEN 用户应用模板前 THEN DIY Editor SHALL 提示用户当前内容将被替换并请求确认
5. WHEN 用户保存当前页面为模板 THEN DIY Editor SHALL 将当前配置保存为自定义模板供后续使用

### Requirement 8: 撤销/重做功能

**User Story:** As a 店铺运营者, I want to 撤销和重做我的编辑操作, so that I can 方便地修正错误或恢复之前的修改。

#### Acceptance Criteria

1. WHEN 用户执行任何编辑操作（添加、删除、移动、修改组件） THEN DIY Editor SHALL 将操作记录到历史栈中
2. WHEN 用户点击撤销按钮或按Ctrl+Z THEN DIY Editor SHALL 恢复到上一个操作状态
3. WHEN 用户点击重做按钮或按Ctrl+Y THEN DIY Editor SHALL 恢复到下一个操作状态
4. WHEN 撤销栈为空 THEN DIY Editor SHALL 禁用撤销按钮
5. WHEN 重做栈为空 THEN DIY Editor SHALL 禁用重做按钮
6. WHEN 用户在撤销后执行新操作 THEN DIY Editor SHALL 清空重做栈

### Requirement 9: 链接选择器统一化

**User Story:** As a 店铺运营者, I want to 使用统一的链接选择器配置组件跳转, so that I can 方便地设置各种类型的跳转链接。

#### Acceptance Criteria

1. WHEN 用户配置任何需要链接的组件 THEN DIY Editor SHALL 显示统一的链接选择器弹窗
2. WHEN 用户选择链接类型为商品 THEN Link Selector SHALL 显示商品搜索和选择界面
3. WHEN 用户选择链接类型为分类 THEN Link Selector SHALL 显示分类树形选择界面
4. WHEN 用户选择链接类型为页面 THEN Link Selector SHALL 显示系统页面和自定义页面列表
5. WHEN 用户选择链接类型为外部链接 THEN Link Selector SHALL 显示URL输入框
6. WHEN 用户选择链接类型为直播间 THEN Link Selector SHALL 显示直播间选择界面

### Requirement 10: 组件配置序列化

**User Story:** As a 开发者, I want to 组件配置能够正确序列化和反序列化, so that I can 确保页面配置的保存和加载正确无误。

#### Acceptance Criteria

1. WHEN 用户保存页面配置 THEN DIY Editor SHALL 将所有组件配置序列化为JSON格式
2. WHEN 用户加载页面配置 THEN DIY Editor SHALL 从JSON正确反序列化并渲染所有组件
3. WHEN 序列化后再反序列化组件配置 THEN 反序列化结果 SHALL 与原始配置在功能上等价
4. WHEN 组件配置包含特殊字符或中文 THEN 序列化过程 SHALL 正确处理编码


### Requirement 11: 编辑器 UI 优化

**User Story:** As a 店铺运营者, I want to 使用更美观、更专业的装修编辑器界面, so that I can 获得更好的操作体验和视觉效果。

#### Acceptance Criteria

1. WHEN 用户打开装修编辑器 THEN DIY Editor SHALL 显示三栏布局（左侧组件库、中间预览区、右侧属性面板）并具有清晰的视觉层次
2. WHEN 用户查看组件库 THEN DIY Editor SHALL 以分组折叠方式展示组件，每个组件配有精美图标和名称
3. WHEN 用户查看手机预览区 THEN DIY Editor SHALL 显示带有手机外框、状态栏、底部导航的真实手机模拟效果
4. WHEN 用户拖拽组件到画布 THEN DIY Editor SHALL 显示拖拽占位提示和放置位置指示器
5. WHEN 用户选中组件 THEN DIY Editor SHALL 显示组件边框高亮、操作按钮（上移、下移、复制、删除、隐藏）

### Requirement 12: 组件操作交互优化

**User Story:** As a 店铺运营者, I want to 通过直观的交互方式操作组件, so that I can 更高效地完成页面编辑。

#### Acceptance Criteria

1. WHEN 用户悬停在组件上 THEN DIY Editor SHALL 显示组件名称标签和操作按钮
2. WHEN 用户点击组件上移/下移按钮 THEN DIY Editor SHALL 平滑动画移动组件位置
3. WHEN 用户点击复制按钮 THEN DIY Editor SHALL 在当前组件下方创建组件副本
4. WHEN 用户点击删除按钮 THEN DIY Editor SHALL 显示确认提示后删除组件
5. WHEN 用户点击隐藏按钮 THEN DIY Editor SHALL 切换组件的显示/隐藏状态并更新图标

### Requirement 13: 页面设置功能

**User Story:** As a 店铺运营者, I want to 配置页面级别的设置如标题、背景等, so that I can 统一控制整个页面的基础样式。

#### Acceptance Criteria

1. WHEN 用户点击页面设置 THEN DIY Editor SHALL 显示页面标题、背景颜色、背景图片等配置选项
2. WHEN 用户设置页面背景颜色 THEN DIY Editor SHALL 实时更新预览区域的背景色
3. WHEN 用户设置页面背景图片 THEN DIY Editor SHALL 支持选择平铺或拉伸显示模式
4. WHEN 用户修改页面标题 THEN DIY Editor SHALL 更新预览区域顶部的标题显示

### Requirement 14: 底部导航配置

**User Story:** As a 店铺运营者, I want to 自定义底部导航栏的样式和菜单项, so that I can 打造符合品牌风格的导航体验。

#### Acceptance Criteria

1. WHEN 用户点击底部导航配置 THEN DIY Editor SHALL 显示底部导航的配置面板
2. WHEN 用户配置导航菜单项 THEN DIY Editor SHALL 支持设置图标、文字、链接
3. WHEN 用户配置导航样式 THEN DIY Editor SHALL 支持设置选中/未选中颜色、背景色
4. WHEN 用户添加或删除导航项 THEN DIY Editor SHALL 实时更新预览区域的底部导航

### Requirement 15: 预览和发布功能

**User Story:** As a 店铺运营者, I want to 预览装修效果并发布到线上, so that I can 确认效果后让用户看到新的页面设计。

#### Acceptance Criteria

1. WHEN 用户点击预览按钮 THEN DIY Editor SHALL 生成预览二维码供手机扫码查看
2. WHEN 用户点击保存按钮 THEN DIY Editor SHALL 保存当前配置但不发布到线上
3. WHEN 用户点击发布按钮 THEN DIY Editor SHALL 将配置发布到线上并更新用户端显示
4. WHEN 保存或发布成功 THEN DIY Editor SHALL 显示成功提示信息
