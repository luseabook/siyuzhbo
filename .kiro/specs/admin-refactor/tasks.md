# Implementation Plan

## Phase 1: 后端基础设施

- [x] 1. 创建数据库迁移文件






  - [x] 1.1 创建 system_configs 表迁移

    - 创建 `admin-backend/migrations/005_system_configs.sql`
    - 包含表结构、索引、唯一约束
    - _Requirements: 1.1, 1.2_


  - [x] 1.2 创建 system_config_histories 表迁移
    - 在同一迁移文件中添加历史表
    - 包含外键约束和索引
    - _Requirements: 1.1, 1.2_


- [x] 2. 创建系统配置 Model




  - [x] 2.1 创建 SystemConfig 和 SystemConfigHistory 模型


    - 创建 `admin-backend/internal/admin/model/system_config.go`
    - 定义结构体、GORM 标签、表名方法
    - 定义配置分类和值类型常量
    - _Requirements: 1.3, 2.3_
  - [x] 2.2 创建 ConfigValidationRule 结构体


    - 定义验证规则 JSON 结构
    - 实现 GetValidationRules 方法
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6_


- [x] 3. Checkpoint - 确保数据库迁移和模型正确




  - 运行迁移，验证表结构
  - 确保所有测试通过，如有问题请询问用户

## Phase 2: 后端服务层

- [x] 4. 创建系统配置 Repository






  - [x] 4.1 实现 SystemConfigRepository

    - 创建 `admin-backend/internal/admin/repository/system_config_repository.go`
    - 实现 CRUD 方法：Create, GetByID, GetByKey, Update, Delete
    - 实现查询方法：List, ListByCategory, GetCategories
    - _Requirements: 3.1, 3.2, 2.1, 2.2_

  - [x] 4.2 实现历史记录方法

    - 实现 CreateHistory, GetHistoryByConfigID, GetHistoryByID
    - _Requirements: 3.6, 5.1_

- [x] 5. 创建系统配置 Service





  - [x] 5.1 实现配置 CRUD 方法


    - 创建 `admin-backend/internal/admin/service/system_config_service.go`
    - 实现 GetConfigs, GetConfigByKey, CreateConfig, UpdateConfig, DeleteConfig
    - 集成加密服务处理敏感配置
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 1.4_
  - [x] 5.2 编写属性测试：配置唯一性约束


    - **Property 4: 配置唯一性约束**
    - **Validates: Requirements 3.1**
  - [x] 5.3 编写属性测试：只读配置保护


    - **Property 5: 只读配置保护**
    - **Validates: Requirements 3.4, 5.4**
  - [x] 5.4 编写属性测试：必需配置保护


    - **Property 6: 必需配置保护**
    - **Validates: Requirements 3.5**
  - [x] 5.5 编写属性测试：变更历史完整性


    - **Property 7: 变更历史完整性**
    - **Validates: Requirements 3.6**

- [x] 6. 实现配置值验证逻辑





  - [x] 6.1 实现 ValidateConfig 和 ValidateConfigValue 方法


    - 验证必填字段、分类有效性
    - 根据 value_type 调用对应验证方法
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6_
  - [x] 6.2 实现各类型验证方法


    - validateIntegerValue, validateFloatValue, validateBooleanValue
    - validateStringValue, validateJSONValue, validateArrayValue
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6_
  - [x] 6.3 编写属性测试：整数验证正确性


    - **Property 8: 整数验证正确性**
    - **Validates: Requirements 4.1**
  - [x] 6.4 编写属性测试：字符串验证正确性


    - **Property 9: 字符串验证正确性**
    - **Validates: Requirements 4.4**
  - [x] 6.5 编写属性测试：JSON 验证正确性


    - **Property 10: JSON 验证正确性**
    - **Validates: Requirements 4.5**

