# Implementation Plan

- [x] 1. 创建随机零头生成工具






  - [x] 1.1 创建 pkg/payment/random_cents.go 文件

    - 定义 MinRandomCents = 1 和 MaxRandomCents = 99 常量
    - 实现 GenerateRandomCents() 函数，返回 [1, 99] 范围内的随机整数
    - 实现 ApplyRandomCents(originalAmount float64) 函数，返回实际金额和随机零头
    - _Requirements: 1.1, 5.1_

  - [x] 1.2 编写属性测试验证随机零头范围

    - **Property 1: 随机零头范围正确性**
    - **Validates: Requirements 1.1, 5.1**

  - [x] 1.3 编写属性测试验证金额计算

    - **Property 2: 金额计算正确性**
    - **Validates: Requirements 1.1**


- [x] 2. 创建商品描述生成工具





  - [x] 2.1 创建 pkg/payment/goods_desc.go 文件

    - 实现 BuildGoodsDesc(productName string) 函数
    - 截取商品名前8个字符
    - 添加 HHMMSS 格式时间戳
    - 处理空商品名称情况（使用"商品"作为默认值）
    - _Requirements: 2.1, 2.2, 2.3_

  - [x] 2.2 编写属性测试验证商品描述格式

    - **Property 3: 商品描述格式正确性**
    - **Validates: Requirements 2.1, 2.2, 2.3**


- [x] 3. 优化请求流水号生成





  - [x] 3.1 修改 pkg/payment/huifu_client.go 中的 GenerateReqSeqID() 函数

    - 格式改为：yyyyMMddHHmmss + 6位随机字符（字母数字混合）
    - 确保总长度不超过32字符
    - _Requirements: 3.1, 3.2, 3.3_

  - [x] 3.2 编写属性测试验证流水号格式

    - **Property 4: 请求流水号格式正确性**
    - **Validates: Requirements 3.1, 3.2, 3.3**



- [x] 4. Checkpoint - 确保所有工具函数测试通过



  - Ensure all tests pass, ask the user if questions arise.


- [x] 5. 修改支付服务集成随机零头





  - [x] 5.1 修改 PaymentService.createHuifuPayment() 方法

    - 调用 ApplyRandomCents() 生成随机零头
    - 调用 BuildGoodsDesc() 生成商品描述
    - 使用 actualAmount 作为 trans_amt 发送给汇付
    - 记录 originalAmount 和 actualAmount 到支付记录
    - _Requirements: 1.1, 1.2, 2.1, 2.2_

  - [x] 5.2 修改支付回调处理

    - 确保订单状态更新使用 originalAmount
    - _Requirements: 1.3_

  - [x] 5.3 修改退款逻辑

    - 确保退款使用 actualAmount（含随机零头）
    - _Requirements: 1.4_

  - [x] 5.4 编写属性测试验证退款金额

    - **Property 5: 退款金额正确性**
    - **Validates: Requirements 1.4**


- [x] 6. 数据库迁移





  - [x] 6.1 创建数据库迁移脚本

    - 添加 original_amount、actual_amount、random_cents 字段到 payments 表
    - _Requirements: 1.2_


- [x] 7. 前端防重复点击





  - [x] 7.1 修改小程序订单详情页 (packageOrder/pages/detail/index.js)

    - 添加 paying 状态变量
    - 支付按钮点击时设置 paying = true 并显示"支付中..."
    - 支付完成/失败时恢复 paying = false
    - 禁用期间点击显示 toast "正在处理中，请稍候"
    - _Requirements: 4.1, 4.2, 4.3_

  - [x] 7.2 修改小程序订单详情页模板 (packageOrder/pages/detail/index.wxml)

    - 支付按钮添加 disabled="{{paying}}" 属性
    - 按钮文字根据 paying 状态显示"支付中..."或"立即支付"
    - _Requirements: 4.1_

- [x] 8. Final Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.
