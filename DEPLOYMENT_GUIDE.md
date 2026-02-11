# SaaS 系统部署指南 - 低成本高效方案

**目标**: 最小化运维成本和时间成本，实现自动化部署和监控

**适用场景**: 初创团队、中小型 SaaS 平台

---

## 📋 目录

1. [部署架构选择](#部署架构选择)
2. [推荐方案：阿里云托管服务](#推荐方案阿里云托管服务)
3. [快速部署（30分钟上线）](#快速部署30分钟上线)
4. [生产环境部署](#生产环境部署)
5. [成本估算](#成本估算)
6. [监控和告警](#监控和告警)
7. [备份和恢复](#备份和恢复)
8. [扩容方案](#扩容方案)

---

## 部署架构选择

### 方案对比

| 方案 | 月成本 | 运维时间 | 可靠性 | 推荐度 |
|------|--------|----------|--------|--------|
| **阿里云托管服务** | ¥800-2000 | 2小时/月 | ⭐⭐⭐⭐⭐ | ✅ 强烈推荐 |
| Docker Compose 单机 | ¥300-500 | 10小时/月 | ⭐⭐⭐ | ⚠️ 仅开发/测试 |
| Kubernetes 自建 | ¥1500-3000 | 20小时/月 | ⭐⭐⭐⭐ | ❌ 不推荐 |

### 为什么选择阿里云托管服务？

✅ **低运维成本**
- 数据库、缓存、消息队列全托管
- 自动备份、监控、告警
- 无需专职运维人员

✅ **高可靠性**
- 99.95% SLA 保证
- 自动故障转移
- 多可用区部署

✅ **弹性扩展**
- 按需付费
- 秒级扩容
- 自动负载均衡

✅ **已集成阿里云服务**
- 直播推流（已集成）
- OSS 对象存储（已集成）
- 短信服务（已集成）

---

## 推荐方案：阿里云托管服务

### 架构图

```
                    ┌─────────────────┐
                    │   阿里云 CDN    │
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │   阿里云 SLB    │
                    │  (负载均衡)      │
                    └────────┬────────┘
                             │
        ┌────────────────────┼────────────────────┐
        │                    │                    │
┌───────▼────────┐  ┌───────▼────────┐  ┌───────▼────────┐
│  ECS 实例 1    │  │  ECS 实例 2    │  │  ECS 实例 N    │
│  (应用服务器)   │  │  (应用服务器)   │  │  (应用服务器)   │
│                │  │                │  │                │
│ - admin-backend│  │ - admin-backend│  │ - admin-backend│
│ - tenant-backend│ │ - tenant-backend│ │ - tenant-backend│
│ - Nginx        │  │ - Nginx        │  │ - Nginx        │
└────────┬───────┘  └────────┬───────┘  └────────┬───────┘
         │                   │                   │
         └───────────────────┼───────────────────┘
                             │
        ┌────────────────────┼────────────────────┐
        │                    │                    │
┌───────▼────────┐  ┌───────▼────────┐  ┌───────▼────────┐
│  RDS PostgreSQL│  │  Redis 企业版  │  │  RabbitMQ 企业版│
│  (托管数据库)   │  │  (托管缓存)     │  │  (托管消息队列) │
└────────────────┘  └────────────────┘  └────────────────┘
```

### 服务清单

| 服务 | 规格 | 用途 | 月成本 |
|------|------|------|--------|
| ECS 实例 | 2核4G × 2台 | 应用服务器 | ¥200 × 2 |
| RDS PostgreSQL | 2核4G | 数据库 | ¥400 |
| Redis 企业版 | 1G 标准版 | 缓存 | ¥150 |
| RabbitMQ 企业版 | 基础版 | 消息队列 | ¥200 |
| SLB 负载均衡 | 标准型 | 流量分发 | ¥50 |
| OSS 对象存储 | 按量付费 | 文件存储 | ¥50 |
| CDN | 按量付费 | 静态资源加速 | ¥100 |
| **总计** | - | - | **¥1,350/月** |

---

## 快速部署（30分钟上线）

### 前置准备

1. **阿里云账号**
   - 注册并完成实名认证
   - 充值 ¥500（首月费用）

2. **域名备案**
   - 如果使用国内服务器，需要完成 ICP 备案
   - 备案时间：7-20 天

3. **本地环境**
   - Docker 和 Docker Compose
   - Git
   - 阿里云 CLI（可选）

### 步骤 1：创建阿里云资源（10分钟）

#### 1.1 创建 VPC 网络

```bash
# 登录阿里云控制台
# VPC -> 创建 VPC
# - 名称: live-commerce-vpc
# - 网段: 172.16.0.0/12
# - 交换机: 172.16.0.0/24 (可用区 A)
```

#### 1.2 创建 RDS PostgreSQL

```bash
# RDS -> 创建实例
# - 版本: PostgreSQL 15
# - 规格: 2核4G (pg.n2.medium.1)
# - 存储: 20GB SSD
# - 网络: live-commerce-vpc
# - 白名单: 添加 ECS 内网 IP
```

#### 1.3 创建 Redis 实例

```bash
# Redis -> 创建实例
# - 版本: Redis 7.0
# - 规格: 1GB 标准版
# - 网络: live-commerce-vpc
```

#### 1.4 创建 RabbitMQ 实例

```bash
# 消息队列 RabbitMQ -> 创建实例
# - 版本: 3.12
# - 规格: 基础版
# - 网络: live-commerce-vpc
```

#### 1.5 创建 ECS 实例

```bash
# ECS -> 创建实例
# - 镜像: Ubuntu 22.04
# - 规格: 2核4G (ecs.t6-c1m2.large)
# - 数量: 2台
# - 网络: live-commerce-vpc
# - 安全组: 开放 80, 443, 8080, 8081 端口
```

### 步骤 2：配置环境变量（5分钟）

在 ECS 实例上创建 `.env` 文件：

```bash
# SSH 登录到 ECS
ssh root@<ECS_IP>

# 克隆代码
git clone <your-repo-url> /opt/live-commerce
cd /opt/live-commerce

# 创建 .env 文件
cat > .env << 'EOF'
# 数据库配置（使用 RDS 内网地址）
DB_HOST=rm-xxxxx.mysql.rds.aliyuncs.com
DB_PORT=5432
DB_USER=live_user
DB_PASSWORD=<生成强密码>
DB_NAME=live_commerce

# Redis 配置（使用 Redis 内网地址）
REDIS_HOST=r-xxxxx.redis.rds.aliyuncs.com
REDIS_PORT=6379
REDIS_PASSWORD=<Redis密码>

# RabbitMQ 配置（使用 RabbitMQ 内网地址）
RABBITMQ_HOST=amqp-xxxxx.mq.aliyuncs.com
RABBITMQ_PORT=5672
RABBITMQ_USER=admin
RABBITMQ_PASSWORD=<RabbitMQ密码>

# JWT 密钥（生成强密钥）
JWT_SECRET=$(openssl rand -base64 32)

# 阿里云配置
ALIYUN_ACCESS_KEY_ID=<新的AccessKey>
ALIYUN_ACCESS_KEY_SECRET=<新的AccessKeySecret>
ALIYUN_LIVE_PUSH_DOMAIN=push.yourdomain.com
ALIYUN_LIVE_PLAY_DOMAIN=play.yourdomain.com
ALIYUN_LIVE_AUTH_KEY=<直播鉴权密钥>
OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com
OSS_BUCKET=live-commerce-files

# 微信支付配置
WECHAT_APP_ID=<微信AppID>
WECHAT_MCH_ID=<商户号>
WECHAT_API_KEY=<API密钥>

# 环境
GIN_MODE=release
TZ=Asia/Shanghai
EOF

# 设置文件权限
chmod 600 .env
```

### 步骤 3：初始化数据库（5分钟）

```bash
# 连接到 RDS 数据库
psql -h rm-xxxxx.mysql.rds.aliyuncs.com -U live_user -d live_commerce

# 执行初始化脚本
\i /opt/live-commerce/database/init.sql

# 应用性能优化索引
\i /opt/live-commerce/database/migrations/999_performance_optimization_indexes.sql

# 退出
\q
```

### 步骤 4：部署应用（10分钟）

#### 4.1 安装 Docker

```bash
# 安装 Docker
curl -fsSL https://get.docker.com | sh
systemctl start docker
systemctl enable docker

# 安装 Docker Compose
curl -L "https://github.com/docker/compose/releases/download/v2.24.0/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
chmod +x /usr/local/bin/docker-compose
```

#### 4.2 构建和启动服务

```bash
cd /opt/live-commerce

# 构建镜像
docker-compose build

# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f
```

#### 4.3 验证服务

```bash
# 检查服务状态
docker-compose ps

# 测试 API
curl http://localhost:8080/health  # admin-backend
curl http://localhost:8081/health  # tenant-backend

# 查看日志
docker-compose logs admin-backend
docker-compose logs tenant-backend
```

### 步骤 5：配置负载均衡（可选，生产环境必需）

```bash
# 阿里云控制台 -> SLB -> 创建负载均衡
# - 类型: 应用型负载均衡 (ALB)
# - 网络: 公网
# - 监听规则:
#   - 80 端口 -> 转发到 ECS 80 端口
#   - 443 端口 -> 转发到 ECS 443 端口（配置 SSL 证书）
```

---

## 生产环境部署

### 完整部署脚本

创建自动化部署脚本 `scripts/deploy_production.sh`：

```bash
#!/bin/bash
set -e

echo "=== 生产环境部署脚本 ==="

# 1. 拉取最新代码
echo "1. 拉取最新代码..."
cd /opt/live-commerce
git pull origin master

# 2. 备份数据库
echo "2. 备份数据库..."
./scripts/backup.sh

# 3. 应用数据库迁移
echo "3. 应用数据库迁移..."
./scripts/apply_performance_indexes.sh

# 4. 构建新镜像
echo "4. 构建新镜像..."
docker-compose build --no-cache

# 5. 滚动更新服务
echo "5. 滚动更新服务..."
docker-compose up -d --no-deps --build admin-backend
sleep 10
docker-compose up -d --no-deps --build tenant-backend

# 6. 验证服务
echo "6. 验证服务..."
curl -f http://localhost:8080/health || exit 1
curl -f http://localhost:8081/health || exit 1

# 7. 清理旧镜像
echo "7. 清理旧镜像..."
docker image prune -f

echo "=== 部署完成 ==="
```

### CI/CD 自动化部署

使用 GitHub Actions 实现自动部署：

创建 `.github/workflows/deploy.yml`：

```yaml
name: Deploy to Production

on:
  push:
    branches: [ master ]
  workflow_dispatch:

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v3

      - name: Deploy to ECS
        uses: appleboy/ssh-action@master
        with:
          host: ${{ secrets.ECS_HOST }}
          username: root
          key: ${{ secrets.SSH_PRIVATE_KEY }}
          script: |
            cd /opt/live-commerce
            ./scripts/deploy_production.sh
```

---

## 成本估算

### 初创阶段（0-1000 租户）

| 项目 | 规格 | 月成本 |
|------|------|--------|
| ECS × 2 | 2核4G | ¥400 |
| RDS PostgreSQL | 2核4G, 20GB | ¥400 |
| Redis | 1GB 标准版 | ¥150 |
| RabbitMQ | 基础版 | ¥200 |
| SLB | 标准型 | ¥50 |
| OSS | 100GB 存储 + 流量 | ¥50 |
| CDN | 100GB 流量 | ¥100 |
| **总计** | - | **¥1,350** |

### 成长阶段（1000-10000 租户）

| 项目 | 规格 | 月成本 |
|------|------|--------|
| ECS × 4 | 4核8G | ¥1,200 |
| RDS PostgreSQL | 4核8G, 100GB | ¥800 |
| Redis | 4GB 集群版 | ¥600 |
| RabbitMQ | 专业版 | ¥500 |
| SLB | 性能保障型 | ¥200 |
| OSS | 1TB 存储 + 流量 | ¥300 |
| CDN | 1TB 流量 | ¥500 |
| **总计** | - | **¥4,100** |

### 成熟阶段（10000+ 租户）

| 项目 | 规格 | 月成本 |
|------|------|--------|
| ECS × 10 | 8核16G | ¥5,000 |
| RDS PostgreSQL | 8核16G, 500GB | ¥2,000 |
| Redis | 16GB 集群版 | ¥2,000 |
| RabbitMQ | 企业版 | ¥1,500 |
| SLB | 性能保障型 | ¥500 |
| OSS | 10TB 存储 + 流量 | ¥2,000 |
| CDN | 10TB 流量 | ¥3,000 |
| **总计** | - | **¥16,000** |

### 成本优化建议

1. **使用预留实例**
   - ECS 和 RDS 购买 1 年预留实例，节省 30-40%
   - 示例：2核4G ECS 从 ¥200/月 降至 ¥140/月

2. **使用 OSS 生命周期管理**
   - 30 天后转为低频访问存储，节省 50%
   - 90 天后转为归档存储，节省 80%

3. **CDN 流量包**
   - 购买 CDN 流量包，比按量付费便宜 20-30%

4. **数据库读写分离**
   - 使用 RDS 只读实例分担查询压力
   - 成本增加 30%，性能提升 100%

---

## 监控和告警

### 使用阿里云云监控（免费）

#### 1. 配置监控指标

```bash
# 阿里云控制台 -> 云监控 -> 主机监控
# 自动监控以下指标：
# - CPU 使用率
# - 内存使用率
# - 磁盘使用率
# - 网络流量
```

#### 2. 配置告警规则

```yaml
# 告警规则示例
alerts:
  - name: CPU 使用率过高
    metric: cpu_usage
    threshold: 80%
    duration: 5分钟
    action: 发送钉钉通知

  - name: 内存使用率过高
    metric: memory_usage
    threshold: 85%
    duration: 5分钟
    action: 发送钉钉通知

  - name: 磁盘使用率过高
    metric: disk_usage
    threshold: 80%
    duration: 10分钟
    action: 发送钉钉通知

  - name: 服务不可用
    metric: http_status
    threshold: 非 200
    duration: 1分钟
    action: 发送钉钉通知 + 短信
```

#### 3. 配置钉钉告警

```bash
# 创建钉钉机器人
# 1. 钉钉群 -> 群设置 -> 智能群助手 -> 添加机器人
# 2. 选择"自定义"机器人
# 3. 复制 Webhook 地址

# 在阿里云云监控中配置
# 云监控 -> 报警服务 -> 报警联系人 -> 新建联系人
# - 类型: 钉钉机器人
# - Webhook: <钉钉机器人Webhook>
```

### 应用监控（Prometheus + Grafana）

项目已包含 Prometheus 和 Grafana 配置，部署方法：

```bash
# 部署 Prometheus 和 Grafana
cd /opt/live-commerce/deploy
docker-compose -f docker-compose.monitoring.yml up -d

# 访问 Grafana
# http://<ECS_IP>:3000
# 默认账号: admin / admin
```

---

## 备份和恢复

### 自动备份脚本

已创建备份脚本 `scripts/backup.sh`，配置自动备份：

```bash
# 添加到 crontab
crontab -e

# 每天凌晨 2 点备份
0 2 * * * /opt/live-commerce/scripts/backup.sh

# 每周日凌晨 3 点备份并上传到 OSS
0 3 * * 0 /opt/live-commerce/scripts/backup.sh && \
  ossutil cp /opt/backups/$(date +\%Y\%m\%d).sql.gz \
  oss://live-commerce-backups/database/
```

### RDS 自动备份

```bash
# 阿里云控制台 -> RDS -> 备份恢复 -> 备份设置
# - 备份周期: 每天
# - 备份时间: 02:00-03:00
# - 保留天数: 7 天
# - 日志备份: 开启
```

### 恢复流程

```bash
# 1. 从备份恢复数据库
./scripts/restore.sh /opt/backups/20260211.sql.gz

# 2. 重启服务
docker-compose restart

# 3. 验证数据
psql -h <DB_HOST> -U live_user -d live_commerce -c "SELECT COUNT(*) FROM tenants;"
```

---

## 扩容方案

### 水平扩容（增加 ECS 实例）

```bash
# 1. 创建新的 ECS 实例（使用相同配置）
# 2. 部署应用
ssh root@<NEW_ECS_IP>
git clone <repo> /opt/live-commerce
cd /opt/live-commerce
cp /path/to/.env .env
docker-compose up -d

# 3. 添加到 SLB 后端服务器组
# 阿里云控制台 -> SLB -> 后端服务器 -> 添加服务器
```

### 垂直扩容（升级实例规格）

```bash
# 1. 创建快照（备份）
# 阿里云控制台 -> ECS -> 实例 -> 创建快照

# 2. 升级实例规格
# ECS -> 实例 -> 升降配 -> 升级配置
# - 选择新规格（如 4核8G）
# - 立即生效或预约时间

# 3. 重启实例
# 实例会自动重启，服务自动恢复
```

### 数据库扩容

```bash
# RDS 支持在线扩容，无需停机
# 阿里云控制台 -> RDS -> 实例 -> 变更配置
# - 升级 CPU/内存
# - 扩展存储空间
# - 立即生效
```

---

## 常见问题

### Q1: 如何减少冷启动时间？

**A**: 使用健康检查和预热机制

```yaml
# docker-compose.yml
services:
  admin-backend:
    healthcheck:
      test: ["CMD", "wget", "--spider", "http://localhost:8080/health"]
      interval: 10s
      timeout: 5s
      retries: 3
      start_period: 30s  # 给应用 30 秒预热时间
```

### Q2: 如何处理数据库连接池耗尽？

**A**: 优化连接池配置

```go
// admin-backend/pkg/database/pool_config.go
var DefaultPoolConfig = PoolConfig{
    MaxOpenConns:    100,  // 最大连接数
    MaxIdleConns:    50,   // 空闲连接数（已优化）
    ConnMaxLifetime: 30 * time.Minute,
    ConnMaxIdleTime: 5 * time.Minute,
}
```

### Q3: 如何实现零停机部署？

**A**: 使用滚动更新

```bash
# 逐个更新实例
for instance in ecs-1 ecs-2 ecs-3; do
  ssh $instance "cd /opt/live-commerce && ./scripts/deploy_production.sh"
  sleep 30  # 等待服务稳定
done
```

### Q4: 如何监控租户数据库性能？

**A**: 使用 RDS 性能洞察

```bash
# 阿里云控制台 -> RDS -> 性能洞察
# 查看：
# - 慢查询日志
# - 锁等待
# - CPU/内存使用率
# - 连接数
```

---

## 下一步

1. ✅ 完成阿里云资源创建
2. ✅ 部署应用到 ECS
3. ✅ 配置监控和告警
4. ✅ 设置自动备份
5. ⚠️ 配置 CDN 加速静态资源
6. ⚠️ 配置 SSL 证书（Let's Encrypt 免费）
7. ⚠️ 压力测试和性能调优
8. ⚠️ 编写运维文档

---

## 附录

### A. 常用命令

```bash
# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f [service-name]

# 重启服务
docker-compose restart [service-name]

# 进入容器
docker-compose exec [service-name] sh

# 查看资源使用
docker stats

# 清理未使用的镜像
docker image prune -a -f
```

### B. 性能优化检查清单

- [ ] 应用性能优化索引（999_performance_optimization_indexes.sql）
- [ ] 启用 Redis 缓存
- [ ] 配置 CDN 加速
- [ ] 启用 Gzip 压缩
- [ ] 优化数据库连接池
- [ ] 配置 HTTP/2
- [ ] 启用浏览器缓存
- [ ] 图片压缩和 WebP 格式

### C. 安全检查清单

- [ ] 轮换暴露的阿里云凭证
- [ ] 配置 HTTPS（SSL 证书）
- [ ] 配置防火墙规则
- [ ] 启用 RDS 白名单
- [ ] 定期更新系统补丁
- [ ] 配置 WAF（Web 应用防火墙）
- [ ] 启用访问日志
- [ ] 定期安全审计

---

**文档版本**: v1.0
**最后更新**: 2026-02-11
**维护者**: DevOps Team
