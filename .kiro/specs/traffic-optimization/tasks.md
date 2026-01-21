# Implementation Plan

## Phase 1: 数据库和基础设施

- [x] 1. 数据库迁移






  - [x] 1.1 创建数据库迁移脚本 `012_traffic_optimization.sql`

    - 扩展 room_live_push_data 表新增流量字段
    - 创建 traffic_daily_summary 表
    - 创建 traffic_alert_rules 表
    - 创建 traffic_alerts 表
    - _Requirements: 1.3, 2.2, 3.4_

## Phase 2: 阿里云 API 客户端层


- [x] 2. 实现阿里云流量 API 客户端 V2




  - [x] 2.1 创建 `admin-backend/pkg/aliyun/live_traffic_v2.go`


    - 实现 LiveTrafficClientV2 结构体
    - 实现 GetPushTrafficData 方法（调用 DescribeLiveDomainPushTrafficData）
    - 实现 GetStreamMetricData 方法（调用 DescribeLiveUserStreamMetricData）
    - 实现 GetRealTimeTrafficData 方法（调用 DescribeLiveDomainRealTimeTrafficData）
    - 实现 GetUsageDataByRegion 和 GetUsageDataByProtocol 方法
    - _Requirements: 1.2, 2.1, 3.1, 4.1, 4.2_

  - [x] 2.2 编写属性测试：时间范围查询正确性

    - **Property 2: 时间范围查询正确性**
    - **Validates: Requirements 1.4, 4.3**

  - [x] 2.3 编写属性测试：历史数据查询范围限制

    - **Property 7: 历史数据查询范围限制**
    - **Validates: Requirements 6.3**

## Phase 3: 数据访问层


- [x] 3. 实现流量数据仓库




  - [x] 3.1 创建 `admin-backend/internal/admin/repository/traffic_repository_v2.go`


    - 实现 UpdatePushLogTraffic 方法
    - 实现 GetPendingSyncPushLogs 方法
    - 实现 SaveDailyTrafficSummary 方法
    - 实现 GetTrafficDashboard 方法
    - 实现 GetTrafficTrend 方法
    - 实现 GetTenantTrafficRanking 方法
    - _Requirements: 1.3, 1.4, 7.2, 7.4_
  - [x] 3.2 编写属性测试：流量数据完整性


    - **Property 1: 流量数据完整性**
    - **Validates: Requirements 1.3, 2.2**
  - [x] 3.3 编写属性测试：同步状态一致性


    - **Property 10: 同步状态一致性**
    - **Validates: Requirements 5.3, 5.4, 9.3, 9.4**


- [x] 4. 实现告警规则仓库





  - [x] 4.1 创建 `admin-backend/internal/admin/repository/traffic_alert_repository.go`

    - 实现 CreateAlertRule 方法
    - 实现 UpdateAlertRule 方法
    - 实现 DeleteAlertRule 方法
    - 实现 GetAlertRules 方法
    - 实现 CreateAlert 方法
    - _Requirements: 8.1, 8.2, 8.3_

  - [x] 4.2 编写属性测试：告警规则 CRUD 一致性

    - **Property 11: 告警规则 CRUD 一致性**
    - **Validates: Requirements 8.2, 8.3**

## Phase 4: 服务层


- [x] 5. 实现流量同步服务 V2





  - [x] 5.1 创建 `admin-backend/internal/admin/service/traffic_sync_service_v2.go`

    - 实现 QPS 限流器（UsageData 10 QPS, PushTraffic 100 QPS）
    - 实现 SyncPushLogTraffic 方法
    - 实现 SyncPendingPushLogs 方法
    - 实现 SyncDailyTrafficSummary 方法
    - 实现指数退避重试机制
    - _Requirements: 6.1, 6.2, 6.3, 6.4_

  - [x] 5.2 编写属性测试：QPS 限流正确性

    - **Property 5: QPS 限流正确性**
    - **Validates: Requirements 6.1**

  - [x] 5.3 编写属性测试：重试机制正确性

    - **Property 6: 重试机制正确性**
    - **Validates: Requirements 6.2**


- [x] 6. 实现告警服务





  - [x] 6.1 创建 `admin-backend/internal/admin/service/traffic_alert_service.go`

    - 实现 CheckAndTriggerAlerts 方法
    - 实现 CreateAlertRule 方法
    - 实现 UpdateAlertRule 方法
    - 实现 GetAlertRules 方法
    - _Requirements: 3.2, 3.4, 8.2, 8.3_

  - [x] 6.2 编写属性测试：告警阈值触发正确性

    - **Property 4: 告警阈值触发正确性**
    - **Validates: Requirements 3.2, 3.4**

