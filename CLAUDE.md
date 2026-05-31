# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A multi-tenant live streaming e-commerce SaaS platform built with Go + Vue 3, supporting live streaming, product sales, distribution, and marketing features.

**Tech Stack:**
- Backend: Go 1.21+ / Echo / GORM / PostgreSQL 14+ / Redis 7+ / RabbitMQ
- Frontend: Vue 3 + TypeScript + Vite + Element Plus
- Mobile: uni-app (H5/mp-weixin build) + native WeChat Mini Program
- Cloud Services: Alibaba Cloud (Live Streaming, OSS, SMS)

## Repository Structure

```
├── admin-backend/          # Platform admin backend (Go, port 8080)
│   ├── cmd/admin/          # Entry point: main.go
│   ├── internal/admin/     # Handler, service, repository, router, middleware, models
│   ├── api/models/         # API models
│   ├── pkg/                # Shared packages (aliyun, database, logger, metrics, middleware, mq, etc.)
│   └── migrations/         # Database migrations
│
├── tenant-backend/         # Tenant backend (Go, port 8081)
│   ├── cmd/tenant/         # Entry point: main.go
│   ├── cmd/migrate/        # Database migration tool
│   ├── internal/tenant/    # Handler, service, repository, router, middleware, models, websocket
│   ├── api/models/         # API models
│   ├── pkg/                # Shared packages (crypto, database, logger, metrics, middleware, mq, oss, etc.)
│   ├── migrations/         # Database migrations
│   └── scripts/            # Utility scripts
│
├── frontend/
│   ├── admin-web/          # Platform admin frontend (Vue 3, port 3000)
│   ├── tenant-web/         # Tenant admin frontend (Vue 3, port 3001)
│   ├── h5-web/             # H5/Mobile frontend (uni-app, port 5174)
│   └── miniprogram/        # Native WeChat Mini Program
│
├── database/               # Database initialization and migration scripts
│   ├── init.sql            # Initial schema
│   ├── tenant_template.sql # Tenant database template
│   └── migrations/         # Migration scripts
│
├── deploy/                 # Deployment configs (Nginx, K8s, Prometheus, Grafana)
├── scripts/                # Operational scripts (backup, tenant creation, migrations)
└── docs/                   # Project documentation
```

## Development Commands

### Backend (Go)

**Admin Backend (Platform Management):**
```bash
cd admin-backend
go run cmd/admin/main.go              # Start server on :8080
go build -o admin-server cmd/admin/main.go  # Build binary
```

**Tenant Backend (Tenant Management):**
```bash
cd tenant-backend
go run cmd/tenant/main.go             # Start server on :8081
go build -o tenant-server cmd/tenant/main.go  # Build binary

# Database migrations
go run cmd/migrate/main.go            # Run migrations
```

**Testing:**
```bash
go test ./...                         # Run all tests
go test -v ./internal/tenant/service  # Run specific package tests
go test -cover ./...                  # Run with coverage
```

### Frontend (Vue 3)

**Admin Web:**
```bash
cd frontend/admin-web
npm install                           # Install dependencies
npm run dev                           # Start dev server on :3000
npm run typecheck                     # TypeScript check
npm run build                         # Build for production
npm run lint                          # Lint code
npm run test                          # Run tests with vitest
```

**Tenant Web:**
```bash
cd frontend/tenant-web
npm install
npm run dev                           # Start dev server on :3001
npm run build                         # Build for production
npm run test                          # Run tests with vitest
npm run test:watch                    # Run tests in watch mode
npm run lint                          # Lint code
```

**H5 Web (uni-app):**
```bash
cd frontend/h5-web
npm install
npm run dev:h5                        # Start H5 dev server on :5174
npm run dev:mp-weixin                 # Start WeChat mini program dev
npm run typecheck                     # TypeScript check
npm run lint                          # Lint code
npm run test                          # Run tests with vitest
npm run build:h5                      # Build H5 for production
npm run build:mp-weixin               # Build WeChat mini program
```

**Native Mini Program:**
```bash
cd frontend/miniprogram
npm install
npm run test                          # Run tests with vitest
npm run test:watch                    # Run tests in watch mode
```

### Docker

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f [service-name]

# Stop all services
docker-compose down

# Rebuild specific service
docker-compose up -d --build [service-name]
```

## Architecture Patterns

### Backend Architecture (Go)

Both `admin-backend` and `tenant-backend` follow a clean layered architecture:

**Layer Structure:**
```
Handler → Service → Repository → Database
   ↓         ↓          ↓
