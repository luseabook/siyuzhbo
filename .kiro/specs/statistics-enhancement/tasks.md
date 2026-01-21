# Implementation Plan

## 1. 前端基础设施

- [x] 1.1 创建统计页面路由配置
  - 在 router/index.ts 中添加 /statistic/product、/statistic/transaction、/statistic/order 路由
  - 更新侧边栏菜单配置，添加数据统计子菜单
  - _Requirements: 4.1, 4.2, 4.3_

- [x] 1.2 创建统计API接口定义
  - 在 api/statistic.ts 中添加商品统计、交易统计、订单统计相关API函数
  - 定义TypeScript接口类型
  - _Requirements: 6.1-6.9_

- [x] 1.3 创建共享组件 StatCard.vue
  - 实现统计指标卡片组件，支持圆形图标、数值、环比显示
  - 支持四色循环（蓝、绿、橙、紫）
  - 环比正值红色上箭头，负值绿色下箭头
  - _Requirements: 1.3, 5.2, 5.3, 5.4, 5.5_

- [x] 1.4 编写 StatCard 组件属性测试
  - **Property 1: 环比增长率显示正确性**
  - **Validates: Requirements 1.3, 2.5**

## 2. 商品统计页面

- [x] 2.1 创建商品统计页面基础结构
  - 创建 views/statistic/product.vue
  - 实现页面整体布局：商品概况区域 + 商品排行区域
  - _Requirements: 1.1, UI Layout 1_

- [x] 2.2 实现商品概况区域
  - 实现10个指标卡片的响应式布局（5/4/3/2列自适应）
  - 实现时间筛选器（支持快捷选项和自定义日期）
  - 实现查询和导出按钮
  - _Requirements: 1.1, 1.2, 1.4, 1.5, UI Layout 2, 3_

- [x] 2.3 实现商品趋势图表
  - 使用ECharts实现折线图，包含4条曲线
  - 图表高度400px，X轴标签倾斜40度
  - 支持工具栏保存图片
  - _Requirements: 1.6, UI Layout 4_

- [x] 2.4 实现商品排行区域
  - 实现商品分类级联选择器
  - 实现统计类型下拉框（8种排序方式）
  - 实现商品排行表格（11列）
  - _Requirements: 1.7, 1.8, 1.9, UI Layout 5, 6_

- [x] 2.5 编写商品排行排序属性测试
  - **Property 3: 商品排行排序正确性**
  - **Validates: Requirements 1.7**

- [x] 2.6 编写商品分类筛选属性测试
  - **Property 4: 商品分类筛选正确性**
  - **Validates: Requirements 1.8**

## 3. 交易统计页面

- [x] 3.1 创建交易统计页面基础结构
  - 创建 views/statistic/transaction.vue
  - 实现页面整体布局：今日交易概览 + 交易概况区域
  - _Requirements: 2.1, 2.3_

- [x] 3.2 实现今日交易概览区域
  - 左右两栏布局各50%
  - 左侧：今日订单金额标题 + 大字金额 + 200px折线图（对比今日/昨日）
  - 右侧：4个指标块（今日订单数、本月订单数、今日支付人数、本月支付人数）
  - 每个指标块包含130px迷你折线图
  - _Requirements: 2.1, 2.2, UI Layout 1, 2_

- [x] 3.3 实现交易概况区域
  - 实现10个交易指标卡片的响应式布局
  - 实现时间筛选器、查询按钮、导出按钮
  - 每个指标显示名称、数值、环比增长、信息提示图标
  - _Requirements: 2.3, 2.4, 2.5, 2.6, UI Layout 3, 4, 5_

- [x] 3.4 实现交易趋势图表
  - 使用ECharts实现多曲线折线图
  - 6种颜色区分不同曲线
  - 支持图例点击显示/隐藏
  - _Requirements: 2.7, UI Layout 6_

## 4. 订单统计页面

- [x] 4.1 创建订单统计页面基础结构
  - 创建 views/statistic/order.vue
  - 实现页面整体布局：时间筛选 + 指标卡片 + 趋势图 + 来源/类型分析
  - _Requirements: 3.1_

- [x] 4.2 实现订单指标卡片区域
  - 实现6列等宽布局的指标卡片
  - 显示支付订单数、实付金额、退款订单量、退款金额、用券金额、用券数量
  - _Requirements: 3.3, UI Layout 2_

- [x] 4.3 实现营业趋势图表
  - 使用ECharts实现折线图，包含4条曲线
  - 图表高度400px，支持工具栏保存图片
  - _Requirements: 3.4, UI Layout 3_

- [x] 4.4 实现订单来源分析区域
  - 实现饼图和表格两种视图
  - 实现切换样式按钮（圆角边框样式）
  - 表格显示序号、来源名称、订单量、占比率（进度条形式）
  - _Requirements: 3.5, 3.6, 3.7, UI Layout 4, 7_

- [x] 4.5 实现订单类型分析区域
  - 实现饼图和表格两种视图
  - 来源/类型分析区域并排显示各50%
  - 表格显示序号、类型名称、金额、占比率
  - _Requirements: 3.8, 3.9, UI Layout 5, 6_

- [x] 4.6 编写订单来源占比属性测试
  - **Property 5: 订单来源占比总和**
  - **Validates: Requirements 3.5, 3.7**

- [x] 4.7 编写订单类型占比属性测试
  - **Property 6: 订单类型占比总和**
  - **Validates: Requirements 3.8, 3.9**

## 5. 后端API实现

- [x] 5.1 实现商品统计API
  - GET /api/v1/operator/statistic/product/basic - 商品统计基础数据
  - GET /api/v1/operator/statistic/product/trend - 商品统计趋势数据
  - GET /api/v1/operator/statistic/product/ranking - 商品排行数据
  - _Requirements: 6.1, 6.2, 6.3_

- [x] 5.2 实现交易统计API
  - GET /api/v1/operator/statistic/trade/top - 交易统计今日数据
  - GET /api/v1/operator/statistic/trade/bottom - 交易统计概况数据
  - _Requirements: 6.4, 6.5_

- [x] 5.3 实现订单统计API
  - GET /api/v1/operator/statistic/order/basic - 订单统计基础数据
  - GET /api/v1/operator/statistic/order/trend - 订单统计趋势数据
  - GET /api/v1/operator/statistic/order/channel - 订单来源分析
  - GET /api/v1/operator/statistic/order/type - 订单类型分析
  - _Requirements: 6.6, 6.7, 6.8, 6.9_

- [x] 5.4 编写时间范围筛选属性测试
  - **Property 2: 时间范围筛选数据一致性**
  - **Validates: Requirements 1.2, 2.4, 3.2**

## 6. Checkpoint - 确保所有测试通过

- [x] 6.1 Checkpoint
  - All 21 tests pass (npm run test)
  - Frontend: StatCard component tests (7 tests)
  - Frontend: Statistics module property tests (14 tests)
