# Implementation Plan: Multi-Merchant Payment Service

## Overview

本实现计划将多商户收款服务分解为可执行的开发任务，采用增量开发方式，确保每个阶段都有可验证的成果。实现语言为 Go (后端) 和 TypeScript/Vue3 (前端)。

## Tasks

- [x] 1. 数据库迁移与模型定义
  - [x] 1.1 创建数据库迁移文件
    - 创建 `wechat_merchant_accounts` 表
    - 创建 `payment_router_config` 表
    - 创建 `merchant_payment_stats` 表
    - 创建 `user_payment_behavior` 表
    - 创建 `merchant_audit_logs` 表
    - 扩展 `payment_records` 表添加新字段
    - _Requirements: 9.1, 9.4_

  - [x] 1.2 定义 Go 数据模型
    - 创建 `models/wechat_merchant_account.go`
    - 创建 `models/payment_router_config.go`
    - 创建 `models/merchant_payment_stats.go`
    - 创建 `models/user_payment_behavior.go`
    - _Requirements: 9.1_

  - [x] 1.3 编写数据模型属性测试
    - **Property 14: Sensitive Data Encryption Round-Trip**
    - **Validates: Requirements 9.1, 9.3, 9.5**

- [x] 2. 商户号管理服务
  - [x] 2.1 实现 MerchantAccountRepository
    - 创建 `repository/merchant_account_repository.go`
    - 实现 CRUD 操作
    - 实现软删除逻辑
    - 实现敏感数据加密/解密
    - _Requirements: 1.1, 1.4, 1.5, 1.6_

  - [x] 2.2 实现 MerchantAccountService
    - 创建 `service/merchant_account_service.go`
    - 实现商户号创建、更新、删除
    - 实现凭证验证逻辑
    - 实现启用/禁用功能
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_

  - [x] 2.3 编写商户号管理属性测试
    - **Property 1: Merchant Account Storage Integrity**
    - **Property 2: Disabled Account Exclusion**
    - **Validates: Requirements 1.1, 1.4, 1.5, 9.4**

  - [x] 2.4 实现审计日志服务
    - 创建 `service/merchant_audit_service.go`
    - 记录所有商户号变更操作
    - _Requirements: 9.2_

  - [x] 2.5 编写审计日志属性测试
    - **Property 15: Audit Trail Completeness**
    - **Validates: Requirements 9.2**

- [x] 3. Checkpoint - 商户号管理基础功能
  - 确保所有测试通过，如有问题请询问用户

- [x] 4. 支付路由服务
  - [x] 4.1 实现随机选择策略
    - 创建 `service/payment_router_service.go`
    - 实现 `SelectMerchant` 随机选择
    - _Requirements: 2.1, 2.4_

  - [x] 4.2 编写随机选择属性测试
    - **Property 3: Random Selection Validity**
    - **Validates: Requirements 2.1**

  - [x] 4.3 实现加权随机选择策略
    - 实现基于权重的随机选择算法
    - _Requirements: 2.2_

  - [x] 4.4 编写加权选择属性测试
    - **Property 4: Weighted Selection Distribution**
    - **Validates: Requirements 2.2**

  - [x] 4.5 实现轮询选择策略
    - 实现 round-robin 选择算法
    - 维护轮询索引状态
    - _Requirements: 2.3_

  - [x] 4.6 编写轮询选择属性测试
    - **Property 5: Round-Robin Sequence**
    - **Validates: Requirements 2.3**

  - [x] 4.7 实现智能路由策略
    - 实现综合评分算法
    - 集成成功率、限额使用率、风险评分
    - _Requirements: 2.1, 2.2, 6.1_

  - [x] 4.8 实现路由配置管理
    - 实现 `GetConfig` 和 `UpdateConfig`
    - _Requirements: 2.4_

- [x] 5. 随机金额服务
  - [x] 5.1 实现 RandomAmountService
    - 创建 `service/random_amount_service.go`
    - 实现基于订单ID的确定性随机
    - 支持立减/加价/双向模式
    - _Requirements: 7.1, 7.2, 7.6, 7.8_

  - [x] 5.2 编写随机金额属性测试
    - **Property 10: Random Amount Range Invariant**
    - **Property 11: Random Amount Determinism**
    - **Validates: Requirements 7.1, 7.2, 7.6, 7.9**

- [x] 6. Checkpoint - 路由与随机金额功能
  - 确保所有测试通过，如有问题请询问用户

- [x] 7. 风控服务
  - [x] 7.1 实现频率控制
    - 创建 `service/risk_control_service.go`
    - 实现冷却时间检查
    - 实现每日限额检查
    - _Requirements: 3.1_

  - [x] 7.2 实现时间控制（夜间模式）
    - 实现夜间时段检测
    - 实现夜间限额控制
    - _Requirements: 3.1_

  - [x] 7.3 实现新号养护保护
    - 检测新商户号
    - 实现养护期限额控制
    - _Requirements: 6.3_

  - [x] 7.4 实现用户行为记录
    - 记录用户支付行为
    - 更新每日统计
    - _Requirements: 3.2_

- [x] 8. 商户监控服务
  - [x] 8.1 实现 MerchantMonitorService
    - 创建 `service/merchant_monitor_service.go`
    - 实现支付结果记录
    - 实现统计计算
    - _Requirements: 6.1, 6.2, 6.4_

  - [x] 8.2 编写统计准确性属性测试
    - **Property 12: Statistics Accuracy**
    - **Validates: Requirements 6.1, 6.2, 6.4**

  - [x] 8.3 实现自动禁用逻辑
    - 实现成功率阈值检测
    - 实现自动禁用触发
    - _Requirements: 6.3_

  - [x] 8.4 编写自动禁用属性测试
    - **Property 13: Auto-Disable Threshold**
    - **Validates: Requirements 6.3**

  - [x] 8.5 实现风险评分计算
    - 实现每日风险评分算法
    - _Requirements: 6.1_

