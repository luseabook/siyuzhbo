# 直播电商SaaS平台

基于 Go + Vue 3 的私域直播带货系统，支持多租户、直播带货、分销推广等功能。

## 项目结构

```
├── admin-backend/          # 平台管理端后端 (Go + Echo)
├── tenant-backend/         # 租户端后端 (Go + Echo)
├── frontend/
│   ├── admin-web/          # 平台管理端前端 (Vue 3 + Element Plus)
│   ├── tenant-web/         # 租户管理端前端 (Vue 3 + Element Plus)
│   ├── h5-web/             # H5/多端用户前端 (uni-app + Vue 3)
│   └── miniprogram/        # 原生微信小程序端
├── database/               # 数据库脚本
├── deploy/                 # 部署配置 (Nginx, K8s, Prometheus, Grafana)
├── docs/                   # 项目文档
└── scripts/                # 运维脚本
```

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端框架 | Go 1.21+ / Echo / GORM |
| 前端框架 | Vue 3 + TypeScript + Vite |
| UI组件库 | Element Plus (管理端) / uni-ui、Vant Weapp (用户端) |
| 数据库 | PostgreSQL 14+ |
| 缓存 | Redis 7+ |
| 消息队列 | RabbitMQ |
| 对象存储 | 阿里云OSS |
| 直播服务 | 阿里云直播 |

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- PostgreSQL 14+
- Redis 7+
- RabbitMQ 3.x
- Docker / Docker Compose（本地基础设施或生产部署）

### 配置环境变量

```bash
cp .env.example .env
# 编辑 .env 文件配置数据库、Redis等连接信息
```

### 启动本地基础设施

本地开发推荐只用 Compose 启动依赖服务，应用服务仍在本机运行，日志和调试更直接：

```bash
docker compose up -d postgres redis rabbitmq
```

### 启动后端

```bash
# 平台管理端 (端口 8080)
cd admin-backend
go run cmd/admin/main.go

# 租户端 (端口 8081)
cd tenant-backend
go run cmd/migrate/main.go   # 首次启动或有迁移时执行
go run cmd/tenant/main.go
```

### 启动前端

```bash
# 平台管理端 (端口 3000)
cd frontend/admin-web
npm install && npm run dev

# 租户管理端 (端口 3001)
cd frontend/tenant-web
npm install && npm run dev

# H5用户端 (端口 5174)
cd frontend/h5-web
npm install && npm run dev:h5

# 原生微信小程序端测试
cd frontend/miniprogram
npm install && npm run test
```

原生小程序需要用微信开发者工具打开 `frontend/miniprogram` 上传体验版或提交审核。

## 部署方式

当前仓库支持三种部署入口，按场景选择：

| 场景 | 入口 | 说明 |
|------|------|------|
| 本地开发 | `docker compose up -d postgres redis rabbitmq` + 本机运行 Go/Vite | 推荐日常开发，便于调试 |
| 单机生产 | `docker-compose.prod.yml` | Nginx 暴露 80/443，后端和依赖服务仅内网访问 |
| K8s/托管资源 | `deploy/k8s/` + `DEPLOYMENT_GUIDE.md` | 适合多实例、SLB、RDS、托管 Redis/RabbitMQ |

### 单机生产部署

```bash
# 1. 配置生产环境变量，必须填强密码和密钥
cp .env.example .env

# 2. 构建前端静态资源
cd frontend/admin-web && npm install && npm run build
cd ../tenant-web && npm install && npm run build
cd ../h5-web && npm install && npm run build:h5
cp -R dist/build/h5/. dist/
cd ../..

# 3. 启动生产栈
docker compose -f docker-compose.prod.yml up -d --build
```

生产 Compose 使用 `deploy/nginx-production.conf`，会挂载：

- `frontend/admin-web/dist` 到管理端静态目录
- `frontend/tenant-web/dist` 到租户管理端静态目录
- `frontend/h5-web/dist` 到 H5 静态目录（`npm run build:h5` 默认产物在 `dist/build/h5`，所以上面会先同步到 `dist` 根目录）
- `deploy/ssl` 到 Nginx 证书目录

