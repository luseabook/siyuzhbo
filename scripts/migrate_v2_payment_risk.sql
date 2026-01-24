-- 支付系统 V2 增强功能迁移脚本
-- 目标：为所有租户 Schema 下的 payment_router_config 表同步风控及通道开关字段
-- 执行方式：在 PostgreSQL 任意终端执行一次即可

DO $$
DECLARE
    schema_rec RECORD;
BEGIN
    -- 遍历所有租户 Schema (格式如 tenant_xxxx)
    FOR schema_rec IN 
        SELECT schema_name 
        FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        RAISE NOTICE '正在处理租户 Schema: %', schema_rec.schema_name;

        -- 1. 补全 payment_router_config 表字段
        EXECUTE format('ALTER TABLE %I.payment_router_config ADD COLUMN IF NOT EXISTS huifu_multi_enabled BOOLEAN DEFAULT FALSE', schema_rec.schema_name);
        EXECUTE format('ALTER TABLE %I.payment_router_config ADD COLUMN IF NOT EXISTS wechat_multi_enabled BOOLEAN DEFAULT FALSE', schema_rec.schema_name);
        
        EXECUTE format('ALTER TABLE %I.payment_router_config ADD COLUMN IF NOT EXISTS night_mode_enabled BOOLEAN DEFAULT FALSE', schema_rec.schema_name);
        EXECUTE format('ALTER TABLE %I.payment_router_config ADD COLUMN IF NOT EXISTS night_mode_start VARCHAR(5) DEFAULT ''01:00''', schema_rec.schema_name);
        EXECUTE format('ALTER TABLE %I.payment_router_config ADD COLUMN IF NOT EXISTS night_mode_end VARCHAR(5) DEFAULT ''05:00''', schema_rec.schema_name);
        EXECUTE format('ALTER TABLE %I.payment_router_config ADD COLUMN IF NOT EXISTS night_mode_max_amount DECIMAL(12,2) DEFAULT 200.00', schema_rec.schema_name);

        -- 2. 补全 payment_records 表字段（风控相关）
        EXECUTE format('ALTER TABLE %I.payment_records ADD COLUMN IF NOT EXISTS original_amount DECIMAL(10,2)', schema_rec.schema_name);
        EXECUTE format('ALTER TABLE %I.payment_records ADD COLUMN IF NOT EXISTS actual_amount DECIMAL(10,2)', schema_rec.schema_name);
        EXECUTE format('ALTER TABLE %I.payment_records ADD COLUMN IF NOT EXISTS random_cents INTEGER DEFAULT 0', schema_rec.schema_name);
        EXECUTE format('ALTER TABLE %I.payment_records ADD COLUMN IF NOT EXISTS merchant_account_id VARCHAR(64)', schema_rec.schema_name);
        
        -- 3. 检查 huifu_merchant_accounts 是否存在（容错处理，由 repository 自动管理，但建议确保表结构一致）
        -- 如果有其他 DDL 变更可以在此继续叠加
        
    END LOOP;
    
    RAISE NOTICE '所有租户数据库迁移完成！';
END $$;
