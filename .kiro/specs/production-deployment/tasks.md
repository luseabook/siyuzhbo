# Implementation Plan

## Phase 1: 容器化与基础设施

- [x] 1. 创建Docker构建配置






  - [x] 1.1 创建admin-backend的多阶段Dockerfile

    - 使用golang:1.21-alpine作为构建镜像
    - 使用alpine:3.19作为运行镜像
    - 确保最终镜像小于50MB
    - _Requirements: 1.1_
  - [x] 1.2 创建tenant-backend的多阶段Dockerfile


    - 复用相同的构建模式
    - 配置健康检查端点
    - _Requirements: 1.2_
  - [x] 1.3 实现优雅关闭功能


    - 创建pkg/server/graceful.go
    - 实现SIGTERM信号处理
    - 30秒超时关闭
    - _Requirements: 1.4_
  - [x] 1.4 编写属性测试：优雅关闭完成


    - **Property 24: Graceful Shutdown Completion**
    - **Validates: Requirements 1.4**
  - [x] 1.5 实现健康检查端点


    - 创建/health和/ready端点
    - 检查数据库和Redis连接
    - 响应时间小于5秒
    - _Requirements: 1.5_
  - [x] 1.6 编写属性测试：健康检查响应时间


    - **Property 2: Health Check Response Time**
    - **Validates: Requirements 1.5**

- [x] 2. Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.


- [x] 3. 创建Nginx反向代理配置


  - [x] 3.1 创建生产环境Nginx配置文件







    - 配置/admin路径服务静态文件
    - 配置/api/v1/admin代理到admin-backend
    - 配置/api/v1/operator代理到tenant-backend
    - _Requirements: 2.1, 2.2, 2.3_


  - [x] 3.2 配置WebSocket代理




    - 配置/ws路径的WebSocket升级
    - 设置正确的Upgrade和Connection头

    - _Requirements: 2.4_

  - [x] 3.3 配置缓存和代理头




    - 静态资源设置1年缓存
    - 转发X-Real-IP和X-Forwarded-For
    - _Requirements: 2.5, 2.6_

  - [x] 3.4 编写属性测试：Nginx路由正确性







    - **Property 3: Nginx Routing Correctness**
    - **Validates: Requirements 2.1, 2.2, 2.3**

- [x] P1. Phase 1 完成 - 开始 Phase 2





  - 容器化与Nginx配置完成，准备进入Kubernetes部署配置

## Phase 2: Kubernetes部署配置


- [x] 4. 创建Kubernetes部署清单





  - [x] 4.1 创建命名空间和基础配置






    - 创建live-commerce命名空间
    - 创建ConfigMap和Secret模板
    - _Requirements: 3.1_
  - [x] 4.2 创建admin-backend Deployment







    - 配置最小2副本
    - 配置资源限制(CPU: 500m-2000m, Mem: 256Mi-1Gi)
    - 配置健康检查探针
    - _Requirements: 3.1, 3.3_

  - [x] 4.3 创建tenant-backend Deployment






    - 配置最小2副本
    - 配置资源限制
    - 配置健康检查探针
    - _Requirements: 3.2, 3.3_

  - [x] 4.4 创建Service和Ingress






    - 创建ClusterIP类型Service
    - 配置Ingress TLS终止
    - _Requirements: 3.5, 3.6_
  - [x] 4.5 创建HPA自动扩缩容配置







    - CPU阈值70%触发扩容
    - 最小2副本，最大10副本
    - _Requirements: 3.4, 15.1, 15.2, 15.4_

  - [x] 4.6 编写属性测试：数据库连接池边界






    - **Property 5: Database Connection Pool Bounds**
    - **Validates: Requirements 4.1, 4.4**


- [x] 5. Checkpoint - 确保所有测试通过




  - Ensure all tests pass, ask the user if questions arise.

- [x] P2. Phase 2 完成 - 开始 Phase 3





  - Kubernetes部署配置完成，准备进入数据库与缓存高可用配置

## Phase 3: 数据库与缓存高可用

