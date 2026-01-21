# Design Document: Statistics Enhancement

## Overview

本设计文档描述租户前端数据统计模块增强功能的技术实现方案，包括商品统计、交易统计、订单统计三个页面的前端组件设计、后端API设计、数据模型定义。

## Architecture

### 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend (Vue3 + Element Plus)            │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │ ProductStat │  │TransactionSt│  │  OrderStat  │         │
│  │    .vue     │  │   at.vue    │  │    .vue     │         │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘         │
│         │                │                │                 │
│  ┌──────┴────────────────┴────────────────┴──────┐         │
│  │              API Layer (statistic.ts)          │         │
│  └────────────────────────┬──────────────────────┘         │
└───────────────────────────┼─────────────────────────────────┘
                            │ HTTP/REST
┌───────────────────────────┼─────────────────────────────────┐
│                    Backend (Go + Echo)                       │
├───────────────────────────┼─────────────────────────────────┤
│  ┌────────────────────────┴──────────────────────┐         │
│  │           StatisticHandler (handler)           │         │
│  └────────────────────────┬──────────────────────┘         │
│  ┌────────────────────────┴──────────────────────┐         │
│  │           StatisticService (service)           │         │
│  └────────────────────────┬──────────────────────┘         │
│  ┌────────────────────────┴──────────────────────┐         │
│  │              PostgreSQL (Database)             │         │
│  └───────────────────────────────────────────────┘         │
└─────────────────────────────────────────────────────────────┘
```

### 技术栈

- **前端**: Vue 3 + TypeScript + Element Plus + ECharts
- **后端**: Go + Echo Framework
- **数据库**: PostgreSQL (多租户schema隔离)

## Components and Interfaces

### 前端组件结构

```
frontend/tenant-web/src/
├── views/statistic/
│   ├── product.vue          # 商品统计页面
│   ├── transaction.vue      # 交易统计页面
│   ├── order.vue            # 订单统计页面
│   └── components/
│       ├── StatCard.vue     # 统计指标卡片组件
│       ├── TrendChart.vue   # 趋势图表组件
│       └── PieChart.vue     # 饼图组件
├── api/
│   └── statistic.ts         # 统计API接口
└── router/
    └── index.ts             # 路由配置
```

### 后端接口结构

```
tenant-backend/internal/tenant/
├── handler/
│   └── statistic_handler.go  # HTTP处理器
├── service/
│   └── statistic_service.go  # 业务逻辑
└── models/
    └── statistic.go          # 数据模型
```

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/operator/statistic/product/basic | 商品统计基础数据 |
| GET | /api/v1/operator/statistic/product/trend | 商品统计趋势数据 |
| GET | /api/v1/operator/statistic/product/ranking | 商品排行数据 |
| GET | /api/v1/operator/statistic/product/export | 商品统计导出 |
| GET | /api/v1/operator/statistic/trade/top | 交易统计今日数据 |
| GET | /api/v1/operator/statistic/trade/bottom | 交易统计概况数据 |
| GET | /api/v1/operator/statistic/order/basic | 订单统计基础数据 |
| GET | /api/v1/operator/statistic/order/trend | 订单统计趋势数据 |
| GET | /api/v1/operator/statistic/order/channel | 订单来源分析 |
| GET | /api/v1/operator/statistic/order/type | 订单类型分析 |

## Data Models

### 前端数据类型 (TypeScript)

```typescript
// 商品统计基础数据
interface ProductBasicStats {
  browse: StatItem;      // 商品浏览量
  user: StatItem;        // 商品访客数
  cart: StatItem;        // 加购件数
  order: StatItem;       // 下单件数
  pay: StatItem;         // 支付件数
  payPrice: StatItem;    // 支付金额
  cost: StatItem;        // 成本金额
  refundPrice: StatItem; // 退款金额
  refund: StatItem;      // 退款件数
  payPercent: StatItem;  // 访客-支付转化率
}

interface StatItem {
  num: number | string;  // 当前值
  percent: number;       // 环比增长率
}

// 商品趋势数据
interface ProductTrendData {
  xAxis: string[];       // 日期数组
  series: TrendSeries[]; // 数据系列
}

interface TrendSeries {
  name: string;
  type: string;
  data: number[];
  yAxisIndex?: number;
}

// 商品排行数据
interface ProductRankItem {
  product_id: string;
  image: string;
  store_name: string;
  visit: number;
  user: number;
  cart: number;
  orders: number;
  pay: number;
  price: number;
  profit: number;
  collect: number;
  changes: number;
}

// 交易统计今日数据
interface TradeTopData {
  left: {
    x: string[];
    series: TradeSeries[];
  };
  right: {
    today: {
      x: string[];
      series: TodaySeries[];
    };
    month: MonthSeries[];
  };
}

interface TradeSeries {
  money: number;
  value: Record<string, number>;
}

