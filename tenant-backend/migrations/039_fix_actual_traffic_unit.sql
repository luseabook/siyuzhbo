-- 039: 修复实际流量单位问题
-- 问题原因：阿里云 API 返回的 BitRate 单位是 bps，但代码误以为是 Kbps，导致计算结果大了 1000 倍
-- 解决方案：将已同步的实际流量除以 1000

-- 修复租户表数据
UPDATE tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data 
SET actual_traffic_bytes = actual_traffic_bytes / 1000,
    aliyun_traffic_bytes = aliyun_traffic_bytes / 1000
WHERE sync_status = 2 
AND actual_traffic_bytes > 0;

-- 显示修复后的数据
SELECT id, duration, estimated_traffic_bytes, actual_traffic_bytes, 
       CASE WHEN estimated_traffic_bytes > 0 
            THEN actual_traffic_bytes::float / estimated_traffic_bytes 
            ELSE 0 END as ratio
FROM tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data 
WHERE sync_status = 2
ORDER BY id DESC LIMIT 10;