Middleware  Models    GORM
```

- **Handler** (`internal/*/handler/`): HTTP request handling, input validation, response formatting
- **Service** (`internal/*/service/`): Business logic, transaction management, external service integration
- **Repository** (`internal/*/repository/`): Data access layer, database queries (GORM)
- **Models** (`internal/*/models/` and `api/models/`): Data structures and domain models
- **Router** (`internal/*/router/`): Route registration and grouping
- **Middleware** (`internal/*/middleware/` and `pkg/middleware/`): Auth, logging, rate limiting, CORS

**Key Patterns:**
- JWT authentication with role-based access control (RBAC)
- Multi-tenancy: Each tenant has isolated database schema with `tenant_id` prefix
- WebSocket support for live streaming features (`internal/tenant/websocket/`)
- Message queue integration (RabbitMQ) for async processing
- Prometheus metrics for monitoring
- Structured logging with zap

### Frontend Architecture (Vue 3)

**State Management:**
- Pinia stores for global state
- Composition API with `<script setup>` syntax

**Routing:**
- Vue Router with lazy-loaded components
- Route guards for authentication

**API Integration:**
- Axios for HTTP requests
- Centralized API service modules
- Request/response interceptors for auth tokens

**UI Components:**
- Element Plus for admin/tenant web
- uni-ui for H5/mobile

## Configuration

### Environment Variables

Copy `.env.example` to `.env` and configure:

**Database:**
- `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`

**Redis:**
- `REDIS_PASSWORD`

**RabbitMQ:**
- `RABBITMQ_USER`, `RABBITMQ_PASSWORD`

**JWT:**
- `JWT_SECRET`

**Alibaba Cloud:**
- `ALIYUN_ACCESS_KEY_ID`, `ALIYUN_ACCESS_KEY_SECRET`
- `ALIYUN_LIVE_PUSH_DOMAIN`, `ALIYUN_LIVE_PLAY_DOMAIN`, `ALIYUN_LIVE_AUTH_KEY`
- `OSS_ENDPOINT`, `OSS_BUCKET`

**Payment:**
- `WECHAT_APP_ID`, `WECHAT_MCH_ID`, `WECHAT_API_KEY`

### Backend Configuration

Backend services use Viper for configuration management:
- `admin-backend/config/` and `tenant-backend/config/`
- Supports environment variables, config files, and defaults

## Database Management

### Multi-Tenancy Model

- **Platform Database**: Stores admin data, tenant metadata, global configurations
- **Tenant Databases**: Each tenant has a separate PostgreSQL schema (e.g., `tenant_<tenant_id>`)
- Template: `database/tenant_template.sql` contains the base schema for new tenants

### Migrations

**Admin Backend:**
```bash
# Migrations are in admin-backend/migrations/
# Run automatically on startup or manually via migration tool
```

**Tenant Backend:**
```bash
cd tenant-backend
go run cmd/migrate/main.go
# Migrations are in tenant-backend/migrations/
```

**Scripts:**
- `scripts/create_tenant_template.sh`: Generate tenant template from existing tenant
- `scripts/export_tenant_data.sh`: Export tenant data for backup
- `scripts/backup.sh`: Database backup script

## Key Features & Modules

### Platform Admin (admin-backend + admin-web)
- Admin user management with RBAC
- Tenant management (CRUD, approval, quota, monitoring)
- Traffic management and prepaid billing
- Alibaba Cloud Live configuration
- Operation logs and audit trails

### Tenant Management (tenant-backend + tenant-web)
- Product management (SKU, inventory, categories, brands)
- Order management (fulfillment, split/merge orders, export)
- Refund and after-sales processing
- Live streaming management (rooms, push streams, control panel, playback, robots, rewards)
- Member management (tags, groups, levels)
- Distribution system (promoters, commission, withdrawal)
- Marketing (coupons, promotions, flash sales, group buying)
- Financial management (transactions, commissions, withdrawals)
- Store decoration (visual page editor)
- Data analytics and reporting

### User-Facing (h5-web + miniprogram)
- Product browsing and search
- Shopping cart and checkout
- Order management and payment
- Live streaming viewing and interaction
- Distribution center (promoter application, commission, team, withdrawal)
- Marketing activities (flash sales, group buying)

## Payment Integration

The system supports multiple payment providers:
- **WeChat Pay**: Multi-merchant support with routing and risk control
- **Huifu Pay**: Alternative payment gateway
- **Random Amount**: Anti-fraud feature for payment verification

Payment configuration is managed per tenant with features:
- Multi-merchant account management
- Payment routing rules
- Risk control settings
- Payment callback handling

Key files:
- `tenant-backend/internal/tenant/service/payment_service.go`
- `tenant-backend/internal/tenant/service/payment_config_service.go`
- `tenant-backend/internal/tenant/service/payment_callback_service.go`
- `tenant-backend/internal/tenant/handler/payment_handler.go`

## API Documentation

After starting the backend services, access Swagger documentation:
- Platform Admin API: http://localhost:8080/swagger/index.html
- Tenant API: http://localhost:8081/swagger/index.html

## Testing

**Backend:**
- Unit tests using Go's testing package
- Property-based testing with gopter (see tenant-backend tests)
- Test coverage target: 80%+

**Frontend:**
- Admin Web, Tenant Web, H5 Web, and native Mini Program use Vitest.
- Tenant Web and Mini Program include property-based tests with fast-check.
- Run `npm run test` in the affected frontend package. Tenant Web and Mini Program also support `npm run test:watch`.

## Common Development Workflows

### Adding a New Feature to Tenant Backend

1. Define models in `internal/tenant/models/` or `api/models/`
2. Create repository methods in `internal/tenant/repository/`
3. Implement business logic in `internal/tenant/service/`
4. Add HTTP handlers in `internal/tenant/handler/`
5. Register routes in `internal/tenant/router/router.go`
6. Create database migration in `migrations/`
7. Update tenant template if schema changes: `database/tenant_template.sql`

### Creating a New Tenant

1. Use platform admin interface to create tenant
2. System automatically creates tenant schema from template
3. Tenant can configure their store settings and start using the system

### Debugging Live Streaming Issues

- Check Alibaba Cloud Live configuration in platform admin
- Verify push/play URLs are generated correctly
- Check WebSocket connections in `internal/tenant/websocket/`
- Review live room status in database

### Working with Payments

- Payment configurations are tenant-specific
- Test payment flows in sandbox mode first
- Check payment logs and callbacks for debugging
- Use scripts in `scripts/` for payment-related queries and checks

## Important Notes

- **Multi-tenancy**: Always ensure tenant isolation when working with data
- **Migrations**: Test migrations on a copy of production data before applying
- **Security**: Never commit `.env` files or expose API keys
- **Performance**: Use Redis caching for frequently accessed data
- **Monitoring**: Check Prometheus metrics for system health
- **Logging**: Use structured logging (zap) with appropriate log levels
