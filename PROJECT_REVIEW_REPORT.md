# 直播电商 SaaS 平台 - 项目审查报告

> 审查日期：2026-04-07  
> 项目：多租户直播带货系统（Go + Vue 3 + uni-app）

---

## 一、项目概览

| 维度 | 说明 |
|------|------|
| **技术栈** | Go 1.21+ / Echo / GORM / PostgreSQL / Redis / RabbitMQ / Vue 3 / Element Plus / uni-app |
| **架构** | 平台管理端 (admin) + 租户端 (tenant)，前后端分离，Schema 级多租户隔离 |
| **模块** | 商品、订单、退款、直播、分销、营销、会员、财务、店铺装修、数据统计 |
| **完成度** | 后端 95-100%，前端 100%（README 自述） |

---

## 二、问题汇总（按严重级别排序）

### 🔴 严重 (Critical) — 5 个

| # | 问题 | 位置 | 建议修复 |
|---|------|------|----------|
| C1 | **GORM 服务完全缺失租户 Schema 隔离**：`StockService`, `SeckillService`, `GrouponService` 等使用 GORM 的服务未设置 `search_path`，导致所有租户数据操作在同一个 Schema 下执行，**租户数据完全混淆** | `tenant-backend/internal/tenant/service/stock_service.go` 等 | 封装 `TenantGormDB(tenantID)` 工具函数，在每次 GORM 操作前显式设置 `search_path` |
| C2 | **SQL 注入风险（Schema 拼接）**：所有 Repository 使用 `fmt.Sprintf` 将 TenantID 拼接到 SQL Schema 位置，而 `ValidateTenantID` 仅检查长度，未做正则校验 | `tenant-backend/internal/tenant/repository/*.go`、`tenant-backend/pkg/middleware/middleware.go:333` | 使用严格正则 `^[a-zA-Z0-9_]+$` 校验 TenantID；SQL 拼接前使用 `pgx.Identifier{schema}.Sanitize()` |
| C3 | **运维脚本硬编码服务器 SSH 密码**：`***REMOVED***` 等 Root 密码明文存储在 Python 脚本中 | `scripts/server_conn.py:30`、`scripts/run_migration_048.py:6`、`scripts/debug_500_errors.py:4` | **立即更换密码**；改用 SSH Key 认证，敏感信息移至环境变量或 Vault |
| C4 | **运维脚本硬编码数据库连接串**：包含云端 RDS 完整用户名 `live_user` 和密码 `***REMOVED***` | `scripts/migrate_diy_tables.go:14`、`scripts/create_tenant_template.sh:10` | 通过命令行参数或环境变量传入连接信息 |
| C5 | **`.env` 文件包含阿里云密钥**：含 `ALIYUN_LIVE_PUSH_KEY`、`ALIYUN_LIVE_PULL_KEY` 等生产凭据 | `.env`（项目根目录） | 将 `.env` 加入 `.gitignore`；轮换所有已泄露的 API Key |

---

### 🟠 高 (High) — 7 个

| # | 问题 | 位置 | 建议修复 |
|---|------|------|----------|
| H1 | **WebSocket 未认证即升级**：token 缺失或无效时仍允许 WebSocket 连接 | `tenant-backend/internal/tenant/handler/websocket_handler.go:71-79` | token 校验失败时返回 401，拒绝 Upgrade |
| H2 | **Docker 端口过度暴露**：PG(5432)、Redis(6379)、RabbitMQ(5672/15672) 全部映射到宿主机 | `docker-compose.yml:12,26,39,40` | 生产环境移除 `ports` 映射，仅允许 Docker 网络内访问 |
| H3 | **Docker 默认凭据**：`postgres/postgres`、`admin/admin123` | `docker-compose.yml:9,43` | 通过 `.env` 设置强密码 |
| H4 | **数据库初始化硬编码管理员密码** | `database/init.sql:208` | 首次启动通过环境变量注入，或强制首登修改 |
| H5 | **迁移脚本无回滚支持**：所有 SQL 迁移仅有 Up 逻辑 | `tenant-backend/migrations/*.sql` | 引入 `golang-migrate` 并编写配套 Down 脚本 |
| H6 | **运维脚本缺乏操作确认**：重置密码、删除约束等危险操作可一键执行 | `scripts/reset_admin_db.py` 等 | 增加交互式确认步骤 |
| H7 | **加密密钥明文存储** | `scripts/fix_encryption_key.py:17` | 使用配置文件加载或加密存储服务 |

---

### 🟡 中 (Medium) — 7 个

