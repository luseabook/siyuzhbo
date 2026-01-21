# Design Document

## Overview

本设计文档描述店铺装修（DIY）功能增强的技术实现方案。系统采用前后端分离架构，前端使用 Vue 3 + TypeScript + Element Plus，后端使用 Go + Echo + PostgreSQL。

主要增强内容包括：
1. 新增营销组件（优惠券、秒杀、拼团、直播入口、视频等）
2. 增强组件属性配置
3. 多页面管理
4. 预设模板功能
5. 撤销/重做操作历史
6. 编辑器 UI 优化

## Architecture

```mermaid
graph TB
    subgraph Frontend["前端 (Vue 3 + TypeScript)"]
        Editor["DIY Editor 编辑器"]
        ComponentLib["组件库 ComponentPanel"]
        Preview["手机预览 PhonePreview"]
        PropPanel["属性面板 PropertyPanel"]
        HistoryMgr["历史管理 HistoryManager"]
        TemplateLib["模板库 TemplateLibrary"]
    end
    
    subgraph Backend["后端 (Go + Echo)"]
        Handler["DIY Handler"]
        Service["DIY Service"]
        TemplateService["Template Service"]
    end
    
    subgraph Database["数据库 (PostgreSQL)"]
        DiyPages["diy_pages"]
        DiyTemplates["diy_templates"]
        DiyConfigs["shop_diy_configs"]
    end
    
    Editor --> ComponentLib
    Editor --> Preview
    Editor --> PropPanel
    Editor --> HistoryMgr
    Editor --> TemplateLib
    
    Editor --> Handler
    Handler --> Service
    Handler --> TemplateService
    Service --> DiyPages
    Service --> DiyConfigs
    TemplateService --> DiyTemplates
```

## Components and Interfaces

### 1. 前端组件结构

```
frontend/tenant-web/src/components/diy/
├── index.ts                    # 导出入口
├── DiyEditor.vue               # 主编辑器容器
├── ComponentPanel.vue          # 左侧组件库面板（增强）
├── PhonePreview.vue            # 中间手机预览（增强）
├── PropertyPanel.vue           # 右侧属性面板（增强）
├── HistoryManager.ts           # 撤销/重做历史管理
├── TemplateLibrary.vue         # 模板库弹窗
├── LinkSelector.vue            # 统一链接选择器
├── components/                 # 组件定义
│   ├── index.ts               # 组件注册
│   ├── types.ts               # 组件类型定义
│   └── defaults.ts            # 组件默认配置
├── preview/                    # 预览组件
│   ├── BannerPreview.vue
│   ├── CouponPreview.vue       # 新增
│   ├── SeckillPreview.vue      # 新增
│   ├── GroupBuyPreview.vue     # 新增
│   ├── LivePreview.vue         # 新增
│   ├── VideoPreview.vue        # 新增
│   ├── MagicCubePreview.vue    # 新增
│   ├── NavMenuPreview.vue      # 新增
│   ├── DividerPreview.vue      # 新增
│   └── ...
└── props/                      # 属性编辑组件
    ├── BannerProps.vue
    ├── CouponProps.vue         # 新增
    ├── SeckillProps.vue        # 新增
    ├── GroupBuyProps.vue       # 新增
    ├── LiveProps.vue           # 新增
    ├── VideoProps.vue          # 新增
    ├── MagicCubeProps.vue      # 新增
    ├── NavMenuProps.vue        # 新增
    ├── DividerProps.vue        # 新增
    └── ...
```

### 2. 组件类型定义

