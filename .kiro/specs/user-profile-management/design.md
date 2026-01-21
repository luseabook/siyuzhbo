# Design Document: User Profile Management

## Overview

本设计文档描述用户资料管理功能的技术实现方案。该功能允许用户通过小程序/H5端获取和更新自己的个人资料信息。

功能基于现有的 Member 模型和多租户架构，新增专门的用户端 Service 和 Handler 来处理用户自助操作。

## Architecture

```
┌─────────────────┐     ┌──────────────────────┐     ┌─────────────────────┐
│   User Client   │────▶│  UserProfileHandler  │────▶│  UserProfileService │
│  (Mini/H5)      │     │  (HTTP Layer)        │     │  (Business Logic)   │
└─────────────────┘     └──────────────────────┘     └─────────────────────┘
                                                              │
                                                              ▼
                                                     ┌─────────────────────┐
                                                     │  MemberRepository   │
                                                     │  (Data Access)      │
                                                     └─────────────────────┘
                                                              │
                                                              ▼
                                                     ┌─────────────────────┐
                                                     │  PostgreSQL         │
                                                     │  (Tenant Schema)    │
                                                     └─────────────────────┘
```

### 请求流程

1. 用户请求经过 `UserAuthMiddleware` 验证 JWT Token
2. `TenantMiddleware` 提取租户上下文
3. `UserProfileHandler` 处理 HTTP 请求
4. `UserProfileService` 执行业务逻辑
5. `MemberRepository` 访问数据库

## Components and Interfaces

### UserProfileService

**文件**: `tenant-backend/internal/tenant/service/user_profile_service.go`

```go
type UserProfileService struct {
    db  *database.PostgresPool
    log *logger.Logger
}

// GetProfile 获取用户资料
// 从 ctx.Value("tenant_schema") 获取租户 schema
func (s *UserProfileService) GetProfile(ctx context.Context, userID string) (*UserProfileResponse, error)

// UpdateProfile 更新用户资料
func (s *UserProfileService) UpdateProfile(ctx context.Context, userID string, req *UpdateUserProfileRequest) (*UserProfileResponse, error)
```

**注意**: 请求/响应模型定义在同一文件中，遵循 user_address_service.go 的模式。

### UserProfileHandler

**文件**: `tenant-backend/internal/tenant/handler/user_profile_handler.go`

```go
type UserProfileHandler struct {
    service *service.UserProfileService
}

// GetProfile GET /api/v1/user/profile
// 返回格式: {"code": 0, "data": {...}}
func (h *UserProfileHandler) GetProfile(c echo.Context) error

// UpdateProfile PUT /api/v1/user/profile
// 返回格式: {"code": 0, "message": "success", "data": {...}}
func (h *UserProfileHandler) UpdateProfile(c echo.Context) error
```

### API Endpoints

| Method | Path | Description | Auth Required |
|--------|------|-------------|---------------|
| GET | /api/v1/user/profile | 获取用户资料 | Yes |
| PUT | /api/v1/user/profile | 更新用户资料 | Yes |

## Data Models

数据模型定义在 `user_profile_service.go` 文件中，遵循项目现有模式。

### UserProfileResponse

用于返回用户资料的响应模型：

```go
type UserProfileResponse struct {
    ID        string    `json:"id"`
    Nickname  string    `json:"nickname"`
    Avatar    string    `json:"avatar"`
    Phone     string    `json:"phone"`
    Gender    int       `json:"gender"`      // 0: unknown, 1: male, 2: female
    Level     string    `json:"level"`       // 会员等级
    CreatedAt time.Time `json:"created_at"`  // 注册时间
}
```

### UpdateUserProfileRequest

用于更新用户资料的请求模型：

```go
type UpdateUserProfileRequest struct {
    Nickname *string `json:"nickname"`
    Avatar   *string `json:"avatar"`
    Gender   *int    `json:"gender"`
}
```

### API 响应格式

遵循项目统一响应格式：

```json
// 成功响应
{"code": 0, "data": {...}}

// 成功响应（带消息）
{"code": 0, "message": "success", "data": {...}}

// 错误响应
{"code": 1, "message": "error description"}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Profile retrieval returns complete data
*For any* valid user ID and tenant ID, when GetProfile is called, the response SHALL contain all required fields (id, nickname, avatar, phone, gender, level, created_at) matching the stored member data.
**Validates: Requirements 1.1, 1.4**

### Property 2: Profile update round-trip consistency
*For any* valid profile update request, after UpdateProfile is called successfully, a subsequent GetProfile call SHALL return data that reflects all the changes made in the update request.
**Validates: Requirements 2.1, 2.5**

### Property 3: Invalid avatar URL rejection
*For any* string that is not a valid URL format, when submitted as avatar in UpdateProfile, the service SHALL reject the request with a validation error.
**Validates: Requirements 2.4**

### Property 4: Tenant isolation
*For any* two users in different tenants, when User A requests their profile, the service SHALL never return or modify data belonging to User B's tenant.
**Validates: Requirements 3.1, 3.2**

## Error Handling

| Error Code | HTTP Status | Description |
|------------|-------------|-------------|
| UNAUTHORIZED | 401 | 未提供或无效的认证令牌 |
| BAD_REQUEST | 400 | 请求参数验证失败 |
| NOT_FOUND | 404 | 用户不存在 |
| INTERNAL_ERROR | 500 | 服务器内部错误 |

### 验证规则

- **nickname**: 非空，最大50字符
- **avatar**: 可选，必须是有效URL格式
- **gender**: 可选，值为 0/1/2

## Testing Strategy

### Unit Tests

- 测试 `UserProfileService.GetProfile` 返回正确的用户数据
- 测试 `UserProfileService.UpdateProfile` 正确更新数据
- 测试输入验证（空昵称、超长昵称、无效URL）
- 测试未找到用户时返回正确错误

### Property-Based Tests

使用 Go 的 `testing/quick` 或 `gopter` 库进行属性测试：

1. **Profile Round-Trip Property**: 生成随机有效的更新请求，验证更新后获取的数据与请求一致
2. **Tenant Isolation Property**: 生成多租户场景，验证跨租户访问被正确阻止
3. **Invalid Input Rejection Property**: 生成无效输入，验证全部被正确拒绝

### Integration Tests

- 测试完整的 HTTP 请求/响应流程
- 测试认证中间件集成
- 测试多租户隔离