| # | 问题 | 位置 | 建议修复 |
|---|------|------|----------|
| M1 | **中间件 Panic 风险**：JWT/Tenant 中间件配置缺失时直接 panic | `tenant-backend/pkg/middleware/middleware.go:105,157,463` | 改为 `log.Error` + 返回 HTTP 500 |
| M2 | **辅助函数大量重复**：`getTenantID()` 在数十个 Handler 文件中重复定义 | `tenant-backend/internal/tenant/handler/*.go` | 提取到 `pkg/contextutil` |
| M3 | **XSS 风险（v-html 使用）**：富文本渲染未做 sanitize | `tenant-web/src/components/diy/preview/RichTextPreview.vue:3`、`tenant-web/src/views/content/AgreementConfig.vue:83` | 引入 `dompurify` 对 HTML 内容消毒 |
| M4 | **TypeScript `any` 滥用**：`catch (error: any)` 大量使用 | `admin-web/src/views/tenant/list.vue:309` 等 | 改用 `catch (error: unknown)` + 类型守卫 |
| M5 | **console.log 残留**：尤其在 RTC 和小程序模块 | `h5-web/src/pages/live/room.vue`、`miniprogram/packageLive/pages/room/index.js` | Vite 配置 `terserOptions: { compress: { drop_console: true } }` |
| M6 | **主键数据类型不一致**：系统表用 `SERIAL`，租户模板用 `VARCHAR(36)` UUID | `database/init.sql:12`、`tenant-backend/migrations/001_*.sql:6` | 统一使用 PostgreSQL `UUID` 类型 |
| M7 | **日志泄露敏感信息**：原始数据库错误可能暴露表结构 | `admin-backend/internal/admin/handler/auth_handler.go:39` 等 | 统一封装错误响应，隐藏技术细节 |

---

### 🔵 低 (Low) — 6 个

| # | 问题 | 位置 | 建议修复 |
|---|------|------|----------|
| L1 | **pgx 与 GORM 混用**增加维护成本 | 整个 tenant-backend | 核心业务统一使用一种 ORM 风格 |
| L2 | **Go 构建版本不一致**：admin 用 1.21，tenant 用 1.24 | `admin-backend/Dockerfile:2`、`tenant-backend/Dockerfile:2` | 统一为最新稳定版 |
| L3 | **前端重复 utils/api 代码**：admin-web 和 tenant-web 大量重复 | `frontend/admin-web/src/utils/`、`frontend/tenant-web/src/utils/` | 考虑 Monorepo (pnpm workspaces) 提取公共包 |
| L4 | **Element Plus 全量引入** | `admin-web/package.json`、`tenant-web/package.json` | 配置 `unplugin-auto-import` + `unplugin-vue-components` 按需引入 |
| L5 | **迁移文件命名不规范**：数字前缀和文字描述混合 | `tenant-backend/migrations/` | 统一使用 `YYYYMMDDHHMMSS_name.sql` 格式 |
| L6 | **依赖库版本较旧** | `go.mod` (pgx v5.5.1 等) | 定期执行 `go get -u` 更新 |

---

## 三、各维度评分

| 维度 | 评分 | 说明 |
|------|:----:|------|
| **项目结构** | ⭐⭐⭐⭐ | 目录划分清晰，Handler/Service/Repository 分层规范 |
| **代码质量** | ⭐⭐⭐ | 命名规范，但存在代码重复和 ORM 混用 |
| **多租户隔离** | ⭐⭐ | Schema 隔离架构正确，但 GORM 模块完全失效，存在数据混淆风险 |
| **安全性** | ⭐ | 硬编码凭据、SQL 注入风险、WebSocket 未认证——**当前最紧急的修复项** |
| **前端质量** | ⭐⭐⭐⭐ | Composition API、TypeScript、组件拆分均符合最佳实践 |
| **部署运维** | ⭐⭐⭐ | Dockerfile 最佳实践，但端口暴露和默认密码需加固 |
| **测试覆盖** | ⭐⭐ | 存在部分单元测试和属性测试，但核心业务集成测试不足 |

---

## 四、优先修复建议

### 立即处理（P0）
1. **更换所有已泄露的密码和密钥**（服务器 SSH、数据库、阿里云 API Key）
2. **将 `.env` 加入 `.gitignore`**，从 Git 历史中清除敏感文件
3. **修复 GORM 租户隔离缺失**，确保所有数据库操作都在正确的 Schema 下执行
4. **加强 TenantID 校验**，使用严格正则 + `pgx.Identifier` 转义

### 短期修复（P1，1-2 周）
5. WebSocket 连接鉴权
6. Docker Compose 生产配置加固（移除端口暴露、设置强密码）
7. 迁移脚本增加回滚支持
8. 运维脚本清理硬编码凭据

### 中期改进（P2，1-2 月）
9. 引入 `dompurify` 解决 XSS 风险
10. 统一数据库 ORM 风格
11. 前端 Monorepo 改造
12. 补充核心业务集成测试

---

## 五、亮点

- **架构设计合理**：Handler/Service/Repository 分层清晰，依赖注入规范
- **前端技术栈现代**：全面使用 Vue 3 Composition API + TypeScript + Vite
- **Dockerfile 最佳实践**：多阶段构建、非 root 用户、健康检查
- **功能完整度高**：覆盖了直播电商的主要业务场景
- **错误链传播**：Go 后端使用 `fmt.Errorf("%w", err)` 保持错误链