- [x] 6. 实现数据库高可用配置







  - [x] 6.1 创建高可用数据库客户端


    - 创建pkg/database/ha_postgres.go
    - 实现连接池配置(最大100连接)
    - 实现查询超时(30秒)
    - _Requirements: 4.1, 4.3, 4.4_
  - [x] 6.2 编写属性测试：查询超时强制执行


    - **Property 6: Query Timeout Enforcement**
    - **Validates: Requirements 4.3**
  - [x] 6.3 实现数据库迁移工具




    - 确保迁移幂等性
    - 支持回滚操作
    - _Requirements: 4.5_
  - [x] 6.4 编写属性测试：迁移幂等性


    - **Property 7: Migration Idempotency**
    - **Validates: Requirements 4.5**


- [x] 7. 实现Redis高可用配置







  - [x] 7.1 更新Redis客户端配置




    - 配置连接池(最大50连接)
    - 配置Sentinel支持
    - _Requirements: 5.1, 5.2_


  - [x] 7.2 实现缓存降级逻辑



    - 缓存失败时回退到数据库

    - 不向用户暴露缓存错误
    - _Requirements: 5.3_
  - [x] 7.3 编写属性测试：缓存降级行为



    - **Property 8: Cache Fallback Behavior**


    - **Validates: Requirements 5.3**

- [x] 8. Checkpoint - 确保所有测试通过









  - Ensure all tests pass, ask the user if questions arise.




- [x] P3. Phase 3 完成 - 开始 Phase 4







  - 数据库与缓存高可用配置完成，准备进入监控告警系统

## Phase 4: 监控告警系统


- [x] 9. 配置Prometheus监控







  - [x] 9.1 增强应用指标暴露







    - 暴露HTTP请求延迟直方图
    - 暴露活跃连接数
    - 暴露数据库查询延迟
    - 暴露Go运行时指标
    - _Requirements: 6.1, 6.2, 6.3, 6.4_
  - [x] 9.2 编写属性测试：指标端点完整性







    - **Property 9: Metrics Endpoint Completeness**
    - **Validates: Requirements 6.1, 6.2, 6.3, 6.4**
  - [x] 9.3 创建Prometheus配置文件







    - 配置15秒抓取间隔
    - 配置15天数据保留
    - _Requirements: 6.5, 6.6_


- [x] 10. 创建Grafana监控面板






  - [x] 10.1 创建系统概览面板




    - 显示请求率、错误率、延迟
    - _Requirements: 7.1_

  - [x] 10.2 创建数据库监控面板


    - 显示连接池使用率和查询延迟
    - _Requirements: 7.2_
  - [x] 10.3 创建Redis监控面板



    - 显示命中率、内存使用、连接数
    - _Requirements: 7.3_
  - [x] 10.4 创建Kubernetes监控面板



    - 显示Pod状态、CPU、内存使用
    - _Requirements: 7.4_


- [x] 11. 配置AlertManager告警





  - [x] 11.1 创建告警规则配置


    - 错误率超过1%持续5分钟触发Critical
    - P99延迟超过2秒触发Warning
    - 数据库连接池超过80%触发Warning
    - Pod重启超过3次触发Critical
    - 磁盘使用超过85%触发Warning
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_
  - [x] 11.2 配置钉钉通知



    - 配置Webhook接收器
    - _Requirements: 8.6_


- [x] 12. Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.


- [x] P4. Phase 4 完成 - 开始 Phase 5




  - 监控告警系统配置完成，准备进入阿里云服务集成

## Phase 5: 阿里云服务集成

- [x] 13. 实现OSS存储集成





  - [x] 13.1 创建OSS客户端封装



    - 实现文件上传功能
    - 按租户ID和日期组织路径
    - _Requirements: 10.1, 10.2_
  - [x] 13.2 编写属性测试：OSS文件路径组织



    - **Property 10: OSS File Path Organization**
    - **Validates: Requirements 10.2**
  - [x] 13.3 实现签名URL生成



    - 生成1小时有效期的签名URL
    - _Requirements: 10.3_
  - [x] 13.4 编写属性测试：签名URL过期



    - **Property 11: Signed URL Expiry**
    - **Validates: Requirements 10.3**
  - [x] 13.5 实现文件上传验证



    - 图片类型和大小验证(10MB)
    - 视频类型和大小验证(500MB)
    - _Requirements: 10.4, 10.5_
  - [x] 13.6 编写属性测试：文件上传验证



    - **Property 12: File Upload Validation**
    - **Validates: Requirements 10.4, 10.5**

