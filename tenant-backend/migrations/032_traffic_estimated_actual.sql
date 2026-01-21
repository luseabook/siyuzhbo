-- 032: 流量统计增强 - 预估流量和实际流量
-- 预估流量：推流结束后立即计算（码率×时长），用于实时展示
-- 实际流量：从阿里云日志/账单获取，用于最终扣费

-- 创建函数为所有租户 schema 添加字段
CREATE OR REPLACE FUNCTION add_traffic_fields(schema_name TEXT) RETURNS VOID AS $$
BEGIN
    -- 设置 search_path
    EXECUTE format('SET search_path TO %I, public', schema_name);
    
    -- 添加预估流量字段（基于码率×时长计算）
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS estimated_traffic_bytes BIGINT DEFAULT 0', schema_name);
    
    -- 添加实际流量字段（从阿里云日志/账单获取）
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS actual_traffic_bytes BIGINT DEFAULT 0', schema_name);
    
    -- 添加码率信息（用于预估计算）
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS avg_bitrate_kbps INT DEFAULT 0', schema_name);
    
    -- 添加分辨率信息
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS width INT DEFAULT 0', schema_name);
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS height INT DEFAULT 0', schema_name);
    
    -- 添加实际流量同步状态
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS actual_sync_status INT DEFAULT 0', schema_name);
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS actual_synced_at TIMESTAMP', schema_name);
    
    -- 添加扣费状态
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS billing_status INT DEFAULT 0', schema_name);
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS billed_at TIMESTAMP', schema_name);
    EXECUTE format('ALTER TABLE %I.room_live_push_data ADD COLUMN IF NOT EXISTS billed_traffic_bytes BIGINT DEFAULT 0', schema_name);

    RAISE NOTICE 'Traffic fields added for schema: %', schema_name;
END;
$$ LANGUAGE plpgsql;

-- 为所有租户 schema 添加字段
DO $$
DECLARE
    schema_rec RECORD;
BEGIN
    FOR schema_rec IN 
        SELECT schema_name FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        PERFORM add_traffic_fields(schema_rec.schema_name);
    END LOOP;
END $$;

-- 清理函数
DROP FUNCTION IF EXISTS add_traffic_fields(TEXT);

-- 添加注释
COMMENT ON COLUMN room_live_push_data.estimated_traffic_bytes IS '预估流量(字节) - 基于码率×时长计算';
COMMENT ON COLUMN room_live_push_data.actual_traffic_bytes IS '实际流量(字节) - 从阿里云日志/账单获取';
COMMENT ON COLUMN room_live_push_data.avg_bitrate_kbps IS '平均码率(Kbps)';
COMMENT ON COLUMN room_live_push_data.width IS '视频宽度';
COMMENT ON COLUMN room_live_push_data.height IS '视频高度';
COMMENT ON COLUMN room_live_push_data.actual_sync_status IS '实际流量同步状态:0=未同步,1=同步中,2=已同步,3=同步失败';
COMMENT ON COLUMN room_live_push_data.actual_synced_at IS '实际流量同步时间';
COMMENT ON COLUMN room_live_push_data.billing_status IS '扣费状态:0=未扣费,1=已扣费(预估),2=已扣费(实际)';
COMMENT ON COLUMN room_live_push_data.billed_at IS '扣费时间';
COMMENT ON COLUMN room_live_push_data.billed_traffic_bytes IS '已扣费流量(字节)';

-- 同时更新 admin.push_url_logs 表
ALTER TABLE admin.push_url_logs ADD COLUMN IF NOT EXISTS estimated_traffic NUMERIC(12,4) DEFAULT 0;
ALTER TABLE admin.push_url_logs ADD COLUMN IF NOT EXISTS actual_traffic NUMERIC(12,4) DEFAULT 0;
ALTER TABLE admin.push_url_logs ADD COLUMN IF NOT EXISTS avg_bitrate_kbps INT DEFAULT 0;
ALTER TABLE admin.push_url_logs ADD COLUMN IF NOT EXISTS width INT DEFAULT 0;
ALTER TABLE admin.push_url_logs ADD COLUMN IF NOT EXISTS height INT DEFAULT 0;

COMMENT ON COLUMN admin.push_url_logs.estimated_traffic IS '预估流量(GB)';
COMMENT ON COLUMN admin.push_url_logs.actual_traffic IS '实际流量(GB)';
COMMENT ON COLUMN admin.push_url_logs.avg_bitrate_kbps IS '平均码率(Kbps)';

SELECT 'Traffic estimated/actual fields migration completed!' as result;
