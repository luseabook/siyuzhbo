# Requirements Document

## Introduction

本需求文档描述租户前端数据统计模块的增强功能，参考CRMEB_PRO_v3.5的统计模块，新增商品统计、交易统计、订单统计三个独立菜单页面，完整复现其界面、布局和功能。

## Glossary

- **Tenant System**: 租户管理系统，用于商户管理其店铺的后台系统
- **Product Statistics**: 商品统计，展示商品浏览、销售、转化等数据
- **Transaction Statistics**: 交易统计，展示营业额、订单金额、支付人数等交易数据
- **Order Statistics**: 订单统计，展示订单数量、来源分析、类型分析等数据
- **ECharts**: 图表库，用于数据可视化展示
- **Ring Ratio**: 环比，与上一周期相比的增长率
- **Conversion Rate**: 转化率，访客到支付的转化比例
- **Card Component**: 卡片组件，用于展示统计指标的容器
- **Icon Circle**: 圆形图标，32x32像素的彩色圆形背景配白色图标

## Requirements

### Requirement 1: 商品统计页面

**User Story:** As a 租户运营人员, I want to 查看商品的浏览、销售、转化等统计数据, so that I can 了解商品表现并优化运营策略.

#### Acceptance Criteria

1. WHEN 用户访问商品统计页面 THEN THE system SHALL 显示商品概况区域，包含10个核心指标卡片：商品浏览量、商品访客数、加购件数、下单件数、支付件数、支付金额、成本金额、退款金额、退款件数、访客-支付转化率
2. WHEN 用户选择时间范围 THEN THE system SHALL 根据选定时间范围更新所有统计数据，支持今天、昨天、最近7天、最近30天、上月、本月、本年及自定义日期范围
3. WHEN 显示每个指标卡片 THEN THE system SHALL 展示当前值和环比增长率，环比增长为正显示红色上箭头，为负显示绿色下箭头
4. WHEN 用户点击查询按钮 THEN THE system SHALL 刷新商品概况数据和趋势图表
5. WHEN 用户点击导出按钮 THEN THE system SHALL 导出当前时间范围内的商品统计数据为Excel文件
6. WHEN 商品概况数据加载完成 THEN THE system SHALL 显示商品趋势折线图，包含支付金额、支付件数、退款金额、退款件数四条曲线
7. WHEN 用户访问商品统计页面 THEN THE system SHALL 显示商品排行区域，支持按浏览量、访客数、加购件数、下单件数、支付金额、毛利率、收藏数、访客-支付转化率排序
8. WHEN 用户选择商品分类筛选 THEN THE system SHALL 仅显示所选分类下的商品排行数据
9. WHEN 显示商品排行表格 THEN THE system SHALL 展示商品图片、名称、浏览量、访客数、加购件数、下单件数、支付件数、支付金额、毛利率、收藏数、访客-支付转化率列

#### UI Layout Requirements (商品统计)

1. WHEN 渲染商品概况区域 THEN THE system SHALL 使用Card组件包裹，标题"商品概况"左对齐，右侧显示时间筛选器、查询按钮、导出按钮水平排列
2. WHEN 渲染指标卡片 THEN THE system SHALL 每行显示5个指标（大屏），响应式布局：1400px以下每行4个，1200px以下每行3个，900px以下每行2个
3. WHEN 渲染单个指标卡片 THEN THE system SHALL 左侧显示32x32圆形彩色图标（四色循环：蓝#1890ff、绿#00c050、橙#ffab2b、紫#b37feb），右侧显示指标名称（14px灰色）、数值（30px黑色粗体）、环比增长（12px）
4. WHEN 渲染趋势图表 THEN THE system SHALL 图表高度400px，支持工具栏保存图片功能，X轴标签倾斜40度显示日期
5. WHEN 渲染商品排行区域 THEN THE system SHALL 使用独立Card组件，标题"商品排行"左对齐，右侧显示商品分类级联选择器、统计类型下拉框、时间筛选器、查询按钮
6. WHEN 渲染商品排行表格 THEN THE system SHALL 商品图片列显示50x50缩略图，支持点击放大查看

### Requirement 2: 交易统计页面

**User Story:** As a 租户运营人员, I want to 查看店铺的交易数据和趋势, so that I can 掌握店铺营收状况并制定经营决策.

#### Acceptance Criteria