- [x] 14. 创建CDN配置文档





  - [x] 14.1 编写CDN配置指南



    - 前端资源1年TTL
    - API响应不缓存
    - 上传文件1天TTL
    - TLS 1.2+强制
    - _Requirements: 11.1, 11.2, 11.3, 11.5_


- [x] 15. Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.

- [x] P5. Phase 5 完成 - 开始 Phase 6

  - 阿里云服务集成完成，准备进入日志与安全配置

## Phase 6: 日志与安全

- [x] 16. 实现结构化日志





  - [x] 16.1 更新日志格式为JSON



    - 包含timestamp, level, message
    - 包含request_id, tenant_id, duration
    - _Requirements: 12.1, 12.2_
  - [x] 16.2 编写属性测试：结构化日志格式



    - **Property 13: Structured Log Format**
    - **Validates: Requirements 12.1, 12.2**

- [x] 17. 实现安全加固


  - [x] 17.1 增强JWT验证



    - 验证签名、过期时间、claims
    - _Requirements: 13.1_
  - [x] 17.2 编写属性测试：JWT令牌验证



    - **Property 14: JWT Token Validation**
    - **Validates: Requirements 13.1**
  - [x] 17.3 实现密码哈希



    - 使用bcrypt，cost factor 12
    - _Requirements: 13.3_
  - [x] 17.4 编写属性测试：密码哈希安全性



    - **Property 15: Password Hashing Security**
    - **Validates: Requirements 13.3**
  - [x] 17.5 实现速率限制



    - 每IP每秒100请求限制
    - _Requirements: 13.5_
  - [x] 17.6 编写属性测试：速率限制强制执行



    - **Property 16: Rate Limiting Enforcement**
    - **Validates: Requirements 13.5**

- [x] 18. Checkpoint - 确保所有测试通过



  - Ensure all tests pass, ask the user if questions arise.

- [x] P6. Phase 6 完成 - 开始 Phase 7


  - 日志与安全配置完成，准备进入阿里云直播服务集成

## Phase 7: 阿里云直播服务集成

- [x] 19. 实现推流URL生成


  - [x] 19.1 创建阿里云直播服务客户端



    - 创建pkg/aliyun/live.go
    - 实现MD5鉴权签名
    - _Requirements: 16.1, 16.2_
  - [x] 19.2 编写属性测试：推流URL签名正确性



    - **Property 17: Push URL Signing Correctness**
    - **Validates: Requirements 16.1, 16.2**
  - [x] 19.3 实现播放URL生成


    - 支持RTMP/FLV/HLS格式
    - _Requirements: 16.5_
  - [x] 19.4 编写属性测试：播放URL格式支持


    - **Property 18: Play URL Format Support**
    - **Validates: Requirements 16.5**

- [x] 20. 实现流状态回调处理


  - [x] 20.1 创建回调处理接口



    - 处理publish事件（开播）
    - 处理publish_done事件（停播）
    - 更新直播间状态
    - _Requirements: 16.3, 16.4_
  - [x] 20.2 编写属性测试：流回调处理



    - **Property 19: Stream Callback Processing**
    - **Validates: Requirements 16.3, 16.4**

- [x] 21. 实现直播流监控

  - [x] 21.1 创建流状态监控器


    - 创建pkg/live/monitor.go
    - 30秒检查间隔
    - 收集码率、帧率、观众数
    - _Requirements: 17.1, 17.4_
  - [x] 21.2 编写属性测试：流健康监控频率

    - **Property 27: Stream Health Monitoring Frequency**
    - **Validates: Requirements 17.1**
  - [x] 21.3 实现流告警逻辑

    - 码率过低告警
    - 断流告警(1分钟内)
    - _Requirements: 17.2, 17.3_

- [x] 22. Checkpoint - 确保所有测试通过

  - Ensure all tests pass, ask the user if questions arise.

- [x] P7. Phase 7 完成 - 开始 Phase 8

  - 阿里云直播服务集成完成，准备进入直播回放与流量计费

