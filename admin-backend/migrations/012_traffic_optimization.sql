-- 012: 流量统计优化 - 支持推流流量、流粒度统计、实时监控和告警
-- Requirements: 1.3, 2.2, 3.4

-- ============================================
-- Part 1: 扩展 room_live_push_data 表新增流量字段
-- ============================================

-- 创建函数为所有租户 schema 添加流量优化字段
CREATE OR REPLACE FUNCTION add_traffic_optimization_fields(schema_name TEXT) RETURNS VOID AS $
BEGIN
    -- 设置 search_path
    EXECUTE format('SET search_path TO %I, public', schema_name);
    
    -- 添加推流流量字段（上行流量）
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS push_traffic_bytes BIGINT DEFAULT 0', schema_name);
    
    -- 添加播放流量字段（下行流量）
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS play_traffic_bytes BIGINT DEFAULT 0', schema_name);
    
    -- 添加 RTMP 协议流量字段
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS rtmp_traffic_bytes BIGINT DEFAULT 0', schema_name);
    
    -- 添加 FLV 协议流量字段
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS flv_traffic_bytes BIGINT DEFAULT 0', schema_name);
    
    -- 添加 HLS 协议流量字段
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS hls_traffic_bytes BIGINT DEFAULT 0', schema_name);
    
    -- 添加流量同步状态字段（0-待同步 1-同步中 2-已同步 3-同步失败）
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS traffic_sync_status SMALLINT DEFAULT 0', schema_name);
    
    -- 添加流量同步时间字段
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS traffic_synced_at TIMESTAMP', schema_name);
    
    -- 添加流量同步错误信息字段
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS traffic_sync_error TEXT', schema_name);

    RAISE NOTICE 'Traffic optimization fields added for schema: %', schema_name;
END;
$ LANGUAGE plpgsql;

-- 为所有租户 schema 添加字段
DO $
DECLARE
    schema_rec RECORD;
BEGIN
    FOR schema_rec IN 
        SELECT schema_name FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        PERFORM add_traffic_optimization_fields(schema_rec.schema_name);
    END LOOP;
END $;

-- 清理函数
DROP FUNCTION IF EXISTS add_traffic_optimization_fields(TEXT);

-- 添加注释
COMMENT ON COLUMN room_live_push_data.push_traffic_bytes IS '推流流量(字节) - 主播上行推送到阿里云的流量';
COMMENT ON COLUMN room_live_push_data.play_traffic_bytes IS '播放流量(字节) - 观众从阿里云拉取观看的流量';
COMMENT ON COLUMN room_live_push_data.rtmp_traffic_bytes IS 'RTMP协议流量(字节)';
COMMENT ON COLUMN room_live_push_data.flv_traffic_bytes IS 'FLV协议流量(字节)';
COMMENT ON COLUMN room_live_push_data.hls_traffic_bytes IS 'HLS协议流量(字节)';
COMMENT ON COLUMN room_live_push_data.traffic_sync_status IS '流量同步状态:0=待同步,1=同步中,2=已同步,3=同步失败';
COMMENT ON COLUMN room_live_push_data.traffic_synced_at IS '流量同步时间';
COMMENT ON COLUMN room_live_push_data.traffic_sync_error IS '流量同步错误信息';

-- ============================================
-- Part 2: 创建 traffic_daily_summary 表（每日流量汇总）
-- ============================================

