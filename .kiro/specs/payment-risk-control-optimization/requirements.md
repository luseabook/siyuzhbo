# Requirements Document

## Introduction

本功能旨在优化汇付天下支付接口的风控规避策略。当前系统在短时间内发起相同金额的支付请求时，容易触发汇付天下的风控规则导致支付失败。通过金额随机化、商品描述差异化、请求流水号优化等技术手段，降低触发风控的概率，提升支付成功率。

## Glossary

- **汇付天下 (Huifu)**: 第三方支付服务提供商，提供聚合支付能力
- **风控 (Risk Control)**: 支付平台的风险控制机制，用于识别和阻止可疑交易
- **TransAmt**: 汇付支付接口中的交易金额字段，单位为元
- **ReqSeqID**: 请求流水号，用于唯一标识每笔支付请求
- **GoodsDesc**: 商品描述字段，展示在支付页面
- **随机分 (Random Cents)**: 在原金额基础上添加的随机零头金额（0.01-0.99元）

## Requirements

### Requirement 1

**User Story:** As a 用户, I want 支付金额自动添加随机零头, so that 避免因相同金额触发风控导致支付失败。

#### Acceptance Criteria

1. WHEN 系统创建汇付支付请求 THEN 系统 SHALL 在原订单金额基础上添加 0.01 至 0.99 元的随机零头
2. WHEN 随机零头被添加到支付金额 THEN 系统 SHALL 将原始金额和实际支付金额分别记录到支付记录中
3. WHEN 支付成功回调到达 THEN 系统 SHALL 使用原始订单金额更新订单状态，而非实际支付金额
4. WHEN 发起退款 THEN 系统 SHALL 使用实际支付金额（含随机零头）作为退款金额

### Requirement 2

**User Story:** As a 用户, I want 商品描述包含更多差异化信息, so that 降低因相同描述触发风控的概率。

#### Acceptance Criteria

1. WHEN 系统构建支付请求的商品描述 THEN 系统 SHALL 包含商品名称前8个字符
2. WHEN 系统构建支付请求的商品描述 THEN 系统 SHALL 包含当前时间戳（格式：HHMMSS）
3. WHEN 商品名称为空 THEN 系统 SHALL 使用"商品"作为默认描述前缀

### Requirement 3

**User Story:** As a 系统管理员, I want 请求流水号具有更高的唯一性和随机性, so that 避免流水号模式被风控系统识别。

#### Acceptance Criteria

1. WHEN 系统生成请求流水号 THEN 系统 SHALL 包含日期时间（格式：yyyyMMddHHmmss）
2. WHEN 系统生成请求流水号 THEN 系统 SHALL 包含 6 位随机字符（字母数字混合）
3. WHEN 系统生成请求流水号 THEN 流水号总长度 SHALL 不超过 32 个字符

### Requirement 4

**User Story:** As a 用户, I want 小程序支付按钮有防重复点击保护, so that 避免快速重复点击导致多次支付请求。

#### Acceptance Criteria

1. WHEN 用户点击支付按钮 THEN 小程序 SHALL 立即禁用按钮并显示"支付中..."加载提示
2. WHEN 支付流程完成或失败 THEN 小程序 SHALL 恢复按钮可点击状态并隐藏加载提示
3. WHEN 用户在按钮禁用期间再次点击 THEN 小程序 SHALL 显示"正在处理中，请稍候"的轻提示（toast）

### Requirement 5

**User Story:** As a 开发人员, I want 随机零头范围通过代码常量配置, so that 保持系统简单可控。

#### Acceptance Criteria

1. WHEN 系统生成随机零头 THEN 系统 SHALL 使用代码中定义的常量范围（默认 1-99 分）
2. WHEN 需要调整范围 THEN 开发人员 SHALL 修改代码常量并重新部署
