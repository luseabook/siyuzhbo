# Implementation Plan

## 1. 数据库迁移和模型定义

- [x] 1.1 创建商品分佣策略数据库迁移文件
  - 创建 `product_commission_policy` 表
  - 添加索引和外键约束
  - 设置默认值确保向后兼容
  - _Requirements: 2.1, 6.2_
  - **已完成**: `database/migrations/046_add_product_commission_policy.sql` 和 `tenant-backend/migrations/041_product_commission_policy.sql`

- [x] 1.2 定义商品分佣策略Go模型
  - 在 `tenant-backend/api/models/product.go` 添加 `ProductCommissionPolicy` 结构体
  - 添加请求和响应模型
  - _Requirements: 2.1, 2.2, 2.3_
  - **已完成**: 模型已定义在 `tenant-backend/api/models/product.go`

- [x] 1.3 更新会员筛选模型支持会员ID搜索
  - 在 `MemberFilter` 添加 `MemberID` 字段
  - _Requirements: 3.1, 3.2_
  - **已完成**: `MemberFilter` 已包含 `MemberID` 字段

## 2. 商品复制功能实现

- [x] 2.1 实现商品复制Repository方法
  - 在 `tenant-backend/internal/tenant/repository/product_repository.go` 添加 `CopyProduct` 方法
  - 复制商品基本信息、SKU、分佣策略
  - 生成新的SKU编码
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_
  - **已完成**: `CopyProduct` 方法已实现

- [x] 2.2 实现商品复制Service方法
  - 在 `tenant-backend/internal/tenant/service/product_service.go` 添加 `CopyProduct` 方法
  - 处理名称后缀、销量重置、状态设置
  - _Requirements: 1.1, 1.4, 1.5_
  - **已完成**: Service层方法已实现

- [x] 2.3 实现商品复制Handler
  - 在 `tenant-backend/internal/tenant/handler/product_handler.go` 添加 `CopyProduct` 处理函数
  - 注册路由 `POST /products/:id/copy`
  - _Requirements: 1.1_
  - **已完成**: Handler和路由已注册

- [ ]* 2.4 编写商品复制属性测试
  - **Property 1: 商品复制保持数据完整性**
  - **Property 2: 商品复制名称后缀**
  - **Property 3: SKU编码唯一性**
  - **Validates: Requirements 1.1, 1.2, 1.3, 6.3**

- [x] 2.5 前端商品列表添加复制按钮
  - 修改 `frontend/tenant-web/src/views/product/list.vue`
  - 添加复制按钮和确认弹窗
  - _Requirements: 1.1_
  - **已完成**: 复制按钮和功能已实现

- [x] 2.6 前端添加商品复制API函数
  - 在 `frontend/tenant-web/src/api/product.ts` 添加 `copyProduct` 函数
  - _Requirements: 1.1_
  - **已完成**: API函数已添加

## 3. 商品独立分佣策略实现

- [x] 3.1 实现分佣策略Repository方法
  - 在 `tenant-backend/internal/tenant/repository/` 创建 `product_commission_repository.go`
  - 实现 `GetProductCommission`、`SaveProductCommission` 方法
  - _Requirements: 2.1, 2.2, 2.5_
  - **已完成**: Repository已实现

- [x] 3.2 实现分佣策略Service方法
  - 在 `tenant-backend/internal/tenant/service/` 创建 `commission_service.go`
  - 实现获取和更新分佣策略逻辑
  - 实现分佣计算优先级逻辑
  - _Requirements: 2.4, 6.1_
  - **已完成**: Service层已实现

- [x] 3.3 实现分佣策略Handler
  - 添加 `GET /products/:id/commission` 获取分佣策略
  - 添加 `PUT /products/:id/commission` 更新分佣策略
  - _Requirements: 2.1, 2.2, 2.3_
  - **已完成**: Handler和路由已注册

- [ ]* 3.4 编写分佣策略属性测试
  - **Property 4: 分佣比例范围验证**
  - **Property 5: 分佣策略优先级**
  - **Validates: Requirements 2.3, 2.4, 6.1**

- [x] 3.5 前端商品表单添加分佣设置Tab
  - 修改 `frontend/tenant-web/src/components/product/ProductForm.vue`
  - 添加「分佣设置」Tab页
  - 实现启用开关和比例输入
  - _Requirements: 2.1, 2.2, 2.3, 2.5_
  - **已完成**: 分佣设置Tab已添加

- [x] 3.6 前端添加分佣策略API函数
  - 在 `frontend/tenant-web/src/api/product.ts` 添加分佣相关API
  - _Requirements: 2.1_
  - **已完成**: `getProductCommission` 和 `updateProductCommission` 已添加

## 4. Checkpoint - 确保商品功能测试通过
- [x] 4. Ensure all tests pass, ask the user if questions arise.

## 5. 会员ID搜索实现