1. WHEN 用户访问交易统计页面 THEN THE system SHALL 显示今日交易概览区域，包含今日订单金额折线图（对比昨日）
2. WHEN 显示今日交易概览 THEN THE system SHALL 在右侧展示今日订单数、本月订单数、今日支付人数、本月支付人数四个指标，每个指标显示当前值、上期值和环比增长率
3. WHEN 用户访问交易统计页面 THEN THE system SHALL 显示交易概况区域，包含10个核心指标：营业额、交易金额、商品支付金额、购买会员金额、充值件数、线下收银金额、支出金额、余额支付金额、支付佣金金额、商品退款金额
4. WHEN 用户选择时间范围 THEN THE system SHALL 根据选定时间范围更新交易概况数据，支持今天、昨天、最近7天、最近30天、上月、本月、本年及自定义日期范围
5. WHEN 显示每个交易指标 THEN THE system SHALL 展示当前值和环比增长率
6. WHEN 用户点击导出按钮 THEN THE system SHALL 导出当前时间范围内的交易统计数据
7. WHEN 交易概况数据加载完成 THEN THE system SHALL 显示交易趋势折线图，展示营业额、交易金额、商品支付金额等多条曲线

#### UI Layout Requirements (交易统计)

1. WHEN 渲染今日交易概览区域 THEN THE system SHALL 使用Card组件，左右两栏布局（各占50%），左侧显示"今日订单金额"标题和大字金额，下方200px高度折线图对比今日/昨日
2. WHEN 渲染今日交易概览右侧 THEN THE system SHALL 分为左右两列，每列显示两个指标块（今日订单数+本月订单数、今日支付人数+本月支付人数），每个指标块包含130px高度的迷你折线图
3. WHEN 渲染交易概况区域 THEN THE system SHALL 使用独立Card组件，标题"交易概况"左对齐，右侧显示时间筛选器、查询按钮、导出按钮
4. WHEN 渲染交易指标卡片 THEN THE system SHALL 每行显示5个指标（大屏），响应式布局：1500px以下每行4个，1200px以下每行3个，900px以下每行2个
5. WHEN 渲染单个交易指标 THEN THE system SHALL 左侧显示32x32圆形彩色图标，右侧显示指标名称（带信息提示图标）、数值（30px）、环比增长
6. WHEN 渲染交易趋势图表 THEN THE system SHALL 图表高度400px，多条曲线使用不同颜色区分（蓝#5B8FF9、绿#5AD8A6、灰#5D7092、红#F5222D、橙#FFAB2B、紫#B37FEB），支持图例点击显示/隐藏

### Requirement 3: 订单统计页面

**User Story:** As a 租户运营人员, I want to 查看订单的数量、来源和类型分布, so that I can 分析订单结构并优化销售渠道.

#### Acceptance Criteria

1. WHEN 用户访问订单统计页面 THEN THE system SHALL 显示时间筛选器，支持自定义日期范围选择
2. WHEN 用户选择时间范围 THEN THE system SHALL 更新所有订单统计数据
3. WHEN 订单统计数据加载完成 THEN THE system SHALL 显示6个核心指标卡片：支付订单数、实付金额、退款订单量、退款金额、用券金额、用券数量
4. WHEN 订单统计数据加载完成 THEN THE system SHALL 显示营业趋势折线图，包含支付订单数、实付金额、退款订单量、退款金额四条曲线
5. WHEN 用户访问订单统计页面 THEN THE system SHALL 显示订单来源分析区域，以饼图和表格两种形式展示各渠道订单占比
6. WHEN 用户点击切换样式按钮 THEN THE system SHALL 在饼图和表格视图之间切换显示订单来源数据
7. WHEN 显示订单来源表格 THEN THE system SHALL 展示序号、来源名称、订单量、占比率列，占比率以进度条形式展示
8. WHEN 用户访问订单统计页面 THEN THE system SHALL 显示订单类型分析区域，以饼图和表格两种形式展示各类型订单占比
9. WHEN 显示订单类型表格 THEN THE system SHALL 展示序号、类型名称、金额、占比率列

#### UI Layout Requirements (订单统计)

