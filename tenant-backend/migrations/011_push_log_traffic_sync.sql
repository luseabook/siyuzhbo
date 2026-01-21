-- 推流日志流量同步增强
-- 为 room_live_push_data 添加阿里云流量同步字段

-- 添加阿里云流量数据字段
ALTER TABLE room_live_push_data 
ADD COLUMN IF NOT EXISTS aliyun_traffic_bytes BIGINT DEFAULT 0,
ADD COLUMN IF NOT EXISTS aliyun_bandwidth_peak BIGINT DEFAULT 0,
ADD COLUMN IF NOT EXISTS sync_status SMALLINT DEFAULT 0,
ADD COLUMN IF NOT EXISTS synced_at TIMESTAMP,
ADD COLUMN IF NOT EXISTS sync_error TEXT;

-- 添加流量明细表（按5分钟粒度存储阿里云数据）
CREATE TABLE IF NOT EXISTS room_traffic_detail (
    id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL,
    group_id VARCHAR(50) NOT NULL,
    stream_name VARCHAR(100) NOT NULL,
    time_point TIMESTAMP NOT NULL,
    traffic_bytes BIGINT DEFAULT 0,
    bandwidth_bps BIGINT DEFAULT 0,
    source VARCHAR(20) DEFAULT 'aliyun',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(room_id, group_id, time_point)
);

CREATE INDEX idx_traffic_detail_room ON room_traffic_detail(room_id);
CREATE INDEX idx_traffic_detail_group ON room_traffic_detail(group_id);
CREATE INDEX idx_traffic_detail_time ON room_traffic_detail(time_point);

COMMENT ON TABLE room_traffic_detail IS '直播流量明细表(阿里云同步)';
COMMENT ON COLUMN room_live_push_data.aliyun_traffic_bytes IS '阿里云统计流量(字节)';
COMMENT ON COLUMN room_live_push_data.aliyun_bandwidth_peak IS '峰值带宽(bps)';
COMMENT ON COLUMN room_live_push_data.sync_status IS '同步状态:0=未同步,1=同步中,2=已同步,3=同步失败';
COMMENT ON COLUMN room_live_push_data.synced_at IS '最后同步时间';