- [x] 5.1 后端会员Repository支持ID搜索
  - 修改 `tenant-backend/internal/tenant/repository/member_repository.go`
  - 在 `List` 方法中添加 `member_id` 精确筛选条件（当前只支持keyword模糊搜索）
  - _Requirements: 3.2, 3.3_
  - **已完成**: 在List方法中添加了member_id精确匹配条件

- [x] 5.2 后端会员Handler支持member_id参数
  - 修改 `tenant-backend/internal/tenant/handler/member_handler.go`
  - 在 `List` 方法中解析 `member_id` 查询参数
  - _Requirements: 3.2_
  - **已完成**: Handler已支持member_id查询参数

- [ ]* 5.3 编写会员ID搜索属性测试
  - **Property 6: 会员ID搜索精确匹配**
  - **Validates: Requirements 3.2**

- [x] 5.4 前端会员列表添加ID搜索
  - 修改 `frontend/tenant-web/src/views/user/member.vue`
  - 添加会员ID独立搜索输入框（与keyword分开）
  - 更新搜索逻辑
  - _Requirements: 3.1, 3.2_
  - **已完成**: 添加了会员ID精确搜索输入框

- [x] 5.5 前端会员API添加member_id参数
  - 修改 `frontend/tenant-web/src/api/member.ts` 的 `MemberFilter` 类型
  - 添加 `member_id?: string` 字段
  - _Requirements: 3.2_
  - **已完成**: MemberFilter类型已添加member_id字段

## 6. 会员导入导出实现

- [x] 6.1 实现会员导出Handler
  - 添加 `GET /members/export` 接口
  - 支持筛选条件导出
  - 返回Excel格式数据
  - _Requirements: 4.1, 4.2_
  - **已完成**: Export Handler已实现，支持筛选条件导出，路由已注册

- [x] 6.2 实现会员导入预览Handler
  - 添加 `POST /members/import/preview` 接口
  - 校验数据有效性，返回预览结果
  - 拒绝余额和积分修改
  - _Requirements: 4.3, 4.4, 4.6_
  - **已完成**: ImportPreview Handler和Service已实现，路由已注册

- [x] 6.3 实现会员导入确认Handler
  - 添加 `POST /members/import/confirm` 接口
  - 批量更新会员等级
  - _Requirements: 4.5_
  - **已完成**: ImportConfirm Handler和Service已实现，路由已注册

- [ ]* 6.4 编写会员导入导出属性测试
  - **Property 7: 会员导出字段完整性**
  - **Property 8: 会员导入安全限制**
  - **Property 9: 会员导入字段隔离**
  - **Validates: Requirements 4.2, 4.6, 6.4**

- [x] 6.5 前端会员列表添加导出按钮
  - 修改 `frontend/tenant-web/src/views/user/member.vue`
  - 添加导出按钮
  - _Requirements: 4.1_
  - **已完成**: 导出按钮已添加

- [x] 6.6 创建会员导出弹窗组件
  - 创建 `frontend/tenant-web/src/components/user/MemberExport.vue`
  - 支持筛选条件和字段选择
  - _Requirements: 4.1, 4.2_
  - **已完成**: MemberExport组件已创建

- [x] 6.7 修改会员导入组件支持等级更新
  - 修改 `frontend/tenant-web/src/components/user/MemberImport.vue`
  - 添加预览和确认流程
  - 显示安全限制提示
  - _Requirements: 4.3, 4.4, 4.5, 4.6_
  - **已完成**: MemberImport组件已支持两种模式（新增会员/更新等级）

- [x] 6.8 前端添加会员导入导出API函数
  - 在 `frontend/tenant-web/src/api/member.ts` 添加导出和导入相关API
  - _Requirements: 4.1, 4.3, 4.5_
  - **已完成**: exportMembers, importMembersPreview, importMembersConfirm API已添加

## 7. Checkpoint - 确保会员功能测试通过
- [x] 7. Ensure all tests pass, ask the user if questions arise.

## 8. 订单导出增加分佣信息

- [x] 8.1 前端订单导出组件添加分佣字段
  - 修改 `frontend/tenant-web/src/components/order/OrderExport.vue`
  - 添加分佣相关导出字段选项
  - _Requirements: 5.1, 5.2, 5.3_
  - **已完成**: 添加了分佣类型、一级/二级分佣比例、一级/二级分佣金额字段选项

- [x] 8.2 后端订单导出增加分佣信息
  - 修改 `tenant-backend/api/models/order.go` 添加分佣字段到导出模型
  - 修改订单导出逻辑查询商品分佣策略并计算分佣金额
  - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_
  - **已完成**: OrderExportRow模型已包含分佣字段，ExportOrders方法已实现分佣计算逻辑，Export Handler已更新使用ExportOrders

- [ ]* 8.3 编写订单导出分佣信息属性测试
  - **Property 10: 订单导出分佣信息完整性**
  - **Validates: Requirements 5.1, 5.2, 5.3**

## 9. Final Checkpoint - 确保所有测试通过
- [x] 9. Ensure all tests pass, ask the user if questions arise.
  - **已完成**: Go后端测试全部通过





