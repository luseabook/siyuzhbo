# Design Document: 管理端重构

## Overview

本设计文档描述直播电商SaaS平台管理端的重构方案，核心目标是实现一个通用的、可扩展的系统配置管理模块，并重构前端路由和页面结构。

### 设计目标

1. **统一配置管理**：建立通用的系统配置表，支持多分类、多类型、验证规则、变更历史
2. **模块化架构**：后端按功能模块组织代码，前端按业务模块组织路由
3. **向后兼容**：保留现有 KeyService 功能，提供平滑迁移路径
4. **租户端对接**：提供内部 API 供租户端获取平台配置

### 技术选型

| 层级 | 技术 | 说明 |
|-----|------|------|
| 后端框架 | Echo | 与现有项目保持一致 |
| ORM | GORM | 数据库操作 |
| 前端框架 | Vue 3 + TypeScript | 响应式 UI |
| UI 组件库 | Element Plus | 企业级组件 |
| 状态管理 | Pinia | Vue 3 推荐 |

---

## Architecture

### 系统架构图

```
┌─────────────────────────────────────────────────────────────────┐
│                        Platform Admin                            │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐              │
│  │   Frontend  │  │   Backend   │  │  Database   │              │
│  │  (Vue 3)    │──│  (Echo)     │──│ (PostgreSQL)│              │
│  └─────────────┘  └─────────────┘  └─────────────┘              │
│         │                │                │                      │
│         │                │                │                      │
│         ▼                ▼                ▼                      │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │                    API Routes                            │    │
│  │  /api/v1/admin/system-config  (系统配置)                 │    │
│  │  /api/v1/admin/keys           (密钥管理，保留)           │    │
│  │  /api/v1/internal/config      (内部 API)                 │    │
│  └─────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
                              │
                              │ Internal API
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Tenant Backend                             │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  ConfigClient (获取 OSS/SMS/支付配置)                    │    │
│  └─────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
```

### 后端模块结构

```
admin-backend/internal/admin/
├── handler/
│   ├── system_config_handler.go    # 新增：系统配置 Handler
│   ├── key_handler.go              # 保留：密钥管理 Handler
│   └── ...
├── service/
│   ├── system_config_service.go    # 新增：系统配置 Service
│   ├── key_service.go              # 保留：密钥管理 Service
│   └── ...
├── repository/
│   ├── system_config_repository.go # 新增：系统配置 Repository
│   └── ...
├── model/
│   ├── system_config.go            # 新增：系统配置 Model
│   └── ...
└── router/
    └── router.go                   # 更新：添加新路由
```

### 前端目录结构

```
frontend/admin-web/src/
├── api/
│   ├── systemConfig.ts             # 新增：系统配置 API
│   ├── key.ts                      # 保留：密钥 API
│   └── ...
├── views/
│   ├── dashboard/                  # 工作台
│   ├── tenant/                     # 租户管理
│   ├── resource/                   # 资源管理（新增）
│   │   ├── traffic/
│   │   └── prepaid/
│   ├── live/                       # 直播配置（新增）
│   │   ├── aliyun.vue
│   │   ├── permission.vue
│   │   └── logs.vue
│   ├── system/                     # 系统配置（新增）
│   │   ├── config/
│   │   │   ├── index.vue           # 配置总览
│   │   │   └── category.vue        # 分类详情
│   │   ├── history.vue             # 变更历史
│   │   └── keys.vue                # 密钥管理
│   ├── permission/                 # 权限管理（重组）
│   │   ├── admin.vue
│   │   └── role.vue
│   └── audit/                      # 审计日志（新增）
│       ├── operation.vue
│       └── login.vue
└── router/
    └── index.ts                    # 更新：模块化路由
```

---

## Components and Interfaces

### 后端接口设计

#### SystemConfigHandler

```go
type SystemConfigHandler struct {
    service *SystemConfigService
}

// 配置 CRUD
func (h *SystemConfigHandler) List(c echo.Context) error           // GET /system-config
func (h *SystemConfigHandler) Create(c echo.Context) error         // POST /system-config
func (h *SystemConfigHandler) Update(c echo.Context) error         // PUT /system-config/:id
func (h *SystemConfigHandler) Delete(c echo.Context) error         // DELETE /system-config/:id

// 分类查询
func (h *SystemConfigHandler) GetCategories(c echo.Context) error  // GET /system-config/categories
func (h *SystemConfigHandler) GetByCategory(c echo.Context) error  // GET /system-config/category/:category

// 历史与回滚
func (h *SystemConfigHandler) GetHistory(c echo.Context) error     // GET /system-config/:id/history
func (h *SystemConfigHandler) Rollback(c echo.Context) error       // POST /system-config/:id/rollback/:historyId

// 导入导出
func (h *SystemConfigHandler) Export(c echo.Context) error         // GET /system-config/export
func (h *SystemConfigHandler) Import(c echo.Context) error         // POST /system-config/import

// 验证与初始化
func (h *SystemConfigHandler) Validate(c echo.Context) error       // POST /system-config/validate
func (h *SystemConfigHandler) Initialize(c echo.Context) error     // POST /system-config/initialize
```

