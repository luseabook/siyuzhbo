# Design Document: 直播流量统计优化系统

## Overview

本设计文档描述直播流量统计系统的优化方案，基于阿里云视频直播 API 实现完整的流量数据采集、存储和展示功能。优化涵盖：
- 新增推流流量（上行）统计
- 使用流粒度 API 获取精准的分协议流量数据
- 实时流量监控和告警
- 区域/协议细分统计
- 管理端流量仪表盘和告警配置
- 租户端推流日志流量展示优化

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              阿里云视频直播 API                               │
│  ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────────────────┐ │
│  │DescribeLiveDomain│ │DescribeLiveDomain│ │DescribeLiveUserStreamMetric │ │
│  │ PushTrafficData  │ │ TrafficData      │ │         Data                │ │
│  └────────┬─────────┘ └────────┬─────────┘ └─────────────┬────────────────┘ │
│           │                    │                         │                  │
│  ┌────────┴─────────┐ ┌────────┴─────────┐ ┌─────────────┴────────────────┐ │
│  │DescribeDomain    │ │DescribeLiveDomain│ │                              │ │
│  │ UsageData        │ │RealTimeTrafficData│ │                              │ │
│  └────────┬─────────┘ └────────┬─────────┘ └─────────────┬────────────────┘ │
└───────────┼────────────────────┼─────────────────────────┼──────────────────┘
            │                    │                         │
            ▼                    ▼                         ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                           admin-backend                                      │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                    pkg/aliyun/live_traffic_v2.go                     │    │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐    │    │
│  │  │GetPushTraffic│ │GetStreamMetric│ │GetRealTime │ │GetUsageData │    │    │
│  │  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘    │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                    │                                         │
│  ┌─────────────────────────────────┴───────────────────────────────────┐    │
│  │              internal/admin/service/traffic_sync_service_v2.go       │    │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐    │    │
│  │  │SyncPushTraffic│ │SyncStreamMetric│ │MonitorRealTime│ │SyncUsageData│    │    │
│  │  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘    │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                    │                                         │
│  ┌─────────────────────────────────┴───────────────────────────────────┐    │
│  │                internal/admin/repository/traffic_repository.go       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                    │                                         │
│  ┌─────────────────────────────────┴───────────────────────────────────┐    │
│  │                    internal/admin/handler/traffic_handler.go         │    │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐    │    │
│  │  │GetDashboard │ │GetTrend     │ │GetAlerts    │ │ConfigAlert  │    │    │
│  │  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘    │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
            │
            ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              PostgreSQL                                      │
│  ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────────────────┐    │
│  │traffic_daily    │ │traffic_stream   │ │traffic_alert_rules          │    │
│  │_summary         │ │_detail          │ │                             │    │
│  └─────────────────┘ └─────────────────┘ └─────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
            │
            ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Frontend                                        │
│  ┌─────────────────────────────────┐ ┌─────────────────────────────────┐    │
│  │      admin-web (管理端)          │ │      tenant-web (租户端)         │    │
│  │  ┌─────────────────────────┐    │ │  ┌─────────────────────────┐    │    │
│  │  │ TrafficDashboard.vue    │    │ │  │ PushLogList.vue (优化)  │    │    │
│  │  │ TrafficTrend.vue        │    │ │  │ PushLogDetail.vue (优化)│    │    │
│  │  │ TrafficAlertConfig.vue  │    │ │  └─────────────────────────┘    │    │
│  │  └─────────────────────────┘    │ └─────────────────────────────────┘    │
│  └─────────────────────────────────┘                                         │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Components and Interfaces

### 1. 阿里云 API 客户端层 (pkg/aliyun)

#### 1.1 LiveTrafficClientV2

扩展现有的 `LiveTrafficClient`，新增以下方法：

