# Design Document: DIY小程序端修复

## Overview

本设计文档描述如何修复小程序端DIY装修功能的完整性问题。主要工作包括：
1. 创建缺失的小程序服务（seckill.js、groupon.js）
2. 创建11个缺失的DIY组件
3. 完善功能开关store，支持所有开关项
4. 扩展审核模式，隐藏秒杀和拼团
5. 修复数据格式兼容性（props → config）

## Architecture

### 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                      小程序端 (miniprogram)                   │
├─────────────────────────────────────────────────────────────┤
│  pages/index/index.js                                        │
│    ├── 加载DIY配置 (/public/diy/home)                        │
│    ├── 处理组件配置 (props → config转换)                      │
│    └── 根据功能开关过滤组件                                   │
├─────────────────────────────────────────────────────────────┤
│  store/featureSwitchStore.js                                 │
│    ├── 加载功能开关配置                                       │
│    ├── 审核模式判断                                          │
│    └── 各功能开关属性                                         │
├─────────────────────────────────────────────────────────────┤
│  services/                                                   │
│    ├── diy.js (已有)                                         │
│    ├── coupon.js (已有)                                      │
│    ├── live.js (已有)                                        │
│    ├── seckill.js (新增)                                     │
│    └── groupon.js (新增)                                     │
├─────────────────────────────────────────────────────────────┤
│  components/diy/                                             │
│    ├── 已有: banner, product-list, category-nav,            │
│    │         image-ad, notice, rich-text                     │
│    └── 新增: search, title, coupon, seckill, group-buy,     │
│              live-entry, video, magic-cube, nav-menu,        │
│              divider, blank                                  │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      后端 (tenant-backend)                   │
├─────────────────────────────────────────────────────────────┤
│  已实现的API:                                                │
│    ├── /public/diy/home - DIY首页配置                        │
│    ├── /public/feature-switch - 功能开关                     │
│    ├── /user/seckill/activities - 秒杀活动列表               │
│    ├── /user/groupon/activities - 拼团活动列表               │
│    ├── /user/coupons - 用户优惠券                            │
│    └── /live/rooms - 直播间列表                              │
└─────────────────────────────────────────────────────────────┘
```

### 数据流

```
1. 页面加载
   ┌──────────┐    ┌─────────────────┐    ┌──────────────┐
   │ 首页加载  │───▶│ featureSwitchStore │───▶│ 获取功能开关  │
   └──────────┘    └─────────────────┘    └──────────────┘
                            │
                            ▼
   ┌──────────┐    ┌─────────────────┐    ┌──────────────┐
   │ 加载DIY  │───▶│ diy.js服务       │───▶│ 获取DIY配置   │
   └──────────┘    └─────────────────┘    └──────────────┘
                            │
                            ▼
   ┌──────────────────────────────────────────────────────┐
   │ processComponents: props → config 转换 + 功能开关过滤  │
   └──────────────────────────────────────────────────────┘
                            │
                            ▼
   ┌──────────────────────────────────────────────────────┐
   │ 渲染DIY组件列表                                        │
   └──────────────────────────────────────────────────────┘

2. 组件数据加载
   ┌──────────────┐    ┌─────────────────┐
   │ diy-seckill  │───▶│ seckill.js服务   │───▶ /user/seckill/activities
   └──────────────┘    └─────────────────┘
   
   ┌──────────────┐    ┌─────────────────┐
   │ diy-group-buy│───▶│ groupon.js服务   │───▶ /user/groupon/activities
   └──────────────┘    └─────────────────┘
   
   ┌──────────────┐    ┌─────────────────┐
   │ diy-coupon   │───▶│ coupon.js服务    │───▶ /coupons (可领取列表)
   └──────────────┘    └─────────────────┘
```

## Components and Interfaces

### 1. 功能开关Store扩展

**文件**: `store/featureSwitchStore.js`

**新增属性**:
```javascript
// 新增计算属性
get enableSeckill() {
  if (this.reviewMode) return false  // 审核模式隐藏
  return !this.config || this.config.enable_seckill !== false
}

