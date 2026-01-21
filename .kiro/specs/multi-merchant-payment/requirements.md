# Requirements Document

## Introduction

本功能为租户端提供微信多商户收款服务，支持绑定多个微信支付商户号，在用户购买商品时随机选择一个可用的商户号进行收款。这种设计可以分散支付风险、提高收款成功率，并支持商户号轮换策略。

## Glossary

- **Tenant**: 租户，使用本系统的商家
- **Merchant_Account**: 微信支付商户号账户，包含商户号、API密钥、证书等配置信息
- **Payment_Router**: 支付路由器，负责根据策略选择商户号
- **Selection_Strategy**: 商户号选择策略，如随机、轮询、权重等
- **Merchant_Pool**: 商户号池，存储租户配置的所有可用商户号

## Requirements

### Requirement 1: 多商户号管理

**User Story:** As a 租户管理员, I want to 添加和管理多个微信支付商户号, so that 我可以使用多个商户号进行收款分流。

#### Acceptance Criteria

1. THE Merchant_Account_Service SHALL support storing multiple merchant accounts per tenant
2. WHEN a tenant adds a new merchant account, THE Merchant_Account_Service SHALL validate the merchant credentials before saving
3. WHEN a tenant updates a merchant account, THE Merchant_Account_Service SHALL re-validate the credentials
4. WHEN a tenant deletes a merchant account, THE Merchant_Account_Service SHALL mark it as deleted and prevent its use in new payments
5. THE Merchant_Account_Service SHALL support enabling or disabling individual merchant accounts
6. WHEN listing merchant accounts, THE Merchant_Account_Service SHALL return only non-deleted accounts with masked sensitive data

### Requirement 2: 商户号选择策略

**User Story:** As a 租户管理员, I want to 配置商户号选择策略, so that 系统可以按照我的需求分配收款商户号。

#### Acceptance Criteria

1. THE Payment_Router SHALL support random selection strategy for choosing merchant accounts
2. THE Payment_Router SHALL support weighted random selection strategy based on configured weights
3. THE Payment_Router SHALL support round-robin selection strategy
4. WHEN no strategy is configured, THE Payment_Router SHALL default to random selection
5. THE Selection_Strategy SHALL only consider enabled merchant accounts in the selection pool
6. IF all merchant accounts are disabled, THEN THE Payment_Router SHALL return an error indicating no available merchant

### Requirement 3: 支付发起与商户号路由

**User Story:** As a 用户, I want to 购买商品时系统自动选择商户号收款, so that 我可以顺利完成支付。

#### Acceptance Criteria

1. WHEN a payment is initiated, THE Payment_Router SHALL select a merchant account based on the configured strategy
2. WHEN a payment is initiated, THE Payment_Service SHALL record which merchant account was used for the transaction
3. IF the selected merchant account fails, THEN THE Payment_Service SHALL attempt with another available merchant account
4. THE Payment_Service SHALL limit retry attempts to a maximum of 3 different merchant accounts
5. WHEN all retry attempts fail, THE Payment_Service SHALL return a payment failure with appropriate error message
6. THE Payment_Service SHALL log all merchant selection and retry events for audit purposes

### Requirement 4: 支付回调处理

**User Story:** As a 系统, I want to 正确处理来自不同商户号的支付回调, so that 订单状态可以正确更新。

#### Acceptance Criteria

1. WHEN a payment callback is received, THE Callback_Handler SHALL identify the merchant account by the mch_id in the callback
2. WHEN a payment callback is received, THE Callback_Handler SHALL verify the signature using the correct merchant's API key
3. IF the callback signature verification fails, THEN THE Callback_Handler SHALL reject the callback and log the event
4. WHEN a valid callback is processed, THE Callback_Handler SHALL update the payment record with the merchant account used
5. THE Callback_Handler SHALL support callbacks from all configured merchant accounts simultaneously

### Requirement 5: 退款处理

**User Story:** As a 租户管理员, I want to 使用原支付商户号进行退款, so that 退款可以正确处理。