```go
// LiveTrafficClientV2 扩展的流量客户端
type LiveTrafficClientV2 struct {
    client     *live.Client
    pushDomain string  // 推流域名
    pullDomain string  // 播放域名
}

// PushTrafficData 推流流量数据
type PushTrafficData struct {
    TimeStamp     time.Time `json:"time_stamp"`
    TrafficBytes  int64     `json:"traffic_bytes"`
    BandwidthBps  int64     `json:"bandwidth_bps"`
    Region        string    `json:"region"`
}

// StreamMetricData 流粒度指标数据
type StreamMetricData struct {
    StreamName   string    `json:"stream_name"`
    AppName      string    `json:"app_name"`
    TimeStamp    time.Time `json:"time_stamp"`
    RtmpTraffic  int64     `json:"rtmp_traffic"`   // RTMP协议流量(bytes)
    FlvTraffic   int64     `json:"flv_traffic"`    // FLV协议流量(bytes)
    HlsTraffic   int64     `json:"hls_traffic"`    // HLS协议流量(bytes)
    TotalTraffic int64     `json:"total_traffic"`  // 总流量(bytes)
}

// RealTimeTrafficData 实时流量数据
type RealTimeTrafficData struct {
    TimeStamp    time.Time `json:"time_stamp"`
    TrafficBytes int64     `json:"traffic_bytes"`
    BandwidthBps int64     `json:"bandwidth_bps"`
}

// UsageDataByRegion 按区域统计的用量数据
type UsageDataByRegion struct {
    Region       string `json:"region"`        // CN, OverSeas
    TrafficBytes int64  `json:"traffic_bytes"`
    Percentage   float64 `json:"percentage"`
}

// UsageDataByProtocol 按协议统计的用量数据
type UsageDataByProtocol struct {
    Protocol     string `json:"protocol"`      // http, https, quic
    TrafficBytes int64  `json:"traffic_bytes"`
    Percentage   float64 `json:"percentage"`
}
```

#### 1.2 API 方法接口

```go
// GetPushTrafficData 获取推流流量数据
// 调用 DescribeLiveDomainPushTrafficData API
// QPS限制: 100次/秒
func (c *LiveTrafficClientV2) GetPushTrafficData(ctx context.Context, startTime, endTime time.Time) ([]*PushTrafficData, error)

// GetStreamMetricData 获取流粒度指标数据
// 调用 DescribeLiveUserStreamMetricData API
// 返回 RTMP/HLS/FLV 分协议流量
func (c *LiveTrafficClientV2) GetStreamMetricData(ctx context.Context, appName, streamName string, startTime, endTime time.Time) (*StreamMetricData, error)

// GetRealTimeTrafficData 获取实时流量数据
// 调用 DescribeLiveDomainRealTimeTrafficData API
// 1分钟粒度，数据延迟约2小时
func (c *LiveTrafficClientV2) GetRealTimeTrafficData(ctx context.Context, startTime, endTime time.Time) ([]*RealTimeTrafficData, error)

// GetUsageDataByRegion 获取按区域统计的用量数据
// 调用 DescribeDomainUsageData API，Area参数
// QPS限制: 10次/秒
func (c *LiveTrafficClientV2) GetUsageDataByRegion(ctx context.Context, startTime, endTime time.Time) ([]*UsageDataByRegion, error)

// GetUsageDataByProtocol 获取按协议统计的用量数据
// 调用 DescribeDomainUsageData API，DataProtocol参数
func (c *LiveTrafficClientV2) GetUsageDataByProtocol(ctx context.Context, startTime, endTime time.Time) ([]*UsageDataByProtocol, error)
```

### 2. 流量同步服务层 (internal/admin/service)

#### 2.1 TrafficSyncServiceV2

```go
// TrafficSyncServiceV2 流量同步服务V2
type TrafficSyncServiceV2 struct {
    db           *database.PostgresPool
    repo         *repository.TrafficRepositoryV2
    liveClient   *aliyun.LiveTrafficClientV2
    alertService *TrafficAlertService
    log          *logger.Logger
    
    // 配置
    syncDelay    time.Duration  // 同步延迟，默认15分钟
    retryDelay   time.Duration  // 重试间隔，默认5分钟
    maxRetries   int            // 最大重试次数，默认3
    
    // QPS限速器
    usageDataLimiter *rate.Limiter  // 10 QPS
    pushTrafficLimiter *rate.Limiter // 100 QPS
}

// SyncPushLogTraffic 同步单条推流日志的流量数据
func (s *TrafficSyncServiceV2) SyncPushLogTraffic(ctx context.Context, pushLogID string) error

// SyncPendingPushLogs 同步所有待同步的推流日志
func (s *TrafficSyncServiceV2) SyncPendingPushLogs(ctx context.Context) (int, error)

// SyncDailyTrafficSummary 同步每日流量汇总
func (s *TrafficSyncServiceV2) SyncDailyTrafficSummary(ctx context.Context, date time.Time) error

// StartRealTimeMonitor 启动实时流量监控
func (s *TrafficSyncServiceV2) StartRealTimeMonitor(ctx context.Context)
```

