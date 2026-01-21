-- 043: 流量统计优化 - 支持推流流量、流粒度统计
-- Requirements: 1.3, 2.2, 5.1, 5.2, 5.3, 5.4

-- ============================================
-- 扩展 room_live_push_data 表新增流量字段
-- ============================================

-- 添加推流流量字段（上行流量）
ALTER TABLE room_live_push_data ADD COLUMN IF NOT EXISTS push_traffic_bytes BIGINT DEFAULT 0;

-- 添加播放流量字段（下行流量）
ALTER TABLE room_live_push_data ADD COLUMN IF NOT EXISTS play_traffic_bytes BIGINT DEFAULT 0;

-- 添加 RTMP 协议流量字段
ALTER TABLE room_live_push_data ADD COLUMN IF NOT EXISTS rtmp_traffic_bytes BIGINT DEFAULT 0;

-- 添加 FLV 协议流量字段
ALTER TABLE room_live_push_data ADD COLUMN IF NOT EXISTS flv_traffic_bytes BIGINT DEFAULT 0;

-- 添加 HLS 协议流量字段
ALTER TABLE room_live_push_data ADD COLUMN IF NOT EXISTS hls_traffic_bytes BIGINT DEFAULT 0;

-- 添加流量同步状态字段（0-待同步 1-同步中 2-已同步 3-同步失败）
ALTER TABLE room_live_push_data ADD COLUMN IF NOT EXISTS traffic_sync_status SMALLINT DEFAULT 0;

-- 添加流量同步时间字段
ALTER TABLE room_live_push_data ADD COLUMN IF NOT EXISTS traffic_synced_at TIMESTAMP;

-- 添加流量同步错误信息字段
ALTER TABLE room_live_push_data ADD COLUMN IF NOT EXISTS traffic_sync_error TEXT;

-- 创建索引以优化查询
CREATE INDEX IF NOT EXISTS idx_push_data_traffic_sync_status ON room_live_push_data(traffic_sync_status);
CREATE INDEX IF NOT EXISTS idx_push_data_traffic_synced_at ON room_live_push_data(traffic_synced_at);

-- 添加注释
COMMENT ON COLUMN room_live_push_data.push_traffic_bytes IS '推流流量(字节) - 主播上行推送到阿里云的流量';
COMMENT ON COLUMN room_live_push_data.play_traffic_bytes IS '播放流量(字节) - 观众从阿里云拉取观看的流量';
COMMENT ON COLUMN room_live_push_data.rtmp_traffic_bytes IS 'RTMP协议流量(字节)';
COMMENT ON COLUMN room_live_push_data.flv_traffic_bytes IS 'FLV协议流量(字节)';
COMMENT ON COLUMN room_live_push_data.hls_traffic_bytes IS 'HLS协议流量(字节)';
COMMENT ON COLUMN room_live_push_data.traffic_sync_status IS '流量同步状态:0=待同步,1=同步中,2=已同步,3=同步失败';
COMMENT ON COLUMN room_live_push_data.traffic_synced_at IS '流量同步时间';
COMMENT ON COLUMN room_live_push_data.traffic_sync_error IS '流量同步错误信息';

SELECT '043_traffic_optimization migration completed!' as result;
