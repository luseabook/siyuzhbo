-- 034: 修复流量数据
-- 1. 将 aliyun_traffic_bytes 的值复制到 actual_traffic_bytes
-- 2. 为缺失预估流量的记录补充计算
-- 3. 更新 admin.traffic_allocations 的 used 字段

-- 创建函数为所有租户 schema 修复数据
CREATE OR REPLACE FUNCTION fix_traffic_data() RETURNS void AS $$
DECLARE
    schema_name TEXT;
    tenant_id TEXT;
    total_estimated NUMERIC;
BEGIN
    FOR schema_name IN 
        SELECT nspname FROM pg_namespace WHERE nspname LIKE 'tenant_%'
    LOOP
        -- 提取 tenant_id
        tenant_id := substring(schema_name from 8);
        
        -- 1. 修复已同步但 actual_traffic_bytes 为空的记录
        EXECUTE format('
            UPDATE %I.room_live_push_data 
            SET actual_traffic_bytes = aliyun_traffic_bytes 
            WHERE sync_status = 2 
            AND aliyun_traffic_bytes > 0 
            AND (actual_traffic_bytes IS NULL OR actual_traffic_bytes = 0)
        ', schema_name);
        
        -- 2. 为有结束时间但没有预估流量的记录补充计算
        EXECUTE format('
            UPDATE %I.room_live_push_data 
            SET estimated_traffic_bytes = 2000 * 125 * duration,
                avg_bitrate_kbps = CASE WHEN avg_bitrate_kbps = 0 THEN 2000 ELSE avg_bitrate_kbps END,
                sync_status = CASE WHEN sync_status = 0 THEN 1 ELSE sync_status END
            WHERE end_time > 0 
            AND duration > 0
            AND (estimated_traffic_bytes IS NULL OR estimated_traffic_bytes = 0)
        ', schema_name);
        
        -- 3. 为有开始时间和结束时间但没有duration的记录计算duration
        EXECUTE format('
            UPDATE %I.room_live_push_data 
            SET duration = end_time - start_time
            WHERE end_time > 0 
            AND start_time > 0
            AND (duration IS NULL OR duration = 0)
        ', schema_name);
        
        -- 4. 再次为刚计算了duration的记录补充预估流量
        EXECUTE format('
            UPDATE %I.room_live_push_data 
            SET estimated_traffic_bytes = 2000 * 125 * duration,
                avg_bitrate_kbps = CASE WHEN avg_bitrate_kbps = 0 THEN 2000 ELSE avg_bitrate_kbps END,
                sync_status = CASE WHEN sync_status = 0 THEN 1 ELSE sync_status END
            WHERE duration > 0
            AND (estimated_traffic_bytes IS NULL OR estimated_traffic_bytes = 0)
        ', schema_name);
        
        -- 5. 计算该租户的总预估流量消耗 (转换为GB)
        EXECUTE format('
            SELECT COALESCE(SUM(estimated_traffic_bytes), 0) / (1024.0 * 1024.0 * 1024.0)
            FROM %I.room_live_push_data
            WHERE end_time > 0
        ', schema_name) INTO total_estimated;
        
        -- 6. 更新 admin.traffic_allocations 的 used 字段
        UPDATE admin.traffic_allocations 
        SET used = total_estimated
        WHERE admin.traffic_allocations.tenant_id = tenant_id;
        
        RAISE NOTICE 'Fixed traffic data for schema: %, total_estimated_gb: %', schema_name, total_estimated;
    END LOOP;
END;
$$ LANGUAGE plpgsql;

-- 执行修复
SELECT fix_traffic_data();

-- 清理函数
DROP FUNCTION IF EXISTS fix_traffic_data();