#### 2.2 TrafficAlertService

```go
// TrafficAlertService 流量告警服务
type TrafficAlertService struct {
    db   *database.PostgresPool
    repo *repository.TrafficAlertRepository
    log  *logger.Logger
}

// CheckAndTriggerAlerts 检查并触发告警
func (s *TrafficAlertService) CheckAndTriggerAlerts(ctx context.Context, currentTraffic int64) error

// CreateAlertRule 创建告警规则
func (s *TrafficAlertService) CreateAlertRule(ctx context.Context, rule *models.TrafficAlertRule) error

// UpdateAlertRule 更新告警规则
func (s *TrafficAlertService) UpdateAlertRule(ctx context.Context, rule *models.TrafficAlertRule) error

// GetAlertRules 获取告警规则列表
func (s *TrafficAlertService) GetAlertRules(ctx context.Context) ([]*models.TrafficAlertRule, error)
```

### 3. 数据访问层 (internal/admin/repository)

#### 3.1 TrafficRepositoryV2

```go
// TrafficRepositoryV2 流量数据仓库V2
type TrafficRepositoryV2 struct {
    db *database.PostgresPool
}

// UpdatePushLogTraffic 更新推流日志的流量数据
func (r *TrafficRepositoryV2) UpdatePushLogTraffic(ctx context.Context, pushLogID string, data *models.PushLogTrafficData) error

// GetPendingSyncPushLogs 获取待同步的推流日志
func (r *TrafficRepositoryV2) GetPendingSyncPushLogs(ctx context.Context, limit int) ([]*models.PushLogRecord, error)

// SaveDailyTrafficSummary 保存每日流量汇总
func (r *TrafficRepositoryV2) SaveDailyTrafficSummary(ctx context.Context, summary *models.DailyTrafficSummary) error

// GetTrafficDashboard 获取流量仪表盘数据
func (r *TrafficRepositoryV2) GetTrafficDashboard(ctx context.Context) (*models.TrafficDashboard, error)

// GetTrafficTrend 获取流量趋势数据
func (r *TrafficRepositoryV2) GetTrafficTrend(ctx context.Context, startTime, endTime time.Time, granularity string) ([]*models.TrafficTrendPoint, error)

// GetTenantTrafficRanking 获取租户流量排行
func (r *TrafficRepositoryV2) GetTenantTrafficRanking(ctx context.Context, limit int) ([]*models.TenantTrafficRank, error)
```

### 4. API 处理层 (internal/admin/handler)

#### 4.1 TrafficHandler

```go
// TrafficHandler 流量API处理器
type TrafficHandler struct {
    syncService  *service.TrafficSyncServiceV2
    alertService *service.TrafficAlertService
    repo         *repository.TrafficRepositoryV2
}

// GetDashboard 获取流量仪表盘
// GET /api/v1/admin/traffic/dashboard
func (h *TrafficHandler) GetDashboard(c echo.Context) error

// GetTrend 获取流量趋势
// GET /api/v1/admin/traffic/trend?start_time=&end_time=&granularity=hour|day|week|month
func (h *TrafficHandler) GetTrend(c echo.Context) error

// GetDistribution 获取流量分布（区域/协议）
// GET /api/v1/admin/traffic/distribution?type=region|protocol
func (h *TrafficHandler) GetDistribution(c echo.Context) error

// GetTenantRanking 获取租户流量排行
// GET /api/v1/admin/traffic/tenant-ranking?limit=10
func (h *TrafficHandler) GetTenantRanking(c echo.Context) error

// GetAlertRules 获取告警规则
// GET /api/v1/admin/traffic/alert-rules
func (h *TrafficHandler) GetAlertRules(c echo.Context) error

// CreateAlertRule 创建告警规则
// POST /api/v1/admin/traffic/alert-rules
func (h *TrafficHandler) CreateAlertRule(c echo.Context) error

// UpdateAlertRule 更新告警规则
// PUT /api/v1/admin/traffic/alert-rules/:id
func (h *TrafficHandler) UpdateAlertRule(c echo.Context) error

// DeleteAlertRule 删除告警规则
// DELETE /api/v1/admin/traffic/alert-rules/:id
func (h *TrafficHandler) DeleteAlertRule(c echo.Context) error

// ManualSync 手动同步流量数据
// POST /api/v1/admin/traffic/sync
func (h *TrafficHandler) ManualSync(c echo.Context) error
```

