# Requirements Document

## Introduction

本需求文档定义了直播流量统计系统的优化方案。当前系统仅支持播放流量（下行）的域名级统计，需要扩展支持推流流量（上行）统计、流粒度精准统计、实时监控能力，以及区域/协议细分统计功能。优化涵盖管理端（admin-backend）和租户端（tenant-backend）的前后端实现。

## Glossary

- **TrafficOptimizationSystem**: 直播流量统计优化系统，负责从阿里云获取、存储和展示流量数据
- **PushTraffic**: 推流流量，即主播上行推送到阿里云的流量（上行流量）
- **PlayTraffic**: 播放流量，即观众从阿里云拉取观看的流量（下行流量）
- **StreamMetric**: 流粒度指标数据，包含单个直播流的 RTMP/HLS/FLV 分协议流量
- **RealTimeTraffic**: 实时流量数据，1分钟粒度的流量监控数据
- **TrafficByRegion**: 按区域统计的流量数据，区分中国内地(CN)和海外(OverSeas)
- **TrafficByProtocol**: 按协议统计的流量数据，区分 HTTP/HTTPS/QUIC 等协议
- **SyncDelay**: 同步延迟，阿里云数据生成到可查询的时间间隔（历史数据约10-15分钟，实时数据约2小时）

## Requirements

### Requirement 1

**User Story:** As a 平台管理员, I want to 查看推流流量（上行）统计, so that I can 完整核算直播成本并进行计费分析。

#### Acceptance Criteria

1. WHEN 管理员访问流量统计页面 THEN TrafficOptimizationSystem SHALL 展示推流流量和播放流量的分类统计数据
2. WHEN 推流结束后延迟15分钟 THEN TrafficOptimizationSystem SHALL 自动调用 DescribeLiveDomainPushTrafficData API 获取推流流量数据
3. WHEN 获取推流流量数据成功 THEN TrafficOptimizationSystem SHALL 将数据存储到数据库并关联到对应的租户和直播间
4. WHEN 管理员查询指定时间范围的流量 THEN TrafficOptimizationSystem SHALL 返回该时间段内的推流流量和播放流量汇总

### Requirement 2

**User Story:** As a 平台管理员, I want to 获取流粒度的精准流量数据, so that I can 准确统计每个直播间的流量消耗。

#### Acceptance Criteria

1. WHEN 直播流结束后 THEN TrafficOptimizationSystem SHALL 调用 DescribeLiveUserStreamMetricData API 获取该流的分协议流量数据
2. WHEN 获取流粒度数据成功 THEN TrafficOptimizationSystem SHALL 分别记录 RtmpTraffic、FlvTraffic、HlsTraffic 三种协议的流量
3. WHEN 流粒度 API 调用失败 THEN TrafficOptimizationSystem SHALL 回退到使用码率估算方式计算流量
4. WHEN 管理员查看直播间详情 THEN TrafficOptimizationSystem SHALL 展示该直播间各协议的流量占比

### Requirement 3

**User Story:** As a 平台管理员, I want to 实时监控直播流量, so that I can 及时发现异常流量并进行告警。

#### Acceptance Criteria

1. WHEN 直播进行中 THEN TrafficOptimizationSystem SHALL 每分钟调用 DescribeLiveDomainRealTimeTrafficData API 获取实时流量
2. WHEN 实时流量超过预设阈值 THEN TrafficOptimizationSystem SHALL 触发告警通知
3. WHEN 管理员访问实时监控页面 THEN TrafficOptimizationSystem SHALL 展示当前域名的实时流量曲线图
4. WHEN 管理员设置流量告警阈值 THEN TrafficOptimizationSystem SHALL 保存阈值配置并在后续监控中使用

### Requirement 4

**User Story:** As a 平台管理员, I want to 按区域和协议查看流量细分, so that I can 分析不同区域和协议的流量分布情况。

#### Acceptance Criteria

1. WHEN 管理员选择按区域查看流量 THEN TrafficOptimizationSystem SHALL 调用 DescribeDomainUsageData API 并按 CN/OverSeas 分类展示
2. WHEN 管理员选择按协议查看流量 THEN TrafficOptimizationSystem SHALL 展示 HTTP/HTTPS/QUIC 等协议的流量占比
3. WHEN 查询区域流量数据 THEN TrafficOptimizationSystem SHALL 支持最长90天的历史数据查询
4. WHEN 导出流量报表 THEN TrafficOptimizationSystem SHALL 生成包含区域和协议细分的 Excel 报表

