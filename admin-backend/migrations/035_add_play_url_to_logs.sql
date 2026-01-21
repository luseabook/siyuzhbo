-- 035: 添加 play_url 和 rts_url 字段到 push_url_logs 表
-- 用于存储播放地址，方便 tenant 后端获取

-- 添加 play_url 字段
ALTER TABLE admin.push_url_logs ADD COLUMN IF NOT EXISTS play_url TEXT;

-- 添加 rts_url 字段
ALTER TABLE admin.push_url_logs ADD COLUMN IF NOT EXISTS rts_url TEXT;

COMMENT ON COLUMN admin.push_url_logs.play_url IS 'HLS 播放地址';
COMMENT ON COLUMN admin.push_url_logs.rts_url IS 'RTS 超低延时播放地址';

SELECT 'Added play_url and rts_url columns to push_url_logs!' as result;