## Data Models

### 1. 数据库表结构

#### 1.1 room_live_push_data 表扩展字段

```sql
-- 在现有 room_live_push_data 表新增字段
ALTER TABLE {schema}.room_live_push_data ADD COLUMN IF NOT EXISTS
    push_traffic_bytes BIGINT DEFAULT 0,           -- 推流流量(字节)
    play_traffic_bytes BIGINT DEFAULT 0,           -- 播放流量(字节)
    rtmp_traffic_bytes BIGINT DEFAULT 0,           -- RTMP协议流量(字节)
    flv_traffic_bytes BIGINT DEFAULT 0,            -- FLV协议流量(字节)
    hls_traffic_bytes BIGINT DEFAULT 0,            -- HLS协议流量(字节)
    traffic_sync_status SMALLINT DEFAULT 0,        -- 同步状态: 0-待同步 1-同步中 2-已同步 3-同步失败
    traffic_synced_at TIMESTAMP,                   -- 同步时间
    traffic_sync_error TEXT;                       -- 同步错误信息
```

#### 1.2 traffic_daily_summary 表（新增）

```sql
-- 每日流量汇总表（admin库）
CREATE TABLE IF NOT EXISTS traffic_daily_summary (
    id SERIAL PRIMARY KEY,
    date DATE NOT NULL,
    tenant_id VARCHAR(50),                         -- NULL表示全平台汇总
    push_traffic_bytes BIGINT DEFAULT 0,           -- 推流流量
    play_traffic_bytes BIGINT DEFAULT 0,           -- 播放流量
    total_traffic_bytes BIGINT DEFAULT 0,          -- 总流量
    rtmp_traffic_bytes BIGINT DEFAULT 0,           -- RTMP流量
    flv_traffic_bytes BIGINT DEFAULT 0,            -- FLV流量
    hls_traffic_bytes BIGINT DEFAULT 0,            -- HLS流量
    cn_traffic_bytes BIGINT DEFAULT 0,             -- 中国内地流量
    overseas_traffic_bytes BIGINT DEFAULT 0,       -- 海外流量
    stream_count INT DEFAULT 0,                    -- 直播流数量
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(date, tenant_id)
);

CREATE INDEX idx_traffic_daily_summary_date ON traffic_daily_summary(date);
CREATE INDEX idx_traffic_daily_summary_tenant ON traffic_daily_summary(tenant_id);
```

#### 1.3 traffic_alert_rules 表（新增）