#### SystemConfigService

```go
type SystemConfigService struct {
    repo      *SystemConfigRepository
    encryptor *security.Encryptor
    redis     *redis.Client
}

// 核心方法
func (s *SystemConfigService) GetConfigs(category string, page, pageSize int) ([]SystemConfig, int64, error)
func (s *SystemConfigService) GetConfigByKey(category, key string) (*SystemConfig, error)
func (s *SystemConfigService) CreateConfig(config *SystemConfig, adminID string) error
func (s *SystemConfigService) UpdateConfig(id string, updates map[string]interface{}, adminID, reason, ip, ua string) error
func (s *SystemConfigService) DeleteConfig(id string, adminID, reason, ip, ua string) error

// 验证方法
func (s *SystemConfigService) ValidateConfig(config *SystemConfig) error
func (s *SystemConfigService) ValidateConfigValue(config *SystemConfig) error

// 历史方法
func (s *SystemConfigService) GetConfigHistory(configID string, page, pageSize int) ([]SystemConfigHistory, int64, error)
func (s *SystemConfigService) RollbackConfig(configID, historyID string, adminID, reason, ip, ua string) error

// 导入导出
func (s *SystemConfigService) ExportConfigs(category string) ([]SystemConfig, error)
func (s *SystemConfigService) ImportConfigs(configs []SystemConfig, adminID string, overwrite bool) error

// 初始化
func (s *SystemConfigService) InitializeDefaultConfigs(adminID string) (created, skipped int, error)
```

### 前端组件设计

#### 配置总览页面 (system/config/index.vue)

```vue
<template>
  <div class="config-overview">
    <!-- 操作栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showCreateDialog">新增配置</el-button>
      <el-button @click="initializeDefaults">初始化默认配置</el-button>
      <el-button @click="exportConfigs">导出配置</el-button>
      <el-upload :before-upload="importConfigs"><el-button>导入配置</el-button></el-upload>
    </div>
    
    <!-- 分类卡片 -->
    <el-row :gutter="20">
      <el-col :span="8" v-for="category in categories" :key="category.name">
        <el-card class="category-card" @click="goToCategory(category.name)">
          <template #header>
            <div class="card-header">
              <el-icon><component :is="category.icon" /></el-icon>
              <span>{{ category.label }}</span>
            </div>
          </template>
          <div class="card-body">
            <div class="stat">配置项: {{ category.count }}</div>
            <div class="stat">最后更新: {{ category.lastUpdated }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>
```

#### 分类详情页面 (system/config/category.vue)

```vue
<template>
  <div class="config-category">
    <!-- 面包屑 -->
    <el-breadcrumb>
      <el-breadcrumb-item :to="{ path: '/system/config' }">配置管理</el-breadcrumb-item>
      <el-breadcrumb-item>{{ categoryLabel }}</el-breadcrumb-item>
    </el-breadcrumb>
    
    <!-- 配置表格 -->
    <el-table :data="configs" stripe>
      <el-table-column prop="key" label="配置键" width="200" />
      <el-table-column prop="description" label="描述" />
      <el-table-column prop="valueType" label="类型" width="100" />
      <el-table-column prop="value" label="当前值" width="200">
        <template #default="{ row }">
          <span v-if="row.isEncrypted">********</span>
          <span v-else>{{ formatValue(row) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="150">
        <template #default="{ row }">
          <el-tag v-if="row.isRequired" type="danger" size="small">必需</el-tag>
          <el-tag v-if="row.isReadonly" type="info" size="small">只读</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" @click="editConfig(row)">编辑</el-button>
          <el-button size="small" @click="viewHistory(row)">历史</el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>
```

---

## Data Models

### 系统配置表 (system_configs)

```sql
CREATE TABLE system_configs (
    id VARCHAR(36) PRIMARY KEY,
    category VARCHAR(50) NOT NULL,
    key VARCHAR(100) NOT NULL,
    value TEXT,
    value_type VARCHAR(20) NOT NULL,
    description VARCHAR(500),
    is_encrypted BOOLEAN DEFAULT FALSE,
    is_required BOOLEAN DEFAULT FALSE,
    is_readonly BOOLEAN DEFAULT FALSE,
    default_value TEXT,
    validation TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36),
    updated_by VARCHAR(36),
    UNIQUE (category, key)
);

CREATE INDEX idx_system_configs_category ON system_configs(category);
```

