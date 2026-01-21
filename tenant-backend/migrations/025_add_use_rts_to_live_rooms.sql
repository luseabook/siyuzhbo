-- 添加 use_rts 字段到直播间表
-- 用于控制是否使用 RTS 超低延迟播放
-- 默认 false，使用 FLV 播放（省钱、低延迟）

CREATE OR REPLACE FUNCTION add_use_rts_column(schema_name TEXT)
RETURNS void AS $
BEGIN
    -- 添加 use_rts 字段
    EXECUTE format('
        ALTER TABLE %I.live_rooms 
        ADD COLUMN IF NOT EXISTS use_rts BOOLEAN DEFAULT false
    ', schema_name);
    
    RAISE NOTICE 'Added use_rts column to live_rooms in schema: %', schema_name;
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
        PERFORM add_use_rts_column(schema_rec.schema_name);
    END LOOP;
END $;

-- 清理函数
DROP FUNCTION IF EXISTS add_use_rts_column(TEXT);
