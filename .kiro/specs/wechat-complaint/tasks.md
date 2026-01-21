# Implementation Plan

## Phase 1: 后端基础设施

- [x] 1. 数据库迁移和模型定义






  - [x] 1.1 创建数据库迁移文件

    - 创建 `complaints` 投诉主表
    - 创建 `complaint_orders` 关联订单表
    - 创建 `complaint_media` 投诉图片表
    - 创建 `complaint_operation_logs` 操作日志表
    - 创建 `complaint_quick_replies` 快捷回复模板表
    - 创建必要的索引
    - _Requirements: 13.1, 13.2, 13.3_


  - [x] 1.2 Write property test for data model validation

    - **Property 5: Statistics Count Consistency**
    - **Validates: Requirements 6.1, 6.2**


- [x] 2. 汇付客诉API客户端


  - [x] 2.1 实现 HuifuComplaintClient 基础结构


    - 创建 `pkg/payment/huifu_complaint.go`
    - 定义请求和响应结构体
    - 实现通用请求方法 `doComplaintRequest`
    - _Requirements: 1.1, 2.1, 3.1, 4.1, 5.1_


  - [x] 2.2 实现查询投诉列表接口
    - 实现 `QueryComplaintList` 方法
    - 支持日期范围、分页、投诉单号查询
    - _Requirements: 1.1, 1.2, 1.6_

  - [x] 2.3 实现查询协商历史接口
    - 实现 `QueryNegotiationHistory` 方法
    - _Requirements: 3.1, 3.2, 3.3_

  - [x] 2.4 实现回复投诉接口
    - 实现 `ResponseToComplaint` 方法
    - 验证回复内容长度（200字以内）
    - _Requirements: 4.1, 4.2, 4.3_

  - [x] 2.5 实现标记完成接口
    - 实现 `CompleteComplaint` 方法
    - _Requirements: 5.1, 5.2_

  - [x] 2.6 实现图片下载接口
    - 实现 `DownloadImage` 方法
    - _Requirements: 2.2, 2.3_

  - [x] 2.7 Write property test for response content validation



    - **Property 3: Response Content Length Validation**
    - **Validates: Requirements 4.2**

- [x] 3. Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.

## Phase 2: 后端核心服务


- [x] 4. 投诉数据仓库层




  - [x] 4.1 实现 ComplaintRepository 基础CRUD


    - 创建 `internal/tenant/repository/complaint_repository.go`
    - 实现 Create, Update, GetByID, GetByComplaintID 方法
    - _Requirements: 1.1, 2.1_

  - [x] 4.2 实现投诉列表查询

    - 实现 List 方法，支持分页和筛选
    - 支持日期范围、状态、操作员筛选
    - 支持投诉单号和订单号搜索
    - _Requirements: 1.1, 1.2, 1.3, 1.6_

  - [x] 4.3 实现统计数据查询

    - 实现 GetStatistics 方法
    - 计算各状态数量、SLA相关指标
    - _Requirements: 6.1, 6.2, 6.4, 6.5_

  - [x] 4.4 实现操作日志相关方法

    - 实现 CreateOperationLog, GetOperationLogs 方法
    - _Requirements: 13.2, 13.3, 13.4_

  - [x] 4.5 Write property test for filter correctness


    - **Property 1: Date Range Filter Correctness**
    - **Property 2: Status Filter Correctness**
    - **Validates: Requirements 1.1, 1.2, 1.3**

- [x] 5. 投诉核心服务层





  - [x] 5.1 实现 ComplaintService 基础结构


    - 创建 `internal/tenant/service/complaint_service.go`
    - 注入依赖（Repository, HuifuClient, RefundService等）
    - _Requirements: 1.1_


  - [x] 5.2 实现投诉同步功能
    - 实现 `SyncComplaints` 方法
    - 从汇付API拉取投诉数据并保存到本地
    - 检测新投诉并触发通知
    - _Requirements: 7.1_


  - [x] 5.3 实现投诉列表和详情查询
    - 实现 `GetComplaintList` 方法
    - 实现 `GetComplaintDetail` 方法
    - 实现 `GetNegotiationHistory` 方法

    - _Requirements: 1.1, 1.4, 2.1, 2.4, 2.5, 3.1_

  - [x] 5.4 实现投诉回复功能
    - 实现 `ResponseToComplaint` 方法
    - 调用汇付API并记录操作日志

    - 更新首次响应时间
    - _Requirements: 4.1, 4.4, 13.2_

  - [x] 5.5 实现标记完成功能
    - 实现 `CompleteComplaint` 方法

    - 调用汇付API并更新状态
    - 记录操作日志
    - _Requirements: 5.1, 5.2, 5.3, 13.3_

  - [x] 5.6 实现投诉分配功能
    - 实现 `AssignComplaint` 方法
    - 实现自动分配逻辑（负载均衡）
    - _Requirements: 8.1, 8.2, 8.3, 8.4_

  - [x] 5.7 Write property test for SLA breach detection


    - **Property 4: SLA Breach Detection**
    - **Validates: Requirements 9.2**

  - [x] 5.8 Write property test for workload assignment



    - **Property 8: Workload-Based Assignment**
    - **Property 9: Round-Robin Distribution**
    - **Validates: Requirements 8.1, 8.2**

