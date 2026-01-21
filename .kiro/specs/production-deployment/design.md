# Design Document: Production Deployment

## Overview

本设计文档描述私域直播带货SaaS系统的生产环境部署架构。系统采用云原生架构，部署在阿里云ACK（Kubernetes）集群上，集成阿里云直播服务、OSS存储、CDN加速等云服务，实现高可用、可观测、可弹性扩展的生产部署。

### 目标架构

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              用户访问层                                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  Web浏览器   │  │  H5移动端    │  │  小程序      │  │  OBS推流     │     │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              接入层 (阿里云)                                 │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  阿里云CDN   │  │  阿里云WAF   │  │  阿里云SLB   │  │  阿里云直播  │     │
│  │  静态资源    │  │  安全防护    │  │  负载均衡    │  │  推流/拉流   │     │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                         Kubernetes集群 (ACK)                                 │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                        Ingress Controller                            │    │
│  │                    (Nginx Ingress + TLS)                            │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                    │                                         │
│  ┌──────────────────────┐  ┌──────────────────────┐                         │
│  │   admin-backend      │  │   tenant-backend     │                         │
│  │   Deployment (2-10)  │  │   Deployment (2-10)  │                         │
│  │   + HPA              │  │   + HPA              │                         │
│  └──────────────────────┘  └──────────────────────┘                         │
│                                    │                                         │
│  ┌──────────────────────┐  ┌──────────────────────┐                         │
│  │   Prometheus         │  │   Grafana            │                         │
│  │   + AlertManager     │  │   监控面板           │                         │
│  └──────────────────────┘  └──────────────────────┘                         │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              数据层 (阿里云)                                 │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  RDS PG      │  │  Redis       │  │  RocketMQ    │  │  OSS         │     │
│  │  主从高可用  │  │  Sentinel    │  │  消息队列    │  │  对象存储    │     │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Architecture

### 1. 容器化架构

采用多阶段Docker构建，最小化镜像体积：

```dockerfile
# 构建阶段
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/*/main.go

# 运行阶段
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
COPY --from=builder /app/server /server
COPY --from=builder /app/config /config
EXPOSE 8080
# 设置停止信号和超时
STOPSIGNAL SIGTERM
CMD ["/server"]
```

### 1.1 优雅关闭设计

```go
// pkg/server/graceful.go
package server

import (
    "context"
    "os"
    "os/signal"
    "syscall"
    "time"
)

// GracefulShutdown 优雅关闭配置
type GracefulShutdownConfig struct {
    ShutdownTimeout time.Duration // 关闭超时时间，默认30秒
    DrainTimeout    time.Duration // 连接排空时间，默认10秒
}

// DefaultGracefulConfig 默认配置
var DefaultGracefulConfig = GracefulShutdownConfig{
    ShutdownTimeout: 30 * time.Second,
    DrainTimeout:    10 * time.Second,
}

// GracefulServer 支持优雅关闭的服务器
type GracefulServer struct {
    server   *echo.Echo
    config   GracefulShutdownConfig
    shutdown chan struct{}
}

// Start 启动服务器并监听关闭信号
func (g *GracefulServer) Start(addr string) error {
    // 启动HTTP服务器
    go func() {
        if err := g.server.Start(addr); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Server error: %v", err)
        }
    }()

    // 监听系统信号
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    log.Info("Shutting down server...")

    // 创建关闭上下文
    ctx, cancel := context.WithTimeout(context.Background(), g.config.ShutdownTimeout)
    defer cancel()

    // 1. 停止接收新请求（从负载均衡器摘除）
    // 2. 等待现有请求完成
    // 3. 关闭数据库连接
    // 4. 关闭Redis连接
    // 5. 关闭消息队列连接

    if err := g.server.Shutdown(ctx); err != nil {
        log.Errorf("Server forced to shutdown: %v", err)
        return err
    }

    log.Info("Server exited gracefully")
    return nil
}
```

### 2. Kubernetes部署架构

```yaml
# 部署拓扑
Namespace: live-commerce
├── Deployments
│   ├── admin-backend (replicas: 2-10, HPA)
│   └── tenant-backend (replicas: 2-10, HPA)
├── Services
│   ├── admin-backend-svc (ClusterIP)
│   └── tenant-backend-svc (ClusterIP)
├── Ingress
│   └── live-commerce-ingress (TLS, path routing)
├── ConfigMaps
│   ├── app-config
│   └── nginx-config
├── Secrets
│   ├── db-credentials
│   ├── redis-credentials
│   ├── aliyun-credentials
│   └── tls-certificates
└── HorizontalPodAutoscaler
    ├── admin-backend-hpa
    └── tenant-backend-hpa
```

### 3. 阿里云直播服务架构

```
┌─────────────────────────────────────────────────────────────────┐
│                     阿里云直播服务                               │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐         │
│  │  推流域名   │    │  播放域名   │    │  录制存储   │         │
│  │  push.xxx   │    │  play.xxx   │    │  OSS Bucket │         │
│  └─────────────┘    └─────────────┘    └─────────────┘         │
│         │                  │                  │                 │
│         ▼                  ▼                  ▼                 │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐         │
│  │  URL鉴权   │    │  CDN加速    │    │  自动录制   │         │
│  │  MD5签名   │    │  HLS/FLV    │    │  回调通知   │         │
│  └─────────────┘    └─────────────┘    └─────────────┘         │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                     应用层集成                                   │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  PushStreamService                                       │    │
│  │  - GeneratePushURL(roomID, expiry) -> signedURL         │    │
│  │  - GeneratePlayURL(roomID, format) -> signedURL         │    │
│  │  - HandleStreamCallback(event) -> updateRoomStatus      │    │
│  └─────────────────────────────────────────────────────────┘    │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  LiveTrafficService                                      │    │
│  │  - RecordConsumption(tenantID, roomID, bytes)           │    │
│  │  - CheckQuota(tenantID) -> remaining                    │    │
│  │  - GenerateUsageReport(tenantID, period) -> report      │    │
│  └─────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
```

## Components and Interfaces

### 1. 容器化组件

