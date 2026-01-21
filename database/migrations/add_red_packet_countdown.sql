-- 为红包表添加倒计时字段
-- 执行此脚本为已存在的 red_packets 表添加 countdown 字段

-- 添加 countdown 字段（如果不存在）
DO $$
DECLARE
    schema_name TEXT;
BEGIN
    -- 遍历所有租户 schema
    FOR schema_name IN 
        SELECT nspname FROM pg_namespace 
        WHERE nspname LIKE 'tenant_%'
    LOOP
        -- 检查字段是否存在，不存在则添加
        IF NOT EXISTS (
            SELECT 1 FROM information_schema.columns 
            WHERE table_schema = schema_name 
            AND table_name = 'red_packets' 
            AND column_name = 'countdown'
        ) THEN
            EXECUTE format('ALTER TABLE %I.red_packets ADD COLUMN countdown INT DEFAULT 10', schema_name);
            RAISE NOTICE 'Added countdown column to %.red_packets', schema_name;
        ELSE
            RAISE NOTICE 'countdown column already exists in %.red_packets', schema_name;
        END IF;
    END LOOP;
END $$;