- [x] 6. Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.

## Phase 3: 后端高级功能


- [x] 7. 批量操作和导出功能




  - [x] 7.1 实现批量回复功能


    - 实现 `BatchResponse` 方法
    - 限制最大50条
    - 返回成功/失败详情
    - _Requirements: 10.1, 10.2, 10.4, 10.5_

  - [x] 7.2 实现批量完成功能

    - 实现 `BatchComplete` 方法
    - _Requirements: 10.3_

  - [x] 7.3 实现数据导出功能


    - 实现 `ExportComplaints` 方法
    - 生成Excel文件
    - 支持大数据量异步导出
    - _Requirements: 11.1, 11.2, 11.3, 11.4_

  - [x] 7.4 Write property test for batch operations


    - **Property 6: Batch Operation Limit**
    - **Property 7: Batch Result Consistency**
    - **Validates: Requirements 10.4, 10.5**

  - [x] 7.5 Write property test for export completeness


    - **Property 14: Export Data Completeness**
    - **Validates: Requirements 11.2**

- [x] 8. 订单联动退款功能





  - [x] 8.1 实现退款发起功能


    - 实现 `InitiateRefund` 方法
    - 调用现有退款服务
    - 自动生成回复消息
    - _Requirements: 12.1, 12.2, 12.3, 12.4_


  - [x] 8.2 Write property test for refund button state

    - **Property 12: Refund Button State**
    - **Validates: Requirements 12.5**


- [x] 9. 通知服务




  - [x] 9.1 实现通知服务基础结构


    - 创建 `internal/tenant/service/complaint_notification_service.go`
    - _Requirements: 7.1_

  - [x] 9.2 实现新投诉通知

    - 实现 `NotifyNewComplaint` 方法
    - _Requirements: 7.1, 7.4_

  - [x] 9.3 实现SLA预警和超时通知

    - 实现 `NotifySLAWarning` 方法
    - 实现 `NotifySLABreach` 方法
    - _Requirements: 7.2, 7.3_

  - [x] 9.4 实现未读数量统计

    - 实现 `GetUnreadCount` 方法
    - 实现 `MarkAsRead` 方法
    - _Requirements: 7.4_

  - [x] 9.5 Write property test for notification triggers


    - **Property 15: Notification Trigger on New Complaint**
    - **Property 16: SLA Warning Trigger**
    - **Validates: Requirements 7.1, 7.2**


- [x] 10. Checkpoint - 确保所有测试通过




  - Ensure all tests pass, ask the user if questions arise.

## Phase 4: 后端API层


- [x] 11. HTTP Handler实现




  - [x] 11.1 创建 ComplaintHandler 基础结构


    - 创建 `internal/tenant/handler/complaint_handler.go`
    - 注入 ComplaintService
    - _Requirements: 1.1_

  - [x] 11.2 实现投诉列表API

    - GET `/operator/complaints`
    - 支持分页、筛选、搜索参数
    - _Requirements: 1.1, 1.2, 1.3, 1.6_

  - [x] 11.3 实现投诉详情API

    - GET `/operator/complaints/:id`
    - GET `/operator/complaints/:id/history`
    - _Requirements: 2.1, 3.1_

  - [x] 11.4 实现投诉处理API

    - POST `/operator/complaints/:id/response`
    - POST `/operator/complaints/:id/complete`
    - POST `/operator/complaints/:id/assign`
    - _Requirements: 4.1, 5.1, 8.4_

  - [x] 11.5 实现批量操作API

    - POST `/operator/complaints/batch/response`
    - POST `/operator/complaints/batch/complete`
    - _Requirements: 10.2, 10.3_

  - [x] 11.6 实现统计和导出API

    - GET `/operator/complaints/statistics`
    - POST `/operator/complaints/export`
    - _Requirements: 6.1, 11.1_

  - [x] 11.7 实现退款和图片API

    - POST `/operator/complaints/:id/refund`
    - GET `/operator/complaints/image`
    - _Requirements: 12.2, 2.3_

  - [x] 11.8 Write property test for operation logging


    - **Property 11: Operation Log Creation**
    - **Validates: Requirements 13.2, 13.3**

- [x] 12. 路由注册






  - [x] 12.1 注册投诉管理路由

    - 在 `internal/tenant/router/router.go` 中添加路由
    - 配置权限中间件
    - _Requirements: 1.1_


- [x] 13. 定时任务配置





  - [x] 13.1 配置投诉同步定时任务

    - 每5分钟同步一次投诉数据
    - 检测SLA预警和超时
    - _Requirements: 7.1, 7.2, 7.3, 9.2_

- [x] 14. Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.

## Phase 5: 前端基础设施


- [x] 15. 前端API模块





  - [x] 15.1 创建投诉API模块

    - 创建 `src/api/complaint.ts`
    - 定义所有API接口函数
    - 定义TypeScript类型
    - _Requirements: 1.1, 2.1, 3.1, 4.1, 5.1_