| 组件 | 镜像 | 端口 | 资源限制 |
|------|------|------|----------|
| admin-backend | live-commerce/admin:latest | 8080 | CPU: 500m-2000m, Mem: 256Mi-1Gi |
| tenant-backend | live-commerce/tenant:latest | 8081 | CPU: 500m-2000m, Mem: 256Mi-1Gi |
| nginx | nginx:alpine | 80/443 | CPU: 100m-500m, Mem: 64Mi-256Mi |

### 2. 监控组件

| 组件 | 用途 | 配置 |
|------|------|------|
| Prometheus | 指标采集 | scrape_interval: 15s, retention: 15d |
| Grafana | 可视化 | dashboards: overview, database, redis, k8s |
| AlertManager | 告警管理 | receivers: dingtalk, email |
| Loki | 日志聚合 | retention: 30d |

### 3. 阿里云服务接口

```go
// AliyunLiveConfig 阿里云直播配置
type AliyunLiveConfig struct {
    PushDomain    string // 推流域名
    PlayDomain    string // 播放域名
    AppName       string // 应用名称
    AuthKey       string // 鉴权密钥
    AuthExpiry    int64  // 鉴权有效期(秒)
    RecordBucket  string // 录制存储桶
    CallbackURL   string // 回调地址
}

// PushStreamService 推流服务接口
type PushStreamService interface {
    // GeneratePushURL 生成推流地址
    GeneratePushURL(ctx context.Context, roomID string, expiry time.Duration) (*PushURLResult, error)
    
    // GeneratePlayURL 生成播放地址
    GeneratePlayURL(ctx context.Context, roomID string, format PlayFormat) (*PlayURLResult, error)
    
    // HandleStreamCallback 处理流状态回调
    HandleStreamCallback(ctx context.Context, event *StreamEvent) error
    
    // GetStreamStatus 获取流状态
    GetStreamStatus(ctx context.Context, roomID string) (*StreamStatus, error)
}

// MessageQueue 消息队列接口
type MessageQueue interface {
    // Publish 发布消息
    Publish(ctx context.Context, topic string, message []byte) error
    
    // Subscribe 订阅消息
    Subscribe(ctx context.Context, topic string, handler MessageHandler) error
    
    // Acknowledge 确认消息
    Acknowledge(ctx context.Context, messageID string) error
}
```

## Data Models

### 1. 直播流配置

```go
// StreamConfig 流配置
type StreamConfig struct {
    RoomID       string    `json:"room_id"`
    TenantID     string    `json:"tenant_id"`
    StreamName   string    `json:"stream_name"`
    PushURL      string    `json:"push_url"`
    PlayURLs     PlayURLs  `json:"play_urls"`
    Status       string    `json:"status"` // idle, pushing, live, ended
    StartedAt    *time.Time `json:"started_at"`
    EndedAt      *time.Time `json:"ended_at"`
    RecordingURL string    `json:"recording_url"`
}

// PlayURLs 播放地址
type PlayURLs struct {
    RTMP string `json:"rtmp"`
    FLV  string `json:"flv"`
    HLS  string `json:"hls"`
}

// StreamEvent 流事件
type StreamEvent struct {
    EventType   string    `json:"event_type"` // publish, publish_done, record_done
    StreamName  string    `json:"stream_name"`
    AppName     string    `json:"app_name"`
    Timestamp   time.Time `json:"timestamp"`
    RecordURL   string    `json:"record_url,omitempty"`
}
```

### 2. 流量计费模型

```go
// TrafficConsumption 流量消费记录
type TrafficConsumption struct {
    ID        string    `json:"id"`
    TenantID  string    `json:"tenant_id"`
    RoomID    string    `json:"room_id"`
    Bytes     int64     `json:"bytes"`
    Duration  int       `json:"duration"` // 秒
    CreatedAt time.Time `json:"created_at"`
}

// TrafficQuota 流量配额
type TrafficQuota struct {
    TenantID    string  `json:"tenant_id"`
    TotalQuota  float64 `json:"total_quota"`  // GB
    UsedQuota   float64 `json:"used_quota"`   // GB
    AlertAt     float64 `json:"alert_at"`     // 告警阈值百分比
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Environment Configuration Consistency
*For any* environment variable configuration, if the application starts successfully, then all required configuration values should be accessible and valid.
**Validates: Requirements 1.3**

### Property 2: Health Check Response Time
*For any* health check request, the response time should be less than 5 seconds and return valid health status.
**Validates: Requirements 1.5**

### Property 3: Nginx Routing Correctness
*For any* HTTP request with path prefix, the request should be routed to the correct backend service based on path matching rules.
**Validates: Requirements 2.1, 2.2, 2.3**

### Property 4: Cache Header Consistency
*For any* static file response, the Cache-Control header should be set with appropriate TTL based on file type.
**Validates: Requirements 2.5**

### Property 5: Database Connection Pool Bounds
*For any* database operation, the connection pool should maintain connections within configured min/max bounds.
**Validates: Requirements 4.1, 4.4**

### Property 6: Query Timeout Enforcement
*For any* database query, if execution exceeds timeout threshold, the query should be cancelled and error returned.
**Validates: Requirements 4.3**

### Property 7: Migration Idempotency
*For any* database migration, running it multiple times should produce the same final state without errors.
**Validates: Requirements 4.5**

### Property 8: Cache Fallback Behavior
*For any* cache operation failure, the application should fallback to database without propagating cache errors to users.
**Validates: Requirements 5.3**

### Property 9: Metrics Endpoint Completeness
*For any* metrics scrape, the endpoint should expose all required metric types (histograms, counters, gauges).
**Validates: Requirements 6.1, 6.2, 6.3, 6.4**

### Property 10: OSS File Path Organization
*For any* uploaded file, the storage path should follow the pattern: {tenant_id}/{date}/{filename}.
**Validates: Requirements 10.2**

### Property 11: Signed URL Expiry
*For any* generated signed URL, the URL should be valid for the configured expiry duration and invalid after.
**Validates: Requirements 10.3**

### Property 12: File Upload Validation
*For any* file upload, the system should reject files exceeding size limits or with invalid types.
**Validates: Requirements 10.4, 10.5**

### Property 13: Structured Log Format
*For any* log entry, the output should be valid JSON with required fields (timestamp, level, message, request_id).
**Validates: Requirements 12.1, 12.2**

### Property 14: JWT Token Validation
*For any* API request with JWT token, the system should validate signature, expiry, and claims correctly.
**Validates: Requirements 13.1**

### Property 15: Password Hashing Security
*For any* stored password, it should be hashed with bcrypt and cost factor >= 12.
**Validates: Requirements 13.3**

### Property 16: Rate Limiting Enforcement
*For any* IP address, requests exceeding rate limit should receive 429 response.
**Validates: Requirements 13.5**

### Property 17: Push URL Signing Correctness
*For any* push URL generation request, the URL should contain valid MD5 signature with correct parameters.
**Validates: Requirements 16.1, 16.2**

### Property 18: Play URL Format Support
*For any* play URL request, the system should generate URLs for all supported formats (RTMP, FLV, HLS).
**Validates: Requirements 16.5**

### Property 19: Stream Callback Processing
*For any* stream status callback, the system should update room status correctly based on event type.
**Validates: Requirements 16.3, 16.4**

### Property 20: Traffic Consumption Recording
*For any* live stream session, traffic consumption should be recorded and deducted from tenant quota.
**Validates: Requirements 19.1, 19.2**

### Property 21: Message Queue Delivery
*For any* published message, it should be delivered to subscribers at least once.
**Validates: Requirements 20.1, 20.2**

### Property 22: Message Retry Behavior
*For any* failed message processing, the system should retry with exponential backoff up to configured limit.
**Validates: Requirements 20.4**

### Property 23: Dead Letter Queue Handling
*For any* message exceeding retry limit, it should be moved to dead letter queue.
**Validates: Requirements 20.5**

### Property 24: Graceful Shutdown Completion
*For any* SIGTERM signal received, the server should complete all in-flight requests and shutdown within 30 seconds.
**Validates: Requirements 1.4**

### Property 25: Database Failover Transparency
*For any* database failover event, the application should reconnect to the new primary without manual intervention.
**Validates: Requirements 4.2**

### Property 26: Backup Integrity
*For any* backup file, restoring it should produce a database state identical to the source at backup time.
**Validates: Requirements 14.4**

### Property 27: Stream Health Monitoring Frequency
*For any* active stream, health checks should occur at least once every 30 seconds.
**Validates: Requirements 17.1**

### Property 28: Playback Generation Timeliness
*For any* ended live stream with recording enabled, playback entry should be created within 5 minutes.
**Validates: Requirements 18.1, 18.2**

## Database High Availability Design

### 1. 数据库连接池与故障转移

```go
// pkg/database/ha_postgres.go
package database