## Phase 8: 直播回放与流量计费

- [x] 23. 实现直播回放管理

  - [x] 23.1 创建回放处理服务

    - 直播结束5分钟内触发处理
    - 生成回放条目（URL、时长）
    - _Requirements: 18.1, 18.2_
  - [x] 23.2 编写属性测试：回放生成及时性

    - **Property 28: Playback Generation Timeliness**
    - **Validates: Requirements 18.1, 18.2**
  - [x] 23.3 实现回放存储组织

    - 按租户ID和房间ID组织
    - 生成签名URL
    - _Requirements: 18.4, 18.5_

- [x] 24. 实现流量计费集成

  - [x] 24.1 创建流量消费记录服务

    - 每分钟记录流量消费
    - 从租户配额扣减
    - _Requirements: 19.1, 19.2_
  - [x] 24.2 编写属性测试：流量消费记录

    - **Property 20: Traffic Consumption Recording**
    - **Validates: Requirements 19.1, 19.2**
  - [x] 24.3 实现配额告警和限制

    - 80%配额告警
    - 配额耗尽阻止新建流
    - _Requirements: 19.3, 19.4_

- [x] 25. Checkpoint - 确保所有测试通过

  - Ensure all tests pass, ask the user if questions arise.

- [x] P8. Phase 8 完成 - 开始 Phase 9

  - 直播回放与流量计费完成，准备进入消息队列集成

## Phase 9: 消息队列集成

- [x] 26. 实现消息队列客户端

  - [x] 26.1 创建RocketMQ客户端封装

    - 创建pkg/mq/rocketmq.go
    - 实现发布和订阅功能
    - _Requirements: 20.1, 20.2_
  - [x] 26.2 编写属性测试：消息队列投递

    - **Property 21: Message Queue Delivery**
    - **Validates: Requirements 20.1, 20.2**
  - [x] 26.3 实现消息重试逻辑

    - 指数退避重试(最多3次)
    - _Requirements: 20.4_
  - [x] 26.4 编写属性测试：消息重试行为

    - **Property 22: Message Retry Behavior**
    - **Validates: Requirements 20.4**
  - [x] 26.5 实现死信队列处理

    - 超过重试次数移入死信队列
    - _Requirements: 20.5_
  - [x] 26.6 编写属性测试：死信队列处理

    - **Property 23: Dead Letter Queue Handling**
    - **Validates: Requirements 20.5**

- [x] 27. Checkpoint - 确保所有测试通过

  - Ensure all tests pass, ask the user if questions arise.

- [x] P9. Phase 9 完成 - 开始 Phase 10

  - 消息队列集成完成，准备进入备份恢复与CI/CD

## Phase 10: 备份恢复与CI/CD

- [x] 28. 实现备份恢复策略

  - [x] 28.1 创建备份脚本

    - 每天凌晨3点全量备份
    - 上传到OSS，保留30天
    - _Requirements: 14.1, 14.2_
  - [x] 28.2 创建备份告警

    - 备份失败发送告警
    - _Requirements: 14.3_
  - [x] 28.3 编写恢复文档

    - 1小时RTO恢复流程
    - 7天时间点恢复支持
    - _Requirements: 14.4, 14.5_
  - [x] 28.4 编写属性测试：备份完整性

    - **Property 26: Backup Integrity**
    - **Validates: Requirements 14.4**

- [x] 29. 创建CI/CD流水线

  - [x] 29.1 创建GitHub Actions工作流

    - main分支推送触发
    - 运行单元测试
    - 构建Docker镜像
    - _Requirements: 9.1, 9.2_
  - [x] 29.2 配置镜像推送

    - 测试通过后推送到容器仓库
    - _Requirements: 9.3_
  - [x] 29.3 配置部署流水线

    - 自动部署到staging
    - 生产环境手动审批
    - 滚动更新策略
    - _Requirements: 9.4, 9.5, 9.6_

- [x] 30. Final Checkpoint - 确保所有测试通过

  - Ensure all tests pass, ask the user if questions arise.

- [x] P10. 项目完成


  - 所有阶段完成，生产环境部署配置就绪