- [x] 16. 前端状态管理






  - [x] 16.1 创建投诉Store

    - 创建 `src/store/complaint.ts`
    - 实现状态和actions
    - _Requirements: 1.1, 6.1_


- [x] 17. 前端路由配置





  - [x] 17.1 配置投诉管理路由

    - 在 `src/router/index.ts` 中添加路由
    - _Requirements: 14.1, 15.1, 16.1_


- [x] 18. 菜单配置





  - [x] 18.1 添加客诉管理菜单

    - 在菜单配置中添加"客诉管理"一级菜单
    - 添加"投诉列表"和"客诉统计"子菜单
    - 配置菜单图标和角标
    - _Requirements: 14.1_

## Phase 6: 前端页面组件

- [-] 19. 投诉列表页



  - [x] 19.1 创建投诉列表页面


    - 创建 `src/views/complaint/index.vue`
    - 实现数据表格展示
    - 实现状态标签和紧急度指示
    - _Requirements: 14.1, 14.2, 14.3, 14.4_

  - [ ] 19.2 实现筛选功能
    - 创建 `src/components/complaint/ComplaintFilter.vue`
    - 实现日期范围、状态、操作员筛选
    - 实现搜索功能
    - _Requirements: 1.2, 1.3, 1.6, 14.5_

  - [ ] 19.3 实现批量操作功能
    - 实现多选和批量操作按钮
    - 实现批量回复对话框
    - 实现批量完成确认
    - _Requirements: 10.1, 10.2, 10.3_

  - [ ] 19.4 实现导出功能
    - 实现导出按钮和进度提示
    - _Requirements: 11.1_

- [x] 20. 投诉详情页



  - [x] 20.1 创建投诉详情页面



    - 创建 `src/views/complaint/detail.vue`
    - 实现分栏布局
    - _Requirements: 15.1, 15.2_

  - [x] 20.2 实现投诉信息展示


    - 创建 `src/components/complaint/ComplaintDetail.vue`
    - 展示投诉内容、用户信息、SLA倒计时
    - _Requirements: 2.1, 2.5, 15.1_


  - [x] 20.3 实现图片查看器

    - 创建 `src/components/complaint/ImageViewer.vue`
    - 实现缩略图和灯箱效果
    - _Requirements: 2.2, 2.3, 15.3_


  - [x] 20.4 实现协商历史组件

    - 创建 `src/components/complaint/NegotiationHistory.vue`
    - 实现时间线展示

    - _Requirements: 3.1, 3.2, 3.3, 15.2_

  - [x] 20.5 实现回复表单组件

    - 创建 `src/components/complaint/ResponseForm.vue`

    - 实现字数统计和快捷回复
    - _Requirements: 4.1, 4.2, 4.6, 15.4_

  - [x] 20.6 实现订单退款卡片

    - 创建 `src/components/complaint/OrderRefundCard.vue`
    - 实现退款按钮和状态展示
    - _Requirements: 12.1, 12.5, 15.5_


- [x] 21. 统计仪表盘页




  - [x] 21.1 创建统计仪表盘页面


    - 创建 `src/views/complaint/dashboard.vue`
    - _Requirements: 16.1_

  - [x] 21.2 实现统计卡片组件


    - 创建 `src/components/complaint/StatisticsCard.vue`
    - 展示各状态数量和SLA指标
    - _Requirements: 6.1, 6.3, 16.1, 16.4_

  - [x] 21.3 实现趋势图表组件


    - 创建 `src/components/complaint/TrendChart.vue`
    - 使用ECharts实现折线图
    - _Requirements: 6.5, 16.2_

  - [x] 21.4 实现类型分布图表


    - 实现饼图展示投诉类型分布
    - _Requirements: 16.3_

- [x] 22. 通知组件





  - [x] 22.1 实现顶部通知图标


    - 在导航栏添加通知图标和角标
    - _Requirements: 7.4_

  - [x] 22.2 实现通知面板

    - 创建通知下拉面板
    - 展示新投诉、预警、超时通知
    - _Requirements: 7.1, 7.2, 7.3_


- [x] 23. Checkpoint - 确保所有测试通过




  - Ensure all tests pass, ask the user if questions arise.

## Phase 7: 前端属性测试


- [x] 24. 前端属性测试




  - [x] 24.1 Write property test for negotiation history order


    - **Property 13: Negotiation History Chronological Order**
    - **Validates: Requirements 3.1**

  - [x] 24.2 Write property test for urgency sorting


    - **Property 10: Urgency Sort Order**
    - **Validates: Requirements 9.5**

## Phase 8: 集成和完善


- [-] 25. 集成测试


  - [x] 25.1 后端API集成测试


    - 测试完整的投诉处理流程
    - 测试批量操作
    - 测试导出功能
    - _Requirements: 1.1, 4.1, 5.1, 10.2, 11.1_

  - [ ] 25.2 前后端联调测试
    - 测试所有页面功能
    - 测试通知功能
    - _Requirements: 14.1, 15.1, 16.1_

- [x] 26. Final Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.
