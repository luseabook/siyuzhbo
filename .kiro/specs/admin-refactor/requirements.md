# Requirements Document

## Introduction

本文档定义了直播电商SaaS平台管理端的重构需求。当前管理端存在模块划分不清晰、系统配置功能缺失、前端结构扁平等问题。重构目标是建立一个模块化、可扩展、易维护的管理端系统，实现通用的系统配置管理功能。

**技术栈说明**：
- 后端框架：Go + Echo（非 Gin，需适配系统配置.md 中的设计）
- 前端框架：Vue 3 + TypeScript + Element Plus
- 数据库：PostgreSQL（多租户 schema 隔离）
- 缓存：Redis

**与租户端对接**：
- 租户端通过 `TenantMiddleware` 实现多租户 schema 隔离
- 租户端的推流服务需调用管理端 API 获取阿里云配置
- 平台级配置（OSS、SMS、支付等）需提供内部 API 供租户端读取
- 配置变更可通过 Redis 发布订阅通知租户端刷新缓存

## Glossary

- **Platform_Admin**: 平台管理端系统，用于管理整个SaaS平台
- **Tenant_Backend**: 租户端后端系统，处理租户业务逻辑
- **System_Config**: 系统配置模块，管理平台级别的各类配置项
- **Config_Category**: 配置分类，如DATABASE、REDIS、JWT、SECURITY等
- **Config_History**: 配置变更历史记录
- **Tenant**: 租户，使用平台服务的商家
- **Traffic**: 直播流量资源
- **Prepaid_Balance**: 预付费余额
- **Internal_API**: 内部 API，供租户端调用获取平台配置

---

## Requirements

### Requirement 1: 系统配置数据模型

**User Story:** As a 平台管理员, I want to 在数据库中存储各类系统配置, so that 配置可以持久化并支持动态修改。

#### Acceptance Criteria

1. WHEN Platform_Admin 初始化系统 THEN System_Config SHALL 创建 system_configs 表，包含 id、category、key、value、value_type、description、is_encrypted、is_required、is_readonly、default_value、validation、created_at、updated_at、created_by、updated_by 字段
2. WHEN Platform_Admin 初始化系统 THEN System_Config SHALL 创建 system_config_histories 表，包含 id、config_id、old_value、new_value、change_reason、changed_by、changed_at、ip_address、user_agent 字段
3. WHEN System_Config 存储配置值 THEN System_Config SHALL 支持 STRING、INTEGER、FLOAT、BOOLEAN、JSON、ARRAY 六种值类型
4. WHEN System_Config 存储敏感配置 THEN System_Config SHALL 对 is_encrypted 为 true 的配置值进行加密存储

---

### Requirement 2: 配置分类管理

**User Story:** As a 平台管理员, I want to 按分类查看和管理配置, so that 可以快速定位和修改相关配置项。

#### Acceptance Criteria

1. WHEN Platform_Admin 查询配置分类 THEN System_Config SHALL 返回所有已存在的配置分类列表
2. WHEN Platform_Admin 按分类查询配置 THEN System_Config SHALL 返回该分类下的所有配置项
3. THE System_Config SHALL 支持以下预定义分类：PLATFORM（平台配置）、SECURITY（安全配置）、DATABASE（数据库配置）、REDIS（缓存配置）、JWT（认证配置）、OSS（存储配置）、SMS（短信配置）、RATE_LIMIT（限流配置）、MONITORING（监控配置）、FEATURE_FLAGS（功能开关）

---

### Requirement 3: 配置CRUD操作

**User Story:** As a 平台管理员, I want to 创建、读取、更新、删除系统配置, so that 可以灵活管理平台配置。

#### Acceptance Criteria

1. WHEN Platform_Admin 创建配置 THEN System_Config SHALL 验证 category、key、value_type 为必填项，并检查 category+key 组合的唯一性
2. WHEN Platform_Admin 更新配置 THEN System_Config SHALL 验证配置值符合 value_type 和 validation 规则
3. WHEN Platform_Admin 更新配置 THEN System_Config SHALL 要求提供变更原因（change_reason）
4. IF Platform_Admin 尝试更新 is_readonly 为 true 的配置 THEN System_Config SHALL 拒绝更新并返回错误信息
5. IF Platform_Admin 尝试删除 is_required 为 true 的配置 THEN System_Config SHALL 拒绝删除并返回错误信息
6. WHEN Platform_Admin 成功更新或删除配置 THEN System_Config SHALL 记录变更历史到 system_config_histories 表

