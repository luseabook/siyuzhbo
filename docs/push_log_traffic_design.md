# 推流日志流量统计设计方案

## 一、概述

本方案实现从阿里云自动获取准确的直播流量消耗数据，全自动同步，无需人工干预。

## 二、核心设计原则

1. **全自动同步**：推流结束后自动触发，无需手动操作
2. **数据准确性**：使用阿里云官方 API 数据，与计费数据一致
3. **延迟处理**：考虑阿里云数据延迟（约10-15分钟），在推流结束后延迟同步
4. **失败重试**：自动重试机制，确保数据最终一致

## 三、阿里云 API

| API | 用途 |
|-----|------|
| `DescribeLiveDomainTrafficData` | 获取域名/流级别流量数据 |
| `DescribeLiveStreamBitRateData` | 获取流码率/带宽数据 |

**流名规范**: `{tenant_id}_{room_id}`

## 四、自动同步流程

```
┌─────────────────┐
│  主播开始推流   │
└────────┬────────┘
         │ publish 回调
         ▼
┌─────────────────┐
│ 创建推流日志记录 │
│ sync_status = 0 │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   直播进行中    │
└────────┬────────┘
         │ publish_done 回调
         ▼
┌─────────────────┐
│ 更新结束时间    │
│ sync_status = 1 │
│ 加入同步队列    │
└────────┬────────┘
         │ 延迟 15 分钟
         ▼
┌─────────────────┐
│ 调用阿里云 API  │
│ 获取流量数据    │
└────────┬────────┘
         │
    ┌────┴────┐
    │ 成功？  │
    └────┬────┘
    是   │   否
    ▼    │    ▼
┌───────┐│┌────────┐
│更新数据││ 重试   │
│status=2│││(最多3次)│
└───────┘│└────────┘
         │
         ▼
┌─────────────────┐
│ 记录流量消耗    │
│ 更新租户余额    │
└─────────────────┘
```

## 五、同步状态

| sync_status | 含义 |
|-------------|------|
| 0 | 未同步（直播中或刚结束） |
| 1 | 同步中（已加入队列等待） |
| 2 | 已同步（数据已获取） |
| 3 | 同步失败（重试后仍失败） |

## 六、数据库变更

### room_live_push_data 表新增字段
```sql
aliyun_traffic_bytes BIGINT    -- 阿里云统计流量(字节)
aliyun_bandwidth_peak BIGINT   -- 峰值带宽(bps)
sync_status SMALLINT           -- 同步状态
synced_at TIMESTAMP            -- 同步时间
sync_error TEXT                -- 错误信息
```

## 七、关键配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| syncDelay | 15分钟 | 推流结束后延迟同步时间 |
| retryDelay | 5分钟 | 重试间隔 |
| maxRetries | 3 | 最大重试次数 |

## 八、准确性保证

1. **阿里云数据源**：使用阿里云官方 API，数据与计费账单一致
2. **延迟同步**：等待阿里云数据生成完成后再获取
3. **时间范围扩展**：查询时前后各扩展5分钟，确保覆盖完整数据
4. **重试机制**：失败自动重试，避免临时网络问题导致数据丢失

## 九、新增/修改文件

```
新增:
- tenant-backend/migrations/011_push_log_traffic_sync.sql
- admin-backend/pkg/aliyun/live_traffic_enhanced.go
- admin-backend/api/models/traffic_statistics.go
- admin-backend/internal/admin/service/traffic_auto_sync_service.go

修改:
- admin-backend/internal/admin/handler/live_callback_handler.go
- tenant-backend/internal/tenant/service/live_push_data_service.go
```

## 十、启动配置

在应用启动时需要启动 TrafficAutoSyncService：

```go
// 创建服务
trafficSyncSvc := service.NewTrafficAutoSyncService(db, log)

// 启动后台同步（在 goroutine 中）
go trafficSyncSvc.Start(ctx)

// 创建回调处理器时传入
callbackHandler := handler.NewLiveCallbackHandler(db, log, trafficSyncSvc)
```

## 十一、历史数据补同步

对于已有的历史数据，可以调用：

```go
synced, err := trafficSyncSvc.SyncHistoricalData(ctx, tenantID, startDate, endDate)
```

这会自动查找未同步的记录并从阿里云获取数据。