import (
    "context"
    "database/sql"
    "time"
)

// HAConfig 高可用数据库配置
type HAConfig struct {
    PrimaryDSN      string        // 主库连接串
    ReplicaDSN      string        // 从库连接串
    MaxOpenConns    int           // 最大连接数，默认100
    MaxIdleConns    int           // 最大空闲连接数
    ConnMaxLifetime time.Duration // 连接最大生命周期
    ConnMaxIdleTime time.Duration // 空闲连接最大时间
    QueryTimeout    time.Duration // 查询超时，默认30秒
    PoolTimeout     time.Duration // 连接池等待超时，默认5秒
    HealthCheckInterval time.Duration // 健康检查间隔
}

// DefaultHAConfig 默认高可用配置
var DefaultHAConfig = HAConfig{
    MaxOpenConns:    100,
    MaxIdleConns:    25,
    ConnMaxLifetime: 30 * time.Minute,
    ConnMaxIdleTime: 5 * time.Minute,
    QueryTimeout:    30 * time.Second,
    PoolTimeout:     5 * time.Second,
    HealthCheckInterval: 5 * time.Second,
}

// HADatabase 高可用数据库客户端
type HADatabase struct {
    primary  *sql.DB
    replica  *sql.DB
    config   HAConfig
    isPrimaryHealthy bool
}

// QueryWithTimeout 带超时的查询
func (db *HADatabase) QueryWithTimeout(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
    ctx, cancel := context.WithTimeout(ctx, db.config.QueryTimeout)
    defer cancel()
    
    return db.primary.QueryContext(ctx, query, args...)
}

// ReadFromReplica 从副本读取（读写分离）
func (db *HADatabase) ReadFromReplica(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
    if db.replica != nil {
        return db.replica.QueryContext(ctx, query, args...)
    }
    return db.primary.QueryContext(ctx, query, args...)
}
```

### 2. 阿里云RDS故障转移

阿里云RDS PostgreSQL高可用版自动处理主从切换，应用层配置：

```yaml
# 使用RDS代理地址，自动故障转移
database:
  # RDS代理地址（自动路由到主库）
  host: "pgm-xxx.pg.rds.aliyuncs.com"
  port: 5432
  # 连接池配置
  max_open_conns: 100
  max_idle_conns: 25
  conn_max_lifetime: "30m"
  # 超时配置
  query_timeout: "30s"
  pool_timeout: "5s"
```

## Backup and Recovery Design

### 1. 备份策略

```yaml
# 备份配置
backup:
  # 全量备份
  full_backup:
    schedule: "0 3 * * *"  # 每天凌晨3点
    retention_days: 30
    storage: "oss://backup-bucket/postgres/"
  
  # 增量备份（WAL归档）
  wal_archive:
    enabled: true
    storage: "oss://backup-bucket/wal/"
    retention_days: 7
  
  # 备份验证
  verification:
    enabled: true
    schedule: "0 6 * * 0"  # 每周日6点验证
```

### 2. 备份脚本设计

```bash
#!/bin/bash
# scripts/backup.sh

# 配置
BACKUP_DIR="/tmp/backup"
OSS_BUCKET="oss://live-commerce-backup"
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="postgres_full_${DATE}.sql.gz"

# 执行备份
pg_dump -h $DB_HOST -U $DB_USER -d $DB_NAME | gzip > ${BACKUP_DIR}/${BACKUP_FILE}

# 上传到OSS
ossutil cp ${BACKUP_DIR}/${BACKUP_FILE} ${OSS_BUCKET}/postgres/${BACKUP_FILE}

# 清理本地文件
rm -f ${BACKUP_DIR}/${BACKUP_FILE}

# 清理过期备份（保留30天）
ossutil rm ${OSS_BUCKET}/postgres/ --include "*.sql.gz" --older-than 30d -r