如果只做本地联调，可以使用默认 `docker-compose.yml`；它面向开发环境，直接暴露 PostgreSQL、Redis、RabbitMQ 端口，并把后端端口绑定到 `127.0.0.1`。

## 功能模块

### 平台管理端 (Admin)

| 模块 | 功能 |
|------|------|
| 管理员管理 | 管理员CRUD、密码管理、角色分配 |
| 角色权限 | 角色CRUD、权限树、权限分配 |
| 租户管理 | 租户CRUD、审核、启用/禁用、配额管理、监控 |
| 运营人员 | 租户运营人员管理、密码重置 |
| 流量管理 | 流量购买、分配、调整、消费记录 |
| 预付费管理 | 充值、余额查询、告警 |
| 密钥配置 | 阿里云直播配置、推流URL生成 |
| 日志管理 | 操作日志、登录日志 |

### 租户管理端 (Tenant)

| 模块 | 功能 |
|------|------|
| 商品管理 | 商品CRUD、上下架、SKU、库存、分类、品牌、标签、规格模板 |
| 订单管理 | 订单列表、详情、发货、拆单、合单、打印、导出 |
| 退款售后 | 退款审核、售后处理、换货发货 |
| 直播管理 | 直播间CRUD、推流管理、中控台、回放、机器人、观看奖励 |
| 会员管理 | 会员CRUD、标签、分组、等级 |
| 分销推广 | 推广员管理、等级配置、佣金结算、提现审核 |
| 营销中心 | 优惠券、促销活动、秒杀、拼团 |
| 财务管理 | 资金流水、佣金管理、提现管理 |
| 消息管理 | 站内信、订阅消息、短信模板 |
| 店铺装修 | 可视化页面编辑器 |
| 数据统计 | 销售统计、用户统计、直播统计 |
| 系统设置 | 店铺配置、支付配置、功能开关 |

### H5/原生小程序端 (User)

| 模块 | 功能 |
|------|------|
| 首页 | 动态装修、轮播、分类导航 |
| 商品 | 列表、详情、搜索、分类 |
| 购物车 | 添加、修改、删除、结算 |
| 订单 | 下单、支付、列表、详情、退款、评价 |
| 直播 | 列表、观看、互动、商品、回放 |
| 个人中心 | 资料、地址、收藏、优惠券 |
| 分销中心 | 推广员申请、佣金、团队、提现 |
| 营销活动 | 秒杀、拼团 |

