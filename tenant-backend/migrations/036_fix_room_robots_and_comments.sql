-- 修复 room_robots 表和 room_comments 表
-- 解决机器人自动发送状态不保存和机器人消息显示为官方的问题

DO $$
DECLARE
    v_schema TEXT;
BEGIN
    FOR v_schema IN SELECT nspname FROM pg_namespace WHERE nspname LIKE 'tenant_%'
    LOOP
        -- 1. 修复 room_robots 表
        -- 添加 is_active 字段
        EXECUTE format('ALTER TABLE %I.room_robots ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT false', v_schema);
        
        -- 添加 updated_at 字段
        EXECUTE format('ALTER TABLE %I.room_robots ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT NOW()', v_schema);
        
        -- 2. 修复 room_comments 表
        -- 添加 nickname 字段（用于存储机器人昵称）
        EXECUTE format('ALTER TABLE %I.room_comments ADD COLUMN IF NOT EXISTS nickname VARCHAR(100)', v_schema);
        
        -- 添加 avatar 字段（用于存储机器人头像）
        EXECUTE format('ALTER TABLE %I.room_comments ADD COLUMN IF NOT EXISTS avatar VARCHAR(500)', v_schema);
        
        -- 添加 is_pinned 字段
        EXECUTE format('ALTER TABLE %I.room_comments ADD COLUMN IF NOT EXISTS is_pinned BOOLEAN DEFAULT false', v_schema);
        
        RAISE NOTICE 'Fixed tables in schema: %', v_schema;
    END LOOP;
END $$;