# 发送备份完成通知
if [ $? -eq 0 ]; then
    curl -X POST $DINGTALK_WEBHOOK -H 'Content-Type: application/json' \
        -d '{"msgtype":"text","text":{"content":"数据库备份完成: '${BACKUP_FILE}'"}}'
else
    curl -X POST $DINGTALK_WEBHOOK -H 'Content-Type: application/json' \
        -d '{"msgtype":"text","text":{"content":"数据库备份失败，请检查！"}}'
fi
```

### 3. 恢复流程

```go
// pkg/backup/recovery.go
package backup

// RecoveryPlan 恢复计划
type RecoveryPlan struct {
    TargetTime    time.Time // 目标恢复时间点
    BackupFile    string    // 全量备份文件
    WALFiles      []string  // 需要回放的WAL文件
    EstimatedTime time.Duration // 预估恢复时间
}

// RecoverySteps 恢复步骤
// 1. 停止应用服务
// 2. 从OSS下载最近的全量备份
// 3. 恢复全量备份到新实例
// 4. 应用WAL日志到目标时间点
// 5. 验证数据完整性
// 6. 切换应用连接到新实例
// 7. 启动应用服务

// RTO目标: 1小时内完成恢复
// RPO目标: 最多丢失5分钟数据（WAL归档间隔）
```

## Stream Monitoring Design

### 1. 直播流状态监控

```go
// pkg/live/monitor.go
package live

import (
    "context"
    "time"
)

// StreamMonitor 流状态监控器
type StreamMonitor struct {
    liveService  *AliyunLiveService
    alertService *AlertService
    metrics      *MetricsCollector
    interval     time.Duration // 监控间隔，默认30秒
}

// StreamHealth 流健康状态
type StreamHealth struct {
    StreamName   string    `json:"stream_name"`
    Status       string    `json:"status"`       // pushing, idle, error
    Bitrate      int64     `json:"bitrate"`      // bps
    FrameRate    float64   `json:"frame_rate"`   // fps
    ViewerCount  int       `json:"viewer_count"`
    StartTime    time.Time `json:"start_time"`
    LastCheckAt  time.Time `json:"last_check_at"`
    ErrorMessage string    `json:"error_message,omitempty"`
}

// MonitorConfig 监控配置
type MonitorConfig struct {
    CheckInterval     time.Duration // 检查间隔
    BitrateThreshold  int64         // 码率告警阈值 (bps)
    FrameRateThreshold float64      // 帧率告警阈值 (fps)
    DisconnectTimeout time.Duration // 断流告警超时
}

// DefaultMonitorConfig 默认监控配置
var DefaultMonitorConfig = MonitorConfig{
    CheckInterval:     30 * time.Second,
    BitrateThreshold:  500000,  // 500kbps
    FrameRateThreshold: 15,     // 15fps
    DisconnectTimeout: 60 * time.Second,
}

// StartMonitoring 开始监控指定流
func (m *StreamMonitor) StartMonitoring(ctx context.Context, streamName string) {
    ticker := time.NewTicker(m.interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            health, err := m.checkStreamHealth(ctx, streamName)
            if err != nil {
                m.alertService.SendAlert(AlertStreamError, streamName, err.Error())
                continue
            }

            // 记录指标
            m.metrics.RecordStreamMetrics(health)

            // 检查告警条件
            m.checkAlertConditions(health)
        }
    }
}

// checkAlertConditions 检查告警条件
func (m *StreamMonitor) checkAlertConditions(health *StreamHealth) {
    config := DefaultMonitorConfig

    // 码率过低告警
    if health.Bitrate > 0 && health.Bitrate < config.BitrateThreshold {
        m.alertService.SendAlert(AlertLowBitrate, health.StreamName, 
            fmt.Sprintf("当前码率: %d bps", health.Bitrate))
    }

    // 帧率过低告警
    if health.FrameRate > 0 && health.FrameRate < config.FrameRateThreshold {
        m.alertService.SendAlert(AlertLowFrameRate, health.StreamName,
            fmt.Sprintf("当前帧率: %.1f fps", health.FrameRate))
    }

    // 断流告警
    if health.Status == "error" || health.Status == "idle" {
        m.alertService.SendAlert(AlertStreamDisconnect, health.StreamName, health.ErrorMessage)
    }
}
```

### 2. 流指标存储

```go
// 使用Prometheus存储流指标
var (
    streamBitrate = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "live_stream_bitrate_bps",
            Help: "Current stream bitrate in bits per second",
        },
        []string{"stream_name", "tenant_id"},
    )

    streamFrameRate = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "live_stream_frame_rate",
            Help: "Current stream frame rate",
        },
        []string{"stream_name", "tenant_id"},
    )

    streamViewerCount = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "live_stream_viewer_count",
            Help: "Current viewer count",
        },
        []string{"stream_name", "tenant_id"},
    )

    streamStatus = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "live_stream_status",
            Help: "Stream status (1=pushing, 0=idle, -1=error)",
        },
        []string{"stream_name", "tenant_id"},
    )
)
```

## Error Handling

### 1. 服务级错误处理

| 错误类型 | 处理策略 | 告警级别 |
|---------|---------|---------|
| 数据库连接失败 | 重试3次，间隔1s | Critical |
| Redis连接失败 | 降级到数据库 | Warning |
| 消息队列发送失败 | 本地队列暂存，重试 | Warning |
| 阿里云API调用失败 | 重试3次，指数退避 | Warning |
| 推流URL生成失败 | 返回错误，记录日志 | Error |

### 2. 熔断降级策略

```go
// CircuitBreaker 熔断器配置
type CircuitBreakerConfig struct {
    MaxRequests   uint32        // 半开状态最大请求数
    Interval      time.Duration // 统计窗口
    Timeout       time.Duration // 熔断超时
    FailureRatio  float64       // 失败率阈值
}

// 默认配置
var DefaultCircuitBreaker = CircuitBreakerConfig{
    MaxRequests:  5,
    Interval:     10 * time.Second,
    Timeout:      60 * time.Second,
    FailureRatio: 0.5,
}
```

## Backend Code Completion Design

### 1. 消息队列集成设计

```go
// pkg/mq/rocketmq.go
package mq