小程序提审时需要开启 `review_mode=true`。审核模式会隐藏直播、分销、营销敏感能力，以及独立视频播放入口和商品视频内容。提审细节见 [小程序设计文档](docs/小程序设计文档.md#81-小程序审核)。

## API文档

后端服务启动后访问：
- 平台管理端: http://localhost:8080/swagger/index.html
- 租户端: http://localhost:8081/swagger/index.html

## 项目文档

| 文档 | 说明 |
|------|------|
| [部署指南](DEPLOYMENT_GUIDE.md) | 生产部署架构、阿里云托管资源和扩容方案 |
| [部署步骤](DEPLOYMENT_STEPS.md) | 支付配置优化相关部署步骤 |
| [汇付部署指南](DEPLOYMENT_GUIDE_HUIFU.md) | 汇付支付接入和部署说明 |
| [API概览](docs/API概览.md) | 管理端、租户端和用户端 API 总览 |
| [系统配置](docs/系统配置.md) | 系统配置项和配置页面说明 |
| [系统功能列表](docs/系统功能列表.md) | 按代码路由和页面整理的功能清单 |
| [租户端单机部署教程](docs/租户端单机部署教程.md) | 单租户/单机部署步骤 |
| [管理端独立部署教程](docs/管理端独立部署教程.md) | 管理端独立部署步骤 |
| [独立部署弹性伸缩完整教程](docs/独立部署弹性伸缩完整教程.md) | 弹性伸缩与多实例部署 |
| [微信支付](docs/微信支付.md) | 微信支付配置和接入流程 |
| [汇付退款](docs/汇付退款.md) | 汇付退款流程说明 |
| [汇付微信客诉API](docs/汇付微信客诉api.md) | 汇付微信客诉接口说明 |
| [小程序设计文档](docs/小程序设计文档.md) | H5/小程序技术设计 |
| [租户独立小程序改造方案](docs/租户独立小程序改造方案.md) | 租户独立小程序改造思路 |
| [CDN配置指南](docs/cdn-configuration-guide.md) | 阿里云CDN配置 |
| [灾难恢复指南](docs/disaster-recovery-guide.md) | 数据备份与恢复 |
| [WebSocket测试指南](docs/websocket-testing-guide.md) | 直播 WebSocket 场景测试 |
| [推流日志与流量设计](docs/push_log_traffic_design.md) | 推流日志和流量扣减设计 |
| [安全测试说明](tests/SECURITY_TESTS.md) | 安全回归测试和密钥检查 |

## 当前代码状态

| 模块 | 当前状态 | 仍需完善 |
|------|----------|----------|
| 平台管理后端 | 主体功能可用 | 继续补齐边界测试和运维告警 |
| 租户管理后端 | 主体业务链路可用 | 短信验证码校验、统计导出、优惠券领取记录、佣金回滚、部分 CRMEB 兼容接口仍是 TODO/占位 |
| 平台管理前端 | 主体页面可用 | 流量看板部分指标仍使用模拟数据 |
| 租户管理前端 | 主体页面可用 | 统计导出、流量充值/购买、部分功能开关和 DIY 图片上传仍显示“开发中” |
| H5/小程序前端 | 主体页面和审核模式已覆盖 | 微信 OAuth 配置、客服/物流、售后入口、再买一单/删单、直播提醒、OSS 图片上传等仍有占位逻辑 |

### 代码侧已知待完善点

- 用户手机号登录接口存在，但短信发送和验证码校验还未接入真实短信服务。
- 退款流程已有审核和微信退款执行入口，佣金回滚相关仓储逻辑仍为占位。
- 商品/用户/销售统计页面已有展示，部分导出接口和前端导出按钮还未完成。
- 推流状态监控目前主要按推流地址有效期模拟状态，真实流状态回调和日志查询还需要补齐。
- 客诉通知当前只记录日志，实际 WebSocket/推送通知通道还未接入。

## 部署架构

```
                          ┌──────────────────┐
                          │ Nginx / SLB / CDN │
                          └─────────┬────────┘
                 ┌──────────────────┼──────────────────┐
                 │                  │                  │
          ┌──────▼──────┐   ┌───────▼──────┐   ┌───────▼──────┐
          │ Admin Web   │   │ Tenant Web   │   │ H5 Web        │
          │ /admin      │   │ /tenant      │   │ / 或独立域名  │
          └──────┬──────┘   └───────┬──────┘   └───────┬──────┘
                 │                  │                  │
          ┌──────▼──────┐   ┌───────▼──────────────────▼──────┐
          │Admin Backend│   │ Tenant Backend                   │
          │ Go :8080    │   │ Go :8081                         │
          └──────┬──────┘   └───────┬──────────────────────────┘
                 │                  │
                 └──────────┬───────┘
                            │
       ┌────────────────────┼────────────────────┐
       │                    │                    │
┌──────▼──────┐      ┌──────▼──────┐      ┌──────▼──────┐
│ PostgreSQL  │      │ Redis       │      │ RabbitMQ    │
│ 14+/15      │      │ 7.x         │      │ 3.x         │
└─────────────┘      └─────────────┘      └─────────────┘

原生微信小程序不由 Nginx 托管静态页面。它通过微信开发者工具上传包，运行时访问租户端 API。
```

## License

MIT