### 配置变更历史表 (system_config_histories)

```sql
CREATE TABLE system_config_histories (
    id VARCHAR(36) PRIMARY KEY,
    config_id VARCHAR(36) NOT NULL REFERENCES system_configs(id),
    old_value TEXT,
    new_value TEXT,
    change_reason VARCHAR(500),
    changed_by VARCHAR(36) NOT NULL,
    changed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ip_address VARCHAR(45),
    user_agent VARCHAR(500)
);

CREATE INDEX idx_config_histories_config_id ON system_config_histories(config_id);
CREATE INDEX idx_config_histories_changed_at ON system_config_histories(changed_at);
```

### Go Model 定义

```go
// SystemConfig 系统配置模型
type SystemConfig struct {
    ID           string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
    Category     string    `json:"category" gorm:"not null;size:50;index;uniqueIndex:idx_category_key"`
    Key          string    `json:"key" gorm:"not null;size:100;uniqueIndex:idx_category_key"`
    Value        string    `json:"value" gorm:"type:text"`
    ValueType    string    `json:"valueType" gorm:"column:value_type;not null;size:20"`
    Description  string    `json:"description" gorm:"size:500"`
    IsEncrypted  bool      `json:"isEncrypted" gorm:"column:is_encrypted;default:false"`
    IsRequired   bool      `json:"isRequired" gorm:"column:is_required;default:false"`
    IsReadonly   bool      `json:"isReadonly" gorm:"column:is_readonly;default:false"`
    DefaultValue string    `json:"defaultValue" gorm:"column:default_value;type:text"`
    Validation   string    `json:"validation" gorm:"type:text"`
    CreatedAt    time.Time `json:"createdAt" gorm:"column:created_at"`
    UpdatedAt    time.Time `json:"updatedAt" gorm:"column:updated_at"`
    CreatedBy    string    `json:"createdBy" gorm:"column:created_by;size:36"`
    UpdatedBy    string    `json:"updatedBy" gorm:"column:updated_by;size:36"`
}

// SystemConfigHistory 配置变更历史
type SystemConfigHistory struct {
    ID           string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
    ConfigID     string    `json:"configId" gorm:"column:config_id;not null;size:36;index"`
    OldValue     string    `json:"oldValue" gorm:"column:old_value;type:text"`
    NewValue     string    `json:"newValue" gorm:"column:new_value;type:text"`
    ChangeReason string    `json:"changeReason" gorm:"column:change_reason;size:500"`
    ChangedBy    string    `json:"changedBy" gorm:"column:changed_by;not null;size:36"`
    ChangedAt    time.Time `json:"changedAt" gorm:"column:changed_at"`
    IPAddress    string    `json:"ipAddress" gorm:"column:ip_address;size:45"`
    UserAgent    string    `json:"userAgent" gorm:"column:user_agent;size:500"`
}

// ConfigValidationRule 配置验证规则
type ConfigValidationRule struct {
    Required  bool     `json:"required,omitempty"`
    MinValue  *float64 `json:"minValue,omitempty"`
    MaxValue  *float64 `json:"maxValue,omitempty"`
    MinLength *int     `json:"minLength,omitempty"`
    MaxLength *int     `json:"maxLength,omitempty"`
    Pattern   string   `json:"pattern,omitempty"`
    Enum      []string `json:"enum,omitempty"`
    Format    string   `json:"format,omitempty"`
}
```

### 配置分类常量

```go
const (
    ConfigCategoryPlatform     = "PLATFORM"      // 平台配置
    ConfigCategorySecurity     = "SECURITY"      // 安全配置
    ConfigCategoryDatabase     = "DATABASE"      // 数据库配置
    ConfigCategoryRedis        = "REDIS"         // Redis配置
    ConfigCategoryJWT          = "JWT"           // JWT配置
    ConfigCategoryOSS          = "OSS"           // OSS配置
    ConfigCategorySMS          = "SMS"           // 短信配置
    ConfigCategoryRateLimit    = "RATE_LIMIT"    // 限流配置
    ConfigCategoryMonitoring   = "MONITORING"    // 监控配置
    ConfigCategoryFeatureFlags = "FEATURE_FLAGS" // 功能开关
)

const (
    ConfigValueTypeString  = "STRING"
    ConfigValueTypeInteger = "INTEGER"
    ConfigValueTypeFloat   = "FLOAT"
    ConfigValueTypeBoolean = "BOOLEAN"
    ConfigValueTypeJSON    = "JSON"
    ConfigValueTypeArray   = "ARRAY"
)
```