- [x] 7. 实现历史与回滚功能





  - [x] 7.1 实现 GetConfigHistory 和 RollbackConfig 方法


    - 查询历史记录，按时间倒序
    - 回滚时验证只读状态，记录回滚历史
    - _Requirements: 5.1, 5.2, 5.3, 5.4_
  - [x] 7.2 编写属性测试：历史记录排序


    - **Property 11: 历史记录排序**
    - **Validates: Requirements 5.1**
  - [x] 7.3 编写属性测试：回滚值正确性


    - **Property 12: 回滚值正确性**
    - **Validates: Requirements 5.2**

- [x] 8. 实现导入导出功能






  - [x] 8.1 实现 ExportConfigs 和 ImportConfigs 方法

    - 导出时掩码加密配置
    - 导入时支持 overwrite 参数
    - _Requirements: 6.1, 6.2, 6.3, 6.4_

  - [x] 8.2 编写属性测试：导出加密掩码

    - **Property 13: 导出加密掩码**
    - **Validates: Requirements 6.2**
  - [x] 8.3 编写属性测试：导入覆盖控制


    - **Property 14: 导入覆盖控制**
    - **Validates: Requirements 6.3**

- [x] 9. 实现默认配置初始化





  - [x] 9.1 实现 InitializeDefaultConfigs 方法


    - 定义默认配置列表
    - 跳过已存在的配置
    - 返回创建和跳过的数量
    - _Requirements: 14.1, 14.2, 14.3, 14.4_
  - [x] 9.2 编写属性测试：初始化幂等性


    - **Property 15: 初始化幂等性**
    - **Validates: Requirements 14.3**


- [x] 10. Checkpoint - 确保服务层测试通过




  - 运行所有单元测试和属性测试
  - 确保所有测试通过，如有问题请询问用户

## Phase 3: 后端 API 层

- [x] 11. 创建系统配置 Handler





  - [x] 11.1 实现配置 CRUD Handler


    - 创建 `admin-backend/internal/admin/handler/system_config_handler.go`
    - 实现 List, Create, Update, Delete 方法
    - 处理请求参数解析和响应格式化
    - _Requirements: 7.1, 7.3_
  - [x] 11.2 实现分类查询 Handler


    - 实现 GetCategories, GetByCategory 方法
    - _Requirements: 2.1, 2.2_
  - [x] 11.3 实现历史与回滚 Handler


    - 实现 GetHistory, Rollback 方法
    - _Requirements: 5.1, 5.2, 5.3_
  - [x] 11.4 实现导入导出 Handler


    - 实现 Export, Import 方法
    - _Requirements: 6.1, 6.3_
  - [x] 11.5 实现验证与初始化 Handler


    - 实现 Validate, Initialize 方法
    - _Requirements: 4.1-4.6, 14.1_


- [x] 12. 注册路由




  - [x] 12.1 更新 router.go 添加系统配置路由


    - 在 `admin-backend/internal/admin/router/router.go` 中添加路由组
    - 注册所有 Handler 方法
    - _Requirements: 7.1_
  - [x] 12.2 添加内部 API 路由（供租户端调用）


    - 创建 /api/v1/internal/config 路由组
    - 实现 GetOSSConfig, GetSMSConfig, GetPaymentConfig
    - _Requirements: 15.1, 15.3, 15.4, 15.5_


- [x] 13. Checkpoint - 确保 API 层正常工作




  - 使用 curl 或 Postman 测试 API
  - 确保所有测试通过，如有问题请询问用户

## Phase 4: 前端基础设施


- [x] 14. 创建前端 API 封装





  - [x] 14.1 创建 systemConfig.ts API 文件

    - 创建 `frontend/admin-web/src/api/systemConfig.ts`
    - 封装所有系统配置 API 调用
    - 定义 TypeScript 接口
    - _Requirements: 9.1_

- [x] 15. 更新前端路由






  - [x] 15.1 重构路由结构

    - 更新 `frontend/admin-web/src/router/index.ts`
    - 添加模块化路由（系统配置、直播配置、审计日志等）
    - 支持二级菜单
    - _Requirements: 8.1, 8.2, 8.3, 8.4_