```typescript
// components/diy/components/types.ts

// 基础组件接口
export interface DIYComponent {
  id: string
  type: ComponentType
  name: string
  props: ComponentProps
  isHidden?: boolean
}

// 组件类型枚举
export type ComponentType = 
  // 基础组件
  | 'banner' | 'search' | 'notice' | 'title' | 'richText' | 'imageAd'
  // 商品组件
  | 'productList' | 'categoryNav'
  // 营销组件（新增）
  | 'coupon' | 'seckill' | 'groupBuy' | 'bargain'
  // 直播组件（新增）
  | 'liveEntry'
  // 媒体组件（新增）
  | 'video'
  // 布局组件（新增）
  | 'magicCube' | 'navMenu' | 'divider' | 'blank'

// 组件配置接口
export interface ComponentConfig {
  type: ComponentType
  name: string
  icon: string
  group: ComponentGroup
  defaultProps: ComponentProps
  maxCount?: number  // 最大添加数量限制
}

// 组件分组
export type ComponentGroup = 
  | 'basic'      // 基础组件
  | 'product'    // 商品组件
  | 'marketing'  // 营销组件
  | 'live'       // 直播组件
  | 'media'      // 媒体组件
  | 'layout'     // 布局组件

// 通用组件属性
export interface BaseComponentProps {
  marginTop?: number
  marginBottom?: number
  marginLeft?: number
  marginRight?: number
  backgroundColor?: string
  backgroundImage?: string
}

// 优惠券组件属性
export interface CouponProps extends BaseComponentProps {
  title: string
  showTitle: boolean
  layout: 'scroll' | 'list' | 'grid'
  source: 'auto' | 'manual'
  couponIds: number[]
  limit: number
  style: 'card' | 'ticket'
}

// 秒杀组件属性
export interface SeckillProps extends BaseComponentProps {
  title: string
  showTitle: boolean
  showCountdown: boolean
  layout: 'scroll' | 'list' | 'grid'
  source: 'current' | 'upcoming' | 'manual'
  activityId?: number
  limit: number
}

// 拼团组件属性
export interface GroupBuyProps extends BaseComponentProps {
  title: string
  showTitle: boolean
  layout: 'scroll' | 'list' | 'grid'
  showParticipants: boolean
  source: 'hot' | 'new' | 'manual'
  productIds: number[]
  limit: number
}

// 直播入口组件属性
export interface LiveEntryProps extends BaseComponentProps {
  title: string
  showTitle: boolean
  layout: 'card' | 'list' | 'float'
  source: 'live' | 'upcoming' | 'replay' | 'all'
  limit: number
  showStatus: boolean
  showViewers: boolean
}

// 视频组件属性
export interface VideoProps extends BaseComponentProps {
  videoUrl: string
  coverImage: string
  autoplay: boolean
  loop: boolean
  muted: boolean
  aspectRatio: '16:9' | '4:3' | '1:1'
  borderRadius: number
}

// 魔方组件属性
export interface MagicCubeProps extends BaseComponentProps {
  layout: 'row2' | 'row3' | 'row4' | 'left1right2' | 'top1bottom2' | 'custom'
  gap: number
  borderRadius: number
  items: MagicCubeItem[]
}

export interface MagicCubeItem {
  image: string
  link: LinkConfig
  colspan?: number
  rowspan?: number
}

// 链接配置
export interface LinkConfig {
  type: 'none' | 'product' | 'category' | 'page' | 'live' | 'url'
  value: string
  title?: string
}
```

### 3. 历史管理器

```typescript
// components/diy/HistoryManager.ts

export interface HistoryState {
  components: DIYComponent[]
  pageSettings: PageSettings
  timestamp: number
}

export class HistoryManager {
  private undoStack: HistoryState[] = []
  private redoStack: HistoryState[] = []
  private maxHistory: number = 50
  
  // 记录操作
  push(state: HistoryState): void
  
  // 撤销
  undo(): HistoryState | null
  
  // 重做
  redo(): HistoryState | null
  
  // 是否可撤销
  canUndo(): boolean
  
  // 是否可重做
  canRedo(): boolean
  
  // 清空历史
  clear(): void
}
```

### 4. 后端接口

```go
// 模板相关接口
type DiyTemplate struct {
    ID          string          `json:"id"`
    Name        string          `json:"name"`
    Category    string          `json:"category"`    // 行业分类
    Thumbnail   string          `json:"thumbnail"`   // 缩略图
    Config      *DiyPageConfig  `json:"config"`
    IsSystem    bool            `json:"is_system"`   // 是否系统模板
    CreatedAt   time.Time       `json:"created_at"`
}

// 新增 API 端点
// GET    /api/diy/templates              - 获取模板列表
// GET    /api/diy/templates/:id          - 获取模板详情
// POST   /api/diy/templates              - 创建自定义模板
// DELETE /api/diy/templates/:id          - 删除自定义模板
// POST   /api/diy/pages/:id/apply-template - 应用模板到页面
```