---

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 配置值类型一致性
*For any* 配置项，存储后读取的值类型应与创建时指定的 value_type 一致
**Validates: Requirements 1.3**

### Property 2: 加密配置存储安全性
*For any* is_encrypted 为 true 的配置项，数据库中存储的 value 应为加密后的值，且读取时能正确解密还原
**Validates: Requirements 1.4**

### Property 3: 分类查询完整性
*For any* 配置分类，按分类查询返回的配置项集合应包含且仅包含该分类下的所有配置
**Validates: Requirements 2.2**

### Property 4: 配置唯一性约束
*For any* 两个配置项，如果 category 和 key 相同，则创建第二个配置时应返回错误
**Validates: Requirements 3.1**

### Property 5: 只读配置保护
*For any* is_readonly 为 true 的配置项，更新和回滚操作应被拒绝并返回错误
**Validates: Requirements 3.4, 5.4**

### Property 6: 必需配置保护
*For any* is_required 为 true 的配置项，删除操作应被拒绝并返回错误
**Validates: Requirements 3.5**

### Property 7: 变更历史完整性
*For any* 配置更新或删除操作，system_config_histories 表中应新增一条记录，包含正确的 old_value 和 new_value
**Validates: Requirements 3.6**

### Property 8: 整数验证正确性
*For any* INTEGER 类型配置和验证规则，当值不是有效整数或超出 minValue/maxValue 范围时，验证应失败
**Validates: Requirements 4.1**

### Property 9: 字符串验证正确性
*For any* STRING 类型配置和验证规则，当值不满足 minLength/maxLength/pattern/enum/format 规则时，验证应失败
**Validates: Requirements 4.4**

### Property 10: JSON 验证正确性
*For any* JSON 类型配置，当值不是有效 JSON 格式时，验证应失败
**Validates: Requirements 4.5**

### Property 11: 历史记录排序
*For any* 配置的变更历史查询，返回的记录应按 changed_at 降序排列
**Validates: Requirements 5.1**

### Property 12: 回滚值正确性
*For any* 回滚操作，执行后配置的 value 应等于指定历史记录的 old_value
**Validates: Requirements 5.2**

### Property 13: 导出加密掩码
*For any* 导出操作，is_encrypted 为 true 的配置项的 value 应显示为 "***ENCRYPTED***"
**Validates: Requirements 6.2**

### Property 14: 导入覆盖控制
*For any* 导入操作，当 overwrite 为 false 且配置已存在时，该配置应保持原值不变
**Validates: Requirements 6.3**

### Property 15: 初始化幂等性
*For any* 初始化操作，如果配置项已存在，该配置应保持原值不变，不被默认值覆盖
**Validates: Requirements 14.3**

---

## Error Handling

### 错误码定义

| 错误码 | HTTP状态码 | 说明 |
|-------|-----------|------|
| CONFIG_NOT_FOUND | 404 | 配置不存在 |
| CONFIG_ALREADY_EXISTS | 400 | 配置已存在（category+key 重复） |
| CONFIG_READONLY | 400 | 配置为只读，不能修改 |
| CONFIG_REQUIRED | 400 | 配置为必需，不能删除 |
| CONFIG_VALIDATION_FAILED | 400 | 配置值验证失败 |
| CONFIG_HISTORY_NOT_FOUND | 404 | 历史记录不存在 |
| CONFIG_IMPORT_FAILED | 400 | 配置导入失败 |

### 错误响应格式

```json
{
  "success": false,
  "error": {
    "code": "CONFIG_READONLY",
    "message": "配置为只读，不能修改"
  }
}
```

---

## Testing Strategy

### 单元测试

1. **Service 层测试**
   - 配置 CRUD 操作
   - 验证规则逻辑
   - 加密解密逻辑
   - 历史记录逻辑

2. **Handler 层测试**
   - 请求参数解析
   - 响应格式验证
   - 错误处理

### 属性测试

使用 Go 的 `testing/quick` 或 `gopter` 库进行属性测试：

1. **配置值类型一致性测试**：生成随机配置，验证存储和读取的一致性
2. **验证规则测试**：生成随机值和规则组合，验证验证逻辑的正确性
3. **历史记录测试**：执行随机操作序列，验证历史记录的完整性

### 集成测试

1. **API 端到端测试**：测试完整的 API 调用流程
2. **数据库事务测试**：测试并发操作和事务回滚
3. **租户端对接测试**：测试内部 API 的调用

### 测试框架

- 后端：Go 标准 testing 包 + testify
- 属性测试：gopter
- 前端：Vitest + Vue Test Utils