- [x] 9. Checkpoint - 风控与监控功能
  - 确保所有测试通过，如有问题请询问用户

- [x] 10. 支付流程集成
  - [x] 10.1 修改支付服务集成多商户
    - 修改 `service/payment_service.go`
    - 集成商户号选择
    - 集成随机金额
    - 集成风控检查
    - _Requirements: 3.1, 3.2, 7.3, 7.4_

  - [x] 10.2 编写支付记录完整性属性测试
    - **Property 6: Payment Record Integrity**
    - **Validates: Requirements 3.2, 4.4, 5.4, 7.4**

  - [x] 10.3 实现支付重试机制
    - 实现失败后切换商户号重试
    - 实现重试次数限制
    - _Requirements: 3.3, 3.4, 3.5_

  - [x] 10.4 编写重试限制属性测试
    - **Property 7: Retry Limit Enforcement**
    - **Validates: Requirements 3.3, 3.4**

- [x] 11. 回调处理
  - [x] 11.1 修改回调处理支持多商户
    - 修改 `handler/payment_callback_handler.go`
    - 根据 mch_id 识别商户号
    - 使用对应商户号验签
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5_

  - [x] 11.2 编写回调识别属性测试
    - **Property 8: Callback Merchant Identification**
    - **Validates: Requirements 4.1, 4.2, 4.5**

- [x] 12. 退款处理
  - [x] 12.1 修改退款服务支持多商户
    - 修改 `service/refund_service.go`
    - 使用原支付商户号退款
    - 处理商户号禁用/删除情况
    - _Requirements: 5.1, 5.2, 5.3, 5.4_

  - [x] 12.2 编写退款一致性属性测试
    - **Property 9: Refund Merchant Consistency**
    - **Validates: Requirements 5.1, 5.2**

- [x] 13. Checkpoint - 支付流程集成完成
  - 确保所有测试通过，如有问题请询问用户

- [x] 14. 后端 API 接口
  - [x] 14.1 实现商户号管理 API
    - 创建 `handler/merchant_handler.go`
    - 实现 CRUD 接口
    - 实现测试连接接口
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6_

  - [x] 14.2 实现路由配置 API
    - 实现获取/更新配置接口
    - _Requirements: 2.4_

  - [x] 14.3 实现统计 API
    - 实现商户号统计接口
    - 实现汇总统计接口
    - _Requirements: 6.4_

  - [x] 14.4 注册路由
    - 在路由配置中注册新接口
    - _Requirements: 8.1_

- [x] 15. 前端 API 层
  - [x] 15.1 创建商户号管理 API
    - 创建 `api/merchantAccount.ts`
    - 定义类型接口
    - 实现 API 调用函数
    - _Requirements: 8.1_

- [x] 16. 前端组件开发
  - [x] 16.1 创建商户号列表组件
    - 创建 `components/settings/MerchantAccountList.vue`
    - 实现列表展示（状态、统计、操作）
    - 实现启用/禁用开关
    - 实现删除确认
    - _Requirements: 8.1, 8.4, 8.5, 8.11_

  - [x] 16.2 创建商户号表单组件
    - 创建 `components/settings/MerchantAccountForm.vue`
    - 实现新增/编辑表单
    - 实现证书文件上传
    - 实现表单验证
    - _Requirements: 8.2, 8.3, 8.9, 8.10_

  - [x] 16.3 创建策略配置组件
    - 创建 `components/settings/PaymentRouterConfig.vue`
    - 实现策略选择（随机/加权/轮询/智能）
    - 实现权重配置
    - _Requirements: 8.7_

  - [x] 16.4 创建随机金额配置组件
    - 创建 `components/settings/RandomAmountConfig.vue`
    - 实现启用开关
    - 实现范围配置
    - 实现模式选择
    - _Requirements: 8.8_

  - [x] 16.5 创建风控配置组件
    - 创建 `components/settings/RiskControlConfig.vue`
    - 实现频率控制配置
    - 实现夜间模式配置
    - 实现新号养护配置
    - _Requirements: 8.7_

  - [x] 16.6 创建商户统计组件
    - 创建 `components/settings/MerchantStats.vue`
    - 实现统计图表展示
    - 实现健康状态指示
    - _Requirements: 8.6, 8.11_

- [x] 17. 前端页面集成
  - [x] 17.1 重构 PaymentConfig.vue
    - 在微信支付 Tab 中集成多商户管理
    - 添加商户号列表区域
    - 添加策略配置区域
    - 添加随机金额配置区域
    - 添加风控配置区域
    - _Requirements: 8.12_

  - [x] 17.2 实现敏感数据脱敏显示
    - API密钥、私钥等显示为星号
    - 提供"显示/隐藏"切换
    - _Requirements: 8.9_

- [x] 18. Checkpoint - 前端功能完成
  - 确保前端功能正常，如有问题请询问用户

- [x] 19. 集成测试
  - [x] 19.1 编写端到端集成测试
    - 测试完整支付流程
    - 测试重试机制
    - 测试回调处理
    - 测试退款流程
    - _Requirements: 3.1, 3.2, 3.3, 4.1, 5.1_

- [x] 20. Final Checkpoint - 全部功能完成
  - 确保所有测试通过，如有问题请询问用户

## Notes

- All tasks are required for comprehensive implementation
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
- 前端组件基于 Element Plus 组件库开发
- 后端使用 gopter 库进行属性测试