```sql
-- 流量告警规则表（admin库）
CREATE TABLE IF NOT EXISTS traffic_alert_rules (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,                    -- 规则名称
    rule_type VARCHAR(20) NOT NULL,                -- 规则类型: threshold, rate_change
    threshold_bytes BIGINT,                        -- 流量阈值(字节)
    threshold_percentage DECIMAL(5,2),             -- 变化率阈值(%)
    time_window_minutes INT DEFAULT 5,             -- 时间窗口(分钟)
    alert_level VARCHAR(20) DEFAULT 'warning',     -- 告警级别: info, warning, critical
    notify_channels JSONB,                         -- 通知渠道配置
    is_enabled BOOLEAN DEFAULT true,               -- 是否启用
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### 1.4 traffic_alerts 表（新增）

```sql
-- 流量告警记录表（admin库）
CREATE TABLE IF NOT EXISTS traffic_alerts (
    id SERIAL PRIMARY KEY,
    rule_id INT REFERENCES traffic_alert_rules(id),
    alert_level VARCHAR(20) NOT NULL,
    message TEXT NOT NULL,
    current_value BIGINT,                          -- 当前值
    threshold_value BIGINT,                        -- 阈值
    is_resolved BOOLEAN DEFAULT false,             -- 是否已解决
    resolved_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_traffic_alerts_created ON traffic_alerts(created_at);
CREATE INDEX idx_traffic_alerts_resolved ON traffic_alerts(is_resolved);
```

### 2. Go 数据模型

```go
// PushLogTrafficData 推流日志流量数据
type PushLogTrafficData struct {
    PushTrafficBytes  int64     `json:"push_traffic_bytes"`
    PlayTrafficBytes  int64     `json:"play_traffic_bytes"`
    RtmpTrafficBytes  int64     `json:"rtmp_traffic_bytes"`
    FlvTrafficBytes   int64     `json:"flv_traffic_bytes"`
    HlsTrafficBytes   int64     `json:"hls_traffic_bytes"`
    SyncStatus        int       `json:"sync_status"`
    SyncedAt          *time.Time `json:"synced_at"`
    SyncError         string    `json:"sync_error,omitempty"`
}

// DailyTrafficSummary 每日流量汇总
type DailyTrafficSummary struct {
    ID                  int64     `json:"id"`
    Date                time.Time `json:"date"`
    TenantID            *string   `json:"tenant_id"`
    PushTrafficBytes    int64     `json:"push_traffic_bytes"`
    PlayTrafficBytes    int64     `json:"play_traffic_bytes"`
    TotalTrafficBytes   int64     `json:"total_traffic_bytes"`
    RtmpTrafficBytes    int64     `json:"rtmp_traffic_bytes"`
    FlvTrafficBytes     int64     `json:"flv_traffic_bytes"`
    HlsTrafficBytes     int64     `json:"hls_traffic_bytes"`
    CNTrafficBytes      int64     `json:"cn_traffic_bytes"`
    OverseasTrafficBytes int64    `json:"overseas_traffic_bytes"`
    StreamCount         int       `json:"stream_count"`
}

// TrafficDashboard 流量仪表盘数据
type TrafficDashboard struct {
    TodayPushTraffic    int64   `json:"today_push_traffic"`
    TodayPlayTraffic    int64   `json:"today_play_traffic"`
    TodayTotalTraffic   int64   `json:"today_total_traffic"`
    MonthTotalTraffic   int64   `json:"month_total_traffic"`
    YesterdayTotal      int64   `json:"yesterday_total"`
    DayOverDayChange    float64 `json:"day_over_day_change"`    // 日环比
    MonthOverMonthChange float64 `json:"month_over_month_change"` // 月环比
}

// TrafficTrendPoint 流量趋势数据点
type TrafficTrendPoint struct {
    TimeStamp        time.Time `json:"time_stamp"`
    PushTrafficBytes int64     `json:"push_traffic_bytes"`
    PlayTrafficBytes int64     `json:"play_traffic_bytes"`
    TotalTrafficBytes int64    `json:"total_traffic_bytes"`
}

// TenantTrafficRank 租户流量排行
type TenantTrafficRank struct {
    TenantID          string  `json:"tenant_id"`
    TenantName        string  `json:"tenant_name"`
    TotalTrafficBytes int64   `json:"total_traffic_bytes"`
    Percentage        float64 `json:"percentage"`
}

// TrafficAlertRule 流量告警规则
type TrafficAlertRule struct {
    ID                  int64           `json:"id"`
    Name                string          `json:"name"`
    RuleType            string          `json:"rule_type"`
    ThresholdBytes      *int64          `json:"threshold_bytes"`
    ThresholdPercentage *float64        `json:"threshold_percentage"`
    TimeWindowMinutes   int             `json:"time_window_minutes"`
    AlertLevel          string          `json:"alert_level"`
    NotifyChannels      json.RawMessage `json:"notify_channels"`
    IsEnabled           bool            `json:"is_enabled"`
    CreatedAt           time.Time       `json:"created_at"`
    UpdatedAt           time.Time       `json:"updated_at"`
}
```

### 3. 前端数据模型

```typescript
// 流量仪表盘数据
interface TrafficDashboard {
  today_push_traffic: number
  today_play_traffic: number
  today_total_traffic: number
  month_total_traffic: number
  yesterday_total: number
  day_over_day_change: number
  month_over_month_change: number
}

// 流量趋势数据点
interface TrafficTrendPoint {
  time_stamp: string
  push_traffic_bytes: number
  play_traffic_bytes: number
  total_traffic_bytes: number
}

// 流量分布数据
interface TrafficDistribution {
  name: string
  value: number
  percentage: number
}

// 租户流量排行
interface TenantTrafficRank {
  tenant_id: string
  tenant_name: string
  total_traffic_bytes: number
  percentage: number
}

// 告警规则
interface TrafficAlertRule {
  id: number
  name: string
  rule_type: 'threshold' | 'rate_change'
  threshold_bytes?: number
  threshold_percentage?: number
  time_window_minutes: number
  alert_level: 'info' | 'warning' | 'critical'
  notify_channels: NotifyChannel[]
  is_enabled: boolean
}

// 推流日志流量数据（租户端）
interface PushLogTrafficData {
  push_traffic_bytes: number
  play_traffic_bytes: number
  rtmp_traffic_bytes: number
  flv_traffic_bytes: number
  hls_traffic_bytes: number
  sync_status: 0 | 1 | 2 | 3  // 0-待同步 1-同步中 2-已同步 3-同步失败
  synced_at?: string
}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 流量数据完整性

*For any* 推流日志记录，当流量同步完成后，该记录应包含推流流量、播放流量、以及三种协议流量（RTMP/HLS/FLV），且总播放流量等于三种协议流量之和。

**Validates: Requirements 1.3, 2.2**

### Property 2: 时间范围查询正确性

*For any* 流量查询请求，返回的所有数据点的时间戳应在请求的 startTime 和 endTime 范围内（包含边界）。

**Validates: Requirements 1.4, 4.3**

### Property 3: 流量占比计算正确性

*For any* 流量分布数据（按区域或按协议），所有分类的百分比之和应等于 100%（允许浮点误差 ±0.01%）。

**Validates: Requirements 2.4, 4.1, 4.2, 7.3**

### Property 4: 告警阈值触发正确性

*For any* 流量值和告警规则，当流量值超过规则阈值时应触发告警，当流量值低于阈值时不应触发告警。

**Validates: Requirements 3.2, 3.4**

### Property 5: QPS 限流正确性

*For any* 时间窗口内的 API 调用序列，DescribeDomainUsageData 的调用次数不应超过 10 次/秒，DescribeLiveDomainPushTrafficData 的调用次数不应超过 100 次/秒。

**Validates: Requirements 6.1**

### Property 6: 重试机制正确性

*For any* API 调用失败场景，系统应进行最多 3 次重试，且重试间隔应遵循指数退避策略（每次间隔翻倍）。

**Validates: Requirements 6.2**

### Property 7: 历史数据查询范围限制

*For any* 历史数据同步请求，当时间范围超过 90 天时，系统应拒绝请求并返回错误。

**Validates: Requirements 6.3**

### Property 8: 趋势数据粒度正确性

*For any* 流量趋势查询，返回的数据点数量应与请求的时间范围和粒度匹配：小时粒度每天24个点，天粒度每天1个点。

**Validates: Requirements 7.2**

### Property 9: 租户排行排序正确性

*For any* 租户流量排行列表，列表应按流量从大到小排序，且列表长度不超过请求的 limit 参数。

**Validates: Requirements 7.4**

### Property 10: 同步状态一致性

*For any* 推流日志记录，sync_status 为 2（已同步）时必须有 synced_at 时间戳，sync_status 为 0（待同步）时 synced_at 应为空。

**Validates: Requirements 5.3, 5.4, 9.3, 9.4**

### Property 11: 告警规则 CRUD 一致性

*For any* 告警规则，创建后应能被查询到，更新后查询应返回更新后的值，删除后查询应返回空。

**Validates: Requirements 8.2, 8.3**

### Property 12: 推流日志流量字段完整性

*For any* 推流日志 API 响应，每条记录应包含 push_traffic_bytes、play_traffic_bytes 和 sync_status 字段。

**Validates: Requirements 5.1, 9.1**

## Error Handling

### 1. 阿里云 API 错误处理

| 错误类型 | 处理策略 |
|---------|---------|
| 网络超时 | 指数退避重试，最多3次 |
| QPS 超限 (429) | 等待 1 秒后重试 |
| 认证失败 (401/403) | 记录错误日志，不重试，通知管理员 |
| 参数错误 (400) | 记录错误日志，不重试 |
| 服务端错误 (5xx) | 指数退避重试，最多3次 |
| 数据不存在 | 返回空数据，不视为错误 |

### 2. 数据同步错误处理

```go
// 同步状态流转
// 0 (待同步) -> 1 (同步中) -> 2 (已同步)
//                         -> 3 (同步失败)

// 同步失败后的处理
// 1. 记录错误信息到 sync_error 字段
// 2. 设置 sync_status = 3
// 3. 加入重试队列，延迟 5 分钟后重试
// 4. 超过最大重试次数后，发送告警通知
```

### 3. 前端错误处理

| 场景 | 处理方式 |
|-----|---------|
| API 请求超时 | 显示"加载超时，请重试"提示，提供重试按钮 |
| 数据加载失败 | 显示错误提示，保留上次成功加载的数据 |
| 图表渲染失败 | 显示"图表加载失败"占位符 |
| 实时数据更新失败 | 显示最后成功数据，标注更新时间 |

## Testing Strategy

### 1. 单元测试

使用 Go 标准测试框架，覆盖以下场景：

- 流量数据解析和转换
- 占比计算逻辑
- 时间范围验证
- 告警阈值判断
- 同步状态流转

### 2. 属性测试

使用 `github.com/leanovate/gopter` 库进行属性测试：

- 流量数据完整性验证
- 时间范围查询正确性
- 占比计算正确性（和为100%）
- QPS 限流正确性
- 排序正确性

每个属性测试运行至少 100 次迭代。

### 3. 集成测试

- 阿里云 API 调用测试（使用 mock）
- 数据库 CRUD 操作测试
- 完整同步流程测试

### 4. 前端测试

- 组件单元测试（Vitest）
- API 调用测试（MSW mock）
- 图表渲染测试

## API Endpoints

### 管理端 API

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/admin/traffic/dashboard | 获取流量仪表盘数据 |
| GET | /api/v1/admin/traffic/trend | 获取流量趋势数据 |
| GET | /api/v1/admin/traffic/distribution | 获取流量分布数据 |
| GET | /api/v1/admin/traffic/tenant-ranking | 获取租户流量排行 |
| GET | /api/v1/admin/traffic/alert-rules | 获取告警规则列表 |
| POST | /api/v1/admin/traffic/alert-rules | 创建告警规则 |
| PUT | /api/v1/admin/traffic/alert-rules/:id | 更新告警规则 |
| DELETE | /api/v1/admin/traffic/alert-rules/:id | 删除告警规则 |
| POST | /api/v1/admin/traffic/sync | 手动触发流量同步 |

### 租户端 API（扩展现有接口）

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/operator/push-logs | 推流日志列表（新增流量字段） |
| GET | /api/v1/operator/push-logs/:id | 推流日志详情（新增流量详情） |

## Frontend Components

### 管理端组件

```
frontend/admin-web/src/views/traffic/
├── TrafficDashboard.vue      # 流量仪表盘主页
├── components/
│   ├── TrafficOverview.vue   # 流量概览卡片
│   ├── TrafficTrend.vue      # 流量趋势图
│   ├── TrafficDistribution.vue # 流量分布饼图
│   ├── TenantRanking.vue     # 租户排行列表
│   └── AlertRuleList.vue     # 告警规则列表
├── TrafficAlertConfig.vue    # 告警配置页面
└── api/traffic.ts            # 流量相关 API
```

### 租户端组件优化

```
frontend/tenant-web/src/views/live/
├── PushLogList.vue           # 推流日志列表（优化）
│   └── 新增列: push_traffic, play_traffic, sync_status
├── PushLogDetail.vue         # 推流日志详情（优化）
│   └── 新增: TrafficDetailCard 组件
└── components/
    └── TrafficDetailCard.vue # 流量详情卡片（新增）
        ├── 推流流量/播放流量展示
        ├── 协议流量饼图
        └── 同步状态标签
```

## Migration Plan

### 数据库迁移

1. 执行 `012_traffic_optimization.sql` 迁移脚本
2. 为现有推流日志添加默认流量字段值
3. 创建新的汇总表和告警表

### 后端部署

1. 部署新的 API 客户端和服务
2. 启动流量同步后台任务
3. 配置告警规则

### 前端部署

1. 部署管理端流量仪表盘页面
2. 更新租户端推流日志页面
