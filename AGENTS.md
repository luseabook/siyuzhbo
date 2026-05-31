# AGENTS.md

This file provides guidance for AI coding agents working in this multi-tenant live streaming e-commerce SaaS platform.

## Project Overview

**Tech Stack:**
- Backend: Go 1.21+ / Echo / GORM / PostgreSQL 14+ / Redis 7+ / RabbitMQ
- Frontend: Vue 3 + TypeScript + Vite + Element Plus
- Mobile: uni-app (H5/mp-weixin build) + native WeChat Mini Program

**Architecture:**
- `admin-backend/` - Platform admin backend (Go, port 8080)
- `tenant-backend/` - Tenant backend (Go, port 8081)
- `frontend/admin-web/` - Platform admin frontend (Vue 3, port 3000)
- `frontend/tenant-web/` - Tenant admin frontend (Vue 3, port 3001)
- `frontend/h5-web/` - H5/Mobile frontend (uni-app, port 5174)
- `frontend/miniprogram/` - Native WeChat Mini Program

---

## Build, Lint, and Test Commands

### Backend (Go)

**Admin Backend:**
```bash
cd admin-backend
go run cmd/admin/main.go              # Start server on :8080
go build -o admin-server cmd/admin/main.go  # Build binary
go test ./...                         # Run all tests
go test -v ./internal/admin/service   # Run specific package tests
go test -cover ./...                  # Run with coverage
```

**Tenant Backend:**
```bash
cd tenant-backend
go run cmd/tenant/main.go             # Start server on :8081
go build -o tenant-server cmd/tenant/main.go  # Build binary
go test ./...                         # Run all tests
go test -v ./internal/tenant/service -run TestCommissionPolicyService  # Run single test
go test -cover ./internal/tenant/...  # Run with coverage
```

**Database Migrations:**
```bash
cd tenant-backend
go run cmd/migrate/main.go            # Run migrations
```

### Frontend (Vue 3)

**Admin Web:**
```bash
cd frontend/admin-web
npm install                           # Install dependencies
npm run dev                           # Start dev server on :3000
npm run typecheck                     # TypeScript check
npm run build                         # Build for production
npm run test                          # Run tests with vitest
npm run lint                          # Lint and fix code
```

**Tenant Web:**
```bash
cd frontend/tenant-web
npm install
npm run dev                           # Start dev server on :3001
npm run build                         # Build for production
npm run test                          # Run tests with vitest
npm run test:watch                    # Run tests in watch mode
npm run lint                          # Lint and fix code
```

**H5 Web (uni-app):**
```bash
cd frontend/h5-web
npm install
npm run dev:h5                        # Start H5 dev server on :5174
npm run dev:mp-weixin                 # Start WeChat mini program dev
npm run typecheck                     # TypeScript check
npm run lint                          # Lint and fix code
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

---

## Go Backend Code Style

### Architecture Pattern

Follow clean layered architecture:
```
Handler → Service → Repository → Database
```

- **Handler** (`internal/*/handler/`): HTTP request handling, input validation, response formatting
- **Service** (`internal/*/service/`): Business logic, transaction management
- **Repository** (`internal/*/repository/`): Data access layer, database queries (GORM)
- **Models** (`internal/*/models/` and `api/models/`): Data structures

### Import Organization

Group imports in this order (separated by blank lines):
```go
import (
    // 1. Standard library
    "context"
    "fmt"
    "time"

    // 2. Internal packages (project-specific)
    "live-commerce-tenant/api/models"
    "live-commerce-tenant/internal/tenant/repository"
    "live-commerce-tenant/pkg/database"

    // 3. External packages (third-party)
    "github.com/labstack/echo/v4"
    "github.com/google/uuid"
)
```

### Naming Conventions

- **Packages**: lowercase, single word (e.g., `handler`, `service`, `repository`)
- **Structs**: PascalCase (e.g., `ProductService`, `ProductHandler`)
- **Interfaces**: PascalCase, often with `-er` suffix (e.g., `ProductRepository`)
- **Functions/Methods**: PascalCase for exported, camelCase for unexported
- **Variables**: camelCase (e.g., `tenantID`, `productService`)
- **Constants**: PascalCase or UPPER_SNAKE_CASE for package-level

### Error Handling

**Define sentinel errors at package level:**
```go
var (
    ErrProductNotFound      = errors.New("product not found")
    ErrProductAlreadyExists = errors.New("product with this name already exists")
    ErrInsufficientStock    = errors.New("insufficient stock")
)
```

**Return errors, don't panic:**
```go
func (s *ProductService) Create(ctx context.Context, tenantID string, req *models.CreateProductRequest) (*models.Product, error) {
    if err := s.repo.Create(ctx, tenantID, product); err != nil {
        return nil, err  // Return error, let caller handle
    }
    return product, nil
}
```

**Handle errors in handlers with appropriate HTTP status:**
```go
func (h *ProductHandler) Create(c echo.Context) error {
    product, err := h.productService.Create(c.Request().Context(), tenantID, &req)
    if err != nil {
        if err == repository.ErrProductAlreadyExists {
            return echo.NewHTTPError(http.StatusConflict, "product with this name already exists")
        }
        return echo.NewHTTPError(http.StatusInternalServerError, "failed to create product")
    }
    return c.JSON(http.StatusCreated, product)
}
```

### Multi-Tenancy

**Always use tenant-scoped schemas:**
```go
schema := database.GetSchemaName(tenantID)
query := fmt.Sprintf(`SELECT * FROM %s.products WHERE id = $1`, schema)
```

**Extract tenant ID from context in handlers:**
```go
tenantID := getTenantID(c)
if tenantID == "" {
    return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
}
```

### Testing

- Use table-driven tests for multiple scenarios
- Property-based testing with `gopter` for complex logic
- Mock external dependencies
- Test file naming: `*_test.go` (e.g., `product_service_test.go`)
- Property test naming: `*_property_test.go`

---

## Vue 3 Frontend Code Style

### Component Structure

Use `<script setup>` with Composition API:
```vue
<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { productApi } from '@/api/product'