1. WHEN 渲染订单统计页面顶部 THEN THE system SHALL 使用Card组件显示时间筛选器，标签"选择时间："后跟日期范围选择器
2. WHEN 渲染指标卡片区域 THEN THE system SHALL 使用6列等宽布局显示指标卡片，每个卡片包含指标名称和数值
3. WHEN 渲染营业趋势图表 THEN THE system SHALL 使用Card组件包裹，标题"营业趋势"，图表高度400px，支持工具栏保存图片
4. WHEN 渲染订单来源分析区域 THEN THE system SHALL 使用Card组件，标题"订单来源分析"左对齐，右侧显示"切换样式"按钮（圆角边框样式）
5. WHEN 渲染订单类型分析区域 THEN THE system SHALL 使用Card组件，标题"订单类型分析"左对齐，右侧显示"切换样式"按钮
6. WHEN 渲染来源/类型分析区域 THEN THE system SHALL 两个Card组件水平并排显示，各占50%宽度
7. WHEN 渲染占比率进度条 THEN THE system SHALL 显示灰色背景条（#f2f2f2）上叠加蓝色进度条（cornflowerblue），高度8px，圆角，右侧显示百分比数值
8. WHEN 渲染饼图 THEN THE system SHALL 使用ECharts饼图，显示各项占比，支持hover显示详情

### Requirement 4: 导航菜单集成

**User Story:** As a 租户运营人员, I want to 通过侧边栏菜单快速访问各统计页面, so that I can 方便地在不同统计维度间切换.

#### Acceptance Criteria

1. WHEN 用户展开数据统计菜单 THEN THE system SHALL 显示商品统计、交易统计、订单统计三个子菜单项
2. WHEN 用户点击任一统计子菜单 THEN THE system SHALL 导航到对应的统计页面
3. WHEN 用户位于某统计页面 THEN THE system SHALL 高亮显示对应的菜单项

### Requirement 5: 通用样式规范

**User Story:** As a 前端开发者, I want to 遵循统一的样式规范, so that 三个统计页面保持视觉一致性.

#### Acceptance Criteria

1. WHEN 渲染任意Card组件 THEN THE system SHALL 使用无边框样式（bordered=false），无悬停阴影效果
2. WHEN 渲染标题文字 THEN THE system SHALL 使用16px字号，颜色rgba(0,0,0,0.85)，font-weight: 500
3. WHEN 渲染指标数值 THEN THE system SHALL 使用30px字号，颜色rgba(0,0,0,0.85)，font-weight: 400
4. WHEN 渲染环比增长正值 THEN THE system SHALL 使用红色#F5222D显示数值和上箭头图标
5. WHEN 渲染环比增长负值 THEN THE system SHALL 使用绿色#39C15B显示数值和下箭头图标
6. WHEN 渲染时间筛选器 THEN THE system SHALL 使用DatePicker组件，格式yyyy/MM/dd，支持快捷选项（今天、昨天、最近7天、最近30天、上月、本月、本年）
7. WHEN 渲染按钮 THEN THE system SHALL 查询按钮使用primary类型，导出按钮使用primary类型，切换样式按钮使用边框圆角样式（border-radius: 15px, padding: 0 10px）
8. WHEN 渲染ECharts图表 THEN THE system SHALL 启用tooltip（trigger: axis），启用图例（居中显示），启用工具栏保存图片功能，X轴标签倾斜40度
9. WHEN 页面加载数据时 THEN THE system SHALL 显示Spin加载动画覆盖在对应区域上

### Requirement 6: 后端API支持

**User Story:** As a 系统开发者, I want to 提供完整的统计数据API, so that 前端页面能够获取所需的统计数据.

#### Acceptance Criteria

1. WHEN 前端请求商品统计基础数据 THEN THE system SHALL 返回商品浏览量、访客数、加购件数、下单件数、支付件数、支付金额、成本金额、退款金额、退款件数、转化率及其环比数据
2. WHEN 前端请求商品统计趋势数据 THEN THE system SHALL 返回指定时间范围内每日的支付金额、支付件数、退款金额、退款件数数据
3. WHEN 前端请求商品排行数据 THEN THE system SHALL 返回按指定排序字段排序的商品列表，包含各项统计指标
4. WHEN 前端请求交易统计今日数据 THEN THE system SHALL 返回今日订单金额按小时分布、今日/本月订单数、今日/本月支付人数及环比数据
5. WHEN 前端请求交易统计概况数据 THEN THE system SHALL 返回营业额、交易金额等10项指标及其环比数据和趋势数据
6. WHEN 前端请求订单统计基础数据 THEN THE system SHALL 返回支付订单数、实付金额、退款订单量、退款金额、用券金额、用券数量
7. WHEN 前端请求订单统计趋势数据 THEN THE system SHALL 返回指定时间范围内每日的订单趋势数据
8. WHEN 前端请求订单来源分析数据 THEN THE system SHALL 返回各渠道的订单数量和占比
9. WHEN 前端请求订单类型分析数据 THEN THE system SHALL 返回各类型订单的金额和占比
