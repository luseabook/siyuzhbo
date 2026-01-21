-- ============================================================
-- 商品运费类型字段迁移脚本
-- 功能：支持统一运费和运费模板两种模式
-- 日期：2026-01-04
-- ============================================================
-- 
-- 使用方法（在服务器终端执行）：
-- psql -h localhost -U postgres -d your_database -f 20260104_add_product_freight_fields.sql
-- 
-- 或者连接数据库后执行：
-- psql -h localhost -U postgres -d your_database
-- \i /path/to/20260104_add_product_freight_fields.sql
--
-- ============================================================

DO $$
DECLARE
    schema_name TEXT;
    affected_count INT := 0;
BEGIN
    RAISE NOTICE '========================================';
    RAISE NOTICE '开始执行商品运费字段迁移...';
    RAISE NOTICE '========================================';
    
    FOR schema_name IN 
        SELECT nspname FROM pg_namespace WHERE nspname LIKE 'tenant_%'
    LOOP
        -- 检查表是否存在
        IF EXISTS (
            SELECT 1 FROM information_schema.tables 
            WHERE table_schema = schema_name AND table_name = 'products'
        ) THEN
            -- 添加 freight_type 字段
            IF NOT EXISTS (
                SELECT 1 FROM information_schema.columns 
                WHERE table_schema = schema_name 
                AND table_name = 'products' 
                AND column_name = 'freight_type'
            ) THEN
                EXECUTE format('ALTER TABLE %I.products ADD COLUMN freight_type VARCHAR(20) DEFAULT ''template''', schema_name);
                RAISE NOTICE '[%] 添加字段 freight_type', schema_name;
            ELSE
                RAISE NOTICE '[%] 字段 freight_type 已存在，跳过', schema_name;
            END IF;
            
            -- 添加 unified_freight 字段
            IF NOT EXISTS (
                SELECT 1 FROM information_schema.columns 
                WHERE table_schema = schema_name 
                AND table_name = 'products' 
                AND column_name = 'unified_freight'
            ) THEN
                EXECUTE format('ALTER TABLE %I.products ADD COLUMN unified_freight DECIMAL(10,2) DEFAULT 0', schema_name);
                RAISE NOTICE '[%] 添加字段 unified_freight', schema_name;
            ELSE
                RAISE NOTICE '[%] 字段 unified_freight 已存在，跳过', schema_name;
            END IF;
            
            affected_count := affected_count + 1;
        END IF;
    END LOOP;
    
    RAISE NOTICE '========================================';
    RAISE NOTICE '迁移完成！共处理 % 个租户', affected_count;
    RAISE NOTICE '========================================';
END $$;

-- 验证迁移结果
SELECT 
    table_schema as "租户Schema",
    column_name as "字段名",
    data_type as "数据类型",
    column_default as "默认值"
FROM information_schema.columns 
WHERE table_name = 'products' 
AND column_name IN ('freight_type', 'unified_freight')
AND table_schema LIKE 'tenant_%'
ORDER BY table_schema, column_name;