---

### Requirement 4: 配置值验证

**User Story:** As a 平台管理员, I want to 配置值在保存前被验证, so that 可以防止无效配置导致系统异常。

#### Acceptance Criteria

1. WHEN System_Config 验证 INTEGER 类型配置 THEN System_Config SHALL 检查值是否为有效整数，并验证 minValue、maxValue 范围
2. WHEN System_Config 验证 FLOAT 类型配置 THEN System_Config SHALL 检查值是否为有效浮点数，并验证 minValue、maxValue 范围
3. WHEN System_Config 验证 BOOLEAN 类型配置 THEN System_Config SHALL 检查值是否为 true 或 false
4. WHEN System_Config 验证 STRING 类型配置 THEN System_Config SHALL 检查 minLength、maxLength、pattern（正则）、enum（枚举）、format（email/url/ip）规则
5. WHEN System_Config 验证 JSON 类型配置 THEN System_Config SHALL 检查值是否为有效 JSON 格式
6. WHEN System_Config 验证 ARRAY 类型配置 THEN System_Config SHALL 检查值是否为有效 JSON 数组格式

---

### Requirement 5: 配置变更历史与回滚

**User Story:** As a 平台管理员, I want to 查看配置变更历史并回滚到历史版本, so that 可以追踪变更并在出错时恢复。

#### Acceptance Criteria

1. WHEN Platform_Admin 查询配置历史 THEN System_Config SHALL 返回该配置的所有变更记录，按时间倒序排列
2. WHEN Platform_Admin 回滚配置 THEN System_Config SHALL 将配置值恢复到指定历史版本的 old_value
3. WHEN Platform_Admin 回滚配置 THEN System_Config SHALL 记录回滚操作到变更历史，change_reason 标注为回滚操作
4. IF Platform_Admin 尝试回滚 is_readonly 为 true 的配置 THEN System_Config SHALL 拒绝回滚并返回错误信息

---

### Requirement 6: 配置导入导出

**User Story:** As a 平台管理员, I want to 导出和导入系统配置, so that 可以备份配置或在不同环境间迁移。

#### Acceptance Criteria

1. WHEN Platform_Admin 导出配置 THEN System_Config SHALL 返回 JSON 格式的配置列表，支持按分类筛选
2. WHEN Platform_Admin 导出配置 THEN System_Config SHALL 对 is_encrypted 为 true 的配置值显示为 "***ENCRYPTED***"
3. WHEN Platform_Admin 导入配置 THEN System_Config SHALL 支持 overwrite 参数控制是否覆盖已存在的配置
4. WHEN Platform_Admin 导入配置 THEN System_Config SHALL 验证每个配置项的格式和值有效性

---

### Requirement 7: 后端API重构

**User Story:** As a 开发者, I want to 后端API按模块清晰组织, so that 代码易于维护和扩展。

#### Acceptance Criteria

1. THE Platform_Admin SHALL 提供 /api/v1/admin/system-config 路由组处理系统配置相关请求
2. THE Platform_Admin SHALL 实现 SystemConfigService 服务层处理配置业务逻辑
3. THE Platform_Admin SHALL 实现 SystemConfigHandler 处理HTTP请求和响应
4. THE Platform_Admin SHALL 实现 SystemConfigRepository 处理数据库操作
5. WHEN 配置变更操作发生 THEN Platform_Admin SHALL 通过操作日志中间件记录操作

---

### Requirement 8: 前端路由重构

**User Story:** As a 平台管理员, I want to 前端菜单按模块分层展示, so that 可以快速找到需要的功能。

#### Acceptance Criteria

1. THE Platform_Admin SHALL 将路由组织为以下一级模块：工作台、租户管理、资源管理、直播配置、系统配置、权限管理、审计日志
2. THE Platform_Admin SHALL 支持二级菜单展示，如系统配置下包含配置管理、变更历史、密钥管理
3. WHEN 路由包含 hidden: true 元数据 THEN Platform_Admin SHALL 在侧边栏菜单中隐藏该路由
4. THE Platform_Admin SHALL 在侧边栏显示模块图标和名称

---

### Requirement 9: 系统配置前端页面

**User Story:** As a 平台管理员, I want to 通过可视化界面管理系统配置, so that 可以方便地查看和修改配置。

#### Acceptance Criteria