## Data Models

### 1. 数据库表结构

```sql
-- 装修模板表
CREATE TABLE IF NOT EXISTS diy_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(50),
    name VARCHAR(100) NOT NULL,
    category VARCHAR(50),           -- 行业分类：retail, food, beauty, etc.
    thumbnail VARCHAR(500),
    config JSONB NOT NULL,
    is_system BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 为 diy_pages 表添加新字段
ALTER TABLE diy_pages ADD COLUMN IF NOT EXISTS page_type VARCHAR(20) DEFAULT 'custom';
-- page_type: home, category, user_center, custom

-- 组件配置表（用于存储组件的默认配置）
CREATE TABLE IF NOT EXISTS diy_component_configs (
    id SERIAL PRIMARY KEY,
    component_type VARCHAR(50) NOT NULL UNIQUE,
    default_props JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### 2. 组件配置 JSON 结构

```json
{
  "page": {
    "title": "首页",
    "backgroundColor": "#f5f5f5",
    "backgroundImage": "",
    "backgroundMode": "cover"
  },
  "components": [
    {
      "id": "comp_1",
      "type": "banner",
      "name": "轮播图",
      "isHidden": false,
      "props": {
        "images": [],
        "height": 200,
        "autoplay": true,
        "interval": 3000,
        "indicatorType": "dot",
        "indicatorPosition": "center",
        "indicatorColor": "#ffffff",
        "indicatorActiveColor": "#e93323",
        "marginTop": 0,
        "marginBottom": 10,
        "borderRadius": 0
      }
    },
    {
      "id": "comp_2",
      "type": "coupon",
      "name": "优惠券",
      "props": {
        "title": "领券中心",
        "showTitle": true,
        "layout": "scroll",
        "source": "auto",
        "couponIds": [],
        "limit": 5,
        "style": "ticket",
        "marginTop": 10,
        "marginBottom": 10
      }
    }
  ],
  "footer": {
    "enabled": true,
    "style": "default",
    "backgroundColor": "#ffffff",
    "activeColor": "#e93323",
    "inactiveColor": "#999999",
    "items": [
      {
        "icon": "home",
        "activeIcon": "home-fill",
        "text": "首页",
        "link": "/pages/index/index"
      }
    ]
  }
}
```


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Based on the acceptance criteria analysis, the following correctness properties have been identified:

### Property 1: Component Addition Preserves List Integrity
*For any* component type and any existing component list, adding a new component to the list should result in the list length increasing by exactly one, and the new component should be present in the list with the correct type.
**Validates: Requirements 1.1, 1.2, 1.3, 2.1, 3.1, 4.1, 4.3, 4.4, 4.5**

### Property 2: All Components Have Base Props
*For any* component type, the component's props should include margin (top, bottom, left, right) and background (color, image) configuration options.
**Validates: Requirements 5.1, 5.2**

### Property 3: Link Configuration Consistency
*For any* component that contains link configuration, the link should follow the unified LinkConfig interface with type and value properties.
**Validates: Requirements 5.3**

### Property 4: Page Loading Returns Valid Configuration
*For any* valid page ID, loading the page should return a configuration object containing page settings and a components array.
**Validates: Requirements 6.2**

### Property 5: Page Creation Generates Unique ID
*For any* new page creation request, the created page should have a unique ID that does not exist in the current page list.
**Validates: Requirements 6.3**

### Property 6: Page Deletion Removes Page
*For any* deletable page (non-system page), deleting the page should result in the page no longer appearing in the page list.
**Validates: Requirements 6.4**

### Property 7: Page Copy Creates Equivalent Configuration
*For any* existing page, copying the page should create a new page with a different ID but equivalent configuration (same components and settings).
**Validates: Requirements 6.5**

### Property 8: Template Application Replaces Configuration
*For any* template and any target page, applying the template should result in the page's configuration being equal to the template's configuration.
**Validates: Requirements 7.3**

### Property 9: Save As Template Preserves Configuration
*For any* page configuration, saving it as a template should create a template whose configuration is equivalent to the original page configuration.
**Validates: Requirements 7.5**

### Property 10: History Stack Growth on Edit
*For any* edit operation (add, delete, move, modify component), the history stack size should increase by one after the operation.
**Validates: Requirements 8.1**

### Property 11: Undo Restores Previous State
*For any* non-empty history stack, performing undo should restore the component list to its previous state before the last operation.
**Validates: Requirements 8.2**

### Property 12: Redo Restores Next State
*For any* state where undo has been performed, performing redo should restore the component list to the state before the undo.
**Validates: Requirements 8.3**

### Property 13: Empty Undo Stack Disables Undo
*For any* history manager with an empty undo stack, canUndo() should return false.
**Validates: Requirements 8.4**

### Property 14: Empty Redo Stack Disables Redo
*For any* history manager with an empty redo stack, canRedo() should return false.
**Validates: Requirements 8.5**

### Property 15: New Operation Clears Redo Stack
*For any* state where undo has been performed (redo stack is non-empty), performing a new edit operation should clear the redo stack.
**Validates: Requirements 8.6**

### Property 16: Configuration Serialization Round Trip
*For any* valid page configuration, serializing to JSON and then deserializing should produce a configuration that is functionally equivalent to the original.
**Validates: Requirements 10.1, 10.2, 10.3**

### Property 17: Special Characters Preserved in Serialization
*For any* component configuration containing special characters or Chinese text, serializing and deserializing should preserve all characters exactly.
**Validates: Requirements 10.4**

### Property 18: Component Move Changes Order
*For any* component list with at least 2 components, moving a component up or down should change its position in the list by exactly one.
**Validates: Requirements 12.2**

### Property 19: Component Copy Creates Duplicate
*For any* component in a list, copying it should create a new component with a different ID but equivalent props, inserted after the original.
**Validates: Requirements 12.3**

### Property 20: Component Delete Removes from List
*For any* component in a list, deleting it should result in the list length decreasing by one and the component no longer being present.
**Validates: Requirements 12.4**

### Property 21: Component Hide Toggles State
*For any* component, toggling hide should flip the isHidden property from true to false or false to true.
**Validates: Requirements 12.5**

### Property 22: Footer Items Can Be Modified
*For any* footer configuration, adding or removing items should change the items array length accordingly.
**Validates: Requirements 14.4**

### Property 23: Save Updates Page Without Publishing
*For any* page, saving should update the configuration while keeping is_published unchanged.
**Validates: Requirements 15.2**

### Property 24: Publish Sets Published Flag
*For any* page, publishing should set is_published to true.
**Validates: Requirements 15.3**

## Error Handling

### Frontend Error Handling

1. **组件拖拽错误**
   - 当组件达到最大数量限制时，显示提示信息并阻止添加
   - 当拖拽到无效位置时，显示视觉反馈

2. **配置保存错误**
   - 网络错误时显示重试选项
   - 配置验证失败时高亮错误字段

3. **历史操作错误**
   - 撤销/重做栈为空时禁用对应按钮
   - 历史记录超过限制时自动清理最旧记录

### Backend Error Handling

1. **数据验证**
   - 组件类型验证
   - 配置 JSON 格式验证
   - 页面类型权限验证

2. **数据库错误**
   - 唯一约束冲突处理
   - 外键约束处理
   - 事务回滚

## Testing Strategy

### Unit Testing

使用 Vitest 进行单元测试：

1. **组件类型测试**
   - 验证所有组件类型的默认配置
   - 验证组件属性的类型正确性

2. **历史管理器测试**
   - 测试 push/undo/redo 操作
   - 测试边界条件（空栈、满栈）

3. **序列化测试**
   - 测试各种组件配置的序列化
   - 测试特殊字符处理

### Property-Based Testing

使用 fast-check 进行属性测试：

1. **配置序列化往返测试**
   - 生成随机组件配置
   - 验证序列化后反序列化等价

2. **历史操作测试**
   - 生成随机操作序列
   - 验证撤销/重做的正确性

3. **组件操作测试**
   - 生成随机组件列表
   - 验证添加/删除/移动操作的正确性

### Integration Testing

1. **API 集成测试**
   - 测试页面 CRUD 操作
   - 测试模板应用功能

2. **前后端集成测试**
   - 测试完整的编辑保存流程
   - 测试多用户并发编辑