- [x] 7. Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.

## Phase 5: API 处理层


- [x] 8. 实现管理端流量 API




  - [x] 8.1 创建 `admin-backend/internal/admin/handler/traffic_handler.go`


    - 实现 GetDashboard 接口
    - 实现 GetTrend 接口
    - 实现 GetDistribution 接口
    - 实现 GetTenantRanking 接口
    - 实现告警规则 CRUD 接口
    - 实现 ManualSync 接口
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 8.1, 8.2, 8.3_
  - [x] 8.2 编写属性测试：流量占比计算正确性


    - **Property 3: 流量占比计算正确性**
    - **Validates: Requirements 2.4, 4.1, 4.2, 7.3**
  - [x] 8.3 编写属性测试：趋势数据粒度正确性

    - **Property 8: 趋势数据粒度正确性**
    - **Validates: Requirements 7.2**
  - [x] 8.4 编写属性测试：租户排行排序正确性

    - **Property 9: 租户排行排序正确性**
    - **Validates: Requirements 7.4**

- [x] 9. 注册管理端路由






  - [x] 9.1 更新 `admin-backend/internal/admin/router/router.go`

    - 注册流量统计相关路由
    - 注册告警配置相关路由
    - _Requirements: 7.1, 8.1_

## Phase 6: 租户端后端优化

- [x] 10. 扩展租户端推流日志 API






  - [x] 10.1 更新 `tenant-backend/internal/tenant/service/live_push_data_service.go`

    - 在推流日志查询中返回流量字段
    - 在推流日志详情中返回分协议流量
    - _Requirements: 5.1, 5.2, 5.3, 5.4_

  - [x] 10.2 编写属性测试：推流日志流量字段完整性

    - **Property 12: 推流日志流量字段完整性**
    - **Validates: Requirements 5.1, 9.1**

- [x] 11. Checkpoint - 确保所有后端测试通过





  - Ensure all tests pass, ask the user if questions arise.

## Phase 7: 管理端前端

- [x] 12. 实现流量统计 API 模块






  - [x] 12.1 创建 `frontend/admin-web/src/api/traffic.ts`

    - 实现 getTrafficDashboard API
    - 实现 getTrafficTrend API
    - 实现 getTrafficDistribution API
    - 实现 getTenantRanking API
    - 实现告警规则 CRUD API
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 8.1_


- [x] 13. 实现流量仪表盘页面





  - [x] 13.1 创建 `frontend/admin-web/src/views/traffic/TrafficDashboard.vue`

    - 实现流量概览卡片组件
    - 实现流量趋势图组件（使用 ECharts）
    - 实现流量分布饼图组件
    - 实现租户排行列表组件
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5_


- [x] 14. 实现告警配置页面





  - [x] 14.1 创建 `frontend/admin-web/src/views/traffic/TrafficAlertConfig.vue`

    - 实现告警规则列表
    - 实现创建/编辑告警规则弹窗
    - 实现删除确认
    - _Requirements: 8.1, 8.2, 8.3, 8.4_

- [x] 15. 注册管理端路由






  - [x] 15.1 更新 `frontend/admin-web/src/router/index.ts`

    - 添加流量统计页面路由
    - 添加告警配置页面路由
    - _Requirements: 7.1, 8.1_

## Phase 8: 租户端前端优化

- [x] 16. 优化推流日志列表页面






  - [x] 16.1 更新 `frontend/tenant-web/src/views/live/PushLogList.vue`

    - 新增推流流量列
    - 新增播放流量列
    - 新增同步状态列（带状态标签）
    - _Requirements: 9.1, 9.3, 9.4_

- [x] 17. 优化推流日志详情页面





  - [x] 17.1 创建 `frontend/tenant-web/src/components/TrafficDetailCard.vue`


    - 实现流量详情卡片
    - 实现分协议流量饼图
    - 实现同步状态展示
    - _Requirements: 9.2, 9.3, 9.4_
  - [x] 17.2 更新 `frontend/tenant-web/src/views/live/PushLogDetail.vue`


    - 集成 TrafficDetailCard 组件
    - _Requirements: 9.2_

## Phase 9: 集成和测试


- [x] 18. 集成后台同步任务





  - [x] 18.1 更新 `admin-backend/cmd/server/main.go`

    - 初始化 TrafficSyncServiceV2
    - 启动定时同步任务
    - 启动实时监控任务
    - _Requirements: 1.2, 3.1, 6.4_

- [x] 19. Final Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.