1. WHEN Platform_Admin 访问配置管理页面 THEN Platform_Admin SHALL 以卡片形式展示各配置分类，显示分类名称、配置项数量、最后更新时间
2. WHEN Platform_Admin 点击分类卡片 THEN Platform_Admin SHALL 跳转到该分类的配置详情页，以表格形式展示配置项
3. WHEN Platform_Admin 编辑配置 THEN Platform_Admin SHALL 根据 value_type 显示对应的输入控件（文本框、数字输入、开关、JSON编辑器等）
4. WHEN Platform_Admin 编辑配置 THEN Platform_Admin SHALL 要求填写变更原因
5. WHEN Platform_Admin 查看加密配置 THEN Platform_Admin SHALL 显示为 "********"，编辑时可输入新值
6. THE Platform_Admin SHALL 提供配置搜索功能，支持按 key 或 description 搜索

---

### Requirement 10: 配置变更历史页面

**User Story:** As a 平台管理员, I want to 查看所有配置的变更历史, so that 可以审计配置变更。

#### Acceptance Criteria

1. WHEN Platform_Admin 访问变更历史页面 THEN Platform_Admin SHALL 以表格形式展示变更记录，包含配置分类、配置键、原值、新值、变更原因、操作者、操作时间
2. THE Platform_Admin SHALL 支持按分类、时间范围、操作者筛选变更记录
3. WHEN Platform_Admin 点击变更记录 THEN Platform_Admin SHALL 显示详情弹窗，包含完整的变更信息和回滚按钮
4. WHEN Platform_Admin 点击回滚按钮 THEN Platform_Admin SHALL 弹出确认对话框，要求输入回滚原因

---

### Requirement 11: 密钥管理页面重构

**User Story:** As a 平台管理员, I want to 在独立页面管理系统密钥, so that 敏感信息管理更加安全和清晰。

#### Acceptance Criteria

1. THE Platform_Admin SHALL 将密钥管理从原配置页面分离为独立页面
2. WHEN Platform_Admin 访问密钥管理页面 THEN Platform_Admin SHALL 以表格形式展示密钥列表，密钥值显示为 "********"
3. THE Platform_Admin SHALL 支持按密钥类型筛选（阿里云直播、阿里云OSS、阿里云短信、微信支付、其他）
4. WHEN Platform_Admin 编辑密钥 THEN Platform_Admin SHALL 在弹窗中显示表单，密钥值字段为密码输入框

---

### Requirement 12: 直播配置模块

**User Story:** As a 平台管理员, I want to 在独立模块管理直播相关配置, so that 直播功能配置更加集中和清晰。

#### Acceptance Criteria

1. THE Platform_Admin SHALL 创建直播配置模块，包含阿里云直播配置、推流权限管理、推流日志三个子页面
2. WHEN Platform_Admin 访问阿里云直播配置页面 THEN Platform_Admin SHALL 显示推流域名、播放域名、应用名称、鉴权密钥、鉴权有效期的配置表单
3. WHEN Platform_Admin 访问推流权限页面 THEN Platform_Admin SHALL 以表格形式展示租户推流权限状态，支持启用/禁用操作
4. WHEN Platform_Admin 访问推流日志页面 THEN Platform_Admin SHALL 以表格形式展示推流URL生成日志，支持按租户、时间筛选

---

### Requirement 13: 审计日志模块

**User Story:** As a 平台管理员, I want to 在独立模块查看系统日志, so that 可以审计系统操作和安全事件。

#### Acceptance Criteria

1. THE Platform_Admin SHALL 创建审计日志模块，包含操作日志、登录日志两个子页面
2. WHEN Platform_Admin 访问操作日志页面 THEN Platform_Admin SHALL 以表格形式展示操作记录，包含操作类型、操作对象、操作者、IP地址、操作时间
3. WHEN Platform_Admin 访问登录日志页面 THEN Platform_Admin SHALL 以表格形式展示登录记录，包含用户名、登录状态、IP地址、设备信息、登录时间
4. THE Platform_Admin SHALL 支持按时间范围、操作者、操作类型筛选日志

---

### Requirement 14: 默认配置初始化

**User Story:** As a 平台管理员, I want to 一键初始化默认配置, so that 新部署的系统可以快速配置。

#### Acceptance Criteria

1. WHEN Platform_Admin 调用初始化接口 THEN System_Config SHALL 创建预定义的默认配置项
2. THE System_Config SHALL 包含以下默认配置：平台名称、JWT过期时间、密码最小长度、登录失败锁定次数、API限流阈值等
3. IF 配置项已存在 THEN System_Config SHALL 跳过该配置项，保留现有值
4. WHEN 初始化完成 THEN System_Config SHALL 返回创建的配置项数量和跳过的配置项数量


