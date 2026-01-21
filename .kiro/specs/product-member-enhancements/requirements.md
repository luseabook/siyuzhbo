# Requirements Document

## Introduction

本需求文档描述商品管理和会员管理的增强功能，包括商品复制、商品独立分佣策略、会员ID搜索、会员导入导出、以及订单导出增加分佣信息等功能。这些功能旨在提升运营效率和数据管理能力。

## Glossary

- **System**: 租户后台管理系统
- **Product**: 商品实体，包含名称、价格、库存、分类等属性
- **Member**: 会员实体，包含昵称、手机号、等级、余额等属性
- **Commission Policy**: 分佣策略，定义分销佣金的计算规则
- **First Rate**: 一级分佣比例，直接推荐人获得的佣金比例
- **Second Rate**: 二级分佣比例，间接推荐人获得的佣金比例
- **SKU**: 商品规格单元，包含规格值、价格、库存等

## Requirements

### Requirement 1: 商品复制功能

**User Story:** As a 运营人员, I want to 复制现有商品快速创建新商品, so that 我可以提高商品上架效率。

#### Acceptance Criteria

1. WHEN 运营人员点击商品列表中的「复制」按钮 THEN THE System SHALL 创建一个新商品，名称添加"(副本)"后缀
2. WHEN 商品被复制 THEN THE System SHALL 复制原商品的基本信息、规格、图片、分佣策略
3. WHEN 商品被复制 THEN THE System SHALL 为新商品生成新的SKU编码
4. WHEN 商品被复制 THEN THE System SHALL 将新商品的销量设置为0
5. WHEN 商品被复制 THEN THE System SHALL 将新商品状态设置为"下架"

### Requirement 2: 商品独立分佣策略

**User Story:** As a 运营人员, I want to 为单个商品设置独立的分佣比例, so that 我可以针对不同商品制定差异化的分销策略。

#### Acceptance Criteria

1. WHEN 运营人员编辑商品时 THEN THE System SHALL 显示「分佣设置」Tab页
2. WHEN 运营人员启用独立分佣开关 THEN THE System SHALL 显示一级分佣比例和二级分佣比例输入框
3. WHEN 运营人员设置分佣比例 THEN THE System SHALL 验证比例值在0-100之间
4. WHEN 计算订单分佣时 THEN THE System SHALL 优先使用商品独立分佣策略，若未设置则使用系统默认策略
5. WHEN 运营人员关闭独立分佣开关 THEN THE System SHALL 使用系统默认分佣策略

### Requirement 3: 会员ID搜索

**User Story:** As a 运营人员, I want to 通过会员ID搜索会员, so that 我可以快速定位特定会员。

#### Acceptance Criteria

1. WHEN 运营人员在会员列表页面 THEN THE System SHALL 显示会员ID搜索输入框
2. WHEN 运营人员输入会员ID并搜索 THEN THE System SHALL 返回匹配的会员记录
3. WHEN 搜索的会员ID不存在 THEN THE System SHALL 显示空结果列表

### Requirement 4: 会员导入导出

**User Story:** As a 运营人员, I want to 批量导出和导入会员数据, so that 我可以批量修改会员等级等信息。

#### Acceptance Criteria

1. WHEN 运营人员点击「导出」按钮 THEN THE System SHALL 导出会员数据为Excel文件
2. WHEN 导出会员数据 THEN THE System SHALL 包含会员ID、昵称、手机号、等级、余额、积分、注册时间、上级推荐人字段
3. WHEN 运营人员上传导入文件 THEN THE System SHALL 校验文件格式和数据有效性
4. WHEN 导入数据校验通过 THEN THE System SHALL 显示预览结果供运营人员确认
5. WHEN 运营人员确认导入 THEN THE System SHALL 批量更新会员等级信息
6. WHEN 导入数据包含余额或积分修改 THEN THE System SHALL 拒绝该修改并提示安全限制

### Requirement 5: 订单导出增加分佣信息

**User Story:** As a 运营人员, I want to 在订单导出中查看商品的分佣策略, so that 我可以分析分销效果。

#### Acceptance Criteria

1. WHEN 运营人员导出订单数据 THEN THE System SHALL 包含分佣类型字段（系统默认/商品独立）
2. WHEN 运营人员导出订单数据 THEN THE System SHALL 包含一级分佣比例和二级分佣比例字段
3. WHEN 运营人员导出订单数据 THEN THE System SHALL 包含一级分佣金额和二级分佣金额字段
4. WHEN 订单商品使用系统默认分佣 THEN THE System SHALL 在分佣类型字段显示"系统默认"
5. WHEN 订单商品使用独立分佣策略 THEN THE System SHALL 在分佣类型字段显示"商品独立"

### Requirement 6: 向后兼容性保障

**User Story:** As a 系统管理员, I want to 确保新功能不影响现有功能, so that 系统稳定运行。

#### Acceptance Criteria

1. WHEN 商品未设置独立分佣策略 THEN THE System SHALL 继续使用系统默认分佣策略计算佣金
2. WHEN 新增数据库字段 THEN THE System SHALL 设置合理的默认值，确保现有数据正常工作
3. WHEN 商品复制功能执行 THEN THE System SHALL 保持原商品数据不变
4. WHEN 会员导入功能执行 THEN THE System SHALL 仅更新指定字段，保持其他字段不变
5. WHEN 新增API接口 THEN THE System SHALL 保持现有API接口的请求和响应格式不变
6. WHEN 修改现有组件 THEN THE System SHALL 保持组件的原有功能和交互方式不变