CREATE TABLE IF NOT EXISTS admin.traffic_daily_summary (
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

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_traffic_daily_summary_date ON admin.traffic_daily_summary(date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_summary_tenant ON admin.traffic_daily_summary(tenant_id);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_summary_date_tenant ON admin.traffic_daily_summary(date, tenant_id);

-- 添加表注释
COMMENT ON TABLE admin.traffic_daily_summary IS '每日流量汇总表';
COMMENT ON COLUMN admin.traffic_daily_summary.date IS '统计日期';
COMMENT ON COLUMN admin.traffic_daily_summary.tenant_id IS '租户ID，NULL表示全平台汇总';
COMMENT ON COLUMN admin.traffic_daily_summary.push_traffic_bytes IS '推流流量(字节)';
COMMENT ON COLUMN admin.traffic_daily_summary.play_traffic_bytes IS '播放流量(字节)';
COMMENT ON COLUMN admin.traffic_daily_summary.total_traffic_bytes IS '总流量(字节)';
COMMENT ON COLUMN admin.traffic_daily_summary.rtmp_traffic_bytes IS 'RTMP协议流量(字节)';
COMMENT ON COLUMN admin.traffic_daily_summary.flv_traffic_bytes IS 'FLV协议流量(字节)';
COMMENT ON COLUMN admin.traffic_daily_summary.hls_traffic_bytes IS 'HLS协议流量(字节)';
COMMENT ON COLUMN admin.traffic_daily_summary.cn_traffic_bytes IS '中国内地流量(字节)';
COMMENT ON COLUMN admin.traffic_daily_summary.overseas_traffic_bytes IS '海外流量(字节)';
COMMENT ON COLUMN admin.traffic_daily_summary.stream_count IS '直播流数量';

-- ============================================
-- Part 3: 创建 traffic_alert_rules 表（流量告警规则）
-- ============================================

CREATE TABLE IF NOT EXISTS admin.traffic_alert_rules (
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

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_traffic_alert_rules_enabled ON admin.traffic_alert_rules(is_enabled);
CREATE INDEX IF NOT EXISTS idx_traffic_alert_rules_type ON admin.traffic_alert_rules(rule_type);

-- 添加表注释
COMMENT ON TABLE admin.traffic_alert_rules IS '流量告警规则表';
COMMENT ON COLUMN admin.traffic_alert_rules.name IS '规则名称';
COMMENT ON COLUMN admin.traffic_alert_rules.rule_type IS '规则类型:threshold=阈值告警,rate_change=变化率告警';
COMMENT ON COLUMN admin.traffic_alert_rules.threshold_bytes IS '流量阈值(字节)';
COMMENT ON COLUMN admin.traffic_alert_rules.threshold_percentage IS '变化率阈值(%)';
COMMENT ON COLUMN admin.traffic_alert_rules.time_window_minutes IS '时间窗口(分钟)';
COMMENT ON COLUMN admin.traffic_alert_rules.alert_level IS '告警级别:info=信息,warning=警告,critical=严重';
COMMENT ON COLUMN admin.traffic_alert_rules.notify_channels IS '通知渠道配置(JSON格式)';
COMMENT ON COLUMN admin.traffic_alert_rules.is_enabled IS '是否启用';

-- ============================================
-- Part 4: 创建 traffic_alerts 表（流量告警记录）
-- ============================================

CREATE TABLE IF NOT EXISTS admin.traffic_alerts (
    id SERIAL PRIMARY KEY,
    rule_id INT REFERENCES admin.traffic_alert_rules(id) ON DELETE SET NULL,
    alert_level VARCHAR(20) NOT NULL,              -- 告警级别
    message TEXT NOT NULL,                         -- 告警消息
    current_value BIGINT,                          -- 当前值
    threshold_value BIGINT,                        -- 阈值
    is_resolved BOOLEAN DEFAULT false,             -- 是否已解决
    resolved_at TIMESTAMP,                         -- 解决时间
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_traffic_alerts_created ON admin.traffic_alerts(created_at);
CREATE INDEX IF NOT EXISTS idx_traffic_alerts_resolved ON admin.traffic_alerts(is_resolved);
CREATE INDEX IF NOT EXISTS idx_traffic_alerts_rule ON admin.traffic_alerts(rule_id);
CREATE INDEX IF NOT EXISTS idx_traffic_alerts_level ON admin.traffic_alerts(alert_level);

-- 添加表注释
COMMENT ON TABLE admin.traffic_alerts IS '流量告警记录表';
COMMENT ON COLUMN admin.traffic_alerts.rule_id IS '关联的告警规则ID';
COMMENT ON COLUMN admin.traffic_alerts.alert_level IS '告警级别:info=信息,warning=警告,critical=严重';
COMMENT ON COLUMN admin.traffic_alerts.message IS '告警消息';
COMMENT ON COLUMN admin.traffic_alerts.current_value IS '当前流量值(字节)';
COMMENT ON COLUMN admin.traffic_alerts.threshold_value IS '阈值(字节)';
COMMENT ON COLUMN admin.traffic_alerts.is_resolved IS '是否已解决';
COMMENT ON COLUMN admin.traffic_alerts.resolved_at IS '解决时间';

-- ============================================
-- Part 5: 插入默认告警规则
-- ============================================

INSERT INTO admin.traffic_alert_rules (name, rule_type, threshold_bytes, alert_level, notify_channels, is_enabled)
VALUES 
    ('日流量超过100GB告警', 'threshold', 107374182400, 'warning', '["email", "dingtalk"]', true),
    ('日流量超过500GB告警', 'threshold', 536870912000, 'critical', '["email", "dingtalk", "sms"]', true)
ON CONFLICT DO NOTHING;

SELECT '012_traffic_optimization migration completed!' as result;