#### Acceptance Criteria

1. WHEN a refund is initiated, THE Refund_Service SHALL use the same merchant account that processed the original payment
2. IF the original merchant account is disabled, THEN THE Refund_Service SHALL still use it for the refund operation
3. IF the original merchant account is deleted, THEN THE Refund_Service SHALL return an error indicating refund is not possible
4. THE Refund_Service SHALL record the merchant account used for each refund transaction

### Requirement 6: 商户号健康监控

**User Story:** As a 租户管理员, I want to 监控各商户号的支付成功率, so that 我可以及时发现问题商户号。

#### Acceptance Criteria

1. THE Merchant_Monitor SHALL track payment success rate for each merchant account
2. THE Merchant_Monitor SHALL track payment failure reasons for each merchant account
3. WHEN a merchant account's success rate falls below a configurable threshold, THE Merchant_Monitor SHALL automatically disable it
4. THE Merchant_Monitor SHALL provide statistics including total transactions, success count, failure count, and success rate
5. WHEN a merchant account is auto-disabled, THE Merchant_Monitor SHALL send a notification to the tenant

### Requirement 7: 支付金额随机尾数

**User Story:** As a 租户管理员, I want to 配置支付金额随机尾数功能, so that 每笔支付金额都略有不同以降低风控风险。

#### Acceptance Criteria

1. THE Random_Amount_Service SHALL support adding random cents (0.01-0.99元) to the original payment amount
2. THE Random_Amount_Service SHALL support configurable random range (minimum and maximum cents)
3. WHEN random amount is enabled, THE Payment_Service SHALL add random cents to each payment
4. THE Payment_Service SHALL record both original amount and actual payment amount in the payment record
5. WHEN displaying order amount to user, THE Order_Service SHALL show the actual payment amount (with random cents)
6. THE Random_Amount_Service SHALL ensure the random amount is deterministic for the same order (using order ID as seed)
7. WHEN processing refunds, THE Refund_Service SHALL refund the actual paid amount (including random cents)
8. THE Random_Amount_Service SHALL support enabling or disabling the feature per tenant
9. FOR ALL payment amounts, the actual amount SHALL equal original amount plus random cents within configured range

### Requirement 8: 前端管理界面

**User Story:** As a 租户管理员, I want to 在现有微信支付配置界面管理多商户号, so that 我可以方便地配置和监控所有商户号。

#### Acceptance Criteria

1. THE Admin_UI SHALL display a list of all configured merchant accounts with status indicators
2. THE Admin_UI SHALL provide a form to add new merchant accounts with all required fields
3. THE Admin_UI SHALL support editing existing merchant account configurations
4. THE Admin_UI SHALL support enabling/disabling merchant accounts with a toggle switch
5. THE Admin_UI SHALL support deleting merchant accounts with confirmation dialog
6. THE Admin_UI SHALL display merchant account statistics (transaction count, success rate) in the list view
7. THE Admin_UI SHALL provide a strategy configuration section to select and configure selection strategy
8. THE Admin_UI SHALL provide a random amount configuration section with enable toggle and range inputs
9. WHEN displaying sensitive data (API keys, certificates), THE Admin_UI SHALL mask them with asterisks
10. THE Admin_UI SHALL validate all input fields before submission
11. THE Admin_UI SHALL display real-time health status for each merchant account
12. THE Admin_UI SHALL integrate seamlessly with the existing payment configuration page layout

### Requirement 9: 数据持久化

**User Story:** As a 系统, I want to 安全存储商户号配置信息, so that 支付功能可以正常运行。

#### Acceptance Criteria

1. THE Database SHALL store merchant account configurations in a dedicated table with proper encryption for sensitive fields
2. THE Database SHALL maintain audit trail for all merchant account changes
3. WHEN storing private keys and certificates, THE Database SHALL encrypt them using AES-256
4. THE Database SHALL support soft delete for merchant accounts to preserve payment history references
5. FOR ALL merchant account records, serializing then deserializing SHALL produce an equivalent configuration object (round-trip property)