import (
    "context"
    "github.com/apache/rocketmq-client-go/v2"
    "github.com/apache/rocketmq-client-go/v2/primitive"
)

// RocketMQClient 消息队列客户端
type RocketMQClient struct {
    producer rocketmq.Producer
    consumer rocketmq.PushConsumer
    config   *Config
}

// Config 消息队列配置
type Config struct {
    NameServer   []string
    GroupName    string
    RetryTimes   int
    Timeout      time.Duration
}

// Topics 消息主题定义
const (
    TopicOrderCreated    = "order_created"
    TopicOrderPaid       = "order_paid"
    TopicOrderShipped    = "order_shipped"
    TopicLiveStreamStart = "live_stream_start"
    TopicLiveStreamEnd   = "live_stream_end"
    TopicTrafficConsume  = "traffic_consume"
)

// OrderCreatedMessage 订单创建消息
type OrderCreatedMessage struct {
    OrderID   string    `json:"order_id"`
    TenantID  string    `json:"tenant_id"`
    MemberID  string    `json:"member_id"`
    Amount    float64   `json:"amount"`
    RoomID    string    `json:"room_id,omitempty"`
    CreatedAt time.Time `json:"created_at"`
}
```

### 2. 阿里云直播服务集成设计

```go
// pkg/aliyun/live.go
package aliyun

import (
    "crypto/md5"
    "fmt"
    "time"
)

// LiveService 直播服务
type LiveService struct {
    config *LiveConfig
}

// LiveConfig 直播配置
type LiveConfig struct {
    PushDomain   string // 推流域名
    PlayDomain   string // 播放域名
    AppName      string // 应用名称
    AuthKey      string // 鉴权密钥
    ExpireTime   int64  // 过期时间(秒)
    CallbackURL  string // 回调地址
    RecordBucket string // 录制存储桶
}

// GeneratePushURL 生成推流地址
// URL格式: rtmp://{PushDomain}/{AppName}/{StreamName}?auth_key={timestamp}-0-0-{md5hash}
func (s *LiveService) GeneratePushURL(streamName string, expireSeconds int64) string {
    timestamp := time.Now().Unix() + expireSeconds
    authString := fmt.Sprintf("/%s/%s-%d-0-0-%s", s.config.AppName, streamName, timestamp, s.config.AuthKey)
    md5Hash := fmt.Sprintf("%x", md5.Sum([]byte(authString)))
    authKey := fmt.Sprintf("%d-0-0-%s", timestamp, md5Hash)
    return fmt.Sprintf("rtmp://%s/%s/%s?auth_key=%s", s.config.PushDomain, s.config.AppName, streamName, authKey)
}

// GeneratePlayURLs 生成播放地址(多格式)
func (s *LiveService) GeneratePlayURLs(streamName string, expireSeconds int64) *PlayURLs {
    timestamp := time.Now().Unix() + expireSeconds
    
    // RTMP
    rtmpAuth := s.generateAuthKey(fmt.Sprintf("/%s/%s", s.config.AppName, streamName), timestamp)
    rtmpURL := fmt.Sprintf("rtmp://%s/%s/%s?auth_key=%s", s.config.PlayDomain, s.config.AppName, streamName, rtmpAuth)
    
    // FLV
    flvAuth := s.generateAuthKey(fmt.Sprintf("/%s/%s.flv", s.config.AppName, streamName), timestamp)
    flvURL := fmt.Sprintf("https://%s/%s/%s.flv?auth_key=%s", s.config.PlayDomain, s.config.AppName, streamName, flvAuth)
    
    // HLS
    hlsAuth := s.generateAuthKey(fmt.Sprintf("/%s/%s.m3u8", s.config.AppName, streamName), timestamp)
    hlsURL := fmt.Sprintf("https://%s/%s/%s.m3u8?auth_key=%s", s.config.PlayDomain, s.config.AppName, streamName, hlsAuth)
    
    return &PlayURLs{RTMP: rtmpURL, FLV: flvURL, HLS: hlsURL}
}

// StreamCallback 流状态回调处理
type StreamCallback struct {
    Action     string `json:"action"`      // publish, publish_done
    App        string `json:"app"`
    Appname    string `json:"appname"`
    ID         string `json:"id"`
    IP         string `json:"ip"`
    Node       string `json:"node"`
    Stream     string `json:"stream"`
    Time       string `json:"time"`
    RecordURL  string `json:"record_url,omitempty"`
}
```

### 3. 定时任务设计

```go
// pkg/scheduler/scheduler.go
package scheduler

import (
    "github.com/robfig/cron/v3"
)

// Scheduler 定时任务调度器
type Scheduler struct {
    cron *cron.Cron
    jobs map[string]cron.EntryID
}

// 定时任务定义
const (
    // 订单相关
    JobOrderAutoCancel   = "order_auto_cancel"   // 每分钟检查超时未支付订单
    JobOrderAutoComplete = "order_auto_complete" // 每小时检查自动确认收货
    
    // 直播相关
    JobStreamHealthCheck = "stream_health_check" // 每30秒检查流状态
    JobTrafficReport     = "traffic_report"      // 每天生成流量报告
    
    // 数据清理
    JobLogCleanup        = "log_cleanup"         // 每天清理过期日志
    JobTempFileCleanup   = "temp_file_cleanup"   // 每小时清理临时文件
)