### Requirement 5

**User Story:** As a 租户, I want to 在推流日志中查看精准的流量数据, so that I can 了解每次直播的流量消耗。

#### Acceptance Criteria

1. WHEN 租户查看推流日志列表 THEN TrafficOptimizationSystem SHALL 展示每条记录的推流流量、播放流量和总流量
2. WHEN 租户查看推流日志详情 THEN TrafficOptimizationSystem SHALL 展示分协议流量（RTMP/HLS/FLV）占比
3. WHEN 流量数据同步完成 THEN TrafficOptimizationSystem SHALL 在推流日志中显示阿里云统计的精准流量值
4. WHEN 流量数据未同步 THEN TrafficOptimizationSystem SHALL 显示估算流量并标注"待同步"状态

### Requirement 6

**User Story:** As a 系统开发者, I want to 优化流量数据同步机制, so that I can 确保数据准确性和系统稳定性。

#### Acceptance Criteria

1. WHEN 调用阿里云 API THEN TrafficOptimizationSystem SHALL 遵守 QPS 限制（DescribeDomainUsageData 10次/秒，DescribeLiveDomainPushTrafficData 100次/秒）
2. WHEN API 调用失败 THEN TrafficOptimizationSystem SHALL 实现指数退避重试机制，最多重试3次
3. WHEN 同步历史数据 THEN TrafficOptimizationSystem SHALL 支持最长90天的数据补同步
4. WHEN 数据同步完成 THEN TrafficOptimizationSystem SHALL 记录同步日志包含时间范围、数据量和耗时

### Requirement 7

**User Story:** As a 平台管理员, I want to 在管理后台前端查看完整的流量统计仪表盘, so that I can 直观了解平台整体流量状况。

#### Acceptance Criteria

1. WHEN 管理员访问流量统计页面 THEN TrafficOptimizationSystem SHALL 展示流量概览卡片包含今日推流流量、今日播放流量、本月累计流量
2. WHEN 管理员查看流量趋势 THEN TrafficOptimizationSystem SHALL 展示可切换时间粒度（小时/天/周/月）的流量趋势折线图
3. WHEN 管理员查看流量分布 THEN TrafficOptimizationSystem SHALL 展示按区域和按协议的流量饼图
4. WHEN 管理员查看租户流量排行 THEN TrafficOptimizationSystem SHALL 展示流量消耗 TOP10 租户列表
5. WHEN 管理员点击租户 THEN TrafficOptimizationSystem SHALL 跳转到该租户的流量详情页面

### Requirement 8

**User Story:** As a 平台管理员, I want to 在管理后台配置流量告警规则, so that I can 及时收到异常流量通知。

#### Acceptance Criteria

1. WHEN 管理员访问告警配置页面 THEN TrafficOptimizationSystem SHALL 展示当前告警规则列表
2. WHEN 管理员创建告警规则 THEN TrafficOptimizationSystem SHALL 支持设置流量阈值、告警级别和通知方式
3. WHEN 管理员编辑告警规则 THEN TrafficOptimizationSystem SHALL 保存修改并立即生效
4. WHEN 告警触发 THEN TrafficOptimizationSystem SHALL 在页面顶部显示告警通知横幅

### Requirement 9

**User Story:** As a 租户, I want to 在推流日志页面查看优化后的流量展示, so that I can 更清晰地了解流量消耗详情。

#### Acceptance Criteria

1. WHEN 租户访问推流日志列表 THEN TrafficOptimizationSystem SHALL 在列表中新增推流流量、播放流量列
2. WHEN 租户点击查看详情 THEN TrafficOptimizationSystem SHALL 展示流量详情卡片包含分协议流量饼图
3. WHEN 流量数据同步状态为待同步 THEN TrafficOptimizationSystem SHALL 显示灰色的估算值并带有同步状态标签
4. WHEN 流量数据同步完成 THEN TrafficOptimizationSystem SHALL 显示绿色的精准值并带有已同步标签