get enableCombination() {
  if (this.reviewMode) return false  // 审核模式隐藏
  return !this.config || this.config.enable_combination !== false
}

get enableIntegral() {
  return !this.config || this.config.enable_integral !== false
}

get enableLottery() {
  return !this.config || this.config.enable_lottery !== false
}
```

### 2. 新增服务接口

**文件**: `services/seckill.js`
```javascript
// 获取秒杀活动列表
async function getSeckillActivities(params = {})
// 获取秒杀活动详情
async function getSeckillActivityDetail(activityId)
```

**文件**: `services/groupon.js`
```javascript
// 获取拼团活动列表
async function getGrouponActivities(params = {})
// 获取拼团活动详情
async function getGrouponActivityDetail(activityId)
// 获取拼团详情
async function getGroupDetail(groupId)
```

### 3. DIY组件接口

每个DIY组件遵循统一接口：

**组件属性 (properties)**:
```javascript
properties: {
  config: {
    type: Object,
    value: {}
  }
}
```

**组件事件**:
- `tap`: 点击事件，携带点击项信息

### 4. 数据格式转换

**转换函数** (在 `services/diy.js` 中):
```javascript
function transformComponent(component) {
  return {
    ...component,
    config: component.props || component.config || {}
  }
}
```

## Data Models

### DIY组件配置模型

```javascript
// 搜索框组件
{
  type: 'search',
  config: {
    placeholder: '搜索商品',
    backgroundColor: '#f5f5f5',
    borderRadius: 32,
    textAlign: 'left'
  }
}

// 标题组件
{
  type: 'title',
  config: {
    text: '标题文字',
    fontSize: 32,
    fontWeight: 'bold',
    color: '#333333',
    textAlign: 'left',
    showMore: false,
    moreText: '查看更多',
    moreUrl: ''
  }
}

// 优惠券组件
{
  type: 'coupon',
  config: {
    title: '优惠券',
    showTitle: true,
    limit: 3,
    style: 'card'  // card | list
  }
}

// 秒杀组件
{
  type: 'seckill',
  config: {
    title: '限时秒杀',
    showTitle: true,
    showCountdown: true,
    limit: 4,
    style: 'scroll'  // scroll | grid
  }
}

// 拼团组件
{
  type: 'group-buy',
  config: {
    title: '拼团专区',
    showTitle: true,
    limit: 4,
    style: 'list'  // list | grid
  }
}

// 直播入口组件
{
  type: 'live-entry',
  config: {
    title: '直播中',
    showTitle: true,
    limit: 2,
    style: 'card'
  }
}

// 视频组件
{
  type: 'video',
  config: {
    src: '',
    poster: '',
    autoplay: false,
    loop: false,
    muted: false,
    controls: true,
    height: 400
  }
}

// 魔方组件
{
  type: 'magic-cube',
  config: {
    layout: '2x2',  // 1x2, 2x2, 1x3, 3x3, custom
    gap: 4,
    list: [
      { image: '', url: '', linkType: '' }
    ]
  }
}

// 导航菜单组件
{
  type: 'nav-menu',
  config: {
    columns: 4,
    rows: 2,
    iconSize: 88,
    showText: true,
    list: [
      { icon: '', text: '', url: '', linkType: '' }
    ]
  }
}

// 分割线组件
{
  type: 'divider',
  config: {
    style: 'solid',  // solid | dashed | dotted
    color: '#eeeeee',
    height: 1,
    margin: 24
  }
}

// 空白组件
{
  type: 'blank',
  config: {
    height: 20,
    backgroundColor: 'transparent'
  }
}
```

### 功能开关配置模型

```javascript
{
  review_mode: false,           // 审核模式
  enable_live: true,            // 直播
  enable_distribution: true,    // 分销
  enable_coupon: true,          // 优惠券
  enable_red_packet: true,      // 红包
  enable_seckill: false,        // 秒杀
  enable_combination: false,    // 拼团
  enable_bargain: false,        // 砍价
  enable_integral: true,        // 积分
  enable_lottery: false,        // 抽奖
  enable_customer_service: true,// 客服
  enable_feedback: true         // 反馈
}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Based on the prework analysis, the following properties can be tested:

### Property 1: Data Format Transformation Preserves Fields
*For any* DIY component configuration with `props` field, transforming it should produce a configuration with `config` field containing the same data, while preserving `type` and `id` fields unchanged.
**Validates: Requirements 1.1, 1.2**

### Property 2: Component Type Mapping Completeness
*For any* supported DIY component type (search, title, coupon, seckill, group-buy, live-entry, video, magic-cube, nav-menu, divider, blank), the component index should return a valid component name mapping.
**Validates: Requirements 2.1, 3.1, 15.1, 15.2, 15.3**

### Property 3: Feature Switch Controls Component Visibility
*For any* DIY component that requires a feature switch (coupon, seckill, group-buy, live-entry), when the corresponding feature switch is disabled, the component should be filtered out from the rendered list.
**Validates: Requirements 4.1, 4.2, 5.1, 5.2, 6.1, 6.2, 7.1, 7.2, 12.3, 12.4**

### Property 4: Review Mode Hides Sensitive Features
*For any* feature switch configuration with review_mode=true, the following features should be hidden regardless of their individual enable flags: live, distribution, seckill, combination.
**Validates: Requirements 5.3, 6.3, 7.3, 14.1, 14.2, 14.3, 14.4, 14.5**

### Property 5: Feature Switch Store Contains All Required Properties
*For any* feature switch configuration from backend, the featureSwitchStore should expose computed properties for: enableSeckill, enableCombination, enableIntegral, enableLottery, in addition to existing properties.
**Validates: Requirements 13.1, 13.2, 13.3, 13.4**

### Property 6: Existing Components Remain Functional
*For any* existing DIY component type (banner, product-list, category-nav, image-ad, notice, rich-text), the component should still be correctly mapped and rendered after the changes.
**Validates: Requirements 17.1, 17.2, 17.3, 17.4**

### Property 7: Component Config Merging
*For any* DIY component configuration, merging with default config should produce a complete configuration with all required fields, without losing any user-specified values.
**Validates: Requirements 2.3, 3.2**

## Error Handling

### Service Errors
- 当秒杀/拼团服务调用失败时，组件显示"暂无数据"状态
- 当功能开关加载失败时，使用默认配置（所有功能开启）
- 当DIY配置加载失败时，显示空白页面，不影响其他功能

### Data Validation
- 组件配置缺失必要字段时，使用默认值填充
- 组件类型不支持时，跳过渲染该组件
- 功能开关配置格式错误时，使用默认值

### Edge Cases
- 空组件列表：显示空白页面
- 所有功能都被禁用：只显示基础组件（banner、title等）
- 审核模式下：隐藏所有营销相关组件

## Testing Strategy

### Dual Testing Approach

本项目采用单元测试和属性测试相结合的方式：

#### Unit Tests
- 测试各服务函数的基本功能
- 测试组件默认配置的正确性
- 测试边界情况（空配置、无效类型等）

#### Property-Based Tests
使用 `fast-check` 库进行属性测试，每个属性测试运行至少100次迭代。

**测试文件**: `tests/store/featureSwitch.test.js` (扩展现有测试)
**测试文件**: `tests/services/diy.test.js` (新增)
**测试文件**: `tests/components/diy-index.test.js` (新增)

### Test Coverage

| Property | Test File | Description |
|----------|-----------|-------------|
| Property 1 | diy.test.js | 数据格式转换测试 |
| Property 2 | diy-index.test.js | 组件类型映射测试 |
| Property 3 | featureSwitch.test.js | 功能开关控制测试 |
| Property 4 | featureSwitch.test.js | 审核模式测试 |
| Property 5 | featureSwitch.test.js | Store属性完整性测试 |
| Property 6 | diy-index.test.js | 现有组件兼容性测试 |
| Property 7 | diy.test.js | 配置合并测试 |

### Test Annotations
每个属性测试必须包含以下注释格式：
```javascript
// **Feature: diy-miniprogram-fix, Property {number}: {property_text}**
// **Validates: Requirements X.Y**
```