// JobConfig 任务配置
var JobConfigs = map[string]string{
    JobOrderAutoCancel:   "*/1 * * * *",  // 每分钟
    JobOrderAutoComplete: "0 * * * *",    // 每小时
    JobStreamHealthCheck: "*/30 * * * * *", // 每30秒
    JobTrafficReport:     "0 3 * * *",    // 每天3点
    JobLogCleanup:        "0 4 * * *",    // 每天4点
    JobTempFileCleanup:   "0 * * * *",    // 每小时
}
```

### 4. 后端缺失功能补充

| 模块 | 缺失功能 | 设计方案 |
|------|---------|---------|
| 订单 | 自动取消超时订单 | 定时任务扫描pending订单，超过30分钟自动取消 |
| 订单 | 自动确认收货 | 定时任务扫描shipped订单，超过15天自动完成 |
| 直播 | 推流URL生成 | 集成阿里云直播API，MD5鉴权签名 |
| 直播 | 流状态回调 | HTTP回调接口，更新直播间状态 |
| 直播 | 流量计费 | 消息队列异步记录，定时汇总 |
| 用户 | 登录注册 | JWT认证，短信验证码 |
| 支付 | 微信支付回调 | 签名验证，订单状态更新 |

## Frontend Code Completion Design

### 1. 前端架构补充

```
frontend/tenant-web/src/
├── api/
│   ├── index.ts          # API统一导出
│   ├── request.ts        # Axios封装
│   ├── order.ts          # 订单API (补充)
│   ├── live.ts           # 直播API (补充)
│   └── user.ts           # 用户API (新增)
├── composables/
│   ├── useLiveWebSocket.ts  # WebSocket封装 (已有)
│   ├── useAuth.ts           # 认证状态 (新增)
│   └── useUpload.ts         # 文件上传 (新增)
├── components/
│   ├── order/
│   │   ├── ShipmentForm.vue    # 发货表单 (补充)
│   │   ├── BatchShipment.vue   # 批量发货 (补充)
│   │   └── OrderPrint.vue      # 订单打印 (补充)
│   ├── live/
│   │   ├── RoomForm.vue        # 直播间表单 (补充)
│   │   ├── PushURLDialog.vue   # 推流地址弹窗 (新增)
│   │   └── StreamStatus.vue    # 流状态组件 (新增)
│   └── product/
│       ├── ProductForm.vue     # 商品表单 (补充)
│       └── SKUEditor.vue       # SKU编辑器 (补充)
└── views/
    ├── login/index.vue         # 登录页 (补充功能)
    ├── product/
    │   ├── list.vue            # 商品列表 (补充CRUD)
    │   └── edit.vue            # 商品编辑 (新增)
    ├── order/
    │   ├── list.vue            # 订单列表 (已完成)
    │   └── detail.vue          # 订单详情 (补充)
    └── live/
        ├── list.vue            # 直播间列表 (补充)
        ├── edit.vue            # 直播间编辑 (新增)
        └── screen.vue          # 直播中控 (已完成)
```

### 2. 前端页面完善清单

| 页面 | 当前状态 | 需要补充 |
|------|---------|---------|
| 登录页 | UI完成 | 对接登录API，Token存储 |
| 商品列表 | UI完成 | 对接API，CRUD功能 |
| 商品编辑 | 缺失 | 新建页面，SKU编辑器 |
| 订单列表 | 已完成 | - |
| 订单详情 | UI完成 | 对接API，发货功能 |
| 直播间列表 | UI完成 | 对接API，推流地址 |
| 直播间编辑 | 缺失 | 新建页面，功能配置 |
| 直播中控 | 已完成 | - |
| 会员列表 | UI完成 | 对接API |
| 分销管理 | UI完成 | 对接API |

### 3. H5端设计

```
frontend/h5-web/src/
├── pages/
│   ├── index/index.vue         # 首页
│   ├── login/index.vue         # 登录 (补充)
│   ├── live/
│   │   ├── room.vue            # 直播间观看 (补充)
│   │   └── playback.vue        # 回放观看 (补充)
│   ├── product/
│   │   ├── list.vue            # 商品列表 (补充)
│   │   └── detail.vue          # 商品详情 (补充)
│   ├── order/
│   │   ├── confirm.vue         # 订单确认 (补充)
│   │   ├── list.vue            # 订单列表 (补充)
│   │   └── detail.vue          # 订单详情 (补充)
│   ├── cart/index.vue          # 购物车 (补充)
│   └── user/
│       ├── index.vue           # 个人中心 (补充)
│       └── address.vue         # 地址管理 (补充)
└── composables/
    ├── useAuth.ts              # 认证
    ├── useCart.ts              # 购物车
    └── useLive.ts              # 直播
```

### 4. 前端组件详细设计

#### 4.1 状态管理设计 (Pinia)

```typescript
// stores/auth.ts - 认证状态
interface AuthState {
  token: string | null
  user: User | null
  permissions: string[]
  isLoggedIn: boolean
}

interface AuthActions {
  login(credentials: LoginRequest): Promise<void>
  logout(): void
  refreshToken(): Promise<void>
  checkPermission(permission: string): boolean
}

// stores/cart.ts - 购物车状态 (H5端)
interface CartState {
  items: CartItem[]
  selectedIds: string[]
  totalAmount: number
  totalCount: number
}

interface CartActions {
  addItem(product: Product, sku?: ProductSKU, quantity?: number): void
  removeItem(itemId: string): void
  updateQuantity(itemId: string, quantity: number): void
  toggleSelect(itemId: string): void
  selectAll(): void
  clearSelected(): void
  checkout(): Promise<Order>
}

// stores/live.ts - 直播状态
interface LiveState {
  currentRoom: LiveRoom | null
  streamStatus: 'idle' | 'connecting' | 'live' | 'ended'
  onlineCount: number
  messages: DanmakuMessage[]
  products: RoomProduct[]
  currentProduct: RoomProduct | null
}

interface LiveActions {
  joinRoom(roomId: string): Promise<void>
  leaveRoom(): void
  sendMessage(content: string): void
  likeRoom(): void
  buyProduct(productId: string): void
}
```

#### 4.2 核心组件接口设计

```typescript
// components/product/ProductForm.vue
interface ProductFormProps {
  productId?: string           // 编辑时传入
  initialData?: Partial<Product>
}

interface ProductFormEmits {
  (e: 'submit', data: CreateProductRequest): void
  (e: 'cancel'): void
  (e: 'saved', product: Product): void
}

interface ProductFormExpose {
  validate(): Promise<boolean>
  reset(): void
  getFormData(): CreateProductRequest
}

// components/product/SKUEditor.vue
interface SKUEditorProps {
  specs: ProductSpec[]         // 规格列表
  skus: ProductSKU[]           // 已有SKU
  basePrice?: number           // 基础价格
  baseStock?: number           // 基础库存
}

interface SKUEditorEmits {
  (e: 'update:specs', specs: ProductSpec[]): void
  (e: 'update:skus', skus: ProductSKU[]): void
  (e: 'generate'): void        // 生成SKU组合
}