// Props
interface Props {
  productId: string
}
const props = defineProps<Props>()

// State
const loading = ref(false)
const product = ref<Product | null>(null)

// Computed
const displayPrice = computed(() => {
  return product.value ? `¥${product.value.price}` : '-'
})

// Methods
const fetchProduct = async () => {
  loading.value = true
  try {
    product.value = await productApi.getById(props.productId)
  } catch (error) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

// Lifecycle
onMounted(() => {
  fetchProduct()
})
</script>

<template>
  <div v-loading="loading">
    <h2>{{ product?.name }}</h2>
    <p>{{ displayPrice }}</p>
  </div>
</template>

<style scoped>
/* Component-specific styles */
</style>
```

### TypeScript Usage

**Define interfaces for API requests/responses:**
```typescript
export interface Product {
  id: string
  name: string
  price: number
  stock: number
  status: ProductStatus
}

export interface CreateProductRequest {
  name: string
  price: number
  stock: number
}

export type ProductStatus = 'draft' | 'on_sale' | 'off_sale'
```

**Use strict typing, avoid `any`:**
```typescript
// Good
const products = ref<Product[]>([])

// Bad
const products = ref<any>([])
```

### Import Organization

Group imports in this order:
```typescript
// 1. Vue core
import { ref, computed, onMounted } from 'vue'

// 2. Third-party libraries
import { ElMessage, ElMessageBox } from 'element-plus'

// 3. Internal modules (@ alias)
import { productApi } from '@/api/product'
import { useUserStore } from '@/store/user'
import type { Product } from '@/types/product'
```

### API Service Organization

**Centralized API modules in `src/api/`:**
```typescript
// src/api/product.ts
import request from './request'

export interface Product {
  id: string
  name: string
  price: number
}

export const productApi = {
  getById(id: string) {
    return request.get<any, Product>(`/operator/products/${id}`)
  },
  
  create(data: CreateProductRequest) {
    return request.post<any, Product>('/operator/products', data)
  },
  
  update(id: string, data: UpdateProductRequest) {
    return request.put<any, Product>(`/operator/products/${id}`, data)
  }
}
```

### Error Handling

**Use try-catch with user-friendly messages:**
```typescript
const handleSubmit = async () => {
  try {
    await productApi.create(formData)
    ElMessage.success('创建成功')
    router.push('/products')
  } catch (error) {
    ElMessage.error('创建失败，请重试')
    console.error('Failed to create product:', error)
  }
}
```

### Naming Conventions

- **Components**: PascalCase (e.g., `ProductList.vue`, `UserProfile.vue`)
- **Composables**: camelCase with `use` prefix (e.g., `useProduct.ts`, `useAuth.ts`)
- **API modules**: camelCase (e.g., `productApi`, `orderApi`)
- **Variables/Functions**: camelCase (e.g., `productList`, `fetchProducts`)
- **Constants**: UPPER_SNAKE_CASE (e.g., `API_BASE_URL`, `MAX_RETRY_COUNT`)

---

## Common Patterns

### Multi-Tenancy in Backend

Every database query must be tenant-scoped:
```go
schema := database.GetSchemaName(tenantID)
query := fmt.Sprintf(`SELECT * FROM %s.products WHERE id = $1`, schema)
```

### JWT Authentication

**Backend middleware extracts tenant from JWT:**
```go
// Middleware sets tenant_id in context
func TenantMiddleware() echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            // Extract tenant_id from JWT claims
            c.Set("tenant_id", tenantID)
            return next(c)
        }
    }
}
```

**Frontend stores token in localStorage:**
```typescript
// After login
localStorage.setItem('tenant_token', response.token)

// Request interceptor adds token
config.headers.Authorization = `Bearer ${token}`
```

### Database Migrations

- Migrations in `migrations/` directory
- Filename format: `YYYYMMDDHHMMSS_description.sql`
- Always include both `up` and `down` migrations
- Test migrations on copy of production data first

---

## Important Notes

- **Never commit `.env` files** - use `.env.example` as template
- **Multi-tenancy is critical** - always ensure tenant isolation
- **No type suppression** - never use `as any`, `@ts-ignore`, or `@ts-expect-error`
- **Structured logging** - use zap logger with appropriate fields
- **Error handling** - return errors, don't panic; handle gracefully in UI
- **Testing** - aim for 80%+ coverage, especially for business logic
- **API documentation** - Swagger available at `/swagger/index.html`
- **Performance** - use Redis caching for frequently accessed data
- **Security** - validate all inputs, sanitize outputs, use parameterized queries

---

## Verification Before Completion

Before marking any task complete:

1. **Backend changes:**
   - Run `go test ./...` in affected packages
   - Check for compilation errors
   - Verify multi-tenancy is maintained

2. **Frontend changes:**
   - Run `npm run lint` to check code style
   - Run `npm run test` if tests exist
   - Verify TypeScript compilation with `npm run build`

3. **Database changes:**
   - Test migrations on development database
   - Update `database/tenant_template.sql` if schema changes
   - Document breaking changes

---

## Resources

- **API Docs**: http://localhost:8080/swagger (admin), http://localhost:8081/swagger (tenant)
- **Project Docs**: See `docs/` directory for detailed documentation
- **CLAUDE.md**: Additional context for AI agents
