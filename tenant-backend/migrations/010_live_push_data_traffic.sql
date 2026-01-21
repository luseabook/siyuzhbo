-- 推流数据表
CREATE TABLE IF NOT EXISTS room_live_push_data (
    id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL,
    group_id VARCHAR(50) NOT NULL,
    start_time BIGINT,
    end_time BIGINT,
    duration INTEGER DEFAULT 0,
    peak_viewers INTEGER DEFAULT 0,
    total_viewers INTEGER DEFAULT 0,
    traffic_used BIGINT DEFAULT 0,
    is_synced SMALLINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_push_data_room_id ON room_live_push_data(room_id);
CREATE INDEX idx_push_data_group_id ON room_live_push_data(group_id);
CREATE INDEX idx_push_data_start_time ON room_live_push_data(start_time);

-- 流量日志表
CREATE TABLE IF NOT EXISTS site_traffic_log (
    id SERIAL PRIMARY KEY,
    type VARCHAR(20) NOT NULL,
    traffic BIGINT NOT NULL,
    before_traffic BIGINT NOT NULL,
    after_traffic BIGINT NOT NULL,
    memo TEXT,
    remark TEXT,
    room_id INTEGER,
    group_id VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_traffic_log_type ON site_traffic_log(type);
CREATE INDEX idx_traffic_log_created_at ON site_traffic_log(created_at);

-- 租户流量余额表
CREATE TABLE IF NOT EXISTS tenant_traffic (
    id SERIAL PRIMARY KEY,
    total_traffic BIGINT DEFAULT 0,
    used_traffic BIGINT DEFAULT 0,
    remaining_traffic BIGINT DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON TABLE room_live_push_data IS '直播推流数据表';
COMMENT ON COLUMN room_live_push_data.room_id IS '直播间ID';
COMMENT ON COLUMN room_live_push_data.group_id IS '场次ID';
COMMENT ON COLUMN room_live_push_data.start_time IS '开始时间戳';
COMMENT ON COLUMN room_live_push_data.end_time IS '结束时间戳';
COMMENT ON COLUMN room_live_push_data.duration IS '直播时长(秒)';
COMMENT ON COLUMN room_live_push_data.peak_viewers IS '峰值观看人数';
COMMENT ON COLUMN room_live_push_data.total_viewers IS '累计观看人数';
COMMENT ON COLUMN room_live_push_data.traffic_used IS '流量消耗(字节)';

COMMENT ON TABLE site_traffic_log IS '流量变动日志表';
COMMENT ON COLUMN site_traffic_log.type IS '类型:1=直播推流,2=直播观看,3=回放观看,4=流量充值,5=套餐赠送';
COMMENT ON COLUMN site_traffic_log.traffic IS '流量变动(字节,正数增加负数减少)';
COMMENT ON COLUMN site_traffic_log.before_traffic IS '变动前流量';
COMMENT ON COLUMN site_traffic_log.after_traffic IS '变动后流量';