// components/order/ShipmentForm.vue
interface ShipmentFormProps {
  orderId: string
  orderInfo?: Order
  mode?: 'single' | 'split'    // 单包/拆包发货
}

interface ShipmentFormEmits {
  (e: 'submit', data: ShipOrderRequest): void
  (e: 'success'): void
  (e: 'cancel'): void
}

// components/order/BatchShipment.vue
interface BatchShipmentProps {
  visible: boolean
}

interface BatchShipmentEmits {
  (e: 'update:visible', value: boolean): void
  (e: 'success', result: { success: number; failed: number }): void
}

// components/live/RoomForm.vue
interface RoomFormProps {
  roomId?: string              // 编辑时传入
  copyFrom?: string            // 复制来源
}

interface RoomFormEmits {
  (e: 'submit', data: CreateRoomRequest): void
  (e: 'saved', room: LiveRoom): void
  (e: 'cancel'): void
}

// components/live/PushURLDialog.vue
interface PushURLDialogProps {
  visible: boolean
  roomId: string
  roomName?: string
}

interface PushURLDialogEmits {
  (e: 'update:visible', value: boolean): void
  (e: 'refresh'): void
}

interface PushURLDialogExpose {
  refresh(): Promise<void>
}

// components/live/StreamStatus.vue
interface StreamStatusProps {
  roomId: string
  autoRefresh?: boolean        // 自动刷新
  refreshInterval?: number     // 刷新间隔(ms)
}

interface StreamStatusEmits {
  (e: 'status-change', status: StreamStatus): void
  (e: 'error', error: Error): void
}
```

#### 4.3 Composables 设计

```typescript
// composables/useAuth.ts
interface UseAuthReturn {
  // 状态
  isLoggedIn: ComputedRef<boolean>
  user: ComputedRef<User | null>
  token: ComputedRef<string | null>
  
  // 方法
  login: (credentials: LoginRequest) => Promise<void>
  logout: () => void
  register: (data: RegisterRequest) => Promise<void>
  sendSmsCode: (phone: string) => Promise<void>
  
  // 权限
  hasPermission: (permission: string) => boolean
  hasAnyPermission: (permissions: string[]) => boolean
}

// composables/useUpload.ts
interface UseUploadOptions {
  accept?: string              // 接受的文件类型
  maxSize?: number             // 最大文件大小(MB)
  multiple?: boolean           // 是否多选
  onProgress?: (percent: number) => void
}

interface UseUploadReturn {
  uploading: Ref<boolean>
  progress: Ref<number>
  upload: (file: File) => Promise<UploadResult>
  uploadMultiple: (files: File[]) => Promise<UploadResult[]>
}

// composables/usePagination.ts
interface UsePaginationOptions<T> {
  fetchFn: (params: PaginationParams) => Promise<PaginatedResponse<T>>
  defaultPageSize?: number
  immediate?: boolean
}

interface UsePaginationReturn<T> {
  data: Ref<T[]>
  loading: Ref<boolean>
  total: Ref<number>
  page: Ref<number>
  pageSize: Ref<number>
  
  refresh: () => Promise<void>
  goToPage: (page: number) => Promise<void>
  changePageSize: (size: number) => Promise<void>
}

// composables/useLiveWebSocket.ts (已有，补充类型)
interface UseLiveWebSocketOptions {
  roomId: string
  autoConnect?: boolean
  reconnect?: boolean
  maxReconnectAttempts?: number
  onConnect?: () => void
  onDisconnect?: () => void
  onReconnecting?: (attempt: number) => void
  onError?: (error: Event) => void
}

interface UseLiveWebSocketReturn {
  connectionState: Ref<'connecting' | 'connected' | 'disconnected' | 'reconnecting'>
  reconnectAttempts: Ref<number>
  
  connect: () => void
  disconnect: () => void
  sendMessage: <T>(type: string, data: T) => void
  on: <T>(type: string, handler: (data: T) => void) => void
  off: (type: string) => void
}

// composables/useForm.ts
interface UseFormOptions<T> {
  initialValues: T
  validationSchema?: ValidationSchema<T>
  onSubmit: (values: T) => Promise<void>
}

interface UseFormReturn<T> {
  values: Ref<T>
  errors: Ref<Partial<Record<keyof T, string>>>
  touched: Ref<Partial<Record<keyof T, boolean>>>
  isSubmitting: Ref<boolean>
  isValid: ComputedRef<boolean>
  
  setFieldValue: <K extends keyof T>(field: K, value: T[K]) => void
  setFieldError: <K extends keyof T>(field: K, error: string) => void
  validate: () => Promise<boolean>
  validateField: <K extends keyof T>(field: K) => Promise<boolean>
  handleSubmit: () => Promise<void>
  reset: () => void
}
```

#### 4.4 API 封装设计

```typescript
// api/types.ts - 通用类型
interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  per_page: number
}

interface PaginationParams {
  page?: number
  per_page?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

// api/product.ts - 商品API
interface ProductApi {
  list(params: ProductFilter): Promise<PaginatedResponse<Product>>
  getById(id: string): Promise<Product>
  create(data: CreateProductRequest): Promise<Product>
  update(id: string, data: UpdateProductRequest): Promise<Product>
  delete(id: string): Promise<void>
  setOnline(id: string): Promise<void>
  setOffline(id: string): Promise<void>
  updateStock(id: string, data: UpdateStockRequest): Promise<StockResponse>
  generateSKUs(data: GenerateSKUsRequest): Promise<ProductSKU[]>
  batchUpdateStatus(data: BatchStatusRequest): Promise<BatchResult>
}

// api/order.ts - 订单API
interface OrderApi {
  list(params: OrderFilter): Promise<PaginatedResponse<Order>>
  getById(id: string): Promise<Order>
  getStatistics(): Promise<OrderStatistics>
  ship(id: string, data: ShipOrderRequest): Promise<void>
  batchShip(data: BatchShipRequest): Promise<BatchResult>
  splitShip(id: string, data: SplitShipRequest): Promise<void>
  mergeShip(data: MergeShipRequest): Promise<void>
  cancel(id: string, reason?: string): Promise<void>
  updateReceiver(id: string, data: UpdateReceiverRequest): Promise<void>
  updateRemark(id: string, remark: string): Promise<void>
  getStatusLogs(id: string): Promise<OrderStatusLog[]>
  export(params: OrderExportFilter): Promise<Blob>
  getPrintData(id: string, type: string): Promise<OrderPrintData>
}

// api/live.ts - 直播API
interface LiveApi {
  // 直播间管理
  listRooms(params?: RoomFilter): Promise<PaginatedResponse<LiveRoom>>
  getRoom(id: string): Promise<LiveRoom>
  createRoom(data: CreateRoomRequest): Promise<LiveRoom>
  updateRoom(id: string, data: UpdateRoomRequest): Promise<LiveRoom>
  deleteRoom(id: string): Promise<void>
  copyRoom(id: string, data: CopyRoomRequest): Promise<LiveRoom>
  