---

### Requirement 15: 租户端配置对接

**User Story:** As a 租户端系统, I want to 获取平台级配置, so that 可以使用平台提供的 OSS、SMS、支付等服务。

#### Acceptance Criteria

1. THE Platform_Admin SHALL 提供 /api/v1/internal/config 路由组供租户端调用
2. WHEN Tenant_Backend 请求平台配置 THEN Platform_Admin SHALL 验证请求来源的合法性（通过内部密钥或 IP 白名单）
3. WHEN Tenant_Backend 请求 OSS 配置 THEN Platform_Admin SHALL 返回 endpoint、access_key_id、access_key_secret、bucket_name、region
4. WHEN Tenant_Backend 请求 SMS 配置 THEN Platform_Admin SHALL 返回 access_key_id、access_key_secret、sign_name、template_code
5. WHEN Tenant_Backend 请求支付配置 THEN Platform_Admin SHALL 返回微信支付或支付宝的配置信息
6. WHEN 平台配置发生变更 THEN Platform_Admin SHALL 通过 Redis 发布配置变更事件，租户端可订阅刷新缓存

---

### Requirement 16: 框架适配

**User Story:** As a 开发者, I want to 将系统配置.md 中的设计适配到 Echo 框架, so that 代码风格与现有项目保持一致。

#### Acceptance Criteria

1. THE Platform_Admin SHALL 使用 Echo 框架的 `echo.Context` 替代 Gin 的 `gin.Context`
2. THE Platform_Admin SHALL 使用 Echo 的路由分组方式 `e.Group()` 组织 API
3. THE Platform_Admin SHALL 使用 Echo 的中间件机制处理认证和日志
4. THE Platform_Admin SHALL 使用 `c.JSON()` 返回 JSON 响应
5. THE Platform_Admin SHALL 使用 `c.Bind()` 解析请求体

---

### Requirement 17: 现有密钥管理迁移

**User Story:** As a 平台管理员, I want to 将现有的密钥管理功能迁移到新的系统配置架构, so that 配置管理统一且不丢失现有数据。

#### Acceptance Criteria

1. THE Platform_Admin SHALL 保留现有 system_keys 表和 KeyService 功能
2. THE Platform_Admin SHALL 在系统配置模块中提供密钥管理的统一入口
3. WHEN Platform_Admin 访问密钥管理 THEN Platform_Admin SHALL 调用现有 KeyService 的 API
4. THE Platform_Admin SHALL 提供数据迁移脚本，将 system_keys 中的配置同步到 system_configs 表（可选）
5. IF 配置同时存在于 system_keys 和 system_configs THEN Platform_Admin SHALL 优先使用 system_keys 中的值

---

## Implementation Notes

### 数据库迁移策略

1. 新增 `system_configs` 和 `system_config_histories` 表
2. 保留现有 `system_keys` 表，不做破坏性变更
3. 提供可选的数据迁移脚本

### API 路由规划

```
/api/v1/admin/system-config          # 系统配置管理（新增）
/api/v1/admin/keys                   # 密钥管理（保留）
/api/v1/internal/config              # 内部配置 API（新增，供租户端调用）
```

### 前端路由规划

```
/system/config          # 配置管理首页（分类卡片）
/system/config/:category  # 分类配置详情
/system/history         # 变更历史
/system/keys            # 密钥管理
/live/aliyun            # 阿里云直播配置
/live/permission        # 推流权限
/live/logs              # 推流日志
/audit/operation        # 操作日志
/audit/login            # 登录日志
```

### 配置分类与现有功能映射

| 配置分类 | 现有功能 | 迁移方式 |
|---------|---------|---------|
| ALIYUN_LIVE | KeyService.GetAliyunLiveConfig | 保留现有 API，新增统一入口 |
| ALIYUN_OSS | KeyService.GetAliyunOSSConfig | 保留现有 API，新增统一入口 |
| ALIYUN_SMS | KeyService.GetAliyunSMSConfig | 保留现有 API，新增统一入口 |
| WECHAT_PAY | KeyService.GetWeChatPayConfig | 保留现有 API，新增统一入口 |
| PLATFORM | 新增 | 平台名称、Logo、联系方式等 |
| SECURITY | 新增 | JWT配置、密码策略、限流等 |
| FEATURE_FLAGS | 新增 | 功能开关 |