- [x] 16. 更新布局组件





  - [x] 16.1 更新侧边栏菜单

    - 更新 `frontend/admin-web/src/layouts/default.vue`
    - 支持多级菜单展示
    - 添加模块图标
    - _Requirements: 8.4_

## Phase 5: 前端页面实现

- [x] 17. 创建系统配置页面





  - [x] 17.1 创建配置总览页面


    - 创建 `frontend/admin-web/src/views/system/config/index.vue`
    - 实现分类卡片展示
    - 实现导出、导入、初始化功能
    - _Requirements: 9.1, 9.2_
  - [x] 17.2 创建分类详情页面


    - 创建 `frontend/admin-web/src/views/system/config/category.vue`
    - 实现配置表格展示
    - 实现编辑弹窗（根据类型显示不同控件）
    - _Requirements: 9.2, 9.3, 9.4, 9.5, 9.6_


- [x] 18. 创建变更历史页面





  - [x] 18.1 实现变更历史页面

    - 创建 `frontend/admin-web/src/views/system/history.vue`
    - 实现历史记录表格
    - 实现筛选功能
    - 实现回滚功能
    - _Requirements: 10.1, 10.2, 10.3, 10.4_

- [x] 19. 重构密钥管理页面






  - [x] 19.1 创建独立密钥管理页面

    - 创建 `frontend/admin-web/src/views/system/keys.vue`
    - 从原 config/index.vue 迁移密钥管理功能
    - 实现密钥类型筛选
    - _Requirements: 11.1, 11.2, 11.3, 11.4_


- [x] 20. 创建直播配置模块




  - [x] 20.1 创建阿里云直播配置页面


    - 创建 `frontend/admin-web/src/views/live/aliyun.vue`
    - 从原 config/index.vue 迁移阿里云直播配置
    - _Requirements: 12.1, 12.2_
  - [x] 20.2 创建推流权限页面


    - 创建 `frontend/admin-web/src/views/live/permission.vue`
    - 实现租户推流权限管理
    - _Requirements: 12.3_
  - [x] 20.3 创建推流日志页面


    - 创建 `frontend/admin-web/src/views/live/logs.vue`
    - 实现推流日志查询
    - _Requirements: 12.4_


- [x] 21. 创建审计日志模块




  - [x] 21.1 创建操作日志页面


    - 创建 `frontend/admin-web/src/views/audit/operation.vue`
    - 从原位置迁移操作日志功能
    - _Requirements: 13.1, 13.2, 13.4_
  - [x] 21.2 创建登录日志页面


    - 创建 `frontend/admin-web/src/views/audit/login.vue`
    - 从原位置迁移登录日志功能
    - _Requirements: 13.3, 13.4_


- [x] 22. 重组权限管理和资源管理页面




  - [x] 22.1 迁移管理员和角色页面


    - 移动到 `frontend/admin-web/src/views/permission/` 目录
    - _Requirements: 8.1_
  - [x] 22.2 迁移流量和预付费页面


    - 移动到 `frontend/admin-web/src/views/resource/` 目录
    - _Requirements: 8.1_


- [x] 23. Checkpoint - 确保前端页面正常工作




  - 启动前端开发服务器
  - 测试所有页面功能
  - 确保所有测试通过，如有问题请询问用户

## Phase 6: 集成与清理


- [x] 24. 删除旧的配置页面





  - [x] 24.1 删除原 config/index.vue

    - 确认所有功能已迁移到新页面
    - 删除 `frontend/admin-web/src/views/config/index.vue`
    - _Requirements: 8.1_

- [x] 25. 更新文档





  - [x] 25.1 更新 API 文档


    - 更新 `docs/API概览.md` 添加系统配置 API
    - _Requirements: 7.1_
  - [x] 25.2 更新系统配置文档


    - 更新 `docs/系统配置.md` 标注已实现状态
    - _Requirements: 7.1_


- [x] 26. Final Checkpoint - 确保所有测试通过




  - 运行后端所有测试
  - 运行前端构建
  - 确保所有测试通过，如有问题请询问用户