interface TodaySeries {
  now_money: number;
  last_money: number;
  rate: number;
  value: Record<string, number>;
}

interface MonthSeries {
  now_money: number;
  last_money: number;
  rate: number;
}

// 交易统计概况数据
interface TradeBottomData {
  x: string[];
  series: TradeStatItem[];
  export: string;
}

interface TradeStatItem {
  name: string;
  money: number;
  rate: number;
  type: number;
  value: Record<string, number>;
  desc: string;
}

// 订单统计基础数据
interface OrderBasicStats {
  pay_count: number;     // 支付订单数
  pay_price: number;     // 实付金额
  refund_count: number;  // 退款订单量
  refund_price: number;  // 退款金额
  coupon_price: number;  // 用券金额
  coupon_count: number;  // 用券数量
}

// 订单来源/类型分析数据
interface OrderAnalysisData {
  list: AnalysisItem[];
}

interface AnalysisItem {
  name: string;
  value: number;
  percent: number;
}
```

### 后端数据模型 (Go)

```go
// ProductBasicStats 商品统计基础数据
type ProductBasicStats struct {
    Browse      StatItem `json:"browse"`
    User        StatItem `json:"user"`
    Cart        StatItem `json:"cart"`
    Order       StatItem `json:"order"`
    Pay         StatItem `json:"pay"`
    PayPrice    StatItem `json:"payPrice"`
    Cost        StatItem `json:"cost"`
    RefundPrice StatItem `json:"refundPrice"`
    Refund      StatItem `json:"refund"`
    PayPercent  StatItem `json:"payPercent"`
}

type StatItem struct {
    Num     interface{} `json:"num"`
    Percent float64     `json:"percent"`
}

// ProductTrendData 商品趋势数据
type ProductTrendData struct {
    XAxis  []string      `json:"xAxis"`
    Series []TrendSeries `json:"series"`
}

type TrendSeries struct {
    Name       string    `json:"name"`
    Type       string    `json:"type"`
    Data       []float64 `json:"data"`
    YAxisIndex int       `json:"yAxisIndex,omitempty"`
}

// OrderBasicStats 订单统计基础数据
type OrderBasicStats struct {
    PayCount    int     `json:"pay_count"`
    PayPrice    float64 `json:"pay_price"`
    RefundCount int     `json:"refund_count"`
    RefundPrice float64 `json:"refund_price"`
    CouponPrice float64 `json:"coupon_price"`
    CouponCount int     `json:"coupon_count"`
}

// OrderAnalysisData 订单分析数据
type OrderAnalysisData struct {
    List []AnalysisItem `json:"list"`
}

type AnalysisItem struct {
    Name    string  `json:"name"`
    Value   float64 `json:"value"`
    Percent float64 `json:"percent"`
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 环比增长率显示正确性
*For any* 统计指标的环比增长率值，当值大于等于0时显示红色上箭头，当值小于0时显示绿色下箭头
**Validates: Requirements 1.3, 2.5**

### Property 2: 时间范围筛选数据一致性
*For any* 时间范围选择，API返回的数据应仅包含该时间范围内的统计数据
**Validates: Requirements 1.2, 2.4, 3.2**

### Property 3: 商品排行排序正确性
*For any* 排序字段选择，返回的商品列表应按该字段降序排列
**Validates: Requirements 1.7**

### Property 4: 商品分类筛选正确性
*For any* 分类筛选条件，返回的商品应全部属于所选分类
**Validates: Requirements 1.8**

### Property 5: 订单来源占比总和
*For any* 订单来源分析数据，所有来源的占比率之和应等于100%
**Validates: Requirements 3.5, 3.7**

### Property 6: 订单类型占比总和
*For any* 订单类型分析数据，所有类型的占比率之和应等于100%
**Validates: Requirements 3.8, 3.9**

## Error Handling

### 前端错误处理

1. **API请求失败**: 显示错误提示，使用mock数据兜底展示
2. **数据加载中**: 显示Spin加载动画覆盖对应区域
3. **空数据**: 显示Empty空状态组件
4. **图表渲染失败**: 捕获异常，显示错误提示

### 后端错误处理

1. **数据库查询失败**: 返回500错误，记录日志
2. **参数校验失败**: 返回400错误，说明参数问题
3. **租户隔离**: 确保只查询当前租户schema的数据

## Testing Strategy

### 单元测试

- 前端组件测试：使用Vitest测试Vue组件渲染和交互
- 后端服务测试：使用Go testing测试Service层业务逻辑
- API测试：测试Handler层请求处理

### 属性测试

- 使用fast-check库进行前端属性测试
- 测试环比增长率显示逻辑
- 测试排序和筛选功能正确性
- 测试占比率计算正确性

### 集成测试

- 前后端联调测试
- 多租户数据隔离测试
