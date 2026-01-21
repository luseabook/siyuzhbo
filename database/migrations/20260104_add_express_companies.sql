-- ============================================================
-- 常用快递公司数据初始化脚本
-- 日期：2026-01-04
-- ============================================================
-- 
-- 使用方法（在服务器终端执行）：
-- psql -h localhost -U postgres -d your_database -f 20260104_add_express_companies.sql
--
-- ============================================================

DO $$
DECLARE
    schema_name TEXT;
    affected_count INT := 0;
    company_count INT := 0;
BEGIN
    RAISE NOTICE '========================================';
    RAISE NOTICE '开始初始化常用快递公司数据...';
    RAISE NOTICE '========================================';
    
    FOR schema_name IN 
        SELECT nspname FROM pg_namespace WHERE nspname LIKE 'tenant_%'
    LOOP
        -- 检查表是否存在
        IF EXISTS (
            SELECT 1 FROM information_schema.tables 
            WHERE table_schema = schema_name AND table_name = 'express_companies'
        ) THEN
            -- 检查是否已有数据
            EXECUTE format('SELECT COUNT(*) FROM %I.express_companies', schema_name) INTO company_count;
            
            IF company_count = 0 THEN
                -- 插入常用快递公司数据
                EXECUTE format('
                    INSERT INTO %I.express_companies (id, name, code, logo, sort, is_enabled, is_default, created_at, updated_at) VALUES
                    (gen_random_uuid()::text, ''顺丰速运'', ''SF'', '''', 1, true, true, NOW(), NOW()),
                    (gen_random_uuid()::text, ''中通快递'', ''ZTO'', '''', 2, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''圆通速递'', ''YTO'', '''', 3, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''韵达快递'', ''YD'', '''', 4, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''申通快递'', ''STO'', '''', 5, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''极兔速递'', ''JTSD'', '''', 6, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''邮政快递包裹'', ''YZPY'', '''', 7, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''EMS'', ''EMS'', '''', 8, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''京东快递'', ''JD'', '''', 9, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''德邦快递'', ''DBL'', '''', 10, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''百世快递'', ''HTKY'', '''', 11, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''天天快递'', ''HHTT'', '''', 12, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''宅急送'', ''ZJS'', '''', 13, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''丰网速运'', ''FWX'', '''', 14, true, false, NOW(), NOW()),
                    (gen_random_uuid()::text, ''菜鸟速递'', ''CNSD'', '''', 15, true, false, NOW(), NOW())
                ', schema_name);
                
                RAISE NOTICE '[%] 已添加 15 个常用快递公司', schema_name;
                affected_count := affected_count + 1;
            ELSE
                RAISE NOTICE '[%] 已有 % 个快递公司，跳过初始化', schema_name, company_count;
            END IF;
        END IF;
    END LOOP;
    
    RAISE NOTICE '========================================';
    RAISE NOTICE '初始化完成！共处理 % 个租户', affected_count;
    RAISE NOTICE '========================================';
END $$;

-- 验证结果
SELECT 
    table_schema as "租户Schema",
    COUNT(*) as "快递公司数量"
FROM information_schema.tables t
JOIN LATERAL (
    SELECT COUNT(*) as cnt FROM pg_catalog.pg_class c
    JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = t.table_schema AND c.relname = 'express_companies'
) counts ON true
WHERE t.table_name = 'express_companies' 
AND t.table_schema LIKE 'tenant_%'
GROUP BY t.table_schema;