  // 直播控制
  startLive(id: string): Promise<void>
  endLive(id: string): Promise<void>
  
  // 推流管理
  getPushURL(id: string): Promise<PushURLResult>
  requestPushURL(id: string): Promise<PushURLResult>
  refreshPushURL(id: string): Promise<PushURLResult>
  getStreamStatus(id: string): Promise<StreamStatus>
  
  // 直播间商品
  listRoomProducts(roomId: string): Promise<RoomProduct[]>
  addRoomProduct(roomId: string, data: AddRoomProductRequest): Promise<void>
  removeRoomProduct(roomId: string, productId: string): Promise<void>
  setExplaining(roomId: string, productId: string): Promise<void>
  cancelExplaining(roomId: string, productId: string): Promise<void>
  
  // 直播中控
  getScreenInfo(roomId: string): Promise<ScreenInfo>
  getRealTimeData(roomId: string): Promise<RealTimeData>
  sendMessage(roomId: string, data: SendMessageRequest): Promise<void>
  sendAnnouncement(roomId: string, content: string): Promise<void>
}

// api/user.ts - 用户API (H5端)
interface UserApi {
  // 认证
  login(data: LoginRequest): Promise<LoginResponse>
  register(data: RegisterRequest): Promise<void>
  sendSmsCode(phone: string): Promise<void>
  logout(): Promise<void>
  refreshToken(): Promise<TokenResponse>
  
  // 用户信息
  getProfile(): Promise<UserProfile>
  updateProfile(data: UpdateProfileRequest): Promise<UserProfile>
  
  // 地址管理
  listAddresses(): Promise<Address[]>
  createAddress(data: CreateAddressRequest): Promise<Address>
  updateAddress(id: string, data: UpdateAddressRequest): Promise<Address>
  deleteAddress(id: string): Promise<void>
  setDefaultAddress(id: string): Promise<void>
  
  // 收藏
  listCollections(params?: PaginationParams): Promise<PaginatedResponse<Collection>>
  addCollection(productId: string): Promise<void>
  removeCollection(productId: string): Promise<void>
  
  // 足迹
  listFootprints(params?: PaginationParams): Promise<PaginatedResponse<Footprint>>
  clearFootprints(): Promise<void>
}
```

#### 4.5 页面组件结构设计

```typescript
// views/product/edit.vue - 商品编辑页
interface ProductEditPage {
  // 路由参数
  params: { id?: string }
  query: { copy?: string }
  
  // 页面状态
  state: {
    loading: boolean
    saving: boolean
    product: Product | null
    categories: Category[]
    brands: Brand[]
    labels: ProductLabel[]
    freightTemplates: FreightTemplate[]
  }
  
  // 表单数据
  formData: {
    basic: ProductBasicForm      // 基本信息
    specs: ProductSpec[]         // 规格
    skus: ProductSKU[]           // SKU
    detail: ProductDetailForm    // 详情
    settings: ProductSettingsForm // 设置
  }
  
  // 方法
  methods: {
    loadProduct(): Promise<void>
    loadOptions(): Promise<void>
    handleSave(): Promise<void>
    handlePublish(): Promise<void>
    handlePreview(): void
  }
}

// views/live/edit.vue - 直播间编辑页
interface LiveRoomEditPage {
  params: { id?: string }
  query: { copy?: string }
  
  state: {
    loading: boolean
    saving: boolean
    room: LiveRoom | null
    products: Product[]          // 可选商品
    robots: Robot[]              // 可选机器人
  }
  
  formData: {
    basic: RoomBasicForm         // 基本信息
    features: RoomFeatures       // 功能开关
    marquee: RoomMarquee         // 跑马灯
    signIn: RoomSignIn           // 签到
    products: string[]           // 已选商品ID
    robots: string[]             // 已选机器人ID
  }
  
  methods: {
    loadRoom(): Promise<void>
    handleSave(): Promise<void>
    handleCopy(): Promise<void>
    handleGetPushURL(): Promise<void>
    handleStartLive(): Promise<void>
  }
}

// views/order/detail.vue - 订单详情页
interface OrderDetailPage {
  params: { id: string }
  
  state: {
    loading: boolean
    order: Order | null
    statusLogs: OrderStatusLog[]
    refunds: Refund[]
    shipments: OrderShipment[]
  }
  
  computed: {
    canShip: boolean             // 是否可发货
    canCancel: boolean           // 是否可取消
    canRefund: boolean           // 是否可退款
    statusTimeline: TimelineItem[] // 状态时间线
  }
  
  methods: {
    loadOrder(): Promise<void>
    handleShip(): void           // 打开发货弹窗
    handleCancel(): Promise<void>
    handlePrint(type: string): void
    handleUpdateReceiver(): void
    handleUpdateRemark(): void
  }
}
```

## Testing Strategy

### 1. 单元测试

- 配置加载测试
- URL签名算法测试
- 消息序列化测试
- 流量计算测试

### 2. 集成测试

- 数据库连接池测试
- Redis缓存操作测试
- 消息队列发布订阅测试
- 阿里云API调用测试

### 3. 属性测试 (Property-Based Testing)

使用 `github.com/leanovate/gopter` 库进行属性测试：

- 配置一致性属性测试
- URL签名正确性属性测试
- 文件路径组织属性测试
- 消息重试行为属性测试

### 4. 端到端测试

- 完整推流流程测试
- 流量计费流程测试
- 告警触发流程测试

### 5. 负载测试

- 使用k6进行API负载测试
- 目标：支持1000 QPS，P99延迟<500ms
- 弹性扩缩容验证

